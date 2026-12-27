package app

import (
	"os"
	"testing"

	"c64topdowngm/internal/charmap"
	"c64topdowngm/internal/game"
)

// Colours of single cells, the colour brush, blocks with a name, pictures and a door, and the
// property brush of the game editor.
func TestCellColorsAndBlocks(t *testing.T) {
	a := newTestApp(t)
	a.setLang("de")
	defer a.setLang("en")
	a.gameNewGame(false, game.HUDBottom, 2, 2)
	a.gameApplyTemplate(tplAction)
	a.gameEditMap()
	a.Frame()
	m := a.mp
	m.sx, m.sy, m.zoom = 0, 0, 2
	cv := m.canvas
	at := func(x, y int) (int, int) { return cv.X + x*16 + 6, cv.Y + y*16 + 6 }
	c := m.p.At(3, 2)
	a.in.Keys = nil
	m.useColorBrush()
	m.penCol = 11
	x, y := at(3, 2)
	click(a, x, y)
	if m.p.CellColor(3, 2) != 11 || m.p.At(3, 2) != c {
		t.Fatalf("colour brush: %d, character %d", m.p.CellColor(3, 2), m.p.At(3, 2))
	}
	m.tool, m.ch, m.penCol = mapDraw, 70, 15
	x, y = at(4, 2)
	click(a, x, y)
	if m.p.CellColor(4, 2) != 15 || m.p.At(4, 2) != 70 {
		t.Fatal("drawn without its colour")
	}
	// copy and paste keep the colours
	m.sel, m.s0x, m.s0y, m.s1x, m.s1y = true, 3, 2, 4, 2
	m.copySel()
	m.pasteAt(8, 2)
	if m.p.CellColor(8, 2) != 11 || m.p.CellColor(9, 2) != 15 {
		t.Fatal("paste lost the colours")
	}
	// the whole area
	m.penCol = 5
	for i := 0; i < 5; i++ {
		m.p.SetWith(10+i, 4, 70, charmap.NoColor)
	}
	m.colorArea(12, 4, 5)
	if m.p.CellColor(10, 4) != 5 || m.p.CellColor(14, 4) != 5 {
		t.Fatal("area")
	}
	// a door block with three pictures
	m.p.SetTileSize(2, 3)
	m.block = m.p.AddTile([]uint16{70, 71, 70, 71, 70, 71})
	m.p.SetTileInfo(m.block, "Schleuse", 0)
	m.p.SetPhases(m.block, 3)
	m.p.Info(m.block).Door = true
	for i := 0; i < 6; i++ {
		m.p.SetPhaseCell(m.block, 1, i, 80, 7)
		m.p.SetPhaseCell(m.block, 2, i, m.p.Empty, charmap.NoColor)
	}
	m.phase = 1
	m.p.Stamp(m.block, 20, 10)
	openOnly(a, "mp.Pen", "mp.Char", "mp.BlockEd", "mp.Blocks")
	a.Resize(1360, 1000)
	a.Frame()
	a.Frame()
	shotIf(a, "mapblocks")
	a.closeMapEditor()
	p := a.ge.p
	if p.Map.CellColor(3, 2) != 11 || p.DoorBlockAt(21, 11) == nil || p.Map.TileName(m.block) != "Schleuse" {
		t.Fatal("the game did not get the changes")
	}
	// a door action takes the whole block; its settings too
	a.ge.kind, a.ge.tpl = game.ActDoor, game.Action{N: 2}
	a.gamePutAction(21, 11, false)
	n := 0
	for _, ac := range p.Actions {
		if ac.Kind == game.ActDoor && ac.X >= 20 && ac.X < 22 && ac.Y >= 10 && ac.Y < 13 {
			n++
		}
	}
	if n != 6 {
		t.Fatalf("%d door cells", n)
	}
	ac := p.ActionAt(20, 10)
	ac.Until = 5
	a.doorSame(ac, func(o *game.Action) { o.Until = 5 }, true)
	if p.ActionAt(21, 12).Until != 5 {
		t.Fatal("the cells of a door differ")
	}
	e := a.ge
	e.tool, e.selX, e.selY = geSelect, 20, 10
	openOnly(a, "ge.Props")
	a.Frame()
	a.Frame()
	shotIf(a, "doorpanel")
}

func shotIf(a *App, name string) {
	if d := os.Getenv("SHOTS"); d != "" {
		shotApp(a, d+"/"+name+".png")
	}
}

// The welcome and the new game dialog have room for all of their text in every language.
func TestDialogHeights(t *testing.T) {
	a := newTestApp(t)
	defer a.setLang("en")
	for _, l := range Languages {
		a.setLang(l.Code)
		a.modal = &welcomeDialog{}
		a.Frame()
		shotIf(a, "welcome_"+l.Code)
		a.modal = &newGameDialog{}
		a.Frame()
		shotIf(a, "newgame_"+l.Code)
	}
}

// The PETSCII editor changes only the HUD or the box of the dialogs; a painted frame comes into the
// game and keeps its edges when the box grows.
func TestPetsciiArea(t *testing.T) {
	a := newTestApp(t)
	a.setLang("de")
	defer a.setLang("en")
	for _, dialog := range []bool{false, true} {
		a.gameNewGame(false, game.HUDBottom, 2, 2)
		a.gameApplyTemplate(tplAction)
		a.openPetArea(dialog)
		a.Frame()
		e := a.pet
		_, _, x, y, w, h := a.petTarget()
		cell := func(cx, cy int) (int, int) {
			return e.canvas.X + (cx*8+4)*e.zoom, e.canvas.Y + (cy*8+4)*e.zoom
		}
		e.tool, e.ch, e.color = petDraw, 0x51, 5
		mx, my := cell(0, 0)
		click(a, mx, my)
		if len(e.undo) != 0 || e.scr.Chars[0] != 32 {
			t.Fatal("painted outside")
		}
		mx, my = cell(x, y)
		click(a, mx, my)
		e.shift(1, 0)
		if e.scr.Chars[y*40+x+1] != 0x51 {
			t.Fatalf("not painted: %v", dialog)
		}
		a.in.MX, a.in.MY = 0, 0
		a.Frame()
		shotIf(a, map[bool]string{false: "pet_hud", true: "pet_dialog"}[dialog])
		a.closePetscii()
		p := a.ge.p
		if dialog {
			if p.Dialog.Chars[1] != 0x51 || p.Dialog.Colors[1] != 5 || p.Dialog.Frame != game.FrameOwn {
				t.Fatal("the frame did not come into the game")
			}
			c := append([]byte(nil), p.Dialog.Chars...)
			p.Dialog.Resize(w-8, h+2)
			d := &p.Dialog
			if d.Chars[1] != 0x51 || d.Chars[len(d.Chars)-1] != c[len(c)-1] {
				t.Fatal("the painted frame lost its edges")
			}
		} else if p.HUD.Chars[1] != 0x51 {
			t.Fatal("the HUD did not come into the game")
		}
	}
	a.ge.view, a.ge.showDlg = 1, true
	a.ge.p.Dialog.Pos = game.DlgTopLeft
	a.Resize(1360, 1100)
	openOnly(a, "ge.Dialog", "ge.HUDPos")
	a.Frame()
	a.Frame()
	shotIf(a, "dialogpanel")
}

// Figures of several sprites in motion: rows of the list in both orders and the figures of the game.
func TestSpriteFigures(t *testing.T) {
	a := newTestApp(t)
	a.setLang("de")
	defer a.setLang("en")
	a.gameNewGame(false, game.HUDBottom, 2, 2)
	a.gameApplyTemplate(tplAction)
	a.gameEditSprites()
	openOnly(a, "spr.Test")
	a.Frame()
	te := &a.spr.test
	te.w, te.h, te.first, te.frames, te.byPart = 2, 2, 4, 3, false
	ps, w, h := a.testPicture(1)
	if w != 48 || h != 42 || len(ps) != 4 || ps[0].spr != 8 || ps[3].spr != 11 || ps[3].x != 24 || ps[3].y != 21 {
		t.Fatalf("%v", ps)
	}
	te.byPart = true
	if ps, _, _ = a.testPicture(1); ps[0].spr != 5 || ps[1].spr != 8 {
		t.Fatalf("by part: %v", ps)
	}
	te.play, te.speed, te.start = true, 10, a.now-450 // 22 frames later: the third picture
	if a.testAt() != 2 {
		t.Fatalf("picture %d", a.testAt())
	}
	te.play = false
	for f := 1; f < 7; f++ {
		te.figure = f
		for d := 0; d < game.Dirs; d++ {
			te.dir = d
			for n := 0; n < a.testCount(); n++ {
				if ps, _, _ := a.testPicture(n); len(ps) != 1 {
					t.Fatal(ps)
				}
			}
		}
		a.Frame()
	}
	te.figure, te.dir = 1, 6
	a.Resize(1360, 1000)
	a.Frame()
	a.Frame()
	shotIf(a, "sprtest")
	te.figure, te.big = 0, true
	a.Frame()
	shotIf(a, "sprtest2")
}

// The templates and the tutorial keep the letters of the game readable.
func TestLettersStay(t *testing.T) {
	for _, multi := range []bool{false, true} {
		for tpl := 0; tpl < tplCount; tpl++ {
			a := newTestApp(t)
			a.gameNewGame(multi, game.HUDBottom, 3, 2)
			a.gameApplyTemplate(tpl)
			m := a.ge.p.Map
			for c := 0; c < charmap.FontChars; c++ {
				if m.Chars[c] != [8]byte(romChar(c)) {
					t.Fatalf("multicolour %v template %d: letter %d", multi, tpl, c)
				}
			}
			for _, c := range m.Map {
				if c < charmap.FontChars && c != 32 {
					t.Fatalf("template %d uses character %d on the map", tpl, c)
				}
			}
			if _, _, err := a.ge.p.PRG(); err != nil && tpl != tplEmpty {
				t.Fatal(err)
			}
		}
	}
}
