# Vorlage für die KI: Meta-Datei bauen

Dieser Text ist ein fertiger Auftrag. Kopiere alles ab „AUFTRAG“ in eine KI mit Internetzugang und hänge `daten/waffen.json`, `daten/artefakte.json`, `daten/charaktere.json`, `daten/meta/index.json` und `daten/meta/meta-vorlage.json` an (oder lasse die KI im Projektordner arbeiten).

## AUFTRAG

Du pflegst die Meta-Datenbank des Genshin-Planers. Erstelle eine neue Datei `daten/meta/meta-<VERSION>.json` für die aktuelle Spielversion `<VERSION>` (z. B. 7.4).

### Regeln
1. **Nur die aktuelle Version.** Nutze nur Seiten, deren Titel oder Datum zur aktuellen Spielversion passt (Game8, GameWith, KQM, Mobalytics, genshin-builds, Prydwen …). Ist eine Seite noch auf einer älteren Version, übernimm den alten Eintrag unverändert aus der Vorgängerdatei und schreibe das in `quellen` und in die `notiz`.
2. **Alte Dateien nie überschreiben.** Neue Version = neue Datei. Starte mit einer Kopie der Vorgängerdatei und aktualisiere sie. Der Planer hat einen Fallback: Fehlt ein Charakter oder ein einzelnes Feld in der neuen Datei, gilt der Wert der nächstälteren Version (die Karte zeigt „aus Meta X“). Es ist trotzdem besser, jeden geprüften Charakter vollständig einzutragen; unveränderte, nicht geprüfte Charaktere darfst du weglassen.
3. **Nur gültige Keys.** Waffen-Keys stehen in `daten/waffen.json`, Set-Keys in `daten/artefakte.json`, Charakter-Keys in `daten/charaktere.json` (GOOD-Format, z. B. `StaffOfHoma`, `EmblemOfSeveredFate`). Gibt es einen Key noch nicht, zuerst dort eintragen (siehe README-KI.md), sonst weglassen.
4. **Rang = Reihenfolge:** 1 = beste Empfehlung, 2 = erste Alternative, 3 = zweite Alternative usw. (F2P, Ersatz, anderes Team). Der Planer sortiert die Auswahllisten nach dem Rang und zeigt „Empfehlung“ bzw. „Alternative · Platz N“. Pro Charakter genau einen Rang-1-Eintrag je Liste, Ränge lückenlos vergeben (gleicher Rang nur bei 2+2-Sets).
5. **Sets:** 4er-Set als `teile: 4`. 2+2-Kombination als zwei Einträge mit `teile: 2` (gleicher Rang, Hinweis in `notiz`).
6. **Hauptwerte** nur für `sands`, `goblet`, `circlet`; erlaubt sind mehrere. Stat-Keys wie in `daten/werte.json` (z. B. `atk_`, `critRate_`, `eleMas`, `enerRech_`, `pyro_dmg_`).
7. **Nebenwerte** in Priorität, je Eintrag `stat` und optional `min` (Mindestwert), `max` (Obergrenze), `richtwert` (ab hier kaum noch Nutzen), `optional: true`. Werte sind Gesamtwerte im Charakterbildschirm.
8. **Nichts erfinden.** Keine Quelle gefunden = Charakter weglassen oder Vorgängereintrag mit Hinweis behalten. Neue Charaktere der Version zuerst in `charaktere.json` anlegen.
9. Kurze `notiz`-Texte (ein Satz, Deutsch). `hinweis` nur für Besonderheiten (z. B. Teamabhängigkeit).
10. **Einzige Quelle für Empfehlungen** sind die Meta-Dateien (eine `empfehlungen.json` gibt es nicht mehr). Der Planer nutzt Rang 1 für „Meta-Build als Ziel“, für das Übernehmen von KI-Teams und für den Index-Idealwert.
11. **Fallback beachten:** Der Planer führt die Dateien je Charakter und je Feld zusammen (älteste zuerst, neuere überschreiben). Ein Feld, das du in der neuen Datei setzt, ersetzt das alte komplett (z. B. die ganze `waffen`-Liste). Willst du einen alten Wert entfernen, setze das Feld leer (`[]`, `""` oder `null`), statt es wegzulassen.

### Ablauf
1. Version, Vorgängerdatei und Charakterliste aus `daten/charaktere.json` lesen.
2. Für jeden Charakter die aktuelle Quelle abrufen, Waffen, Sets, Haupt- und Nebenwerte, Talentziel eintragen.
   Nicht geprüfte Charaktere ohne Quelle zur neuen Version darfst du weglassen; dann gilt automatisch der Eintrag der Vorgängerversion (Karte zeigt „aus Meta X“).
3. Datei als gültiges JSON speichern (UTF-8, keine Kommentare, keine Kommas am Ende).
4. In `daten/meta/index.json` unter `versionen` ergänzen: `{"id":"<VERSION>","label":"<VERSION> (Datum)","datei":"meta-<VERSION>.json"}`; `standard` auf die neue Version setzen.
5. Prüfen (siehe unten) und am Ende kurz berichten: welche Charaktere aktualisiert, welche unverändert, welche Quellen nicht erreichbar waren.

### Format (siehe `daten/meta/meta-vorlage.json`)
```json
{
 "stand": "7.4",
 "quellen": ["Seite, Abrufdatum"],
 "chars": {
  "Nahida": {
   "waffen":  [{"key": "A_KEY", "rang": 1, "notiz": "…"}],
   "sets":    [{"key": "SET_KEY", "teile": 4, "rang": 1, "notiz": ""}],
   "hauptwerte": {"sands": ["eleMas"], "goblet": ["dendro_dmg_"], "circlet": ["critRate_","critDMG_"]},
   "nebenwerte": [{"stat": "critRate_"}, {"stat": "eleMas", "richtwert": 800}],
   "talente": [1, 10, 10],
   "krit_wert": null,
   "hinweis": "",
   "notiz": "",
   "gratis": "optional: Text zu einer gratis/schmiedbaren Alternative",
   "aufgaben": [{"id": "nahida-farm", "title": "optional: konkrete Aufgabe", "desc": "…"}]
  }
 }
}
```
`krit_wert` = Ziel für 2 × KT + KSCH aus den Nebenwerten der 5 Artefakte (Supports: `null`).
`gratis` (optional) = kurzer Text zu einer gratis oder schmiedbaren Waffe für den Charakter. `aufgaben` (optional) = Liste mit Farm-/Bau-Aufgaben (wird gespeichert, derzeit nicht angezeigt). Beide werden wie alle Felder aus älteren Versionen übernommen, wenn sie fehlen.

### Prüfliste vor dem Abgeben
- JSON ist gültig (z. B. `python3 -m json.tool datei.json`).
- Jeder `key` in waffen/sets existiert in `daten/waffen.json` bzw. `daten/artefakte.json`; jeder Charakter-Key in `daten/charaktere.json`.
- Waffentyp passt zum Charakter (Schwert/Zweihänder/Stangenwaffe/Bogen/Katalysator).
- Pro Liste genau ein Rang-1-Eintrag; `teile` ist 2 oder 4.
- Hauptwert-Stats sind für den Slot erlaubt (Sands: `atk_ hp_ def_ eleMas enerRech_`, Goblet: Element-Schaden/`physical_dmg_` oder `atk_ hp_ def_ eleMas`, Circlet: `critRate_ critDMG_ heal_ atk_ hp_ def_ eleMas`).
- `index.json` enthält die neue Version; ältere Dateien sind unverändert.
- Im Projekt: `go run ./tools/pruefen` meldet 0 Fehler (prüft auch alle Meta-Keys).
