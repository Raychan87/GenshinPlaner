# Arbeitsstand Meta (Patch 7.3)

Die Liste der offenen Charaktere wird **nicht** von Hand geführt. Aktueller Stand immer so abfragen:

    go run ./tools/metawerk fehlt

Stand 20.12.2026 (Abgleich abgeschlossen):

| Quelle | Version | Charaktere vorhanden (von 133) |
|---|---|---|
| genshin-builds | 7.3 | 131 (124 Charaktere + 7 Traveler-Varianten), nur Manekin und Manekina offen |
| genshin-builds | 7.2 | 29 |
| gamewith | 7.3 | 12 |

Hinweise
- 133 = 126 Charaktere + 7 Traveler-Varianten (`TravelerAnemo` usw., jede mit eigenem Element und eigenem Build). `Aether` und `Lumine` gibt es im Projekt nicht mehr.
- `genshin-builds/7.3` ist vollständig bis auf **Manekin und Manekina** – die Quelle hat für beide keine eigenen Build-Seiten, sie bleiben bewusst leer. Prüfen mit `metawerk fehlt`.
- Geprüft am 20.12.2026: Kazuha (Seite v7.3, Fleuve Cendre Ferryman ergänzt), Ayato (Seite noch v7.2, Inhalt stimmt überein), Illuga (Quelle nennt nur Silken Moon's Serenade 4pc; die „EM +80“-Zeile ist kein Set, GildedDreams als Showcase-Set behalten) und der Abschlusslauf: Yanfei, Yoimiya, Yumemizuki Mizuki, Yun Jin, Zhongli, Hu Tao, Raiden Shogun, Rosaria, Lohen (Hu Tao/Raiden Shogun existierten schon und wurden gegen die aktuellen Seiten erneuert).
- Auf genshin-builds gibt es vereinzelt verschobene Texte zwischen Charakterseiten (z. B. Varka-Texte auf Venti-Seite, „Varka“ auf Mizuki-/Xianyun-Seiten, „Linnea“ auf Zhongli-Seite) – solche Stellen wurden generisch formuliert oder weggelassen, nichts erfunden.
- URL-Form mit Unterstrich: `/en/character/kaedehara_kazuha`, `/en/character/kamisato_ayato`, `/en/character/yumemizuki_mizuki`.
- KQM wurde als Quelle entfernt.
- Quelle genshin-builds: `https://genshin-builds.com/en/character/<slug>` (Singular „character“). Kachina war noch mit v7.2 beschriftet.