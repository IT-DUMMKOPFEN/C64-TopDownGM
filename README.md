# C64 TopDown GM

[![Build](https://github.com/IT-DUMMKOPFEN/C64-TopDownGM/actions/workflows/build.yml/badge.svg)](https://github.com/IT-DUMMKOPFEN/C64-TopDownGM/actions/workflows/build.yml)

A **top view game maker for the Commodore 64** for Windows 11, macOS (Apple silicon) and Linux. It turns a CharPad map, sprites and a few settings into a complete C64 game: a C64 program (**.prg**) and its **ACME source**. The sprite, character, PETSCII and map editors of [C64 DPainter](https://github.com/IT-DUMMKOPFEN/C64DPainter) are built in.

Version 0.7 (test version) · Created by IT-Dummköpfen · Free for private use. Interface in German and English.

## Download

| File | System |
|---|---|
| `C64TopDownGM-Windows.zip` | Windows 11 (64 bit): unpack and start C64TopDownGM.exe |
| `C64TopDownGM-macOS-Silicon.zip` | macOS 11 or newer, Macs with Apple silicon (M chips) – read "How to open.txt" inside |
| `c64topdowngm-linux-x86_64.tar.gz` | Linux on PCs (64 bit); `./install.sh` adds a menu entry |
| `c64topdowngm-linux-arm64.tar.gz` | Linux on ARM (e.g. Raspberry Pi 4/5 with a 64-bit system) |

The programs are not signed: on Windows click **More info → Run anyway**; on macOS run `xattr -cr "/Applications/C64 TopDown GM.app"` once in Terminal.

## What it does

- **Hires or multicolor** games; mode, HUD position and number of rooms are chosen when a game is made.
- **Map**: CharPad .ctm (hires or multicolour), flip screen (section by section), open world or levels with closed edges.
- **Action layer**: start, goal, wall, death, enemies (6 per section, 5 types with 5 behaviours, each with its own speed), story points 1–100 with dialogs, doors, extra energy and extra lives.
- **Soft scrolling** in all directions (HUD at the top or the bottom) or flip screens.
- **Keys and locks** in three colours, **switches and gates**, **save points**, patrolling enemies, **shot patterns** and **bosses**, YES/NO **questions** in dialogs, **animated characters**, a tune per room, a **high score** list.
- **Templates** for new games (Adventure, Action, Labyrinth), a **check before the export**, a **room overview** (F4) and the test from any room.
- **Figures**: player and 5 enemy types with 8 directions + standing, 3 frames each; shots in 8 directions.
- **HUD** top, bottom, left or right with energy bar, lives, score, story point.
- **Sound effects** (library of 14 plus a **sound generator** for shot, death, explosion, walk, enemy death, enemy walk), walking sounds, **listening** through a built-in SID, **SID music**, title / game over / won pictures.
- **Test** in the built-in C64 emulator (also from a room and without damage, with the SID filter), **export** .prg and ACME .asm, memory display.

### Interactive tutorials

Help → Tutorial builds "PIXEL QUEST", a game of six rooms, step by step – as a hires or a multicolor game and shows every function: each step marks the place on the screen, ticks itself off when done and can do its work for you ("Show me"). Its graphics were drawn for this program and may be used freely in your own games.

### Built-in editors

| Editor | Key | Linked to the game |
|---|---|---|
| Sprite editor | F6 | the sprites of the game (up to 158) and multicolour 1 / 2 |
| Character editor | F7 | the first 256 characters of the map |
| PETSCII editor | F8 | the HUD at the top or bottom |
| Map editor | F9 | the map of the game, in rooms, with a preview of a room with the HUD |

They always work on the data of the game: **Back to the game editor** takes the changes into the game (one undo step), **Ctrl+S** saves the game, files are imported and exported in their **File** menu.

## Building

Pure Go (no cgo), Go 1.22 or newer; all dependencies are in `third_party`.

```sh
go test ./internal/...
DIST=dist tools/build-topdowngm.sh        # MAC_INTEL=1 also builds macOS Intel
```

`docs/HANDOVER.md` describes the code and the 6502 engine. The tutorial data (`internal/app/tutdata`) is made by `tools/maketutorial.py` and `tools/maketutorial_mc.py` (multicolour) from the artwork in `tools/tutorial_art.py`.

## Credits

Made from the game editor of [C64 DPainter](https://github.com/IT-DUMMKOPFEN/C64DPainter). Full credits on the info page in the program (Help → Info).
