package app

// helpEN: the English help. Lines: "# " title, "## " heading, "- " list, "> " note,
// "= keys | text" key table, "-> topic | link", "@tutorial" start button, "@palette" colours.
var helpEN = []helpTopic{
	{id: "start", group: "Getting started", title: "Welcome", body: `
# Welcome to C64 TopDown GM

**C64 TopDown GM** makes complete **top view games for the Commodore 64**. You bring a map from CharPad and sprites (or paint them in the built-in editors), put walls, enemies, story points, doors and pickups on the map, choose a HUD, sounds, pictures and music – and get a finished C64 program (**.prg**) plus its **ACME source** (.asm).

The map does not scroll: the game shows it **room by room** (flip screen). When the player reaches the edge of a room, the next part of the map appears.

## The fastest way in

The tutorial builds the game "PIXEL QUEST" with six rooms step by step and shows every function. It marks the place on the screen for each step, ticks steps off and can do any step for you.

> How does this or that work? **F12** opens the **short guides**: 29 small how-tos with moving pictures. The window stays open while you work. The film icon in the header of a section opens the guide about it.

@tutorial

## Hires or multicolor

A new game starts with a choice (at the start of the program and with **File → New**): **hires** or **multicolor**, the **HUD position** and the size of the map in **rooms**. Mode and HUD position stay fixed for that game.

A **template** fills the new game at once: **Empty** (nothing), **Adventure** (village, story figure, key and locked door), **Action** (enemies that shoot in patterns, a boss, high scores) or **Labyrinth** (no shooting, patrolling guards, switches, gates, save points). All templates use the graphics of the tutorial, in the mode of the game.

**Soft scrolling** (HUD at the top or the bottom): the map moves smoothly with the player.
-> scroll | Soft scrolling

-> modes | Hires and multicolor

## A game in ten steps

- **Map**: File → Load map (CharPad .ctm).
- **Walls and deadly cells**: select a cell, "All walls" / "All deadly".
- **Start 1**: where the game begins.
- **Test** with F5 – at any time.
- **Sprites** and **figures**: player, 5 enemy types, shots.
- **Enemies** on the map with a behaviour.
- **Story points**, dialogs and doors.
- **HUD**: energy, lives, score, story point.
- **Sounds, pictures, music**.
- **Save** (.c64game) and **export** (.prg, .asm).

-> map | The map
-> actions | The action layer
-> sprites | Sprites and figures
-> enemies | Enemy behaviour
-> story | Story and dialogs
-> hud | The HUD
-> media | Sounds, pictures, music
-> sounds | Sound generator
-> test | Test and export
-> modes | Hires and multicolor
-> screen | The screen
-> info | Info: version and credits
`},
	{id: "tutorial", title: "The tutorial", body: `
# The interactive tutorial

The tutorial makes **PIXEL QUEST**: a hero, six rooms (village, forest, lake, ruins, dungeon, hall of the key), five enemy types, four story points with dialogs, two doors, two portals, pickups, a HUD, title pictures and sounds. On the way it uses every function of the program, including the sprite, character and PETSCII editors, test, save and export.

@tutorial

## How it works

- A window above the map shows the step: what it is about and what to do. Move it by its title bar; **–** folds it, **×** closes it.
- The place to click is **marked** with a blinking frame: a button, a section of a side panel (it opens and scrolls by itself) or cells of the map (the map moves to them).
- When you have done the step, it says **Done!** and "Next" lights up. You can always go on or back.
- **Show me** does the work of the step for you – useful for long jobs like all the walls.
- The tutorial remembers the step. Close it at any time; **Help → Tutorial** goes on there.
- There are two tutorials with the same steps: **Help → Tutorial from the beginning: hires game** and **… multicolor game**. The multicolor tutorial uses multicolour characters and multicolour sprites and has two more steps about them. The welcome window at the first start asks for the mode too.

> The tutorial starts with a **new game**. If your current game has changes, you are asked to save it first.

## The graphics

All graphics of PIXEL QUEST were drawn for C64 TopDown GM: 16 × 16 tiles (each 2 × 2 C64 characters, hires or multicolour) and figures as hires or multicolour sprites. You may use them freely in your own games – change them in the character and sprite editors.
`},
	{id: "screen", title: "The screen", body: `
# The screen

## Menu bar

**File** (new, open, save, load map and sprites, export), **Edit** (undo, redo), **View** (map / screen with HUD, zoom, test), **Tools** (the sprite, character and PETSCII editors) and **Help**. On the right: the language (EN/DE), light/dark and help. **Quit** is in the File menu. The window title shows the mode of the game (Hires / Multicolor).

## Two views

- **Map and actions (F2)**: the whole map with the **action layer** on top. Dashed lines show the rooms (sections). Coloured letters mark actions (S start, G goal, E enemy, * story point, D door, + energy, L life), walls are hatched, deadly cells red.
- **Screen with HUD (F3)**: one room as the C64 shows it, with the HUD. Here you paint the HUD and place its fields. "Section shown" chooses the room.

## Side panels

- **Left**: what you paint – the actions and their settings (map view), or HUD position, characters and fields (HUD view). With the Select tool: the settings of the selected cell and its map character.
- **Right**: the game – map, title, lives, energy, colours, memory, sprites, figures, story, pickups and doors, sounds, pictures and music, test and export.
- Every section folds with a click on its title. The panels scroll with the mouse wheel.

## Tools (far right)

= 1  Select | click a cell: change its action, or make all cells with its character walls / deadly
= 2  Paint | paint the action chosen on the left (drag for walls and deadly cells)
= 3  Erase | remove actions (also the right mouse button)
= 4  Edges | close or open the edge of a room: click near the edge
= 5  Hand | move the view (also the middle mouse button or Space + drag)

Below: undo, redo, the sprite / character / PETSCII / map editor (F6, F7, F8, F9), test (F5) and help.

## Moving around

Mouse wheel scrolls up and down, Shift + wheel sideways, Ctrl + wheel zooms (also + and −). The status bar shows the cell under the mouse, its room and its action.
`},
	{id: "map", group: "Making a game", title: "The map", body: `
# The map

## CharPad maps

**File → Load map (CharPad .ctm)** (or the button under **Game**) reads a **CharPad** project, versions 4, 5, 7 and 9, in **hires** (one colour per character) or **multicolor** (colours 8–15 make a character multicolour; multicolour 1 and 2 are taken from the file). A hires map in a multicolor game keeps its characters hires (colours 8–15 become 0–7); a multicolour map in a hires game shows as hires. The map, the characters and the colour of each character are taken. Blocks (tiles) are resolved into characters.

- The game uses **one character set**: at most **256 different characters** on the map (235 with the HUD on the left or right, because digits, the energy bar and the heart are added).
- Every character has **its own colour** (colour RAM); the background ($D021) and the border are set under **Game**.
- You can change the look of the characters at any time in the **character editor** (F7), and paint the map itself in the **map editor** (F9).
-> fonts | Character editor

## Rooms (sections)

With the HUD above or below a room is **40 × 20 characters**, with the HUD left or right **30 × 25**. A map of 120 × 40 characters therefore has 3 × 2 = six rooms. At most **255 rooms**. The HUD position – and with it the size of the rooms – is chosen when the game is made, together with the number of rooms; the **map editor** (F9) adds or removes rooms later. An imported map is padded to whole rooms.
-> mapeditor | Map editor

- **Open world**: the player walks from room to room at the edges.
- **Closed edges** (edge tool, 4) make walls between rooms; with **goals** and **starts** as exits you build levels.
-> sections | Rooms, edges and levels

## Colours

@palette
`},
	{id: "actions", title: "The action layer", body: `
# The action layer

Above the map lies a second layer: **one action per cell**. Choose an action on the left and click into the map (Paint, 2). Walls and deadly cells can be dragged. The right mouse button or the eraser (3) removes. With **Select (1)** click a cell to change its settings.

## Walls and deadly cells from a character

The quickest way: **Select (1)**, click a cell – under **Map character $xx** on the left: **All walls** or **All deadly** puts the action on every cell of the map that shows this character (trees, water …). **Remove walls and deadly cells there** takes them away. Cells with other actions keep them.

## The actions

- **Wall**: the player and the enemies cannot walk over it.
- **Death**: touching it costs a life at once.
- **Start** (number 1–32): start 1 is where the game begins and where the player comes back after losing a life. **Back to goal**: walking onto this start again leads back to that goal – so the player can return to the part of the map he came from.
- **Goal** (number 1–32): **Leads to start** sends the player to that start (another part of the map, a "portal"). A goal with start **0** wins the game.
- **Enemy**: the start of an enemy: type 1–5, behaviour and **speed** (¼ to 4 pixels per frame in quarter steps; the lowest value, "type", takes the speed of its type). At most **6 enemies per room**; they come back when the player enters the room again.
-> enemies | Enemy behaviour
- **Story point** (1–100): works only right after the story point before it. It shows its dialog and opens the doors of its number.
-> story | Story and dialogs
- **Door**: a wall until story point x is reached; then it shows the "open door" character.
- **Extra energy** / **Extra life**: collected once; the cell then shows the character chosen under **Pickups and doors**.
- **Key** (red, blue, yellow), **Locked door**, **Switch** and **Gate** (number 1–16), **Save point**.
-> keyitems | Keys, switches and save points

> Starts, goals, enemies, story points, doors and pickups count: **36 per room** (walls and deadly cells do not count).
`},
	{id: "sections", title: "Rooms, edges and levels", body: `
# Rooms, edges and levels

## Open world

By default all edges between rooms are **open**. When the player walks over the edge of the screen and there is a room on that side, it appears.

## Closed edges

The **edge tool (4)**: click near the edge of a room. A **red line** shows a closed edge – the player stops there. Clicking again opens it. Closing works on both sides (the neighbouring room gets the same edge). The outer edges of the map are always closed.

## Levels with exits

- A level is a group of rooms with closed edges around it.
- Its **exit** is a **goal** that leads to the **start** of the next level.
- A start with **Back to goal** lets the player return: walking onto that start leads back to the goal.
- A goal with start **0** wins the game.

In the tutorial the hall of the key is closed off; only the portal (goal 1 → start 2) leads there, and start 2 leads back to the portal.
`},
	{id: "sprites", title: "Sprites and figures", body: `
# Sprites and figures

## Sprites

**Sprites → Load …** reads **SpritePad** (.spd, .spr), **.c64sprites** (the sprite editor's files) and **raw sprites** (.bin, .raw, .prg: 64 bytes per sprite, the 64th byte holds multicolour flag and colour). **Add …** appends more. Hires and multicolour sprites can be mixed; multicolour 1 and 2 are shared by all sprites.

**Paint in the sprite editor … (F6)** opens the built-in editor with the sprites of the game.
-> spritesed | Sprite editor

The game has room for about **158 sprites**, mirrored ones included.

## Figures

Under **Player, enemies, shots** choose a figure, click one of the sprites shown there and then a place (or a place first, then a sprite; the places show the sprites at 2×):

- Every direction (up, up right, right, down right, down, down left, left, up left, **standing**) has **3 frames**, played **1 2 3 2**.
- Empty places take the sprites of another direction.
- **Mirror**: the left directions are made from the right ones.
- **Speed**: 1–3 pixels per frame (the default; every enemy on the map can have its own speed).
- Enemies also have a **name**, **hits needed**, **damage** (energy taken on touch), **points** and **shoots at the player**.
- **Shot** and **Enemy shot**: up to 4 sprites in a loop and the speed.

Without sprites the game uses circles.
`},
	{id: "enemies", title: "Enemy behaviour", body: `
# Enemy behaviour

Each enemy on the map has a **type** (1–5: sprites, speed, hits, damage, points, shooting), a **behaviour** and its own **speed**:

- **Chase the player** – walks towards the player.
- **Walk at random** – walks to and fro in random directions.
- **Walk and wait** – walks at random, then stands still, by turns.
- **Flee from the player** – runs away.
- **Story (dialog)** – stands still; touching it works like its **story point** and shows its dialog. It cannot be shot – good for a sage, a guard or a shopkeeper.

- **Patrol left / right** and **Patrol up / down** – walks straight on and turns at walls: guards in corridors.

Enemies of type "shoots at the player" fire enemy shots now and then. Touching an enemy or an enemy shot costs energy (the player blinks a moment and cannot be hurt).

## Shot patterns and bosses

For an enemy type that shoots, **Shots** chooses the pattern (click for the next one): **at the player**, a **spread of three**, a **cross +** or a **cross ×**. Up to 6 enemy shots fly at a time.

**Boss**: when an enemy of this type has only half of its hits left, it gets angry – it walks twice as fast and shoots three times as often. Give a boss many **hits needed**.
`},
	{id: "story", title: "Story and dialogs", body: `
# Story and dialogs

## Story points

The story is a chain of points **1 to 100**. A story point (on the map, or a figure with behaviour "Story") works only **right after the one before it**: 2 after 1, 3 after 2 … Reaching it

- shows its **dialog**,
- opens all **doors** of its number.

## Dialogs

Under **Story and dialogs** choose the story point and type its text. Long texts are split into pages. **Fire** shows the next page. **//** starts a new page. Letters are shown as capitals; ä ö ü ß become AE OE UE SS.

## Place and frame

Under **Dialogs: place and frame** you decide how dialogs look:

- **Where**: in the middle, top or bottom centred, one of the four corners, or a free position.
- **Width** and **height** of the box, text **from the left** or **centred**.
- **Frame**: thin line, round corners, thick line, blocks, pattern, stars, filled or none; and the colours of frame and text.
- **Paint the frame in the PETSCII editor …** opens the box to design it freely, character by character.

The preview shows the dialog of the chosen story point in the room; **Show it large on the screen** puts it over the screen view (F3).

> The box lies over the room as long as the character set of the game has room for its letters. When the map uses nearly all 256 characters, the lines beside the box are empty while the dialog shows.

> With **soft scrolling** the box is always in the middle (37 × 7).

## Questions

If the **last line** or the last page (after **//**) of a dialog starts with **?** (for example "?WILL YOU HELP US"), the last page asks a question with **YES** and **NO**: the joystick left / right chooses, fire answers. Only **YES** counts the story point as reached and opens its doors; after **NO** the player can come back and answer again.

## Doors

A **door** is a wall while it is closed. Two settings decide that by the progress of the story:

- **Opens**: from this story point on. **0** means it is open from the start.
- **Closes again**: from this story point on it is closed again. **0** means never. That is how a door shuts behind the player.

An open door cell shows the "open door" character (Pickups and doors).

## Doors with their own pictures

A **block** looks better: in the **map editor** (F9) make a block with 2 to 8 pictures and tick **This block is a door**. Picture 1 is the closed door, the last picture the open one, those between are its movement. Stamp it on the map and paint the action **Door** on it in the game editor – one click fills the whole block. The same works with **Gate** (switch) and **Locked door** (key).

A door block **without** an action opens and closes by itself, as long as the times of its pictures say. It never closes while the player stands in it.
`},
	{id: "pickups", title: "Pickups and doors", body: `
# Pickups and doors

- **Extra energy** gives the energy set under **Game** ("Extra energy").
- **Extra life** gives a life.
- Both are collected **once**; afterwards the cell shows a replacement character.

Under **Pickups and doors** choose for **extra energy**, **extra life** and the **open door** the character and colour the cell shows afterwards: click the button, then a character of the list – it takes the colour it has on the map – and change the colour if you like.

> Tip: draw pickups as single characters (8 × 8). A pickup of 2 × 2 characters needs an action on each of its cells.
`},
	{id: "keyitems", title: "Keys, switches and save points", body: `
# Keys, switches and save points

## Keys and locked doors

- A **key** has a colour: **red**, **blue** or **yellow**. Walking over it picks it up; the cell then shows the extra-energy character.
- A **locked door** of the same colour pushes the player back – unless he carries a key of its colour. Then the key is used up and all door cells of this colour in the room open (they show the open-door character). Enemies and shots never pass a locked door.
- The HUD field **Keys** shows the keys the player carries (three cells, in their colours).

## Switches and gates

- A **switch** (number 1–16): walking onto it opens all **gates** with its number – also in other rooms. Gates are walls until then, then they show the open-door character.
- One switch can open many gates; good for riddles: "the switch in the cellar opens the bridge".

## Save points

Walking over a **save point** remembers it: after losing a life the player starts there (in its room), not at start 1.
`},
	{id: "scroll", title: "Soft scrolling", body: `
# Soft scrolling

With **soft scrolling** the map moves smoothly with the player in all eight directions instead of changing the screen at the edge of a room. Switch it on in the dialog **New game** or later under **Game → Soft scrolling**. It needs the HUD at the **top** or the **bottom**.

## How it looks

- Between HUD and field one row stays **black**: there the interrupt changes the registers, so nothing flickers.
- The field shows about **38 × 18½ characters** of the map at a time (one row less than without scrolling; the left and right edge are hidden by the 38-column mode).
- The camera follows the player with a **calm zone** in the middle: only near the edge of the zone does the map move.

## Rooms stay

The map is still made of rooms: enemies, actions, story points and the tune belong to a room as before. The enemies of a room appear when the player enters it. **Closed edges** of a room are walls in its border cells; the edge of the map is a wall.

## Memory and speed

- In the game, the current room and the 8 rooms around it lie unpacked in memory; the next rooms are unpacked in the background while the player walks, so nothing stutters. The game needs about 13 KB more memory than without scrolling (see the memory display).
- Every 8 pixels the colours of the whole field move along. That takes about half a frame. With many enemies and a big tune the game can slow down a little; **All characters in one colour (faster)** saves this work (the colour RAM stays: in multicolour you still have the 3 shared colours).
- With the HUD below, a few sprite places are used for a copy of the HUD (139 sprites instead of 158).

The **check before the export** warns about rooms with more than 3 enemies.
`},
	{id: "rooms", title: "Room overview", body: `
# Room overview

**F4** (View → Room overview …, or the grid button in the toolbar) shows all rooms as small pictures, as the game shows them with the HUD.

- Click a room to select it, double click shows it on the map.
- **Test from here** starts the game test in this room.
- **Copy** and **Paste here** put a room over another one: characters, actions (without starts and goals), edges and tune.
- **Swap with …**, then click another room: the two rooms change places.
- **Tune of the room** (with a SID tune): the song that starts when the player enters.

While the mouse is over the map, the game editor knows the **room under the mouse** – Shift+F5 starts the test there.

## All editors stay in step

The sprite, character and map editors work on the game directly: every change shows in the game editor at once, without saving or asking.
`},
	{id: "hud", title: "The HUD", body: `
# The HUD

Press **F3** (Screen with HUD). The **HUD position** is chosen when the game is made (File → New) and stays fixed, because the size of the rooms depends on it:

- **Top** or **bottom**, 40 × 5 characters: the **C64 letters and graphics** (a character set of its own, switched by the raster interrupt).
- **Right** or **left**, 10 × 25 characters: the **characters of the map** (the program adds digits, the energy bar and a heart).

## Painting

Choose a character and a colour on the left and paint with the HUD tool (right button picks). Much more comfortable: **Paint in the PETSCII editor … (F8)** opens the HUD (top or bottom) in the PETSCII editor at its place on the screen.
-> petscii | PETSCII editor

## Fields

The game fills **fields**: choose one on the left and click into the HUD (right button removes):

- **Energy bar** – pixel exact, length 1–30.
- **Lives (number)** and **Lives (hearts)** – a heart per life, length = most hearts.
- **Score** – 6 digits.
- **Story point** – 3 digits.
`},
	{id: "media", title: "Sounds, pictures, music", body: `
# Sounds, pictures, music

## Sounds

Every event – shot, enemy hit, enemy defeated, player hit, life lost, extra energy, extra life, door opens, story point, next dialog page, next room, goal, **player walks** and **enemy walks** – gets a sound: one of the **14 ready-made effects** or one of your **own sounds** (★) from the sound generator. Click a button for the next sound ("none" switches it off), **▶** plays it as the C64 does. The effects use SID voice 3.

-> sounds | Sound generator

## Pictures

**Title**, **game over** and **won** can be C64 pictures: Koala, Art Studio and other C64 bitmap formats (hires or multicolour). Without a picture the game shows a text screen (the title, "GAME OVER", "WELL DONE!").

## Music

**Music (SID) → Load …** takes a **PSID** tune (called once per frame, e.g. from GoatTracker). It plays during the whole game; the engine is placed behind it in memory. **Song** chooses a song of the tune (0 = its start song). The sound effects use voice 3 – a tune that leaves voice 3 free sounds best.

**A tune per room**: in the **room overview (F4)** every room can start its own song of the SID file when the player enters it ("keep the tune" leaves the one that plays). Good for a boss room or a dungeon.
`},
	{id: "sounds", title: "Sound generator", body: `
# Sound generator

Under **Sounds** the generator makes **own sounds** by chance:

- Choose a **kind**: **Shot**, **Death**, **Explosion**, **Walk**, **Enemy death** or **Enemy walk**. Each kind has its own range of waveforms, envelopes, pitches and lengths.
- **Random** makes a new sound and plays it. Click again until you like it; **▶** plays it again.
- **for:** the event that gets it (set by the kind; click for the next event).
- **Use** keeps the sound in the game (★ in the lists) and gives it to that event.

**Own sounds** lists them with **▶** and **✕** (delete; events with it get no sound). They are saved in the .c64game file and can be chosen for any event.

## Walking sounds

**Player walks** and **Enemy walks** sound again and again while the player or any enemy moves – a little slower than the length of the sound. Other effects come first: a walking sound only starts when voice 3 is free.

> All sounds are played as on the C64: the same values go into the same SID registers frame by frame, in the editor (▶) and in the test.
`},
	{id: "modes", title: "Hires and multicolor", body: `
# Hires and multicolor

Every game is either **hires** or **multicolor**. You choose when the game is made – in the window at the start of the program or with **File → New**, together with the HUD position and the number of rooms – and it cannot be changed later.

## Hires

Every character has 8 × 8 pixels in **one colour** (0–15) on the background.

## Multicolor

- A character with a colour of **8–15** has 4 × 8 **double-wide** pixels in four colours: the background, **multicolour 1**, **multicolour 2** (both for the whole map, under **Game**) and the character colour (0–7).
- A character with a colour of 0–7 stays hires.
- The C64 letters of the HUD at the top or bottom and the dialog box always stay hires (their colours 0–7). A HUD on the left or right uses the characters of the map and can be multicolour.
- The map, the screen with HUD and the character editor show the multicolour characters.

## Sprites

**Sprites** can be hires or multicolour in both kinds of game (switch it in the sprite editor); sprite multicolour 1 and 2 are shared by all sprites.

> The tutorial exists for both: Help → Tutorial from the beginning: hires game / multicolor game.
`},
	{id: "memory", title: "Memory", body: `
# Memory

Under **Memory** the program shows how the C64 memory is used: **engine**, **character sets**, **sprites**, **rooms**, **dialogs**, **pictures**, **music** – and how much is still free. Everything must end below **$B000**.

- The map view shows the **packed size of every room**; the biggest rooms are listed.
- Rooms with repeated objects (trees, walls) pack well – typically 100–400 bytes each.
- Pictures need the most (several KB each); long dialogs add up.

If the game is too big: fewer or calmer rooms, shorter dialogs, fewer pictures.
`},
	{id: "test", title: "Test and export", body: `
# Test and export

## Test (F5)

**F5**, the play button or **Test the game** builds the program and runs it in the **built-in C64 emulator**:

= Cursor keys | joystick in port 2
= Ctrl or Enter | fire (hold: aim without walking)
= M | sound on / off
= Esc | end the test

= W | show walls (grey), deadly cells (red) and doors, gates, locks (blue)

The test plays the sound effects and the music through the built-in SID, with its filter. If you hear nothing: **Help → Test the sound** plays three effects and names the sound output of your system.

## Test from a room

**Shift+F5** (or **Game → Test from this room**) starts the test in the **room under the mouse** – the player stands near its middle. **Game → Test without damage**: the player cannot lose energy or lives, good to look at a level in peace. **Game → Show walls and deadly cells in the test** switches the overlay on (also: W in the test).

## Check before the export

**Export** first checks the game (also: **Game → Check the game …**, Shift+F7). The list shows problems: no start 1, no goal that wins, goals and starts that lead nowhere, rooms that cannot be reached, story points that can never come, locked doors without a key, gates without a switch, too many enemies or actions in a room, an almost full memory. **×** marks serious problems, **!** warnings. Click a problem with **→** to see its place on the map. **Export anyway** exports with warnings.

## Export

- **Export .prg** writes the finished C64 program. LOAD and RUN it on a C64 or in an emulator (VICE).
- **Export .asm** writes the complete **ACME source**: acme --cpu 6510 -f cbm -o game.prg game.asm

## Save

**File → Save** (Ctrl+S) keeps the whole project as **.c64game** (mode, map, actions, edges, sprites, figures, story, HUD, sounds and own sounds, pictures, music). Drop a .c64game or a sprite file onto the window to open or add it.

- Before saving, the old file is kept as **.bak** beside it.
- Every 2 minutes with unsaved changes an **automatic backup** is written; **File → Open the automatic backup** brings it back (after a crash, for example).
- **File → Recently opened** lists the last games.

-> play | How the game plays
`},
	{id: "play", title: "How the game plays", body: `
# How the game plays

- **Title** (picture or text) – fire starts.
- The player starts at **start 1**. Joystick in port 2: **8 directions**. **Fire** shoots in the direction the player looks to; while fire is held he stands and turns, so he can aim in all 8 directions.
- Up to 3 shots of the player and 3 enemy shots fly at a time; the **sprite multiplexer** shows up to 13 objects.
- Enemy touch and enemy shots cost **energy**. No energy or a **deadly** cell costs a **life**; the player goes back to start 1 (or the last start he walked over). No lives: **game over**.
- Shot enemies give **points**. **Story points** show dialogs (fire turns the pages) and open doors.
- At the edge of a room the next room appears (if the edge is open). **Goals** lead to their start; goal → start 0 is **won**.
- Game over and won show their picture or text; fire goes back to the title.
- With **High scores** (under Game) a list of the **5 best scores** follows; a new entry shows in yellow.
- **Keys** show in the HUD (field "Keys"); a **save point** is where the player comes back after losing a life.
`},
	{id: "spritesed", group: "Built-in editors", title: "Sprite editor", body: `
# Sprite editor

**Tools → Sprite editor: sprites of the game … (F6)** opens the editor with the **sprites of the game** and multicolour 1 and 2. **Back to the game editor** (File menu or top right) takes the changes into the game – one step that Ctrl+Z undoes. Unchanged sprites make no step. It always works on the sprites of the game – files come in with **File → Import** and go out with **File → Export**. **Ctrl+S** in the editor takes its data into the game and saves the game; the editor stays open.

> Deleting sprites moves the numbers of the sprites behind them. Places of figures whose sprite is gone become empty.

## Sprites on the C64

A sprite is 24 × 21 pixels (63 bytes): **hires** (24 × 21 in the sprite colour) or **multicolour** (12 × 21 double wide pixels: the sprite colour plus multicolour 1 and 2, shared by all sprites). Transparent pixels show the background.

## Drawing

- Tools: **Pencil** (D), **Line** (L), **Rectangle** (R), **Filled box** (B), **Fill** (F).
- Left button: the chosen colour; right button: transparent. **Alt+click** picks a colour, **Shift** draws a straight line.
- Colours **0 – 3**: transparent, sprite colour, multicolour 1, multicolour 2.
- **Mirror left/right** (M) paints both halves, **Overlay sprite** (O) shows a second sprite faded behind.
- **Edit**: flip, shift (Alt+arrows), invert, clear, copy and paste; **Rotate …** (Shift+R) by any angle, also as an animation into the next sprites.

## Sprite list, groups and animation

On the right: all sprites – **Add**, **Duplicate**, **Delete**, **Move**. **Sprite group** edits 1 × 2 up to 4 × 4 sprites as one large picture. On the left: preview 1× / 2× and the **animation** (from, to, speed, ping-pong; Space plays).

## Big figures in motion

On the left **Big figures in motion** shows figures of several sprites moving – for big players and bosses:

- **Sprites from the list**: size **1×2, 2×1, 2×2** up to 4 × 4, the first sprite, the number of pictures and their order in the list: **picture by picture** (all sprites of picture 1, then picture 2 …) or **part by part**.
- **Player** and **enemy types** (◂ ▸): put together as in the game, for each direction.
- **Play**, ◂ ▸ step through, **Show it large in the middle**.
- **Edit this picture as a group** opens its sprites in the middle as one large picture.

## Import and files

- **File → Import from the title picture or an image …** cuts sprites out of the title picture of the game or an image of 320 × 200 pixels (frame, raster of columns × rows, hires/multicolour, background).
- **Import sprites from a file**: .c64sprites, SpritePad (.spd), raw sprites – they replace the sprites in the editor.
- **Export**: sprite file (.c64sprites), ACME source, raw data (64 bytes per sprite), PNG sheet.
- **Save the game** (Ctrl+S) saves the whole game with the sprites.

= D L R B F | pencil, line, rectangle, filled box, fill
= 0 – 3 | colour
= C | hires / multicolour
= X / Y | flip
= I | invert
= M / O / G | mirror, overlay, grid
= ← → | previous / next sprite
= Space | play the animation
= Ctrl+Z / Ctrl+Y | undo / redo

> Ideas from Spritemate (Ingo Hinterding, MIT), MagSpriteEd (Magnar Harestad, MIT) and Sprite Studio 64 (Tobiasz Stamborski, MIT).
`},
	{id: "fonts", title: "Character editor", body: `
# Character editor

**Tools → Character editor: characters of the map … (F7)** (or **Edit the characters …** under **Game**) opens the editor with the **first 256 characters of the map**. **Back to the game editor** takes the new look into the game – the map itself stays the same. One step that Ctrl+Z undoes. It always works on the characters of the map; character set files come in with **File → Import** and go out with **File → Export**. Every change reaches the map at once. **Ctrl+S** in the editor takes its data into the game and saves the game; the editor stays open.

> In a **hires** game every character is hires. In a **multicolor** game the character editor opens in multicolour with the colours of the map; multicolour 1 and 2 changed there are taken into the game.

## Drawing

- Tools: **Pencil** (D), **Line** (L), **Rectangle** (R), **Fill** (F). Left button sets pixels (starting on a set pixel it clears), right button clears, **Shift** draws a straight line.
- Choose the character on the right or with the arrow keys. Drag over the grid to select **several characters**: clear, invert, flip, copy and paste then work on all of them.
- **Tile size** 1×1, 2×1, 1×2, 2×2 edits several characters as one – handy for 16 × 16 tiles.
- **Edit**: flip, rotate, invert, shift (Alt+arrows), copy, paste, clear, **Original** (the C64 ROM character), **Compare with ROM** (B).
- **Test text**: type and see the text in your characters.

## Import and files

- **File → Import characters …**: from the title picture, an image of 320 × 200 or the C64 font.
- **Picture → characters + map …** turns a picture into a character set and a screen map.
- **Import a character set from a file**: .c64font and raw character sets (.bin, .64c). **Start again from a C64 character set** takes the C64 font.
- **Export**: character set file (.c64font), ACME source, raw set (2048 bytes), PNG, picture of all characters (PNG, Art Studio, Koala).

= D L R F | pencil, line, rectangle, fill
= arrows | choose the character
= Alt+arrows | shift
= X / Y / T | flip / rotate
= I | invert
= B / G | compare with ROM, grid
= Ctrl+C / Ctrl+V | copy / paste
= Ctrl+Z / Ctrl+Y | undo / redo

> Ideas from KANJI (AMID64, MIT) and the C64 BDF font editor (garymeg, MIT).
`},
	{id: "mapeditor", title: "Map editor", body: `
# Map editor

**Tools → Map editor: the map of the game … (F9)** (or **Edit the map …** under **Game**) opens the **map of the game** – its characters with their colours, its blocks and the map itself. It comes from the map editor of C64 DPainter. **Back to the game editor** takes the changes into the game (one step that Ctrl+Z undoes); **Ctrl+S** takes them in and saves the game.

## Rooms

The yellow lines show the **rooms** of the game – as big as the play field beside the HUD (40 × 20 or 30 × 25 characters). The HUD never lies on the map. Under **Rooms** you set how many rooms the map has **across** and **down**: new rooms come at the right and at the bottom (with the empty character), removed ones go from there – together with the actions on them. Closed edges stay with their rooms.

**Room with HUD** shows a room as the game shows it, with the HUD: the room under the mouse, or one chosen with ◂ ▸.

## Tools

= 1  Character | draw with the character; right button erases
= 2  Block | stamp the block (on the block raster or freely)
= 3  Eraser | the empty character
= 4  Rectangle | drag a rectangle filled with the character
= 5  Fill | a connected area of equal characters
= 6  Pick | take the character of a cell (also Alt+click with every tool)
= 7  Select | drag a rectangle; copy, cut, delete, paste, make blocks (Ctrl+B)
= 8  Move the view | also with the middle button or Space
= C  Colour brush | change only the colour of the cells

## Colour on the map

Every cell of the map can have its **own colour** – the same stones dark grey here, light grey there. Under **Colour on the map** choose the colour all tools paint with; **Colour of the character** takes the one from the set again.

- The **colour brush (C)** changes **only the colour**, the character stays. Right button: back to the colour of the character. **Shift+click** colours the whole connected area.
- **Colour selection** colours the marked rectangle.
- Pick and Alt+click take character **and** colour; copies and blocks keep the colours.

> In a multicolour game these are the colours 0–7; whether a character is multicolour depends on the character.

## Font: characters @ to ?

The **first 64 characters** of the set (@ to ?, yellow frame) are reserved for the **font of the game**: the HUD at the top or bottom, dialogs and title texts show them. Change them like any other character. **File → Import a font** takes only these 64 from a file, **Put the C64 font back** restores the originals. The graphics of the game start at character 64. In older games and imported maps graphics in this range move behind it by themselves.

## Auto tiles

Paths, rivers and walls with their own corners and edges: draw **16 characters in a row** – character base + n has an edge on the sides where its neighbour does not belong to the group (n = up 1 + right 2 + down 4 + left 8; base + 0 has edges all round, base + 15 none). Under **Auto tiles** choose the base, then paint with the **auto-tile tool (9)**: every cell and its neighbours get the fitting character.

## Animated characters

In the character section, **Frames** (1–8) makes a character an animation: it and the characters after it in the set are shown in turn, **Frames per picture** long each (50 = one second). Water, fire and blinking lights move in the game on every cell that shows the first character.

## Actions on the map

**View → Actions of the game** (A) shows the actions of the game over the map – walls, starts, enemies, keys – so you know where they lie while you paint.

## Characters and blocks

- On the left: the **character** with its pixel editor (mirror, turn, invert, shift, copy, paste, clear) and its **colour** – everywhere on the map. In a multicolour game: “Multicolour character” and the four pens BG, MC1, MC2 and the character colour.
- The **character set** (16 × 16): click to choose. Q / W: previous / next character.
- Background, multicolour 1 and 2 and the border of the game.
- On the right: **blocks** of characters (size up to 16 × 16): new, from a selection, duplicate, delete; the block editor below fills its cells.

## Blocks with names, pictures and doors

- **Name**: shown in the block editor and the tooltip.
- **Pictures** (1–8): a block with several pictures moves in the game – steam, water, machines. Choose a picture and fill it; **Shows for** is set for every picture (50 = one second). The preview runs beside it.
- **This block is a door**: picture 1 is closed (a wall), the last one open. More under "Story and dialogs".
- In the game every block lives whose **first picture** is on the map – stamped or painted by hand. Walls and deadly cells are set with the actions as always.

> At most **16** moving blocks per room, and a block must not lie across the edge of a room.

> With **soft scrolling** blocks stand still; doors on them still open and close. Own colours need one more character of the set each there (at most 256).

## Files

- **File → Import a CharPad project (.ctm)** replaces the map (fitted to the mode of the game and to whole rooms); **Import a character set** takes .c64font, .ctm, .64c, .bin or .chr.
- **File → Export**: CharPad 9 or CharPad 5 (the map is cut into blocks), the map as PNG.

= Ctrl+Z / Ctrl+Y | undo / redo
= Ctrl+C / Ctrl+X / Ctrl+V | copy / cut / paste
= Ctrl+A | select all
= Ctrl+B | selection → new blocks
= G | character grid
= + / − / Ctrl + wheel | zoom
= arrow keys (Shift) | move by a character (a screen)
`},
	{id: "petscii", title: "PETSCII editor", body: `
# PETSCII editor

**Tools → PETSCII editor: HUD of the game … (F8)** (or **Paint in the PETSCII editor …** in the HUD view) opens the **HUD** – top or bottom, 40 × 5 – at its place on the 40 × 25 screen. Only the **HUD** (yellow frame, with the fields of the game) can be painted; the room around it shows dimmed. The **frame of the dialogs** opens the same way from **Dialogs: place and frame**. It is taken back with **Back to the game editor** (one step, Ctrl+Z undoes it). The HUD on the left or right uses the characters of the map; change those in the character editor. Petmate files come in with **File → Import** and go out with **File → Export**. **Ctrl+S** in the editor takes its data into the game and saves the game; the editor stays open.

## Tools

= 1  Draw | the character in the colour – right button erases
= 2  Colorize | only the colour
= 3  Character only | only the character
= 4  Eraser | spaces
= 5  Brush | drag a rectangle to copy it, click to stamp it
= 6  Text | click a cell and type
= 7  Select | a rectangle: invert, delete, mirror, turn, brush; drag to copy
= 8  Block pen 2 × 2 | paints with quarter blocks (80 × 50 "pixels")

- Alt+click picks character and colour, Shift draws straight lines, Alt+arrows shift the screen.
- On the right: the 256 characters in several **arrangements** (ROM order, by shape, letters, lines, blocks, symbols). W A S D move, F inverts, Q / E change the colour.

## Files

- **Open / Save**: Petmate files (.petmate).
- **Convert the title picture or an image …** turns a picture into PETSCII.
- **Export**: C64 program, ACME source, PNG with border.

> Ideas from Petmate (nurpax, MIT), petsciirender (gnacu), PETSCII editor (Marq, WTFPL) and Image-to-PETSCII (amb). The characters are the C64 character ROM © Commodore.
`},
	{id: "keys", group: "Reference", title: "Keyboard shortcuts", body: `
# Keyboard shortcuts

## Game editor

= F1 | help
= F2 / F3 | map and actions / screen with HUD
= F4 | room overview
= F5 | test the game
= F12 | short guides with moving pictures (again: fold the window)
= Shift+F5 | test from the room under the mouse
= Shift+F7 | check the game
= F6 / F7 / F8 / F9 | sprite / character / PETSCII / map editor
= 1 – 5 | select, paint, erase, edges, hand
= + / − | zoom
= Ctrl + wheel | zoom
= Shift + wheel | scroll sideways
= Space + drag / middle button | move the view
= Ctrl+Z / Ctrl+Y | undo / redo
= Ctrl+S / Ctrl+O | save / open

## Game test

= Cursor keys | joystick in port 2
= Ctrl or Enter | fire
= M | sound on / off
= W | walls and deadly cells
= Esc | end

## Dialogs

= Esc | close
= Enter | OK

{MACNOTE}
`},
	{id: "files", title: "Files", body: `
# Files

= .c64game | the project: map, actions, edges, sprites, figures, story, HUD, sounds, pictures, music (JSON)
= .ctm | CharPad map (versions 4, 5, 7, 9; hires or multicolour)
= .spd / .spr | SpritePad sprites
= .c64sprites | sprites of the sprite editor
= .bin / .raw / .prg | raw sprites (64 bytes each) or a raw character set
= .kla / .art / … | C64 pictures for title, game over, won
= .sid | PSID music
= .c64font | character set of the character editor
= .petmate | PETSCII screen (Petmate)
= .prg | the finished game
= .asm | its ACME source

Settings: {SETTINGS}
`},
	{id: "limits", title: "Limits", body: `
# Limits of the test version

- One character set for the map (hires or multicolour): at most 256 different characters (235 with the HUD left or right).
- About **158 sprites** (mirrored ones included).
- **255 rooms**; 36 actions per room besides walls and deadly cells; **6 enemies** per room.
- **32** starts and goals, **100** story points, **256** pickups.
- Dialogs: capitals only, one input line per story point ("//" = new page).
- The program must end below **$B000**.
- The SID filter is not emulated: in the editor and the test, filtered music sounds brighter than on a C64.
- Tested in the built-in emulator; the raster split at the HUD may be a line off on a real C64.
`},
	{id: "tech", title: "Technical background", body: `
# Technical background

The generated program is a 6502 engine (about 7.7 KB) plus tables and packed data.

## Memory

= $0801 | BASIC line (SYS)
= $0810 … | engine, tables, packed rooms, dialogs, pictures (up to $AFFF); behind a SID in low memory
= $B000 | characters of the current room
= $B400 | cell flags (wall, death)
= $B800 | actions of the room
= $BC00 | collected pickups, object tables, sprite lists
= $C000 | screen (VIC bank 3)
= $C800 | map character set
= $D000 | system character set (HUD, dialogs) under the I/O area
= $D800 – $FF7F | sprites
= $E000 | bitmap of the pictures

## Engine

- **Flip screen**: the characters, flags and actions of a room are unpacked when the player enters it (an LZ packer of its own).
- **Raster interrupt**: a sorted event list per frame switches the character set for HUD and dialog box and reuses sprites (multiplexer: up to 13 objects).
- Collision with the map by points on the edges of the figure's box, movement in 1-pixel steps.
- Sound effects on voice 3 (wave, ADSR, start frequency, change per frame, length, pulse width); walking sounds repeat while the figures move; SID music called once per frame.
- Multicolor: $D016 bit 4, $D022/$D023 = multicolour 1 and 2 of the map; characters with colour 8–15 are multicolour.
- Enemy speed in quarter pixels: every frame the speed is added to a remainder; the whole pixels are walked.
- I/O on, no ROMs ($01 = $35), own interrupt vectors.
`},
	{id: "tips", title: "Tips", body: `
# Tips

- **Test early and often** (F5) – after the start is set the game already runs.
- **Walls from characters**: draw your map so that one character means "wall" (trees, stones) – one click makes them all walls.
- Use **single characters** for pickups.
- **Calm rooms** pack better: repeated tiles need little memory.
- Give every room **an idea**: a riddle, a door, a figure that talks.
- Story figures (behaviour "Story") cannot be shot – use them for hints.
- Keep the edges of a level closed and let **goals** lead to the next level.
- The sprite multiplexer can show 13 objects; too many on one line flicker.
`},
	{id: "info", title: "Info", body: `
# C64 TopDown GM

**Version ` + AppVersion + `** (test version) · by **` + AppAuthor + `** · ` + AppLicense + `

A top view game maker for the Commodore 64 for Windows, macOS and Linux. It turns a CharPad map, sprites and settings into a complete C64 game – program and ACME source. Sprite, character and PETSCII editor are built in. Interface in English and German.

## What the generated game does

- Flip screen: the map is shown room by room; open world or levels with closed edges.
- HUD top, bottom, left or right with energy bar, lives, score and story point.
- Player with 8 directions and standing, 3 frames each; shooting in 8 directions.
- 5 enemy types with 5 behaviours, optionally shooting; up to 6 enemies per room.
- Sprite multiplexer for up to 13 objects; raster interrupt for HUD and dialog box.
- Story points 1–100, doors, dialogs with pages; extra energy, extra lives, deadly cells, walls, starts and goals.
- Hires or multicolor games; every enemy with its own speed.
- 14 sound effects plus a sound generator (shot, death, explosion, walk, enemy death, enemy walk) with listening; SID music, title, game over and won pictures.
- Packed data; the whole game in one program, plus its ACME source.

## Graphics of the tutorial

The tiles, figures and pictures of the tutorial game "PIXEL QUEST" were drawn for C64 TopDown GM. You may use them freely in your own games and pass those games on.

## Credits

- **Ideas**: Solarus (rooms, story switches), the Adventure Construction Set and SEUCK (games from tables), cadaver's C64 game framework (objects, multiplexed sprites).
- **Sprite editor**: ideas from Spritemate, MagSpriteEd, Sprite Studio 64 (MIT).
- **Character editor**: ideas from KANJI and the C64 BDF font editor (MIT).
- **PETSCII editor**: ideas from Petmate (MIT), petsciirender, ventti/petscii (WTFPL), Image-to-PETSCII.
- **Characters**: C64 character ROM © Commodore.
- **Palettes**: c64gfx.com palette collection, Pepto.
- **Font**: DejaVu Sans (Bitstream Vera / DejaVu fonts license).
- **Libraries**: Go and its standard library (BSD); purego by Ebitengine (Apache 2.0, macOS); xgb by BurntSushi and jezek (BSD, Linux); golang.org/x/image and x/text (BSD).
- **C64 knowledge**: C64-Wiki, codebase64, retro-programming.de.
- Made from the game editor of **C64 DPainter** by IT-Dummköpfen.

-> start | Back to the start
`},
}
