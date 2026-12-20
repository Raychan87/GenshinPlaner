# Arbeitsstand Meta (Patch 7.3)

Die Liste der offenen Charaktere wird **nicht** von Hand geführt. Aktueller Stand immer so abfragen:

    go run ./tools/metawerk fehlt

Stand beim Umbau (19.12.2026):

| Quelle | Version | Charaktere vorhanden (von 133) |
|---|---|---|
| genshin-builds | 7.3 | 79 (72 Charaktere + 7 Traveler-Varianten), 54 offen |
| genshin-builds | 7.2 | 29 |
| gamewith | 7.3 | 12 |

Hinweise
- 133 = 126 Charaktere + 7 Traveler-Varianten (`TravelerAnemo` usw., jede mit eigenem Element und eigenem Build). `Aether` und `Lumine` gibt es im Projekt nicht mehr.
- Offen sind alphabetisch die Charaktere von Keqing bis Zhongli (einschließlich Manekin und Manekina). Prüfen mit `metawerk fehlt`.
- Geprüft am 20.12.2026: Kazuha (Seite v7.3, Fleuve Cendre Ferryman ergänzt), Ayato (Seite noch v7.2, Inhalt stimmt überein) und Illuga (Quelle nennt nur Silken Moon's Serenade 4pc; die „EM +80“-Zeile ist kein Set, GildedDreams als Showcase-Set behalten).
- URL-Form mit Unterstrich: `/en/character/kaedehara_kazuha`, `/en/character/kamisato_ayato`.
- KQM wurde als Quelle entfernt.
- Quelle genshin-builds: `https://genshin-builds.com/en/character/<slug>` (Singular „character“). Kachina war noch mit v7.2 beschriftet.
