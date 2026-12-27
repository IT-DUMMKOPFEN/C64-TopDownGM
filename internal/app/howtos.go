package app

import (
	"sync"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/game"
)

// --- The short guides ---------------------------------------------------------------------------------
//
// Every step: a text in both languages, the editor and the open sections, and the film as a script.
// howto_test.go plays them all and checks the result of every step.

var howOnce sync.Once
var howAll []howto

func howtos() []howto {
	howOnce.Do(func() { howAll = makeHowtos() })
	return howAll
}

// chr: a character in the character set of the map editor.
func chr(c int) fop { return at("mp_charset", c%16, c/16, 16, 16) }

// sprite: a sprite in the picker of the figures.
func sprite(n int) fop { return fop{kind: fTo, id: "ge_sprpick", grid: [4]int{n, 0, -1, 0}} }

// kindBtn: an action in the list on the left.
func kindBtn(k int) string { return "ge_k" + itoa(k) }

// allKind: the cells have an action of this kind.
func allKind(p *game.Project, kind int, cells ...[2]int) bool {
	for _, c := range cells {
		if a := p.ActionAt(c[0], c[1]); a == nil || a.Kind != kind {
			return false
		}
	}
	return true
}

func act(p *game.Project, cells [][2]int, a game.Action) {
	for _, c := range cells {
		a.X, a.Y = c[0], c[1]
		p.SetAction(a)
	}
}

var one = func(x, y int) [][2]int { return [][2]int{{x, y}} }

func de2(de bool, en, g string) string {
	if de {
		return g
	}
	return en
}

// howAct: the sections of an action: the list and its settings.
var howAct = []string{"ge.Act", "ge.Props"}

func makeHowtos() []howto {
	room := func(objects ...string) func(bool) *game.Project {
		return func(de bool) *game.Project { return howLevel(de, objects...) }
	}
	return []howto{
		// ---- first steps -------------------------------------------------------------------------
		{id: "new", cat: 0, help: "start", title: tx("Start a new game", "Ein neues Spiel beginnen"),
			sub:  tx("Graphics mode, place of the HUD, number of rooms, template", "Grafikmodus, Platz des HUDs, Zahl der Räume, Vorlage"),
			base: room(),
			steps: []howStep{
				{text: tx("File → New game asks for four things. Hires or multicolour and the place of the HUD stay fixed for this game. The number of rooms can be changed later. A template gives you a finished small game to take apart; “Empty” begins with nothing.",
					"Datei → Neues Spiel fragt vier Dinge ab. Hires oder Multicolor und der Platz des HUDs bleiben für dieses Spiel fest. Die Zahl der Räume kannst du später ändern. Eine Vorlage gibt dir ein fertiges kleines Spiel zum Auseinandernehmen, „Leer“ beginnt mit nichts."),
					ops: script(to("menu_File"), click1(), wait(700), do(func(g *App) { g.menuOpen = -1; g.modal = &newGameDialog{} }), wait(500),
						tap("ng_m1"), wait(300), tap("ng_hp1"), wait(300), tapN("ng_rx+", 1), wait(300), tap("ng_tpl"+itoa(tplAction)), wait(700), tap("ng_ok"), wait(500), wide()),
					check: func(p *game.Project) bool { return p.Map.Multi && p.Map.W >= 120 && len(p.Actions) > 5 }},
				{text: tx("F5 plays the game at once, exactly as it will run on the C64: cursor keys are the joystick, Ctrl or Enter is fire, Esc brings you back to the editor.",
					"F5 spielt das Spiel sofort, genau so, wie es auf dem C64 laufen wird: Die Pfeiltasten sind der Joystick, Strg oder Enter ist Feuer, Esc bringt dich zurück in den Editor."),
					ops: script(wait(300), show("F5", "F5"), play("R30 .4 F4 .10 F4 .10 D30 F4 .10 L20 F4 .20"))},
			}},
		{id: "test", cat: 0, help: "test", sections: []string{"ge.Build"}, title: tx("Test your game", "Dein Spiel testen"),
			sub:  tx("The whole game, a single room, without damage", "Das ganze Spiel, ein einzelner Raum, ohne Schaden"),
			base: room("path", "portal"),
			steps: []howStep{
				{text: tx("Press F5 or the button “Test the game” as often as you like: after every change you see at once how it plays. The game runs in a built-in C64.",
					"Drücke F5 oder den Knopf „Spiel testen“, so oft du willst: Nach jeder Änderung siehst du sofort, wie es sich spielt. Das Spiel läuft in einem eingebauten C64."),
					open: []string{"ge.Build"},
					ops:  script(to("ge_test"), wait(500), show("F5", "F5"), play("R60 .10 D20 L20 .10"))},
				{text: tx("You need not walk through the whole game to try the last room: F4 shows all rooms – choose one and test from there. In the menus you also find “Test without damage” and a view of walls and deadly cells for the test.",
					"Um den letzten Raum zu probieren, musst du nicht durch das ganze Spiel laufen: F4 zeigt alle Räume – wähle einen und teste von dort. In den Menüs findest du auch „Test ohne Schaden“ und die Anzeige von Mauern und tödlichen Zellen im Test."),
					ops: script(show("F4", "F4"), do(func(g *App) { g.openRooms() }), wideFor(2600), do(func(g *App) { g.modal = nil }),
						do(func(g *App) {
							act(g.ge.p, one(43, 9), game.Action{Kind: game.ActStart, N: 1})
							g.ge.p.SetAction(game.Action{X: 6, Y: 9})
						}), play("R40 D20 R30 .10"))},
			}},
		{id: "paint", cat: 1, help: "mapeditor", sections: []string{"mp.Set", "ge.Game"}, title: tx("Paint the map", "Die Karte malen"),
			sub:  tx("Characters, rectangle, eraser – in the map editor (F9)", "Zeichen, Rechteck, Radierer – im Map-Editor (F9)"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Set"},
					text: tx("F9 opens the map editor. Choose a character in the character set and paint with the mouse button held. The right button erases.",
						"F9 öffnet den Map-Editor. Wähle im Zeichensatz ein Zeichen und male mit gedrückter Maustaste. Die rechte Taste radiert."),
					ops:   script(chr(howBrick), click1(), wait(200), drag(box(12, 5, 21, 5)...), wait(400), rdrag(box(20, 5, 21, 5)...), wait(400)),
					check: func(p *game.Project) bool { return p.Map.At(12, 5) == howBrick && p.Map.At(21, 5) == howGrass }},
				{edit: edMap, open: []string{"mp.Set"},
					text: tx("For big areas take the rectangle (key 4): drag it from corner to corner, it is filled with the character. “Fill” (key 5) fills a connected area, the pick tool (key 6, or Alt+click with every tool) takes a character from the map.",
						"Für große Flächen nimm das Rechteck (Taste 4): von Ecke zu Ecke aufziehen, es wird mit dem Zeichen gefüllt. „Füllen“ (Taste 5) füllt eine zusammenhängende Fläche, die Pipette (Taste 6, oder Alt+Klick mit jedem Werkzeug) nimmt ein Zeichen von der Karte."),
					ops:   script(tap("mp_t"+itoa(mapRect)), chr(howWater), click1(), drag([2]int{25, 12}, [2]int{27, 13}, [2]int{30, 14}, [2]int{32, 15}), wait(700)),
					check: func(p *game.Project) bool { return p.Map.At(28, 13) == howWater }},
				{edit: edMap,
					text: tx("“Back to the game editor” (top right, or Esc) takes the map into the game. So far these are only pictures: the player walks over everything. Walls and deadly cells: the next guide.",
						"„Zurück zum Game Editor“ (oben rechts oder Esc) übernimmt die Karte ins Spiel. Bisher sind das nur Bilder: Die Figur läuft über alles hinweg. Mauern und tödliche Zellen: nächste Anleitung."),
					ops: script(tap("edclose"), wait(300), wide(), show("F5", "F5"), play("R42 U30 R20 .20"))},
			}},
		{id: "walls", cat: 1, help: "actions", sections: []string{"ge.Act"}, title: tx("Walls and deadly cells", "Mauern und tödliche Zellen"),
			sub: tx("Paint them, or all cells of a character at once", "Malen oder alle Zellen eines Zeichens auf einmal"),
			base: func(de bool) *game.Project {
				p := howLevel(de, "nowalls", "pool")
				for x := 26; x < 32; x++ {
					p.Map.Set(x, 9, howBrick)
				}
				return p
			},
			steps: []howStep{
				{open: howAct,
					text: tx("What the player cannot walk over needs the action “Wall”. Choose it on the left and drag over the cells with the mouse button held. The right button takes it away again.",
						"Worüber die Figur nicht laufen darf, bekommt die Aktion „Mauer“. Wähle sie links und ziehe mit gedrückter Maustaste über die Zellen. Die rechte Taste nimmt sie wieder weg."),
					ops:   script(tap(kindBtn(game.ActWall)), drag(box(26, 9, 31, 9)...), wait(500)),
					check: func(p *game.Project) bool { return allKind(p, game.ActWall, cellsOf(26, 9, 31, 9)...) }},
				{open: []string{"ge.Char"},
					text: tx("Quicker for trees and water: take the select tool (1), click one cell and then “All walls” or “All deadly” – every cell with this character gets it. A tree of 2 × 2 characters needs that four times.",
						"Schneller geht es bei Bäumen und Wasser: Nimm das Auswahl-Werkzeug (1), klicke eine Zelle an und dann „Alles Mauern“ oder „Alles tödlich“ – jede Zelle mit diesem Zeichen bekommt es. Ein Baum aus 2 × 2 Zeichen braucht das viermal."),
					ops: script(tap("ge_sel"), tapCell(6, 0), tap("ge_cwall"), tapCell(7, 0), tap("ge_cwall"), wait(300), tapCell(14, 14), tap("ge_cdeath"), wait(300), wide(),
						do(func(g *App) {
							g.ge.tool = geSelect
							for i, c := range g.ge.p.Map.Map {
								if x, y := i%80, i/80; c == howTree+2 || c == howTree+3 {
									g.ge.p.SetAction(game.Action{X: x, Y: y, Kind: game.ActWall})
								} else if c == howWater+1 {
									g.ge.p.SetAction(game.Action{X: x, Y: y, Kind: game.ActDeath})
								}
							}
						}), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActWall, [2]int{0, 0}, [2]int{1, 1}, [2]int{40, 2}) && allKind(p, game.ActDeath, howPool...)
					}},
				{text: tx("In the game: walls stop the player and the enemies, shots too. Touching a deadly cell costs a life.",
					"Im Spiel: Mauern halten die Figur und die Gegner auf, auch Schüsse. Wer eine tödliche Zelle berührt, verliert ein Leben."),
					ops: script(show("F5", "F5"), play("R80 .20 G16 V13 .60"))},
			}},
		{id: "color", cat: 1, help: "mapeditor", sections: []string{"mp.Pen"}, title: tx("Give single cells another colour", "Einzelnen Zellen eine andere Farbe geben"),
			sub:  tx("The colour brush in the map editor", "Der Farbpinsel im Map-Editor"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Pen"},
					text: tx("The same bricks, light here and dark there: in the map editor (F9) choose a colour under “Colour on the map” and take the colour brush (C). It changes only the colour, not the character. The right button brings the normal colour back, Shift+click colours the whole connected area.",
						"Dieselben Steine, hier hell, dort dunkel: Im Map-Editor (F9) wählst du unter „Farbe auf der Karte“ eine Farbe und nimmst den Farbpinsel (C). Er ändert nur die Farbe, nicht das Zeichen. Die rechte Taste holt die normale Farbe zurück, Umschalt+Klick färbt die ganze zusammenhängende Fläche."),
					ops: script(tap("mp_pcol7"), tap("mp_pcbrush"), drag(box(14, 6, 20, 6)...), wait(300), tap("mp_pcol3"), drag(box(15, 7, 19, 7)...), wait(300), rdrag(box(14, 6, 15, 6)...), wait(500)),
					check: func(p *game.Project) bool {
						return p.Map.CellColor(18, 6) == 7 && p.Map.CellColor(18, 7) == 3 && p.Map.CellColor(14, 6) != 7
					}},
				{edit: edMap, open: []string{"mp.Char"},
					text: tx("If a character should have another colour everywhere, change it on the left under “Character”: this counts for all its cells at once. In a multicolour game a cell can have the colours 0–7.",
						"Soll ein Zeichen überall eine andere Farbe haben, ändere sie links unter „Zeichen“: Das gilt für alle seine Zellen auf einmal. In einem Multicolor-Spiel kann eine Zelle die Farben 0–7 haben."),
					begin: func(g *App) { g.mp.setChar(howTree) },
					ops:   script(tap("mp_ccol87"), wait(700), tap("mp_ccol85"), wait(500))},
			}},
		{id: "blocks", cat: 1, help: "mapeditor", sections: []string{"mp.Blocks"}, title: tx("Make blocks and stamp them", "Blöcke machen und stempeln"),
			sub:  tx("Several characters as one object: trees, houses, chests", "Mehrere Zeichen als ein Objekt: Bäume, Häuser, Truhen"),
			base: room("chest"),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Blocks"},
					text: tx("An object of several characters is painted once and then kept as a block. In the map editor (F9) set the size of the blocks, here 2 × 2. Then drag a frame around the object with the selection (key 7) and click “From selection”.",
						"Ein Objekt aus mehreren Zeichen malst du einmal und behältst es als Block. Im Map-Editor (F9) stellst du die Größe der Blöcke ein, hier 2 × 2. Dann ziehst du mit der Auswahl (Taste 7) einen Rahmen um das Objekt und klickst auf „Aus Auswahl“."),
					ops: script(tapN("mp_tw+", 1), tapN("mp_th+", 1), wait(200), tap("mp_t"+itoa(mapSelect)), drag([2]int{12, 13}, [2]int{13, 13}, [2]int{13, 14}), wait(300),
						tap("mp_bsel"), wait(600)),
					check: func(p *game.Project) bool { return len(p.Map.Tiles) == 1 && p.Map.Tiles[0][0] == 64+59 }},
				{edit: edMap, open: []string{"mp.Blocks"},
					text: tx("Now stamp it: click the block, take the block tool (key 2) and click on the map. With “Blocks on the block raster” they snap to a grid; without it you place them freely.",
						"Jetzt stempeln: Klicke den Block an, nimm das Block-Werkzeug (Taste 2) und klicke auf die Karte. Mit „Blöcke am Blockraster einrasten“ sitzen sie in einem Raster, ohne den Haken setzt du sie frei."),
					begin: func(g *App) { g.mp.snap = false },
					ops:   script(tap("mp_blk0"), tap("mp_t"+itoa(mapBlock)), tapCell(20, 13), wait(200), tapCell(24, 13), wait(200), tapCell(28, 13), wait(500)),
					check: func(p *game.Project) bool {
						return p.Map.At(20, 13) == 64+59 && p.Map.At(28, 13) == 64+59
					}},
				{edit: edMap, open: []string{"mp.BlockEd"},
					text: tx("In the block editor below you give the block a name, exchange single characters (choose one in the set, click into the block) and give it several pictures. How a block moves: “Water, fire, movement”.",
						"Im Block-Editor darunter gibst du dem Block einen Namen, tauschst einzelne Zeichen (im Zeichensatz wählen, in den Block klicken) und gibst ihm mehrere Bilder. Wie sich ein Block bewegt: „Wasser, Feuer, Bewegung“."),
					ops:   script(tap("mp_bname"), typed("CHEST", "TRUHE"), wait(700)),
					check: func(p *game.Project) bool { return p.Map.TileName(0) != "" }},
			}},
		{id: "anim", cat: 1, help: "mapeditor", sections: []string{"mp.BlockEd"}, title: tx("Water, fire, movement", "Wasser, Feuer, Bewegung"),
			sub:  tx("Characters and blocks with several pictures", "Zeichen und Blöcke mit mehreren Bildern"),
			base: room("pool"),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Set", "mp.Char"},
					text: tx("Draw the pictures of the movement as characters one after the other in the set. Then choose the first one in the map editor (F9) and set “Animation” to the number of pictures: every cell with this character moves, on the map and in the game. Below is how long each picture shows.",
						"Zeichne die Bilder der Bewegung als Zeichen hintereinander in den Zeichensatz. Wähle dann im Map-Editor (F9) das erste und stell „Animation“ auf die Zahl der Bilder: Jede Zelle mit diesem Zeichen bewegt sich, auf der Karte und im Spiel. Darunter steht, wie lange jedes Bild zu sehen ist."),
					ops:   script(chr(howWater), click1(), tapN("mp_anf+", 1), tapN("mp_ans+", 4), wait(500), cell(17, 13), wait(1800)),
					check: func(p *game.Project) bool { return p.Map.AnimOf(howWater) != nil }},
				{text: tx("In the game it goes on by itself. Up to 16 characters can have pictures. Whole blocks can move too: in the map editor give a block 2 to 8 pictures, each with its own time.",
					"Im Spiel läuft es von selbst. Bis zu 16 Zeichen können Bilder haben. Auch ganze Blöcke können sich bewegen: Gib im Map-Editor einem Block 2 bis 8 Bilder, jedes mit eigener Dauer."),
					ops: script(show("F5", "F5"), play("R40 .120"))},
			}},
		{id: "rooms", cat: 1, help: "rooms", sections: []string{"mp.Rooms"}, title: tx("More rooms", "Mehr Räume"),
			sub:  tx("Make the map larger, go from room to room", "Die Karte vergrößern, von Raum zu Raum gehen"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Rooms"},
					text: tx("The map consists of rooms, each as large as the play field; yellow lines show them. In the map editor (F9) you set under “Rooms” how many there are across and down. New rooms come at the right and at the bottom.",
						"Die Karte besteht aus Räumen, jeder so groß wie das Spielfeld; gelbe Linien zeigen sie. Im Map-Editor (F9) stellst du unter „Räume“ ein, wie viele es waagerecht und senkrecht sind. Neue Räume kommen rechts und unten dazu."),
					begin: func(g *App) { g.mp.zoom = 1 },
					ops:   script(wide(), tapN("mp_rx+", 1), wait(500), tapN("mp_ry+", 1), wait(300), wide(), wait(400)),
					check: func(p *game.Project) bool { return p.Map.W == 120 && p.Map.H == 40 }},
				{text: tx("Walking out of the picture leads into the neighbouring room, when no wall is in the way – in all four directions. F4 shows all rooms as an overview: copy, exchange, test from there.",
					"Wer aus dem Bild läuft, kommt in den Nachbarraum, wenn keine Mauer im Weg ist – in alle vier Richtungen. F4 zeigt alle Räume als Übersicht: kopieren, tauschen, von dort testen."),
					ops: script(show("F4", "F4"), do(func(g *App) { g.openRooms() }), wideFor(2600), do(func(g *App) { g.modal = nil }), show("F5", "F5"),
						do(func(g *App) {
							act(g.ge.p, one(32, 9), game.Action{Kind: game.ActStart, N: 1})
							g.ge.p.SetAction(game.Action{X: 6, Y: 9})
						}), play("R90 .20"))},
			}},
		{id: "scroll", cat: 1, help: "scroll", title: tx("Soft scrolling", "Softscrolling"),
			sub:  tx("The map moves with the player instead of changing room by room", "Die Karte bewegt sich mit, statt Raum für Raum zu wechseln"),
			base: room("path"),
			steps: []howStep{
				{open: []string{"ge.Game"},
					text: tx("Tick “Soft scrolling” under “Game”. It needs the HUD at the top or the bottom and about 13 KB more memory. Then the map moves smoothly with the player in all directions.",
						"Setze unter „Spiel“ den Haken bei „Softscrolling“. Es braucht das HUD oben oder unten und etwa 13 KB mehr Speicher. Dann bewegt sich die Karte weich mit der Figur in alle Richtungen."),
					ops:   script(tap("ge_scroll"), wait(700), show("F5", "F5"), play("R200 .20 L60")),
					check: func(p *game.Project) bool { return p.Scroll }},
			}},
		{id: "door", cat: 2, help: "story", title: tx("How do doors work?", "Wie funktionieren Türen?"),
			sub:  tx("A door that a chest, a dialog or a defeated boss opens", "Eine Tür, die eine Truhe, ein Dialog oder ein besiegter Boss öffnet"),
			base: room("door", "chest"),
			steps: []howStep{
				{open: howAct,
					text: tx("First what opens the door. Here it is the chest: choose the action “Story point”, number 1, and paint it over the picture of the chest. A story point is something that has happened – the game remembers it.",
						"Zuerst das, was die Tür öffnet. Hier ist es die Truhe: Wähle die Aktion „Story-Punkt“, Nummer 1, und male sie über das Bild der Truhe. Ein Story-Punkt ist etwas, das passiert ist – das Spiel merkt es sich."),
					ops: script(tap(kindBtn(game.ActStory)), drag(box(12, 13, 13, 14)...), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActStory, howChest...) && p.ActionAt(12, 13).N == 1
					}},
				{open: howAct,
					text: tx("Now the door: action “Door”, “Opens” from story point 1. Paint it over all cells of the door. Until then these cells are a wall; afterwards the way is free.",
						"Jetzt die Tür: Aktion „Tür“, „Öffnet“ ab Story-Punkt 1. Male sie über alle Zellen der Tür. Bis dahin sind diese Zellen eine Mauer, danach ist der Weg frei."),
					ops: script(tap(kindBtn(game.ActDoor)), to("ge_dopen"), wait(700), drag(howDoor...), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActDoor, howDoor...) && p.ActionAt(24, 9).N == 1
					}},
				{text: tx("Test it with F5: the door stops the player. He touches the chest – and the door is open.",
					"Teste es mit F5: Die Tür hält die Figur auf. Sie berührt die Truhe – und die Tür ist offen."),
					ops: script(show("F5", "F5"), play("R80 .20 G12 V13 .40 V9 G35 .20"))},
				{open: howAct,
					text: tx("“Closes again” shuts a door behind the player: with “Opens” from the start and “Closes again” from story point 2 it is open until point 2 is reached. Below you also find doors with keys, switches and doors with their own pictures as guides of their own.",
						"„Schließt wieder“ macht eine Tür hinter der Figur zu: Mit „Öffnet“ von Anfang an und „Schließt wieder“ ab Story-Punkt 2 ist sie offen, bis Punkt 2 erreicht ist. Türen mit Schlüssel, mit Schalter und mit eigenen Bildern haben ihre eigenen Anleitungen."),
					begin: func(g *App) { g.ge.kind = game.ActDoor; g.ge.tpl.Kind = game.ActDoor },
					ops:   script(tapN("ge_dopen-", 1), wait(400), tapN("ge_dclose+", 2), wait(900))},
			}},
		{id: "doorpics", cat: 2, help: "story", title: tx("A door with its own pictures", "Eine Tür mit eigenen Bildern"),
			sub: tx("It slides open instead of simply vanishing", "Sie fährt auf, statt einfach zu verschwinden"),
			base: func(de bool) *game.Project {
				p := howLevel(de, "door", "chest")
				act(p, howChest, game.Action{Kind: game.ActStory, N: 1})
				for _, c := range howDoor {
					p.Map.Set(c[0], c[1], howGrass)
				}
				p.Map.SetTileSize(2, 2)
				return p
			},
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Blocks", "mp.BlockEd", "mp.Set"},
					text: tx("Make a block for the door (here 2 × 2, it is stamped twice) in the map editor (F9): “New block”, choose the character of the closed door and paint it into the block.",
						"Mache im Map-Editor (F9) einen Block für die Tür (hier 2 × 2, er wird zweimal gestempelt): „Neuer Block“, das Zeichen der geschlossenen Tür wählen und in den Block malen."),
					ops:   script(tap("mp_bnew"), chr(howWood), click1(), blockCells(0, 0, 1, 2, 3), wait(400)),
					check: func(p *game.Project) bool { return len(p.Map.Tiles) == 1 && p.Map.Tiles[0][3] == howWood }},
				{edit: edMap, open: []string{"mp.BlockEd", "mp.Set"},
					text: tx("Give it more pictures, here 3. Each new one begins as a copy; the right button empties cells. Picture 1 stays the closed door, the last one becomes the open door (empty), the ones between are the movement. Then tick “This block is a door”.",
						"Gib ihm mehr Bilder, hier 3. Jedes neue beginnt als Kopie, die rechte Taste leert Zellen. Bild 1 bleibt die geschlossene Tür, das letzte wird die offene Tür (leer), die dazwischen sind die Bewegung. Dann der Haken bei „Dieser Block ist eine Tür“."),
					ops: script(tapN("mp_bph+", 2), tap("mp_bp1"), blockCells(1, 1, 3),
						tap("mp_bp2"), blockCells(1, 0, 1, 2, 3), wait(300), tap("mp_bdoor"), wait(900)),
					check: func(p *game.Project) bool {
						t := p.Map
						return t.Info(0).Door && t.Phases(0) == 3 && t.Phase(0, 1).Cells[1] == howGrass && t.Phase(0, 1).Cells[2] == howWood && t.Phase(0, 2).Cells[2] == howGrass
					}},
				{edit: edMap, open: []string{"mp.Blocks"},
					text:  tx("Stamp the block where the door belongs (key 2).", "Stemple den Block dorthin, wo die Tür hingehört (Taste 2)."),
					begin: func(g *App) { g.mp.snap = false },
					ops:   script(tap("mp_blk0"), tap("mp_t"+itoa(mapBlock)), tapCell(24, 8), wait(300), tapCell(24, 10), wait(700)),
					check: func(p *game.Project) bool { return p.Map.At(24, 11) == howWood }},
				{open: howAct,
					text: tx("Back in the game editor: the action “Door” on it as always – one click fills the whole block. The same works with “Gate” and “Locked door”. Without any action such a door opens and closes by itself again and again.",
						"Zurück im Game Editor: die Aktion „Tür“ darauf wie immer – ein Klick füllt den ganzen Block. Das Gleiche geht mit „Tor“ und „Verschlossene Tür“. Ganz ohne Aktion geht so eine Tür immer wieder von selbst auf und zu."),
					ops:   script(tap(kindBtn(game.ActDoor)), tapCell(24, 9), wait(300), tapCell(24, 11), wait(700), show("F5", "F5"), play("V13 G12 .20 V9 G35 .20")),
					check: func(p *game.Project) bool { return allKind(p, game.ActDoor, howDoor...) }},
			}},
		{id: "key", cat: 2, help: "keyitems", title: tx("Key and locked door", "Schlüssel und verschlossene Tür"),
			sub:  tx("Red, blue and yellow keys", "Rote, blaue und gelbe Schlüssel"),
			base: room("door", "key"),
			steps: []howStep{
				{open: howAct,
					text: tx("Choose the action “Key”, then its colour, and click on the picture of the key on the map.",
						"Wähle die Aktion „Schlüssel“, dann seine Farbe, und klicke auf der Karte auf das Bild des Schlüssels."),
					ops: script(tap(kindBtn(game.ActKey)), tap("ge_key1"), tapCell(12, 9), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActKey, [2]int{12, 9}) && p.ActionAt(12, 9).N == 1
					}},
				{open: howAct,
					text: tx("The door gets the action “Locked door” with the same colour, on all its cells.",
						"Die Tür bekommt die Aktion „Verschlossene Tür“ mit derselben Farbe, auf allen ihren Zellen."),
					ops:   script(tap(kindBtn(game.ActLock)), tap("ge_key1"), drag(howDoor...), wait(500)),
					check: func(p *game.Project) bool { return allKind(p, game.ActLock, howDoor...) }},
				{text: tx("In the game: collect the key, walk against the door – it opens and the key is used up. Each door needs a key of its own.",
					"Im Spiel: Schlüssel einsammeln, gegen die Tür laufen – sie geht auf, und der Schlüssel ist verbraucht. Jede Tür braucht einen eigenen Schlüssel."),
					ops: script(show("F5", "F5"), play("G35 .20"))},
			}},
		{id: "switch", cat: 2, help: "keyitems", title: tx("Switch and gate", "Schalter und Tor"),
			sub:  tx("A switch opens gates, also in other rooms", "Ein Schalter öffnet Tore, auch in anderen Räumen"),
			base: room("door", "switch"),
			steps: []howStep{
				{open: howAct,
					text: tx("Action “Switch” with a number on the picture of the switch. It works as soon as the player walks onto it.",
						"Aktion „Schalter“ mit einer Nummer auf das Bild des Schalters. Er wirkt, sobald die Figur darüberläuft."),
					ops: script(tap(kindBtn(game.ActSwitch)), tapCell(13, 9), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActSwitch, [2]int{13, 9})
					}},
				{open: howAct,
					text: tx("Action “Gate” with the same number on all cells of the door. One switch can open many gates, in any room.",
						"Aktion „Tor“ mit derselben Nummer auf alle Zellen der Tür. Ein Schalter kann viele Tore öffnen, in jedem Raum."),
					ops:   script(tap(kindBtn(game.ActGate)), drag(howDoor...), wait(500)),
					check: func(p *game.Project) bool { return allKind(p, game.ActGate, howDoor...) }},
				{text: tx("In the game: over the switch, and the gate is open.", "Im Spiel: über den Schalter, und das Tor ist offen."),
					ops: script(show("F5", "F5"), play("G35 .20"))},
			}},
		{id: "items", cat: 2, help: "pickups", sections: []string{"ge.Pick"}, title: tx("Things to collect", "Dinge zum Einsammeln"),
			sub:  tx("Energy and lives", "Energie und Leben"),
			base: room("diamond", "heart"),
			steps: []howStep{
				{open: howAct,
					text: tx("A picture on the map, an action over it: “Extra energy” on the diamond, “Extra life” on the heart.",
						"Ein Bild auf der Karte, eine Aktion darüber: „Extra-Energie“ auf die Raute, „Extra-Leben“ auf das Herz."),
					ops: script(tap(kindBtn(game.ActEnergy)), tapCell(12, 9), tap(kindBtn(game.ActLife)), tapCell(17, 9), wait(400)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActEnergy, [2]int{12, 9}) && allKind(p, game.ActLife, [2]int{17, 9})
					}},
				{open: []string{"ge.Pick"},
					text: tx("What remains of a collected thing is set under “Pickups and doors”: usually the empty character, but it can also be an empty plate or an open chest. The number of points of energy is under “Game”.",
						"Was von einem eingesammelten Ding übrig bleibt, steht unter „Pickups und Türen“: meist das leere Zeichen, es kann aber auch ein leerer Teller oder eine offene Truhe sein. Wie viel Energie es gibt, steht unter „Spiel“."),
					ops: script(tap("ge_pick0"), wait(400), to("ge_pickchars"), wait(900), show("F5", "F5"), play("R80 .20"))},
			}},
		{id: "check", cat: 2, help: "keyitems", title: tx("Save points", "Speicherpunkte"),
			sub: tx("After losing a life the player starts here again", "Nach einem verlorenen Leben geht es hier weiter"),
			base: func(de bool) *game.Project {
				p := howLevel(de, "flag", "pool")
				act(p, howPool, game.Action{Kind: game.ActDeath})
				return p
			},
			steps: []howStep{
				{open: howAct,
					text: tx("Put the action “Save point” on a picture on the way, here the flag. Whoever walks over it and loses a life later starts here again and not at the beginning.",
						"Setze die Aktion „Speicherpunkt“ auf ein Bild am Weg, hier die Fahne. Wer darüberläuft und später ein Leben verliert, beginnt wieder hier und nicht ganz am Anfang."),
					ops:   script(tap(kindBtn(game.ActCheck)), tapCell(22, 9), wait(500), show("F5", "F5"), play("G25 V15 G19 .150")),
					check: func(p *game.Project) bool { return allKind(p, game.ActCheck, [2]int{22, 9}) }},
			}},
		{id: "dialog", cat: 3, help: "story", sections: []string{"ge.Story"}, title: tx("Text boxes: a dialog", "Textboxen: einen Dialog anlegen"),
			sub:  tx("Place a story point and write its text", "Einen Story-Punkt setzen und seinen Text schreiben"),
			base: room("sign"),
			steps: []howStep{
				{open: howAct,
					text: tx("A text box belongs to a story point. Choose the action “Story point”, number 1, and paint it where the text should appear: when the player walks over it. Here it is the sign.",
						"Eine Textbox gehört zu einem Story-Punkt. Wähle die Aktion „Story-Punkt“, Nummer 1, und male sie dorthin, wo der Text kommen soll: wenn die Figur darüberläuft. Hier ist es das Schild."),
					ops:   script(tap(kindBtn(game.ActStory)), drag(box(14, 8, 15, 9)...), wait(500)),
					check: func(p *game.Project) bool { return allKind(p, game.ActStory, howSign...) }},
				{open: []string{"ge.Story"},
					text: tx("On the right under “Story and dialogs” choose the same number and type the text. Long texts are split into pages by themselves; “//” begins a new page where you want it. The C64 shows capital letters.",
						"Rechts unter „Story und Dialoge“ wählst du dieselbe Nummer und tippst den Text. Lange Texte werden von selbst auf Seiten verteilt; „//“ beginnt eine neue Seite, wo du es willst. Der C64 zeigt Großbuchstaben."),
					ops:   script(to("ge_storyn"), wait(400), tap("ge_story"), typed("WELCOME TO THE FOREST. // THE RUINS ARE IN THE EAST.", "WILLKOMMEN IM WALD. // DIE RUINEN LIEGEN IM OSTEN."), wait(700)),
					check: func(p *game.Project) bool { return p.Story[0] != "" }},
				{text: tx("In the game the box appears at this place. Fire shows the next page and closes it. Coming back later shows it again, like reading a sign. The next text gets story point 2, and so on: the points follow each other, so your story keeps its order.",
					"Im Spiel erscheint die Box an dieser Stelle. Feuer zeigt die nächste Seite und schließt sie. Wer später wiederkommt, kann es noch einmal lesen. Der nächste Text bekommt Story-Punkt 2 und so weiter: Die Punkte folgen aufeinander, so behält deine Geschichte ihre Reihenfolge."),
					ops: script(show("F5", "F5"), play("R42 .150 F4 .130 F4 .20 R50"))},
			}},
		{id: "dlgbox", cat: 3, help: "story", sections: []string{"ge.Dialog"}, title: tx("Design the text boxes", "Die Textboxen gestalten"),
			sub: tx("Place, size, frame, colours", "Position, Größe, Rahmen, Farben"),
			base: func(de bool) *game.Project {
				p := howLevel(de, "sign")
				act(p, howSign, game.Action{Kind: game.ActStory, N: 1})
				p.Story[0] = de2(de, "WELCOME TO THE FOREST.", "WILLKOMMEN IM WALD.")
				return p
			},
			steps: []howStep{
				{open: []string{"ge.Dialog"},
					text: tx("Under “Dialogs: place and frame” you decide how all text boxes look. First the place: in the middle, above, below, in a corner or free. Then width and height. The small picture shows it at once.",
						"Unter „Dialoge: Position und Rahmen“ bestimmst du, wie alle Textboxen aussehen. Zuerst die Position: in der Mitte, oben, unten, in einer Ecke oder frei. Dann Breite und Höhe. Das kleine Bild zeigt es sofort."),
					ops:   script(tap("ge_dlgp1"), wait(500), tap("ge_dlgp2"), wait(500), tapN("ge_dlgw-", 6), wait(700), to("ge_dlgprev"), wait(800)),
					check: func(p *game.Project) bool { return p.Dialog.Pos == 2 }},
				{open: []string{"ge.Dialog"},
					text: tx("Then the frame: eight kinds, with the colours of frame and text. “Show it large on the screen” puts the box over the screen view.",
						"Dann der Rahmen: acht Arten, dazu die Farben von Rahmen und Text. „Groß auf dem Bildschirm zeigen“ legt die Box über die Bildschirm-Ansicht."),
					ops:   script(tap("ge_dlgf3"), wait(500), tap("ge_dlgf1"), wait(400), tap("ge_dlgfc7"), wait(400), tap("ge_dlgtc1"), wait(400), tap("ge_dlgshow"), wait(300), wide(), wait(500)),
					check: func(p *game.Project) bool { return p.Dialog.Frame == 1 }},
				{edit: edDlg,
					text: tx("You can also paint the frame yourself: “Paint the frame in the PETSCII editor” opens the box. Choose a character and a colour and draw. Only the box can be painted; the text area inside stays free for the text.",
						"Du kannst den Rahmen auch selbst malen: „Rahmen im PETSCII-Editor malen“ öffnet die Box. Wähle ein Zeichen und eine Farbe und zeichne. Nur die Box lässt sich bemalen, das Textfeld darin bleibt für den Text frei."),
					ops:   script(at("pt_chars", 1, 5, 16, 16), click1(), tap("pt_col7"), dlgRow(false), dlgRow(true), wait(600), tap("edclose"), wait(500), show("F5", "F5"), play("R42 .130 F4 .30")),
					check: func(p *game.Project) bool { return p.Dialog.Frame == game.FrameOwn }},
			}},
		{id: "question", cat: 3, help: "story", title: tx("Ask a question: YES or NO", "Eine Frage stellen: YES oder NO"),
			sub: tx("The player decides whether the story goes on", "Der Spieler entscheidet, ob die Geschichte weitergeht"),
			base: func(de bool) *game.Project {
				p := howLevel(de, "door", "sign")
				act(p, howSign, game.Action{Kind: game.ActStory, N: 1})
				act(p, howDoor, game.Action{Kind: game.ActDoor, N: 1})
				return p
			},
			steps: []howStep{
				{open: []string{"ge.Story"},
					text: tx("Begin the last page of a dialog with a question mark. The game then offers YES and NO. Here the door behind it opens from story point 1.",
						"Beginne die letzte Seite eines Dialogs mit einem Fragezeichen. Das Spiel bietet dann YES und NO an. Hier öffnet sich dahinter die Tür ab Story-Punkt 1."),
					ops:   script(tap("ge_story"), typed("THE DOOR IS LOCKED. // ?SHALL I OPEN IT", "DIE TUER IST ZU. // ?SOLL ICH SIE OEFFNEN"), wait(700)),
					check: func(p *game.Project) bool { return p.Story[0] != "" }},
				{text: tx("Joystick left and right choose, fire answers. Only YES counts the story point as reached and opens the door. After NO the player can come back and answer again.",
					"Joystick links und rechts wählen, Feuer antwortet. Nur YES zählt den Story-Punkt als erreicht und öffnet die Tür. Nach NO kann die Figur wiederkommen und neu antworten."),
					ops: script(show("F5", "F5"), play("R42 .90 F4 .100 R4 .30 L4 .30 F4 .20 G35"))},
			}},
		{id: "talk", cat: 3, help: "enemies", title: tx("Someone to talk to", "Jemand zum Reden"),
			sub:  tx("A figure that stands there and tells the player something", "Eine Figur, die dasteht und dem Spieler etwas erzählt"),
			base: room(),
			steps: []howStep{
				{open: howAct,
					text: tx("A figure with a dialog is an “enemy” that does nothing: choose the type with its pictures and the behaviour “Story (dialog)”, then the story point.",
						"Eine Figur mit Dialog ist ein „Gegner“, der nichts tut: Wähle den Typ mit seinen Bildern und das Verhalten „Story (Dialog)“, dann den Story-Punkt."),
					ops: script(tap(kindBtn(game.ActEnemy)), tapN("ge_p_Enemy type+", 4), tap("ge_ai"+itoa(game.AIStory)), to("ge_p_Story point"), wait(400), tapCell(17, 9), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActEnemy, [2]int{17, 9}) && p.ActionAt(17, 9).AI == game.AIStory
					}},
				{open: []string{"ge.Story"},
					text:  tx("Its text is the dialog of this story point. Touching the figure brings it.", "Ihr Text ist der Dialog dieses Story-Punkts. Wer die Figur berührt, bekommt ihn."),
					ops:   script(tap("ge_story"), typed("GOOD THAT YOU ARE HERE! TAKE CARE.", "GUT, DASS DU DA BIST! PASS AUF DICH AUF."), wait(500), show("F5", "F5"), play("R60 .130 F4 .30")),
					check: func(p *game.Project) bool { return p.Story[0] != "" }},
			}},
		{id: "hero", cat: 4, help: "sprites", sections: []string{"ge.Figures"}, title: tx("Give the player his pictures", "Der Spielfigur ihre Bilder geben"),
			sub: tx("Sprites for 8 directions and standing", "Sprites für 8 Richtungen und Stillstand"),
			base: func(de bool) *game.Project {
				p := howLevel(de)
				for d := range p.Player.Frames {
					p.Player.Frames[d] = game.Frames{-1, -1, -1}
				}
				return p
			},
			steps: []howStep{
				{open: []string{"ge.Figures"},
					text: tx("Under “Player, enemies, shots” every direction has 3 places for its pictures. Click a sprite, then the place – or the other way round. The pictures are played 1 2 3 2. Right click empties a place.",
						"Unter „Spieler, Gegner, Schüsse“ hat jede Richtung 3 Plätze für ihre Bilder. Klicke ein Sprite an, dann den Platz – oder umgekehrt. Gespielt werden die Bilder 1 2 3 2. Rechtsklick leert einen Platz."),
					begin: func(g *App) { g.ge.figure = 0 },
					ops:   script(sprite(0), click1(), tap("ge_sl0_0"), sprite(1), click1(), tap("ge_sl0_1"), wait(900)),
					check: func(p *game.Project) bool { return p.Player.Frames[0][0] == 0 && p.Player.Frames[0][1] == 1 }},
				{open: []string{"ge.Figures"},
					text: tx("Empty directions take the pictures of another one: so a figure works with only one row filled. “Left directions: mirror the right ones” saves half of the sprites. Below is the speed.",
						"Leere Richtungen nehmen die Bilder einer anderen: So läuft eine Figur schon mit einer gefüllten Zeile. „Linke Richtungen: die rechten spiegeln“ spart die Hälfte der Sprites. Darunter steht das Tempo."),
					begin: func(g *App) { g.ge.figure = 0 },
					ops:   script(to("ge_mirror"), wait(600), to("ge_fspd"), wait(600), show("F5", "F5"), play("R40 D20 L30 U20 F4 .10 RF6 .10 DF6 .20"))},
			}},
		{id: "enemy", cat: 4, help: "enemies", title: tx("Place enemies", "Gegner setzen"),
			sub:  tx("Behaviour, speed, hits and points", "Verhalten, Tempo, Treffer und Punkte"),
			base: room(),
			steps: []howStep{
				{open: howAct,
					text: tx("Choose the action “Enemy”, then one of the five types and its behaviour: chase the player, walk at random, wait, flee, patrol. Click on the map where he starts. Up to 6 fit into a room.",
						"Wähle die Aktion „Gegner“, dann einen der fünf Typen und sein Verhalten: verfolgen, zufällig laufen, warten, fliehen, patrouillieren. Klicke auf der Karte, wo er beginnt. Bis zu 6 passen in einen Raum."),
					ops:   script(tap(kindBtn(game.ActEnemy)), tap("ge_ai"+itoa(game.AIChase)), tapCell(28, 6), wait(300), tapN("ge_p_Enemy type+", 1), tap("ge_ai"+itoa(game.AIPatrolV)), tapCell(20, 14), wait(400)),
					check: func(p *game.Project) bool { return allKind(p, game.ActEnemy, [2]int{28, 6}, [2]int{20, 14}) }},
				{open: []string{"ge.Figures"},
					text: tx("What a type can do is set on the right for all of its kind: hits needed, damage, points, speed. On the map a single enemy can also have a speed of its own.",
						"Was ein Typ kann, stellst du rechts für alle seiner Art ein: nötige Treffer, Schaden, Punkte, Tempo. Auf der Karte kann ein einzelner Gegner auch ein eigenes Tempo haben."),
					ops:   script(tap("ge_fig1"), tapN("ge_fhits+", 1), wait(300), tapN("ge_fdmg+", 2), wait(500)),
					check: func(p *game.Project) bool { return p.Enemies[0].Hits == howLevel(false).Enemies[0].Hits+1 }},
				{text: tx("F5: the slime chases the player, the ghost patrols up and down.",
					"F5: Der Schleim verfolgt die Figur, der Geist patrouilliert auf und ab."),
					ops: script(show("F5", "F5"), play("R10 .60 F4 .10 F4 .10 F4 .10 F4 .10 U20 .40"))},
			}},
		{id: "boss", cat: 4, help: "enemies", title: tx("Shooting enemies and a boss", "Schießende Gegner und ein Boss"),
			sub:  tx("Patterns of shots, many hits", "Schussmuster, viele Treffer"),
			base: room(),
			steps: []howStep{
				{open: []string{"ge.Figures"},
					text: tx("Tick “Shoots at the player” for a type and click the button below it for the pattern: at the player, a spread of three, a cross. “Boss” makes him twice as fast with half of his hits left. Give him many hits.",
						"Setze bei einem Typ den Haken „Schießt auf den Spieler“ und klicke den Knopf darunter für das Muster an: auf den Spieler, ein Fächer aus drei, ein Kreuz. „Boss“ macht ihn ab der Hälfte seiner Treffer doppelt so schnell. Gib ihm viele Treffer."),
					begin: func(g *App) { g.ge.figure = 4 },
					ops:   script(tap("ge_fshoot"), wait(300), tapN("ge_fpat", 1), wait(300), tap("ge_fboss"), tapN("ge_fhits+", 5), wait(500)),
					check: func(p *game.Project) bool {
						e := p.Enemies[3]
						return e.Boss && e.Shoots && e.Shots == game.ShotSpread && e.Hits == 6
					}},
				{open: howAct,
					text: tx("Then place him on the map: action “Enemy”, type 4, a behaviour. For the HUD there is a field for the energy of the boss.",
						"Dann setze ihn auf die Karte: Aktion „Gegner“, Typ 4, ein Verhalten. Fürs HUD gibt es ein Feld für die Energie des Bosses."),
					ops:   script(tap(kindBtn(game.ActEnemy)), tapN("ge_p_Enemy type+", 3), tap("ge_ai"+itoa(game.AIPatrolV)), tapCell(26, 9), wait(400), show("F5", "F5"), play("R20 F4 .8 F4 .8 F4 .8 F4 .8 F4 .8 D20 .30")),
					check: func(p *game.Project) bool { a := p.ActionAt(26, 9); return a != nil && a.Enemy == 3 }},
			}},
		{id: "sprite", cat: 4, help: "spritesed", sections: []string{"spr.Edit", "ge.Sprites"}, title: tx("Draw a sprite", "Ein Sprite zeichnen"),
			sub:  tx("Colours, tools, mirror – the sprite editor (F6)", "Farben, Werkzeuge, Spiegeln – der Sprite-Editor (F6)"),
			base: room(),
			steps: []howStep{
				{edit: edSpr, open: []string{"spr.Sprites", "spr.Colors"},
					text: tx("F6 opens the sprite editor. “Add” makes a new sprite. Choose one of the colours and draw with the left button; the right button erases. A multicolour sprite has three colours and wide pixels, a hires sprite one colour and fine ones.",
						"F6 öffnet den Sprite-Editor. „Hinzufügen“ macht ein neues Sprite. Wähle eine der Farben und zeichne mit der linken Taste, die rechte radiert. Ein Multicolor-Sprite hat drei Farben und breite Pixel, ein Hires-Sprite eine Farbe und feine."),
					ops: script(tap("sp_add"), wait(300), tap("sp_slot1"), tap("sp_t3"), drag([2]int{8, 6}, [2]int{12, 10}, [2]int{15, 14}), wait(300),
						tap("sp_slot2"), tap("sp_t0"), drag([2]int{8, 8}, [2]int{10, 8}, [2]int{12, 8}, [2]int{14, 8}), wait(300), tap("sp_slot3"), drag([2]int{8, 15}, [2]int{8, 16}), drag([2]int{14, 15}, [2]int{14, 16}), wait(300), wideFor(1500)),
					check: func(p *game.Project) bool { return len(p.Sprites) == 17 && p.Sprites[1].Data != c64.Sprite{}.Data }},
				{edit: edSpr, open: []string{"spr.Edit", "spr.Sprites"},
					text: tx("For the next picture of a movement: “Duplicate”, then change only what moves. “Mirror”, “Shift” and the overlay (O) help: it shows the picture before it faintly behind.",
						"Für das nächste Bild einer Bewegung: „Duplizieren“, dann nur ändern, was sich bewegt. Spiegeln, Verschieben und die Überlagerung (O) helfen: Sie zeigt blass dahinter das Bild davor."),
					begin: func(g *App) { g.spr.cur = 1 },
					ops:   script(tap("sp_dup"), wait(300), tap("sp_ov"), tapN("sp_su", 2), wait(300), wideFor(1500)),
					check: func(p *game.Project) bool { return len(p.Sprites) == 18 }},
			}},
		{id: "anitest", cat: 4, help: "spritesed", sections: []string{"spr.Test", "spr.Anim"}, title: tx("Test movements and large figures", "Bewegungen und große Figuren testen"),
			sub:  tx("See 1 × 2, 2 × 1 and 2 × 2 sprites move in the editor", "1 × 2, 2 × 1 und 2 × 2 Sprites im Editor in Bewegung sehen"),
			base: room(),
			steps: []howStep{
				{edit: edSpr, open: []string{"spr.Test"},
					text: tx("In the sprite editor (F6) “Big figures in motion” shows figures as they move. Go on with ▸ to the player or an enemy type and press “Play”.",
						"Im Sprite-Editor (F6) zeigt „Große Figuren animiert testen“ Figuren in Bewegung. Blättere mit ▸ zum Spieler oder zu einem Gegnertyp und drücke „Abspielen“."),
					ops: script(tapN("sp_tfr", 1), wait(300), tap("sp_tplay"), wait(1500), tapN("sp_tfr", 1), wait(1500))},
				{edit: edSpr, open: []string{"spr.Test"},
					text: tx("“Sprites from the list” tests pictures made of several sprites: size, first sprite, number of pictures. “Show it large in the middle” puts them in the drawing area.",
						"„Sprites aus der Liste“ testet Bilder aus mehreren Sprites: Größe, erstes Sprite, Zahl der Bilder. „Groß in der Mitte zeigen“ legt sie in die Zeichenfläche."),
					ops: script(tap("sp_ts1"), wait(300), tapN("sp_tf+", 2), tap("sp_tplay"), wait(500), tap("sp_tbig"), wait(300), wideFor(2000))},
			}},
		{id: "hud", cat: 5, help: "hud", sections: []string{"ge.HUDFields", "ge.HUDPos", "ge.HUDChars"}, title: tx("Build the display (HUD)", "Die Anzeige bauen (HUD)"),
			sub: tx("Energy bar, score, lives and your own frame", "Energiebalken, Punkte, Leben und eigener Rahmen"),
			base: func(de bool) *game.Project {
				p := howLevel(de)
				p.HUD.Fields = nil
				return p
			},
			steps: []howStep{
				{open: []string{"ge.HUDFields"},
					text: tx("F3 shows the screen with the HUD. Choose a field on the left, its length, and click in the HUD where it belongs. The game fills the fields: energy, score, lives, keys, boss. The right button removes one.",
						"F3 zeigt den Bildschirm mit dem HUD. Wähle links ein Feld und seine Länge und klicke im HUD dorthin, wo es hingehört. Das Spiel füllt die Felder: Energie, Punkte, Leben, Schlüssel, Boss. Die rechte Taste entfernt eines."),
					begin: func(g *App) { g.ge.view = 1 },
					ops:   script(tap("ge_fk"+itoa(game.FieldEnergy)), tapCell(9, 21), wait(300), tap("ge_fk"+itoa(game.FieldScore)), tapCell(26, 21), wait(300), tap("ge_fk"+itoa(game.FieldHearts)), tapCell(9, 22), wait(500)),
					check: func(p *game.Project) bool { return len(p.HUD.Fields) == 3 }},
				{edit: edPet,
					text: tx("F8 opens the HUD in the PETSCII editor: choose a character and a colour and paint letters, lines and frames. Only the HUD can be painted, the room is shown dark.",
						"F8 öffnet das HUD im PETSCII-Editor: Wähle ein Zeichen und eine Farbe und male Buchstaben, Linien und Rahmen. Nur das HUD lässt sich bemalen, der Raum ist abgedunkelt zu sehen."),
					ops:   script(tap("pt_t"+itoa(petText)), tap("pt_col7"), tapCell(16, 23), typed("LEVEL 1", "LEVEL 1"), wait(400), tap("pt_t"+itoa(petDraw)), at("pt_chars", 0, 4, 16, 16), click1(), drag(box(1, 20, 38, 20)...), wait(500)),
					check: func(p *game.Project) bool { return p.HUD.Chars[3*40+16] == 12 }},
				{text: tx("And so it looks in the game.", "Und so sieht es im Spiel aus."),
					ops: script(wide(), show("F5", "F5"), play("R40 .60"))},
			}},
		{id: "font", cat: 5, help: "fonts", sections: []string{"mp.Char"}, title: tx("Change the letters", "Die Schrift ändern"),
			sub:  tx("Characters @ to ?: the font of HUD, dialogs and title", "Zeichen @ bis ?: die Schrift von HUD, Dialogen und Titel"),
			base: room(),
			steps: []howStep{
				{edit: edMap, open: []string{"mp.Set", "mp.Char"},
					text: tx("The first 64 characters of the set, framed in yellow, are the letters of the game. Choose one in the map editor (F9) and change its pixels on the left – HUD, dialogs and title show it at once. Your graphics begin at character 64.",
						"Die ersten 64 Zeichen des Satzes, gelb umrandet, sind die Buchstaben des Spiels. Wähle im Map-Editor (F9) eines und ändere links seine Pixel – HUD, Dialoge und Titel zeigen es sofort. Deine Grafik beginnt bei Zeichen 64."),
					ops:   script(chr(5), click1(), to("mp_pix"), wait(300), at("mp_pix", 7, 1, 8, 8), click1(), at("mp_pix", 7, 2, 8, 8), click1(), at("mp_pix", 7, 3, 8, 8), click1(), wait(700)),
					check: func(p *game.Project) bool { return p.Map.Chars[5] != howLevel(false).Map.Chars[5] }},
				{edit: edMap, open: []string{"mp.Set"},
					text: tx("“Import font” in the menu File takes only these 64 characters from a character set file. “Restore the C64 font” brings the original letters back. The character editor (F7) has more tools: rotate, italic, test text.",
						"„Schrift importieren“ im Menü Datei nimmt nur diese 64 Zeichen aus einer Zeichensatz-Datei. „C64-Schrift wiederherstellen“ holt die Originale zurück. Der Zeichen-Editor (F7) hat mehr Werkzeuge: drehen, spiegeln, Testtext."),
					ops: script(tap("menu_File"), wait(1800), do(func(g *App) { g.menuOpen = -1 }), wait(400))},
			}},
		{id: "sound", cat: 5, help: "sounds", sections: []string{"ge.Sounds", "ge.Media"}, title: tx("Sounds, music, title picture", "Sounds, Musik, Titelbild"),
			sub:  tx("Choose sounds, make your own, load a .sid file", "Sounds wählen, eigene machen, eine .sid-Datei laden"),
			base: room(),
			steps: []howStep{
				{open: []string{"ge.Sounds"},
					text: tx("Every event has a sound: click its name for the next one, ▶ plays it. (The film is silent.)",
						"Jedes Ereignis hat einen Sound: Klicke seinen Namen für den nächsten an, ▶ spielt ihn. (Der Film ist stumm.)"),
					ops:   script(tapN("ge_snd0", 2), tap("ge_sndp0"), wait(600)),
					check: func(p *game.Project) bool { return p.Sounds[0] != howLevel(false).Sounds[0] }},
				{open: []string{"ge.Sounds"},
					text: tx("The sound generator makes new ones: choose a kind, roll the dice until you like one, choose the event and click “Use”.",
						"Der Sound-Generator macht neue: Wähle eine Art, würfle, bis dir einer gefällt, wähle das Ereignis und klicke auf „Verwenden“."),
					ops:   script(tap("ge_sgk1"), tapN("ge_sgen", 3), wait(300), tap("ge_sgev"), tap("ge_sguse"), wait(800)),
					check: func(p *game.Project) bool { return len(p.CustomSounds) == 1 }},
				{open: []string{"ge.Media"},
					text: tx("Under “Pictures and music” you load the pictures for title, game over and won – Koala, Art Studio or PNG – and the music as a .sid file. A SID file with several tunes can play another one in every room (F4).",
						"Unter „Bilder und Musik“ lädst du die Bilder für Titel, Game Over und Gewonnen – Koala, Art Studio oder PNG – und die Musik als .sid-Datei. Eine SID-Datei mit mehreren Stücken kann in jedem Raum ein anderes spielen (F4)."),
					ops: script(to("ge_pic0"), wait(700), to("ge_sid"), wait(900))},
			}},
		{id: "goal", cat: 5, help: "actions", title: tx("Exits, portals and the end of the game", "Ausgänge, Portale und Spielende"),
			sub:  tx("Win the game, or go on to another place", "Das Spiel gewinnen oder an anderer Stelle weitermachen"),
			base: room("portal"),
			steps: []howStep{
				{open: howAct,
					text: tx("The action “Goal” is an exit. “Leads to start 0” means: the game is won. With another number it leads to the start of this number, anywhere on the map – so you also make teleporters and doors into houses.",
						"Die Aktion „Ziel“ ist ein Ausgang. „Führt zu Start 0“ heißt: Das Spiel ist gewonnen. Mit einer anderen Nummer führt es zum Start dieser Nummer, irgendwo auf der Karte – so machst du auch Teleporter und Eingänge in Häuser."),
					ops: script(tap(kindBtn(game.ActGoal)), tapN("ge_p_Leads to start+", 2), drag(box(32, 8, 33, 9)...), wait(300), tap(kindBtn(game.ActStart)), to("ge_p_Number"), do(func(g *App) { g.ge.sx = 320 }), wait(300), tapCell(60, 13), wait(500)),
					check: func(p *game.Project) bool {
						return allKind(p, game.ActGoal, howPort...) && p.ActionAt(33, 9).Target == 2 && allKind(p, game.ActStart, [2]int{60, 13}) && p.ActionAt(60, 13).N == 2
					}},
				{text: tx("In the game: the portal leads into the next room.", "Im Spiel: Das Portal führt in den nächsten Raum."),
					ops: script(show("F5", "F5"), play("R130 .20 D20 .20"))},
			}},
		{id: "export", cat: 5, help: "files", title: tx("Export the finished game", "Das fertige Spiel exportieren"),
			sub:  tx("A .prg for the C64, VICE or an SD card", "Ein .prg für C64, VICE oder SD-Karte"),
			base: room("portal"),
			steps: []howStep{
				{open: []string{"ge.Game", "ge.Memory"},
					text: tx("Give the game its title, lives and energy under “Game”. “Memory” shows whether everything fits into the C64.",
						"Gib dem Spiel unter „Spiel“ seinen Titel, Leben und Energie. „Speicher“ zeigt, ob alles in den C64 passt."),
					ops:   script(tap("ge_title"), do(func(g *App) { g.ge.titleTF.Set("") }), typed("NIGHT WATCH", "NACHTWACHE"), wait(300), tapN("ge_lives+", 2), wait(700)),
					check: func(p *game.Project) bool { return p.Title != howLevel(false).Title && p.Lives == 5 }},
				{open: []string{"ge.Build"},
					text: tx("“Export .prg” checks the game first: doors without a story point, exits that lead nowhere, missing sprites. Then it saves a program that runs on a real C64 and in every emulator. “Export .asm” gives the source for ACME. Ctrl+S saves the game itself (.c64game) to go on later.",
						"„.prg exportieren“ prüft das Spiel zuerst: Türen ohne Story-Punkt, Ausgänge ins Nichts, fehlende Sprites. Dann speichert es ein Programm, das auf einem echten C64 und in jedem Emulator läuft. „.asm exportieren“ gibt den Quelltext für ACME. Strg+S speichert das Spiel selbst (.c64game) zum Weiterbauen."),
					ops: script(tap("ge_xprg"), wideFor(3000), do(func(g *App) { g.modal = nil }), to("ge_xasm"), wait(500), show("Ctrl + S", "Strg + S"), wait(600))},
			}}}
}

// blockCells: clicks into cells of a block of 2 × 2 in the block editor (btn 1: the right button).
func blockCells(btn int, cells ...int) []fop {
	var l []fop
	for _, c := range cells {
		l = append(l, at("mp_bedit", c%2, c/2, 2, 2), fop{kind: fClick, n: btn})
	}
	return l
}

// dlgRow: the top or bottom line of the dialog box in the PETSCII editor.
func dlgRow(bottom bool) fop {
	return fop{kind: fDrag, cellsOf: func(g *App) [][2]int {
		e := g.pet
		y := e.areaY
		if bottom {
			y += e.areaH - 1
		}
		return box(e.areaX, y, e.areaX+e.areaW-1, y)
	}}
}
