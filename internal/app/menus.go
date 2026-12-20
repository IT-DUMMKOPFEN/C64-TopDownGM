package app

import (
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/gfx"
	"strings"
)

// MenuItem ist ein Menüeintrag. Heading = nicht anklickbare Zwischenüberschrift.
type MenuItem struct {
	Label, Key string
	Action     func()
	Check      func() bool
	Enabled    func() bool
	Sep        bool
	Heading    bool
}

type Menu struct {
	Title string
	Items []MenuItem
	x, w  int
}

func sep() MenuItem                       { return MenuItem{Sep: true} }
func head(s string) MenuItem              { return MenuItem{Label: s, Heading: true} }
func item(l, k string, f func()) MenuItem { return MenuItem{Label: l, Key: k, Action: f} }
func check(l, k string, c func() bool, f func()) MenuItem {
	return MenuItem{Label: l, Key: k, Action: f, Check: c}
}

func (a *App) drawMenuBar() {
	th := a.th
	m := a.img
	r := a.menuRect()
	m.Fill(r, th.MenuBar)
	m.HLine(r.X, r.Right()-1, r.Bottom()-1, th.Border)
	// Programmname
	x := r.X + 10
	logo := gfx.Rect{X: x - 1, Y: r.Y + 4, W: 16, H: 16}
	drawLogo(m, logo)
	x += 20
	title := AppName
	if a.menuTitle != "" {
		title = a.menuTitle
	}
	x += m.Text(font.UIB, x, r.Y+(r.H-font.UIB.Height)/2, title, th.MenuText) + 18
	for i, mn := range a.menuList() {
		w := font.UI.Width(mn.Title) + 20
		mr := gfx.Rect{X: x, Y: r.Y, W: w, H: r.H - 1}
		mn.x, mn.w = x, w
		a.ui.mark("menu_"+mn.Title, mr)
		hov := !a.ui.blocked && mr.Contains(a.in.MX, a.in.MY)
		if hov && a.in.Pressed[0] {
			if a.menuOpen == i {
				a.menuOpen = -1
			} else {
				a.menuOpen = i
				a.menuHover = -1
			}
			a.in.Pressed[0] = false
		} else if hov && a.menuOpen >= 0 && a.menuOpen != i {
			a.menuOpen = i
			a.menuHover = -1
		}
		tc := th.MenuText
		if a.menuOpen == i {
			m.Fill(mr, th.MenuSel)
			tc = th.MenuSelText
		} else if hov {
			m.FillA(mr, th.MenuSel, 40)
		}
		m.TextC(font.UI, mr, mn.Title, tc)
		x += w
	}
	// Hilfe-Knopf rechts
	hr := gfx.Rect{X: r.Right() - 30, Y: r.Y + 2, W: 26, H: r.H - 5}
	if a.ui.hover(hr) && a.menuOpen < 0 {
		m.FillA(hr, th.MenuSel, 40)
	}
	drawIcon(m, "help", hr.X+5, hr.Y+2, th.MenuText, th.Accent)
	if c, _ := a.ui.press("helpbtn", hr, 0); c {
		a.openHelp(a.menuHelp)
	}
	a.ui.Tip("helpbtn", hr, "Help (F1)")
	// Seite / Theme-Schalter
	tr := gfx.Rect{X: r.Right() - 60, Y: r.Y + 2, W: 26, H: r.H - 5}
	if a.ui.hover(tr) && a.menuOpen < 0 {
		m.FillA(tr, th.MenuSel, 40)
	}
	drawThemeIcon(m, tr, th.MenuText, th.MenuBar, a.set.Theme == "dark")
	if c, _ := a.ui.press("themebtn", tr, 0); c {
		if a.set.Theme == "dark" {
			a.set.Theme = "light"
		} else {
			a.set.Theme = "dark"
		}
		a.applyTheme()
		a.saveSettings()
	}
	a.ui.Tip("themebtn", tr, "Toggle light / dark")
	// language
	code := strings.ToUpper(a.set.Lang)
	if code == "" {
		code = "EN"
	}
	lr := gfx.Rect{X: tr.X - 34, Y: r.Y + 2, W: 30, H: r.H - 5}
	if a.ui.hover(lr) && a.menuOpen < 0 {
		m.FillA(lr, th.MenuSel, 40)
	}
	m.Frame(gfx.Rect{X: lr.X + 2, Y: lr.Y + 2, W: lr.W - 4, H: lr.H - 4}, th.MenuText)
	m.TextC(font.UIB, lr, code, th.MenuText)
	if c, _ := a.ui.press("langbtn", lr, 0); c && a.modal == nil {
		a.later(func() { a.modal = &langDialog{} })
	}
	a.ui.Tip("langbtn", lr, "Language")
	tr = lr
	if a.menuClose != "" {
		w := font.UI.Width(a.menuClose) + 20
		cr := gfx.Rect{X: tr.X - w - 10, Y: r.Y + 2, W: w, H: r.H - 5}
		if a.ui.ButtonEx("edclose", cr, a.menuClose, true, a.menuOpen < 0) && a.menuCloseFn != nil {
			a.later(a.menuCloseFn)
		}
		a.ui.Tip("edclose", cr, a.menuClose)
	}
}

// menuList is the menu bar of the open editor.
func (a *App) menuList() []*Menu {
	return a.curMenus
}

func drawThemeIcon(m *gfx.Image, r gfx.Rect, c, bg uint32, dark bool) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	if dark {
		circle(m, cx, cy, 6, c)
		circle(m, cx+3, cy-3, 5, bg)
		return
	}
	circleOutline(m, cx, cy, 4, c)
	for _, d := range [8][2]int{{0, -7}, {0, 7}, {-7, 0}, {7, 0}, {5, 5}, {-5, -5}, {5, -5}, {-5, 5}} {
		m.Set(cx+d[0], cy+d[1], c)
		m.Set(cx+d[0]*6/7, cy+d[1]*6/7, c)
	}
}

func circleOutline(m *gfx.Image, cx, cy, r int, c uint32) {
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			d := x*x + y*y
			if d <= r*r && d > (r-1)*(r-1) {
				m.Set(cx+x, cy+y, c)
			}
		}
	}
}

func (a *App) drawMenuDropdown() {
	th := a.th
	m := a.img
	mn := a.menuList()[a.menuOpen]
	f := font.UI
	// Größe
	w := 0
	for _, it := range mn.Items {
		lw := f.Width(it.Label) + 46
		if it.Key != "" {
			lw += f.Width(L(it.Key)) + 30
		}
		if lw > w {
			w = lw
		}
	}
	const ih, sh, hh = 24, 9, 22
	h := 6
	for _, it := range mn.Items {
		switch {
		case it.Sep:
			h += sh
		case it.Heading:
			h += hh
		default:
			h += ih
		}
	}
	x := mn.x
	if x+w > a.W-4 {
		x = a.W - 4 - w
	}
	r := gfx.Rect{X: x, Y: a.menuRect().Bottom() - 1, W: w, H: h}
	m.FillA(gfx.Rect{X: r.X + 4, Y: r.Y + 4, W: r.W, H: r.H}, th.Shadow, 70)
	m.Fill(r, th.Popup)
	m.Frame(r, th.PopupBorder)
	y := r.Y + 3
	clicked := -1
	for i, it := range mn.Items {
		switch {
		case it.Sep:
			m.HLine(r.X+8, r.Right()-9, y+sh/2, th.Border)
			y += sh
			continue
		case it.Heading:
			m.TextL(font.UIB, gfx.Rect{X: r.X + 12, Y: y, W: w - 20, H: hh}, it.Label, th.TextDim)
			y += hh
			continue
		}
		ir := gfx.Rect{X: r.X + 2, Y: y, W: w - 4, H: ih}
		en := it.Enabled == nil || it.Enabled()
		hov := ir.Contains(a.in.MX, a.in.MY)
		tc := th.Text
		kc := th.TextDim
		if hov && en {
			m.Fill(ir, th.MenuSel)
			tc, kc = th.MenuSelText, th.MenuSelText
			if a.in.Released[0] || a.in.Pressed[0] {
				clicked = i
			}
		}
		if !en {
			tc = th.TextDim
		}
		if it.Check != nil && it.Check() {
			// Häkchen
			cx, cy := ir.X+10, ir.Y+ih/2
			for k := 0; k < 3; k++ {
				m.Set(cx+k, cy+k-1, tc)
				m.Set(cx+k, cy+k, tc)
			}
			for k := 0; k < 6; k++ {
				m.Set(cx+3+k, cy+1-k, tc)
				m.Set(cx+3+k, cy-k, tc)
			}
		}
		m.TextL(f, gfx.Rect{X: ir.X + 26, Y: ir.Y, W: ir.W, H: ih}, it.Label, tc)
		if it.Key != "" {
			m.TextR(f, gfx.Rect{X: ir.X, Y: ir.Y, W: ir.W - 12, H: ih}, L(it.Key), kc)
		}
		y += ih
	}
	if clicked >= 0 {
		it := mn.Items[clicked]
		if it.Enabled == nil || it.Enabled() {
			a.menuOpen = -1
			if it.Action != nil {
				it.Action()
			}
		}
		a.in.Pressed[0] = false
		return
	}
	// Klick außerhalb schließt das Menü
	if a.in.Pressed[0] || a.in.Pressed[1] {
		if !r.Contains(a.in.MX, a.in.MY) && !a.menuRect().Contains(a.in.MX, a.in.MY) {
			a.menuOpen = -1
		}
	}
}

// menuRect: the menu bar.
func (a *App) menuRect() gfx.Rect { return gfx.Rect{X: 0, Y: 0, W: a.W, H: edMenuH} }
