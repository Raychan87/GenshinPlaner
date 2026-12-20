// Prüft die Datenbank des Planers auf Vollständigkeit und Tippfehler (Keys, Verweise, Pflichtfelder).
// Aufruf im Projektordner:   go run ./tools/pruefen            (prüft ./app)
//
//	go run ./tools/pruefen -app pfad  (anderer Ordner mit GenshinPlaner.html)
//
// Rückgabe: 0 = keine Fehler (Warnungen sind erlaubt), 1 = Fehler.
// Eine KI führt das nach jedem Daten-Update aus (siehe KI-Vorlage-Patch-Update.md).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type M = map[string]any

var data string
var errs, warns []string

func e(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
func w(f string, a ...any) { warns = append(warns, fmt.Sprintf(f, a...)) }

func load(rel string) M {
	b, err := os.ReadFile(filepath.Join(data, rel))
	if err != nil {
		e("%s: nicht lesbar (%v)", rel, err)
		return M{}
	}
	var m M
	if err := json.Unmarshal(b, &m); err != nil {
		e("%s: kein gültiges JSON (%v)", rel, err)
		return M{}
	}
	return m
}

func sub(m M, k string) M {
	if v, ok := m[k].(map[string]any); ok {
		return v
	}
	return M{}
}
func str(m M, k string) string { s, _ := m[k].(string); return s }
func list(v any) []any         { l, _ := v.([]any); return l }
func keys(m M) []string {
	r := make([]string, 0, len(m))
	for k := range m {
		r = append(r, k)
	}
	sort.Strings(r)
	return r
}

// ign: Eintrag hat "pruefen_ignorieren": ["prof","bild",...] (bekannte, begründete Ausnahme, Grund in "pruefen_grund")
func ign(m M, what string) bool {
	for _, x := range list(m["pruefen_ignorieren"]) {
		if x == what {
			return true
		}
	}
	return false
}

func exists(rel string) bool { _, err := os.Stat(filepath.Join(data, rel)); return err == nil }

func main() {
	app := flag.String("app", "app", "Ordner mit GenshinPlaner.html")
	flag.Parse()
	data = filepath.Join(*app, "daten")

	chars := sub(load("charaktere.json"), "chars")
	weps := sub(load("waffen.json"), "weapons")
	sets := sub(load("artefakte.json"), "sets")
	matsF := load("materialien.json")
	mats := sub(matsF, "mats")
	herk := sub(matsF, "herkunft")
	gw := load("grundwerte.json")
	gwC, gwW := sub(gw, "chars"), sub(gw, "weapons")
	rollen := sub(load("rollen.json"), "chars")
	werte := load("werte.json")
	set2 := sub(werte, "set2all")
	wherk := sub(load("herkunft.json"), "weapons")
	fx := sub(load("teameffekte.json"), "chars")
	_ = fx

	hasMat := func(k, wo string) {
		if _, ok := mats[k]; !ok {
			e("%s: Material „%s“ fehlt in materialien.json → mats", wo, k)
		}
	}
	checkProf := func(wo string, p M, one []string, many []string) {
		for _, f := range one {
			if s := str(p, f); s != "" {
				hasMat(s, wo+" prof."+f)
			}
		}
		for _, f := range many {
			for _, x := range list(p[f]) {
				if s, ok := x.(string); ok {
					hasMat(s, wo+" prof."+f)
				}
			}
		}
	}

	// Charaktere
	for _, k := range keys(chars) {
		c := sub(chars, k)
		wo := "Charakter " + k
		for _, f := range []string{"de", "el", "icon"} {
			if str(c, f) == "" {
				e("%s: Feld „%s“ fehlt", wo, f)
			}
		}
		if str(c, "wt") == "" && !strings.HasPrefix(k, "Traveler") {
			w("%s: Waffentyp „wt“ fehlt (S/C/P/B/K)", wo)
		}
		if _, ok := c["rar"]; !ok {
			w("%s: „rar“ fehlt", wo)
		}
		if strings.HasPrefix(k, "Traveler") {
			// Reisende: Farm-Profil ohne Boss; Talentbuecher wechseln nach Stufe zwischen 3 Serien (books), eigene Talent-Commons (tcom)
			if p := sub(c, "prof"); len(p) == 0 {
				w("%s: „prof“ fehlt, die ToDo-Liste rechnet für den Reisenden nichts", wo)
			} else {
				checkProf(wo, p, []string{"spec", "weekly"}, []string{"gem", "com", "book"})
				if bs := list(p["books"]); len(bs) != 3 {
					e("%s: prof.books braucht genau 3 Buchserien", wo)
				} else {
					for _, b := range bs {
						checkProf(wo, M{"x": b}, nil, []string{"x"})
					}
				}
				if len(list(p["tcom"])) != 3 {
					e("%s: prof.tcom braucht genau 3 Items (Talent-Commons)", wo)
				}
			}
			continue
		}
		if p := sub(c, "prof"); len(p) == 0 {
			e("%s: „prof“ (Farm-Profil) fehlt, die ToDo-Liste kann nicht rechnen", wo)
		} else {
			checkProf(wo, p, []string{"spec", "weekly", "boss"}, []string{"gem", "com", "book"})
		}
		if _, ok := gwC[k]; !ok {
			w("%s: fehlt in grundwerte.json → chars (Attribute und Charakter-Planer gehen für ihn nicht)", wo)
		}
		if _, ok := rollen[k]; !ok {
			w("%s: fehlt in rollen.json (keine Rolle/kein Index)", wo)
		}
		if !exists("talente/" + k + ".json") {
			w("%s: daten/talente/%s.json fehlt (Talent-Fenster leer)", wo, k)
		}
		if ic := str(c, "icon"); ic != "" && !exists("bilder/charaktere/"+ic+".png") {
			w("%s: Bild bilder/charaktere/%s.png fehlt (Planer lädt es aus dem Netz)", wo, ic)
		}
	}
	// Waffen
	for _, k := range keys(weps) {
		x := sub(weps, k)
		wo := "Waffe " + k
		for _, f := range []string{"de", "type", "icon"} {
			if str(x, f) == "" {
				e("%s: Feld „%s“ fehlt", wo, f)
			}
		}
		if _, ok := x["rar"]; !ok {
			e("%s: „rar“ fehlt", wo)
		}
		if p := sub(x, "prof"); len(p) == 0 {
			if !ign(x, "prof") {
				w("%s: „prof“ fehlt (ToDo kann Aufstiegsmaterial nicht rechnen)", wo)
			}
		} else {
			checkProf(wo, p, nil, []string{"dom", "elite", "com"})
		}
		if _, ok := gwW[k]; !ok {
			w("%s: fehlt in grundwerte.json → weapons (Planer nimmt 0 an)", wo)
		}
		if r, _ := x["rar"].(float64); r == 4 || r == 5 {
			if _, ok := wherk[k]; !ok && r == 4 {
				w("%s: keine Herkunft in herkunft.json (4★ ohne Eintrag = „nicht hinterlegt“)", wo)
			}
		}
		if ic := str(x, "icon"); ic != "" && !ign(x, "bild") && !exists("bilder/waffen/UI_EquipIcon_"+ic+".png") {
			w("%s: Bild fehlt lokal (Planer lädt es aus dem Netz)", wo)
		}
	}
	// Artefakt-Sets
	for _, k := range keys(sets) {
		x := sub(sets, k)
		wo := "Set " + k
		for _, f := range []string{"de", "icon"} {
			if str(x, f) == "" {
				e("%s: Feld „%s“ fehlt", wo, f)
			}
		}
		if nk, _ := x["nurKrone"].(bool); nk {
			continue // Gebets-Sets: nur ein Teil, kein 2er-Bonus
		}
		if str(x, "b2") == "" {
			w("%s: kein 2er-Bonus-Text „b2“", wo)
		}
		if _, ok := set2[k]; !ok {
			w("%s: fehlt in werte.json → set2all (Stat-Bonus als [\"stat\", Wert] oder null = kein rechenbarer Stat)", wo)
		}
	}
	// Materialien
	for _, k := range keys(mats) {
		m := list(mats[k])
		if len(m) < 3 {
			e("Material %s: Format muss [Name, Seltenheit, ID] sein", k)
			continue
		}
		if _, ok := herk[k]; !ok {
			w("Material %s: keine Herkunft in materialien.json → herkunft", k)
		}
	}
	for _, ch := range list(matsF["chains"]) {
		for _, x := range list(ch) {
			if s, ok := x.(string); ok {
				hasMat(s, "chains")
			}
		}
	}
	// Meta
	idx := load("meta/index.json")
	for _, qv := range list(idx["quellen"]) {
		qm, _ := qv.(map[string]any)
		qid, qdir := str(qm, "id"), str(qm, "ordner")
		if qid == "" {
			qid = qdir
		}
		if qdir == "" {
			qdir = qid
		}
		qstd := str(qm, "standard")
		qfound := false
		for _, v := range list(qm["versionen"]) {
			vm, _ := v.(map[string]any)
			id, f := str(vm, "id"), str(vm, "datei")
			if id == qstd {
				qfound = true
			}
			if f == "" || !exists("meta/"+qdir+"/"+f) {
				e("meta/index.json: Datei „%s/%s“ der Quelle %s Version %s fehlt", qdir, f, qid, id)
				continue
			}
			pruefeMetaDatei("meta/"+qdir+"/"+f, chars, weps, sets, werte)
		}
		if qstd != "" && !qfound {
			e("meta/index.json: „standard“ (%s) der Quelle %s steht nicht in der Versionsliste", qstd, qid)
		}
	}
	// KI-Teams
	kt := load("../ki-teams.json")
	for i, t := range list(kt["teams"]) {
		tm, _ := t.(map[string]any)
		for _, m := range list(tm["members"]) {
			if s, ok := m.(string); ok && s != "" && chars[s] == nil {
				e("ki-teams.json: Team %d („%s“) hat unbekannten Charakter „%s“", i+1, str(tm, "name"), s)
			}
		}
	}

	fmt.Printf("Charaktere %d · Waffen %d · Sets %d · Materialien %d\n", len(chars), len(weps), len(sets), len(mats))
	for _, s := range warns {
		fmt.Println("WARNUNG ", s)
	}
	for _, s := range errs {
		fmt.Println("FEHLER  ", s)
	}
	fmt.Printf("\n%d Fehler, %d Warnungen\n", len(errs), len(warns))
	if len(errs) > 0 {
		os.Exit(1)
	}
}

// Erlaubte Hauptwerte je Slot (wie in app/KI-Vorlage-Meta.md). Element-Schaden: <element>_dmg_ mit englischem Elementnamen.
var slotErlaubt = map[string][]string{
	"sands":   {"atk_", "hp_", "def_", "eleMas", "enerRech_"},
	"goblet":  {"pyro_dmg_", "hydro_dmg_", "cryo_dmg_", "electro_dmg_", "anemo_dmg_", "geo_dmg_", "dendro_dmg_", "physical_dmg_", "atk_", "hp_", "def_", "eleMas"},
	"circlet": {"critRate_", "critDMG_", "heal_", "atk_", "hp_", "def_", "eleMas"},
}

var metaCharFelder = map[string]bool{"waffen": true, "sets": true, "hauptwerte": true, "nebenwerte": true, "talente": true,
	"krit_wert": true, "hinweis": true, "notiz": true, "gratis": true, "aufgaben": true}

// pruefeMetaDatei prueft eine Meta-Datei streng: Aufbau, Keys, Stat-Namen, Rang, Waffentyp, kaputte Umlaute.
func pruefeMetaDatei(rel string, chars, weps, sets, werte M) {
	roh, err := os.ReadFile(filepath.Join(data, rel))
	if err != nil {
		e("%s: nicht lesbar (%v)", rel, err)
		return
	}
	if len(roh) >= 3 && roh[0] == 0xEF && roh[1] == 0xBB && roh[2] == 0xBF {
		e("%s: beginnt mit BOM (UTF-8 ohne BOM speichern)", rel)
	}
	if strings.Contains(string(roh), "Ã") || strings.Contains(string(roh), "â€") {
		e("%s: kaputte Umlaute (UTF-8 als Windows-1252 gelesen, Ã…/â€… im Text). Datei neu aus der Quelle erzeugen", rel)
	}
	var m M
	if err := json.Unmarshal(roh, &m); err != nil {
		e("%s: kein gültiges JSON (%v)", rel, err)
		return
	}
	for k := range m {
		if chars[k] != nil {
			e("%s: Charakter „%s“ steht auf oberster Ebene. Er gehört unter \"chars\"", rel, k)
		} else if k != "stand" && k != "quellen" && k != "chars" && k != "schema" && !strings.HasPrefix(k, "_") && k != "abgleich" {
			w("%s: unbekanntes Feld „%s“ auf oberster Ebene", rel, k)
		}
	}
	if str(m, "stand") == "" {
		e("%s: „stand“ fehlt", rel)
	}
	if len(list(m["quellen"])) == 0 {
		w("%s: „quellen“ ist leer", rel)
	}
	stats := map[string]bool{}
	for _, slot := range slotErlaubt {
		for _, x := range slot {
			stats[x] = true
		}
	}
	for _, x := range []string{"hp", "atk"} {
		stats[x] = true
	}
	mc := sub(m, "chars")
	if len(mc) == 0 {
		e("%s: „chars“ fehlt oder ist leer", rel)
	}
	for _, k := range keys(mc) {
		c := sub(mc, k)
		wo := rel + ": " + k
		if chars[k] == nil {
			e("%s: Charakter gibt es nicht in charaktere.json", wo)
		}
		for fk := range c {
			if !metaCharFelder[fk] {
				e("%s: unbekanntes Feld „%s“ (Doppelt verschachtelt? Erlaubt: waffen, sets, hauptwerte, nebenwerte, talente, krit_wert, hinweis, notiz, gratis, aufgaben)", wo, fk)
			}
		}
		wt := str(sub(chars, k), "wt")
		hat1 := 0
		for _, x := range list(c["waffen"]) {
			xm, _ := x.(map[string]any)
			k2 := str(xm, "key")
			if weps[k2] == nil {
				e("%s: Waffe „%s“ unbekannt", wo, k2)
			} else if t := str(sub(weps, k2), "type"); wt != "" && t != "" && t != wt {
				w("%s: Waffe „%s“ hat Typ %s, der Charakter trägt %s", wo, k2, t, wt)
			}
			if r, ok := xm["rang"].(float64); !ok {
				e("%s: Waffe „%s“ ohne Zahl „rang“", wo, k2)
			} else if r == 1 {
				hat1++
			}
		}
		if len(list(c["waffen"])) > 0 && hat1 != 1 {
			w("%s: waffen hat %d Einträge mit rang 1 (genau 1 erwartet)", wo, hat1)
		}
		hat1 = 0
		for _, x := range list(c["sets"]) {
			xm, _ := x.(map[string]any)
			k2 := str(xm, "key")
			if sets[k2] == nil {
				e("%s: Set „%s“ unbekannt", wo, k2)
			}
			if t, _ := xm["teile"].(float64); t != 2 && t != 4 {
				e("%s: Set „%s“: teile muss 2 oder 4 sein", wo, k2)
			}
			if r, ok := xm["rang"].(float64); !ok {
				e("%s: Set „%s“ ohne Zahl „rang“", wo, k2)
			} else if r == 1 {
				hat1++
			}
		}
		if len(list(c["sets"])) > 0 && hat1 == 0 {
			w("%s: sets hat keinen Eintrag mit rang 1", wo)
		}
		hw := sub(c, "hauptwerte")
		for slot, erl := range slotErlaubt {
			ok := map[string]bool{}
			for _, x := range erl {
				ok[x] = true
			}
			for _, x := range list(hw[slot]) {
				if s, _ := x.(string); !ok[s] {
					e("%s: hauptwerte.%s: „%v“ ist hier nicht erlaubt (erlaubt: %s)", wo, slot, x, strings.Join(erl, " "))
				}
			}
		}
		if _, vorhanden := c["hauptwerte"]; vorhanden {
			for _, slot := range []string{"sands", "goblet", "circlet"} {
				if len(list(hw[slot])) == 0 {
					e("%s: hauptwerte.%s fehlt oder ist leer", wo, slot)
				}
			}
		}
		for _, x := range list(c["nebenwerte"]) {
			xm, _ := x.(map[string]any)
			if s := str(xm, "stat"); !stats[s] {
				e("%s: nebenwerte: Stat „%s“ unbekannt", wo, s)
			}
		}
		if t, ok := c["talente"]; ok {
			if l := list(t); len(l) != 3 {
				e("%s: talente muss [Normal, Skill, Burst] sein (3 Zahlen)", wo)
			}
		}
	}
	_ = werte
}
