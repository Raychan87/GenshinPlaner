# Vorlage für die KI: Datenbank nach einem Spielpatch aktualisieren

Fertiger Auftrag. Kopiere alles ab „AUFTRAG“ in eine KI mit Internetzugang und Dateizugriff auf das Projekt (oder lass die KI direkt im Projektordner arbeiten). **Zuerst `KI-Rezepte.md` lesen** (fertige Rezepte und Werkzeuge: `tools/einspielen`, `tools/metawerk`; damit werden Charaktere, Waffen, Sets, Items und Meta ohne Handarbeit in den großen Dateien eingepflegt). Zusätzlich lesen lassen: `README-KI.md` (Dateiübersicht), `KI-Vorlage-Meta.md` und `KI-Vorlage-Meta-Teambuild.md`.

Dieses Dokument ist der Ablauf für **neue Spielinhalte**: neue Charaktere, Waffen, Artefakt-Sets, Materialien, Talente und der neue Meta-Stand. Der Planer selbst (HTML) wird dafür **nicht** geändert.

## AUFTRAG

Du pflegst die Datenbank des Genshin-Planers. Es ist ein neuer Spielpatch `<VERSION>` (z. B. 7.4) erschienen. Bringe `app/daten/` (im Projekt) bzw. `daten/` (im ausgelieferten Planer) auf diesen Stand. Arbeite die Schritte der Reihe nach ab und berichte am Ende.

### Harte Regeln
1. **Nur Daten ändern**, nie `GenshinPlaner.html` oder den Go-Code. Fehlt dem Planer etwas, schreib es im Bericht auf.
2. **Spielstand nie anfassen:** `planer-stand.json`, `eigene-teams.json` gehören dem Nutzer.
3. **Nichts erfinden.** Ist ein Wert unbekannt (z. B. Grundwerte eines Vorab-Charakters), lass das Feld oder den Eintrag weg und nenne es im Bericht. Geschätzte Rollen: `geprueft:false`.
4. **Fremden Code nie ausführen.** Datenquellen (yatta, genshin-db, Wikis, Meta-Seiten) nur als JSON/Text lesen. Ein npm-/pip-Paket von dort nicht starten.
5. **Keys = GOOD-Keys:** englischer Name, jedes Wort groß, ohne Leerzeichen, Bindestriche, Apostrophe und Satzzeichen. Beispiele: „Hu Tao“ → `HuTao`, „Sword of Descension“ → `SwordOfDescension`, „Mistsplitter Reforged“ → `MistsplitterReforged`, „Gilded Dreams“ → `GildedDreams`. Es gibt Ausnahmen. Prüfe den Key nach Möglichkeit an einem echten Scanner-Export (Irminsul, Inventory Kamera) und nenne unsichere Keys im Bericht.
6. **Meta: neue Version = neuer Ordner in `meta-quellen/`.** Alte Versionen nie überschreiben. Erzeugte `app/daten/meta/*/meta-*.json` nie von Hand ändern (`go run ./tools/metawerk alle`).
7. **Neue Charaktere/Waffen/Sets/Items nur mit `go run ./tools/einspielen`** (Rezepte A bis D), nicht von Hand in `charaktere.json`, `waffen.json` usw.
7. Deutsche Namen und Texte (`de`, Talente) kommen aus der deutschen Quelle (`/api/v2/de/…`).
8. Gültiges JSON, UTF-8, vorhandene Einrückung und Struktur beibehalten.

### Quellen
- **gi.yatta.moe** (deutsch, kennt neue Patches früh): Listen `https://gi.yatta.moe/api/v2/de/avatar`, `/weapon`, `/reliquary`, `/material`; Details `…/avatar/<id>`, `…/weapon/<id>`, `…/reliquary/<id>`, `…/material/<id>`. Englische Namen (für Keys): `/api/v2/en/…`. Bilder: `https://gi.yatta.moe/assets/UI/<Datei>.png` (Artefakte unter `reliquary/`).
- **genshin-db** (JSON-Daten, nur Dateien lesen, Paket-Code nicht ausführen): Grundwerte, Wachstumskurven. Sein Stand hinkt neuen Patches oft hinterher.
- **genshin-impact.fandom.com** (API `api.php?action=parse&prop=wikitext&page=…`, Felder `|obtain=`, `|quest=`): Herkunft von Waffen.
- Meta-Seiten (Game8, genshin-builds, KQM, Prydwen …) nur für `meta/`, siehe `KI-Vorlage-Meta.md`.
- Referenzskripte, mit denen der Bestand erzeugt wurde: `tools/referenz/` (Python, Pfade anpassen; sie zeigen genau, wie yatta-Felder in unsere Dateien übersetzt werden).

### Schritt 1: Was ist neu?
Vergleiche die yatta-Listen mit den Keys in `charaktere.json`, `waffen.json`, `artefakte.json`. Alles, was fehlt, ist neu. Schreib dir eine Liste: neue Charaktere, Waffen, Sets, plus neue Materialien, die dazu gehören. Auch Änderungen an Bestehendem prüfen (z. B. Namenskorrekturen, neue Konstellationstexte).

### Schritt 2: Materialien zuerst
Neue Charaktere und Waffen brauchen Material-Keys. In `daten/materialien.json`:
- `mats.<Key>` = `["Deutscher Name", Seltenheit, ID]` (ID = yatta-Material-ID, Key = GOOD-Schreibweise des englischen Namens).
- `chains` = Stufenketten zusammengehöriger Items, Liste von Listen, niedrigste Stufe zuerst (z. B. Edelstein-Splitter → Bruchstück → Brocken → Edelstein). Eine neue Kette nur anlegen, wenn sie noch nicht existiert.
- `weekly` = Wochenboss-Drops (Gruppen aus drei Items).
- `herkunft.<Key>` = `{"art": "Monster|Bossmonster|Gebietssäuberung|Domäne|Sammelitem|Sonstiges", "text": "Name/Ort/Wochentage"}` (aus yatta `source` und `additions.droppedBy`, Logik in `tools/referenz/herkunft.py`).
- Bild: `bilder/items/UI_ItemIcon_<ID>.png` (holt `go run ./tools/bilder`).

### Schritt 3: Neuer Charakter
Für jeden neuen Charakter diese Dateien (Key = GOOD-Key). Die Spalte „Pflicht“ sagt, ob der Planer ohne das Feld nicht richtig arbeitet.

| Datei | Eintrag | Pflicht |
|---|---|---|
| `charaktere.json` → `chars.<Key>` | `de`, `el` (Pyro, Hydro, Anemo, Electro, Dendro, Cryo, Geo), `icon` (`UI_AvatarIcon_<Name>`), `wt` (Waffentyp S Schwert, C Zweihänder, P Stangenwaffe, B Bogen, K Katalysator), `rar` (4/5), `prof`, optional `k3`/`k5` (welches Talent C3/C5 erhöht: `auto`, `skill` oder `burst`) | ja |
| `prof` in `charaktere.json` | `spec` (regionale Besonderheit), `boss` (Boss-Material), `weekly` (Wochenboss-Material), `gem` (4er-Kette), `com` (3er-Kette Gegner-Drops), `book` (3er-Kette Talentbücher), alles Material-Keys. Aus yatta `avatar/<id>` → `ascension` (alle Item-IDs), nach Materialtyp sortiert (siehe `tools/referenz/farmprofile.py`) | ja, sonst rechnet die ToDo nicht |
| `grundwerte.json` → `chars.<Key>` | `base` [LP, ANG, VTD] auf Stufe 1, `curve` [LP-Kurve, ANG-Kurve, VTD-Kurve], `asc` (Stat-Key des Aufstiegsbonus, z. B. `critDMG_`), `promo` = 7 Zeilen je Aufstieg [LP, ANG, VTD, Bonus]. Neue Wachstumskurven in `kurven` ergänzen, falls nötig | ja für Attribute und Charakter-Planer |
| `rollen.json` → `chars.<Key>` | `rollen` (Haupt-DPS, Sub-DPS, Support, Heiler, Schild; wichtigste zuerst), `skaliert` (atk, hp, def, em), optional `skaliert2`, `talentgewicht`; `geprueft:false`, wenn nicht aus einer Quelle belegt | empfohlen |
| `talente/<Key>.json` | `auto`, `skill`, `burst` je `{name, desc, rows:[[Label,[Wert je Stufe]]]}`, `passiv:[{name,desc}]`, `kons:[{name,desc}]`. Aus yatta `avatar/<id>` → `talent` und `constellation`; Platzhalter wie `{NON_BREAK_SPACE}`, `{M#}{F#}`, `<color>` bereinigen (Funktion `clean` in `tools/referenz/talente.py`) | empfohlen |
| `teameffekte.json` → `chars.<Key>` | Liste `{tag, quelle, art, text}` für Team-Effekte, die der Charakter auslöst oder bekommt. Suchbegriffe in seinen Talenttexten: Hexerei, Mondomen (Anfänglicher/Reifer Glanz), Leuchten, Mond unter Strom, Mondspross, Mond-Kristallisation, Stellar-…, Nachtseele, Arkhe (Ousia/Pneuma). `art`: skill, burst, passiv, kons (erst ab dieser Konstellation). Neue Mechaniken: neuer `tag`, dazu Eintrag unter `mechaniken` bzw. `reaktionen` | optional |
| `bilder/charaktere/UI_AvatarIcon_<Name>.png` | holt `go run ./tools/bilder` | nein |

### Schritt 4: Neue Waffe
| Datei | Eintrag |
|---|---|
| `waffen.json` → `weapons.<Key>` | `de`, `rar` (1–5), `type` (S/C/P/B/K), `icon` (Teil nach `UI_EquipIcon_`, z. B. `Bow_Troupe`), `prof` = `{dom:[4er-Kette Waffen-Domäne], elite:[3er-Kette], com:[3er-Kette]}` aus yatta `weapon/<id>` → `ascension` |
| `grundwerte.json` → `weapons.<Key>` | `atk` [Grund-ANG Stufe 1, Kurve], `promo` (7 Aufstiegswerte), `sub` [Nebenwert-Typ, Startwert, Kurve] |
| `herkunft.json` → `weapons.<Key>` | `gebet` (nicht eintragen, 5★ ohne Eintrag gilt als Gebet), `schmiede`, `angeln`, `shop`, `bp`, `standard`, `quest`, `event`. Bei `quest`/Sonderfällen den deutschen Questnamen in Klammern unter `hinweise.<Key>` (damit man googeln kann) |

### Schritt 5: Neues Artefakt-Set
| Datei | Eintrag |
|---|---|
| `artefakte.json` → `sets.<Key>` | `de`, `icon` (z. B. `15032_4`, die Endziffer ist egal, der Planer setzt den Slot selbst), `b2`, `b4`, `rar`. Sets, die nur eine Krone/Kopf-Teil haben, brauchen `nurKrone:true` |
| `werte.json` → `set2all.<Key>` | 2er-Bonus als `["stat", Wert]` für den Rechner (z. B. `["atk_", 18.0]`). Hat das Set keinen rechenbaren Stat-Bonus, weglassen |
| Bilder | `bilder/artefakte/UI_RelicIcon_<id>_1…5.png` (holt `go run ./tools/bilder`) |

### Schritt 6: Meta-Stand
Folge `KI-Rezepte.md` Rezept E und F und `KI-Vorlage-Meta.md`: `metawerk neueversion`, Charaktere in `meta-quellen/`, `metawerk alle`, Eintrag in `app/daten/meta/index.json`, `standard` auf die neue Version. Alle Empfehlungen stehen nur in den Meta-Dateien. Fehlt ein Charakter oder Feld in der neuen Datei, nimmt der Planer automatisch den Wert aus der nächstälteren Version; neue Charaktere müssen also mindestens in der neuen Datei stehen, unveränderte dürfen fehlen. Neue Charaktere/Waffen/Sets dort zuerst aufnehmen (Schritte 3–5), dann empfehlen. Waffen und Sets, die du in der Meta nennst, müssen in den Stammdaten existieren.

### Schritt 7: KI-Teams
Optional nach `KI-Vorlage-Meta-Teambuild.md`: neue Teams in `ki-teams.json`. Mitglieder-Keys müssen in `charaktere.json` stehen.

### Schritt 8: Bilder holen
Im Projektordner: `go run ./tools/bilder`. Das lädt alle fehlenden Bilder nach `app/daten/bilder/`. Ein 404 für ein einzelnes Bild ist ein Hinweis, kein Fehler (der Planer zeigt dann einen Platzhalter).

### Schritt 9: Prüfen
Im Projektordner: `go run ./tools/pruefen`. Das Programm prüft JSON-Gültigkeit, Pflichtfelder, Material-Verweise, Meta-Dateien (Aufbau, Keys, Stat-Namen je Slot, Rang, kaputte Umlaute) und KI-Team-Mitglieder.
- **Fehler** (Rückgabe 1) müssen weg sein.
- **Warnungen** durchgehen: Betreffen sie deine neuen Einträge, behebe sie oder nenne den Grund im Bericht. Alte Warnungen (z. B. fehlende Herkunft älterer 4★-Waffen) sind bekannt.
Zusätzlich einmal den Planer starten (`PLANER_APP=./app PLANER_DATEN=./spielstand go run .`), einen neuen Charakter in „Charakter-Planer“ öffnen und das Talent-Fenster aufrufen.

### Schritt 10: Abschluss
1. `VERSION` erhöhen: neuer Spielinhalt = Minor (z. B. `1.1.0` → `1.2.0`), reine Korrekturen = Patch.
2. Schreibe einen kurzen Bericht auf Deutsch: was neu ist (Charaktere, Waffen, Sets, Materialien), welche Quellen du benutzt hast, was unsicher ist (Keys, `geprueft:false`, fehlende Grundwerte), und was du nicht schaffen konntest.

### Checkliste je neuem Charakter
- [ ] `charaktere.json` (inkl. `wt`, `rar`, `icon`, `prof`, `k3`/`k5`)
- [ ] Materialien in `materialien.json` (inkl. `chains`, `herkunft`)
- [ ] `grundwerte.json`
- [ ] `rollen.json`
- [ ] `talente/<Key>.json`
- [ ] `teameffekte.json` (falls zutreffend)
- [ ] Meta-Eintrag
- [ ] Bild geholt, `go run ./tools/pruefen` ohne Fehler
