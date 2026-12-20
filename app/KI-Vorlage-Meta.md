# Vorlage für die KI: Meta-Empfehlungen pflegen

Das ist ein fertiger Auftrag. Die Befehle und das Format stehen ausführlich in **`app/KI-Rezepte.md`** (Rezept E und F). Hier die Kurzfassung für den Meta-Auftrag.

## AUFTRAG

Du pflegst die Meta-Daten des Genshin-Planers für die Spielversion `<VERSION>` (z. B. 7.3) und die Quelle `<quelle>` (`genshin-builds`, `gamewith` oder eine neue). **Es gibt pro Charakter eine eigene kleine Datei.** Du bearbeitest nie die großen erzeugten Dateien.

### Wo was liegt
- `meta-quellen/<quelle>/<version>/<CharKey>.json`: **hier arbeitest du** (ein Charakter, 2 bis 3 KB)
- `meta-quellen/<quelle>/<version>/_meta.json`: Kopfdaten (`stand`, `quellen`)
- `meta-quellen/_vorlage/`: Vorlagen
- `app/daten/meta/<quelle>/meta-<version>.json`: **erzeugt**, nicht von Hand ändern
- `app/daten/meta/index.json`: Liste der Quellen und Versionen (von Hand pflegen, siehe unten)

### Ablauf (immer genau so)
1. `go run ./tools/metawerk fehlt` zeigt, welche Charaktere in welcher Quelle und Version noch fehlen.
2. Pro Charakter: `go run ./tools/metawerk neu <quelle> <version> <CharKey>`, dann die Datei füllen (Format und Regeln: `KI-Rezepte.md`, Rezept E).
3. Quelle abrufen (nur die **aktuelle** Version der Seite, nur lesen). genshin-builds: `https://genshin-builds.com/en/character/<slug>`.
4. `go run ./tools/metawerk alle`. Bei Fehlern: Meldung lesen, in der genannten Datei beheben, wiederholen. Es wird erst geschrieben, wenn alles fehlerfrei ist.
5. `go run ./tools/pruefen` muss 0 Fehler melden.
6. Bericht an den Nutzer: welche Charaktere neu oder geändert, welche Seiten nicht erreichbar oder noch auf alter Version waren.

### Neue Version
`go run ./tools/metawerk neueversion <quelle> <version>`, `quellen` in der neuen `_meta.json` füllen, den ausgegebenen Block in `app/daten/meta/index.json` oben unter `versionen` eintragen. Weiter wie oben. Einzelheiten: `KI-Rezepte.md`, Rezept F.

### Regeln
1. Nur die **aktuelle** Version einer Quelle. Ist die Seite noch alt: Charakter weglassen. Der Planer nimmt dann automatisch den Wert der nächstälteren Version (Fallback je Charakter und Feld laut `index.json`).
2. Alte Versionen nie überschreiben, neue Version = neuer Ordner.
3. Nur gültige Keys (`charaktere.json`, `waffen.json`, `artefakte.json`, `werte.json`). `metawerk` lehnt Unbekanntes ab. Nichts erfinden.
4. Ein Rang-1-Eintrag je Liste, Ränge lückenlos. Sets: 4er als `teile: 4`, 2+2 als zwei Einträge mit `teile: 2` und gleichem Rang.
5. Fallback-Regel: Ein gesetztes Feld ersetzt das alte komplett. Alten Wert entfernen: Feld leer setzen (`[]`, `""`, `null`), nicht weglassen.
6. KQM ist keine Quelle mehr. Keine Dateien aus `kqm` verwenden.
7. Datei: UTF-8 ohne BOM, LF, echte Umlaute, keine Kommentare, keine Endkommas.

### Format eines Charakters
Siehe `KI-Rezepte.md` Rezept E und das Beispiel `app/daten/meta/meta-vorlage.json` (zeigt Nahida). In `meta-quellen/` steht **nur der Eintrag selbst**, ohne `"chars"`, ohne Charakternamen als oberste Ebene.

### Prüfliste
- [ ] `metawerk alle` fehlerfrei, keine neuen Warnungen ohne Grund
- [ ] `pruefen`: 0 Fehler
- [ ] Waffentyp passt zum Charakter, Hauptwerte passen zum Slot
- [ ] `index.json` enthält die Version
- [ ] Keine erzeugte Datei von Hand bearbeitet
