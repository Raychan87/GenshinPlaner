// metawerk: Meta-Dateien pro Charakter pflegen (eine Datei je Charakter) und daraus die Dateien fuer den Planer bauen.
//
// Aufruf im Projektordner (dort wo go.mod, app/ und meta-quellen/ liegen):
//
//	go run ./tools/metawerk fehlt                          zeigt je Quelle/Version, welche Charaktere noch fehlen
//	go run ./tools/metawerk neu <quelle> <version> <Key>   legt eine Charakter-Datei zum Ausfuellen an
//	go run ./tools/metawerk neueversion <quelle> <version> legt einen neuen Versions-Ordner an
//	go run ./tools/metawerk alle                           prueft alles und baut app/daten/meta/<quelle>/meta-<version>.json
//
// Selten gebraucht:
//
//	go run ./tools/metawerk teilen <meta-datei.json> <zielordner>
//	go run ./tools/metawerk zusammenfuehren <quellordner> <meta-datei.json>
//
// Alle Befehle nehmen optional zwei Ordner am Ende (Standard: meta-quellen und app/daten).
// Nur Standardbibliothek. Schreibt UTF-8 ohne BOM, Zeilenende LF, 1 Leerzeichen Einrueckung.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type kv struct {
	Key string
	Val json.RawMessage
}

var keyRe = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// Schluessel aus daten/waffen.json, daten/artefakte.json, daten/werte.json.
// nil = nicht geladen, dann wird nur die Struktur geprueft.
type schluessel struct {
	waffen, sets, stats, chars map[string]bool
}

var gueltig *schluessel

func ladeSchluessel(datenOrdner string) error {
	var w struct {
		Weapons map[string]json.RawMessage `json:"weapons"`
	}
	var a struct {
		Sets map[string]json.RawMessage `json:"sets"`
	}
	var c struct {
		Chars map[string]json.RawMessage `json:"chars"`
	}
	var v struct {
		Haupt map[string]json.RawMessage `json:"hauptwerte"`
	}
	for pfad, ziel := range map[string]any{"waffen.json": &w, "artefakte.json": &a, "werte.json": &v, "charaktere.json": &c} {
		b, err := lesen(filepath.Join(datenOrdner, pfad))
		if err != nil {
			fmt.Printf("HINWEIS: %s nicht gefunden, Schluessel-Pruefung uebersprungen\n", filepath.Join(datenOrdner, pfad))
			return nil
		}
		if err := json.Unmarshal(b, ziel); err != nil {
			return fmt.Errorf("%s: %w", pfad, err)
		}
	}
	g := &schluessel{map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}}
	for k := range c.Chars {
		g.chars[k] = true
	}
	for k := range w.Weapons {
		g.waffen[k] = true
	}
	for k := range a.Sets {
		g.sets[k] = true
	}
	var fuenf map[string]json.RawMessage
	if err := json.Unmarshal(v.Haupt["5"], &fuenf); err != nil {
		return fmt.Errorf("werte.json: hauptwerte.5: %w", err)
	}
	for k := range fuenf {
		if k != "mx" {
			g.stats[k] = true
		}
	}
	for _, e := range []string{"pyro", "hydro", "cryo", "electro", "anemo", "geo", "dendro"} {
		g.stats[e+"_dmg_"] = true
	}
	if len(g.waffen) == 0 || len(g.sets) == 0 || len(g.stats) == 0 || len(g.chars) == 0 {
		return fmt.Errorf("Schluessel-Dateien in %s sind leer", datenOrdner)
	}
	gueltig = g
	return nil
}

func lesen(pfad string) ([]byte, error) {
	b, err := os.ReadFile(pfad)
	if err != nil {
		return nil, err
	}
	return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}), nil
}

// objekt liest ein JSON-Objekt und behaelt die Reihenfolge der Felder.
func objekt(b []byte) ([]kv, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := t.(json.Delim); !ok || d != '{' {
		return nil, fmt.Errorf("kein JSON-Objekt")
	}
	var out []kv
	seen := map[string]bool{}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, err
		}
		k := kt.(string)
		if seen[k] {
			return nil, fmt.Errorf("doppelter Schluessel %q", k)
		}
		seen[k] = true
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		out = append(out, kv{k, raw})
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return out, nil
}

func schoen(b []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, b, "", " "); err != nil {
		return nil, err
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

func schreiben(pfad string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
		return err
	}
	return os.WriteFile(pfad, b, 0o644)
}

func teilen(datei, ziel string) error {
	b, err := lesen(datei)
	if err != nil {
		return err
	}
	felder, err := objekt(b)
	if err != nil {
		return fmt.Errorf("%s: %w", datei, err)
	}
	var kopf []kv
	var chars []kv
	for _, f := range felder {
		if f.Key == "chars" {
			if chars, err = objekt(f.Val); err != nil {
				return fmt.Errorf("chars: %w", err)
			}
			continue
		}
		kopf = append(kopf, f)
	}
	if chars == nil {
		return fmt.Errorf("%s: Feld \"chars\" fehlt", datei)
	}
	for _, c := range chars {
		if !keyRe.MatchString(c.Key) {
			return fmt.Errorf("ungueltiger Charakter-Key %q", c.Key)
		}
		if c.Key == "_meta" {
			return fmt.Errorf("Charakter-Key _meta ist reserviert")
		}
	}
	if err := os.MkdirAll(ziel, 0o755); err != nil {
		return err
	}
	// alte Charakterdateien entfernen, damit nichts Veraltetes uebrig bleibt
	alt, _ := filepath.Glob(filepath.Join(ziel, "*.json"))
	for _, a := range alt {
		os.Remove(a)
	}
	mb, err := baue(kopf)
	if err != nil {
		return err
	}
	if err := schreibeSchoen(filepath.Join(ziel, "_meta.json"), mb); err != nil {
		return err
	}
	for _, c := range chars {
		if err := schreibeSchoen(filepath.Join(ziel, c.Key+".json"), c.Val); err != nil {
			return fmt.Errorf("%s: %w", c.Key, err)
		}
	}
	fmt.Printf("%s -> %s: %d Charaktere + _meta.json\n", datei, ziel, len(chars))
	return nil
}

func schreibeSchoen(pfad string, roh []byte) error {
	s, err := schoen(roh)
	if err != nil {
		return err
	}
	return schreiben(pfad, s)
}

func baue(felder []kv) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, f := range felder {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, _ := json.Marshal(f.Key)
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(f.Val)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// pruefeChar prueft die Struktur und, falls geladen (Befehl "alle"), die Schluessel gegen waffen.json, artefakte.json und werte.json.
func pruefeChar(key string, roh []byte) (fehler, warn []string) {
	var c map[string]json.RawMessage
	if err := json.Unmarshal(roh, &c); err != nil {
		return []string{key + ": kein Objekt"}, nil
	}
	f := func(s string, a ...any) { fehler = append(fehler, key+": "+fmt.Sprintf(s, a...)) }
	w := func(s string, a ...any) { warn = append(warn, key+": "+fmt.Sprintf(s, a...)) }
	erlaubt := map[string]bool{"waffen": true, "sets": true, "hauptwerte": true, "nebenwerte": true, "talente": true,
		"krit_wert": true, "hinweis": true, "notiz": true, "gratis": true, "aufgaben": true}
	for fk := range c {
		if !erlaubt[fk] {
			f("unbekanntes Feld %q (erlaubt: waffen, sets, hauptwerte, nebenwerte, talente, krit_wert, hinweis, notiz, gratis, aufgaben)", fk)
		}
	}
	if bytes.Contains(roh, []byte("TODO")) {
		f("enthaelt noch \"TODO\" (Platzhalter aus dem Befehl neu), bitte ausfuellen")
	}
	for _, lf := range []string{"waffen", "sets", "nebenwerte"} {
		if r, ok := c[lf]; ok && string(r) == "[]" {
			w("%s ist leer", lf)
		}
	}
	if r, ok := c["waffen"]; ok {
		var l []struct {
			Key  string `json:"key"`
			Rang *int   `json:"rang"`
		}
		if json.Unmarshal(r, &l) != nil {
			f("waffen ist keine Liste aus {key, rang, notiz}")
		} else {
			hat1 := false
			seen := map[string]bool{}
			for _, x := range l {
				if x.Key == "" || x.Rang == nil {
					f("Waffe ohne key oder rang")
					continue
				}
				if gueltig != nil && !gueltig.waffen[x.Key] {
					f("Waffen-Key %q steht nicht in waffen.json", x.Key)
				}
				if *x.Rang == 1 {
					hat1 = true
				}
				if seen[x.Key] {
					w("Waffe %s doppelt", x.Key)
				}
				seen[x.Key] = true
			}
			if len(l) > 0 && !hat1 {
				w("keine Waffe mit rang 1")
			}
		}
	}
	if r, ok := c["sets"]; ok {
		var l []struct {
			Key   string `json:"key"`
			Teile int    `json:"teile"`
			Rang  *int   `json:"rang"`
		}
		if json.Unmarshal(r, &l) != nil {
			f("sets ist keine Liste aus {key, teile, rang, notiz}")
		} else {
			hat1 := false
			for _, x := range l {
				if x.Key == "" || x.Rang == nil || (x.Teile != 2 && x.Teile != 4) {
					f("Set %q: key/rang fehlt oder teile nicht 2/4", x.Key)
					continue
				}
				if gueltig != nil && !gueltig.sets[x.Key] {
					f("Set-Key %q steht nicht in artefakte.json", x.Key)
				}
				if *x.Rang == 1 {
					hat1 = true
				}
			}
			if len(l) > 0 && !hat1 {
				w("kein Set mit rang 1")
			}
		}
	}
	if r, ok := c["hauptwerte"]; ok {
		var h map[string][]string
		if json.Unmarshal(r, &h) != nil {
			f("hauptwerte ist kein {sands,goblet,circlet} aus Listen")
		} else {
			for _, p := range []string{"sands", "goblet", "circlet"} {
				if len(h[p]) == 0 {
					f("hauptwerte.%s fehlt oder leer", p)
				}
				for _, st := range h[p] {
					if gueltig != nil && !gueltig.stats[st] {
						f("hauptwerte.%s: Stat-Key %q unbekannt", p, st)
					}
				}
			}
		}
	}
	if r, ok := c["nebenwerte"]; ok {
		var l []struct {
			Stat string `json:"stat"`
		}
		if json.Unmarshal(r, &l) != nil {
			f("nebenwerte ist keine Liste aus {stat, ...}")
		} else {
			for _, x := range l {
				if x.Stat == "" {
					f("nebenwerte-Eintrag ohne stat")
				} else if gueltig != nil && !gueltig.stats[x.Stat] {
					f("nebenwerte: Stat-Key %q unbekannt", x.Stat)
				}
			}
		}
	}
	if r, ok := c["talente"]; ok {
		var t []int
		if json.Unmarshal(r, &t) != nil || len(t) != 3 {
			f("talente muss [Normal, Skill, Burst] sein")
		}
	}
	return
}

func zusammenfuehren(quelle, datei string) error {
	mb, err := lesen(filepath.Join(quelle, "_meta.json"))
	if err != nil {
		return fmt.Errorf("_meta.json fehlt: %w", err)
	}
	kopf, err := objekt(mb)
	if err != nil {
		return fmt.Errorf("_meta.json: %w", err)
	}
	var felder []kv
	for _, k := range kopf {
		if k.Key != "chars" {
			felder = append(felder, k)
		}
	}
	dateien, _ := filepath.Glob(filepath.Join(quelle, "*.json"))
	sort.Strings(dateien)
	var chars []kv
	var fehler, warn []string
	for _, d := range dateien {
		name := strings.TrimSuffix(filepath.Base(d), ".json")
		if name == "_meta" {
			continue
		}
		if !keyRe.MatchString(name) {
			fehler = append(fehler, "Dateiname "+filepath.Base(d)+" ist kein gueltiger Charakter-Key")
			continue
		}
		if gueltig != nil && !gueltig.chars[name] {
			fehler = append(fehler, name+": Dateiname ist kein Charakter-Key aus charaktere.json (Tippfehler? Gross-/Kleinschreibung?)")
			continue
		}
		b, err := lesen(d)
		if err != nil {
			return err
		}
		if !json.Valid(b) {
			fehler = append(fehler, name+": ungueltiges JSON")
			continue
		}
		if _, err := objekt(b); err != nil {
			fehler = append(fehler, name+": "+err.Error())
			continue
		}
		var kompakt bytes.Buffer
		json.Compact(&kompakt, b)
		fe, wa := pruefeChar(name, kompakt.Bytes())
		fehler = append(fehler, fe...)
		warn = append(warn, wa...)
		chars = append(chars, kv{name, json.RawMessage(kompakt.Bytes())})
	}
	sort.Slice(chars, func(i, j int) bool { return chars[i].Key < chars[j].Key })
	for _, w := range warn {
		fmt.Println("WARNUNG", w)
	}
	if len(fehler) > 0 {
		for _, f := range fehler {
			fmt.Println("FEHLER", f)
		}
		return fmt.Errorf("%d Fehler in %s, nichts geschrieben", len(fehler), quelle)
	}
	cb, _ := baue(chars)
	felder = append(felder, kv{"chars", cb})
	roh, _ := baue(felder)
	s, err := schoen(roh)
	if err != nil {
		return err
	}
	if err := schreiben(datei, s); err != nil {
		return err
	}
	fmt.Printf("%s -> %s: %d Charaktere\n", quelle, datei, len(chars))
	return nil
}

func alle(quellen, meta string) error {
	if err := ladeSchluessel(filepath.Dir(filepath.Clean(meta))); err != nil {
		return err
	}
	n := 0
	var fehlerListe []string
	erzeugt := map[string]bool{}
	qs, _ := filepath.Glob(filepath.Join(quellen, "*"))
	for _, q := range qs {
		if st, err := os.Stat(q); err != nil || !st.IsDir() || strings.HasPrefix(filepath.Base(q), "_") {
			continue
		}
		vs, _ := filepath.Glob(filepath.Join(q, "*"))
		for _, v := range vs {
			if st, err := os.Stat(v); err != nil || !st.IsDir() {
				continue
			}
			ziel := filepath.Join(meta, filepath.Base(q), "meta-"+filepath.Base(v)+".json")
			if err := zusammenfuehren(v, ziel); err != nil {
				fehlerListe = append(fehlerListe, err.Error())
				continue
			}
			erzeugt[filepath.Base(q)+"/meta-"+filepath.Base(v)+".json"] = true
			n++
		}
	}
	if n == 0 && len(fehlerListe) == 0 {
		return fmt.Errorf("keine Quellordner unter %s gefunden (erwartet: <quelle>/<version>/)", quellen)
	}
	// Abgleich mit index.json (in beide Richtungen)
	if ib, err := lesen(filepath.Join(meta, "index.json")); err != nil {
		fmt.Println("HINWEIS: index.json nicht gefunden, Abgleich uebersprungen")
	} else {
		var idx struct {
			Quellen []struct {
				ID        string `json:"id"`
				Ordner    string `json:"ordner"`
				Versionen []struct {
					Datei string `json:"datei"`
				} `json:"versionen"`
			} `json:"quellen"`
		}
		if err := json.Unmarshal(ib, &idx); err != nil {
			return fmt.Errorf("index.json: %w", err)
		}
		gelistet := map[string]bool{}
		for _, q := range idx.Quellen {
			ordner := q.Ordner
			if ordner == "" {
				ordner = q.ID
			}
			for _, v := range q.Versionen {
				gelistet[ordner+"/"+v.Datei] = true
				if _, err := os.Stat(filepath.Join(meta, ordner, v.Datei)); err != nil {
					fmt.Printf("WARNUNG index.json nennt %s/%s, die Datei fehlt\n", ordner, v.Datei)
				}
			}
		}
		for e := range erzeugt {
			if !gelistet[e] {
				fmt.Printf("WARNUNG %s wurde gebaut, steht aber nicht in index.json. Der Planer zeigt sie erst, wenn sie dort eingetragen ist (Vorlage: Befehl neueversion).\n", e)
			}
		}
	}
	if len(fehlerListe) > 0 {
		return fmt.Errorf("%s", strings.Join(fehlerListe, "\n"))
	}
	return nil
}

// ---------- Hilfsbefehle ----------

func versionsKey(v string) []int {
	var r []int
	for _, t := range strings.Split(v, ".") {
		n := 0
		fmt.Sscanf(t, "%d", &n)
		r = append(r, n)
	}
	return r
}

func versionKleiner(a, b string) bool {
	x, y := versionsKey(a), versionsKey(b)
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}

var versionRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)

// fehlt listet je Quelle und Version die Charaktere aus charaktere.json, fuer die es noch keine Datei gibt.
func fehlt(quellen, daten string) error {
	if err := ladeSchluessel(daten); err != nil {
		return err
	}
	if gueltig == nil {
		return fmt.Errorf("charaktere.json nicht gefunden in %s", daten)
	}
	alle := make([]string, 0, len(gueltig.chars))
	for k := range gueltig.chars {
		if k == "Aether" || k == "Lumine" {
			continue // Hauptfigur: die Quellen fuehren sie nur als TravelerAnemo, TravelerGeo usw.
		}
		alle = append(alle, k)
	}
	sort.Strings(alle)
	qs, _ := filepath.Glob(filepath.Join(quellen, "*"))
	for _, q := range qs {
		if st, err := os.Stat(q); err != nil || !st.IsDir() || strings.HasPrefix(filepath.Base(q), "_") {
			continue
		}
		vs, _ := filepath.Glob(filepath.Join(q, "*"))
		for _, v := range vs {
			if st, err := os.Stat(v); err != nil || !st.IsDir() {
				continue
			}
			var fehlen []string
			for _, k := range alle {
				if _, err := os.Stat(filepath.Join(v, k+".json")); err != nil {
					fehlen = append(fehlen, k)
				}
			}
			da := len(alle) - len(fehlen)
			fmt.Printf("%s/%s: %d von %d Charakteren vorhanden, %d fehlen\n", filepath.Base(q), filepath.Base(v), da, len(alle), len(fehlen))
			if len(fehlen) > 0 {
				fmt.Println("  " + strings.Join(fehlen, ", "))
			}
		}
	}
	fmt.Println("Aether und Lumine werden nicht gezaehlt: Die Quellen fuehren die Hauptfigur als TravelerAnemo, TravelerGeo usw.")
	fmt.Println("Hinweis: Eine neuere Version darf Charaktere weglassen, dann gilt automatisch die aeltere Version (Fallback).")
	return nil
}

const skelett = `{
 "waffen": [],
 "sets": [],
 "hauptwerte": {
  "sands": [],
  "goblet": [],
  "circlet": []
 },
 "nebenwerte": [],
 "talente": [1, 9, 9],
 "krit_wert": null,
 "hinweis": "",
 "notiz": "TODO"
}
`

// neu legt eine Charakter-Datei mit leerem Geruest an.
func neu(quellen, daten, quelle, version, key string) error {
	if err := ladeSchluessel(daten); err != nil {
		return err
	}
	if gueltig != nil && !gueltig.chars[key] {
		return fmt.Errorf("%q steht nicht in charaktere.json. Zuerst den Charakter in die Stammdaten aufnehmen (siehe app/KI-Rezepte.md, Rezept 1)", key)
	}
	ordner := filepath.Join(quellen, quelle, version)
	if _, err := os.Stat(filepath.Join(ordner, "_meta.json")); err != nil {
		return fmt.Errorf("%s/_meta.json fehlt. Erst anlegen mit: go run ./tools/metawerk neueversion %s %s", ordner, quelle, version)
	}
	pfad := filepath.Join(ordner, key+".json")
	if _, err := os.Stat(pfad); err == nil {
		return fmt.Errorf("%s gibt es schon, nichts ueberschrieben", pfad)
	}
	if err := schreiben(pfad, []byte(skelett)); err != nil {
		return err
	}
	fmt.Println("Angelegt:", pfad)
	fmt.Println("Jetzt ausfuellen (waffen, sets, hauptwerte, nebenwerte, talente, krit_wert, notiz), dann: go run ./tools/metawerk alle")
	return nil
}

// neueversion legt meta-quellen/<quelle>/<version>/_meta.json an (Kopf aus der neuesten vorhandenen Version).
func neueversion(quellen, quelle, version string) error {
	if !versionRe.MatchString(version) {
		return fmt.Errorf("Version %q ist ungueltig (erwartet z. B. 7.4)", version)
	}
	if !keyRe.MatchString(quelle) && !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(quelle) {
		return fmt.Errorf("Quelle %q ist ungueltig", quelle)
	}
	ziel := filepath.Join(quellen, quelle, version)
	if _, err := os.Stat(ziel); err == nil {
		return fmt.Errorf("%s gibt es schon", ziel)
	}
	vs, _ := filepath.Glob(filepath.Join(quellen, quelle, "*"))
	neueste := ""
	for _, v := range vs {
		if st, err := os.Stat(filepath.Join(v, "_meta.json")); err != nil || st.IsDir() {
			continue
		}
		b := filepath.Base(v)
		if neueste == "" || versionKleiner(neueste, b) {
			neueste = b
		}
	}
	if neueste == "" {
		vorl := filepath.Join(quellen, "_vorlage", "_meta.json")
		if _, err := os.Stat(vorl); err != nil {
			return fmt.Errorf("weder eine vorhandene Version von %s noch %s gefunden", quelle, vorl)
		}
		neueste = "_vorlage"
		vs = []string{filepath.Join(quellen, "_vorlage")}
	}
	mb, err := lesen(filepath.Join(quellen, quelle, neueste, "_meta.json"))
	if neueste == "_vorlage" {
		mb, err = lesen(filepath.Join(quellen, "_vorlage", "_meta.json"))
	}
	if err != nil {
		return err
	}
	felder, err := objekt(mb)
	if err != nil {
		return err
	}
	for i := range felder {
		switch felder[i].Key {
		case "stand":
			felder[i].Val, _ = json.Marshal(version)
		case "quellen":
			felder[i].Val = json.RawMessage(`[]`)
		}
	}
	roh, _ := baue(felder)
	if err := schreibeSchoen(filepath.Join(ziel, "_meta.json"), roh); err != nil {
		return err
	}
	fmt.Println("Angelegt:", filepath.Join(ziel, "_meta.json"))
	fmt.Println("1. In", filepath.Join(ziel, "_meta.json"), `unter "quellen" die benutzten Seiten mit Abrufdatum eintragen.`)
	fmt.Println("2. In app/daten/meta/index.json bei der Quelle", quelle, "unter \"versionen\" GANZ OBEN einfuegen:")
	fmt.Printf("   {\"id\": \"%s\", \"datei\": \"meta-%s.json\", \"label\": \"%s (Stand TT.MM.JJJJ)\"},\n", version, version, version)
	fmt.Println("3. Charaktere anlegen mit: go run ./tools/metawerk neu", quelle, version, "<CharaktersKey>")
	return nil
}

func ordnerArgs(a []string, vonn int) (quellen, daten string) {
	quellen, daten = "meta-quellen", filepath.Join("app", "daten")
	if len(a) > vonn {
		quellen = a[vonn]
	}
	if len(a) > vonn+1 {
		daten = a[vonn+1]
	}
	return
}

func main() {
	a := os.Args[1:]
	var err error
	hilfe := func() {
		fmt.Println(`Aufruf (im Projektordner):
  go run ./tools/metawerk fehlt
  go run ./tools/metawerk neu <quelle> <version> <CharaktersKey>
  go run ./tools/metawerk neueversion <quelle> <version>
  go run ./tools/metawerk alle
Selten: teilen <meta-datei.json> <zielordner> | zusammenfuehren <quellordner> <meta-datei.json>
Optional am Ende zwei Ordner: <meta-quellen> <app/daten> (Standard: meta-quellen und app/daten)`)
		os.Exit(2)
	}
	if len(a) == 0 {
		hilfe()
	}
	switch a[0] {
	case "teilen":
		if len(a) != 3 {
			hilfe()
		}
		err = teilen(a[1], a[2])
	case "zusammenfuehren":
		if len(a) != 3 {
			hilfe()
		}
		err = zusammenfuehren(a[1], a[2])
	case "alle":
		q, d := ordnerArgs(a, 1)
		err = alle(q, filepath.Join(d, "meta"))
	case "fehlt":
		q, d := ordnerArgs(a, 1)
		err = fehlt(q, d)
	case "neu":
		if len(a) < 4 {
			hilfe()
		}
		q, d := ordnerArgs(a, 4)
		err = neu(q, d, a[1], a[2], a[3])
	case "neueversion":
		if len(a) < 3 {
			hilfe()
		}
		q, _ := ordnerArgs(a, 3)
		err = neueversion(q, a[1], a[2])
	default:
		hilfe()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		os.Exit(1)
	}
}
