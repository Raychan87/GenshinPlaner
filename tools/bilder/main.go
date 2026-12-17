// Lädt alle Bilder, die der Planer braucht, einmal lokal nach app/daten/bilder/.
// Aufruf im Projektordner:   go run ./tools/bilder
// Optionen:                  -app app   (Ordner mit GenshinPlaner.html)   -n 8 (parallele Downloads)
//
// Schon vorhandene Dateien werden übersprungen. Ohne diese Bilder läuft der Planer trotzdem:
// Er holt fehlende Bilder bei jedem Aufruf live von gi.yatta.moe.
// Die Bilder sind Eigentum von HoYoverse und gehören nicht ins Git-Repository.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

const base = "https://gi.yatta.moe/assets/UI/"

type job struct {
	dir, name, url string
	optional       bool
}

func readJSON(p string, v any) {
	b, err := os.ReadFile(p)
	if err != nil {
		fmt.Println("Nicht lesbar:", p, err)
		os.Exit(1)
	}
	if err := json.Unmarshal(b, v); err != nil {
		fmt.Println("Kein gültiges JSON:", p, err)
		os.Exit(1)
	}
}

func main() {
	app := flag.String("app", "app", "Ordner mit GenshinPlaner.html")
	par := flag.Int("n", 8, "parallele Downloads")
	flag.Parse()
	data := filepath.Join(*app, "daten")

	var jobs []job
	add := func(dir, name, remote string, opt bool) {
		jobs = append(jobs, job{dir, name, base + remote + name, opt})
	}

	var ch struct {
		Chars map[string]struct{ Icon string } `json:"chars"`
	}
	readJSON(filepath.Join(data, "charaktere.json"), &ch)
	for _, c := range ch.Chars {
		if c.Icon != "" {
			add("charaktere", c.Icon+".png", "", false)
		}
	}
	var wp struct {
		Weapons map[string]struct{ Icon string } `json:"weapons"`
	}
	readJSON(filepath.Join(data, "waffen.json"), &wp)
	for _, w := range wp.Weapons {
		if w.Icon != "" {
			add("waffen", "UI_EquipIcon_"+w.Icon+".png", "", false)
		}
	}
	var st struct {
		Sets map[string]struct {
			Icon     string
			NurKrone bool `json:"nurKrone"`
		} `json:"sets"`
	}
	readJSON(filepath.Join(data, "artefakte.json"), &st)
	tail := regexp.MustCompile(`_\d$`)
	for _, s := range st.Sets {
		if s.Icon == "" {
			continue
		}
		if s.NurKrone {
			add("artefakte", "UI_RelicIcon_"+s.Icon+".png", "reliquary/", false)
			continue
		}
		for i := 1; i <= 5; i++ {
			add("artefakte", fmt.Sprintf("UI_RelicIcon_%s_%d.png", tail.ReplaceAllString(s.Icon, ""), i), "reliquary/", true)
		}
	}
	var mt struct {
		Mats map[string][]any `json:"mats"`
	}
	readJSON(filepath.Join(data, "materialien.json"), &mt)
	for _, m := range mt.Mats {
		if len(m) >= 3 {
			if id, ok := m[2].(float64); ok && id > 0 {
				add("items", fmt.Sprintf("UI_ItemIcon_%d.png", int(id)), "", false)
			}
		}
	}

	seen := map[string]bool{}
	var todo []job
	have := 0
	for _, j := range jobs {
		key := j.dir + "/" + j.name
		if seen[key] {
			continue
		}
		seen[key] = true
		if st, err := os.Stat(filepath.Join(data, "bilder", key)); err == nil && st.Size() > 0 {
			have++
			continue
		}
		todo = append(todo, j)
	}
	fmt.Printf("%d Bilder benötigt, %d schon da, %d werden geladen …\n", len(seen), have, len(todo))

	cl := &http.Client{Timeout: 30 * time.Second}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, miss, fail := 0, 0, 0
	ch2 := make(chan job)
	for i := 0; i < *par; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch2 {
				code := get(cl, j, data)
				mu.Lock()
				switch {
				case code == 200:
					ok++
				case code == 404:
					miss++
					if !j.optional {
						fmt.Printf("  Nicht auf dem Server: %s (der Planer zeigt dafür einen Platzhalter)\n", j.url)
					}
				default:
					fail++
					fmt.Printf("  Fehler %d: %s\n", code, j.url)
				}
				mu.Unlock()
			}
		}()
	}
	for _, j := range todo {
		ch2 <- j
	}
	close(ch2)
	wg.Wait()
	fmt.Printf("Fertig: %d geladen, %d nicht auf dem Server (bei Set-Teilen normal), %d Fehler.\n", ok, miss, fail)
	if fail > 0 {
		fmt.Println("Bitte erneut starten. Fehlende Bilder holt der Planer sonst live aus dem Netz.")
		os.Exit(1)
	}
}

func get(cl *http.Client, j job, data string) int {
	for try := 0; try < 3; try++ {
		res, err := cl.Get(j.url)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		if res.StatusCode != 200 {
			res.Body.Close()
			return res.StatusCode
		}
		b, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || len(b) == 0 {
			continue
		}
		p := filepath.Join(data, "bilder", j.dir, j.name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if os.WriteFile(p, b, 0o644) == nil {
			return 200
		}
		return 0
	}
	return 0
}
