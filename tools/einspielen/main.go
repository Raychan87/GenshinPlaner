// einspielen: traegt neue Charaktere, Waffen, Artefakt-Sets und Items aus EINER kleinen Datei
// in alle passenden Stammdaten-Dateien von app/daten/ ein. So muss man nie mehrere grosse JSON-Dateien von Hand bearbeiten.
//
// Aufruf im Projektordner (dort wo go.mod und app/ liegen):
//
//	go run ./tools/einspielen neu/meine-aenderung.json            prueft und schreibt
//	go run ./tools/einspielen -trocken neu/meine-aenderung.json   nur pruefen, nichts schreiben
//
// Aufbau der Eingabedatei und Beispiele: app/KI-Rezepte.md.
// Nur Standardbibliothek. Bestehende Eintraege bleiben Zeichen fuer Zeichen unveraendert, neue Eintraege kommen ans Ende
// des jeweiligen Abschnitts. Gibt es einen Key schon, bricht das Programm ab (ausser "ersetzen": true).
// Bei jedem Fehler wird NICHTS geschrieben.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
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

// abschnitt: Name in der Eingabedatei -> Datei in app/daten und Abschnitt darin
var abschnitte = []struct{ name, datei, feld string }{
	{"items", "materialien.json", "mats"},
	{"items_herkunft", "materialien.json", "herkunft"},
	{"charaktere", "charaktere.json", "chars"},
	{"waffen", "waffen.json", "weapons"},
	{"sets", "artefakte.json", "sets"},
	{"grundwerte_charaktere", "grundwerte.json", "chars"},
	{"grundwerte_waffen", "grundwerte.json", "weapons"},
	{"rollen", "rollen.json", "chars"},
	{"waffen_herkunft", "herkunft.json", "weapons"},
	{"waffen_hinweise", "herkunft.json", "hinweise"},
	{"set_bonus", "werte.json", "set2all"},
	{"teameffekte", "teameffekte.json", "chars"},
}

// listen: Name in der Eingabedatei -> Liste, an die angehaengt wird
var listen = []struct{ name, datei, feld string }{
	{"ketten", "materialien.json", "chains"},
	{"wochenboss", "materialien.json", "weekly"},
}

var fehler []string

func f(format string, a ...any) { fehler = append(fehler, fmt.Sprintf(format, a...)) }

func lesen(pfad string) ([]byte, error) {
	b, err := os.ReadFile(pfad)
	if err != nil {
		return nil, err
	}
	return bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}), nil
}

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

func quote(s string) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.Encode(s)
	return bytes.TrimRight(buf.Bytes(), "\n")
}

func baue(felder []kv) []byte {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, x := range felder {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(quote(x.Key))
		buf.WriteByte(':')
		buf.Write(x.Val)
	}
	buf.WriteByte('}')
	return buf.Bytes()
}

func baueListe(l []json.RawMessage) []byte {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, x := range l {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(x)
	}
	buf.WriteByte(']')
	return buf.Bytes()
}

// kompaktPy: kompakter JSON-Text mit ", " und ": " wie Pythons json.dumps ohne indent (so ist grundwerte.json gespeichert).
func kompaktPy(b []byte) []byte {
	var c bytes.Buffer
	json.Compact(&c, b)
	in := c.Bytes()
	var out bytes.Buffer
	str := false
	for i := 0; i < len(in); i++ {
		ch := in[i]
		out.WriteByte(ch)
		if str {
			if ch == '\\' && i+1 < len(in) {
				i++
				out.WriteByte(in[i])
			} else if ch == '"' {
				str = false
			}
			continue
		}
		switch ch {
		case '"':
			str = true
		case ',', ':':
			out.WriteByte(' ')
		}
	}
	return out.Bytes()
}

// formatiere schreibt so, wie die Originaldatei gespeichert war (einzeilig oder 1 Leerzeichen Einrueckung, Zeilenende am Ende wie vorher)
func formatiere(orig []byte, neu []byte) []byte {
	o := bytes.TrimRight(orig, "\r\n")
	endNL := len(o) != len(orig)
	var out []byte
	if !bytes.Contains(o, []byte("\n")) {
		out = kompaktPy(neu)
	} else {
		var buf bytes.Buffer
		json.Indent(&buf, neu, "", " ")
		out = buf.Bytes()
	}
	if endNL {
		out = append(out, '\n')
	}
	return out
}

type datei struct {
	pfad   string
	orig   []byte
	felder []kv
	geaend bool
}

var dateien = map[string]*datei{}
var daten string

func ladeDatei(name string) *datei {
	if d, ok := dateien[name]; ok {
		return d
	}
	pfad := filepath.Join(daten, name)
	b, err := lesen(pfad)
	if err != nil {
		f("%s: nicht lesbar (%v)", name, err)
		dateien[name] = &datei{pfad: pfad}
		return dateien[name]
	}
	if bytes.Contains(b, []byte("\r\n")) {
		f("%s: hat Windows-Zeilenenden (CRLF). Erst auf LF umstellen, sonst entstehen riesige Aenderungen in Git.", name)
	}
	fe, err := objekt(b)
	if err != nil {
		f("%s: kein gueltiges JSON-Objekt (%v)", name, err)
	}
	d := &datei{pfad: pfad, orig: b, felder: fe}
	dateien[name] = d
	return d
}

func (d *datei) index(feld string) int {
	for i, x := range d.felder {
		if x.Key == feld {
			return i
		}
	}
	return -1
}

func (d *datei) unterObjekt(feld string) ([]kv, bool) {
	i := d.index(feld)
	if i < 0 {
		return nil, false
	}
	o, err := objekt(d.felder[i].Val)
	if err != nil {
		f("%s: Abschnitt %q ist kein Objekt (%v)", filepath.Base(d.pfad), feld, err)
		return nil, false
	}
	return o, true
}

func (d *datei) setzeObjekt(feld string, o []kv) {
	i := d.index(feld)
	d.felder[i].Val = baue(o)
	d.geaend = true
}

// ---------- Pruefungen der Eintraege ----------

type M = map[string]any

func parse(raw json.RawMessage) any {
	var v any
	json.Unmarshal(raw, &v)
	return v
}

func asMap(v any) M      { m, _ := v.(M); return m }
func asList(v any) []any { l, _ := v.([]any); return l }
func asStr(v any) string { s, _ := v.(string); return s }

func zahl(v any) (float64, bool) { x, ok := v.(float64); return x, ok }

var elemente = map[string]bool{"Pyro": true, "Hydro": true, "Anemo": true, "Electro": true, "Dendro": true, "Cryo": true, "Geo": true}
var waffentypen = map[string]bool{"S": true, "C": true, "P": true, "B": true, "K": true}
var herkunftArten = map[string]bool{"Monster": true, "Bossmonster": true, "Gebietssäuberung": true, "Domäne": true, "Sammelitem": true, "Sonstiges": true}

type bekannt map[string]map[string]bool // "items" -> keys (vorhanden + neu)

func main() {
	trocken := flag.Bool("trocken", false, "nur pruefen, nichts schreiben")
	app := flag.String("app", "app", "Ordner mit GenshinPlaner.html")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Println("Aufruf: go run ./tools/einspielen [-trocken] neu/meine-aenderung.json")
		os.Exit(2)
	}
	daten = filepath.Join(*app, "daten")
	eb, err := lesen(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		os.Exit(1)
	}
	eingabe, err := objekt(eb)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER: Eingabedatei ist kein gueltiges JSON-Objekt:", err)
		os.Exit(1)
	}
	ersetzen := false
	bekannteAbschnitte := map[string]bool{"_info": true, "ersetzen": true, "talente": true}
	for _, a := range abschnitte {
		bekannteAbschnitte[a.name] = true
	}
	for _, l := range listen {
		bekannteAbschnitte[l.name] = true
	}
	neu := map[string][]kv{}
	neueListen := map[string][]json.RawMessage{}
	for _, x := range eingabe {
		if !bekannteAbschnitte[x.Key] {
			f("Unbekannter Abschnitt %q in der Eingabedatei. Erlaubt: %s", x.Key, erlaubteNamen())
			continue
		}
		switch x.Key {
		case "_info":
		case "ersetzen":
			json.Unmarshal(x.Val, &ersetzen)
		case "ketten", "wochenboss":
			var l []json.RawMessage
			if err := json.Unmarshal(x.Val, &l); err != nil {
				f("%s: muss eine Liste von Listen sein", x.Key)
			}
			neueListen[x.Key] = l
		default:
			o, err := objekt(x.Val)
			if err != nil {
				f("%s: muss ein Objekt {Key: Eintrag} sein (%v)", x.Key, err)
				continue
			}
			neu[x.Key] = o
		}
	}

	// vorhandene Keys je Abschnitt laden
	vorhanden := map[string]map[string]bool{}
	for _, a := range abschnitte {
		d := ladeDatei(a.datei)
		o, ok := d.unterObjekt(a.feld)
		if !ok && d.orig != nil {
			f("%s: Abschnitt %q fehlt", a.datei, a.feld)
		}
		m := map[string]bool{}
		for _, x := range o {
			m[x.Key] = true
		}
		vorhanden[a.name] = m
	}
	talenteVorhanden := func(k string) bool { _, err := os.Stat(filepath.Join(daten, "talente", k+".json")); return err == nil }

	// Alle Keys, die nach dem Einspielen existieren
	nachher := func(name string) map[string]bool {
		m := map[string]bool{}
		for k := range vorhanden[name] {
			m[k] = true
		}
		for _, x := range neu[name] {
			m[x.Key] = true
		}
		return m
	}
	items, chars, waffen, sets := nachher("items"), nachher("charaktere"), nachher("waffen"), nachher("sets")

	// Duplikate und Key-Schreibweise
	for _, a := range abschnitte {
		for _, x := range neu[a.name] {
			if !keyRe.MatchString(x.Key) {
				f("%s: Key %q ist ungueltig (nur Buchstaben, Ziffern, _ ; ohne Leerzeichen, Bindestrich, Apostroph)", a.name, x.Key)
			}
			if vorhanden[a.name][x.Key] && !ersetzen {
				f("%s: %q gibt es schon. Nichts ueberschrieben. Wirklich ersetzen: \"ersetzen\": true in die Eingabedatei.", a.name, x.Key)
			}
		}
	}
	talente := map[string]json.RawMessage{}
	for _, x := range eingabe {
		if x.Key != "talente" {
			continue
		}
		o, err := objekt(x.Val)
		if err != nil {
			f("talente: muss ein Objekt {CharaktersKey: {...}} sein")
			continue
		}
		for _, t := range o {
			if !keyRe.MatchString(t.Key) {
				f("talente: Key %q ungueltig", t.Key)
			}
			if talenteVorhanden(t.Key) && !ersetzen {
				f("talente: %s.json gibt es schon (ersetzen: true noetig)", t.Key)
			}
			var m M
			json.Unmarshal(t.Val, &m)
			for _, fl := range []string{"auto", "skill", "burst", "passiv", "kons"} {
				if m[fl] == nil {
					f("talente.%s: Feld %q fehlt", t.Key, fl)
				}
			}
			if !chars[t.Key] {
				f("talente.%s: Charakter %q steht weder in charaktere.json noch in der Eingabedatei", t.Key, t.Key)
			}
			talente[t.Key] = t.Val
		}
	}

	// Inhalt der Eintraege
	pruefProf := func(wo string, p M, einzel []string, ketten map[string]int) {
		for _, fl := range einzel {
			if s := asStr(p[fl]); s == "" {
				f("%s: prof.%s fehlt", wo, fl)
			} else if !items[s] {
				f("%s: prof.%s = %q ist kein bekanntes Item (zuerst unter \"items\" anlegen)", wo, fl, s)
			}
		}
		for fl, n := range ketten {
			l := asList(p[fl])
			if len(l) != n {
				f("%s: prof.%s muss %d Item-Keys haben, hat %d", wo, fl, n, len(l))
			}
			for _, e := range l {
				if s := asStr(e); !items[s] {
					f("%s: prof.%s: %q ist kein bekanntes Item", wo, fl, s)
				}
			}
		}
	}
	for _, x := range neu["charaktere"] {
		c := asMap(parse(x.Val))
		wo := "charaktere." + x.Key
		for _, fl := range []string{"de", "el", "icon", "wt"} {
			if asStr(c[fl]) == "" {
				f("%s: Feld %q fehlt", wo, fl)
			}
		}
		if !elemente[asStr(c["el"])] {
			f("%s: el muss Pyro, Hydro, Anemo, Electro, Dendro, Cryo oder Geo sein (englisch, Electro mit c)", wo)
		}
		if !waffentypen[asStr(c["wt"])] {
			f("%s: wt muss S, C, P, B oder K sein", wo)
		}
		if r, ok := zahl(c["rar"]); !ok || (r != 4 && r != 5) {
			f("%s: rar muss 4 oder 5 sein", wo)
		}
		p := asMap(c["prof"])
		if p == nil {
			f("%s: prof fehlt", wo)
		} else {
			einzel := []string{"spec", "boss", "weekly"}
			if strings.HasPrefix(x.Key, "Traveler") {
				einzel = []string{"spec", "weekly"}    // Reisende brauchen keinen Boss-Drop
				for i, s := range asList(p["books"]) { // 3 Buchserien mit je 3 Items, nach Talentstufe im Wechsel
					if l := asList(s); len(l) != 3 {
						f("%s: prof.books[%d] muss 3 Item-Keys haben", wo, i)
					} else {
						for _, e := range l {
							if !items[asStr(e)] {
								f("%s: prof.books: %q ist kein bekanntes Item", wo, asStr(e))
							}
						}
					}
				}
				if p["books"] != nil && len(asList(p["books"])) != 3 {
					f("%s: prof.books muss genau 3 Serien enthalten", wo)
				}
				for _, e := range asList(p["tcom"]) {
					if !items[asStr(e)] {
						f("%s: prof.tcom: %q ist kein bekanntes Item", wo, asStr(e))
					}
				}
			}
			pruefProf(wo, p, einzel, map[string]int{"gem": 4, "com": 3, "book": 3})
		}
		for _, fl := range []string{"k3", "k5"} {
			if s := asStr(c[fl]); s != "" && s != "auto" && s != "skill" && s != "burst" {
				f("%s: %s muss auto, skill oder burst sein", wo, fl)
			}
		}
	}
	for _, x := range neu["waffen"] {
		w := asMap(parse(x.Val))
		wo := "waffen." + x.Key
		for _, fl := range []string{"de", "type", "icon"} {
			if asStr(w[fl]) == "" {
				f("%s: Feld %q fehlt", wo, fl)
			}
		}
		if !waffentypen[asStr(w["type"])] {
			f("%s: type muss S, C, P, B oder K sein", wo)
		}
		if r, ok := zahl(w["rar"]); !ok || r < 1 || r > 5 {
			f("%s: rar muss 1 bis 5 sein", wo)
		}
		if p := asMap(w["prof"]); p != nil {
			pruefProf(wo, p, nil, map[string]int{"dom": 4, "elite": 3, "com": 3})
		} else if len(asList(w["pruefen_ignorieren"])) == 0 {
			f("%s: prof fehlt (dom 4, elite 3, com 3 Items). Ausnahme nur mit pruefen_ignorieren und pruefen_grund", wo)
		}
	}
	for _, x := range neu["sets"] {
		s := asMap(parse(x.Val))
		wo := "sets." + x.Key
		for _, fl := range []string{"de", "icon"} {
			if asStr(s[fl]) == "" {
				f("%s: Feld %q fehlt", wo, fl)
			}
		}
		if r, ok := zahl(s["rar"]); !ok || r < 3 || r > 5 {
			f("%s: rar muss 3 bis 5 sein", wo)
		}
		if nk, _ := s["nurKrone"].(bool); !nk {
			if asStr(s["b2"]) == "" || asStr(s["b4"]) == "" {
				f("%s: b2 und b4 (deutscher Bonus-Text) fehlen", wo)
			}
		}
	}
	for _, x := range neu["items"] {
		l := asList(parse(x.Val))
		if len(l) != 3 || asStr(l[0]) == "" {
			f("items.%s: Format [\"Deutscher Name\", Seltenheit, ID]", x.Key)
			continue
		}
		if _, ok := zahl(l[1]); !ok {
			f("items.%s: Seltenheit muss eine Zahl sein", x.Key)
		}
		if _, ok := zahl(l[2]); !ok {
			f("items.%s: ID muss eine Zahl sein (yatta-Material-ID)", x.Key)
		}
	}
	for _, x := range neu["items_herkunft"] {
		h := asMap(parse(x.Val))
		if !items[x.Key] {
			f("items_herkunft.%s: Item gibt es nicht (zuerst unter \"items\")", x.Key)
		}
		if !herkunftArten[asStr(h["art"])] || asStr(h["text"]) == "" {
			f("items_herkunft.%s: Format {\"art\": Monster|Bossmonster|Gebietssäuberung|Domäne|Sammelitem|Sonstiges, \"text\": \"...\"}", x.Key)
		}
	}
	for _, x := range neu["grundwerte_charaktere"] {
		g := asMap(parse(x.Val))
		wo := "grundwerte_charaktere." + x.Key
		if !chars[x.Key] {
			f("%s: Charakter gibt es nicht", wo)
		}
		if len(asList(g["base"])) != 3 || len(asList(g["curve"])) != 3 || asStr(g["asc"]) == "" {
			f("%s: base (3 Zahlen), curve (3 Kurven-Namen) und asc (Stat-Key) noetig", wo)
		}
		p := asList(g["promo"])
		if len(p) != 7 {
			f("%s: promo braucht 7 Zeilen [LP, ANG, VTD, Bonus]", wo)
		}
		for _, z := range p {
			if len(asList(z)) != 4 {
				f("%s: jede promo-Zeile braucht 4 Zahlen", wo)
				break
			}
		}
	}
	for _, x := range neu["grundwerte_waffen"] {
		g := asMap(parse(x.Val))
		wo := "grundwerte_waffen." + x.Key
		if !waffen[x.Key] {
			f("%s: Waffe gibt es nicht", wo)
		}
		if len(asList(g["atk"])) != 2 || len(asList(g["promo"])) == 0 {
			f("%s: atk [Grundwert, Kurve] und promo (Liste) noetig", wo)
		}
	}
	for _, x := range neu["rollen"] {
		r := asMap(parse(x.Val))
		if !chars[x.Key] {
			f("rollen.%s: Charakter gibt es nicht", x.Key)
		}
		if len(asList(r["rollen"])) == 0 {
			f("rollen.%s: rollen (Liste) fehlt", x.Key)
		}
		if s := asStr(r["skaliert"]); s != "atk" && s != "hp" && s != "def" && s != "em" {
			f("rollen.%s: skaliert muss atk, hp, def oder em sein", x.Key)
		}
	}
	// erlaubte Herkunfts-Kategorien aus herkunft.json
	kats := map[string]bool{}
	if d := ladeDatei("herkunft.json"); d.orig != nil {
		if i := d.index("labels"); i >= 0 {
			var m map[string]any
			json.Unmarshal(d.felder[i].Val, &m)
			for k := range m {
				kats[k] = true
			}
		}
	}
	for _, x := range neu["waffen_herkunft"] {
		if !waffen[x.Key] {
			f("waffen_herkunft.%s: Waffe gibt es nicht", x.Key)
		}
		var s string
		json.Unmarshal(x.Val, &s)
		if len(kats) > 0 && !kats[s] {
			f("waffen_herkunft.%s: %q ist keine Kategorie (erlaubt: %s)", x.Key, s, namen(kats))
		}
	}
	for _, x := range neu["waffen_hinweise"] {
		if !waffen[x.Key] {
			f("waffen_hinweise.%s: Waffe gibt es nicht", x.Key)
		}
	}
	for _, x := range neu["set_bonus"] {
		if !sets[x.Key] {
			f("set_bonus.%s: Set gibt es nicht", x.Key)
		}
		v := parse(x.Val)
		if v != nil {
			l := asList(v)
			if len(l) != 2 || asStr(l[0]) == "" {
				f("set_bonus.%s: entweder null oder [\"stat\", Zahl]", x.Key)
			} else if _, ok := zahl(l[1]); !ok {
				f("set_bonus.%s: zweiter Wert muss eine Zahl sein", x.Key)
			}
		}
	}
	for _, x := range neu["teameffekte"] {
		if !chars[x.Key] {
			f("teameffekte.%s: Charakter gibt es nicht", x.Key)
		}
		for _, e := range asList(parse(x.Val)) {
			m := asMap(e)
			if asStr(m["tag"]) == "" || asStr(m["text"]) == "" || asStr(m["art"]) == "" {
				f("teameffekte.%s: jeder Eintrag braucht tag, quelle, art und text", x.Key)
				break
			}
		}
	}
	for _, kk := range []string{"ketten", "wochenboss"} {
		n := 3
		if kk == "ketten" {
			n = 0
		}
		for _, raw := range neueListen[kk] {
			l := asList(parse(raw))
			if len(l) == 0 || (n > 0 && len(l) != n) {
				f("%s: jede Kette ist eine Liste von Item-Keys (Wochenboss: genau 3)", kk)
			}
			for _, e := range l {
				if !items[asStr(e)] {
					f("%s: %q ist kein bekanntes Item", kk, asStr(e))
				}
			}
		}
	}

	if len(fehler) > 0 {
		sort.Strings(fehler)
		for _, e := range fehler {
			fmt.Println("FEHLER", e)
		}
		fmt.Printf("\n%d Fehler, nichts geschrieben.\n", len(fehler))
		os.Exit(1)
	}

	// Einfuegen
	zaehler := map[string]int{}
	for _, a := range abschnitte {
		if len(neu[a.name]) == 0 {
			continue
		}
		d := ladeDatei(a.datei)
		o, _ := d.unterObjekt(a.feld)
		for _, x := range neu[a.name] {
			var c bytes.Buffer
			json.Compact(&c, x.Val)
			ersetztStelle := -1
			for i := range o {
				if o[i].Key == x.Key {
					ersetztStelle = i
				}
			}
			if ersetztStelle >= 0 {
				o[ersetztStelle].Val = c.Bytes()
			} else {
				o = append(o, kv{x.Key, c.Bytes()})
			}
			zaehler[a.name]++
		}
		d.setzeObjekt(a.feld, o)
	}
	for _, l := range listen {
		neue := neueListen[l.name]
		if len(neue) == 0 {
			continue
		}
		d := ladeDatei(l.datei)
		i := d.index(l.feld)
		var alt []json.RawMessage
		json.Unmarshal(d.felder[i].Val, &alt)
		have := map[string]bool{}
		for _, a := range alt {
			have[string(compact(a))] = true
		}
		for _, n := range neue {
			c := compact(n)
			if have[string(c)] {
				continue
			}
			alt = append(alt, c)
			zaehler[l.name]++
		}
		d.felder[i].Val = baueListe(alt)
		d.geaend = true
	}

	// Ausgabe
	if *trocken {
		fmt.Println("Trockenlauf: alles in Ordnung, nichts geschrieben.")
	} else {
		var namenSort []string
		for n := range dateien {
			namenSort = append(namenSort, n)
		}
		sort.Strings(namenSort)
		for _, n := range namenSort {
			d := dateien[n]
			if !d.geaend {
				continue
			}
			if err := os.WriteFile(d.pfad+".tmp", formatiere(d.orig, baue(d.felder)), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "FEHLER beim Schreiben:", err)
				os.Exit(1)
			}
		}
		for _, n := range namenSort {
			d := dateien[n]
			if d.geaend {
				if err := os.Rename(d.pfad+".tmp", d.pfad); err != nil {
					fmt.Fprintln(os.Stderr, "FEHLER:", err)
					os.Exit(1)
				}
			}
		}
		var tk []string
		for k := range talente {
			tk = append(tk, k)
		}
		sort.Strings(tk)
		for _, k := range tk {
			if err := os.MkdirAll(filepath.Join(daten, "talente"), 0o755); err != nil {
				fmt.Fprintln(os.Stderr, "FEHLER:", err)
				os.Exit(1)
			}
			var c bytes.Buffer
			json.Compact(&c, talente[k])
			if err := os.WriteFile(filepath.Join(daten, "talente", k+".json"), c.Bytes(), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "FEHLER:", err)
				os.Exit(1)
			}
			zaehler["talente"]++
		}
	}
	var z []string
	for k, v := range zaehler {
		z = append(z, fmt.Sprintf("%s: %d", k, v))
	}
	sort.Strings(z)
	fmt.Println("Eingetragen:", strings.Join(z, ", "))
	fmt.Println("Als Naechstes: go run ./tools/pruefen")
}

func compact(b []byte) []byte {
	var c bytes.Buffer
	json.Compact(&c, b)
	return c.Bytes()
}

func namen(m map[string]bool) string {
	var l []string
	for k := range m {
		l = append(l, k)
	}
	sort.Strings(l)
	return strings.Join(l, ", ")
}

func erlaubteNamen() string {
	var l []string
	for _, a := range abschnitte {
		l = append(l, a.name)
	}
	for _, x := range listen {
		l = append(l, x.name)
	}
	l = append(l, "talente", "ersetzen", "_info")
	return strings.Join(l, ", ")
}
