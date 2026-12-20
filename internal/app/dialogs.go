package app

import (
	"c64topdowngm/internal/audio"
	"fmt"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/gfx"
)

// Modal ist ein Dialogfenster innerhalb des Programms.
type Modal interface {
	Title() string
	Size(a *App) (int, int)
	Draw(a *App, r gfx.Rect)
}

type canceler interface{ Cancel(a *App) }

func (a *App) closeModal(cancel bool) {
	a.modalDragging = false
	a.modalTitle = gfx.Rect{}
	if _, ok := a.modal.(*emuDialog); ok {
		audio.Stop()
	}
	if cancel {
		if c, ok := a.modal.(canceler); ok {
			c.Cancel(a)
		}
	}
	a.modal = nil
}

func (a *App) drawModal() {
	th := a.th
	m := a.img
	md := a.modal
	m.ResetClip()
	if _, light := md.(noDimmer); !light {
		m.FillA(gfx.Rect{X: 0, Y: 0, W: a.W, H: a.H}, 0x000000, 90)
	}
	w, h := md.Size(a)
	w = min(w, a.W-16)
	h = min(h, a.H-16)
	r := a.modalRect(md, w, h)
	m.FillA(gfx.Rect{X: r.X + 6, Y: r.Y + 6, W: r.W, H: r.H}, th.Shadow, 90)
	m.Fill(r, th.Panel)
	m.Frame(r, th.PopupBorder)
	tb := gfx.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: 30}
	m.Fill(tb, th.MenuBar)
	m.HLine(tb.X, tb.Right()-1, tb.Bottom(), th.Border)
	m.TextL(font.UIB, gfx.Rect{X: tb.X + 12, Y: tb.Y, W: tb.W - 50, H: tb.H}, gfx.Elide(font.UIB, md.Title(), tb.W-56), th.MenuText)
	xr := gfx.Rect{X: tb.Right() - 30, Y: tb.Y + 3, W: 26, H: 24}
	if a.ui.hover(xr) {
		m.Fill(xr, th.Danger)
	}
	m.TextC(font.UIB, xr, "✕", th.MenuText)
	if c, _ := a.ui.press("modalx", xr, 0); c {
		a.closeModal(true)
		return
	}
	if a.modalDragging {
		dashedFrame(m, r.Inset(-1), th.Accent, th.Panel, int(a.now/80)%8)
		a.needAnim = true
	}
	content := gfx.Rect{X: r.X + 16, Y: tb.Bottom() + 12, W: r.W - 32, H: r.H - tb.H - 24}
	old := m.SetClip(gfx.Rect{X: r.X + 1, Y: tb.Bottom() + 1, W: r.W - 2, H: r.H - tb.H - 2})
	md.Draw(a, content)
	m.SetClip(old)
}

// noDimmer: dialogs that leave the picture undimmed (to watch live changes).
type noDimmer interface{ NoDim() }

// modalRect places a dialog: centered, plus the offset the user dragged it
// to (remembered per dialog type for this session), always kept inside the
// program window. Dragging the title bar moves it, a double-click centers it.
func (a *App) modalRect(md Modal, w, h int) gfx.Rect {
	key := fmt.Sprintf("%T", md)
	if a.modalOff == nil {
		a.modalOff = map[string][2]int{}
	}
	cx, cy := (a.W-w)/2, (a.H-h)/2
	off := a.modalOff[key]
	clampR := func(x, y int) (int, int) {
		return clampI(x, 0, max(0, a.W-w)), clampI(y, 0, max(0, a.H-h))
	}
	x, y := clampR(cx+off[0], cy+off[1])
	title := gfx.Rect{X: x, Y: y, W: w - 34, H: 31}
	a.modalTitle = title
	in := &a.in
	if !a.modalDragging && title.Contains(in.MX, in.MY) && in.Pressed[0] && a.ui.active == "" {
		if in.Double {
			a.modalOff[key] = [2]int{}
			x, y = clampR(cx, cy)
		} else {
			a.modalDragging = true
			a.modalGrab = [2]int{in.MX - x, in.MY - y}
			a.ui.active = "modaldrag"
		}
		in.Pressed[0] = false
	}
	if a.modalDragging {
		if in.Down[0] {
			x, y = clampR(in.MX-a.modalGrab[0], in.MY-a.modalGrab[1])
			a.ui.active = "modaldrag"
		} else {
			a.modalDragging = false
			a.ui.active = ""
		}
		a.modalOff[key] = [2]int{x - cx, y - cy}
		a.modalTitle = gfx.Rect{X: x, Y: y, W: w - 34, H: 31}
	}
	return gfx.Rect{X: x, Y: y, W: w, H: h}
}

// --- Gitter ----------------------------------------------------------------------

type paletteDialog struct {
	orig   int
	scroll int
}

func (d *paletteDialog) Title() string {
	return fmt.Sprintf("Choose palette (%d palettes)", len(c64.Palettes))
}
func (d *paletteDialog) Size(a *App) (int, int) { return 640, min(640, a.H-40) }
func (d *paletteDialog) Cancel(a *App)          { a.setPalette(d.orig) }
func (d *paletteDialog) Key(a *App, k KeyEvent) {
	switch k.Key {
	case KeyUp:
		a.setPalette(max(0, a.palIdx-1))
	case KeyDown:
		a.setPalette(min(len(c64.Palettes)-1, a.palIdx+1))
	case KeyEnter:
		a.closeModal(false)
	}
}
func (d *paletteDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	m.Text(font.UI, r.X, r.Y, "Interpretations of the 16 C64 colors (source: c64gfx.com/palettes).", th.TextDim)
	m.Text(font.UI, r.X, r.Y+16, "The palette only changes the display and PNG export – KLA/PRG stay the same.", th.TextDim)
	lr := gfx.Rect{X: r.X, Y: r.Y + 40, W: r.W, H: r.H - 40 - 40}
	m.Fill(lr, th.PanelAlt)
	m.Frame(lr, th.Border)
	const rh = 28
	total := len(c64.Palettes) * rh
	d.scroll = clampI(d.scroll, 0, max(0, total-lr.H+2))
	if u.hover(lr) && a.in.Wheel != 0 {
		d.scroll = clampI(d.scroll-a.in.Wheel*rh*2, 0, max(0, total-lr.H+2))
	}
	old := m.SetClip(lr.Inset(1))
	sw := 16
	for i, p := range c64.Palettes {
		y := lr.Y + 1 + i*rh - d.scroll
		if y+rh < lr.Y || y > lr.Bottom() {
			continue
		}
		row := gfx.Rect{X: lr.X + 1, Y: y, W: lr.W - 12, H: rh}
		tc := th.Text
		if i == a.palIdx {
			m.Fill(row, th.Accent)
			tc = th.AccentText
		} else if u.hover(row) {
			m.Fill(row, th.BtnHover)
		}
		m.TextL(font.UI, gfx.Rect{X: row.X + 8, Y: row.Y, W: 250, H: rh}, gfx.Elide(font.UI, p.Name, 250), tc)
		for k := 0; k < 16; k++ {
			m.Fill(gfx.Rect{X: row.X + 270 + k*(sw+1), Y: row.Y + 5, W: sw, H: rh - 10}, p.Colors[k])
		}
		if p.Note != "" {
			m.TextL(font.UIB, gfx.Rect{X: row.Right() - 18, Y: row.Y, W: 14, H: rh}, "*", tc)
			u.Tip("paln"+itoa(i), row, p.Note)
		}
		if c, _ := u.press("pal_"+itoa(i), row, 0); c {
			a.setPalette(i)
			if a.in.Double {
				a.closeModal(false)
			}
		}
	}
	m.SetClip(old)
	// Scrollbalken
	if total > lr.H {
		tr := gfx.Rect{X: lr.Right() - 9, Y: lr.Y + 2, W: 6, H: lr.H - 4}
		m.Fill(tr, th.Track)
		thh := max(20, tr.H*lr.H/total)
		ty := tr.Y + (tr.H-thh)*d.scroll/max(1, total-lr.H+2)
		m.Fill(gfx.Rect{X: tr.X, Y: ty, W: tr.W, H: thh}, th.Accent)
	}
	by := r.Bottom() - 28
	m.TextL(font.UI, gfx.Rect{X: r.X, Y: by, W: 300, H: 28}, "Current: "+a.pal.Name, th.Text)
	if u.Button("pal_cancel", gfx.Rect{X: r.Right() - 230, Y: by, W: 110, H: 28}, "Cancel") {
		a.closeModal(true)
		return
	}
	if u.ButtonEx("pal_ok", gfx.Rect{X: r.Right() - 110, Y: by, W: 110, H: 28}, "OK", true, true) {
		a.closeModal(false)
	}
}

// --- Transformieren ------------------------------------------------------------------
