// Genshin-Planer als eigenständiges Programm.
//
// Alle Dateien aus app/ werden beim Bauen in die .exe eingebettet.
// Der Spielstand (planer-stand.json, eigene-teams.json) liegt neben der .exe.
// Dateien, die neben der .exe liegen (z. B. daten/meta/meta-7.4.json),
// haben Vorrang vor den eingebetteten. So kann eine KI Daten ergänzen.
//
// Umgebungsvariablen (vor allem fürs Debuggen in VS Code, siehe .vscode/launch.json):
//
//	PLANER_DATEN       Ordner für den Spielstand statt des .exe-Ordners
//	PLANER_APP         app/-Ordner direkt von der Platte ausliefern (HTML-Änderungen
//	                   sind dann nach F5 im Browser sofort sichtbar, ohne neu zu bauen)
//	PLANER_NO_BROWSER  Browser nicht automatisch öffnen
//	PLANER_PORT        erster Port, der probiert wird (Standard 8765)
//	PLANER_FENSTER     "browser" = normalen Browser-Tab statt eigenem Programmfenster öffnen
//
// Fenster: Der Planer öffnet sich in einem eigenen Programmfenster (Edge oder Chrome
// im App-Modus, ohne Adressleiste). Wird dieses Fenster geschlossen, beendet sich das
// Programm. Gibt es kein Edge/Chrome, öffnet sich der Standard-Browser; dann beendet sich
// das Programm, sobald der Tab geschlossen ist (die Seite meldet sich regelmäßig per /__ping).
package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed all:app
var appFS embed.FS

// Die Versionsnummer steht in der Datei VERSION (z. B. 1.2.0) und wird beim Bauen eingebettet.
// Sie erscheint im Fenstertitel und im Kopf des Planers.
//
//go:embed VERSION
var versionRaw string

var version = strings.TrimSpace(versionRaw)

var writable = map[string]bool{"planer-stand.json": true, "eigene-teams.json": true}
var allowedExt = map[string]string{
	".html": "text/html; charset=utf-8", ".json": "application/json; charset=utf-8",
	".md": "text/plain; charset=utf-8", ".png": "image/png", ".webp": "image/webp",
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".svg": "image/svg+xml", ".ico": "image/x-icon",
}

var baseDir string // Spielstand und Zusatzdateien
var appDir string  // optional: app/ von der Platte statt eingebettet

func main() {
	exe, err := os.Executable()
	if err != nil {
		fail("Programmordner nicht gefunden: %v", err)
	}
	if r, e := filepath.EvalSymlinks(exe); e == nil {
		exe = r
	}
	baseDir = filepath.Dir(exe)
	if d := os.Getenv("PLANER_DATEN"); d != "" {
		baseDir = d
		os.MkdirAll(baseDir, 0o755)
	}
	appDir = os.Getenv("PLANER_APP")

	// Leeren Spielstand anlegen, falls noch keiner da ist.
	for f := range writable {
		p := filepath.Join(baseDir, f)
		if _, e := os.Stat(p); os.IsNotExist(e) {
			b, _ := readApp("vorlage/" + f)
			if e := os.WriteFile(p, b, 0o644); e != nil {
				fail("Kann %s nicht anlegen (Ordner schreibgeschützt?): %v\nBitte die .exe in einen eigenen Ordner legen, z. B. Dokumente\\Genshin-Planer.", f, e)
			}
		}
	}

	var ln net.Listener
	port, first := 0, 8765
	fmt.Sscan(os.Getenv("PLANER_PORT"), &first)
	for p := first; p <= first+10; p++ {
		if l, e := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p)); e == nil {
			ln, port = l, p
			break
		}
		if isPlaner(p) { // läuft schon: nur ein weiteres Fenster öffnen
			if c := openWindow(fmt.Sprintf("http://localhost:%d/", p)); c != nil {
				c.Process.Release()
			}
			fmt.Println("Der Planer läuft bereits. Fenster wurde geöffnet.")
			time.Sleep(time.Second)
			return
		}
	}
	if ln == nil {
		fail("Kein freier Port zwischen %d und %d gefunden.", first, first+10)
	}
	url := fmt.Sprintf("http://localhost:%d/", port)
	fmt.Println("Genshin-Planer", "v"+version, "läuft:", url)
	fmt.Println("Spielstand-Ordner:  ", baseDir)
	if appDir != "" {
		fmt.Println("App-Dateien von:    ", appDir, "(Entwicklungsmodus)")
	}
	fmt.Println()
	fmt.Println("Zum Beenden das Planer-Fenster schließen (oder hier Strg+C).")
	go func() {
		time.Sleep(200 * time.Millisecond)
		if os.Getenv("PLANER_NO_BROWSER") != "" {
			return
		}
		start := time.Now()
		if c := openWindow(url); c != nil {
			c.Wait()
			// Kehrt der Start sofort zurück, lief das Fenster-Programm schon (Übergabe an
			// einen vorhandenen Prozess). Dann über den Herzschlag der Seite beenden.
			if time.Since(start) > 5*time.Second {
				fmt.Println("Planer-Fenster geschlossen. Programm wird beendet.")
				os.Exit(0)
			}
		}
		go watchdog()
	}()

	srv := &http.Server{Handler: http.HandlerFunc(handle), ReadHeaderTimeout: 10 * time.Second}
	if e := srv.Serve(ln); e != nil {
		fail("Server-Fehler: %v", e)
	}
}

func handle(w http.ResponseWriter, r *http.Request) {
	// Nur Aufrufe von diesem PC (Schutz gegen fremde Webseiten über DNS-Tricks).
	host := r.Host
	if h, _, e := net.SplitHostPort(host); e == nil {
		host = h
	}
	if host != "localhost" && host != "127.0.0.1" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if rel == "" {
		rel = "GenshinPlaner.html"
	}
	if rel == "__planer" {
		io.WriteString(w, "genshin-planer")
		return
	}
	if rel == "__version" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, version)
		return
	}
	if rel == "__ping" || rel == "__bye" {
		beat.Lock()
		if rel == "__ping" {
			beat.last = time.Now()
		} else {
			beat.bye = time.Now()
		}
		beat.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	ext := strings.ToLower(path.Ext(rel))
	ct, ok := allowedExt[ext]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		w.Header().Set("Content-Type", ct)
		disk := filepath.Join(baseDir, filepath.FromSlash(rel))
		if st, e := os.Stat(disk); e == nil && st.Mode().IsRegular() {
			http.ServeFile(w, r, disk)
			return
		}
		b, e := readApp(rel)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	case http.MethodPut:
		if !writable[rel] {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		b, e := io.ReadAll(io.LimitReader(r.Body, 200<<20))
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		p := filepath.Join(baseDir, rel)
		tmp := p + ".tmp"
		if e := os.WriteFile(tmp, b, 0o644); e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		if e := os.Rename(tmp, p); e != nil {
			os.Remove(p)
			if e2 := os.Rename(tmp, p); e2 != nil {
				http.Error(w, e2.Error(), 500)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// readApp liest eine Planer-Datei: im Entwicklungsmodus von der Platte, sonst eingebettet.
func readApp(rel string) ([]byte, error) {
	if appDir != "" {
		return os.ReadFile(filepath.Join(appDir, filepath.FromSlash(rel)))
	}
	return fs.ReadFile(appFS, "app/"+rel)
}

func isPlaner(p int) bool {
	c := http.Client{Timeout: time.Second}
	res, e := c.Get(fmt.Sprintf("http://127.0.0.1:%d/__planer", p))
	if e != nil {
		return false
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return string(b) == "genshin-planer"
}

// beat merkt sich, wann die Seite sich zuletzt gemeldet hat.
var beat struct {
	sync.Mutex
	last, bye time.Time
}

// watchdog beendet das Programm (nur ohne Konsole), wenn kein Planer-Tab mehr offen ist:
// 15 s nach dem Schließen eines Tabs ohne neues Lebenszeichen, sonst nach 3 Minuten Stille.
func watchdog() {
	if hasConsole() {
		return
	}
	for range time.Tick(5 * time.Second) {
		beat.Lock()
		last, bye := beat.last, beat.bye
		beat.Unlock()
		if last.IsZero() {
			continue
		}
		if (!bye.IsZero() && bye.After(last) && time.Since(bye) > 15*time.Second) || time.Since(last) > 3*time.Minute {
			os.Exit(0)
		}
	}
}

// openWindow öffnet den Planer als eigenes Programmfenster (Edge/Chrome im App-Modus)
// und liefert den gestarteten Prozess. Ohne passenden Browser: Standard-Browser, Rückgabe nil.
func openWindow(url string) *exec.Cmd {
	if os.Getenv("PLANER_FENSTER") != "browser" {
		if b := findAppBrowser(); b != "" {
			prof := filepath.Join(os.TempDir(), "GenshinPlaner-Fenster")
			if d, e := os.UserCacheDir(); e == nil {
				prof = filepath.Join(d, "GenshinPlaner", "Fenster")
			}
			c := exec.Command(b, "--app="+url, "--user-data-dir="+prof, "--no-first-run", "--no-default-browser-check", "--window-size=1600,950")
			if c.Start() == nil {
				return c
			}
		}
	}
	openDefault(url)
	return nil
}

func openDefault(url string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
}

func fail(f string, a ...any) {
	msg := fmt.Sprintf(f, a...)
	if !hasConsole() {
		showError(msg)
		os.Exit(1)
	}
	fmt.Println("FEHLER: " + msg)
	fmt.Println("\nEnter drücken zum Schließen.")
	fmt.Scanln()
	os.Exit(1)
}
