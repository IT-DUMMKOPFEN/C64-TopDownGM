package app

import (
	"fmt"

	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- the check before the export: problems of the game, a click shows the place ---------------------

type checkDialog struct {
	probs  []game.Problem
	export string // "" (only the check) or the kind of export that follows
	scroll int
}

func (d *checkDialog) Title() string          { return "Check the game" }
func (d *checkDialog) Size(a *App) (int, int) { return min(a.W-40, 720), min(a.H-40, 520) }

// problemText: the problem in the language of the app.
func problemText(q game.Problem) string {
	args := make([]any, len(q.Args))
	for i, v := range q.Args {
		if s, ok := v.(string); ok {
			v = T(s)
		}
		args[i] = v
	}
	return fmt.Sprintf(T(q.Text), args...)
}

// gameCheck opens the check; with export set, the export follows on “Export anyway” (or at once without problems).
func (a *App) gameCheck(export string) {
	probs := a.ge.p.Check()
	if len(probs) == 0 {
		if export != "" {
			a.gameDoExport(export)
			return
		}
		a.host.Info(AppName, T("No problems found: the game is ready."))
		return
	}
	a.modal = &checkDialog{probs: probs, export: export}
}

func (d *checkDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	errs := 0
	for _, q := range d.probs {
		if q.Error {
			errs++
		}
	}
	y := a.panelText(r.X, r.Y, r.W, fmt.Sprintf(T("%d problems, %d of them serious. Click a problem with a place to show it on the map."), len(d.probs), errs), true)
	y += 6
	listH := r.H - (y - r.Y) - 40
	lr := gfx.Rect{X: r.X, Y: y, W: r.W, H: listH}
	m.Fill(lr, th.PanelAlt)
	m.Frame(lr, th.Border)
	rowH := 40
	maxScroll := max(0, len(d.probs)*rowH-listH+4)
	if u.hover(lr) && a.in.Wheel != 0 {
		d.scroll -= a.in.Wheel * rowH
	}
	d.scroll = clampI(d.scroll, 0, maxScroll)
	old := m.SetClip(lr.Inset(1))
	for i, q := range d.probs {
		rr := gfx.Rect{X: lr.X + 2, Y: lr.Y + 2 + i*rowH - d.scroll, W: lr.W - 4, H: rowH - 2}
		if rr.Y+rr.H < lr.Y || rr.Y > lr.Y+lr.H {
			continue
		}
		mark, col := "!", th.Accent
		if q.Error {
			mark, col = "×", th.Danger
		}
		if q.X >= 0 && u.hover(rr) {
			m.Fill(rr, th.BtnHover)
			if a.in.Pressed[0] {
				a.gameShowCell(q.X, q.Y)
				a.closeModal(false)
				m.SetClip(old)
				return
			}
		}
		m.TextL(font.UIB, gfx.Rect{X: rr.X + 6, Y: rr.Y, W: 20, H: rr.H}, mark, col)
		txt := problemText(q)
		if q.X >= 0 {
			txt += "  →"
		}
		ly := rr.Y + 2
		for _, ln := range wrapText(font.UI, txt, rr.W-34) {
			m.Text(font.UI, rr.X+28, ly, ln, th.Text)
			ly += font.UI.Height + 2
		}
	}
	m.SetClip(old)
	u.mark("check_list", lr)
	y = r.Y + r.H - 30
	bw := 200
	if d.export != "" {
		br := gfx.Rect{X: r.X + r.W - 2*bw - 8, Y: y, W: bw, H: 28}
		if u.ButtonEx("check_anyway", br, "Export anyway", false, errs == 0 || d.export == "asm") {
			kind := d.export
			a.closeModal(false)
			a.later(func() { a.gameDoExport(kind) })
			return
		}
		u.Tip("check_anyway", br, "Exports the game with the warnings (serious problems must be fixed first)")
	}
	if u.Button("check_close", gfx.Rect{X: r.X + r.W - bw, Y: y, W: bw, H: 28}, "Close") {
		a.closeModal(false)
	}
}

// gameShowCell: the map view at a cell, the cell selected.
func (a *App) gameShowCell(x, y int) {
	e := a.ge
	fw, fh := game.FieldSize(e.p.HUD.Pos)
	nsx, _ := e.p.Sections()
	sx, sy := x/fw, y/fh
	a.roomsShow(sy*nsx + sx)
	e.selX, e.selY = x, y
}
