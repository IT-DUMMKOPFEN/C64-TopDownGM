package app

import (
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/gfx"
)

// --- Tool buttons (right column of the editors) ---------------------------------------

type toolBtn struct {
	id         string
	icon, alt  string // alt = gefüllte Variante (geteilter Knopf)
	tool, alt2 int
	tip        string
	action     func()
	active     func() bool
	right      func()
	newRow     bool // starts a new row (buttons that belong together stand side by side)
}

func (a *App) toolButton(tb toolBtn, br gfx.Rect) {
	th := a.th
	m := a.img
	selected := false
	if tb.active != nil {
		selected = tb.active()
	}
	cl, held := a.ui.press(tb.id, br, 0)
	cr, _ := a.ui.press(tb.id, br, 1)
	fill := th.Btn
	ic := th.Text
	if selected {
		fill, ic = th.Accent, th.AccentText
	} else if held {
		fill = th.BtnDown
	} else if a.ui.hover(br) {
		fill = th.BtnHover
	}
	if selected {
		m.Fill(br, fill)
		m.Frame(br, th.BtnBorder)
	} else {
		a.ui.bevelBox(br, fill, held)
	}
	ix, iy := br.X+(br.W-16)/2, br.Y+(br.H-16)/2
	if tb.alt != "" {
		drawSplitIcon(m, tb.icon, tb.alt, ix, iy, ic, ic)
		// Diagonale andeuten
		for k := 0; k < 6; k++ {
			m.BlendPix(br.Right()-3-k, br.Y+2+k, ic, 60)
		}
	} else {
		drawIcon(m, tb.icon, ix, iy, ic, th.Accent)
		if selected {
			drawIcon(m, tb.icon, ix, iy, ic, ic)
		}
	}
	a.ui.Tip(tb.id, br, tb.tip)
	if cl && tb.action != nil {
		tb.action()
	}
	if cr && tb.right != nil {
		tb.right()
	}
}

// panelText writes a wrapped (translated) text in a side panel and returns the y below it.
func (a *App) panelText(x, y, w int, s string, dim bool) int {
	c := a.th.Text
	if dim {
		c = a.th.TextDim
	}
	for _, ln := range wrapText(font.UI, T(s), w) {
		a.img.Text(font.UI, x, y, ln, c)
		y += font.UI.Height + 2
	}
	return y + 2
}
