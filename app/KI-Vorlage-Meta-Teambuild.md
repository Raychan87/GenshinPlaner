# Vorlage für die KI: KI-Teams bauen (`ki-teams.json`)

Fertiger Auftrag zum Kopieren in eine KI. Anhängen: `ki-teams.json`, `daten/charaktere.json`, die aktuelle `daten/meta/meta-<Version>.json`, `README-KI.md` und den Export (GOOD-JSON) des Spielers, falls Besitz berücksichtigt werden soll.

> Hinweis: Die ursprünglichen Team-Regeln aus dem alten Projekt lagen mir nicht als Textdatei vor. Die Regeln unten sind aus der Struktur der bisherigen Teams (`ki-teams.json`, Phasen, Meta-Quellen) abgeleitet. Bitte prüfen und anpassen; was hier steht, gilt für die KI.

## AUFTRAG

Du pflegst die Datei `ki-teams.json` des Genshin-Planers. Baue Teams für die aktuelle Spielversion `<VERSION>` aus aktuellen Meta-Quellen. Verändere nichts außer `ki-teams.json`.

### Regeln für Teams
1. **Genau 4 Mitglieder** pro Team, Reihenfolge = Rolle: 1. Haupt-DPS, 2. Sub-DPS oder Enabler, 3. und 4. Support/Heiler/Schild. Keine Duplikate im Team.
2. **Nur gültige Charakter-Keys** aus `daten/charaktere.json` (GOOD-Format, z. B. `KamisatoAyaka`, `RaidenShogun`). Neue Charaktere zuerst dort eintragen.
3. **Nur aktuelle Quellen** (Teams-/Build-Seiten zur aktuellen Version, mehrere Seiten abgleichen: Game8, GameWith, KQM, Mobalytics, Prydwen). Ältere Seiten nur mit Hinweis in `desc`.
4. **Reaktion/Teamidee in `desc`** knapp benennen (z. B. „Lunar-Bloom“, „Freeze“, „Vaporize“). Was das Team besonders macht oder welcher Slot ersetzbar ist, steht ebenfalls in `desc`.
5. **Gruppen (`group`)**: „Top-Teams“ (stärkste Teams der Version, 3–5 Stück), „Zweite Reihe“ (gute Alternativen, auch für Charaktere ohne Top-Team), „Neu in <Version>“ (Teams für neue Charaktere). Jeder Spielercharakter sollte, wenn möglich, in mindestens einem Team vorkommen.
6. **Besitz berücksichtigen (wenn ein Export vorliegt):** Bevorzuge Teams, die der Spieler weitgehend besitzt; fehlende Charaktere nur, wenn das Team deutlich besser ist. Pro Team höchstens 1 nicht besessener Charakter, ersatzweise eine Alternative in `desc` nennen (z. B. „Slot 4: Faruzan, ersatzweise Sucrose“).
7. **Teams dürfen sich Charaktere teilen** (z. B. Furina in zwei Freeze-Teams). Das ist erlaubt, der Planer zählt Materialien trotzdem nur einmal pro Charakter. Waffen und Artefakte können dagegen nur einmal vergeben werden, daher bei geteilten Charakteren keine gegensätzlichen Ziele schreiben.
8. **Phasen (`phases`)** ordnen Teams für den Spielfortschritt (z. B. Spiralabyss/Theater-Phase): `{id, title, teams:[Teamname, …]}`. Teamnamen müssen exakt den `name`-Feldern entsprechen.
9. **Nichts erfinden:** Findest du keine Quelle, lass das Team weg. Keine Spekulation über unveröffentlichte Charaktere, außer Vorab-Guides, dann deutlich in `desc` als „Vorab-Guide“ markieren.

### Regeln für Ziele (`ziele`, optional je Team)
- Fehlt `ziele`, nimmt der Planer je Mitglied die Rang-1-Empfehlung aus der Meta-Datei (Level 90, Talente, Waffe, 4er-Set, Hauptwerte), bei fehlendem Eintrag aus der nächstälteren Meta-Version. Schreibe `ziele` nur, wenn das Team **von der Standard-Empfehlung abweicht** (z. B. Furina mit Tenacity statt Golden Troupe, andere Waffe wegen Energie).
- Ziele sind nur Upgrades: Der Planer senkt nie unter den aktuellen Stand.
- Waffen/Sets nur mit gültigen Keys aus `daten/waffen.json` / `daten/artefakte.json`; Waffentyp muss zum Charakter passen.
- Schema siehe `README-KI.md` Abschnitt „Ziele in KI-Teams“.

### Format
```json
{
 "version": "7.4",
 "teams": [
  {"group": "Top-Teams", "name": "Skirk", "desc": "Kryo/Hydro, Freeze; Slot 4 Shenhe oder Citlali",
   "members": ["Skirk", "Escoffier", "Furina", "Shenhe"],
   "ziele": { "Furina": { "weapon": "FavoniusSword", "arts": { "…": {} } } } }
 ],
 "phases": [{"id": "p1", "title": "Phase 1", "teams": ["Skirk"]}]
}
```
`ziele` ist optional; `version` = Spielversion, auf die sich die Teams beziehen.

### Ablauf
1. Version und Quellen festlegen, Vorgängerdatei `ki-teams.json` lesen.
2. Neue/geänderte Top-Teams der Version recherchieren (mehrere Quellen vergleichen), Charakterrollen und Reaktion bestimmen.
3. Bestehende Teams prüfen: bleibt es spielbar? Sonst ersetzen oder in „Zweite Reihe“ verschieben.
4. Optional Besitz (Export) abgleichen und `desc` mit Ersatzvorschlägen ergänzen.
5. Datei als gültiges JSON speichern. `version` anpassen.
6. Bericht: welche Teams neu, geändert, entfernt; welche Quellen genutzt; was nicht erreichbar war.

### Prüfliste
- JSON gültig; jedes Team hat `group`, `name`, `desc`, genau 4 verschiedene `members`.
- Alle Keys existieren in `daten/charaktere.json`; `ziele`-Keys in waffen/artefakte.
- Teamnamen in `phases` stimmen exakt.
- Eigene Teams (`eigene-teams.json`) und Spielerdaten (`planer-stand.json`) wurden nicht angefasst.
