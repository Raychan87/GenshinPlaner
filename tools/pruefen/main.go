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
		if strings.HasPrefix(k, "Traveler") || k == "Aether" || k == "Lumine" {
			continue // Reisende haben kein Farm-Profil und keine Talentdaten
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
	std := str(idx, "standard")
	found := false
	for _, v := range list(idx["versionen"]) {
		vm, _ := v.(map[string]any)
		id, f := str(vm, "id"), str(vm, "datei")
		if id == std {
			found = true
		}
		if f == "" || !exists("meta/"+f) {
			e("meta/index.json: Datei „%s“ der Version %s fehlt", f, id)
			continue
		}
		mc := sub(load("meta/"+f), "chars")
		for _, k := range keys(mc) {
			if _, ok := chars[k]; !ok {
				e("meta/%s: Charakter „%s“ gibt es nicht in charaktere.json", f, k)
			}
			m := sub(mc, k)
			for _, x := range list(m["waffen"]) {
				if k2 := str(x.(map[string]any), "key"); weps[k2] == nil {
					e("meta/%s: %s → Waffe „%s“ unbekannt", f, k, k2)
				}
			}
			for _, x := range list(m["sets"]) {
				if k2 := str(x.(map[string]any), "key"); sets[k2] == nil {
					e("meta/%s: %s → Set „%s“ unbekannt", f, k, k2)
				}
			}
		}
	}
	if !found {
		e("meta/index.json: „standard“ (%s) steht nicht in der Versionsliste", std)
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
