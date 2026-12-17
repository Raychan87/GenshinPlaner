# Anleitung für die KI: Daten nach einem Spielpatch ergänzen

Der Planer (HTML) enthält keine Spieldaten. Alles liegt in `daten/*.json`. Nach einem Patch nur diese Dateien ergänzen, die HTML nicht anfassen.

| Datei | Inhalt | Neuer Eintrag |
|---|---|---|
| `daten/charaktere.json` | `chars.<Key>` mit `de`, `el` (Element), `icon`, `prof` (spec, gem, com, boss, Talentbücher) | neuen Key unter `chars` |
| `daten/waffen.json` | `weapons.<Key>` mit `de`, `rar`, `type` (S/C/P/B/K), `icon`, optional `prof` | neuen Key unter `weapons` |
| `daten/artefakte.json` | `sets.<Key>` mit `de`, `icon` | neuen Key unter `sets` |
| `daten/materialien.json` | `mats.<Key>` = [Name, Seltenheit, ID]; Stufenketten in `chains`; Wochenboss in `weekly` | neues Material + ggf. Kette |
| `daten/meta/meta-<Version>.json` + `daten/meta/index.json` | **Meta-Datenbank, eine Datei pro Spielpatch** (z. B. `meta-7.3.json`). Nach einem Patch: neueste Datei kopieren, anpassen, unter neuer Version speichern und in `index.json` eintragen (`standard` auf die neue Version setzen). Alte Dateien nie überschreiben. Der Planer hat einen Umschalter „Meta-Stand“. **Fallback:** Fehlt ein Charakter oder ein Feld im gewählten Stand, nimmt der Planer den Wert aus der nächstälteren Meta-Datei (Karte zeigt dann „aus Meta 7.2“). Eine neue Datei darf also nur geänderte/neue Charaktere enthalten. Optionale Felder: `gratis` (Text zu schmiedbarer/gratis Alternative), `aufgaben`. Eine eigene `empfehlungen.json` gibt es nicht mehr, alles steht in den Meta-Dateien. Inhalt je Datei: je Charakter empfohlene Waffen und Sets mit Rang (1 = Empfehlung, ab 2 = Alternative), Hauptwerte, Nebenwerte mit Zielen (`min`, `max`, `richtwert`, `optional`), Krit-Wert-Ziel, Talente, Notiz und Hinweis. Schema steht in der Datei selbst. Der Planer markiert diese Einträge in den Auswahllisten und sortiert sie nach oben. | bei neuer Meta: Einträge je Charakter-Key aus aktuellen Quellen (nur Seiten zur aktuellen Version) neu schreiben, `stand` und `quellen` anpassen |
| `daten/werte.json` | Tabellen für Detailkarten und Rechner: Artefakt-Hauptwerte (`hauptwerte`), 2er-Set-Boni (`set2all`), Ziele für KT/Aufladerate/EK (`crcap`, `erz`, `emz`), feste Extra-Boni (`extra`) | neues Set in `set2all` als `["stat", Wert]`, neue Ziele je Charakter-Key |
| `daten/grundwerte.json` | Grundwerte für den Werte-Rechner: `chars.<Key>` mit `base` [LP, ANG, VTD], `curve`, `asc` (Aufstiegswert-Typ) und `promo` je Aufstiegsstufe [LP, ANG, VTD, Aufstiegswert]; `weapons.<Key>` mit `atk` [Grundwert, Kurve], `promo` und `sub` [Typ, Grundwert, Kurve]; `kurven` = Wachstumskurven je Level | neuer Charakter oder neue Waffe nach gleichem Schema, Werte z. B. aus genshin-db |
| `daten/herkunft.json` | Herkunft von Waffen (`weapons.<Key>` = schmiede, angeln, shop, bp, standard, quest, event) | neue Waffe mit Kategorie eintragen |
| `ki-teams.json` | KI-Teams (`teams`: group, name, desc, members, optional `ziele`) und `phases` | Teams ersetzen oder ergänzen |

Regeln: Keys sind die GOOD-Keys aus dem Export (z. B. `Nefer`, `SwordOfDescension`), damit der Import sie findet. Gültiges JSON, UTF-8, deutsche Namen in `de`. Eigene Teams des Nutzers (`eigene-teams.json`) und `planer-stand.json` nie überschreiben.

## Ziele in KI-Teams

Beim Klick auf „Team übernehmen“ werden für jedes Mitglied Wunschziele gesetzt. Ohne Angabe nimmt der Planer die Empfehlung aus der Meta-Datei (`daten/meta/`, Rang 1) (Level 90, Talente, Waffe, 4er-Set, Hauptwerte). Eigene Ziele pro Team gehen über `ziele`:

```json
{"group":"Top-Teams","name":"Skirk","desc":"Kryo/Hydro","members":["Skirk","Escoffier","Furina","Shenhe"],
 "ziele":{"Skirk":{"level":90,"talent":{"auto":1,"skill":10,"burst":10},"weapon":"FinaleOfTheDeep","weaponLevel":90,
   "arts":{"flower":{"set":"FinaleOfTheDeepGalleries","main":["hp"]},"plume":{"set":"FinaleOfTheDeepGalleries","main":["atk"]},
           "sands":{"set":"FinaleOfTheDeepGalleries","main":["atk_"]},"goblet":{"set":"FinaleOfTheDeepGalleries","main":["cryo_dmg_","atk_"]},
           "circlet":{"set":"FinaleOfTheDeepGalleries","main":["critRate_","critDMG_"]}}}}}
```
Hauptwert-Keys: hp, atk, hp_, atk_, def_, eleMas, enerRech_, critRate_, critDMG_, heal_, pyro_dmg_, hydro_dmg_, anemo_dmg_, electro_dmg_, dendro_dmg_, cryo_dmg_, geo_dmg_, physical_dmg_.


## Neuer Patch: kompletter Ablauf
Schritt für Schritt (neue Charaktere, Waffen, Sets, Materialien, Talente, Meta, Prüfung): `KI-Vorlage-Patch-Update.md`.

## Meta-Datei per KI bauen
Fertiger Auftrag (Prompt, Regeln, Format, Prüfliste): `KI-Vorlage-Meta.md`. Leere Beispieldatei: `daten/meta/meta-vorlage.json` (wird vom Planer nicht geladen, nur in `index.json` eingetragene Versionen).

## Alle Charaktere, Besitz und Ausblenden
Der Planer zeigt alle Charaktere aus `daten/charaktere.json` plus alle Charaktere des Exports. Wer nicht im Export steht, erscheint grau („nicht im Besitz“). Nach einem neuen Import ist ein frisch gezogener Charakter automatisch normal sichtbar. Neue Charaktere/Waffen/Sets nach einem Patch also nur in `daten/*.json` ergänzen (Bilder: Feld `icon`; ohne Icon zeigt der Planer Initialen bzw. kein Bild). Die Kopfzeilen-Option „Nicht Besitzbares ausblenden“ versteckt nicht besessene Charaktere, Gebets-Waffen (Herkunft gacha/unbekannt) und Sets ohne Inventar-Teile.

Auftrag zum Teams bauen (`ki-teams.json`): `KI-Vorlage-Meta-Teambuild.md`.

## Bilder (`daten/bilder/`)
Alle Bilder liegen lokal: `daten/bilder/charaktere/UI_AvatarIcon_<Name>.png`, `waffen/UI_EquipIcon_<icon>.png`, `artefakte/UI_RelicIcon_<id>_<slot>.png` (Slot 1 Kelch, 2 Feder, 3 Krone, 4 Blume, 5 Sanduhr), `items/UI_ItemIcon_<id>.png`. Der Dateiname ergibt sich aus dem Feld `icon` in den Daten-JSONs. Fehlt eine Datei, lädt der Planer sie aus dem Netz (https://gi.yatta.moe/assets/UI/…, Artefakte unter `reliquary/`). Nach einem Patch: Bild von dort herunterladen und unter demselben Namen ablegen. Die Liste aller Charaktere, Waffen und Sets mit Icon-Namen liefert `https://gi.yatta.moe/api/v2/de/avatar` (bzw. `weapon`, `reliquary`).

## Rollen und Index (`daten/rollen.json`)
Je Charakter: `rollen` (Haupt-DPS, Sub-DPS, Support, Heiler, Schild), `skaliert` (atk/hp/def/em), optional `skaliert2`, optional `talentgewicht {auto,skill,burst}`, `geprueft:false` = noch zu bestätigen. Der Charakter-Planer berechnet daraus einen Index: Skalierungswert × (1 + KT × KSCH) × (1 + Element-SCH-Bonus) × Talent-Faktor × Aufladerate-Abzug (unter dem `min` der Meta-Nebenwerte). Konstellationen C3/C5 erhöhen Talentstufen (`k3`/`k5` in charaktere.json).

## Material-Herkunft und Farm-Profile
`daten/materialien.json` → `herkunft` (je Item `art`: Monster, Bossmonster, Gebietssäuberung, Domäne, Sammelitem, Sonstiges; `text`: Name/Ort/Wochentage). Die ToDo-Liste zeigt das in der Spalte „Herkunft“. Farm-Profile (`prof`) stehen bei jedem Charakter (spec, gem, com, boss, book, weekly) und jeder Waffe (dom, elite, com). Quelle für neue Einträge: `https://gi.yatta.moe/api/v2/de/avatar/<id>` bzw. `/weapon/<id>` (Feld `ascension` = alle benötigten Item-IDs) und `/material/<id>` (Felder `type`, `source`, `additions.droppedBy`). Neue Items in `mats` als `Key: [Name, Seltenheit, ID]` ergänzen (Key = GOOD-Schreibweise des englischen Namens) und das Bild als `daten/bilder/items/UI_ItemIcon_<ID>.png` ablegen.

## Team-Effekte (`daten/teameffekte.json`)
`resonanz` (Elementarresonanz-Texte), `mechaniken` (Hexerei, Mondomen, Leuchten, Nachtseele, Arkhe), `reaktionen` (Mondreaktionen und Stellar-Reaktionen mit benötigten Elementen) und `chars` (je Charakter: tag, quelle = Talent/Passiv/Konstellation, art, text). `chars` wird aus den Talenttexten in `daten/talente/` erzeugt (Suchbegriffe: Hexerei, Reifer/Anfänglicher Glanz, „Leuchten –“, Mond unter Strom, Mondspross, Mond-Kristallisation, Stellar-…, Nachtseele, Ousia/Pneuma). Nach einem Patch neue Charaktere ergänzen; neue Mechaniken als neuen Tag eintragen.

## Eigenständiges Programm (`programm/`)
`GenshinPlaner.exe` enthält den ganzen Planer (HTML, `daten/`, Bilder, KI-Teams, Vorlagen). Start per Doppelklick: ein Konsolenfenster startet den lokalen Server (Port 8765, sonst bis 8775) und öffnet den Browser. Fenster schließen = beenden.
- Spielstand: `planer-stand.json` und `eigene-teams.json` liegen **neben der .exe**. Fehlen sie, legt das Programm sie leer an (wie `vorlage/`). Ein neuer Nutzer startet also leer und lädt seinen GOOD-Export über „Export laden“.
- Dateien neben der .exe haben Vorrang vor den eingebetteten. Eine KI kann also z. B. `daten/meta/meta-7.4.json` plus `daten/meta/index.json` neben die .exe legen, ohne neu zu bauen.
- Neu bauen: VS-Code-Projekt `GenshinPlaner-Projekt` (dort liegt dieser Planer unter `app/`; Quelle `main.go`, Strg+Umschalt+B baut, F5 debuggt). Projektdateien auch in `programm/`.

## Bearbeiten-Modus (ohne Scanner)
Knopf „✎ Bearbeiten“ oben (automatisch an, wenn kein Charakter im Spielstand ist). Dann: „+ Besitze ich“ an grauen Karten, Ist-Stand-Box in jeder eigenen Karte (Level, Konst., Talente, Waffe), im Charakter-Planer „Als Ist-Stand übernehmen“ (schreibt auch Waffe und Artefakte), Reiter „Inventar“ (Waffen-Kopien, Materialien, GOOD-Download), in der ToDo ist „Hast du“ eintippbar. Alles landet in `planer-stand.json` → `export` im GOOD-Format (`source: "Genshin-Planer (manuell)"`, `bearbeitet` = Zeitstempel). Ein neuer Scanner-Import ersetzt `export` (mit Rückfrage).
