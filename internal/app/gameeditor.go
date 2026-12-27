package app

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"time"

	"c64topdowngm/internal/c64emu"
	"c64topdowngm/internal/charmap"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- The game editor (hires, top view) -------------------------------------------------------------

// tools of the game editor
const (
	geSelect = iota
	gePaint  // an action (geKind)
	geErase
	geEdges // open / close the edges of sections
	geHand
	geHUDChar  // HUD view: paint characters
	geHUDField // HUD view: place a field
	geToolCount
)

type gameEditor struct {
	scrX, scrY, scrZ int        // the screen view: place and size of the last frame
	sgKind           int        // sound generator: kind
	sgSound          game.Sound // the last sound made
	sgHave           bool
	sgEvent          int // the event "Use" puts it to
	sgRand           *rand.Rand
	open             bool
	p                *game.Project
	path             string
	dirty            bool
	undo, redo       []*game.Project
	view             int // 0 map, 1 screen with HUD
	tool             int
	kind             int         // action painted
	tpl              game.Action // its settings
	zoom             int
	sx, sy           int // view (map pixels)
	canvas           gfx.Rect
	hx, hy           int
	hover            bool
	selX, selY       int // selected cell (-1: none)
	dragging         bool
	dragX            int
	dragY            int
	dragSX           int
	dragSY           int
	petDialog        bool // the PETSCII editor has the box of the dialogs (else the HUD)
	showDlg          bool // the screen view shows a dialog
	stroke           bool
	section          int // section shown in the screen view
	// sprites and figures
	sprSel   int    // sprite chosen in the strip
	slotPend string // a figure place clicked before a sprite ("" none)
	slotPick bool   // … and a sprite has been clicked for it
	figure   int    // 0 player, 1..5 enemies, 6 shot, 7 enemy shot
	slotDir  int
	slotN    int
	storyN   int
	storyTF  *textField
	storyFor int
	titleTF  *textField
	nameTF   *textField
	nameFor  int
	hudChar  byte
	hudColor byte
	field    int
	fieldLen int
	report   string
	pickFor  int // replacement character being chosen (0 energy, 1 life, 2 door)
	// memory display: worked out again a moment after a change
	gen    int
	memGen int
	memAt  int64
	memRep *game.Report
	memErr string
	// linked editors (gamelink.go)
	linkSpr, linkFnt, linkPet bool
	linkMap                   bool
	liveFnt                   bool // changes of the linked character editor already taken over
	liveSpr, liveMap          bool // … of the sprite editor, of the map editor
	autosaved                 time.Time
	tests, exports            int // games tested and exported (for the tutorial)
}

func (a *App) openGameEditor() {
	a.menuOpen = -1
	if a.ge == nil {
		a.ge = &gameEditor{p: game.New(), zoom: 2, selX: -1, selY: -1, kind: game.ActWall, tool: gePaint,
			storyTF: &textField{maxLen: 600}, titleTF: &textField{maxLen: 36}, nameTF: &textField{maxLen: 20},
			storyFor: -1, nameFor: -1, hudChar: 0x66, hudColor: 12, fieldLen: 8, sprSel: -1}
		a.ge.tpl = game.Action{N: 1, Target: 0}
	}
	a.ge.open = true
	a.setStatus("C64 TopDown GM")
}

func (a *App) closeGameEditor() { a.later(a.cmdQuit) }

func (e *gameEditor) push() {
	e.gen++
	e.undo = append(e.undo, e.p.Clone())
	if len(e.undo) > 60 {
		e.undo = e.undo[1:]
	}
	e.redo = nil
	e.dirty = true
}

func (e *gameEditor) doUndo() {
	if n := len(e.undo); n > 0 {
		e.redo = append(e.redo, e.p)
		e.p = e.undo[n-1]
		e.undo = e.undo[:n-1]
		e.storyFor, e.nameFor = -1, -1
		e.gen++
	}
}

func (e *gameEditor) doRedo() {
	if n := len(e.redo); n > 0 {
		e.undo = append(e.undo, e.p)
		e.p = e.redo[n-1]
		e.redo = e.redo[:n-1]
		e.storyFor, e.nameFor = -1, -1
		e.gen++
	}
}

func (e *gameEditor) cellAt(mx, my int) (int, int) {
	z := e.zoom
	return floorDiv(mx-e.canvas.X+e.sx*z, 8*z), floorDiv(my-e.canvas.Y+e.sy*z, 8*z)
}

func (e *gameEditor) clampView() {
	z := e.zoom
	maxX := max(0, e.p.Map.W*8-e.canvas.W/z)
	maxY := max(0, e.p.Map.H*8-e.canvas.H/z)
	e.sx, e.sy = clampI(e.sx, 0, maxX), clampI(e.sy, 0, maxY)
}

// --- frame ---------------------------------------------------------------------------------------

func (a *App) gameFrame() {
	e := a.ge
	a.edBegin(a.gameKeys)
	if !e.open {
		return
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	e.canvas = L.area.Inset(6)
	a.gameMemUpdate()
	if e.view == 0 {
		e.clampView()
		a.gameCanvasInput()
		a.gameDrawMap()
	} else {
		a.gameScreenView()
	}
	a.edPanel("ge.left", L.left, true, a.gameLeft)
	a.edPanel("ge.right", L.right, false, a.gameRight)
	a.edTools(L.tools, a.gameToolBtns(), nil)
	left := T("Click paints the action, right click erases; Ctrl+wheel zooms")
	if e.view == 1 {
		left = T("HUD: paint characters or place fields; the play field shows a section of the map")
	}
	if a.status != "" && a.now-a.statusTime < 5000 {
		left = a.status
	}
	mid := ""
	if e.view == 0 && e.hover {
		sx, sy := e.p.SectionOf(e.hx, e.hy)
		mid = fmt.Sprintf(T("X %d  Y %d  ·  section %d/%d"), e.hx, e.hy, sx, sy)
		if ac := e.p.ActionAt(e.hx, e.hy); ac != nil {
			mid += "  ·  " + gameActionLabel(ac)
		}
	}
	nsx, nsy := e.p.Sections()
	fw, fh := game.FieldSize(e.p.HUD.Pos)
	right := fmt.Sprintf(T("%d × %d characters · %d × %d sections of %d × %d · zoom %d×"), e.p.Map.W, e.p.Map.H, nsx, nsy, fw, fh, e.zoom)
	a.edStatus(L.status, left, mid, right)
	a.edMenus("C64 TopDown GM "+AppVersion, "start", a.gameMenus(), "", nil)
	a.edEnd()
}

func (a *App) gameToolBtns() []toolBtn {
	e := a.ge
	set := func(t int) func() { return func() { e.tool = t } }
	is := func(t int) func() bool { return func() bool { return e.tool == t } }
	b := []toolBtn{
		edToolBtn("ge_view0", "grid", "Map and actions (F2)", func() bool { return e.view == 0 }, func() { e.view = 0 }),
		edToolBtn("ge_view1", "text", "Screen with HUD (F3)", func() bool { return e.view == 1 }, func() { e.view = 1 }),
		{},
	}
	if e.view == 0 {
		b = append(b,
			edToolBtn("ge_sel", "select", "Select a cell and change its action (1)", is(geSelect), set(geSelect)),
			edToolBtn("ge_paint", "draw", "Paint the action chosen on the left (2)", is(gePaint), set(gePaint)),
			edToolBtn("ge_erase", "eraser", "Erase actions (3)", is(geErase), set(geErase)),
			edToolBtn("ge_edges", "rect", "Close or open the edges of sections: click near an edge (4)", is(geEdges), set(geEdges)),
			edToolBtn("ge_hand", "hand", "Move the view (also middle button or Space) (5)", is(geHand), set(geHand)))
	} else {
		b = append(b,
			edToolBtn("ge_hchar", "draw", "Paint HUD characters (right button: pick)", is(geHUDChar), set(geHUDChar)),
			edToolBtn("ge_hfield", "text", "Place the field chosen on the left (right button removes)", is(geHUDField), set(geHUDField)))
	}
	b = append(b, toolBtn{},
		edToolBtn("ge_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("ge_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
		toolBtn{},
		edToolBtn("ge_spred", "dots", "Sprite editor: sprites of the game (F6)", nil, func() { a.later(a.gameEditSprites) }),
		edToolBtn("ge_chred", "cellswap", "Character editor: characters of the map (F7)", nil, func() { a.later(a.gameEditChars) }),
		edToolBtn("ge_peted", "charonly", "PETSCII editor: HUD of the game (F8)", nil, func() { a.later(a.gameEditHUD) }),
		edToolBtn("ge_maped", "stamp", "Map editor: the map of the game (F9)", nil, func() { a.later(a.gameEditMap) }),
		edToolBtn("ge_rooms", "grid", "Room overview (F4)", nil, func() { a.later(a.openRooms) }),
		toolBtn{},
		edToolBtn("ge_play", "play", "Test the game in the C64 (F5)", nil, func() { a.later(a.gameTest) }),
		edToolBtn("ge_help", "help", "Help (F1)", nil, func() { a.openHelp("start") }))
	return b
}

func (a *App) gameMenus() []*Menu {
	e := a.ge
	return []*Menu{
		{Title: "File", Items: append(append([]MenuItem{
			item("New game", "", func() { a.later(a.gameNew) }),
			item("Open game …", "Ctrl+O", func() { a.later(a.gameOpen) }),
			{Label: "Open the automatic backup", Action: func() { a.later(a.gameOpenAutosave) }, Enabled: hasAutosave},
			item("Open the example game", "", func() {
				a.later(func() {
					if a.gameAskSave() {
						e.push()
						e.p, e.path, e.dirty, e.selX = game.Example(), "", false, -1
						e.storyFor, e.nameFor = -1, -1
					}
				})
			}),
			sep()}, a.recentItems()...), []MenuItem{
			item("Save", "Ctrl+S", func() { a.later(func() { a.gameSave(false) }) }),
			item("Save as …", "", func() { a.later(func() { a.gameSave(true) }) }),
			sep(),
			item("Load map (CharPad .ctm) …", "", func() { a.later(a.gameLoadCTM) }),
			item("Load sprites …", "", func() { a.later(func() { a.gameLoadSprites(false) }) }),
			item("Add sprites …", "", func() { a.later(func() { a.gameLoadSprites(true) }) }),
			sep(),
			item("Export the game (.prg) …", "", func() { a.later(func() { a.gameExport("prg") }) }),
			item("Export the ACME source (.asm) …", "", func() { a.later(func() { a.gameExport("asm") }) }),
			sep(),
			item(gameCloseLabel(), "", func() { a.later(a.closeGameEditor) }),
		}...)},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("Remove all actions", "", func() { e.push(); e.p.Actions = nil }),
		}},
		{Title: "View", Items: []MenuItem{
			check("Map and actions", "F2", func() bool { return e.view == 0 }, func() { e.view = 0 }),
			check("Screen with HUD", "F3", func() bool { return e.view == 1 }, func() { e.view = 1 }),
			sep(),
			item("Room overview …", "F4", func() { a.later(a.openRooms) }),
			sep(),
			item("Zoom in", "+", func() { e.zoom = min(8, e.zoom+1) }),
			item("Zoom out", "−", func() { e.zoom = max(1, e.zoom-1) }),
			sep(),
			item("Test the game", "F5", func() { a.later(a.gameTest) }),
			item("Check the game …", "Shift+F7", func() { a.later(func() { a.gameCheck("") }) }),
			item("Test from this room", "Shift+F5", func() { a.later(func() { a.gameTestFrom(-1) }) }),
			check("Test without damage", "", func() bool { return a.set.TestGod }, func() { a.set.TestGod = !a.set.TestGod; a.saveSettings() }),
			check("Show walls and deadly cells in the test", "W", func() bool { return a.set.TestWalls }, func() { a.set.TestWalls = !a.set.TestWalls; a.saveSettings() }),
		}},
		{Title: "Tools", Items: []MenuItem{
			item("Sprite editor: sprites of the game …", "F6", func() { a.later(a.gameEditSprites) }),
			item("Character editor: characters of the map …", "F7", func() { a.later(a.gameEditChars) }),
			item("PETSCII editor: HUD of the game …", "F8", func() { a.later(a.gameEditHUD) }),
			item("Map editor: the map of the game …", "F9", func() { a.later(a.gameEditMap) }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("Help", "F1", func() { a.openHelp("start") }),
			item("Short guides with moving pictures: how do I …?", "F12", func() { a.openHowto("") }),
			item("Tutorial: make a game step by step …", "", func() { a.later(a.startTutorial) }),
			item("Tutorial from the beginning: hires game", "", func() { a.later(func() { a.startTutorialMode(false, true) }) }),
			item("Tutorial from the beginning: multicolor game", "", func() { a.later(func() { a.startTutorialMode(true, true) }) }),
			sep(),
			item("Test the sound", "", func() { a.later(a.soundCheck) }),
			item("Keyboard shortcuts", "", func() { a.openHelp("keys") }),
			item("Info: version, credits", "", func() { a.openHelp("info") }),
		}},
	}
}

func (a *App) gameKeys() {
	e := a.ge
	for _, tf := range []*textField{e.storyTF, e.titleTF, e.nameTF} {
		if tf.focus {
			for _, k := range a.in.Keys {
				switch k.Key {
				case KeyEsc:
					tf.focus = false
				case KeyEnter:
					if tf != e.storyTF {
						tf.focus = false
					}
					tf.Key(k)
				default:
					tf.Key(k)
				}
			}
			for _, c := range a.in.Chars {
				tf.Char(c)
			}
			return
		}
	}
	for _, k := range a.in.Keys {
		m := k.Mods
		switch {
		case m.Ctrl && k.Key == 'Z' && !m.Shift:
			e.doUndo()
		case m.Ctrl && (k.Key == 'Y' || (k.Key == 'Z' && m.Shift)):
			e.doRedo()
		case m.Ctrl && k.Key == 'S':
			a.later(func() { a.gameSave(false) })
		case m.Ctrl && k.Key == 'O':
			a.later(a.gameOpen)
		case k.Key == KeyF1:
			a.openHelp("start")
		case k.Key == KeyF2:
			e.view = 0
			e.tool = gePaint
		case k.Key == KeyF3:
			e.view = 1
			e.tool = geHUDChar
		case k.Key == KeyF5 && k.Mods.Shift:
			a.later(func() { a.gameTestFrom(-1) })
		case k.Key == KeyF5:
			a.later(a.gameTest)
		case k.Key == KeyF6:
			a.later(a.gameEditSprites)
		case k.Key == KeyF7 && k.Mods.Shift:
			a.later(func() { a.gameCheck("") })
		case k.Key == KeyF7:
			a.later(a.gameEditChars)
		case k.Key == KeyF9:
			a.later(a.gameEditMap)
		case k.Key == KeyF4:
			a.later(a.openRooms)
		case k.Key == KeyF8:
			a.later(a.gameEditHUD)
		case !m.Ctrl && k.Key >= '1' && k.Key <= '5' && e.view == 0:
			e.tool = int(k.Key - '1')
		case k.Key == '+' || k.Key == '=':
			e.zoom = min(8, e.zoom+1)
		case k.Key == '-':
			e.zoom = max(1, e.zoom-1)
		}
	}
}

// --- the map with the actions --------------------------------------------------------------------

func gameActionLabel(ac *game.Action) string {
	s := T(game.ActNames[ac.Kind])
	switch ac.Kind {
	case game.ActStart:
		s += fmt.Sprintf(" %d", ac.N)
		if ac.Target > 0 {
			s += fmt.Sprintf(T(" (back to goal %d)"), ac.Target)
		}
	case game.ActGoal:
		s += fmt.Sprintf(" %d", ac.N)
		if ac.Target > 0 {
			s += fmt.Sprintf(T(" → start %d"), ac.Target)
		} else {
			s += T(" (game won)")
		}
	case game.ActStory:
		s += fmt.Sprintf(" %d", ac.N)
	case game.ActDoor:
		if ac.N == 0 {
			s += T(" (open from the start)")
		} else {
			s += fmt.Sprintf(T(" (open from story point %d)"), ac.N)
		}
		if ac.Until > 0 {
			s += fmt.Sprintf(T(" · closed from story point %d"), ac.Until)
		}
	case game.ActEnemy:
		s += fmt.Sprintf(" %d · %s", ac.Enemy+1, T(game.AINames[clampI(ac.AI, 0, game.AIs-1)]))
	case game.ActKey, game.ActLock:
		s += " · " + T(game.KeyNames[clampI(ac.N, 1, 3)])
	case game.ActSwitch, game.ActGate:
		s += fmt.Sprintf(" %d", ac.N)
	}
	return s
}

var gameActColors = [game.ActKinds]uint32{0, 0x9090A0, 0xFF3030, 0x30E030, 0xFFD020, 0xFF60FF, 0x40C0FF, 0xB07030, 0x40FFB0, 0xFF9090, 0xFFE060, 0xC08040, 0x60A0FF, 0x8080FF, 0x60FFFF}
var gameActLetters = [game.ActKinds]string{"", "W", "X", "S", "G", "E", "*", "D", "+", "L", "K", "Z", "O", "T", "P"}

// gameKeyColor: the colour of a key or a locked door in the editor.
var gameKeyColor = [4]uint32{0xFFE060, 0xE04040, 0x4060FF, 0xF0E040}

func (a *App) gameCanvasInput() {
	e := a.ge
	in := &a.in
	r := e.canvas
	e.hx, e.hy = e.cellAt(in.MX, in.MY)
	inside := a.ui.hover(r)
	e.hover = inside && e.hx >= 0 && e.hy >= 0 && e.hx < e.p.Map.W && e.hy < e.p.Map.H
	if e.hover && e.view == 0 { // the room under the mouse: screen view, test from this room
		sx, sy := e.p.SectionOf(e.hx, e.hy)
		nsx, _ := e.p.Sections()
		e.section = sy*nsx + sx
	}
	if a.ui.blocked {
		return
	}
	if inside && in.Wheel != 0 && !a.ui.wheelUsed {
		a.ui.wheelUsed = true
		switch {
		case in.Mods.Ctrl:
			e.zoom = clampI(e.zoom+in.Wheel, 1, 8)
		case in.Mods.Shift:
			e.sx -= in.Wheel * 32
		default:
			e.sy -= in.Wheel * 32
		}
		e.clampView()
	}
	if (in.Pressed[2] || (inside && in.Pressed[0] && (in.Space || e.tool == geHand))) && inside {
		e.dragging, e.dragX, e.dragY, e.dragSX, e.dragSY = true, in.MX, in.MY, e.sx, e.sy
		return
	}
	if e.dragging {
		if !in.Down[0] && !in.Down[2] {
			e.dragging = false
		} else {
			e.sx = e.dragSX - (in.MX-e.dragX)/e.zoom
			e.sy = e.dragSY - (in.MY-e.dragY)/e.zoom
			e.clampView()
		}
		return
	}
	pressed := inside && (in.Pressed[0] || in.Pressed[1])
	if pressed {
		e.storyTF.focus, e.titleTF.focus, e.nameTF.focus = false, false, false
	}
	if !e.hover {
		if !in.Down[0] && !in.Down[1] {
			e.stroke = false
		}
		return
	}
	right := in.Pressed[1] || (in.Down[1] && !in.Down[0])
	switch e.tool {
	case geSelect:
		if in.Pressed[0] {
			e.selX, e.selY = e.hx, e.hy
			if ac := e.p.ActionAt(e.hx, e.hy); ac != nil {
				e.kind = ac.Kind
			}
		}
	case geEdges:
		if in.Pressed[0] {
			a.gameToggleEdge()
		}
	case gePaint, geErase:
		if pressed {
			e.push()
			e.stroke = true
		}
		if e.stroke && (in.Down[0] || in.Down[1]) {
			erase := right || e.tool == geErase
			drag := e.kind == game.ActWall || e.kind == game.ActDeath || game.IsWide(e.kind) || erase
			if pressed || drag {
				a.gamePutAction(e.hx, e.hy, erase)
			}
		} else {
			e.stroke = false
		}
	}
}

// gamePutAction paints (or erases) the action of the cell.
func (a *App) gamePutAction(x, y int, erase bool) {
	e := a.ge
	if erase {
		e.p.SetAction(game.Action{X: x, Y: y, Kind: game.ActNone})
		return
	}
	ac := e.tpl
	ac.X, ac.Y, ac.Kind = x, y, e.kind
	if ac.Kind == game.ActDoor || ac.Kind == game.ActGate || ac.Kind == game.ActLock {
		if b := e.p.DoorBlockAt(x, y); b != nil { // the whole door block
			for ty := 0; ty < e.p.Map.TileH; ty++ {
				for tx := 0; tx < e.p.Map.TileW; tx++ {
					ac.X, ac.Y = b.X+tx, b.Y+ty
					e.p.SetAction(ac)
				}
			}
			e.selX, e.selY = x, y
			return
		}
	}
	if ac.Kind == game.ActEnemy {
		if old := e.p.ActionAt(x, y); (old == nil || old.Kind != game.ActEnemy) && e.p.EnemiesIn(e.p.SectionOf(x, y)) >= 6 {
			a.setStatus(T("At most 6 enemies per section"))
			return
		}
	}
	e.p.SetAction(ac)
	e.selX, e.selY = x, y
}

// gameToggleEdge closes or opens the section edge nearest to the click (on both sides).
func (a *App) gameToggleEdge() {
	e := a.ge
	fw, fh := game.FieldSize(e.p.HUD.Pos)
	nsx, nsy := e.p.Sections()
	sx, sy := e.hx/fw, e.hy/fh
	lx, ly := e.hx-sx*fw, e.hy-sy*fh
	d := []int{ly, fw - 1 - lx, fh - 1 - ly, lx} // distance to up, right, down, left
	side := 0
	for i := range d {
		if d[i] < d[side] {
			side = i
		}
	}
	e.push()
	idx := sy*nsx + sx
	e.p.Edges[idx] ^= 1 << side
	on := e.p.Edges[idx]&(1<<side) != 0
	nx, ny := sx+[]int{0, 1, 0, -1}[side], sy+[]int{-1, 0, 1, 0}[side]
	if nx >= 0 && ny >= 0 && nx < nsx && ny < nsy {
		o := (side + 2) % 4
		if on {
			e.p.Edges[ny*nsx+nx] |= 1 << o
		} else {
			e.p.Edges[ny*nsx+nx] &^= 1 << o
		}
	}
}

func (a *App) gameDrawMap() {
	e := a.ge
	m := a.img
	p := e.p
	r := e.canvas
	z := e.zoom
	pal := a.pal.Colors
	m.Fill(r, 0x101010)
	p.Map.BG = p.BG // the map shows the background of the game
	cs := 8 * z
	x0, y0 := e.sx/8, e.sy/8
	for cy := y0; cy < p.Map.H && (cy*8-e.sy)*z < r.H; cy++ {
		for cx := x0; cx < p.Map.W && (cx*8-e.sx)*z < r.W; cx++ {
			c := p.Map.At(cx, cy)
			px, py := r.X+(cx*8-e.sx)*z, r.Y+(cy*8-e.sy)*z
			show := p.Map.ColorAt(cx, cy)
			for yy := 0; yy < 8; yy++ {
				for xx := 0; xx < 8; xx++ {
					m.Fill(gfx.Rect{X: px + xx*z, Y: py + yy*z, W: z, H: z}, pal[p.Map.PixelIn(c, show, xx, yy)])
				}
			}
		}
	}
	// actions
	for _, ac := range p.Actions {
		cr := gfx.Rect{X: r.X + (ac.X*8-e.sx)*z, Y: r.Y + (ac.Y*8-e.sy)*z, W: cs, H: cs}
		if cr.Right() < r.X || cr.Bottom() < r.Y || cr.X > r.Right() || cr.Y > r.Bottom() {
			continue
		}
		col := gameActColors[ac.Kind]
		if ac.Kind == game.ActKey || ac.Kind == game.ActLock {
			col = gameKeyColor[clampI(ac.N, 0, 3)]
		}
		m.FillA(cr, col, 110)
		m.Frame(cr, col)
		if cs >= 16 {
			lbl := gameActLetters[ac.Kind]
			switch ac.Kind {
			case game.ActStart, game.ActGoal, game.ActStory, game.ActDoor, game.ActSwitch, game.ActGate:
				lbl += itoa(ac.N)
			case game.ActEnemy:
				lbl += itoa(ac.Enemy + 1)
			}
			m.TextC(font.UI, cr, lbl, 0xFFFFFF)
		}
	}
	// sections
	fw, fh := game.FieldSize(p.HUD.Pos)
	nsx, nsy := p.Sections()
	for sy := 0; sy < nsy; sy++ {
		for sx := 0; sx < nsx; sx++ {
			sr := gfx.Rect{X: r.X + (sx*fw*8-e.sx)*z, Y: r.Y + (sy*fh*8-e.sy)*z, W: fw * 8 * z, H: fh * 8 * z}
			dashedFrame(m, sr, 0x8080FF, 0, 0)
			ed := p.Edges[sy*nsx+sx]
			th := max(2, z)
			if ed&1 != 0 {
				m.Fill(gfx.Rect{X: sr.X, Y: sr.Y, W: sr.W, H: th}, 0xFF4040)
			}
			if ed&2 != 0 {
				m.Fill(gfx.Rect{X: sr.Right() - th, Y: sr.Y, W: th, H: sr.H}, 0xFF4040)
			}
			if ed&4 != 0 {
				m.Fill(gfx.Rect{X: sr.X, Y: sr.Bottom() - th, W: sr.W, H: th}, 0xFF4040)
			}
			if ed&8 != 0 {
				m.Fill(gfx.Rect{X: sr.X, Y: sr.Y, W: th, H: sr.H}, 0xFF4040)
			}
			if z >= 2 {
				lbl := fmt.Sprintf("%d,%d", sx, sy)
				if r := e.memRep; r != nil && sy*nsx+sx < len(r.RoomSizes) {
					lbl += fmt.Sprintf(" · %d B", r.RoomSizes[sy*nsx+sx])
				}
				m.Text(font.UI, sr.X+4, sr.Y+3, lbl, 0xA0A0FF)
			}
		}
	}
	if e.selX >= 0 {
		cr := gfx.Rect{X: r.X + (e.selX*8-e.sx)*z, Y: r.Y + (e.selY*8-e.sy)*z, W: cs, H: cs}
		m.Frame(cr.Inset(-2), 0xFFFFFF)
		m.Frame(cr.Inset(-3), 0)
	}
	if e.hover && e.tool != geHand {
		cr := gfx.Rect{X: r.X + (e.hx*8-e.sx)*z, Y: r.Y + (e.hy*8-e.sy)*z, W: cs, H: cs}
		dashedFrame(m, cr, 0xFFFFFF, 0, 0)
	}
}

// --- the screen as on the C64 (HUD) ---------------------------------------------------------------

// gameGlyph: a character of the HUD (top / bottom: C64 letters and graphics; side: map characters)
func (a *App) gameGlyph(c byte, side bool) [8]byte {
	var g [8]byte
	if side {
		p := a.ge.p
		if int(c) < p.Map.N() {
			return p.Map.Chars[c]
		}
		return g
	}
	copy(g[:], a.gameSysCharset()[int(c)*8:])
	return g
}

func (a *App) gameScreenView() {
	e := a.ge
	m := a.img
	u := &a.ui
	in := &a.in
	p := e.p
	pal := a.pal.Colors
	r := e.canvas
	m.Fill(r, 0x101010)
	s := max(1, min(r.W/(40*8), r.H/(25*8)))
	sr := gfx.Rect{X: r.X + (r.W-320*s)/2, Y: r.Y + (r.H-200*s)/2, W: 320 * s, H: 200 * s}
	e.scrX, e.scrY, e.scrZ = sr.X, sr.Y, s
	m.Fill(sr.Inset(-12), pal[p.Border&15])
	m.Fill(sr, pal[p.BG&15])
	fw, fh := game.FieldSize(p.HUD.Pos)
	fox, foy := game.FieldOrigin(p.HUD.Pos)
	hox, hoy := game.HUDOrigin(p.HUD.Pos)
	hw, hh := game.HUDSize(p.HUD.Pos)
	nsx, nsy := p.Sections()
	e.section = clampI(e.section, 0, nsx*nsy-1)
	ssx, ssy := e.section%nsx, e.section/nsx
	cell := func(col, row int, bits [8]byte, fg byte, mc bool) {
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				var c byte
				if mc && fg >= 8 {
					switch bits[y] >> (6 - uint(x&6)) & 3 {
					case 0:
						c = p.BG & 15
					case 1:
						c = p.Map.MC1
					case 2:
						c = p.Map.MC2
					default:
						c = fg & 7
					}
				} else if bits[y]&(0x80>>uint(x)) != 0 {
					c = fg & 15
				} else {
					c = p.BG & 15
				}
				m.Fill(gfx.Rect{X: sr.X + (col*8+x)*s, Y: sr.Y + (row*8+y)*s, W: s, H: s}, pal[c])
			}
		}
	}
	for y := 0; y < fh; y++ {
		for x := 0; x < fw; x++ {
			mx, my := ssx*fw+x, ssy*fh+y
			c, k := p.Map.Empty, p.Map.ColorOf(p.Map.Empty, charmap.NoColor)
			if mx < p.Map.W && my < p.Map.H {
				c, k = p.Map.At(mx, my), p.Map.ColorAt(mx, my)
			}
			cell(fox+x, foy+y, p.Map.Chars[c], k, p.Map.Multi)
		}
	}
	if e.showDlg {
		cs := a.gameSysCharset()
		box := p.Box()
		dx, dy := p.DialogAt()
		for i, c := range p.DialogPage(a.dialogSample()) {
			k := box.Colors[i]
			if p.Map.Multi {
				k &= 7
			}
			cell(fox+dx+i%box.W, foy+dy+i/box.W, [8]byte(cs[int(c)*8:int(c)*8+8]), k, false)
		}
	}
	side := p.HUD.Pos >= game.HUDRight
	for y := 0; y < hh; y++ {
		for x := 0; x < hw; x++ {
			i := y*hw + x
			k := p.HUD.Colors[i]
			if p.Map.Multi && !side {
				k &= 7 // C64 letters stay hires in multicolour
			}
			cell(hox+x, hoy+y, a.gameGlyph(p.HUD.Chars[i], side), k, side && p.Map.Multi)
		}
	}
	for i, f := range p.HUD.Fields {
		w := gameFieldWidth(f)
		fr := gfx.Rect{X: sr.X + (hox+f.X)*8*s, Y: sr.Y + (hoy+f.Y)*8*s, W: w * 8 * s, H: 8 * s}
		m.Frame(fr.Inset(-1), 0xFFD020)
		if s >= 2 {
			m.Text(font.UI, fr.X, fr.Bottom()+1, game.FieldNames[f.Kind], 0xFFD020)
		}
		_ = i
	}
	hr := gfx.Rect{X: sr.X + hox*8*s, Y: sr.Y + hoy*8*s, W: hw * 8 * s, H: hh * 8 * s}
	dashedFrame(m, hr, 0xFFFFFF, 0, 0)
	if !u.blocked && u.hover(hr) {
		hx, hy := (in.MX-hr.X)/(8*s), (in.MY-hr.Y)/(8*s)
		m.Frame(gfx.Rect{X: hr.X + hx*8*s, Y: hr.Y + hy*8*s, W: 8 * s, H: 8 * s}, 0xFFFFFF)
		i := hy*hw + hx
		switch e.tool {
		case geHUDField:
			if in.Pressed[0] {
				e.push()
				p.HUD.Fields = append(p.HUD.Fields, game.HUDField{Kind: e.field, X: hx, Y: hy, Len: e.fieldLen})
			}
			if in.Pressed[1] {
				for k, f := range p.HUD.Fields {
					if hy == f.Y && hx >= f.X && hx < f.X+gameFieldWidth(f) {
						e.push()
						p.HUD.Fields = append(p.HUD.Fields[:k], p.HUD.Fields[k+1:]...)
						break
					}
				}
			}
		default:
			if in.Pressed[1] {
				e.hudChar, e.hudColor = p.HUD.Chars[i], p.HUD.Colors[i]
			} else if in.Pressed[0] {
				e.push()
				e.stroke = true
			}
			if e.stroke && in.Down[0] {
				p.HUD.Chars[i], p.HUD.Colors[i] = e.hudChar, e.hudColor
			}
			if !in.Down[0] {
				e.stroke = false
			}
		}
	}
	m.Text(font.UI, sr.X, sr.Bottom()+16, fmt.Sprintf(T("Play field: section %d,%d (choose it on the left)"), ssx, ssy), a.th.TextDim)
}

func gameFieldWidth(f game.HUDField) int {
	switch f.Kind {
	case game.FieldEnergy, game.FieldHearts:
		return max(1, f.Len)
	case game.FieldLives:
		return 2
	case game.FieldScore:
		return 6
	case game.FieldStory, game.FieldKeys:
		return 3
	}
	return 1
}

// --- test and export ---------------------------------------------------------------------------

// prgStart: the address of the SYS line of a program.
func prgStart(prg []byte) uint16 {
	v := 0
	for i := 7; i < min(len(prg), 16); i++ {
		c := prg[i]
		if c == ' ' {
			continue
		}
		if c < '0' || c > '9' {
			break
		}
		v = v*10 + int(c-'0')
	}
	if v == 0 {
		v = 0x0810
	}
	return uint16(v)
}

func (a *App) gameBuild() ([]byte, bool) {
	prg, rep, err := a.ge.p.PRG()
	if err != nil {
		a.host.Info(AppName, T("The game cannot be built:")+"\n\n"+T(err.Error()))
		return nil, false
	}
	a.ge.report = fmt.Sprintf(T("%d bytes · %d characters · %d sprites · %d sections"), rep.Bytes, rep.Chars, rep.Sprites, rep.Sections)
	for _, n := range rep.Notes {
		a.ge.report += " · " + n
	}
	return prg, true
}

func (a *App) gameTest() {
	prg, ok := a.gameBuild()
	if !ok {
		return
	}
	a.ge.tests++
	a.modal = &emuDialog{m: c64emu.New(prg, prgStart(prg)), last: time.Now(), title: "Game test (as on the C64)", game: true,
		hint: "Cursor keys = joystick · Ctrl or Enter = fire (hold: aim and shoot) · Esc closes"}
}

func (a *App) gameExport(kind string) { a.gameCheck(kind) }

func (a *App) gameDoExport(kind string) {
	e := a.ge
	base := "game"
	if e.path != "" {
		base = strings.TrimSuffix(filepath.Base(e.path), filepath.Ext(e.path))
	}
	var data []byte
	switch kind {
	case "asm":
		src, _, err := e.p.Source()
		if err != nil {
			a.host.Info(AppName, T(err.Error()))
			return
		}
		data = []byte(src)
	default:
		prg, ok := a.gameBuild()
		if !ok {
			return
		}
		data = prg
	}
	p, ok := a.host.SaveFile("Export the game", []Filter{{Name: strings.ToUpper(kind) + " (*." + kind + ")", Pattern: "*." + kind}}, a.gameDir(), base+"."+kind, kind)
	if !ok {
		return
	}
	if err := a.host.WriteFile(p, data); err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e.exports++
	a.setStatus(fmt.Sprintf(T("Saved: %s (%d bytes)"), filepath.Base(p), len(data)))
}

// --- files ---------------------------------------------------------------------------------------

var gameFilter = []Filter{{Name: "C64 games (*.c64game)", Pattern: "*.c64game"}}

func (a *App) gameDir() string {
	if a.ge.path != "" {
		return filepath.Dir(a.ge.path)
	}
	return a.workDir()
}

func (a *App) gameAskSave() bool {
	if !a.ge.dirty {
		return true
	}
	switch a.host.Ask(AppName, "The game has been changed.\n\nSave it first?") {
	case 0:
		a.gameSave(false)
		return !a.ge.dirty
	case 2:
		return false
	}
	return true
}

// gameNew asks for the graphics mode of the new game.
func (a *App) gameNew() {
	if !a.gameAskSave() {
		return
	}
	a.modal = &newGameDialog{}
}

func (a *App) gameNewMode(multi bool) { a.gameNewGame(multi, game.HUDBottom, 2, 2) }

func (a *App) gameNewGame(multi bool, hudPos, rx, ry int) {
	e := a.ge
	e.push()
	e.p, e.path, e.dirty, e.selX = game.NewGame(multi, hudPos, rx, ry), "", false, -1
	e.storyFor, e.nameFor = -1, -1
	e.gen++
	a.updateTitle()
}

func (a *App) gameOpen() {
	if !a.gameAskSave() {
		return
	}
	p, ok := a.host.OpenFile("Open game", append(gameFilter, Filter{Name: "All files", Pattern: "*"}), a.gameDir())
	if ok {
		a.gameOpenPath(p)
	}
}

func (a *App) gameOpenPath(path string) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	g, err := game.Load(data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
		return
	}
	e := a.ge
	e.p, e.path, e.dirty, e.selX, e.undo, e.redo = g, path, false, -1, nil, nil
	e.storyFor, e.nameFor = -1, -1
	a.addRecent(path)
	a.setStatus(T("Opened: ") + filepath.Base(path))
}

func (a *App) gameSave(as bool) {
	e := a.ge
	path := e.path
	if as || path == "" {
		p, ok := a.host.SaveFile("Save game", gameFilter, a.gameDir(), "game.c64game", "c64game")
		if !ok {
			return
		}
		path = FixDoubleExt(p)
	}
	data, err := e.p.Marshal()
	if err == nil {
		keepBackup(path)
		err = a.host.WriteFile(path, data)
	}
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e.path, e.dirty = path, false
	a.addRecent(path)
	a.setStatus(T("Saved: ") + filepath.Base(path))
}

func (a *App) gameLoadCTM() {
	p, ok := a.host.OpenFile("Load map", []Filter{{Name: "CharPad (*.ctm)", Pattern: "*.ctm"}, {Name: "All files", Pattern: "*"}}, a.gameDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	mp, _, err := charmap.ReadCTM(data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(p)+": "+T(err.Error()))
		return
	}
	e := a.ge
	fw, fh := game.FieldSize(e.p.HUD.Pos)
	note := T(game.FitMap(mp, e.p.Map.Multi, e.p.Map.MC1, e.p.Map.MC2, fw, fh))
	game.ReserveFont(mp)
	e.push()
	e.p.Map = mp
	e.p.BG = mp.BG
	e.p.Border = mp.Border
	e.p.SetHUDPos(e.p.HUD.Pos)
	var keep []game.Action
	for _, ac := range e.p.Actions {
		if ac.X < mp.W && ac.Y < mp.H {
			keep = append(keep, ac)
		}
	}
	e.p.Actions = keep
	nsx, nsy := e.p.Sections()
	for len(e.p.Edges) < nsx*nsy {
		e.p.Edges = append(e.p.Edges, 0)
	}
	e.p.Edges = e.p.Edges[:nsx*nsy]
	a.setStatus(fmt.Sprintf(T("Map loaded: %s (%d × %d)"), filepath.Base(p), mp.W, mp.H) + " " + note)
}

func (a *App) gameLoadSprites(add bool) {
	p, ok := a.host.OpenFile("Load sprites", []Filter{{Name: "Sprites (*.spd, *.c64sprites, *.bin, *.prg)", Pattern: "*.spd;*.spr;*.c64sprites;*.bin;*.raw;*.prg"}, {Name: "All files", Pattern: "*"}}, a.gameDir())
	if !ok {
		return
	}
	a.gameLoadSpritesPath(p, add)
}

func (a *App) gameLoadSpritesPath(path string, add bool) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	sp, mc1, mc2, err := game.LoadSprites(path, data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
		return
	}
	e := a.ge
	e.push()
	if add {
		e.p.Sprites = append(e.p.Sprites, sp...)
	} else {
		e.p.Sprites = sp
		e.p.SprMC1, e.p.SprMC2 = mc1, mc2
	}
	a.setStatus(fmt.Sprintf(T("%d sprites loaded from %s"), len(sp), filepath.Base(path)))
}

func (a *App) gameDropped(p string) {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".c64game":
		if a.gameAskSave() {
			a.gameOpenPath(p)
		}
	case ".spd", ".spr", ".c64sprites":
		a.gameLoadSpritesPath(p, true)
	default:
		a.setStatus(T("Drop a .c64game or sprite file here"))
	}
}

// gameMemUpdate builds the game a moment after a change to show how much memory it needs.
func (a *App) gameMemUpdate() {
	e := a.ge
	if e.memGen == e.gen && e.memRep != nil {
		return
	}
	if a.now-e.memAt < 400 {
		a.needAnim = true
		return
	}
	e.memAt, e.memGen = a.now, e.gen
	_, rep, err := e.p.PRG()
	e.memRep, e.memErr = rep, ""
	if err != nil {
		e.memErr = err.Error()
	}
}
