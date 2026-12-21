// Command theateraktualisieren lädt die monatlichen Theater-Daten (Imaginarium Theater)
// und schreibt eine schlanke Version nach app/daten/theater/theater.json.
//
// Quelle: https://github.com/Watchfuls/imaginarium-theater-planner
// Das Projekt erzeugt die Datei täglich automatisch aus dem Genshin-Impact-Wiki
// (Fandom MediaWiki Action API). Wir übernehmen nur aktuelle und nächste Saison
// (Elemente, Start-Charaktere, Sonderehren-gäste, Laufzeit) – kein Boss-Katalog.
//
// Aufruf:  go run ./tools/theateraktualisieren          (holt und schreibt)
//          go run ./tools/theateraktualisieren -trocken (nur anzeigen, nicht schreiben)
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

const urlQuelle = "https://raw.githubusercontent.com/Watchfuls/imaginarium-theater-planner/main/src/data/theater-lineups.json"

// saison ist das, was wir behalten: eine Theater-Saison in Kurzform.
type saison struct {
	ID                string   `json:"id"`
	Season            int      `json:"saison"`
	StartsAt          string   `json:"startsAt"`
	EndsAt            string   `json:"endsAt"`
	Elemente          []string `json:"elemente"`
	Öffner            []string `json:"startCharaktere"`
	Gäste             []string `json:"specialGuests"`
	QuelleURL         string   `json:"sourceUrl"`
	Unbekannt         bool     `json:"unbekannt,omitempty"`
}

func main() {
	trocken := flag.Bool("trocken", false, "nur anzeigen, nichts schreiben")
	u := flag.String("url", urlQuelle, "Quelle (JSON mit current/next)")
	datei := flag.String("datei", "", "lokale JSON-Datei statt Netzabruf (z. B. wenn das Netz hinter einer Firewall liegt)")
	flag.Parse()

	var raw []byte
	var err error
	if *datei != "" {
		raw, err = os.ReadFile(*datei)
		if err != nil {
			fehler("Datei nicht lesbar: %v", err)
		}
	} else {
		var resp *http.Response
		resp, err = http.Get(*u)
		if err != nil {
			fehler("Quelle nicht erreichbar: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			fehler("Quelle antwortet mit %s", resp.Status)
		}
		raw, err = io.ReadAll(resp.Body)
		if err != nil {
			fehler("Quelle konnte nicht gelesen werden: %v", err)
		}
	}

	var voll struct {
		Source      string `json:"source"`
		GeneratedAt string `json:"generatedAt"`
		Current     *struct {
			ID                string   `json:"id"`
			Season            int      `json:"season"`
			StartsAt          string   `json:"startsAt"`
			EndsAt            string   `json:"endsAt"`
			Elements          []string `json:"elements"`
			OpeningCharacters []string `json:"openingCharacters"`
			SpecialGuests     []string `json:"specialGuests"`
			SourceURL         string   `json:"sourceUrl"`
		} `json:"current"`
		Next *struct {
			ID                string   `json:"id"`
			Season            int      `json:"season"`
			StartsAt          string   `json:"startsAt"`
			EndsAt            string   `json:"endsAt"`
			Elements          []string `json:"elements"`
			OpeningCharacters []string `json:"openingCharacters"`
			SpecialGuests     []string `json:"specialGuests"`
			SourceURL         string   `json:"sourceUrl"`
		} `json:"next"`
	}
	if err := json.Unmarshal(raw, &voll); err != nil {
		fehler("Quell-JSON ungültig: %v", err)
	}

	neu := map[string]any{
		"quelle":      "Watchfuls/imaginarium-theater-planner (Fandom-Wiki, community-pflege)",
		"generatedAt": voll.GeneratedAt,
	}
	if voll.Current != nil {
		neu["aktuell"] = *saisonFrom(voll.Current.ID, voll.Current.Season, voll.Current.StartsAt, voll.Current.EndsAt,
			voll.Current.Elements, voll.Current.OpeningCharacters, voll.Current.SpecialGuests, voll.Current.SourceURL)
	}
	if voll.Next != nil {
		neu["naechste"] = *saisonFrom(voll.Next.ID, voll.Next.Season, voll.Next.StartsAt, voll.Next.EndsAt,
			voll.Next.Elements, voll.Next.OpeningCharacters, voll.Next.SpecialGuests, voll.Next.SourceURL)
	}

	out, err := json.MarshalIndent(neu, "", "  ")
	if err != nil {
		fehler("Ausgabe konnte nicht gebaut werden: %v", err)
	}
	out = append(out, '\n')

	if *trocken {
		fmt.Println(string(out))
		return
	}
	pfad := filepath.Join("app", "daten", "theater", "theater.json")
	if err := os.MkdirAll(filepath.Dir(pfad), 0o755); err != nil {
		fehler("Ordner konnte nicht angelegt werden: %v", err)
	}
	if err := os.WriteFile(pfad, out, 0o644); err != nil {
		fehler("Datei konnte nicht geschrieben werden: %v", err)
	}
	fmt.Printf("%s geschrieben (%d Bytes, Stand der Quelle: %s)\n", pfad, len(out), voll.GeneratedAt)
}

func saisonFrom(id string, season int, starts, ends string, eleme, öffnen, gäste []string, src string) *saison {
	if len(öffnen) == 0 && len(eleme) == 0 {
		return &saison{ID: id, Season: season, Unbekannt: true}
	}
	return &saison{ID: id, Season: season, StartsAt: starts, EndsAt: ends,
		Elemente: eleme, Öffner: öffnen, Gäste: gäste, QuelleURL: src}
}

func fehler(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "Fehler: "+format+"\n", a...)
	os.Exit(1)
}
