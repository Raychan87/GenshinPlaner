# Genshin-Planer

Ein lokaler Planer für Genshin Impact: Charaktere, Wunschziele, ToDo-Liste für Materialien, eigene Teams mit Team-Effekten, Charakter-Planer mit Index-Wert, Meta-Empfehlungen pro Patch und KI-Teams. Läuft komplett auf deinem PC (Go-Programm mit eingebettetem Browser-Fenster, nichts wird hochgeladen).

## Funktionen
- **Charaktere** mit allen Attributen (Grundwert + Bonus), Rollen (DPS, Sub-DPS, Support …), Team-Effekten und Filtern. Nicht besessene Charaktere sind grau, per Schalter ausblendbar.
- **Wunschziele**: Level, Talente, Waffe, Artefakt-Sets und Hauptwerte; Abweichungen vom Ist-Stand leuchten gold.
- **ToDo**: rechnet aus den Zielen deiner eigenen Teams aus, welche Items fehlen, mit Herkunft (Monster, Boss, Domäne, Sammelitem).
- **Eigene Teams** per Drag and Drop, mit Elementarresonanz, Hexerei, Mondomen, Stellar-Reaktionen usw. über dem Team.
- **Charakter-Planer**: Ist-Stand übernehmen, C0–C6, Level, Waffe, Artefakte mit allen Nebenwerten, Talent-Fenster, Index gegen das Meta-Ideal, als Wunschziel speichern.
- **Meta-Stand** pro Quelle und Patch umschaltbar (`app/daten/meta/`, erzeugt aus `meta-quellen/`), dazu KI-Rezepte und Werkzeuge, mit denen auch eine kleine KI neue Charaktere, Waffen, Sets, Items und Meta fehlerfrei einpflegt.
- **Theater** (Imaginarium Theater): Monat aussuchen, die erlaubten Elemente des Monats sehen und deine eigenen passenden Charaktere nach Level sortiert. Deine Charaktere lassen sich wie im Reiter Charaktere anpassen (Wunschziele, Bearbeiten-Modus) und zwischen kompakter Übersicht und voller Detailansicht umschalten; Start-Charaktere und Sonderehren-gäste bleiben als kompakter Überblick daftar. Die Monats-Daten kommen aus dem Genshin-Wiki (via `tools/theateraktualisieren`).
- **Daten kommen von dir**: entweder GOOD-Export aus einem Scanner (z. B. Irminsul, Inventory Kamera) oder von Hand im **Bearbeiten-Modus**.

## Screenshots
Alle Screenshots zeigen erfundene Demo-Daten, keinen echten Account.

| | |
|---|---|
| ![Charaktere](docs/screenshots/charaktere.png)<br>**Charaktere** mit Wunschzielen, Rollen und Team-Effekten | ![Charakter-Planer](docs/screenshots/charakter-planer.png)<br>**Charakter-Planer** mit Attributen und Index |
| ![ToDo](docs/screenshots/todo.png)<br>**ToDo** mit Herkunft der Items | ![Eigene Teams](docs/screenshots/eigene-teams.png)<br>**Eigene Teams** mit Resonanzen und Effekten |
| ![KI-Teams](docs/screenshots/ki-teams.png)<br>**KI-Teams** als Vorschläge zum Übernehmen | ![Talente](docs/screenshots/talente.png)<br>**Talent-Fenster** mit allen Stufen |
| ![Inventar](docs/screenshots/inventar.png)<br>**Inventar** und Bearbeiten-Modus ohne Scanner | |

## Lizenz
Der Code und die Dokumentation stehen unter der [MIT-Lizenz](LICENSE). Das gilt **nicht** für Spielinhalte: Genshin Impact, Namen, Bilder, Texte und Spielwerte gehören HoYoverse (siehe Hinweis in der Lizenzdatei und den Abschnitt „Bilder und Urheberrecht“). Das Projekt ist inoffiziell, nicht-kommerziell und nicht mit HoYoverse verbunden.

## Schnellstart (nur nutzen)
`GenshinPlaner.exe` in einen eigenen Ordner legen und starten. Der Spielstand (`planer-stand.json`, `eigene-teams.json`) liegt neben der .exe. Beim ersten Start ist er leer; dann „Export laden“ oder „✎ Bearbeiten“ nutzen.
Windows zeigt bei einer unsignierten .exe evtl. „Der Computer wurde durch Windows geschützt“: „Weitere Informationen“ → „Trotzdem ausführen“.

## Version
Die Versionsnummer steht in der Datei [`VERSION`](VERSION). Beim Bauen wird sie in die .exe eingebettet und erscheint im Fenstertitel und oben im Planer. Zum Erhöhen reicht es, die Datei zu ändern und neu zu bauen.

## Bilder und Urheberrecht
Alle Bilder und Spieltexte (Namen, Talent- und Waffentexte) gehören HoYoverse. Sie stammen über die Wiki-Datenbank [gi.yatta.moe](https://gi.yatta.moe) und sind **nicht Teil dieses Repositorys** (`app/daten/bilder/` steht in der `.gitignore`). Dies ist ein inoffizielles Fan-Projekt ohne Verbindung zu HoYoverse.
- Fehlende Bilder holt der Planer bei jedem Aufruf live von `gi.yatta.moe` (braucht Internet).
- Einmal alle Bilder lokal laden (dann auch offline und schneller, und sie landen in der .exe): `go run ./tools/bilder`
- Datenquellen: genshin-db, gi.yatta.moe, Genshin Impact Wiki (Fandom) für Waffen-Herkunft. Meta-Empfehlungen sind Community-Meinungen und werden per KI aus Meta-Seiten zusammengetragen.

# Entwicklung (VS Code)

## Einmalig einrichten
1. **Go installieren**: https://go.dev/dl/ (Windows-Installer) oder in der Konsole `winget install GoLang.Go`. Danach VS Code neu starten.
2. Ordner `GenshinPlaner-Projekt` in VS Code öffnen (Datei → Ordner öffnen).
3. Die vorgeschlagene Erweiterung **Go** (golang.go) installieren. Fragt VS Code nach fehlenden Go-Tools (z. B. `dlv` für den Debugger), auf **Install All** klicken.
4. Optional: deinen Spielstand (`planer-stand.json`, `eigene-teams.json`) in den Ordner `spielstand/` kopieren. Sonst startet der Planer leer.

## Bauen
- **Strg+Umschalt+B** (Task „exe bauen“) → `bin/GenshinPlaner.exe`. Startet **ohne Konsolenfenster** wie ein normales Programm: Der Planer öffnet sich in einem eigenen Fenster (Edge im App-Modus, ohne Adressleiste). Fenster schließen = Programm beendet.
- Task „exe bauen (mit Konsolenfenster)“ → `bin/GenshinPlaner-Konsole.exe`, praktisch zur Fehlersuche (zeigt Port und Spielstand-Ordner).
- **Programm-Icon** (einmalig): Task „Programm-Icon erzeugen (einmalig)“ ausführen (Terminal → Task ausführen …). Er erzeugt aus `icon.png` die Datei `rsrc_windows_amd64.syso` mit Icon und Versionsinfo; ab dann hat jede gebaute .exe das Icon. Lädt dafür einmal das Tool go-winres aus dem Internet.
- Ohne VS Code: `build.cmd` doppelklicken.
- Die .exe kannst du überall hinlegen. Ihr Spielstand liegt immer **neben der .exe** (fehlt er, wird er leer angelegt).

## Debuggen (F5)
Im Debug-Fenster (Strg+Umschalt+D) oben auswählen:
- **Planer debuggen** – startet den Go-Server mit Haltepunkten in `main.go` und öffnet den Browser. Spielstand kommt aus `spielstand/`, die App-Dateien direkt aus `app/`. Änderungen an `app/GenshinPlaner.html` oder `app/daten/*.json` siehst du also sofort mit F5 im Browser, ohne neu zu bauen.
- **Planer + JavaScript-Debugger (Edge)** – startet zusätzlich Edge mit dem VS-Code-Debugger. Dann gehen Haltepunkte direkt im `<script>` von `app/GenshinPlaner.html`. Zeigt Edge beim Start eine Fehlerseite, war der Server noch nicht fertig: einfach F5 im Browser drücken.
- Stoppen: Umschalt+F5.

## Aufbau
| Pfad | Inhalt |
|---|---|
| `main.go` | Lokaler Server (nur 127.0.0.1, Port 8765–8775), liefert `app/` aus, speichert den Spielstand, öffnet den Browser |
| `app/` | Der eigentliche Planer (wird eingebettet) |
| `VERSION` | Versionsnummer (wird eingebettet, erscheint im Titel) |
| `tools/einspielen/` | Trägt neue Charaktere, Waffen, Sets und Items aus einer kleinen Datei in alle Stammdaten ein (`go run ./tools/einspielen neu/x.json`) |
| `tools/metawerk/` | Meta: `fehlt`, `neu`, `neueversion`, `alle` (baut `app/daten/meta/…` aus `meta-quellen/`) |
| `tools/theateraktualisieren/` | Lädt die monatlichen Theater-Daten (Imaginarium Theater) und schreibt `app/daten/theater/theater.json` (`go run ./tools/theateraktualisieren`; Quelle: Watchfuls/imaginarium-theater-planner, erzeugt aus dem Genshin-Wiki) |
| `meta-quellen/` | Meta-Daten, eine Datei pro Charakter (Quelle der erzeugten Meta-Dateien) |
| `app/KI-Rezepte.md` | Einfache Rezepte für KIs: neuer Charakter, Waffe, Set, Item, Meta |
| `tools/pruefen/` | Prüft die Datenbank auf Pflichtfelder und Tippfehler (`go run ./tools/pruefen`) |
| `tools/referenz/` | Referenzskripte (Python), wie die Daten aus yatta erzeugt wurden |
| `app/KI-Vorlage-Patch-Update.md` | Auftrag für eine KI: nach einem Patch neue Charaktere, Waffen, Sets, Meta einpflegen |
| `LICENSE` | MIT-Lizenz für den Code (nicht für Spielinhalte) |
| `tools/bilder/` | Lädt alle Bilder lokal nach `app/daten/bilder/` (`go run ./tools/bilder`) |
| `icon.png` | Quelle für das Programm-Icon |
| `AGENTS.md` | Hinweise für KI-Coding-Agenten |
| `app/vorlage/` | Leerer Spielstand für neue Nutzer |
| `app/README-KI.md` | Anleitung für KIs, die Daten ergänzen |
| `spielstand/` | Dein Spielstand beim Debuggen (nicht in der .exe) |
| `bin/` | Gebaute .exe |

## Neuer Spielpatch: Daten aktualisieren
Neue Charaktere, Waffen, Artefakt-Sets, Materialien und den Meta-Stand kann eine KI einpflegen. Am einfachsten sind die Rezepte in [`app/KI-Rezepte.md`](app/KI-Rezepte.md). Auftrag und Ablauf für einen ganzen Patch stehen in [`app/KI-Vorlage-Patch-Update.md`](app/KI-Vorlage-Patch-Update.md) (dazu `app/README-KI.md` und `app/KI-Vorlage-Meta*.md`). Danach: `go run ./tools/bilder` (Bilder holen), `go run ./tools/pruefen` (Daten prüfen), `VERSION` erhöhen, neu bauen.

## Daten ohne Neubauen ergänzen
Dateien neben der fertigen .exe haben Vorrang vor den eingebetteten. Beispiel: `daten/meta/genshin-builds/meta-7.4.json` und `daten/meta/index.json` neben die .exe legen. Dauerhaft übernimmst du sie, indem du sie nach `app/daten/...` kopierst und neu baust.

## Fenster und Beenden
- Gibt es Edge oder Chrome, öffnet sich ein eigenes Programmfenster (eigenes Profil unter `%LOCALAPPDATA%\GenshinPlaner\Fenster`). Wird es geschlossen, endet das Programm.
- Sonst öffnet sich der Standard-Browser. Die Seite meldet sich alle 20 s beim Programm (`/__ping`); ist der Tab zu, beendet sich das Programm nach etwa 15 Sekunden (spätestens nach 3 Minuten ohne Lebenszeichen).
- Ein zweiter Start öffnet nur ein weiteres Fenster zum laufenden Planer.
- Fehler (z. B. Ordner schreibgeschützt) erscheinen als Windows-Meldung.

## Umgebungsvariablen
`PLANER_DATEN` (Spielstand-Ordner), `PLANER_APP` (App von der Platte), `PLANER_NO_BROWSER=1`, `PLANER_PORT` (erster Port), `PLANER_FENSTER=browser` (normaler Browser-Tab statt eigenem Fenster). Siehe `.vscode/launch.json`.

## Hinweis Windows
Die selbst gebaute .exe ist nicht signiert. Beim ersten Start kann „Der Computer wurde durch Windows geschützt“ erscheinen → „Weitere Informationen“ → „Trotzdem ausführen“.
