package app

import (
	"strings"
	"testing"

	"c64topdowngm/internal/c64"

	"c64topdowngm/internal/c64emu"
	"c64topdowngm/internal/game"
)

// click: a left click at (x, y) as the host sends it (press, then release in the next frame).
func click(a *App, x, y int) {
	a.in.MX, a.in.MY = x, y
	a.Frame()
	a.in.Pressed[0], a.in.Down[0] = true, true
	a.Frame()
	a.in.Down[0], a.in.Released[0] = false, true
	a.Frame()
	a.RunDeferred()
	a.Frame()
}

func openOnly(a *App, sections ...string) {
	a.collapsed = map[string]bool{}
	for _, s := range []string{"ge.Game", "ge.Memory", "ge.Props", "ge.Sprites", "ge.Figures", "ge.Story", "ge.Dialog", "ge.Pick", "ge.Sounds", "ge.Media", "ge.Build", "ge.HUDPos", "ge.HUDFields", "ge.HUDChars"} {
		a.collapsed[s] = true
	}
	for _, s := range sections {
		a.collapsed[s] = false
	}
	a.Frame()
	a.Frame()
}

// Sprites for the figures: sprite first, then the place – and the place first, then the sprite.
func TestFigureSprites(t *testing.T) {
	a := newTestApp(t)
	a.ge.p.Sprites = tutSprites()
	openOnly(a, "ge.Figures")
	pick, ok := a.ui.marks["ge_sprpick"]
	if !ok {
		t.Fatal("no sprite picker")
	}
	slot := a.ui.marks["ge_sl0_0"].r // up, frame 1
	if slot.W < 48 {
		t.Fatalf("places too small: %+v", slot)
	}
	// the place first
	click(a, slot.X+10, slot.Y+10)
	click(a, pick.r.X+54*3+10, pick.r.Y+10) // sprite 3
	if got := a.ge.p.Player.Frames[game.DirUp][0]; got != 3 {
		t.Fatalf("place first: frame = %d, want 3", got)
	}
	// the sprite first
	click(a, pick.r.X+54+10, pick.r.Y+10) // sprite 1
	s2 := a.ui.marks["ge_sl0_1"].r
	click(a, s2.X+10, s2.Y+10)
	if got := a.ge.p.Player.Frames[game.DirUp][1]; got != 1 {
		t.Fatalf("sprite first: frame = %d, want 1", got)
	}
}

// A replacement character takes the colour of the character on the map and is shown.
func TestPickupChar(t *testing.T) {
	a := newTestApp(t)
	a.tutLoadMap()
	openOnly(a, "ge.Pick")
	r := a.ui.marks["ge_pickchars"].r
	cell := r.W / 10
	click(a, r.X+5*cell+cell/2, r.Y+cell/2) // character 5
	p := a.ge.p
	if p.EnergyChar != 5 || p.EnergyColor != p.Map.Colors[5]&15 {
		t.Fatalf("energy char %d colour %d, want 5 / %d", p.EnergyChar, p.EnergyColor, p.Map.Colors[5]&15)
	}
}

// Changes in the linked character editor reach the map at once.
func TestCharsLive(t *testing.T) {
	a := newTestApp(t)
	a.tutLoadMap()
	a.Frame()
	c := int(a.ge.p.Map.Map[0])
	a.gameEditChars()
	a.fnt.cur = c
	a.Frame()
	cv := a.fnt.canvas
	before := a.ge.p.Map.Chars[c]
	click(a, cv.X+cv.W/2+3, cv.Y+cv.H/2+3)
	if !a.fnt.open {
		t.Fatal("editor closed")
	}
	if a.ge.p.Map.Chars[c] == before {
		t.Fatal("the map did not get the change while the editor is open")
	}
	a.closeFontEditor()
	if a.ge.p.Map.Chars[c] == before || a.status != T("Changes taken into the game (undo: Ctrl+Z)") {
		t.Fatalf("after closing: %q", a.status)
	}
}

type askHost struct {
	nullHost
	asks *int
}

func (h askHost) Ask(string, string) int { *h.asks++; return 1 }

// The editors always work on the game: opening one again after changes asks nothing, and the
// game keeps the changes. The game editor's Tools menu has one entry per editor.
func TestEditorsNoQuestions(t *testing.T) {
	a := newTestApp(t)
	n := 0
	a.host = askHost{asks: &n}
	a.ge.p.Sprites = tutSprites()
	for round := 0; round < 3; round++ {
		a.gameEditSprites()
		a.spr.edit(func(s *c64.Sprite) { s.Invert() })
		a.spr.addSprite(false)
		a.closeSprites()
		a.gameEditChars()
		a.fnt.push()
		a.fnt.f.Data[8] ^= 0xFF
		a.closeFontEditor()
	}
	if n != 0 {
		t.Fatalf("%d questions", n)
	}
	if len(a.ge.p.Sprites) != len(tutSprites())+3 {
		t.Fatalf("%d sprites in the game", len(a.ge.p.Sprites))
	}
	for _, mn := range a.gameMenus() {
		for _, it := range mn.Items {
			if strings.Contains(it.Label, "own files") {
				t.Errorf("menu item %q", it.Label)
			}
		}
	}
}

// Every template makes a game that builds and starts, in all HUD positions and both modes.
func TestTemplates(t *testing.T) {
	for _, mc := range []bool{false, true} {
		for pos := 0; pos < 4; pos++ {
			for tpl := 1; tpl < tplCount; tpl++ {
				a := newTestApp(t)
				a.gameNewGame(mc, pos, 2, 2)
				a.gameApplyTemplate(tpl)
				p := a.ge.p
				if len(p.Sprites) == 0 || p.Player.Frames[game.DirStand][0] < 0 {
					t.Fatalf("template %d: no figures", tpl)
				}
				if _, _, err := p.PRG(); err != nil {
					t.Fatalf("mc %v hud %d template %s: %v", mc, pos, tplNames[tpl], err)
				}
				if p.Map.Multi != mc || p.HUD.Pos != pos {
					t.Fatal("mode or HUD changed by the template")
				}
			}
		}
	}
}

// The check lists the problems of a new game, a click on a problem shows its place.
func TestCheckDialog(t *testing.T) {
	a := newTestApp(t)
	a.gameNewGame(false, game.HUDBottom, 2, 2)
	a.ge.p.Actions = append(a.ge.p.Actions, game.Action{X: 50, Y: 5, Kind: game.ActLock, N: 2})
	a.gameCheck("prg")
	d, ok := a.modal.(*checkDialog)
	if !ok || len(d.probs) == 0 {
		t.Fatal("no check dialog")
	}
	a.Frame()
	a.closeModal(false)
	a.gameShowCell(50, 5)
	if a.ge.selX != 50 || a.ge.section != 1 {
		t.Fatalf("cell not shown: sel %d section %d", a.ge.selX, a.ge.section)
	}
	for _, q := range d.probs {
		if s := problemText(q); s == "" || strings.Contains(s, "%!") {
			t.Errorf("bad text %q", s)
		}
	}
}

// The templates make games without serious problems.
func TestTemplatesCheck(t *testing.T) {
	for tpl := 1; tpl < tplCount; tpl++ {
		a := newTestApp(t)
		a.gameNewGame(false, game.HUDBottom, 3, 2)
		a.gameApplyTemplate(tpl)
		for _, q := range a.ge.p.Check() {
			if q.Error {
				t.Errorf("%s: %s", tplNames[tpl], q.String())
			}
			t.Logf("%s: %s", tplNames[tpl], q.String())
		}
	}
}

// Templates with soft scrolling build and start.
func TestTemplatesScroll(t *testing.T) {
	for _, pos := range []int{game.HUDTop, game.HUDBottom} {
		for _, mc := range []bool{false, true} {
			for tpl := 0; tpl < tplCount; tpl++ {
				a := newTestApp(t)
				a.gameNewGame(mc, pos, 3, 2)
				a.ge.p.Scroll = true
				a.gameApplyTemplate(tpl)
				if tpl == tplEmpty {
					a.ge.p.SetAction(game.Action{X: 5, Y: 5, Kind: game.ActStart, N: 1})
				}
				prg, _, err := a.ge.p.PRG()
				if err != nil {
					t.Fatalf("hud %d mc %v %s: %v", pos, mc, tplNames[tpl], err)
				}
				m := c64emu.New(prg, 0x0810)
				m.Run(30)
				m.Fire = true
				m.Run(3)
				m.Fire = false
				m.Run(120)
				if m.RAM[0x15] != 1 {
					t.Fatalf("hud %d mc %v %s: the game does not run", pos, mc, tplNames[tpl])
				}
			}
		}
	}
}
