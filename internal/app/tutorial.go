package app

import (
	"fmt"
	"math"
	"strings"

	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- The interactive tutorial ---------------------------------------------------------------------
//
// A window over the map leads step by step through making "PIXEL QUEST", a game of six rooms,
// and through every function of the program. Each step says what to do, marks the place on the
// screen (a button, a section, map cells), ticks itself off when it is done and can do the work
// itself ("Show me"). The step reached is kept in the settings, so the tutorial can go on later.

type tutStep struct {
	title, text [2]string // English, German
	target      string    // widget to mark ("" none)
	targetFn    func(a *App) string
	section     string   // side panel section to open
	cells       [][2]int // map cells to mark
	view        int      // 1: game editor view "map", 2: "screen with HUD" (0: leave)
	figure      int      // figure to choose in "Player, enemies, shots" (0: leave, 1 player, 2… enemies, 7 shot)
	story       int      // story point to choose in "Story and dialogs" (0: leave)
	pick        int      // replacement character to choose (0: leave, 1 energy, 2 life, 3 door)
	enter       func(a *App)
	done        func(a *App) bool
	show        func(a *App)
	noAuto      bool // not done by itself when skipped (test, editors, save, export)
}

type tutorial struct {
	steps  []tutStep
	cur    int
	rect   gfx.Rect // the window (last frame)
	off    [2]int   // moved by the user
	drag   bool
	grabX  int
	grabY  int
	min    bool // folded to the title bar
	flags  map[string]bool
	tests0 int // tests and exports when the step began
	expo0  int
	start  int64
}

func lang() int {
	if tr.lang == "de" {
		return 1
	}
	return 0
}

// startTutorial starts the tutorial (goes on where it stopped, else in the mode of the game).
func (a *App) startTutorial() {
	if a.tut != nil {
		return
	}
	mc := a.ge.p.Map.Multi
	if a.set.TutorialStep > 0 {
		mc = a.set.TutorialMC
	}
	a.startTutorialMode(mc, false)
}

// startTutorialMode: the tutorial of a hires or multicolour game (fresh: from the beginning).
func (a *App) startTutorialMode(mc, fresh bool) {
	if fresh {
		a.tut = nil
		a.set.TutorialStep = 0
	}
	if a.tut != nil {
		return
	}
	if mc != a.set.TutorialMC {
		a.set.TutorialStep = 0
	}
	a.set.TutorialMC = mc
	tutMode = mc
	cont := a.set.TutorialStep > 0 && a.tutIsMap()
	if !cont {
		if !a.gameAskSave() {
			return
		}
		e := a.ge
		e.push()
		e.p, e.path, e.dirty, e.selX = game.NewMode(mc), "", false, -1
		e.storyFor, e.nameFor = -1, -1
		e.view, e.tool, e.zoom, e.sx, e.sy = 0, gePaint, 2, 0, 0
		e.gen++
		a.set.TutorialStep = 0
	}
	a.tut = &tutorial{steps: tutSteps(), flags: map[string]bool{}}
	a.tutGo(clampI(a.set.TutorialStep, 0, len(a.tut.steps)-1))
}

func (a *App) stopTutorial() {
	if a.tut == nil {
		return
	}
	a.set.TutorialStep = a.tut.cur
	if a.tut.cur >= len(a.tut.steps)-1 {
		a.set.TutorialStep = 0
	}
	a.saveSettings()
	a.tut = nil
	a.setStatus(T("Tutorial closed – Help → Tutorial goes on where you stopped"))
}

func (a *App) tutGo(i int) {
	t := a.tut
	i = clampI(i, 0, len(t.steps)-1)
	a.tutCatchUp(i)
	t.cur = i
	a.set.TutorialStep = t.cur
	a.saveSettings()
	s := &t.steps[t.cur]
	e := a.ge
	t.tests0, t.expo0, t.start = e.tests, e.exports, a.now
	if s.view > 0 && !a.otherEditorOpen() {
		e.view = s.view - 1
	}
	if s.section != "" {
		if a.collapsed == nil {
			a.collapsed = map[string]bool{}
		}
		a.collapsed[s.section] = false
	}
	if s.figure > 0 {
		e.figure = s.figure - 1
	}
	if s.story > 0 {
		e.storyN, e.storyFor = s.story-1, -1
	}
	if s.pick > 0 {
		e.pickFor = s.pick - 1
	}
	if len(s.cells) > 0 {
		a.tutShowCells(s.cells)
	}
	if s.enter != nil {
		s.enter(a)
	}
}

// tutCatchUp does the work of the steps before step i that were skipped ("Next" without doing
// them), so the game is always complete up to the current step: the map, the sprites, the
// figures … Without it a skipped "Load the map" left every later step without graphics.
func (a *App) tutCatchUp(i int) {
	t := a.tut
	n := 0
	for j := 0; j < i && j < len(t.steps); j++ {
		s := &t.steps[j]
		if s.noAuto || s.show == nil || s.done == nil || s.done(a) {
			continue
		}
		s.show(a)
		n++
	}
	if n > 0 {
		a.ge.gen++
		a.ge.storyFor, a.ge.nameFor = -1, -1
		a.setStatus(fmt.Sprintf(T("The tutorial has done %d skipped steps for you"), n))
	}
}

// tutShowCells moves the map view so that the cells are visible.
func (a *App) tutShowCells(cells [][2]int) {
	e := a.ge
	x0, y0, x1, y1 := cells[0][0], cells[0][1], cells[0][0], cells[0][1]
	for _, c := range cells {
		x0, y0 = min(x0, c[0]), min(y0, c[1])
		x1, y1 = max(x1, c[0]), max(y1, c[1])
	}
	if e.zoom < 2 {
		e.zoom = 2 // marked cells must be easy to hit
	}
	z := e.zoom
	vw, vh := e.canvas.W/z, e.canvas.H/z
	if vw <= 0 {
		return
	}
	cx, cy := (x0+x1+1)*4, (y0+y1+1)*4
	if x0*8 < e.sx || (x1+1)*8 > e.sx+vw || y0*8 < e.sy || (y1+1)*8 > e.sy+vh-140/z {
		e.sx, e.sy = cx-vw/2, cy-(vh-140/z)/2
		e.clampView()
	}
}

// tutBlocks reports whether the mouse is over the tutorial window (the editors then ignore it).
func (a *App) tutBlocks() bool {
	return a.tut != nil && a.modal == nil && a.tut.rect.Contains(a.in.MX, a.in.MY)
}

// tutorialFrame draws the marks and the window of the tutorial (after the editor).
func (a *App) tutorialFrame() {
	t := a.tut
	if t == nil {
		return
	}
	a.needAnim = true
	s := &t.steps[t.cur]
	done := s.done != nil && s.done(a)
	if s.done != nil && !t.flags[fmt.Sprint("done", t.cur)] && done {
		t.flags[fmt.Sprint("done", t.cur)] = true
	}
	if a.modal != nil {
		return // dialogs (the game test, the help …) come first
	}
	a.tutMarks(s)
	a.tutWindow(s, done)
}

// tutPulse: 0..1, for the blinking marks.
func (a *App) tutPulse() float64 {
	return 0.5 + 0.5*math.Sin(float64(a.now%1200)/1200*2*math.Pi)
}

func (a *App) tutMarks(s *tutStep) {
	m := a.img
	col := uint32(0xFF3070)
	alpha := 120 + int(120*a.tutPulse())
	ring := func(r gfx.Rect) {
		for i := 0; i < 3; i++ {
			m.FrameA(r.Inset(-2-i), col, alpha)
		}
	}
	target := s.target
	if s.targetFn != nil {
		target = s.targetFn(a)
	}
	if target != "" {
		if mk, ok := a.ui.marks[target]; ok {
			r := mk.r
			// a widget scrolled out of its side panel: scroll it into view
			if mk.panel != "" && !mk.clip.Contains(r.X, r.Y) || mk.panel != "" && !mk.clip.Contains(r.X, r.Bottom()-1) {
				a.edScroll[mk.panel] += r.Y - mk.clip.Y - mk.clip.H/3
			} else {
				old := m.SetClip(gfx.Rect{X: 0, Y: 0, W: a.W, H: a.H})
				ring(r)
				m.SetClip(old)
			}
		}
	}
	e := a.ge
	if len(s.cells) > 0 && !a.otherEditorOpen() && e.view == 0 {
		z := e.zoom
		old := m.SetClip(e.canvas)
		for _, c := range s.cells {
			r := gfx.Rect{X: e.canvas.X + (c[0]*8-e.sx)*z, Y: e.canvas.Y + (c[1]*8-e.sy)*z, W: 8 * z, H: 8 * z}
			m.FillA(r, col, alpha/2)
			m.Frame(r, col)
			// a ring around each place, easy to find on a big map
			for k := 0; k < 2; k++ {
				m.FrameA(r.Inset(-4-k-int(4*a.tutPulse())), col, alpha)
			}
		}
		m.SetClip(old)
	}
}

func (a *App) tutWindow(s *tutStep, done bool) {
	t := a.tut
	m := a.img
	th := a.th
	u := &a.ui
	l := lang()
	w := min(470, a.W-40)
	tr.off++
	text := wrapText(font.UI, s.text[l], w-28)
	tr.off--
	h := 38 + 30 + len(text)*(font.UI.Height+3) + 26 + 42
	if t.min {
		h = 30
	}
	// below in the map area, to the left; can be moved by its title bar
	x := edLeftW + 16 + t.off[0]
	y := a.H - edStatusH - h - 16 + t.off[1]
	if a.ge.view == 1 && a.ge.p.HUD.Pos == game.HUDBottom && !a.otherEditorOpen() {
		y = edMenuH + 16 + t.off[1] // the screen view: keep the HUD below free
	}
	x = clampI(x, 0, a.W-w)
	y = clampI(y, edMenuH, a.H-h)
	r := gfx.Rect{X: x, Y: y, W: w, H: h}
	t.rect = r
	old := m.SetClip(gfx.Rect{X: 0, Y: 0, W: a.W, H: a.H})
	defer m.SetClip(old)
	// shadow and frame
	m.FillA(gfx.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W, H: r.H}, 0, 70)
	m.Fill(r, th.Panel)
	m.Frame(r, th.Accent)
	m.Frame(r.Inset(1), th.Accent)
	bar := gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: 28}
	m.Fill(bar, th.Accent)
	head := fmt.Sprintf("%s  %d / %d", T("Tutorial"), t.cur+1, len(t.steps))
	m.TextL(font.UIB, gfx.Rect{X: bar.X + 10, Y: bar.Y, W: bar.W - 80, H: bar.H}, head, th.AccentText)
	// fold and close
	fr := gfx.Rect{X: bar.Right() - 56, Y: bar.Y + 3, W: 24, H: 22}
	cr := gfx.Rect{X: bar.Right() - 28, Y: bar.Y + 3, W: 24, H: 22}
	sym := "–"
	if t.min {
		sym = "+"
	}
	if c, _ := u.press("tut_min", fr, 0); c {
		t.min = !t.min
	}
	m.TextC(font.UIB, fr, sym, th.AccentText)
	u.Tip("tut_min", fr, "Fold / unfold the tutorial")
	if c, _ := u.press("tut_close", cr, 0); c {
		a.later(a.stopTutorial)
	}
	m.TextC(font.UIB, cr, "×", th.AccentText)
	u.Tip("tut_close", cr, "Close the tutorial (it goes on later from here)")
	// moving the window
	if a.in.Pressed[0] && bar.Contains(a.in.MX, a.in.MY) && !fr.Contains(a.in.MX, a.in.MY) && !cr.Contains(a.in.MX, a.in.MY) {
		t.drag, t.grabX, t.grabY = true, a.in.MX-t.off[0], a.in.MY-t.off[1]
	}
	if t.drag {
		if a.in.Down[0] {
			t.off = [2]int{a.in.MX - t.grabX, a.in.MY - t.grabY}
		} else {
			t.drag = false
		}
	}
	if t.min {
		return
	}
	// progress
	pr := gfx.Rect{X: r.X + 12, Y: bar.Bottom() + 8, W: r.W - 24, H: 4}
	m.Fill(pr, th.Track)
	m.Fill(gfx.Rect{X: pr.X, Y: pr.Y, W: pr.W * (t.cur + 1) / len(t.steps), H: pr.H}, th.Accent)
	ty := pr.Bottom() + 8
	tr.off++ // the step texts exist in both languages
	m.Text(font.UIB, r.X+14, ty, s.title[l], th.Text)
	ty += font.UIB.Height + 8
	for _, ln := range text {
		m.Text(font.UI, r.X+14, ty, ln, th.Text)
		ty += font.UI.Height + 3
	}
	tr.off--
	ty += 4
	// state of the step
	state, sc := "", th.TextDim
	switch {
	case s.done == nil:
		state = T("Read, then go on with “Next”.")
	case done:
		state, sc = "✓ "+T("Done! Go on with “Next”."), 0x2E9E4F
	default:
		state = T("Do it yourself – or let the program do it: “Show me”.")
	}
	m.Text(font.UI, r.X+14, ty, state, sc)
	// buttons
	by := r.Bottom() - 38
	bw := (r.W - 28 - 12) / 3
	if u.ButtonEx("tut_back", gfx.Rect{X: r.X + 14, Y: by, W: bw, H: 28}, T("◀ Back"), false, t.cur > 0) {
		a.later(func() { a.tutGo(t.cur - 1) })
	}
	if s.show != nil {
		if u.ButtonEx("tut_show", gfx.Rect{X: r.X + 14 + bw + 6, Y: by, W: bw, H: 28}, T("Show me"), false, !done) {
			step := s
			a.later(func() {
				step.show(a)
				a.ge.gen++
			})
		}
	}
	last := t.cur == len(t.steps)-1
	label := T("Next ▶")
	if last {
		label = T("Finish")
	}
	hot := done || s.done == nil
	if hot && a.tutPulse() > 0.5 && !last {
		m.Frame(gfx.Rect{X: r.Right() - 14 - bw - 2, Y: by - 2, W: bw + 4, H: 32}, th.Accent)
	}
	if u.ButtonEx("tut_next", gfx.Rect{X: r.Right() - 14 - bw, Y: by, W: bw, H: 28}, label, hot, true) {
		if last {
			a.later(func() {
				a.set.TutorialStep = 0
				a.saveSettings()
				a.tut = nil
				a.openHelp("start")
			})
		} else {
			a.later(func() { a.tutGo(t.cur + 1) })
		}
	}
}

// --- helpers for the steps ----------------------------------------------------------------------

func tx(en, de string) [2]string { return [2]string{en, de} }

func (a *App) tutAct(x, y int) *game.Action { return a.ge.p.ActionAt(x, y) }

// tutHas: every cell has an action of this kind (and passes ok, when given).
func (a *App) tutHas(cells [][2]int, kind int, ok func(ac *game.Action) bool) bool {
	for _, c := range cells {
		ac := a.tutAct(c[0], c[1])
		if ac == nil || ac.Kind != kind || (ok != nil && !ok(ac)) {
			return false
		}
	}
	return true
}

// tutPut sets actions (one undo step).
func (a *App) tutPut(acts ...game.Action) {
	e := a.ge
	e.push()
	for _, ac := range acts {
		e.p.SetAction(ac)
	}
}

func cellsOf(x0, y0, x1, y1 int) [][2]int {
	var out [][2]int
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			out = append(out, [2]int{x, y})
		}
	}
	return out
}

func actsAt(cells [][2]int, ac game.Action) []game.Action {
	var out []game.Action
	for _, c := range cells {
		a := ac
		a.X, a.Y = c[0], c[1]
		out = append(out, a)
	}
	return out
}

// the tutorial game: places of the actions (map characters; 3 × 2 sections of 40 × 20)
var (
	tutStart1   = [2]int{6, 9}
	tutSage     = [2]int{14, 10}
	tutSign     = cellsOf(62, 14, 63, 15)
	tutSlimesB  = [][2]int{{50, 6}, {70, 14}}
	tutGhostsB  = [][2]int{{56, 16}, {74, 4}}
	tutMiceC    = [][2]int{{86, 16}, {108, 16}}
	tutSlimeC   = [2]int{116, 4}
	tutDoor3    = cellsOf(80, 28, 81, 31)
	tutStory3   = cellsOf(108, 32, 109, 33)
	tutSkels    = [][2]int{{88, 24}, {110, 26}, {96, 34}}
	tutPortal1  = cellsOf(44, 24, 45, 25)
	tutEnemiesE = []game.Action{
		{X: 60, Y: 30, Kind: game.ActEnemy, Enemy: 0, AI: game.AIChase},
		{X: 70, Y: 36, Kind: game.ActEnemy, Enemy: 0, AI: game.AIChase},
		{X: 56, Y: 34, Kind: game.ActEnemy, Enemy: 1, AI: game.AIRandom},
		{X: 72, Y: 24, Kind: game.ActEnemy, Enemy: 2, AI: game.AIWait},
	}
	tutStart2   = [2]int{32, 30}
	tutChest    = cellsOf(20, 26, 21, 27)
	tutDoor4    = cellsOf(6, 28, 9, 29)
	tutPortal2  = cellsOf(4, 24, 5, 25)
	tutEnemiesF = []game.Action{
		{X: 18, Y: 32, Kind: game.ActEnemy, Enemy: 1, AI: game.AIRandom},
		{X: 30, Y: 22, Kind: game.ActEnemy, Enemy: 1, AI: game.AIRandom},
		{X: 12, Y: 34, Kind: game.ActEnemy, Enemy: 0, AI: game.AIChase},
	}
	tutEdgeCells = cellsOf(39, 28, 40, 31)
)

var tutStories = [4][2]string{
	{"WELCOME, HERO! THE KEY OF OUR VILLAGE IS LOST. // GO EAST THROUGH THE FOREST AND READ THE OLD SIGN.",
		"WILLKOMMEN, HELD! DER SCHLUESSEL UNSERES DORFES IST VERLOREN. // GEH NACH OSTEN DURCH DEN WALD UND LIES DAS ALTE SCHILD."},
	{"THE SIGN SAYS: CROSS THE LAKE ON THE BRIDGE AND GO SOUTH TO THE RUINS.",
		"AUF DEM SCHILD STEHT: UEBER DIE BRUECKE AM SEE, DANN NACH SUEDEN ZU DEN RUINEN."},
	{"A VOICE WHISPERS: THE GATE IN THE WEST IS OPEN NOW. // THE PORTAL IN THE DUNGEON LEADS TO THE HALL OF THE KEY.",
		"EINE STIMME FLUESTERT: DAS TOR IM WESTEN IST JETZT OFFEN. // DAS PORTAL IM VERLIES FUEHRT ZUR HALLE DES SCHLUESSELS."},
	{"YOU FOUND THE LOST KEY! // THE GATE OPENS. STEP INTO THE PORTAL TO GO HOME.",
		"DU HAST DEN SCHLUESSEL GEFUNDEN! // DAS TOR GEHT AUF. GEH IN DAS PORTAL, UM HEIMZUKEHREN."},
}

// tutHUD: the HUD of the tutorial game (40 × 5 screen codes and colours, the fields).
func tutHUD() ([]byte, []byte, []game.HUDField) {
	chars := make([]byte, 200)
	cols := make([]byte, 200)
	for i := range chars {
		chars[i], cols[i] = 32, 12
	}
	put := func(x, y int, s string, c byte) {
		for i, r := range s {
			code := byte(r)
			if code >= 64 && code < 96 {
				code -= 64
			}
			chars[y*40+x+i] = code
			cols[y*40+x+i] = c
		}
	}
	for x := 1; x < 39; x++ {
		chars[x], chars[160+x] = 0x40, 0x40
	}
	for y := 1; y < 4; y++ {
		chars[y*40], chars[y*40+39] = 0x5D, 0x5D
	}
	chars[0], chars[39], chars[160], chars[199] = 0x55, 0x49, 0x4A, 0x4B
	put(2, 1, "ENERGY", 7)
	put(20, 1, "SCORE", 7)
	put(2, 2, "LIVES", 7)
	put(20, 2, "STORY", 7)
	put(2, 3, "PIXEL QUEST", 13)
	put(25, 3, "THE LOST KEY", 15)
	fields := []game.HUDField{
		{Kind: game.FieldEnergy, X: 9, Y: 1, Len: 10},
		{Kind: game.FieldScore, X: 26, Y: 1},
		{Kind: game.FieldHearts, X: 9, Y: 2, Len: 5},
		{Kind: game.FieldStory, X: 26, Y: 2},
	}
	return chars, cols, fields
}

func (a *App) tutLoadMap() {
	e := a.ge
	e.push()
	mp := tutMap()
	e.p.Map = mp
	e.p.BG, e.p.Border = mp.BG, mp.Border
	e.p.SetHUDPos(e.p.HUD.Pos)
	nsx, nsy := e.p.Sections()
	e.p.Edges = make([]byte, nsx*nsy)
	e.p.Actions = nil
	e.zoom, e.sx, e.sy = 1, 0, 0
}

func (a *App) tutIsMap() bool {
	d := tutLoad()
	mp := a.ge.p.Map
	return mp.W == d.W && mp.H == d.H && len(mp.Map) == len(d.Map) && int(mp.Map[0]) == d.Map[0] && int(mp.Map[len(mp.Map)-1]) == d.Map[len(d.Map)-1]
}

// tutCharCells: all cells that show the character of cell (x, y).
func (a *App) tutFillKind(cells [][2]int, kind int) {
	e := a.ge
	e.push()
	for _, c := range cells {
		if ac := e.p.ActionAt(c[0], c[1]); ac == nil || ac.Kind == game.ActWall || ac.Kind == game.ActDeath {
			e.p.SetAction(game.Action{X: c[0], Y: c[1], Kind: kind})
		}
	}
}

func (a *App) tutAllKind(cells [][2]int, kind int) bool {
	for _, c := range cells {
		if ac := a.tutAct(c[0], c[1]); ac == nil || ac.Kind != kind {
			return false
		}
	}
	return true
}

// tutTreeCells: the cells of the trees (the first character of the tree tile and its quarters).
func (a *App) tutTreeCells() [][2]int {
	mp := a.ge.p.Map
	c := mp.Map[0] // the top left corner of the map is a tree
	var out [][2]int
	for i, v := range mp.Map {
		if v == c {
			out = append(out, [2]int{i % mp.W, i / mp.W})
		}
	}
	return out
}

func (a *App) tutFigures() {
	a.ge.push()
	tutFiguresOf(a.ge.p)
	a.ge.nameFor = -1
}

func tutFiguresOf(p *game.Project) {
	d := tutLoad()
	set := func(ac *game.Actor, first int) {
		for dir := range ac.Frames {
			ac.Frames[dir] = game.Frames{first, first + 1, first}
		}
	}
	set(&p.Player, d.Figures[0].First)
	p.Player.Name, p.Player.Speed = d.Figures[0].Name, 2
	conf := []struct{ speed, hits, dmg, pts int }{{1, 2, 10, 100}, {1, 1, 6, 150}, {1, 3, 12, 300}, {2, 1, 4, 200}, {1, 1, 0, 0}}
	for i := range p.Enemies {
		f := d.Figures[i+1]
		set(&p.Enemies[i], f.First)
		en := &p.Enemies[i]
		en.Name = f.Name
		en.Speed, en.Hits, en.Damage, en.Points, en.Shoots = conf[i].speed, conf[i].hits, conf[i].dmg, conf[i].pts, i == 2
	}
}

func (a *App) tutFiguresDone() bool {
	p := a.ge.p
	if p.Player.Frames[game.DirStand][0] < 0 {
		return false
	}
	for _, en := range p.Enemies {
		if en.Frames[game.DirStand][0] < 0 {
			return false
		}
	}
	return true
}

// --- the steps --------------------------------------------------------------------------------------

func tutSteps() []tutStep {
	steps := []tutStep{
		{title: tx("Welcome to the tutorial", "Willkommen im Tutorial"),
			text: tx("Together we make “PIXEL QUEST”: a hero, six rooms, five kinds of enemies, a story with four dialogs, doors, a portal and a lost key. On the way you meet every function of the program. All graphics of the tutorial are free to use in your own games. The tutorial has started a new, empty game. Move this window by its title bar; “–” folds it.",
				"Zusammen bauen wir „PIXEL QUEST“: ein Held, sechs Räume, fünf Gegnerarten, eine Story mit vier Dialogen, Türen, ein Portal und ein verlorener Schlüssel. Dabei lernst du alle Funktionen des Programms kennen. Alle Grafiken des Tutorials darfst du frei in eigenen Spielen verwenden. Das Tutorial hat ein neues, leeres Spiel angelegt. Verschiebe dieses Fenster an der Titelleiste; „–“ klappt es ein.")},
		{title: tx("The screen", "Der Bildschirm"), target: "esec_ge.Act",
			text: tx("Middle: the map with the action layer. Left: what you paint – the actions (marked). Right: everything about the game – map, memory, sprites, figures, story, pickups, sounds, pictures, test and export. Far right: the tools. At the top: the menus and the buttons for language, light/dark and help.",
				"In der Mitte: die Karte mit der Aktions-Ebene. Links: was du malst – die Aktionen (markiert). Rechts: alles zum Spiel – Karte, Speicher, Sprites, Figuren, Story, Pickups, Sounds, Bilder, Test und Export. Ganz rechts: die Werkzeuge. Oben: die Menüs und die Knöpfe für Sprache, Hell/Dunkel und Hilfe.")},
		{title: tx("1. Load the map", "1. Die Karte laden"), target: "ge_ctm", section: "ge.Game",
			text: tx("Every game starts with a map from CharPad: “Load map (CharPad .ctm)” (marked) reads a hires .ctm file. For the tutorial the map of PIXEL QUEST is built in – click “Show me” to load it.",
				"Jedes Spiel beginnt mit einer Karte aus CharPad: „Karte laden (CharPad .ctm)“ (markiert) liest eine Hires-.ctm-Datei. Für das Tutorial ist die Karte von PIXEL QUEST eingebaut – klicke auf „Zeig es mir“, um sie zu laden."),
			done: func(a *App) bool { return a.tutIsMap() }, show: (*App).tutLoadMap},
		{title: tx("2. Rooms and sections", "2. Räume und Abschnitte"), view: 1,
			text: tx("The map does not scroll: the game shows it section by section. With the HUD above or below a section is 40 × 20 characters (dashed lines). Our map has 3 × 2 sections – six rooms: village, forest and lake at the top; ruins, dungeon and the hall of the key below. Zoom with + and − (or Ctrl + wheel), move with the middle mouse button or Space + drag. Zoom out to 1× now.",
				"Die Karte scrollt nicht: Das Spiel zeigt sie Abschnitt für Abschnitt. Mit dem HUD oben oder unten ist ein Abschnitt 40 × 20 Zeichen groß (gestrichelte Linien). Unsere Karte hat 3 × 2 Abschnitte – sechs Räume: Dorf, Wald und See oben; Ruinen, Verlies und die Halle des Schlüssels unten. Zoomen mit + und − (oder Strg + Mausrad), verschieben mit der mittleren Maustaste oder Leertaste + Ziehen. Zoome jetzt auf 1×."),
			done: func(a *App) bool { return a.ge.zoom == 1 }, show: func(a *App) { a.ge.zoom, a.ge.sx, a.ge.sy = 1, 0, 0 }},
		{title: tx("3. Walls from a character", "3. Mauern aus einem Zeichen"), target: "ge_sel", view: 1,
			text: tx("Walls stop the player and the enemies. Choose the Select tool (1, marked), click a tree on the map and then “All walls” on the left: every tree becomes a wall at once.",
				"Mauern halten Spieler und Gegner auf. Wähle das Auswahl-Werkzeug (1, markiert), klicke auf der Karte auf einen Baum und dann links auf „Alles Mauern“: Alle Bäume werden auf einmal zu Mauern."),
			targetFn: func(a *App) string {
				if a.ge.tool == geSelect && a.ge.selX >= 0 {
					return "ge_cwall"
				}
				return "ge_sel"
			},
			done: func(a *App) bool { return a.tutAllKind(a.tutTreeCells(), game.ActWall) },
			show: func(a *App) { a.ge.tool = geSelect; a.tutFillKind(a.tutTreeCells(), game.ActWall) }},
		{title: tx("4. More walls", "4. Weitere Mauern"), view: 1,
			text: tx("Do the same for the stone walls, bushes, graves, the chest and the palm: select a cell, “All walls”. You can also paint walls by hand: Paint tool (2), action “Wall” on the left, then drag over the map; the right mouse button erases. “Show me” does all of them.",
				"Mach dasselbe mit den Steinmauern, Büschen, Gräbern, der Truhe und der Palme: Zelle auswählen, „Alles Mauern“. Mauern kannst du auch von Hand malen: Mal-Werkzeug (2), links die Aktion „Mauer“, dann über die Karte ziehen; die rechte Maustaste radiert. „Zeig es mir“ erledigt alle."),
			done: func(a *App) bool { return a.tutAllKind(tutCellSet(tutLoad().Walls), game.ActWall) },
			show: func(a *App) { a.tutFillKind(tutCellSet(tutLoad().Walls), game.ActWall) }},
		{title: tx("5. Deadly cells", "5. Tödliche Felder"), view: 1,
			text: tx("Water and spikes cost a life. Select a water cell and click “All deadly”, then a spike cell. (Painting: action “Death”.)",
				"Wasser und Stacheln kosten ein Leben. Wähle eine Wasser-Zelle aus und klicke auf „Alles tödlich“, danach eine Stachel-Zelle. (Von Hand: Aktion „Tod“.)"),
			done: func(a *App) bool { return a.tutAllKind(tutCellSet(tutLoad().Deaths), game.ActDeath) },
			show: func(a *App) { a.tutFillKind(tutCellSet(tutLoad().Deaths), game.ActDeath) }},
		{title: tx("6. The start", "6. Der Start"), target: "ge_k3", view: 1, cells: [][2]int{tutStart1},
			text: tx("Start 1 is where the game begins and where the player comes back after losing a life. Choose the action “Start” on the left (number 1) and click the marked cell in the village.",
				"Start 1 ist der Anfang des Spiels und der Ort, an den der Spieler nach einem verlorenen Leben zurückkehrt. Wähle links die Aktion „Start“ (Nummer 1) und klicke auf die markierte Zelle im Dorf."),
			done: func(a *App) bool {
				return a.tutHas([][2]int{tutStart1}, game.ActStart, func(ac *game.Action) bool { return ac.N == 1 })
			},
			show: func(a *App) {
				a.tutPut(game.Action{X: tutStart1[0], Y: tutStart1[1], Kind: game.ActStart, N: 1})
			}},
		{noAuto: true, title: tx("7. A first test", "7. Ein erster Test"), target: "ge_play",
			text: tx("Already playable! Press F5 (or the play button, marked): the game runs in the built-in C64. Cursor keys = joystick in port 2, Ctrl or Enter = fire. Without sprites the hero is a circle. Walk through the rooms, then close the test with Esc.",
				"Schon spielbar! Drücke F5 (oder den Play-Knopf, markiert): Das Spiel läuft im eingebauten C64. Cursortasten = Joystick in Port 2, Strg oder Enter = Feuer. Ohne Sprites ist der Held ein Kreis. Lauf durch die Räume und schließe den Test mit Esc."),
			done: func(a *App) bool { return a.ge.tests > a.tut.tests0 }, show: (*App).gameTest},
		{title: tx("8. Sprites", "8. Sprites"), target: "ge_sprl", section: "ge.Sprites",
			text: tx("Sprites → “Load …” reads SpritePad (.spd), .c64sprites or raw sprites; “Add …” appends more. For the tutorial: “Show me” loads 16 sprites – hero, slime, ghost, skeleton, mouse, sage (2 frames each) and the shots.",
				"Sprites → „Laden …“ liest SpritePad (.spd), .c64sprites oder rohe Sprites; „Hinzufügen …“ hängt weitere an. Für das Tutorial: „Zeig es mir“ lädt 16 Sprites – Held, Schleim, Geist, Skelett, Maus, Weiser (je 2 Bilder) und die Schüsse."),
			done: func(a *App) bool { return len(a.ge.p.Sprites) >= len(tutLoad().Sprites) },
			show: func(a *App) {
				e := a.ge
				e.push()
				e.p.Sprites = tutSprites()
				if d := tutLoad(); d.SprMulti {
					e.p.SprMC1, e.p.SprMC2 = d.SprMC1&15, d.SprMC2&15
				}
			}},
		{title: tx("9. The hero", "9. Der Held"), section: "ge.Figures", figure: 1, target: "ge_fig0",
			text: tx("Under “Player, enemies, shots” every figure has 9 rows: 8 directions and standing, 3 frames each (played 1 2 3 2). Click a sprite in the strip above, then a place. Empty places take the sprites of another direction; “mirror” makes the left directions from the right ones. Give the hero sprites 0 and 1 – or “Show me” sets all figures.",
				"Unter „Spieler, Gegner, Schüsse“ hat jede Figur 9 Zeilen: 8 Richtungen und Stillstand, je 3 Bilder (gespielt 1 2 3 2). Klicke oben in der Leiste ein Sprite an, dann einen Platz. Leere Plätze nehmen die Sprites einer anderen Richtung; „spiegeln“ macht die linken Richtungen aus den rechten. Gib dem Helden die Sprites 0 und 1 – oder „Zeig es mir“ setzt alle Figuren."),
			done: func(a *App) bool { return a.ge.p.Player.Frames[game.DirStand][0] >= 0 }, show: (*App).tutFigures},
		{title: tx("10. Five enemy types", "10. Fünf Gegnerarten"), section: "ge.Figures", figure: 2, target: "ge_fig1",
			text: tx("E1 … E5 are the enemy types: name, sprites, speed, hits needed, damage (energy on touch), points and “shoots at the player”. Ours: 1 slime, 2 ghost, 3 skeleton (shoots), 4 mouse, 5 sage (a friendly figure for a dialog).",
				"E1 … E5 sind die Gegnerarten: Name, Sprites, Tempo, nötige Treffer, Schaden (Energie bei Berührung), Punkte und „schießt auf den Spieler“. Unsere: 1 Schleim, 2 Geist, 3 Skelett (schießt), 4 Maus, 5 Weiser (eine freundliche Figur für einen Dialog)."),
			done: (*App).tutFiguresDone, show: (*App).tutFigures},
		{title: tx("11. Shots", "11. Schüsse"), section: "ge.Figures", figure: 7, target: "ge_fig6",
			text: tx("“Shot” and “E-shot”: up to 4 sprites in a loop and the speed. In the game fire shoots in the direction the hero looks to; holding fire lets him turn and aim without walking.",
				"„Schuss“ und „G-Schuss“: bis zu 4 Sprites im Wechsel und das Tempo. Im Spiel schießt Feuer in die Blickrichtung; hält man Feuer, dreht sich der Held und zielt, ohne zu laufen."),
			done: func(a *App) bool { return a.ge.p.Shot.Frames[0] >= 0 && a.ge.p.EShot.Frames[0] >= 0 },
			show: func(a *App) {
				d := tutLoad()
				e := a.ge
				e.push()
				e.p.Shot.Frames = [4]int{d.Shot, d.Shot + 1, -1, -1}
				e.p.EShot.Frames = [4]int{d.EnemyShot, d.EnemyShot + 1, -1, -1}
			}},
		{title: tx("12. The sage tells the story", "12. Der Weise erzählt die Story"), target: "ge_k5", view: 1, cells: [][2]int{tutSage},
			text: tx("Action “Enemy” on the left: type 5, behaviour “Story (dialog)”, story point 1. Click the marked cell. Such a figure stands still; touching it shows the dialog of its story point.",
				"Links die Aktion „Gegner“: Typ 5, Verhalten „Story (Dialog)“, Story-Punkt 1. Klicke auf die markierte Zelle. So eine Figur steht still; berührt man sie, erscheint der Dialog ihres Story-Punkts."),
			done: func(a *App) bool {
				return a.tutHas([][2]int{tutSage}, game.ActEnemy, func(ac *game.Action) bool { return ac.AI == game.AIStory && ac.N == 1 })
			},
			show: func(a *App) {
				a.tutPut(game.Action{X: tutSage[0], Y: tutSage[1], Kind: game.ActEnemy, Enemy: 4, AI: game.AIStory, N: 1})
			}},
		{title: tx("13. The first dialog", "13. Der erste Dialog"), section: "ge.Story", story: 1, target: "ge_story",
			text: tx("“Story and dialogs”: choose story point 1 and type the text of the sage. The dialog box shows 5 lines of 36 characters per page; fire shows the next page, “//” starts a new one. Letters appear as capitals.",
				"„Story und Dialoge“: Wähle Story-Punkt 1 und tippe den Text des Weisen. Die Dialogbox zeigt 5 Zeilen à 36 Zeichen pro Seite; Feuer blättert weiter, „//“ beginnt eine neue Seite. Buchstaben erscheinen als Großbuchstaben."),
			done: func(a *App) bool { return strings.TrimSpace(a.ge.p.Story[0]) != "" },
			show: func(a *App) {
				e := a.ge
				e.push()
				e.p.Story[0] = tutStories[0][lang()]
				e.storyN, e.storyFor = 0, -1
			}},
		{title: tx("14. Enemies in the forest", "14. Gegner im Wald"), target: "ge_k5", view: 1, cells: append(append([][2]int{}, tutSlimesB...), tutGhostsB...),
			text: tx("Up to 6 enemies per section; they come back when the player enters the room again. Place two slimes (type 1, “Chase the player”) and two ghosts (type 2, “Walk at random”) on the marked cells of the forest.",
				"Bis zu 6 Gegner pro Abschnitt; sie kommen zurück, wenn man den Raum wieder betritt. Setze zwei Schleime (Typ 1, „Verfolgt den Spieler“) und zwei Geister (Typ 2, „Läuft zufällig“) auf die markierten Zellen im Wald."),
			done: func(a *App) bool {
				return a.tutHas(tutSlimesB, game.ActEnemy, func(ac *game.Action) bool { return ac.Enemy == 0 && ac.AI == game.AIChase }) &&
					a.tutHas(tutGhostsB, game.ActEnemy, func(ac *game.Action) bool { return ac.Enemy == 1 && ac.AI == game.AIRandom })
			},
			show: func(a *App) {
				acts := actsAt(tutSlimesB, game.Action{Kind: game.ActEnemy, Enemy: 0, AI: game.AIChase})
				a.tutPut(append(acts, actsAt(tutGhostsB, game.Action{Kind: game.ActEnemy, Enemy: 1, AI: game.AIRandom})...)...)
			}},
		{title: tx("15. Story point at the sign", "15. Story-Punkt am Schild"), target: "ge_k6", view: 1, cells: tutSign,
			text: tx("A story point works only right after the one before it (2 after 1 …). Paint the action “Story point” with number 2 on the four cells of the sign, then write its dialog under “Story and dialogs”.",
				"Ein Story-Punkt wirkt nur direkt nach dem davor (2 nach 1 …). Male die Aktion „Story-Punkt“ mit der Nummer 2 auf die vier Zellen des Schilds und schreibe dann unter „Story und Dialoge“ seinen Dialog."),
			done: func(a *App) bool {
				return a.tutHas(tutSign, game.ActStory, func(ac *game.Action) bool { return ac.N == 2 }) && strings.TrimSpace(a.ge.p.Story[1]) != ""
			},
			show: func(a *App) {
				a.tutPut(actsAt(tutSign, game.Action{Kind: game.ActStory, N: 2})...)
				a.ge.p.Story[1] = tutStories[1][lang()]
				a.ge.storyFor = -1
			}},
		{title: tx("16. Pickups", "16. Pickups"), target: "ge_k8", view: 1, cells: append(append([][2]int{}, tutLoad().EnergyCells...), tutLoad().LifeCells...),
			text: tx("Green diamonds give energy, red hearts a life; both are collected once. Paint “Extra energy” on the diamonds and “Extra life” on the hearts (marked: village, forest, lake, ruins, dungeon, hall).",
				"Grüne Rauten geben Energie, rote Herzen ein Leben; beide gibt es nur einmal. Male „Extra-Energie“ auf die Rauten und „Extra-Leben“ auf die Herzen (markiert: Dorf, Wald, See, Ruinen, Verlies, Halle)."),
			done: func(a *App) bool {
				d := tutLoad()
				return a.tutHas(d.EnergyCells, game.ActEnergy, nil) && a.tutHas(d.LifeCells, game.ActLife, nil)
			},
			show: func(a *App) {
				d := tutLoad()
				a.tutPut(append(actsAt(d.EnergyCells, game.Action{Kind: game.ActEnergy}), actsAt(d.LifeCells, game.Action{Kind: game.ActLife})...)...)
			}},
		{title: tx("17. What is left after a pickup", "17. Was nach einem Pickup bleibt"), target: "ge_pick0", section: "ge.Pick", pick: 1,
			text: tx("“Pickups and doors”: the character (and colour) a cell shows after collecting it or after a door opened. Choose the empty character ($00) for energy and life, and the dungeon floor for the open door.",
				"„Pickups und Türen“: das Zeichen (und die Farbe), das eine Zelle nach dem Einsammeln zeigt oder nachdem eine Tür aufging. Wähle das leere Zeichen ($00) für Energie und Leben und den Verliesboden für die offene Tür."),
			done: func(a *App) bool {
				d := tutLoad()
				p := a.ge.p
				return int(p.EnergyChar) == d.Empty && int(p.LifeChar) == d.Empty && int(p.DoorChar) == d.DoorChar
			},
			show: func(a *App) {
				d := tutLoad()
				e := a.ge
				e.push()
				e.p.EnergyChar, e.p.LifeChar, e.p.DoorChar = byte(d.Empty), byte(d.Empty), byte(d.DoorChar)
				cl := e.p.Map.Colors
				e.p.EnergyColor, e.p.LifeColor, e.p.DoorColor = cl[d.Empty]&15, cl[d.Empty]&15, cl[d.DoorChar]&15
			}},
		{title: tx("18. The lake", "18. Der See"), target: "ge_k5", view: 1, cells: append(append([][2]int{}, tutMiceC...), tutSlimeC),
			text: tx("Two mice that run away (type 4, “Flee from the player”) and a slime (type 1, “Chase the player”) guard the lake. Place them. Tip: the water is deadly – only the bridge leads across.",
				"Zwei Mäuse, die weglaufen (Typ 4, „Flieht vor dem Spieler“), und ein Schleim (Typ 1, „Verfolgt den Spieler“) bewachen den See. Setze sie. Tipp: Das Wasser ist tödlich – nur die Brücke führt hinüber."),
			done: func(a *App) bool {
				return a.tutHas(tutMiceC, game.ActEnemy, func(ac *game.Action) bool { return ac.Enemy == 3 && ac.AI == game.AIFlee }) &&
					a.tutHas([][2]int{tutSlimeC}, game.ActEnemy, func(ac *game.Action) bool { return ac.Enemy == 0 })
			},
			show: func(a *App) {
				acts := actsAt(tutMiceC, game.Action{Kind: game.ActEnemy, Enemy: 3, AI: game.AIFlee})
				a.tutPut(append(acts, game.Action{X: tutSlimeC[0], Y: tutSlimeC[1], Kind: game.ActEnemy, Enemy: 0, AI: game.AIChase})...)
			}},
		{title: tx("19. The ruins: a door", "19. Die Ruinen: eine Tür"), target: "ge_k7", view: 1, cells: tutDoor3,
			text: tx("A door is a wall until its story point is reached. Paint the action “Door” with “Open from story” 3 on the eight cells of the gate on the west side of the ruins.",
				"Eine Tür ist eine Mauer, bis ihr Story-Punkt erreicht ist. Male die Aktion „Tür“ mit „Offen ab Story“ 3 auf die acht Zellen des Tors an der Westseite der Ruinen."),
			done: func(a *App) bool {
				return a.tutHas(tutDoor3, game.ActDoor, func(ac *game.Action) bool { return ac.N == 3 })
			},
			show: func(a *App) { a.tutPut(actsAt(tutDoor3, game.Action{Kind: game.ActDoor, N: 3})...) }},
		{title: tx("20. Story point 3 and the skeletons", "20. Story-Punkt 3 und die Skelette"), target: "ge_k6", view: 1, cells: append(append([][2]int{}, tutStory3...), tutSkels...),
			text: tx("Paint story point 3 on the path in the ruins (the four marked cells on the path) and write its dialog. Then three skeletons: type 3, “Walk and wait” – they shoot at the hero.",
				"Male Story-Punkt 3 auf den Weg in den Ruinen (die vier markierten Zellen auf dem Weg) und schreibe seinen Dialog. Dann drei Skelette: Typ 3, „Läuft und wartet“ – sie schießen auf den Helden."),
			done: func(a *App) bool {
				return a.tutHas(tutStory3, game.ActStory, func(ac *game.Action) bool { return ac.N == 3 }) && strings.TrimSpace(a.ge.p.Story[2]) != "" &&
					a.tutHas(tutSkels, game.ActEnemy, func(ac *game.Action) bool { return ac.Enemy == 2 })
			},
			show: func(a *App) {
				acts := actsAt(tutStory3, game.Action{Kind: game.ActStory, N: 3})
				a.tutPut(append(acts, actsAt(tutSkels, game.Action{Kind: game.ActEnemy, Enemy: 2, AI: game.AIWait})...)...)
				a.ge.p.Story[2] = tutStories[2][lang()]
				a.ge.storyFor = -1
			}},
		{title: tx("21. The dungeon: a portal", "21. Das Verlies: ein Portal"), target: "ge_k4", view: 1, cells: tutPortal1,
			text: tx("A goal leads to a start – here to start 2 in the hall of the key, a room you cannot walk into. Paint the action “Goal”, number 1, “Leads to start” 2, on the four cells of the portal. Also place the enemies of the dungeon (“Show me” does both).",
				"Ein Ziel führt zu einem Start – hier zu Start 2 in der Halle des Schlüssels, einem Raum, in den man nicht laufen kann. Male die Aktion „Ziel“, Nummer 1, „Führt zu Start“ 2, auf die vier Zellen des Portals. Setze auch die Gegner im Verlies („Zeig es mir“ macht beides)."),
			done: func(a *App) bool {
				return a.tutHas(tutPortal1, game.ActGoal, func(ac *game.Action) bool { return ac.N == 1 && ac.Target == 2 })
			},
			show: func(a *App) {
				a.tutPut(append(actsAt(tutPortal1, game.Action{Kind: game.ActGoal, N: 1, Target: 2}), tutEnemiesE...)...)
			}},
		{title: tx("22. The hall of the key", "22. Die Halle des Schlüssels"), target: "ge_k3", view: 1, cells: [][2]int{tutStart2},
			text: tx("Start 2 (marked): the portal brings the hero here. “Back to goal” 1 means: walking onto this start again leads back to the portal of goal 1. Paint “Start”, number 2, back to goal 1.",
				"Start 2 (markiert): Das Portal bringt den Helden hierher. „Zurück zu Ziel“ 1 heißt: Wer diesen Start wieder betritt, kommt zurück zum Portal von Ziel 1. Male „Start“, Nummer 2, zurück zu Ziel 1."),
			done: func(a *App) bool {
				return a.tutHas([][2]int{tutStart2}, game.ActStart, func(ac *game.Action) bool { return ac.N == 2 && ac.Target == 1 })
			},
			show: func(a *App) {
				a.tutPut(game.Action{X: tutStart2[0], Y: tutStart2[1], Kind: game.ActStart, N: 2, Target: 1})
			}},
		{title: tx("23. The key and the way home", "23. Der Schlüssel und der Weg nach Hause"), target: "ge_k4", view: 1, cells: append(append(append([][2]int{}, tutChest...), tutDoor4...), tutPortal2...),
			text: tx("In front of the chest: story point 4 (the key!) with its dialog. The gate on the left: a door open from story 4. Behind it the last portal: a goal with “Leads to start” 0 – that wins the game. Add a few enemies.",
				"Vor der Truhe: Story-Punkt 4 (der Schlüssel!) mit Dialog. Das Tor links: eine Tür offen ab Story 4. Dahinter das letzte Portal: ein Ziel mit „Führt zu Start“ 0 – das gewinnt das Spiel. Dazu ein paar Gegner."),
			done: func(a *App) bool {
				return a.tutHas(tutChest, game.ActStory, func(ac *game.Action) bool { return ac.N == 4 }) &&
					a.tutHas(tutDoor4, game.ActDoor, func(ac *game.Action) bool { return ac.N == 4 }) &&
					a.tutHas(tutPortal2, game.ActGoal, func(ac *game.Action) bool { return ac.Target == 0 }) && strings.TrimSpace(a.ge.p.Story[3]) != ""
			},
			show: func(a *App) {
				acts := actsAt(tutChest, game.Action{Kind: game.ActStory, N: 4})
				acts = append(acts, actsAt(tutDoor4, game.Action{Kind: game.ActDoor, N: 4})...)
				acts = append(acts, actsAt(tutPortal2, game.Action{Kind: game.ActGoal, N: 2, Target: 0})...)
				a.tutPut(append(acts, tutEnemiesF...)...)
				a.ge.p.Story[3] = tutStories[3][lang()]
				a.ge.storyFor = -1
			}},
		{title: tx("24. Closed edges", "24. Geschlossene Ränder"), target: "ge_edges", view: 1, cells: tutEdgeCells,
			text: tx("Open world: the player walks from room to room at the edges. But the hall must only be reached by the portal: choose the edge tool (4) and click near the edge between dungeon and hall (marked). A red line shows a closed edge; clicking again opens it.",
				"Open World: Der Spieler läuft an den Rändern von Raum zu Raum. Die Halle soll man aber nur durch das Portal erreichen: Wähle das Rand-Werkzeug (4) und klicke nahe an den Rand zwischen Verlies und Halle (markiert). Eine rote Linie zeigt einen geschlossenen Rand; ein weiterer Klick öffnet ihn."),
			done: func(a *App) bool {
				p := a.ge.p
				nsx, _ := p.Sections()
				return len(p.Edges) > nsx+1 && p.Edges[nsx]&2 != 0
			},
			show: func(a *App) {
				e := a.ge
				e.push()
				nsx, _ := e.p.Sections()
				e.p.Edges[nsx] |= 2   // hall: right edge
				e.p.Edges[nsx+1] |= 8 // dungeon: left edge
			}},
		{title: tx("25. The HUD", "25. Das HUD"), target: "ge_view1", view: 2, section: "ge.HUDFields",
			text: tx("F3 (or the button, marked) shows the screen as the game shows it, with the HUD: top or bottom 40 × 5, left or right 10 × 25 (“HUD position”). Fields are filled by the game: energy bar, lives (number or hearts), score, story point. Place them with the field tool – or “Show me”.",
				"F3 (oder der Knopf, markiert) zeigt den Bildschirm wie im Spiel, mit HUD: oben oder unten 40 × 5, links oder rechts 10 × 25 („HUD-Position“). Felder füllt das Spiel: Energiebalken, Leben (Zahl oder Herzen), Punkte, Story-Punkt. Setze sie mit dem Feld-Werkzeug – oder „Zeig es mir“."),
			done: func(a *App) bool { return len(a.ge.p.HUD.Fields) >= 3 },
			show: func(a *App) {
				e := a.ge
				e.push()
				_, _, f := tutHUD()
				e.p.HUD.Fields = f
				e.view = 1
			}},
		{title: tx("26. Paint the HUD in the PETSCII editor", "26. Das HUD im PETSCII-Editor malen"), target: "ge_peted",
			text: tx("F8 opens the built-in PETSCII editor with the HUD at its place on the screen (here rows 21–25). Paint a frame and the labels ENERGY, SCORE, LIVES, STORY with the C64 characters, then “Back to the game editor” takes it into the game. “Show me” paints it for you.",
				"F8 öffnet den eingebauten PETSCII-Editor mit dem HUD an seinem Platz auf dem Bildschirm (hier Zeilen 21–25). Male einen Rahmen und die Beschriftungen ENERGY, SCORE, LIVES, STORY mit den C64-Zeichen; „Zurück zum Game Editor“ übernimmt es ins Spiel. „Zeig es mir“ malt es für dich."),
			done: func(a *App) bool {
				for _, c := range a.ge.p.HUD.Chars {
					if c != 32 {
						return true
					}
				}
				return false
			},
			show: func(a *App) {
				if a.pet != nil && a.pet.open {
					a.closePetscii()
				}
				e := a.ge
				e.push()
				c, col, _ := tutHUD()
				e.p.HUD.Chars, e.p.HUD.Colors = c, col
				e.view = 1
			}},
		{title: tx("27. Title, lives, energy", "27. Titel, Leben, Energie"), target: "ge_title", section: "ge.Game", view: 1,
			text: tx("Under “Game”: the title (shown when there is no title picture), lives, energy at the start and how much an extra energy gives. Type the title PIXEL QUEST.",
				"Unter „Spiel“: der Titel (erscheint, wenn es kein Titelbild gibt), Leben, Energie am Anfang und wie viel eine Extra-Energie gibt. Tippe den Titel PIXEL QUEST."),
			done: func(a *App) bool { return strings.EqualFold(strings.TrimSpace(a.ge.p.Title), "PIXEL QUEST") },
			show: func(a *App) {
				e := a.ge
				e.push()
				e.p.Title = "PIXEL QUEST"
				e.titleTF.Set(e.p.Title)
			}},
		{title: tx("28. Sounds", "28. Sounds"), target: "ge_snd0", section: "ge.Sounds",
			text: tx("Every event – shot, hit, enemy defeated, player hit, life lost, energy, life, door, story, next dialog page, next room, goal – gets one of 14 ready-made effects. Click a button for the next sound. The effects use SID voice 3.",
				"Jedes Ereignis – Schuss, Treffer, Gegner besiegt, Spieler getroffen, Leben verloren, Energie, Leben, Tür, Story, nächste Dialogseite, nächster Raum, Ziel – bekommt einen von 14 fertigen Effekten. Klick auf einen Knopf wählt den nächsten Sound. Die Effekte nutzen SID-Stimme 3.")},
		{title: tx("29. Pictures", "29. Bilder"), target: "ge_pic0", section: "ge.Media",
			text: tx("Title, game over and won can be C64 pictures (Koala, Art Studio …); without one a text screen appears. “Show me” loads the three pictures of PIXEL QUEST.",
				"Titel, Game Over und Gewonnen können C64-Bilder sein (Koala, Art Studio …); ohne Bild erscheint ein Textbildschirm. „Zeig es mir“ lädt die drei Bilder von PIXEL QUEST."),
			done: func(a *App) bool { p := a.ge.p; return p.TitlePic != nil && p.GameOverPic != nil && p.WonPic != nil },
			show: func(a *App) {
				e := a.ge
				e.push()
				e.p.TitlePic, e.p.GameOverPic, e.p.WonPic = tutPicture("title"), tutPicture("gameover"), tutPicture("won")
			}},
		{title: tx("30. Music", "30. Musik"), target: "ge_sid", section: "ge.Media",
			text: tx("“Music (SID) → Load …” takes a PSID tune (for example from GoatTracker); it plays during the whole game, the program places the engine behind it. The tutorial has no tune – try one of your own later.",
				"„Musik (SID) → Laden …“ nimmt eine PSID-Melodie (zum Beispiel aus GoatTracker); sie läuft im ganzen Spiel, das Programm legt die Engine dahinter. Das Tutorial hat keine Melodie – probiere später eine eigene aus.")},
		{title: tx("31. Memory", "31. Speicher"), target: "esec_ge.Memory", section: "ge.Memory",
			text: tx("“Memory” shows what the C64 program needs: engine, character sets, sprites, rooms, dialogs, pictures, music – and what is still free (everything must end below $B000). The map shows the packed size of each room.",
				"„Speicher“ zeigt, was das C64-Programm braucht: Engine, Zeichensätze, Sprites, Räume, Dialoge, Bilder, Musik – und was noch frei ist (alles muss unter $B000 enden). Die Karte zeigt die gepackte Größe jedes Raums.")},
		{noAuto: true, title: tx("32. Play it!", "32. Spiel es!"), target: "ge_play",
			text: tx("F5: talk to the sage, cross the forest, read the sign, take the bridge, reach the ruins, find the open gate, take the portal, find the key and go home. Esc ends the test.",
				"F5: Sprich mit dem Weisen, durchquere den Wald, lies das Schild, nimm die Brücke, erreiche die Ruinen, finde das offene Tor, nimm das Portal, finde den Schlüssel und geh nach Hause. Esc beendet den Test."),
			done: func(a *App) bool { return a.ge.tests > a.tut.tests0 }, show: (*App).gameTest},
		{noAuto: true, title: tx("33. The sprite editor", "33. Der Sprite-Editor"), target: "ge_spred",
			text: tx("F6 opens the built-in sprite editor with the sprites of the game: paint, copy, mirror, rotate, animate, hires or multicolour. Change the hero a little, then “Back to the game editor” (top right) takes the sprites into the game – one step that Ctrl+Z undoes.",
				"F6 öffnet den eingebauten Sprite-Editor mit den Sprites des Spiels: malen, kopieren, spiegeln, drehen, animieren, Hires oder Multicolor. Ändere den Helden ein wenig; „Zurück zum Game Editor“ (oben rechts) übernimmt die Sprites ins Spiel – ein Schritt, den Strg+Z zurücknimmt."),
			enter: func(a *App) { a.tut.flags["spr"] = false },
			done: func(a *App) bool {
				if a.spr != nil && a.spr.open {
					a.tut.flags["spr"] = true
				}
				return a.tut.flags["spr"] && !(a.spr != nil && a.spr.open)
			},
			show: func(a *App) {
				if a.spr != nil && a.spr.open {
					a.closeSprites()
				} else {
					a.gameEditSprites()
				}
			}},
		{noAuto: true, title: tx("34. The character editor", "34. Der Zeichen-Editor"), target: "ge_chred",
			text: tx("F7 opens the character editor with the first 256 characters of the map: change a flower or a tree, go back – the map shows the new look at once. (The PETSCII editor, F8, you already know.)",
				"F7 öffnet den Zeichen-Editor mit den ersten 256 Zeichen der Karte: Ändere eine Blume oder einen Baum und geh zurück – die Karte zeigt sofort das neue Aussehen. (Den PETSCII-Editor, F8, kennst du schon.)"),
			enter: func(a *App) { a.tut.flags["fnt"] = false },
			done: func(a *App) bool {
				if a.fnt != nil && a.fnt.open {
					a.tut.flags["fnt"] = true
				}
				return a.tut.flags["fnt"] && !(a.fnt != nil && a.fnt.open)
			},
			show: func(a *App) {
				if a.fnt != nil && a.fnt.open {
					a.closeFontEditor()
				} else {
					a.gameEditChars()
				}
			}},
		{noAuto: true, title: tx("35. Save", "35. Speichern"), target: "menu_File",
			text: tx("File → Save (Ctrl+S) keeps the whole project as a .c64game file: map, actions, sprites, figures, story, HUD, sounds, pictures and music.",
				"Datei → Speichern (Strg+S) sichert das ganze Projekt als .c64game-Datei: Karte, Aktionen, Sprites, Figuren, Story, HUD, Sounds, Bilder und Musik."),
			done: func(a *App) bool { return a.ge.path != "" && !a.ge.dirty },
			show: func(a *App) { a.gameSave(false) }},
		{noAuto: true, title: tx("36. Export", "36. Exportieren"), target: "ge_xprg", section: "ge.Build",
			text: tx("“Export .prg” writes the finished C64 program (LOAD and RUN on a C64 or in VICE); “Export .asm” writes its ACME source (acme --cpu 6510 -f cbm -o game.prg game.asm).",
				"„Export .prg“ schreibt das fertige C64-Programm (LOAD und RUN auf dem C64 oder in VICE); „Export .asm“ schreibt seinen ACME-Quelltext (acme --cpu 6510 -f cbm -o game.prg game.asm)."),
			done: func(a *App) bool { return a.ge.exports > a.tut.expo0 },
			show: func(a *App) { a.gameExport("prg") }},
		{title: tx("Done – have fun!", "Fertig – viel Spaß!"),
			text: tx("PIXEL QUEST is finished. Make it your own: more rooms, other enemies, longer dialogs. Everything is explained in the help (F1); the tutorial can be started again any time from the Help menu.",
				"PIXEL QUEST ist fertig. Mach es zu deinem Spiel: mehr Räume, andere Gegner, längere Dialoge. Alles steht in der Hilfe (F1); das Tutorial kannst du jederzeit über das Menü Hilfe neu starten.")},
	}
	// extra steps: multicolour (only in that tutorial), own enemy speed, sound generator
	insertAfter := func(prefix string, add ...tutStep) {
		for i := range steps {
			if strings.HasPrefix(steps[i].title[0], prefix) {
				steps = append(steps[:i+1], append(add, steps[i+1:]...)...)
				return
			}
		}
	}
	if tutMode {
		insertAfter("1. ", tutStep{title: tx("Multicolor: four colours per character", "Multicolor: vier Farben pro Zeichen"), target: "ge_mc1", section: "ge.Game",
			text: tx("This game is a multicolour game. A character with a colour of 8–15 shows 4 × 8 double-wide pixels in four colours: background, “Multicolour 1” and “Multicolour 2” (marked, the same for the whole map) and the character colour (0–7). Characters with a colour of 0–7 stay hires. The letters of the HUD at the top or bottom and the dialog box always stay hires. The mode was chosen when the game was made and cannot be changed.",
				"Dieses Spiel ist ein Multicolor-Spiel. Ein Zeichen mit einer Farbe von 8–15 zeigt 4 × 8 doppelt breite Pixel in vier Farben: Hintergrund, „Multicolor 1“ und „Multicolor 2“ (markiert, für die ganze Karte gleich) und die Zeichenfarbe (0–7). Zeichen mit einer Farbe von 0–7 bleiben Hires. Die Buchstaben des HUD oben oder unten und die Dialogbox bleiben immer Hires. Der Modus wurde beim Anlegen des Spiels gewählt und lässt sich nicht mehr ändern.")})
		insertAfter("8. ", tutStep{title: tx("Multicolour sprites", "Multicolor-Sprites"), target: "ge_smc1", section: "ge.Sprites",
			text: tx("The sprites of this tutorial are multicolour sprites: 12 × 21 double-wide pixels in the sprite colour and the two sprite multicolours (marked), which all sprites share. Every sprite can be hires or multicolour – in both kinds of game; the sprite editor switches it.",
				"Die Sprites dieses Tutorials sind Multicolor-Sprites: 12 × 21 doppelt breite Pixel in der Sprite-Farbe und den beiden Sprite-Multicolorfarben (markiert), die alle Sprites gemeinsam haben. Jedes Sprite kann Hires oder Multicolor sein – in beiden Spielarten; der Sprite-Editor schaltet das um.")})
	}
	insertAfter("14. ", tutStep{title: tx("Each enemy its own speed", "Jeder Gegner sein eigenes Tempo"), target: "ge_p_speed", section: "ge.Props", view: 1, cells: tutGhostsB,
		text: tx("The speed of a type is only the default. Choose the Select tool (1), click one of the ghosts and set “Speed” on the left to ½ px (marked): this ghost floats slowly, the other one keeps the speed of its type. Speeds go from ¼ to 4 pixels per frame in quarter steps.",
			"Das Tempo einer Art ist nur die Vorgabe. Wähle das Auswahl-Werkzeug (1), klicke einen der Geister an und stelle links „Tempo“ auf ½ px (markiert): Dieser Geist schwebt langsam, der andere behält das Tempo seiner Art. Das Tempo geht von ¼ bis 4 Pixel pro Bild in Viertelschritten."),
		targetFn: func(a *App) string {
			if a.ge.tool == geSelect && a.ge.selX >= 0 {
				return "ge_p_speed"
			}
			return "ge_sel"
		},
		done: func(a *App) bool {
			for _, c := range tutGhostsB {
				if ac := a.ge.p.ActionAt(c[0], c[1]); ac != nil && ac.Kind == game.ActEnemy && ac.Speed > 0 {
					return true
				}
			}
			return false
		},
		show: func(a *App) {
			e := a.ge
			c := tutGhostsB[0]
			if ac := e.p.ActionAt(c[0], c[1]); ac != nil && ac.Kind == game.ActEnemy {
				e.push()
				ac.Speed = 2
				e.tool, e.selX, e.selY = geSelect, c[0], c[1]
			}
		}})
	insertAfter("28. ", tutStep{title: tx("The sound generator", "Der Sound-Generator"), target: "ge_sgen", section: "ge.Sounds",
		text: tx("Own sounds come from the generator (marked): choose a kind – shot, death, explosion, walk, enemy death, enemy walk – and click “Random”. ▶ plays it; “Use” puts it into the game for an event. “Player walks” and “Enemy walks” play while the figures move. “Show me” makes a walking sound for the hero.",
			"Eigene Sounds kommen aus dem Generator (markiert): Wähle eine Art – Schuss, Tod, Explosion, Laufen, Gegner-Tod, Gegner-Laufen – und klicke auf „Zufall“. ▶ spielt ihn ab; „Verwenden“ setzt ihn für ein Ereignis ins Spiel. „Spieler läuft“ und „Gegner läuft“ klingen, während sich die Figuren bewegen. „Zeig es mir“ macht einen Laufen-Sound für den Helden."),
		done: func(a *App) bool { return a.ge.p.Sounds[game.SndWalk] >= len(game.SoundLibrary) },
		show: func(a *App) { a.tutWalkSound() }})
	insertAfter("32. ", tutStep{noAuto: true, title: tx("The room overview", "Die Raumübersicht"), target: "ge_rooms",
		text: tx("F4 (or View → Room overview) shows all six rooms as small pictures. There you can copy a room, paste it over another one, swap two rooms, give a room its own tune and start the test right in a room. Open it and close it again.",
			"F4 (oder Ansicht → Raumübersicht) zeigt alle sechs Räume als kleine Bilder. Dort kannst du einen Raum kopieren und über einen anderen einfügen, zwei Räume tauschen, einem Raum eine eigene Melodie geben und den Test direkt in einem Raum starten. Öffne sie und schließe sie wieder."),
		done: func(a *App) bool {
			if _, ok := a.modal.(*roomsDialog); ok {
				a.tut.flags["rooms"] = true
			}
			_, open := a.modal.(*roomsDialog)
			return a.tut.flags["rooms"] && !open
		},
		enter: func(a *App) { a.tut.flags["rooms"] = false },
		show: func(a *App) {
			if _, ok := a.modal.(*roomsDialog); ok {
				a.closeModal(false)
			} else {
				a.openRooms()
				a.tut.flags["rooms"] = true
			}
		}},
		tutStep{noAuto: true, title: tx("Test from a room", "Test ab einem Raum"), target: "ge_play",
			text: tx("Shift+F5 starts the test in the room under the mouse – handy for the ruins or the dungeon. In the Game menu: “Test without damage”, and W in the test shows walls and deadly cells. Try Shift+F5 over the dungeon.",
				"Umschalt+F5 startet den Test im Raum unter der Maus – praktisch für die Ruinen oder den Kerker. Im Menü Spiel: „Test ohne Schaden“, und W zeigt im Test Wände und tödliche Zellen. Probiere Umschalt+F5 über dem Kerker."),
			done: func(a *App) bool { return a.ge.tests > a.tut.tests0 }, show: func(a *App) { a.gameTestFrom(-1) }})
	insertAfter("34. ", tutStep{noAuto: true, title: tx("The map editor", "Der Map-Editor"), target: "ge_maped",
		text: tx("F9 opens the map editor: paint characters and blocks right on the map, with the yellow lines of the rooms, the actions of the game shown over it and a preview of a room with the HUD. Under “Rooms” the map grows by whole rooms; the auto-tile tool (9) puts corners and edges by itself. Every change goes into the game. Open it and go back.",
			"F9 öffnet den Map-Editor: Male Zeichen und Blöcke direkt auf die Karte, mit den gelben Linien der Räume, den Aktionen des Spiels darüber und einer Vorschau eines Raums mit HUD. Unter „Räume“ wächst die Karte um ganze Räume; das Auto-Kachel-Werkzeug (9) setzt Ecken und Ränder selbst. Jede Änderung geht ins Spiel. Öffne ihn und geh zurück."),
		done: func(a *App) bool {
			if a.mp != nil && a.mp.open {
				a.tut.flags["map"] = true
			}
			return a.tut.flags["map"] && !(a.mp != nil && a.mp.open)
		},
		enter: func(a *App) { a.tut.flags["map"] = false },
		show: func(a *App) {
			if a.mp != nil && a.mp.open {
				a.closeMapEditor()
			} else {
				a.gameEditMap()
			}
		}})
	return steps
}
