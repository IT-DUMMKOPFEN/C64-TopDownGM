# C64 TopDown GM (vorher C64 Game Editor) – Übergabe für einen neuen Chat

Stand: 20.12.2026, Version **0.3 (Testversion)**. Repository: `IT-DUMMKOPFEN/C64-TopDownGM`. Abschnitt 10 beschreibt, was in 0.3 dazukam. Dieses Dokument beschreibt alles, was zum C64 Game Editor gehört, damit die Arbeit in einem neuen Chat als **eigenständige App** weitergehen kann.

## 1. Ziel und Stand

Ein Werkzeug, das aus einer **CharPad-Karte (.ctm, Hires)**, **Sprites** und Einstellungen ein komplettes **C64-Draufsicht-Spiel** macht: fertiges **PRG** und **ACME-Quelltext**. Die Karte scrollt nicht (Flip-Screen: beim Erreichen des Randes kommt der nächste Kartenabschnitt).

Vom Nutzer gewünscht und umgesetzt:
- HUD wählbar: oben 40×5, unten 40×5, rechts 10×25, links 10×25.
- Aktions-Ebene über der Karte: Start (mit „zurück zu Ziel“), Ziel (führt zu Start; 0 = gewonnen), Open World (offene Abschnittsränder, Ränder einzeln schließbar), Mauer, Tod, max. 6 Gegner-Startpunkte pro Abschnitt (Typ + KI), Story-Punkte 1–100 (nur der Reihe nach), Tür „offen ab Story x“, Extra-Energie und Extra-Leben (verschwinden, Ersatz-Zeichen + Farbe wählbar).
- Spieler und 5 Gegnertypen: 8 Richtungen + Stillstand, je 3 Bilder, Animation 1 2 3 2.
- Gegner-KI: verfolgen, Zufall hin und her, Zufall + warten, fliehen, Story (steht, Berühren → Dialog).
- Schuss als Sprite (bis 4 Bilder), Feuer schießt in alle 8 Richtungen (Feuer halten = zielen ohne laufen).
- Sound-Bibliothek (14 fertige Effekte), SID-Musik, Titel-/Game-Over-/Gewonnen-Bild (C64-Bilder).
- Dialogbox mitten im Bild, Feuer blättert weiter.
- Joystick Port 2; Sprite-Multiplexer (Nutzer wollte ihn).
- Oberfläche Deutsch/Englisch, ausführliche Anleitung und Infoseite DE/EN.
- 0.2: Speicheranzeige (Verbrauch nach Teilen, Größe jedes Raums, freier Speicher).

Nutzer-Antworten aus der Planung: Sprites pro Sprite Hires/MC wählbar; Sprite-Formate SpritePad (.spd), DPainter (.c64sprites), Rohdaten (.bin/.prg); Energie: Gegner-Berührung kostet Energie (pro Typ), Tod-Flächen sofort ein Leben, Energie leer = Leben weg; Level mit Ausgängen; 6 Gegner pro Abschnitt, kommen beim Wiederbetreten zurück; Titel/Game Over/Gewonnen: ja; Musik: ja.

## 2. Wo der Code liegt

Der Game Editor ist im Repository des **C64 DPainter** entstanden (Go, reines Go ohne cgo):
- GitHub: `IT-DUMMKOPFEN/C64DPainter` (Branch `main`). **Die Game-Editor-Commits sind noch nicht gepusht** (4 lokale Commits nach v1.6.1: 3a8381b, 4e9a2b4, 59f2242, 7ab1c35). Das beiliegende Quell-ZIP enthält den kompletten Stand.
- Als eigenständiges Programm wird derselbe Code mit `-ldflags "-X c64dpainter/internal/app.StartTool=game"` gebaut (`tools/build-gameeditor.sh`). Dann heißt das Programm „C64 Game Editor“, öffnet direkt den Editor, „Schließen“ beendet es. Im normalen DPainter ist der Game Editor nicht im Menü.

### Dateien des Game Editors

| Datei | Inhalt |
|---|---|
| `internal/game/project.go` | Projektmodell, Konstanten (HUD-Lagen, Aktionsarten, KI, Richtungen, Felder, Sound-Ereignisse), JSON laden/speichern (.c64game), Abschnitte |
| `internal/game/build.go` | Generator: Prüfungen, Konstanten, Zeichensatz-Umnummerierung, Speicher-Report, PRG bauen (`Project.PRG()`, `Project.Source()`) |
| `internal/game/gentables.go` | Sprites/Figuren (Fallbacks, Spiegeln, Kollisionsbox), HUD-Code, alle Tabellen, gepackte Daten, Dialog-/Text-Kodierung |
| `internal/game/engine.go` | Die 6502-Engine als ACME-Text (`engineAsm`) |
| `internal/game/lz.go` | Eigener LZ-Packer (Go) und Entpacker (6502) |
| `internal/game/sfx.go` | Sound-Bibliothek und Effekt-Player (Stimme 3) |
| `internal/game/pics.go` | C64-Bilder → Bitmap (Hires/MC) |
| `internal/game/spritefiles.go` | Sprite-Dateien lesen |
| `internal/game/example.go` | Beispielspiel „The Lost Key“ |
| `internal/game/*_test.go` | Emulator-Tests (Spielablauf, Multiplexer, HUD-Lagen, Bild+Musik, Speicher) |
| `internal/app/gameeditor.go` | Editor: Zustand, Undo, Karte+Aktionen zeichnen/malen, Bildschirm-/HUD-Ansicht, Test, Export, Dateien, Speicher-Aktualisierung |
| `internal/app/gameeditor_panels.go` | Linke/rechte Leiste: Aktionen, Eigenschaften, HUD-Zeichen/Felder, Spiel, Speicher, Sprites, Figuren, Story, Pickups, Sounds, Bilder/Musik, Export |
| `internal/app/gameeditor_test.go` | UI-Test mit Screenshot-Option |
| `internal/app/gamelink.go` | (0.3) Sprite-/Zeichen-/PETSCII-Editor mit dem Spiel verbunden, eigene Settings, `sprMax` |
| `internal/app/gamelink_test.go` | (0.3) Test der verbundenen Editoren und des Programmstarts (`GL_SHOT0…4`) |
| `internal/app/helptext.go`, `helptext_de3.go` | Hilfeseiten `gameeditor` und `gameinfo` (EN/DE) |
| `internal/app/i18n/en.txt`, `de.txt` | Übersetzungen (Tab-getrennt: ID, Text; neue Einträge hinten anfügen) |
| `tools/build-topdowngm.sh`, `tools/macbundle.py`, `packaging/topdowngm/` | Pakete Windows/Linux/macOS (0.3); `build-gameeditor.sh` ist der alte Weg |

### Mitbenutzte Teile des DPainter
- `internal/app`: Editor-Rahmen (`edBegin/edLayout/edPanel/edSection/edTools/edStatus/edMenus/edEnd`), UI-Widgets (`u.Button/ButtonEx/Spinner/Checkbox/Radio/Tip`, `textField`, `toolPalette`, `fjText`), Emulator-Dialog `mapViewerDialog` (in `mapedit_ui.go`, Felder `game`, `hint`, `title`), Datei-Dialoge über den Host, Übersetzung `T()` (Achtung: Text wird beim Zeichnen ein zweites Mal übersetzt – darum in `TextL/Radio/Tip` kein `T()` um einfache Wörter).
- `internal/c64emu`: C64-Emulator für den Test (Raster-IRQ, Sprites, Hires-/MC-Bitmap, Joystick Port 2 + Feuer).
- `internal/asm6502`: ACME-Teilmenge (anonyme Labels `+ - ++`, `*=`, `!byte/!word/!fill`, `<`/`>`, Ausdrücke).
- `internal/charmap`: CTM lesen (v4, v5, v7, v9), Kartenmodell.
- `internal/c64`: Sprites (`c64.Sprite`, `LoadSpriteBank`), ROM-Zeichensatz, Paletten.
- `internal/fli`: C64-Bildformate lesen (`fli.ReadC64`).
- `internal/intro`: `ParseSID` (PSID).
- `cmd/c64dpainter/main_*.go`: Fenster-Hosts für Windows, macOS, Linux.

### Weg zur wirklich eigenen App
Für ein eigenes Repository diese Pakete übernehmen: `game`, `charmap`, `c64emu`, `m6502`, `asm6502`, `c64` (oder nur Sprites/Zeichensatz/Palette), `fli` (Bild lesen), `ParseSID` aus `intro`, `font`, `gfx`, die Hosts aus `cmd/c64dpainter` und aus `internal/app` den UI-Rahmen (edshell, ui, textfield, panels/toolPalette, help, i18n, settings, platform) plus die Game-Editor-Dateien und den Emulator-Dialog. Alles andere (Malprogramm, FLI, Map-Editor, Intro …) kann weg. `StartTool` wird dann überflüssig.

## 3. Projektdatei (.c64game, JSON)
`format` = "c64dpainter-game", `version` 1. Felder: `map` (charmap.Project: Chars, Colors, W, H, Map, Empty, BG …), `actions` [{x, y, kind, n, target, enemy, ai}], `edges` (pro Abschnitt Bits 0 oben, 1 rechts, 2 unten, 3 links = geschlossen), `sprites` (c64.Sprite: Data[63], Multi, Color), `sprMC1/2`, `player`, `enemies[5]` ({name, frames[9][3] (Sprite-Index, -1 leer), mirror, speed, hits, damage, points, shoots}), `shot`/`enemyShot` ({frames[4], speed}), `story[100]`, `hud` ({pos, chars, colors, fields [{kind, x, y, len}]}), `energyChar/Color`, `energyAmount`, `lifeChar/Color`, `doorChar/Color`, `lives`, `energy`, `border`, `bg`, `sounds[12]` (Index in die Bibliothek, -1 = keiner), `title`, `titlePicture/gameOverPicture/wonPicture` ({multi, bitmap, screen, color, bg, border}), `sid` (PSID-Datei), `sidSong`.

## 4. Die Engine (6502)

### Speicher
| Bereich | Inhalt |
|---|---|
| `$0801` | BASIC SYS-Zeile |
| `$0810…` | Code, Tabellen, gepackte Daten (Ende muss < `$B000`). Liegt eine SID im unteren Speicher, beginnt der Code dahinter (SYS-Adresse entsprechend). |
| `$B000` | `secbuf`: Zeichen des aktuellen Abschnitts |
| `$B400` | `cfl`: Zellen-Flags (Bit 0 Mauer/geschlossene Tür, Bit 1 Tod) |
| `$B800` | `cac`: Aktionsindex+1 pro Zelle |
| `$BC00` | `consum`: 256 Bits eingesammelte Pickups |
| `$BC20…` | Objekt-Tabellen (16 Arrays × 16), `ocx/ocy`, Sprite-Liste, Event-Listen (2 × 32), Sprite-Schatten (2 × 16) bis `$BF01` |
| `$C000` | Bildschirm (VIC-Bank 3) |
| `$C400` | Bildschirm der Bitmap-Bilder |
| `$C800` | Karten-Zeichensatz (umnummeriert, ≤ 256 Zeichen) |
| `$D000` | System-Zeichensatz (ROM-Großbuchstaben/Grafik + Balken `$F0–$F8`, Herz `$F9`) – unter dem I/O-Bereich, mit `$01=$34` entpackt |
| `$D800–$FF7F` | Sprites (Zeiger ab `$60`), ~158 Stück |
| `$E000` | Bitmap der Bilder (überschreibt Sprites; danach werden die Sprites neu entpackt) |
`$01=$35` (I/O an, keine ROMs), eigene Vektoren `$FFFA/$FFFE`.

### Daten pro Abschnitt
`secN` (Zeichen, LZ gepackt), `sflN` (Flags, LZ gepackt), `sacN` (1 Byte Anzahl + je 7 Bytes: x, y, Art, N, Ziel, Gegnertyp, KI; max. 36; bei Pickups ist N die globale Pickup-Nummer). Zeigertabellen `seclo/sechi`, `sflo/sfhi`, `salo/sahi`; Abschnittsnummer = secy × NSX + secx (≤ 255). Weitere Tabellen: `secxof/secyof`, `edgtab`, Start/Ziel (`stsec/stpxl/stpxh/stpy`, `gosec/…`, Index = Nummer 1–32, Spielerposition fertig berechnet), `colt` (Farbe pro Zeichen), Typtabellen (`tspd, thits, tdmg, tshoot, tpl/tph` (BCD), Box `tbx0/1, tby0/1`, Mitte `tcxo/tcyo`, Halbmaße `thw/thh`, Kantenpunkte `tex/tey`, Frame-Tabellen `tfl/tfh` → 36 Bytes = 9 Richtungen × 4 Phasen), `spcol/spmc`, Richtungstabellen, `jdir`, `dirof`, Story-Zeiger `stlo/sthi` + Texte (Zeile = Länge + Bildschirmcodes, `$FF` Seitenende, `$FE` Ende), HUD (`hudc/hudk/hudal/hudah`), Texte (`txtlo/txthi`), Bilder (`pictab`, `picdat`).

### Ablauf
- Zustände: Titel (Bild oder Text, Feuer) → neues Spiel → Spielschleife → Game Over / Gewonnen (Bild oder Text, Feuer) → Titel.
- Spielschleife (pro Bild, synchron über `fflag`): Eingabe, Dialog oder Spieler/Gegner/Schüsse/Kollisionen, HUD bei Änderung, Sprite-Liste bauen.
- Objekte: 0 Spieler, 1–6 Gegner, 7–9 Spielerschüsse, 10–12 Gegnerschüsse. Typen: 0 Spieler, 1–5 Gegner, 6 Schuss, 7 Gegnerschuss. Koordinaten: x 16 Bit (Spielfeld-Pixel), y = Spielfeld-y + 32 (8 Bit).
- Kollision mit der Karte über Kantenpunkte der Box (4 pro Kante), Bewegung in 1-Pixel-Schritten; der Spieler am Feldrand wechselt den Abschnitt (`edge`), wenn der Rand offen ist und ein Nachbar existiert.
- Auslöser (Start, Ziel, Story, Pickups) beim Betreten einer neuen Zelle (Mitte des Spielers); Tod über 4 innere Punkte.
- Raster-Interrupt: pro Bild eine sortierte Event-Liste (Zeichensatz-Wechsel für HUD und Dialogbox, Sprite-Wiederverwendung für Sprites 9–13), Ende bei Zeile 251 (Listenwechsel, erste 8 Sprites, Musik, Effekte). Doppelt gepuffert (`evbase`/`wb`, `ready`).
- Multiplexer: Sprites nach y sortiert; Sprite k ≥ 8 nutzt Hardware-Sprite k&7, gesetzt bei Zeile y(k−8)+20 (die Schreibzugriffe kommen ~2 Zeilen nach dem IRQ); zu nah → dieses Bild nicht gezeigt.
- HUD oben/unten: System-Zeichensatz per Raster-Split; links/rechts: Karten-Zeichensatz + 21 eingefügte Zeichen (Ziffern, 9 Balkenstufen, Herz, Leerzeichen).
- Dialog: Box Zeilen BOXR0…+6, volle Breite, System-Zeichensatz per Split; währenddessen keine Sprites.

## 5. Grenzen der Testversion
- Karte: ein Hires-Zeichensatz, höchstens 256 verschiedene Zeichen (235 bei HUD links/rechts).
- ~158 Sprites (inkl. gespiegelter), 255 Abschnitte, 36 Aktionen pro Abschnitt (ohne Mauer/Tod), 32 Starts/Ziele, 256 Pickups.
- Speicher: alles muss unter `$B000` enden (~32 KB für Räume, Dialoge, Bilder bei kleinem Spiel). Gemessen: Engine ~7,7 KB; einfacher Raum ~100–150 Bytes, typischer Raum mit Objekten 250–400 Bytes.
- Dialoge nur Großbuchstaben, einzeiliges Eingabefeld (`//` = neue Seite).
- Sounds im Editor nicht anhörbar.
- Sprites: 1 Bild Verzögerung (Liste wird im Bild davor gebaut).

## 6. Nicht geprüft
- Nur im eingebauten Emulator getestet, nicht auf echtem C64/VICE.
- Raster-Split-Timing an der HUD-Grenze kann real eine Zeile versetzt sein.
- ACME-Quelltext nur mit dem eingebauten Assembler übersetzt.

## 7. Ideen für später
- Räume aus CharPad-Blöcken speichern (2–4× kleiner), Nachladen von Diskette (D64).
- Mehrzeiliger Dialog-Editor, Klein-/Großbuchstaben, Sound-Vorschau.
- Multicolor-Zeichensatz für die Karte, Mini-Karte im HUD, Gegner-Pfade, Schlüssel/Inventar.

## 8. Befehle
- Tests: `go test ./internal/game ./internal/app`
- Screenshots in Tests: `GAME_SHOT=…png`, `GAME_SHOTS=<ordner>` (game), `GE_SHOT1/2/3=…png` (app).
- Pakete TopDown GM: `DIST=/tmp/x tools/build-topdowngm.sh` (`MAC_INTEL=1` zusätzlich macOS Intel)
- Pakete DPainter: `DIST=/tmp/x tools/build-all.sh`

## 9. Arbeitsweise mit dem Nutzer
- Antworten auf Deutsch.
- Vor größeren Runden Plan oder Rückfragen schicken.
- **Nie ohne ausdrückliches OK auf GitHub pushen oder ein Release machen.**
- Commits mit der Identität des letzten Commits (`git log -1 --format=%an/%ae`); Trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Lieferung: alle Pakete, Quell-ZIP und Changelog/Screenshots mitschicken.

## 10. Version 0.3 – eingebaute Editoren

- Name „C64 TopDown GM“ (`AppName`, Fenstertitel, Hilfe), Version `GameEditorVersion = "0.3"`, eigene Settings unter `<UserConfigDir>/C64TopDownGM/settings.json` (in `gamelink.go`, `init()`), kein Malmodus-Dialog beim Start (`app.go`, `New`), erste Hilfe = `gameeditor`. „Schließen“ heißt „Beenden“.
- Die Vollbild-Editoren `petEditor`, `sprEditor`, `fntEditor` stehen in `fullEditorFrame` vor dem Game Editor: geöffnet überdecken sie ihn, geschlossen ist man wieder im Game Editor.
- Verbunden (Menü Werkzeuge, F6/F7/F8, Knöpfe in den Leisten): `gameEditSprites/gameEditChars/gameEditHUD` kopieren Spieldaten in den Editor und setzen `ge.linkSpr/linkFnt/linkPet`. Beim Schließen (`edClosed` aus `closeSprites/closeFontEditor/closePetscii`) schreibt `gameLinkBack` zurück – nur bei Änderung, als ein Undo-Schritt. `CanClose` ruft `gameLinkSyncAll` auf.
- Sprites: `sprMax` (statt `c64.MaxSprites`) = 158 (`game.MaxSprites`) im TopDown GM. Gelöschte Sprites → Figurenplätze ≥ Anzahl werden -1 (`gameDropMissingSprites`). Der .c64sprites-Loader liest bis 256 Sprites.
- Zeichen: nur Zeichen 0–255 der Karte; Hires; die Karte selbst bleibt.
- PETSCII: nur HUD oben/unten (System-Zeichensatz = ROM-Großbuchstaben); nur die HUD-Zeilen werden zurückgeschrieben. Seiten-HUD → Hinweis.
- „… (eigene Dateien)“ öffnet die Editoren ohne Verbindung.
- Offen: Hilfe-Inhaltsverzeichnis zeigt noch alle DPainter-Themen; Programmsymbol ist noch das des DPainter; Abspecken des Codes (Abschnitt 2, „Weg zur wirklich eigenen App“) noch nicht gemacht.
