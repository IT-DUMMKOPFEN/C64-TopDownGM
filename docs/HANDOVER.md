# C64 TopDown GM – Übergabe für einen neuen Chat

Stand: 23.12.2026, Version **0.8 (Testversion)**. Repository: `IT-DUMMKOPFEN/C64-TopDownGM` (Branch `main`).

## 1. Was die App ist

Ein Draufsicht-Spielbaukasten für den C64 (Windows 11, macOS Apple Silicon, Linux). Aus einer **CharPad-Karte (.ctm, Hires oder Multicolor)**, **Sprites** und Einstellungen entsteht ein komplettes C64-Spiel: **PRG** und **ACME-Quelltext**. Flip-Screen (keine Scrolling-Karte).

Funktionen: HUD oben/unten/rechts/links; Aktions-Ebene (Mauer, Tod, Start mit „zurück zu Ziel“, Ziel → Start / 0 = gewonnen, Gegner mit Typ und KI, Story-Punkte 1–100, Tür „offen ab Story x“, Extra-Energie, Extra-Leben); offene/geschlossene Abschnittsränder; „Alles Mauern / Alles tödlich“ für alle Zellen eines Kartenzeichens; Spieler + 5 Gegnertypen (8 Richtungen + Stillstand, je 3 Bilder, 1 2 3 2); Gegner-KI (verfolgen, zufällig, zufällig + warten, fliehen, Story); Schüsse; Gegner-Tempo pro gesetztem Gegner (¼-Pixel, `Action.Speed`, Engine `ospd`/`oacc`); 14 Soundeffekte + Sound-Generator mit eigenen Sounds (`Project.CustomSounds`, Index ab 14) und Laufgeräuschen (Ereignisse 12/13); Vorhören über eingebauten SID (`internal/sid`) und Tonausgabe (`internal/audio`: macOS AudioQueue/purego, Windows waveOut, Linux pw-cat/paplay/aplay); Hires- oder Multicolor-Spiel (`Map.Multi`, fest beim Anlegen); SID-Musik; Titel-/Game-Over-/Gewonnen-Bild; Dialogbox; Sprite-Multiplexer; Speicheranzeige; Test im eingebauten Emulator.

Eingebaut (aus dem C64 DPainter übernommen, sonst ist der DPainter-Code raus): **Sprite-Editor (F6)**, **Zeichen-Editor (F7)**, **PETSCII-Editor (F8)**, **Map-Editor (F9, `mapedit*.go`, ohne Ereignisse/Flags/Viewer)** – immer mit den Spieldaten verbunden (Datei → Importieren/Export, Strg+S speichert das Spiel). Neues Spiel: Modus, HUD-Position (danach fest) und Kartengröße in Räumen (`game.NewGame`); importierte Karten werden mit `game.FitMap` auf ganze Räume aufgefüllt. `charmap` ist wieder der volle Stand des DPainter (Blöcke, CTM schreiben), ohne Level-Tester/Viewer.

**Interaktives Tutorial** (Hires 41 / Multicolor 43 Schritte, `tutMode`, Daten `tutdata/*_mc*`): baut „PIXEL QUEST“ mit 6 Räumen und zeigt jede Funktion. Eigene Grafiken, siehe Abschnitt 5.

Neu in 0.6: farbige Schlüssel (rot/blau/gelb, `ActKey`/`ActLock`, HUD-Feld „Keys“), Schalter/Tore (`ActSwitch`/`ActGate`, Nummer 1–16), Speicherpunkte (`ActCheck`), Patrouille h/v (`AIPatrolH/V`), Schussmuster (`Actor.Shots`) und Bosse (`Actor.Boss`), Ja/Nein-Fragen im Dialog (letzte Zeile mit „?“), animierte Zeichen (`Project.Anims`, im Map-Editor), Melodie pro Raum (`Project.RoomSongs`), Highscore-Liste (`Project.Highscores`); Editor: Vorlagen beim neuen Spiel (`templates.go`), Prüfung vor dem Export (`game.Check`, `gamecheck.go`, Umschalt+F7), Raumübersicht F4 (`rooms.go`, `game/rooms.go`), Test ab Raum (Umschalt+F5, `Project.TestFrom`), Test ohne Schaden (`God`), Wand-Überlagerung (W), Auto-Kacheln (Map-Editor Werkzeug 9), Aktionen im Map-Editor (A), Live-Abgleich aller Editoren, automatische Sicherung/.bak/zuletzt geöffnet (`backup.go`), Tontest, SID-Filter.

Neu in 0.7: **Softscrolling** (`Project.Scroll`, nur HUD oben/unten, `Project.Scrolls()`), Engine-Teil in `internal/game/scroll.go` (Assembler, per `!ifdef SCROLL` / `HUDBOT` / `ONECOL` eingebunden; Präprozessor in `build.go`), generierte Teile in `scroll_gen.go`. Fenster aus 3 × 3 Räumen in 9 Slots ab `$8000` (je 800 Zeichen + 800 Flags), `smap`/`sroom`/`sok`, Objekte in Fensterkoordinaten (x 0..959, y relativ zu `abase`), Flag-Zeilen-Ring `frl/frh` ($7C00), zwei Bildschirme $C000/$C400 (+ HUD-Kopie $F800 bei HUD unten, Zeilen 19..23), Hintergrund-Entpacker (`bglz`), Rückbild per Zeichenverschiebung (`chbody`), Farb-RAM-Verschiebung (`csbody*`), Splits mit ECM+BMM-Schwarz (`fsplit`, `band`, `hudon`, `fieldregs`), Musik im Feld per verschachteltem IRQ (`evmus`). Datenende bei Scrollen $7C00. Tests: `scroll_test.go` (pixelgenaue Bilder in Ruhe und jedem Bild der Bewegung, Räume/Aktionen/Dialog, Zeitbudget). Der Emulator bildet jetzt VC/RC/Idle und ungültige Modi nach. Bekannt: Mit vielen Gegnern + großer Musik fallen beim Scrollen Bilder aus (Farb-RAM ~½ Bild pro Zeichenschritt); „Alle Zeichen in einer Farbe“ hilft.

Neu in 0.8 (aus C64-JumpRun-Maker, dortige HANDOVER beschreibt die Teile): Zellfarben (`charmap/cells.go`; beim Scrollen als eigene Zeichen über `pairs`/`colOver`), Blöcke mit Bildern und Türen (`blocks.go`, nur ohne Scrollen), Schrift auf Zeichen 0–63 (Dateiversion 2, `reserveFont`; Tutorial-Daten werden in `tutLoad` um 64 verschoben), Dialogkasten (`dialogbox.go`; beim Scrollen fest 37 × 7), `Action.Until`, `petarea.go`, `mapblocks.go`, `doorpanel.go`, `sprtest.go`.

Oberfläche und Hilfe Deutsch/Englisch.

## 2. Code

Modul `c64topdowngm`, reines Go ohne cgo. `cmd/c64topdowngm` (Hosts Windows/macOS/Linux, Icon-Ressource), `internal/…`:

| Paket | Inhalt |
|---|---|
| `app` | Programm: `app.go` (Kern, Frame), `gameeditor*.go` (Game Editor), `gamelink.go` (Verbindung zu den Editoren), `sprites*.go`, `sprgroup.go`, `sprrotate.go` (Sprite-Editor), `fonteditor*.go`, `fontpicture.go` (Zeichen-Editor), `petscii*.go` (PETSCII-Editor), `tutorial.go`, `tutdata.go` + `tutdata/` (Tutorial), `helptext_en.go`, `helptext_de.go`, `help.go` (Hilfe), `welcome.go` (Erststart, Modus-Dialoge), `gamesounds.go` (Sounds, Generator), `emudialog.go` (Spieltest), UI-Rahmen (`edshell`, `ui`, `menus`, `panels`, `dialogs`, `textfield`, `syncdlg`, `theme`, `icons`, `i18n` + `i18n/en.txt`, `de.txt`, `settings`, `platform`, `workdir`, `util`) |
| `game` | Projektmodell (.c64game), Generator, 6502-Engine (`engine.go`), LZ-Packer, Sounds, Bilder, Sprite-Dateien, PSID (`sid.go`), Beispielspiel |
| `charmap` | CTM lesen, Kartenmodell |
| `c64` | Sprites, Zeichensätze, PETSCII, Paletten, Bild-Konvertierung für die Editoren |
| `c64emu`, `m6502`, `asm6502` | Emulator für den Test (SID-Schreibzugriffe an `Machine.SID`), 6502, ACME-Teilmenge |
| `sid`, `audio` | SID-Klang (mit Filter), Tonausgabe je System |
| `fli` | C64-Bildformate lesen (Titelbilder) |
| `font`, `gfx` | Schrift, Zeichnen |

Aufgeräumt in 0.4: Malprogramm, FLI/Mufflon/FlipperJ, Map-Editor, Intro-Generator, D64-Manager, Farbzyklen, Animation, Ebenen … und alle nicht mehr benutzten Funktionen (rund 81 700 → 26 300 Zeilen in `internal`). Übersetzungen nur noch EN/DE und nur benutzte Texte. Eigene Einstellungen unter `<Benutzer-Konfig>/C64TopDownGM/settings.json`. `StartTool` gibt es nicht mehr.

Übersetzungen: `internal/app/i18n/en.txt`, `de.txt` (Tab-getrennt: ID, Text; neue Einträge hinten anfügen). Achtung: Texte werden beim Zeichnen übersetzt – darum in `TextL/Radio/Tip` kein `T()` um einfache Texte. Die Hilfe ist nicht über i18n, sondern zweisprachig in `helptext_en.go` / `helptext_de.go` (Auszeichnung siehe Kopf von `helptext_en.go`; `@tutorial` = Start-Knopf).

Tutorial: Jeder Schritt hat Text EN/DE, Ziel-Widget (`ui.marks`, gesetzt in `press`/`ButtonEx`/`Spinner`/Textfeld/Menütitel, mit Panel-Scroll), Kartenzellen, `done` (Prüfung) und `show` („Zeig es mir“). Fortschritt in `Settings.TutorialStep`. Das Tutorial-Fenster schluckt die Maus darüber (`tutBlocks` in `frameOnce`).

## 3. Projektdatei (.c64game, JSON)

`format` = "c64dpainter-game" (aus Kompatibilitätsgründen behalten), `version` 1. Felder wie bisher: `map`, `actions` [{x, y, kind, n, target, enemy, ai}], `edges`, `sprites`, `sprMC1/2`, `player`, `enemies[5]`, `shot`/`enemyShot`, `story[100]`, `hud`, `energyChar/Color`, `energyAmount`, `lifeChar/Color`, `doorChar/Color`, `lives`, `energy`, `border`, `bg`, `sounds[14]`, `customSounds`, Gegner-Aktion mit `speed`, `title`, `titlePicture/gameOverPicture/wonPicture`, `sid`, `sidSong`.

## 4. Engine (6502)

Speicher: `$0801` BASIC, `$0810…` Code/Tabellen/gepackte Daten (< `$B000`), `$B000` Zeichen des Abschnitts, `$B400` Zellen-Flags, `$B800` Aktionen, `$BC00` Pickups + Objekt-Tabellen (16 Objekte ab `$BC20`, Gegnerschüsse 10–15; neue Variablen `$BF34…$BF46`, Animationen `$BF50/$BF60`, Highscores `$BF70`; Zellen-Flags Bit 0 Mauer, Bit 1 Tod, Bit 2 Wand für Gegner/Schüsse), `$C000` Bildschirm, `$C400` Bildschirm der Bilder, `$C800` Karten-Zeichensatz, `$D000` System-Zeichensatz, `$D800–$FF7F` Sprites, `$E000` Bitmap der Bilder. `$01=$35`, eigene Vektoren. Details: Hilfe „Technischer Hintergrund“ und Kommentare in `engine.go`/`build.go`.

Grenzen: ein Zeichensatz (Hires oder Multicolor) (≤ 256 Zeichen, 235 bei Seiten-HUD), ~158 Sprites, 255 Abschnitte, 36 Aktionen/Abschnitt (ohne Mauer/Tod), 6 Gegner/Abschnitt, 32 Starts/Ziele, 256 Pickups. Nur im eingebauten Emulator getestet.

## 5. Tutorial-Grafiken

Alle Kacheln und Figuren sind eigene Grafiken, als Pixel-Text in `tools/tutorial_art.py` (Kacheln 16 × 16, Figuren 16 × 16 mit je 2 Bildern; Texturen wie Gras, Weg, Wasser, Portal werden von kleinen Funktionen erzeugt). `python3 tools/maketutorial.py` (und `tools/maketutorial_mc.py` für die Multicolor-Fassung: dieselben Räume, Kacheln als MC-Zeichen, MC-Sprites, MC-Bilder; `--preview` schreibt Vorschaubilder nach /tmp) erzeugt daraus `internal/app/tutdata/` (tutorial.json: 84 Zeichen, Karte 120 × 40 mit 6 Räumen, Mauer-/Tod-Zellen, 16 Sprites; title/gameover/won.png). Frei verwendbar, auch im Export.

## 6. Befehle

- Tests: `go test ./internal/...` (Screenshots: `TUT_SHOTS=<ordner>` für alle Tutorial-Schritte und das laufende Spiel, `GL_SHOT0…4`, `GAME_SHOT…`)
- Pakete: `DIST=/tmp/x tools/build-topdowngm.sh` (Windows 11, macOS Silicon, Linux x86-64 + arm64; `MAC_INTEL=1` zusätzlich macOS Intel)
- Icon: `python3 tools/genicon.py` (zeichnet das Icon und schreibt alle Icon-Dateien und `rsrc_windows_amd64.syso` über `tools/gensyso.py`)
- Übersetzungen prüfen: `python3 tools/i18ncheck.py internal/app/i18n/de.txt`

## 7. Ideen für später

Räume aus CharPad-Blöcken speichern, Nachladen von Diskette (D64), mehrzeiliger Dialog-Editor, Klein-/Großbuchstaben, Mini-Karte, Gegner-Pfade, Inventar mit Gegenständen. Test auf echter Hardware/VICE steht aus.

## 8. Arbeitsweise mit dem Nutzer

- Antworten auf Deutsch. Vor größeren Runden Plan oder Rückfragen schicken.
- **Nie ohne ausdrückliches OK auf GitHub pushen oder ein Release machen.**
- Commits mit der Identität des letzten Commits (`git log -1 --format=%an/%ae`); Trailer: `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Lieferung: alle Pakete, Quell-ZIP und Changelog/Screenshots mitschicken.

## Kurzanleitungen (ab 0.9)

Übernommen aus C64 JumpRun Maker 0.7. `internal/app/howtos.go`: Inhalte (Texte EN/DE, Film-Skript, Prüfung). `film.go`: eine unsichtbare zweite App (`ghost`) führt das Skript vor, das Spiel läuft im eingebauten Emulator (`play("R60 G14 V9 F4 .30")`: Joystick mit Bildzahl, `G14`/`V9` = laufe zu Spalte/Zeile). `howto.go`: Fenster. `howlevel.go`: Beispielraum. `howto_test.go` spielt alle Filme in beiden Sprachen; Bildbögen mit `SHOTS=/tmp/s HOW=door go test ./internal/app -run TestHowtoShots`.
