# KI-Rezepte: neue Inhalte einpflegen (für jede KI, auch kleine)

**Lies zuerst diesen Text. Er ist absichtlich einfach.** Du musst nie eine große JSON-Datei von Hand bearbeiten. Es gibt zwei Werkzeuge, die das für dich tun und Fehler melden, bevor etwas geschrieben wird.

| Aufgabe | Werkzeug | Rezept |
|---|---|---|
| Neuer Charakter, neue Waffe, neues Set, neues Item | `tools/einspielen` | A bis D |
| Meta-Empfehlung für einen Charakter (Waffen, Sets, Stats) | `tools/metawerk` | E und F |
| Alles prüfen | `tools/pruefen` | immer am Ende |

Alle Befehle laufen im Projektordner (dort, wo `go.mod` und `app/` liegen).

## Die 8 goldenen Regeln

1. **Nie die großen Dateien in `app/daten/*.json` von Hand ändern.** Immer `einspielen` benutzen. (Ausnahme: ein einzelner Tippfehler in einem Text.)
2. **Nie `app/daten/meta/*/meta-*.json` von Hand ändern.** Die sind erzeugt. Du änderst nur die Einzeldateien in `meta-quellen/` und startest `go run ./tools/metawerk alle`.
3. **Keys sind englisch, ohne Leerzeichen, Bindestriche und Apostroph**, jedes Wort groß: `KamisatoAyaka`, `StaffOfHoma`, `EmblemOfSeveredFate`. Der Name steht auf genshin-builds.com in der URL oder in `app/daten/*.json`. Der deutsche Name steht nur in `de`.
4. **Nichts erfinden.** Kein Key, den du nicht in den Daten oder einer Quelle gesehen hast. Fehlt eine Angabe: weglassen oder nachfragen, nie raten.
5. **Dateien: UTF-8 ohne BOM, Zeilenende LF, echte Umlaute** (ä ö ü ß). Kommen „Ã¤“ oder „â€““ im Text vor, ist die Datei kaputt gelesen worden. Neu aus der Quelle laden.
6. **Nach jeder Änderung `go run ./tools/pruefen`.** Es muss „0 Fehler“ dastehen. Warnungen über fehlende Bilder sind normal.
7. **Die HTML-Datei (`app/GenshinPlaner.html`) nicht anfassen.** Neue Inhalte sind nur Daten.
8. **Spielstand (`planer-stand.json`, `eigene-teams.json`) und Bilder nie anfassen oder committen.**

## Wo liegt was (Kurzüberblick)

| Datei in `app/daten/` | Inhalt | Wird von `einspielen` gefüllt aus Abschnitt |
|---|---|---|
| `charaktere.json` → `chars` | Name, Element, Waffentyp, Farm-Profil | `charaktere` |
| `waffen.json` → `weapons` | Name, Typ, Seltenheit, Farm-Profil | `waffen` |
| `artefakte.json` → `sets` | Set-Name und Bonus-Texte | `sets` |
| `materialien.json` → `mats`, `herkunft`, `chains`, `weekly` | Items, woher sie kommen, Edelstein-Ketten, Wochenboss-Items | `items`, `items_herkunft`, `ketten`, `wochenboss` |
| `grundwerte.json` | Werte auf Level 1 und Kurven | `grundwerte_charaktere`, `grundwerte_waffen` |
| `rollen.json` | Rolle und Skalierung | `rollen` |
| `herkunft.json` | Wie man eine Waffe bekommt | `waffen_herkunft`, `waffen_hinweise` |
| `werte.json` → `set2all` | Zusatzwert des 2er-Bonus | `set_bonus` |
| `teameffekte.json` | Team-Effekte je Charakter | `teameffekte` |
| `talente/<Key>.json` | Talent- und Konstellationstexte | `talente` |

## So funktioniert `einspielen`

1. Lege den Ordner `neu/` im Projektordner an (er ist nicht Teil der App).
2. Schreibe **eine** Datei `neu/meine-aenderung.json` mit nur den Abschnitten, die du brauchst.
3. Trockenlauf: `go run ./tools/einspielen -trocken neu/meine-aenderung.json`
4. Erst wenn dort keine Fehler stehen: `go run ./tools/einspielen neu/meine-aenderung.json`
5. `go run ./tools/pruefen`

Das Werkzeug fügt neue Einträge am Ende des jeweiligen Abschnitts ein und lässt alle bestehenden Zeilen unverändert. Bei **jedem** Fehler wird **nichts** geschrieben. Gibt es einen Key schon, bricht es ab. Willst du einen bestehenden Eintrag bewusst ersetzen, setze in der Datei oberste Ebene `"ersetzen": true`.

Die Fehlermeldungen sagen genau, was falsch ist. Behebe jede, starte den Trockenlauf neu.

### Die Eingabedatei: alle Abschnitte

Nimm nur, was du brauchst. Reihenfolge egal. Jeder Abschnitt ist ein Objekt `{ "Key": Eintrag }`.

```json
{
 "items":                 { "ItemKey": ["Deutscher Name", 1, 100000] },
 "items_herkunft":        { "ItemKey": { "art": "Sammelitem", "text": "Region – Ort" } },
 "charaktere":            { "CharKey": { "de": "…", "el": "Electro", "icon": "UI_AvatarIcon_X", "wt": "S", "rar": 5, "prof": { } } },
 "waffen":                { "WaffenKey": { "de": "…", "rar": 5, "type": "S", "icon": "…", "prof": { } } },
 "sets":                  { "SetKey": { "de": "…", "icon": "…", "b2": "2er-Bonus Text", "b4": "4er-Bonus Text", "rar": 5 } },
 "grundwerte_charaktere": { "CharKey": { "base": [0,0,0], "curve": ["…","…","…"], "asc": "eleMas", "promo": [ ] } },
 "grundwerte_waffen":     { "WaffenKey": { "atk": [0, "GROW_CURVE_ATTACK_301"], "promo": [ ], "sub": ["critRate_", 7.2, "GROW_CURVE_CRITICAL_301"] } },
 "rollen":                { "CharKey": { "rollen": ["Support"], "skaliert": "atk", "geprueft": false } },
 "waffen_herkunft":       { "WaffenKey": "gebet" },
 "waffen_hinweise":       { "WaffenKey": "Quest „Name“" },
 "set_bonus":             { "SetKey": ["atk_", 18.0] },
 "teameffekte":           { "CharKey": [ { "tag": "…", "quelle": "…", "art": "skill", "text": "…" } ] },
 "ketten":                [ ["Sliver","Fragment","Chunk","Gemstone"] ],
 "wochenboss":            [ ["Item1","Item2","Item3"] ],
 "talente":               { "CharKey": { "auto": {}, "skill": {}, "burst": {}, "passiv": [], "kons": [] } },
 "ersetzen": false
}
```

### Erlaubte Werte (nur diese)

| Feld | Erlaubt |
|---|---|
| `el` (Element) | `Pyro`, `Hydro`, `Anemo`, `Electro`, `Dendro`, `Cryo`, `Geo` (englisch, Electro mit **c**) |
| `wt` bzw. `type` (Waffentyp) | `S` Schwert, `C` Zweihänder, `P` Stangenwaffe, `B` Bogen, `K` Katalysator |
| `rar` Charakter | 4 oder 5 |
| `rar` Waffe | 1 bis 5 |
| `rar` Set | 3 bis 5 |
| `skaliert` | `atk`, `hp`, `def`, `em` |
| Items-Herkunft `art` | `Monster`, `Bossmonster`, `Gebietssäuberung`, `Domäne`, `Sammelitem`, `Sonstiges` |
| `waffen_herkunft` | `schmiede`, `angeln`, `shop`, `bp`, `standard`, `quest`, `event`, `gebet`, `geschenk` |
| Stat-Keys | `atk`, `atk_`, `hp`, `hp_`, `def_`, `eleMas`, `enerRech_`, `critRate_`, `critDMG_`, `heal_`, `physical_dmg_`, `pyro_dmg_`, `hydro_dmg_`, `cryo_dmg_`, `electro_dmg_`, `anemo_dmg_`, `geo_dmg_`, `dendro_dmg_` |

Typische Stat-Fehler: `elektro_dmg_` (richtig `electro_dmg_`), `phys_dmg_` (richtig `physical_dmg_`), `crit_rate`, `EM`, `ER`.

### Das Farm-Profil `prof` (wichtig, sonst rechnet die ToDo-Liste nicht)

Alle Werte sind **Item-Keys** aus `materialien.json` → `mats` (oder neue unter `items` im selben Patch).

**Charakter** (`charaktere.….prof`):

```json
"prof": {
 "spec": "Cecilia",
 "boss": "BasaltPillar",
 "weekly": "TuskOfMonocerosCaeli",
 "gem":  ["PrithivaTopazSliver","PrithivaTopazFragment","PrithivaTopazChunk","PrithivaTopazGemstone"],
 "com":  ["DiviningScroll","SealedScroll","ForbiddenCurseScroll"],
 "book": ["TeachingsOfBallad","GuideToBallad","PhilosophiesOfBallad"]
}
```
`gem` hat genau 4 Items, `com` und `book` genau 3. Eine Edelstein-Kette, die es schon gibt, erkennst du in `materialien.json` → `chains`.

**Sonderfall Reisende** (`TravelerAnemo`, `TravelerGeo`, … je ein eigener Charakter): kein `boss`. Zusätzlich `books` (3 Buchserien mit je 3 Items, die nach Talentstufe im Wechsel gebraucht werden: Stufe 2 Serie 1, Stufe 3 Serie 2, Stufe 4 Serie 3, Stufe 5 wieder Serie 1 usw.), `tcom` (3 Talent-Commons, getrennt von den Aufstiegs-Commons in `com`) und bei Pyro `wn` (Menge des Wochenboss-Items für Talentstufe 7 bis 10, dort `[1,1,1,1]`). Vorbild: `charaktere.json` → `TravelerPyro`.

**Waffe** (`waffen.….prof`): `dom` 4 Items, `elite` 3, `com` 3.
```json
"prof": { "dom": ["TileOfDecarabiansTower","DebrisOfDecarabiansCity","FragmentOfDecarabiansEpic","ScatteredPieceOfDecarabiansDream"],
          "elite": ["HeavyHorn","BlackBronzeHorn","BlackCrystalHorn"],
          "com": ["FirmArrowhead","SharpArrowhead","WeatheredArrowhead"] }
```
Kommt die Waffe ohne Aufstiegsmaterial (z. B. 1-2-Sterne), lass `prof` weg und schreibe `"pruefen_ignorieren": true, "pruefen_grund": "…"`.

---

## Rezept A: Neuer Charakter

Du brauchst: Key (GOOD), deutscher Name, Element, Waffentyp, Seltenheit, Icon-Name, Farm-Profil, Rolle, Grundwerte, Talente. Quellen: gi.yatta.moe (Charakterseite, Material-Seite) und genshin-builds.com. Nur lesen, nie fremden Code ausführen.

1. Prüfe, ob der Key schon in `app/daten/charaktere.json` steht. Wenn ja: Rezept A nicht nötig.
2. Prüfe jedes Item des Farm-Profils in `app/daten/materialien.json` → `mats`. Fehlt eins: erst Rezept D (Item) in dieselbe Datei.
3. Schreibe `neu/charakter.json` (Beispiel, Werte sind ein Muster):

```json
{
 "charaktere": {
  "BeispielChar": {
   "de": "Beispielchar", "el": "Electro", "icon": "UI_AvatarIcon_Beispiel", "wt": "S", "rar": 5,
   "prof": {
    "spec": "Cecilia", "boss": "BasaltPillar", "weekly": "TuskOfMonocerosCaeli",
    "gem": ["PrithivaTopazSliver","PrithivaTopazFragment","PrithivaTopazChunk","PrithivaTopazGemstone"],
    "com": ["DiviningScroll","SealedScroll","ForbiddenCurseScroll"],
    "book": ["TeachingsOfBallad","GuideToBallad","PhilosophiesOfBallad"]
   }
  }
 },
 "rollen": { "BeispielChar": { "rollen": ["Sub-DPS"], "skaliert": "atk", "geprueft": false } },
 "grundwerte_charaktere": {
  "BeispielChar": {
   "base": [806.5087, 23.275, 49.0606],
   "curve": ["GROW_CURVE_HP_S5","GROW_CURVE_ATTACK_S5","GROW_CURVE_HP_S5"],
   "asc": "eleMas",
   "promo": [[0,0,0,0],[691.508,19.955,42.066,0],[1182.843,34.133,71.955,28.8],[1837.956,53.038,111.807,57.6],[2329.291,67.216,141.696,57.6],[2820.626,81.394,171.585,86.4],[3311.961,95.573,201.474,115.2]]
  }
 },
 "talente": { "BeispielChar": { "auto": {}, "skill": {}, "burst": {}, "passiv": [], "kons": [] } }
}
```
Als Vorlage für echte Werte dient ein vorhandener Charakter in `grundwerte.json` und `talente/Nahida.json`. Die Struktur von `talente` kopierst du aus `app/daten/talente/Nahida.json` (Texte deutsch). `promo` hat genau 7 Zeilen mit je 4 Zahlen.

4. Trockenlauf, dann echt, dann `pruefen` (siehe oben).
5. Danach die Meta (Rezept E) und optional Team-Effekte (`teameffekte`).

## Rezept B: Neue Waffe

```json
{
 "waffen": {
  "BeispielWaffe": {
   "de": "Beispielwaffe", "rar": 5, "type": "K", "icon": "Catalyst_Beispiel",
   "prof": {
    "dom":   ["FettersOfTheDandelionGladiator","ChainsOfTheDandelionGladiator","ShacklesOfTheDandelionGladiator","DreamOfTheDandelionGladiator"],
    "elite": ["ChaosDevice","ChaosCircuit","ChaosCore"],
    "com":   ["SlimeCondensate","SlimeSecretions","SlimeConcentrate"]
   }
  }
 },
 "grundwerte_waffen": {
  "BeispielWaffe": { "atk": [45.9364, "GROW_CURVE_ATTACK_301"], "promo": [0,31.1,62.2,93.4,124.5,155.6,186.7], "sub": ["critRate_", 7.2, "GROW_CURVE_CRITICAL_301"] }
 },
 "waffen_herkunft": { "BeispielWaffe": "gebet" }
}
```
Für 1 bis 2 Sterne gibt es keinen Substat, dann nur `atk` und `promo`. Vorbild: bestehende Einträge in `grundwerte.json` → `weapons`.

## Rezept C: Neues Artefakt-Set

```json
{
 "sets": {
  "BeispielSet": { "de": "Beispiel-Set", "icon": "15099_4", "rar": 5,
                   "b2": "ATK +18 %.", "b4": "Elementarfähigkeits-Schaden +20 %." }
 },
 "set_bonus": { "BeispielSet": ["atk_", 18.0] }
}
```
`set_bonus` ist der Zahlenwert des 2er-Bonus (Stat-Key plus Wert). Hat der 2er-Bonus keinen einfachen Stat, schreibe `"BeispielSet": null`.

## Rezept D: Neues Item (Material)

```json
{
 "items": { "BeispielBlume": ["Beispielblume", 1, 100999] },
 "items_herkunft": { "BeispielBlume": { "art": "Sammelitem", "text": "Region – Ort" } }
}
```
Format von `items`: `["Deutscher Name", Seltenheit 1 bis 5, yatta-Material-ID]`. Neue Edelstein-Kette: `"ketten": [["…Sliver","…Fragment","…Chunk","…Gemstone"]]` (genau 4). Neues Wochenboss-Set: `"wochenboss": [["A","B","C"]]` (genau 3). Alle diese Items müssen vorher unter `items` stehen (oder schon existieren).

---

## Rezept E: Meta für einen Charakter (neue Empfehlung)

Die Meta liegt als **eine Datei pro Charakter** in `meta-quellen/<quelle>/<version>/<Key>.json`. Beispiel: `meta-quellen/genshin-builds/7.3/Nahida.json`.

1. Was fehlt noch? `go run ./tools/metawerk fehlt` (zeigt je Quelle und Version die Charaktere ohne Datei).
2. Datei anlegen: `go run ./tools/metawerk neu genshin-builds 7.3 Furina`. Das erzeugt ein Gerüst mit `"notiz": "TODO"`.
3. Datei öffnen, alle Felder aus der Quelle füllen, `TODO` ersetzen (siehe Format unten).
4. Zusammenführen und prüfen: `go run ./tools/metawerk alle`. Fehler beheben, bis es durchläuft.
5. `go run ./tools/pruefen`.

**Format einer Charakter-Datei** (nur dieser Eintrag, **kein** umgebendes `"chars"` und **nicht** der Charaktername als oberste Ebene):

```json
{
 "waffen": [
  {"key": "KeyDerBestenWaffe", "rang": 1, "notiz": "kurz warum"},
  {"key": "Alternative", "rang": 2, "notiz": "gratis/Ersatz"}
 ],
 "sets": [
  {"key": "SetKey", "teile": 4, "rang": 1, "notiz": ""},
  {"key": "SetA", "teile": 2, "rang": 2, "notiz": "2+2 mit SetB"},
  {"key": "SetB", "teile": 2, "rang": 2, "notiz": "2+2 mit SetA"}
 ],
 "hauptwerte": {"sands": ["eleMas"], "goblet": ["dendro_dmg_"], "circlet": ["critRate_","critDMG_"]},
 "nebenwerte": [{"stat": "critRate_"}, {"stat": "critDMG_"}, {"stat": "eleMas", "richtwert": 800}, {"stat": "enerRech_", "min": 120, "optional": true}],
 "talente": [1, 10, 10],
 "krit_wert": null,
 "hinweis": "",
 "notiz": "ein Satz Deutsch zur Rolle"
}
```

Regeln:
- Dateiname = Charakter-Key (`Furina.json`) und der Key muss in `charaktere.json` stehen.
- Erlaubte Felder: `waffen`, `sets`, `hauptwerte`, `nebenwerte`, `talente`, `krit_wert`, `hinweis`, `notiz`, `gratis`, `aufgaben`. Alles andere ist ein Fehler.
- `rang`: 1 = beste Wahl, 2 = erste Alternative usw. Genau ein Eintrag mit Rang 1 je Liste.
- Waffe muss zum Waffentyp des Charakters passen. Sets: `teile` ist 2 oder 4.
- Slot-Regeln für `hauptwerte`: Sands `atk_ hp_ def_ eleMas enerRech_`. Goblet Elementschaden (`<element>_dmg_`) oder `physical_dmg_` oder `atk_ hp_ def_ eleMas`. Circlet `critRate_ critDMG_ heal_ atk_ hp_ def_ eleMas`.
- `talente` ist immer `[Normalangriff, Skill, Burst]`, drei Zahlen.
- Nur Einträge aus der **aktuellen** Quelle. Seite noch auf alter Version: Eintrag weglassen (der Planer nimmt dann automatisch den Wert der älteren Version) oder in `notiz` kenntlich machen.
- Waffen- und Set-Keys müssen in `waffen.json` bzw. `artefakte.json` stehen. Fehlt einer: erst Rezept B oder C.

## Rezept F: Neue Spielversion (z. B. 7.4)

1. `go run ./tools/metawerk neueversion genshin-builds 7.4`. Das legt `meta-quellen/genshin-builds/7.4/_meta.json` an und zeigt den Eintrag für `app/daten/meta/index.json`.
2. In `_meta.json` `quellen` füllen (Seite, Abrufdatum).
3. Den gezeigten Block in `app/daten/meta/index.json` bei `versionen` **ganz oben** eintragen (neueste zuerst). Bei der Standard-Quelle ggf. `standard` auf die neue `id` setzen.
4. Charaktere mit Rezept E einzeln anlegen. Nicht geprüfte darfst du weglassen: der Planer nimmt dann den Wert der nächstälteren Version.
5. `go run ./tools/metawerk alle`, dann `go run ./tools/pruefen`.
6. Version erhöhen: nur die Datei `VERSION`.

## Neue Quelle (andere Meta-Seite)

Ordner `meta-quellen/<quelle>/<version>/` mit `_meta.json` (Vorbild `meta-quellen/_vorlage/_meta.json`) und Charakter-Dateien anlegen, dann in `app/daten/meta/index.json` einen neuen Block unter `quellen` ergänzen (`id`, `label`, `ordner`, `versionen`). Danach `metawerk alle`.

---

## Häufige Fehler (bitte nicht wiederholen)

| Fehler | Richtig |
|---|---|
| Charakter-Einträge direkt auf oberster Ebene der Meta-Datei | gehören unter `"chars"`, und in `meta-quellen/` ist es sowieso eine Datei pro Charakter |
| Doppelt verschachtelt: `{"Nahida": {"Nahida": {…}}}` | Datei enthält nur den Eintrag selbst |
| Erzeugte `meta-*.json` von Hand geändert | in `meta-quellen/` ändern, `metawerk alle` ausführen |
| `elektro_dmg_`, `phys_dmg_`, `ElementalMasterySet` o. ä. erfunden | nur Keys aus den Tabellen oben bzw. den Daten |
| Umlaute als „Ã¤“ | Datei als UTF-8 ohne BOM lesen und schreiben |
| Windows-Zeilenenden (CRLF) | LF |
| Key mit Leerzeichen/Bindestrich (`Hu Tao`, `Kamisato-Ayaka`) | `HuTao`, `KamisatoAyaka` |
| Item im `prof` nicht in `materialien.json` | erst unter `items` anlegen |
| Mehrere Dateien gleichzeitig von Hand ergänzt und eine vergessen | `einspielen` nimmt alles in einem Schritt |
| Fehlermeldung ignoriert und trotzdem committet | `pruefen` muss 0 Fehler melden |

## Checkliste vor dem Abgeben

- [ ] `go run ./tools/einspielen neu/….json` ohne Fehler gelaufen (bei neuen Inhalten)
- [ ] `go run ./tools/metawerk alle` ohne Fehler (bei Meta)
- [ ] `go run ./tools/pruefen` meldet 0 Fehler
- [ ] `go vet ./...` ohne Meldung
- [ ] `git status` zeigt nur gewollte Dateien, keine Bilder, keinen Spielstand
- [ ] Kurzbericht an den Nutzer (Deutsch): was neu, was offen, was nicht erreichbar war
