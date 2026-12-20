package app

import (
	"c64topdowngm/internal/font"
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

// welcomeDialog: shown at the first start – tutorial, help or an empty game.
type welcomeDialog struct{}

func (d *welcomeDialog) Title() string          { return "Welcome to " + AppName }
func (d *welcomeDialog) Size(a *App) (int, int) { return 620, 236 }
func (d *welcomeDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	u := &a.ui
	y := r.Y + 4
	y = a.panelText(r.X, y, r.W, "C64 TopDown GM makes complete top view games for the Commodore 64: a map, an action layer, sprites, enemies, story, HUD, sounds and music become a C64 program.", false)
	y += 6
	y = a.panelText(r.X, y, r.W, "New here? The tutorial builds a small game with 6 rooms step by step and shows every function. You can stop it at any time and continue later (menu Help).", false)
	y += 14
	bw := (r.W - 16) / 3
	if u.ButtonEx("wel_tut", gfx.Rect{X: r.X, Y: y, W: bw, H: 34}, "Start the tutorial", true, true) {
		a.closeModal(false)
		a.later(a.startTutorial)
	}
	if u.Button("wel_help", gfx.Rect{X: r.X + bw + 8, Y: y, W: bw, H: 34}, "Read the help") {
		a.closeModal(false)
		a.later(func() { a.openHelp("start") })
	}
	if u.Button("wel_new", gfx.Rect{X: r.X + 2*(bw+8), Y: y, W: bw, H: 34}, "Start right away") {
		a.closeModal(false)
	}
	y += 50
	m.Text(font.UI, r.X, y, T("F1 opens the help at any time · the tutorial is in the Help menu"), th.TextDim)
}
