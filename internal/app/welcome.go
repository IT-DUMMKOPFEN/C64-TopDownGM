package app

import (
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// gameCursor: the mouse pointer over the game editor.
func (a *App) gameCursor() int {
	e := a.ge
	if e.dragging || (e.canvas.Contains(a.in.MX, a.in.MY) && (a.in.Space || (e.view == 0 && e.tool == geHand))) {
		return CursorHand
	}
	if e.canvas.Contains(a.in.MX, a.in.MY) {
		return CursorCross
	}
	return CursorArrow
}

// modeButtons: the two big buttons Hires / Multicolor; returns the chosen mode.
func (a *App) modeButtons(id string, x, y, w int, multi bool) bool {
	u := &a.ui
	bw := (w - 8) / 2
	tips := []string{"Characters with 8 × 8 pixels in one colour each – sharp and detailed",
		"Characters with 4 × 8 double-wide pixels in up to 4 colours (background, multicolour 1 and 2, character colour)"}
	for i, l := range []string{"Hires", "Multicolor"} {
		br := gfx.Rect{X: x + i*(bw+8), Y: y, W: bw, H: 30}
		if u.ButtonEx(id+itoa(i), br, l, multi == (i == 1), true) {
			multi = i == 1
		}
		u.Tip(id+"t"+itoa(i), br, tips[i])
	}
	return multi
}

// welcomeDialog: shown at the first start – tutorial, help or an empty game, in hires or multicolour.
type welcomeDialog struct{ multi bool }

func (d *welcomeDialog) Title() string          { return "Welcome to " + AppName }
func (d *welcomeDialog) Size(a *App) (int, int) { return 640, 304 }
func (d *welcomeDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	u := &a.ui
	y := r.Y + 4
	y = a.panelText(r.X, y, r.W, "C64 TopDown GM makes complete top view games for the Commodore 64: a map, an action layer, sprites, enemies, story, HUD, sounds and music become a C64 program.", false)
	y += 8
	y = a.panelText(r.X, y, r.W, "First choose the graphics mode of the game. It stays fixed for this game (sprites can be hires or multicolour in both modes):", false)
	y += 6
	d.multi = a.modeButtons("wel_m", r.X, y, r.W, d.multi)
	y += 44
	y = a.panelText(r.X, y, r.W, "New here? The tutorial builds a small game with 6 rooms step by step and shows every function – in the mode chosen above. You can stop it at any time and continue later (menu Help).", false)
	y += 14
	bw := (r.W - 16) / 3
	if u.ButtonEx("wel_tut", gfx.Rect{X: r.X, Y: y, W: bw, H: 34}, "Start the tutorial", true, true) {
		a.closeModal(false)
		mc := d.multi
		a.later(func() { a.startTutorialMode(mc, true) })
	}
	if u.Button("wel_help", gfx.Rect{X: r.X + bw + 8, Y: y, W: bw, H: 34}, "Read the help") {
		a.closeModal(false)
		a.ge.p = game.NewMode(d.multi)
		a.later(func() { a.openHelp("start") })
	}
	if u.Button("wel_new", gfx.Rect{X: r.X + 2*(bw+8), Y: y, W: bw, H: 34}, "Start right away") {
		a.closeModal(false)
		a.ge.p = game.NewMode(d.multi)
		a.updateTitle()
	}
	y += 50
	m.Text(font.UI, r.X, y, T("F1 opens the help at any time · the tutorial is in the Help menu"), th.TextDim)
}

// newGameDialog: a new game – hires or multicolour (at the start and with File → New).
type newGameDialog struct {
	start bool // at the start of the program: "Open a game …" instead of "Cancel"
}

func (d *newGameDialog) Title() string          { return "New game" }
func (d *newGameDialog) Size(a *App) (int, int) { return 560, 182 }
func (d *newGameDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	y := r.Y + 4
	y = a.panelText(r.X, y, r.W, "Which graphics mode should the new game use? It stays fixed for this game. Sprites can be hires or multicolour in both modes.", false)
	y += 10
	bw := (r.W - 8) / 2
	tips := []string{"Characters with 8 × 8 pixels in one colour each – sharp and detailed",
		"Characters with 4 × 8 double-wide pixels in up to 4 colours (background, multicolour 1 and 2, character colour)"}
	for i, l := range []string{"New hires game", "New multicolor game"} {
		br := gfx.Rect{X: r.X + i*(bw+8), Y: y, W: bw, H: 40}
		if u.ButtonEx("ng_m"+itoa(i), br, l, false, true) {
			a.closeModal(false)
			mc := i == 1
			a.later(func() { a.gameNewMode(mc) })
		}
		u.Tip("ng_t"+itoa(i), br, tips[i])
	}
	y += 54
	cr := gfx.Rect{X: r.Right() - 160, Y: y, W: 160, H: 26}
	if d.start {
		if u.Button("ng_open", cr, "Open a game …") {
			a.closeModal(false)
			a.later(a.gameOpen)
		}
	} else if u.Button("ng_cancel", cr, "Cancel") {
		a.closeModal(false)
	}
}
