package app

import (
	"fmt"
	"strings"

	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- Short guides: "How do I …?" --------------------------------------------------------------------
//
// A window that stays open while working: an overview with a search, and for every guide a few steps
// with text and a film (film.go) that shows the clicks. The guides themselves: howtos.go.

// howto is one short guide.
type howto struct {
	id       string
	cat      int
	title    [2]string
	sub      [2]string // one line for the overview (and more words to find it by)
	help     string    // help topic with all details
	sections []string  // side panel sections it belongs to (the ? in their headers)
	base     func(de bool) *game.Project
	steps    []howStep
}

// howStep: a step with its film.
type howStep struct {
	text  [2]string
	edit  int      // the editor it happens in (edGame …)
	open  []string // sections that are open
	begin func(g *App)
	ops   []fop
	check func(p *game.Project) bool // the state after it (tested)
}

const (
	edGame = iota
	edMap
	edPet
	edSpr
	edDlg // the PETSCII editor with the box of the dialogs
)

var howCats = [][2]string{
	{"First steps", "Erste Schritte"},
	{"Building rooms", "Räume bauen"},
	{"Doors and objects", "Türen und Gegenstände"},
	{"Story and dialogs", "Story und Dialoge"},
	{"Player and enemies", "Spieler und Gegner"},
	{"Display, sound, finishing", "Anzeige, Ton, Fertigstellen"},
}

type howWin struct {
	id     string // the guide shown ("" overview)
	step   int
	film   *film
	snaps  []*game.Project // the example before every step
	paused bool
	hold   int
	last   int64
	small  bool
	fold   bool

	rect         gfx.Rect
	off          [2]int
	drag         bool
	grabX, grabY int
	search       *textField
	scroll       int
	listH        int

	// "Guide me": the places of the step marked in the user's own game
	guide   []string
	guideAt int
}

func howtoByID(id string) *howto {
	l := howtos()
	for i := range l {
		if l[i].id == id {
			return &l[i]
		}
	}
	return nil
}

// howtoForSection: the guide the ? in the header of a section opens ("" none).
var howSection map[string]string

func howtoForSection(key string) string {
	if howSection == nil {
		howSection = map[string]string{}
		for _, h := range howtos() {
			for _, s := range h.sections {
				if howSection[s] == "" {
					howSection[s] = h.id
				}
			}
		}
	}
	return howSection[key]
}

// openHowto opens the window with a guide ("" the overview).
func (a *App) openHowto(id string) {
	if a.ghost {
		return
	}
	if a.how == nil {
		a.how = &howWin{search: &textField{maxLen: 40}, small: a.W < 1200 || a.H < 740}
	}
	a.how.fold = false
	a.menuOpen = -1
	a.howShow(id, 0)
}

func (a *App) howShow(id string, step int) {
	w := a.how
	if id != w.id {
		w.snaps = nil
		w.scroll = 0
	}
	w.id, w.step, w.film, w.paused, w.hold, w.guide = id, step, nil, false, 0, nil
	w.search.focus = false
	if id == "" {
		return
	}
	h := howtoByID(id)
	if h == nil {
		w.id = ""
		return
	}
	w.film = a.howFilm(h, step)
	w.last = a.now
}

// howFilm: a new film for a step; the steps before it are done at once.
func (a *App) howFilm(h *howto, step int) *film {
	w := a.how
	if len(w.snaps) == 0 {
		w.snaps = []*game.Project{h.base(lang() == 1)}
	}
	for len(w.snaps) <= step {
		f := a.stepFilm(h, len(w.snaps)-1, w.snaps[len(w.snaps)-1])
		f.run()
		w.snaps = append(w.snaps, f.result())
	}
	return a.stepFilm(h, step, w.snaps[step])
}

// stepFilm: the film of one step, from the example p.
func (a *App) stepFilm(h *howto, step int, p *game.Project) *film {
	s := &h.steps[step]
	g := a.newGhost(p.Clone())
	g.now = 1 << 20
	g.collapsed = map[string]bool{}
	for _, k := range filmSections {
		g.collapsed[k] = true
	}
	for _, k := range s.open {
		g.collapsed[k] = false
	}
	g.Frame()
	switch s.edit {
	case edMap:
		g.gameEditMap()
	case edPet:
		g.gameEditHUD()
	case edSpr:
		g.gameEditSprites()
	case edDlg:
		g.openPetArea(true)
	}
	g.Frame()
	if s.begin != nil {
		s.begin(g)
	}
	g.Frame()
	return newFilm(g, s.ops)
}

// result: the example after the film.
func (f *film) result() *game.Project {
	f.g.gameLinkSyncAll()
	return f.g.ge.p.Clone()
}

// the sections of the panels, all folded in at the start of a film
var filmSections = []string{"ge.Game", "ge.Memory", "ge.Props", "ge.Act", "ge.Sprites", "ge.Figures", "ge.Story", "ge.Dialog",
	"ge.Pick", "ge.Sounds", "ge.Media", "ge.Build", "ge.HUDPos", "ge.HUDFields", "ge.HUDChars", "ge.HUDSec",
	"mp.Char", "mp.Pen", "mp.Set", "mp.Rooms", "mp.Preview", "mp.Auto", "mp.Blocks", "mp.BlockEd", "mp.Map", "mp.BG", "mp.Border",
	"spr.Sprite", "spr.Edit", "spr.Preview", "spr.Anim", "spr.Test", "spr.Sprites", "spr.Colors"}

// howBlocks: the mouse is over the window (the editor below ignores it).
func (a *App) howBlocks() bool {
	return a.how != nil && a.modal == nil && a.menuOpen < 0 && (a.how.drag || a.how.rect.Contains(a.in.MX, a.in.MY))
}

// howKeys: keys typed into the search do not reach the editor.
func (a *App) howKeys() {
	for i, k := range a.in.Keys { // F12: the short guides from every editor
		if k.Key == KeyF12 && a.modal == nil && a.menuOpen < 0 && !a.ghost {
			a.in.Keys = append(a.in.Keys[:i:i], a.in.Keys[i+1:]...)
			if a.how == nil {
				a.openHowto("")
			} else {
				a.how.fold = !a.how.fold
			}
			break
		}
	}
	w := a.how
	if w == nil || w.fold || a.modal != nil || a.menuOpen >= 0 {
		return
	}
	if a.in.Pressed[0] && !w.rect.Contains(a.in.MX, a.in.MY) {
		w.search.focus = false
	}
	if w.id != "" || !w.search.focus {
		return
	}
	for _, r := range a.in.Chars {
		w.search.Char(r)
	}
	for _, k := range a.in.Keys {
		if k.Key == KeyEsc {
			w.search.Set("")
			w.search.focus = false
			continue
		}
		w.search.Key(k)
	}
	a.in.Chars, a.in.Keys = nil, nil
}

// howFrame draws the window and its marks over the editor.
func (a *App) howFrame() {
	w := a.how
	if w == nil {
		return
	}
	if a.modal != nil || a.menuOpen >= 0 {
		w.last = a.now
		return
	}
	a.howMarks()
	m := a.img
	th := a.th
	u := &a.ui
	old := m.SetClip(gfx.Rect{X: 0, Y: 0, W: a.W, H: a.H})
	defer m.SetClip(old)

	vw, vh := filmViewW, filmViewH
	if w.small {
		vw, vh = 448, 280
	}
	if vh > a.H-300 {
		vh = max(160, a.H-300)
		vw = vh * 8 / 5
	}
	ww := vw + 28
	h := howtoByID(w.id)
	var text []string
	lh := font.UI.Height + 3
	wh := min(a.H-edMenuH-edStatusH-16, 560)
	if h != nil {
		text = wrapText(font.UI, h.steps[w.step].text[lang()], ww-28)
		wh = 28 + 34 + vh + 12 + len(text)*lh + 10 + 34 + 34
	}
	if w.fold {
		wh = 28
	}
	x := clampI(a.W-370-ww+w.off[0], 0, max(0, a.W-ww))
	y := clampI(edMenuH+10+w.off[1], edMenuH, max(edMenuH, a.H-wh))
	r := gfx.Rect{X: x, Y: y, W: ww, H: wh}
	w.rect = r
	m.FillA(gfx.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W, H: r.H}, 0, 70)
	m.Fill(r, th.Panel)
	m.Frame(r, th.Accent)
	m.Frame(r.Inset(1), th.Accent)
	bar := gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: 28}
	m.Fill(bar, th.Accent)
	head := T("Short guides")
	if h != nil {
		head = h.title[lang()]
	}
	tr.off++
	m.TextL(font.UIB, gfx.Rect{X: bar.X + 10, Y: bar.Y, W: bar.W - 110, H: bar.H}, gfx.Elide(font.UIB, head, bar.W-110), th.AccentText)
	tr.off--
	btn := func(id, sym, tip string, k int) bool {
		br := gfx.Rect{X: bar.Right() - 28*k, Y: bar.Y + 3, W: 24, H: 22}
		c, _ := u.press(id, br, 0)
		m.TextC(font.UIB, br, sym, th.AccentText)
		u.Tip(id, br, tip)
		return c
	}
	if btn("how_close", "×", "Close the short guides", 1) {
		a.later(func() { a.how = nil })
	}
	sym := "–"
	if w.fold {
		sym = "+"
	}
	if btn("how_fold", sym, "Fold / unfold the window", 2) {
		w.fold = !w.fold
	}
	if btn("how_size", "", "Large or small picture", 3) {
		w.small = !w.small
	}
	sr := gfx.Rect{X: bar.Right() - 28*3 + 4, Y: bar.Y + 8, W: 16, H: 12}
	m.Frame(sr, th.AccentText)
	if w.small {
		m.Fill(gfx.Rect{X: sr.X, Y: sr.Y + 5, W: 9, H: 7}, th.AccentText)
	} else {
		m.Fill(sr.Inset(2), th.AccentText)
	}
	in := &a.in
	if in.Pressed[0] && bar.Contains(in.MX, in.MY) && in.MX < bar.Right()-86 {
		w.drag, w.grabX, w.grabY = true, in.MX-r.X, in.MY-r.Y
	}
	if w.drag {
		if in.Down[0] {
			w.off = [2]int{in.MX - w.grabX - (a.W - 370 - ww), in.MY - w.grabY - (edMenuH + 10)}
		} else {
			w.drag = false
		}
	}
	dt := int(clampI(int(a.now-w.last), 0, 80))
	w.last = a.now
	if w.fold {
		return
	}
	if h == nil {
		a.howList(gfx.Rect{X: r.X + 14, Y: bar.Bottom() + 10, W: r.W - 28, H: r.Bottom() - bar.Bottom() - 20})
		return
	}
	a.needAnim = true
	a.howGuide(h, r, bar.Bottom(), vw, vh, dt, text, lh)
}

// howList: the overview.
func (a *App) howList(r gfx.Rect) {
	w := a.how
	m := a.img
	th := a.th
	u := &a.ui
	l := lang()
	m.TextL(font.UI, gfx.Rect{X: r.X, Y: r.Y, W: 70, H: 26}, "Search", th.Text)
	w.search.Draw(a, "how_search", gfx.Rect{X: r.X + 72, Y: r.Y, W: r.W - 72, H: 26})
	find := strings.Fields(strings.ToLower(w.search.String()))
	lr := gfx.Rect{X: r.X, Y: r.Y + 34, W: r.W, H: r.H - 34}
	m.Fill(lr, th.PanelAlt)
	m.Frame(lr, th.Border)
	if u.hover(lr) && a.in.Wheel != 0 && !u.wheelUsed {
		w.scroll -= a.in.Wheel * 60
		u.wheelUsed = true
	}
	w.scroll = clampI(w.scroll, 0, max(0, w.listH-lr.H+8))
	old := m.SetClip(lr.Inset(1))
	tr.off++
	y0 := lr.Y + 6 - w.scroll
	y := y0
	n := 0
	cat := -1
	for _, h := range howtos() {
		if !h.matches(find) {
			continue
		}
		n++
		if h.cat != cat {
			cat = h.cat
			m.TextL(font.UIB, gfx.Rect{X: lr.X + 10, Y: y + 2, W: lr.W - 20, H: 24}, howCats[cat][l], th.TextDim)
			y += 26
		}
		ir := gfx.Rect{X: lr.X + 4, Y: y, W: lr.W - 16, H: 40}
		tc, dc := th.Text, th.TextDim
		if u.hover(ir) && lr.Contains(a.in.MX, a.in.MY) {
			m.Fill(ir, th.Accent)
			tc, dc = th.AccentText, th.AccentText
		}
		filmIcon(m, ir.X+10, ir.Y+12, dc)
		m.TextL(font.UIB, gfx.Rect{X: ir.X + 38, Y: ir.Y + 2, W: ir.W - 40, H: 19}, h.title[l], tc)
		m.TextL(font.UI, gfx.Rect{X: ir.X + 38, Y: ir.Y + 19, W: ir.W - 40, H: 18}, gfx.Elide(font.UI, h.sub[l], ir.W-44), dc)
		if lr.Contains(a.in.MX, a.in.MY) {
			if c, _ := u.press("how_i_"+h.id, ir, 0); c {
				id := h.id
				a.later(func() { a.howShow(id, 0) })
			}
		}
		y += 42
	}
	tr.off--
	if n == 0 {
		m.TextL(font.UI, gfx.Rect{X: lr.X + 12, Y: y + 4, W: lr.W - 20, H: 24}, "Nothing found – try another word.", th.TextDim)
	}
	m.SetClip(old)
	w.listH = y - y0 + 6
	if w.listH > lr.H {
		t := gfx.Rect{X: lr.Right() - 8, Y: lr.Y + 4, W: 5, H: lr.H - 8}
		m.Fill(t, th.Track)
		k := max(24, t.H*lr.H/w.listH)
		m.Fill(gfx.Rect{X: t.X, Y: t.Y + (t.H-k)*w.scroll/max(1, w.listH-lr.H+8), W: t.W, H: k}, th.Accent)
	}
}

// matches: every word is in the title, the line below it or a text of its steps.
func (h *howto) matches(words []string) bool {
	if len(words) == 0 {
		return true
	}
	var b strings.Builder
	l := lang()
	b.WriteString(h.title[l] + " " + h.sub[l] + " " + howCats[h.cat][l])
	for _, s := range h.steps {
		b.WriteString(" " + s.text[l])
	}
	t := strings.ToLower(b.String())
	for _, w := range words {
		if !strings.Contains(t, w) {
			return false
		}
	}
	return true
}

func filmIcon(m *gfx.Image, x, y int, c uint32) {
	m.Frame(gfx.Rect{X: x, Y: y, W: 18, H: 14}, c)
	for i := 0; i < 4; i++ {
		m.Fill(gfx.Rect{X: x + 2 + i*4, Y: y + 2, W: 2, H: 2}, c)
		m.Fill(gfx.Rect{X: x + 2 + i*4, Y: y + 10, W: 2, H: 2}, c)
	}
	m.Fill(gfx.Rect{X: x + 1, Y: y + 5, W: 16, H: 4}, c)
}

// howGuide: one step with its film.
func (a *App) howGuide(h *howto, r gfx.Rect, y, vw, vh, dt int, text []string, lh int) {
	w := a.how
	m := a.img
	th := a.th
	u := &a.ui
	s := &h.steps[w.step]
	// overview, the steps as numbers
	y += 6
	if u.Button("how_all", gfx.Rect{X: r.X + 14, Y: y, W: 110, H: 24}, "All guides") {
		a.later(func() { a.howShow("", 0) })
	}
	n := len(h.steps)
	for i := range h.steps {
		br := gfx.Rect{X: r.Right() - 14 - (n-i)*30, Y: y, W: 26, H: 24}
		if u.ButtonEx("how_s"+itoa(i), br, itoa(i+1), i == w.step, true) && i != w.step {
			i := i
			a.later(func() { a.howShow(h.id, i) })
		}
	}
	m.TextR(font.UI, gfx.Rect{X: r.X + 130, Y: y, W: r.W - 14 - 130 - n*30 - 8, H: 24}, "Step", th.TextDim)
	y += 28
	// the film
	vr := gfx.Rect{X: r.X + 14, Y: y, W: vw, H: vh}
	f := w.film
	if f != nil {
		if !w.paused {
			f.step(dt)
			f.camera(dt, vw, vh)
			if f.done {
				if w.hold += dt; w.hold > 2200 {
					w.film, w.hold = a.howFilm(h, w.step), 0
				}
			}
		}
		f.draw(m, vr, th)
		if f.done {
			filmBadge(m, vr, T("From the beginning …"))
		}
	}
	m.Frame(vr.Inset(-1), th.Border)
	if c, _ := u.press("how_film", vr, 0); c {
		w.paused = !w.paused
	}
	u.Tip("how_film", vr, "Click: pause / go on")
	if w.paused {
		m.FillA(vr, 0, 90)
		cx, cy := vr.X+vr.W/2, vr.Y+vr.H/2
		circle(m, cx, cy, 30, 0xFFFFFF)
		for i := 0; i < 22; i++ {
			m.VLine(cx-8+i, cy-14+i*14/22, cy+14-i*14/22, 0x202028)
		}
	}
	y += vh + 2
	pr := gfx.Rect{X: vr.X, Y: y, W: vr.W, H: 4}
	m.Fill(pr, th.Track)
	if f != nil {
		m.Fill(gfx.Rect{X: pr.X, Y: pr.Y, W: int(float64(pr.W) * f.progress()), H: 4}, th.Accent)
	}
	y += 10
	tr.off++
	for _, ln := range text {
		m.Text(font.UI, r.X+14, y, ln, th.Text)
		y += lh
	}
	tr.off--
	y += 8
	// what one can do
	bw := (r.W - 28 - 8) / 3
	bx := func(i int) gfx.Rect { return gfx.Rect{X: r.X + 14 + i*(bw+4), Y: y, W: bw, H: 26} }
	if u.ButtonEx("how_where", bx(0), "Show me where", w.guide != nil, true) {
		if w.guide != nil {
			w.guide = nil
		} else {
			a.later(func() { a.howWhere(s) })
		}
	}
	u.Tip("how_where", bx(0), "Marks the places of this step one after the other in your own game")
	if u.Button("how_open", bx(1), "Open this example") {
		a.later(func() { a.howOpen(h) })
	}
	u.Tip("how_open", bx(1), "Opens the finished example of this guide, to try it and take it apart")
	if u.Button("how_help", bx(2), "More in the help") {
		a.openHelp(h.help)
	}
	y += 32
	if u.ButtonEx("how_prev", bx(0).AtY(y), "◀ Back", false, w.step > 0) && w.step > 0 {
		a.later(func() { a.howShow(h.id, w.step-1) })
	}
	if u.Button("how_again", bx(1).AtY(y), "Play it again") {
		a.later(func() { a.howShow(h.id, w.step) })
	}
	if w.step < n-1 {
		if u.ButtonEx("how_next", bx(2).AtY(y), "Next ▶", true, true) {
			a.later(func() { a.howShow(h.id, w.step+1) })
		}
	} else if u.Button("how_done", bx(2).AtY(y), "All guides") {
		a.later(func() { a.howShow("", 0) })
	}
}

// howOpen opens the finished example in the game editor.
func (a *App) howOpen(h *howto) {
	n := len(h.steps)
	a.howFilm(h, n-1)
	f := a.stepFilm(h, n-1, a.how.snaps[n-1])
	f.run()
	a.howEditor(edGame)
	if !a.gameAskSave() {
		return
	}
	e := a.ge
	e.p, e.path, e.dirty, e.selX = f.result(), "", false, -1
	e.storyFor, e.nameFor = -1, -1
	e.view, e.sx, e.sy, e.zoom = 0, 0, 0, 2
	e.undo, e.redo = nil, nil
	e.gen++
	a.setStatus(fmt.Sprintf(T("Example opened: %s"), h.title[lang()]))
}

// howEditor goes to an editor of the user's own game.
func (a *App) howEditor(ed int) {
	open := edGame
	switch {
	case a.mp != nil && a.mp.open:
		open = edMap
	case a.pet != nil && a.pet.open:
		open = edPet
	case a.spr != nil && a.spr.open:
		open = edSpr
	case a.fnt != nil && a.fnt.open:
		a.closeFontEditor()
	}
	if open == ed {
		return
	}
	switch open {
	case edMap:
		a.closeMapEditor()
	case edPet:
		a.closePetscii()
	case edSpr:
		a.closeSprites()
	}
	switch ed {
	case edMap:
		a.gameEditMap()
	case edPet:
		a.gameEditHUD()
	case edDlg:
		a.openPetArea(true)
	case edSpr:
		a.gameEditSprites()
	}
}

// howWhere marks the widgets of a step in the program, one after the other.
func (a *App) howWhere(s *howStep) {
	a.howEditor(s.edit)
	if a.collapsed == nil {
		a.collapsed = map[string]bool{}
	}
	for _, k := range s.open {
		a.collapsed[k] = false
	}
	if s.edit == edGame && a.ge != nil {
		a.ge.view = 0
		for _, k := range s.open {
			if strings.HasPrefix(k, "ge.HUD") {
				a.ge.view = 1
			}
		}
	}
	w := a.how
	w.guide, w.guideAt = []string{}, 0
	for _, o := range s.ops {
		if (o.kind == fTo || o.kind == fSlide) && (len(w.guide) == 0 || w.guide[len(w.guide)-1] != o.id) {
			w.guide = append(w.guide, o.id)
		}
	}
	if len(w.guide) == 0 {
		w.guide = nil
		if len(s.open) > 0 {
			w.guide = []string{"esec_" + s.open[0]}
		} else {
			a.setStatus(T("This step has nothing to mark in the window"))
		}
	}
}

// howMarks: the ring of "Show me where"; a click on it leads to the next place.
func (a *App) howMarks() {
	w := a.how
	if w.guide == nil {
		return
	}
	a.needAnim = true
	for i := w.guideAt; i < len(w.guide); i++ { // (places that are not there now are left out)
		mk, ok := a.ui.marks[w.guide[i]]
		if !ok {
			continue
		}
		r := mk.r
		if mk.panel != "" && (r.Y < mk.clip.Y || r.Y+min(r.H, 40) > mk.clip.Bottom()) {
			old := a.edScroll[mk.panel]
			a.edScroll[mk.panel] = old + r.Y - mk.clip.Y - mk.clip.H/3
			return
		}
		m := a.img
		old := m.SetClip(gfx.Rect{X: 0, Y: 0, W: a.W, H: a.H})
		al := 120 + int(120*a.tutPulse())
		for k := 0; k < 3; k++ {
			m.FrameA(r.Inset(-2-k), 0xFF3070, al)
		}
		m.SetClip(old)
		if a.in.Pressed[0] && r.Contains(a.in.MX, a.in.MY) && !w.rect.Contains(a.in.MX, a.in.MY) {
			w.guideAt = i + 1
			if w.guideAt >= len(w.guide) {
				w.guide = nil
			}
		}
		return
	}
	if w.guideAt > 0 {
		w.guide = nil
	}
}

// howtoLinks: the guides that belong to a help topic, as lines for the top of its page.
func howtoLinks(topic string) string {
	s := ""
	for _, h := range howtos() {
		if h.help == topic {
			s += "@howto " + h.id + "\n"
		}
	}
	if s != "" {
		s += "\n"
	}
	return s
}
