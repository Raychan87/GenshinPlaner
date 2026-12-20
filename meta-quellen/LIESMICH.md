# meta-quellen

Hier liegen die Meta-Daten, eine Datei pro Charakter. Dieser Ordner liegt bewusst **außerhalb von `app/`**, er wird nicht in die exe eingebettet.

- `<quelle>/<version>/<Key>.json`: ein Charakter
- `<quelle>/<version>/_meta.json`: Kopfdaten der Version (`stand`, `quellen`)
- `_vorlage/`: Vorlagen
- `STATUS.md`: Arbeitsstand und Hinweise

Nach jeder Änderung im Projektordner (dort, wo `go.mod` liegt):

    go run ./tools/metawerk alle

Das erzeugt `app/daten/meta/<quelle>/meta-<version>.json` neu und prüft Struktur sowie alle Waffen-, Set- und Stat-Keys. Bei Fehlern wird nichts geschrieben. Die erzeugten Dateien nie von Hand bearbeiten.

Weitere Befehle: `fehlt` (offene Charaktere), `neu <quelle> <version> <Key>`, `neueversion <quelle> <version>`.

Anleitung: `app/KI-Rezepte.md` (Rezept E und F) und `app/KI-Vorlage-Meta.md`.
