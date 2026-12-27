package app

import (
	"fmt"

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

// dialogFrame: the height of the title bar and the margins around the content of a dialog.
const dialogFrame = 54

// panelTextH: the height panelText needs for a text.
func panelTextH(w int, s string) int { return len(wrapText(font.UI, T(s), w))*(font.UI.Height+2) + 2 }

var welcomeTexts = []string{
	"C64 TopDown GM makes complete top view games for the Commodore 64: a map, an action layer, sprites, enemies, story, HUD, sounds and music become a C64 program.",
	"First choose the graphics mode of the game. It stays fixed for this game (sprites can be hires or multicolour in both modes):",
	"New here? The tutorial builds a small game with 6 rooms step by step and shows every function – in the mode chosen above. You can stop it at any time and continue later (menu Help).",
}

// welcomeDialog: shown at the first start – tutorial, help or an empty game, in hires or multicolour.
type welcomeDialog struct{ multi bool }

func (d *welcomeDialog) Title() string { return "Welcome to " + AppName }
func (d *welcomeDialog) Size(a *App) (int, int) {
	h := 4 + 8 + 6 + 44 + 14 + 50 + font.UI.Height + 8
	for _, t := range welcomeTexts {
		h += panelTextH(640-32, t)
	}
	return 640, h + dialogFrame
}
func (d *welcomeDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	u := &a.ui
	y := r.Y + 4
	y = a.panelText(r.X, y, r.W, welcomeTexts[0], false)
	y += 8
	y = a.panelText(r.X, y, r.W, welcomeTexts[1], false)
	y += 6
	d.multi = a.modeButtons("wel_m", r.X, y, r.W, d.multi)
	y += 44
	y = a.panelText(r.X, y, r.W, welcomeTexts[2], false)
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
		mc := d.multi
		a.closeModal(false)
		a.later(func() { a.modal = &newGameDialog{multi: mc} })
	}
	y += 50
	m.Text(font.UI, r.X, y, T("F1 opens the help at any time · the tutorial is in the Help menu"), th.TextDim)
}

// newGameDialog: a new game – hires or multicolour, the HUD position and the size of the map in
// rooms (at the start and with File → New). Mode and HUD position stay fixed for the game.
type newGameDialog struct {
	start   bool // at the start of the program: "Open a game …" instead of "Cancel"
	multi   bool
	pos     int
	rx, ry  int
	tpl     int
	scroll  bool
	initted bool
}

func (d *newGameDialog) Title() string          { return "New game" }
func (d *newGameDialog) Size(a *App) (int, int) { return 600, 520 }
func (d *newGameDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	if !d.initted {
		d.initted, d.pos, d.rx, d.ry = true, game.HUDBottom, 3, 2
	}
	x, w := r.X, r.W
	y := r.Y + 4
	y = a.panelText(x, y, w, "Graphics mode and HUD position stay fixed for this game. Sprites can be hires or multicolour in both modes.", false)
	y += 8
	m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, T("Graphics mode"), th.Text)
	y += 22
	d.multi = a.modeButtons("ng_m", x, y, w, d.multi)
	y += 40
	m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, T("HUD position"), th.Text)
	y += 22
	names := []string{"Top (40 × 5)", "Bottom (40 × 5)", "Right (10 × 25)", "Left (10 × 25)"}
	bw := (w - 12) / 4
	for pos, n := range names {
		br := gfx.Rect{X: x + pos*(bw+4), Y: y, W: bw, H: 52}
		if u.ButtonEx("ng_hp"+itoa(pos), br, "", d.pos == pos, true) {
			d.pos = pos
		}
		// a small screen with the HUD
		sr := gfx.Rect{X: br.X + (br.W-40)/2, Y: br.Y + 5, W: 40, H: 25}
		m.Fill(sr, 0x303030)
		hx, hy := game.HUDOrigin(pos)
		hw, hh := game.HUDSize(pos)
		m.Fill(gfx.Rect{X: sr.X + hx, Y: sr.Y + hy, W: hw, H: hh}, 0xE0B040)
		tc := th.Text
		if d.pos == pos {
			tc = 0xFFFFFF
		}
		m.TextC(font.UI, gfx.Rect{X: br.X, Y: br.Y + 32, W: br.W, H: 18}, n, tc)
	}
	y += 60
	fw, fh := game.FieldSize(d.pos)
	m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, T("Size of the map in rooms"), th.Text)
	y += 22
	hw := (w - 8) / 2
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 80, H: 24}, "Across", th.Text)
	d.rx = u.Spinner("ng_rx", gfx.Rect{X: x + 82, Y: y, W: hw - 82, H: 24}, d.rx, 1, maxRoomsAcross, 1, "")
	m.TextL(font.UI, gfx.Rect{X: x + hw + 8, Y: y, W: 80, H: 24}, "Down", th.Text)
	d.ry = u.Spinner("ng_ry", gfx.Rect{X: x + hw + 90, Y: y, W: hw - 82, H: 24}, d.ry, 1, maxRoomsDown, 1, "")
	y += 30
	y = a.panelText(x, y, w, fmt.Sprintf(T("A room is %d × %d characters (the screen beside the HUD); the map has %d × %d characters. The map editor (F9) can add or remove rooms later."), fw, fh, d.rx*fw, d.ry*fh), true)
	y += 6
	if !game.CanScroll(d.pos) {
		d.scroll = false
	}
	sr := gfx.Rect{X: x, Y: y, W: w, H: 20}
	if game.CanScroll(d.pos) {
		d.scroll = u.Checkbox("ng_scroll", sr, "Soft scrolling: the map moves with the player", d.scroll)
		u.Tip("ng_scroll", sr, "Instead of changing the screen at the edge of a room, the map scrolls smoothly in all directions (HUD at the top or the bottom only)")
	} else {
		m.TextL(font.UI, sr, T("Soft scrolling needs the HUD at the top or the bottom."), th.TextDim)
	}
	y += 26
	m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, T("Template"), th.Text)
	y += 22
	tw := (w - 12) / 4
	for t := 0; t < tplCount; t++ {
		br := gfx.Rect{X: x + t*(tw+4), Y: y, W: tw, H: 28}
		if u.ButtonEx("ng_tpl"+itoa(t), br, tplNames[t], d.tpl == t, true) {
			d.tpl = t
		}
		u.Tip("ng_tpl"+itoa(t), br, tplTips[t])
	}
	y += 34
	y = a.panelText(x, y, w, tplTips[d.tpl], true)
	by := r.Bottom() - 34
	if u.ButtonEx("ng_ok", gfx.Rect{X: r.Right() - 340, Y: by, W: 170, H: 30}, "Make the game", true, true) {
		a.closeModal(false)
		mc, pos, rx, ry, tpl, sc := d.multi, d.pos, d.rx, d.ry, d.tpl, d.scroll
		a.later(func() {
			a.gameNewGame(mc, pos, rx, ry)
			a.ge.p.Scroll = sc
			a.gameApplyTemplate(tpl)
		})
	}
	cr := gfx.Rect{X: r.Right() - 160, Y: by, W: 160, H: 30}
	if d.start {
		if u.Button("ng_open", cr, "Open a game …") {
			a.closeModal(false)
			a.later(a.gameOpen)
		}
	} else if u.Button("ng_cancel", cr, "Cancel") {
		a.closeModal(false)
	}
}
