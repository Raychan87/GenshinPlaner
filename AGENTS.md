# AGENTS.md

Hinweise für KI-Coding-Agenten in diesem Projekt (Genshin-Planer). Menschen lesen die `README.md`.

## Was das Projekt ist
Lokaler Planer für Genshin Impact. Ein kleines Go-Programm (`main.go`) betreibt einen Server auf `127.0.0.1` (Port 8765–8775), liefert die Web-App aus `app/` und speichert den Spielstand. Die Web-App ist **eine einzige HTML-Datei** mit Vanilla-JS (`app/GenshinPlaner.html`, alles in einer IIFE, kein Framework, kein Build-Schritt). Alles aus `app/` wird per `go:embed` in die `GenshinPlaner.exe` eingebettet.

Sprache: Oberfläche, Kommentare, Commit-Texte und Antworten an den Nutzer sind **Deutsch** (Nutzer: Raychan, Gesprächston, Ergebnis zuerst).

## Aufbau
| Pfad | Inhalt |
|---|---|
| `main.go`, `os_windows.go`, `os_other.go` | Server, Fenster-Start (Edge/Chrome `--app`), Watchdog, Fehlerdialog |
| `VERSION` | Versionsnummer, eingebettet, erscheint im Titel |
| `app/GenshinPlaner.html` | Die gesamte Web-App |
| `app/daten/*.json` | Stammdaten: `charaktere`, `waffen`, `artefakte`, `materialien`, `herkunft`, `rollen`, `teameffekte`, `grundwerte`, `werte` (Empfehlungen nur in `meta/`) |
| `app/daten/meta/` | **Erzeugte** Meta-Dateien je Quelle und Patch (`<quelle>/meta-7.3.json`), dazu `index.json` (von Hand) und `meta-vorlage.json` (nur Beispiel) |
| `meta-quellen/` | **Quelle der Meta-Daten**: eine Datei pro Charakter (`<quelle>/<version>/<Key>.json`), außerhalb von `app/` |
| `app/daten/talente/<Key>.json` | Talent- und Konstellationstexte je Charakter |
| `app/daten/bilder/…` | Bilder (**nicht im Repo**, siehe unten) |
| `app/vorlage/` | Leerer Spielstand für neue Nutzer |
| `app/ki-teams.json` | KI-Teamvorschläge |
| `app/KI-Rezepte.md` | **Zuerst lesen.** Einfache Rezepte: neuer Charakter, Waffe, Set, Item, Meta, neue Version |
| `app/README-KI.md`, `KI-Vorlage-Meta*.md` | Weitere Anleitungen und Datenformate |
| `tools/bilder/` | Lädt alle Bilder lokal (`go run ./tools/bilder`) |
| `tools/einspielen/` | Trägt neue Charaktere/Waffen/Sets/Items aus einer kleinen Datei in alle Stammdaten ein (`go run ./tools/einspielen neu/x.json`) |
| `tools/metawerk/` | Meta: `fehlt`, `neu`, `neueversion`, `alle` (baut `app/daten/meta/…` aus `meta-quellen/`) |
| `tools/theateraktualisieren/` | Lädt die monatlichen Theater-Daten (Imaginarium Theater: Elemente, Start-Charaktere, Special Guests) und schreibt `app/daten/theater/theater.json`. Quelle: raw.githubusercontent.com/Watchfuls/imaginarium-theater-planner (erzeugt aus dem Fandom-Wiki). `-datei <json>` nutzen, wenn das Netz hinter einer Firewall liegt (Go hat dort keinen direkten Zugriff; PowerShell `Invoke-WebRequest` schon) |
| `tools/pruefen/` | Datenprüfung: Pflichtfelder, Material-/Meta-/Team-Verweise (`go run ./tools/pruefen`, Exit 1 bei Fehlern) |
| `tools/referenz/` | Python-Referenzskripte, wie Talente, Farm-Profile und Herkunft aus yatta erzeugt wurden (nicht direkt ausführbar) |
| `app/KI-Vorlage-Patch-Update.md` | Ablauf für neue Patches (Charaktere, Waffen, Sets, Meta) |
| `LICENSE` | MIT für den Code, Spielinhalte ausgenommen |
| `spielstand/` | Spielstand beim Debuggen (nicht im Repo) |

## Befehle
- Bauen (Windows-exe ohne Konsole): Task „exe bauen“ in VS Code oder `build.cmd`. Auf Linux/macOS: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H windowsgui" -o bin/GenshinPlaner.exe .`
- Prüfen: `go vet .` und `GOOS=windows go vet .`
- Lokal starten: `PLANER_DATEN=./spielstand PLANER_APP=./app go run .` (App-Dateien kommen dann von der Platte, HTML-Änderungen gelten nach Neuladen). Weitere Variablen: `PLANER_NO_BROWSER=1`, `PLANER_PORT`, `PLANER_FENSTER=browser`.
- Bilder laden: `go run ./tools/bilder`
- Daten prüfen (nach jeder Datenänderung): `go run ./tools/pruefen`
- Neue Inhalte einspielen: `go run ./tools/einspielen -trocken neu/x.json`, dann ohne `-trocken`. Rezepte in `app/KI-Rezepte.md`.
- Meta: `go run ./tools/metawerk fehlt` / `neu <quelle> <version> <Key>` / `alle`
- Theater-Daten monatlich aktualisieren: `go run ./tools/theateraktualisieren` (ggf. mit `-datei`)
- Es gibt keine Unit-Tests. Die Web-App prüft man im Browser. Headless-Beispiel: `google-chrome --headless=new --no-sandbox --virtual-time-budget=15000 --dump-dom <url>`, mit einem eingespritzten `<script>` vor `</body>`, das das Ergebnis in `document.title` schreibt. Danach das Testskript nicht ins Repo legen.

## Regeln
- **Spielstand nie überschreiben oder committen**: `planer-stand.json`, `eigene-teams.json` gehören dem Nutzer. Der Server erlaubt PUT nur für genau diese zwei Dateien, so soll es bleiben. Nur `127.0.0.1`/`localhost` als Host zulassen.
- **Keine Bilder committen** (`app/daten/bilder/` ist in der `.gitignore`). Sie gehören HoYoverse. Der Planer fällt bei fehlenden Bildern automatisch auf `https://gi.yatta.moe/assets/UI/` zurück (`IMG()`/`LOC()`/`imgErr` im HTML). Neue Bilder: gleiche Dateinamen wie auf yatta, Unterordner `charaktere`, `waffen`, `artefakte` (ohne `reliquary/`), `items`.
- **Keine Pakete aus dem Netz ausführen.** Datenquellen (genshin-db, yatta, Fandom) nur als JSON/Text lesen, nie deren Code starten. Neue Go-Abhängigkeiten nur mit Absprache; das Projekt kommt bisher mit der Standardbibliothek aus.
- Version erhöhen: nur die Datei `VERSION` ändern (SemVer, z. B. `1.1.0`), nicht im Code duplizieren.
- Daten-Keys sind **GOOD-Keys** (z. B. `Nefer`, `SwordOfDescension`), damit der Import des Scanner-Exports sie findet. JSON immer gültig, UTF-8, deutsche Namen in `de`.
- **Stammdaten nie von Hand in den großen JSON-Dateien ergänzen.** Neue Charaktere/Waffen/Sets/Items immer mit `tools/einspielen`. **Erzeugte `app/daten/meta/*/meta-*.json` nie von Hand ändern**, sondern `meta-quellen/` ändern und `go run ./tools/metawerk alle` ausführen. Dateien: UTF-8 ohne BOM, LF.
- Neuer Patch = neue Version in `meta-quellen/<quelle>/<patch>/` (`metawerk neueversion`) plus Eintrag in `app/daten/meta/index.json`. KQM ist keine Quelle mehr. Alte Meta-Dateien nicht überschreiben. Alle Empfehlungen stehen nur in den Meta-Dateien (es gibt keine `empfehlungen.json` mehr). Fallback je Charakter und Feld auf die nächstältere Version (`loadMeta`/`metaOf`/`recOf` im HTML). Rang 1 = Empfehlung, 2+ = „Alternative · Platz N“. Empfehlungen nur in Auswahllisten markieren, nicht in den Karten.
- Neue Charaktere/Waffen/Sets brauchen: Eintrag in `charaktere|waffen|artefakte.json` (mit `prof` für die ToDo-Rechnung), `grundwerte.json`, `rollen.json`, Talente in `talente/<Key>.json`, Material-Herkunft in `materialien.json`. Fehlt `prof`, rechnet die ToDo nicht. Details und fertige Beispiele: `app/KI-Rezepte.md`.

## Konventionen in `GenshinPlaner.html`
- Globaler Zustand: `D` (geladene Daten), `S` (Spielstand, wird mit `save()` per PUT gespeichert), `T` (eigene Teams). Der Scanner-Export steckt in `S.export` (GOOD-Format). Handeingaben im Bearbeiten-Modus landen dort ebenfalls (`source: "Genshin-Planer (manuell)"`).
- Render-Funktionen je Reiter: `renderChars`, `renderTodo`, `renderOwn`, `renderAi`, `renderCalc`, `renderInv`, `renderTheater`. Karten werden als HTML-Strings gebaut (`gcard`, `udetail`), Klicks laufen über delegierte `document.addEventListener('click', …)` mit `data-*`-Attributen.
- Auswahllisten mit Bildern sind `ipick(...)` (Pfeiltasten, Mausrad, Tippen). Beim Neuzeichnen Fokus und Scrollposition erhalten (siehe `renderCalc`).
- Texte immer mit `esc()` in HTML einsetzen.
- Stil: lila Design mit Element-Rahmen; Besitz grün, Abweichung vom Ziel gold, Bearbeiten-Modus türkis (`--edc`). Layout in voller Breite, Seitenleiste in voller Fensterhöhe.
- Nutzerwünsche, die gelten: kein Downgrade im Wunschziel, jede Waffenkopie nur einmal vergeben, Gebets-Waffen und nicht besessene Charaktere grau, Schalter „Nicht Besitzbares ausblenden“.

## Vor dem Abschluss
1. `go vet ./...` (auch mit `GOOS=windows`) und bei Datenänderungen `go run ./tools/pruefen` ohne Fehler; bei Meta zusätzlich `go run ./tools/metawerk alle` ohne Fehler.
2. JS-Syntax der HTML prüfen (z. B. Skript mit `node` per `new Function(...)` laden) und die geänderte Funktion im Headless-Browser einmal durchspielen.
3. `README.md` und diese Datei anpassen, wenn sich Aufbau, Befehle oder Regeln ändern.
