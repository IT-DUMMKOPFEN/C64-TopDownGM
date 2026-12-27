package app

import (
	"fmt"
	"math"
	"strings"

	"c64topdowngm/internal/asm6502"
	"c64topdowngm/internal/c64emu"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- Films: moving pictures for the short guides ----------------------------------------------------
//
// A film is not a stored video: a second, invisible copy of the program does the work of one step of
// a guide with a scripted mouse, and the game runs in the C64 emulator. So the pictures always have
// the look, the language and the functions of this version (howto_test.go plays them all).

const (
	filmW, filmH         = 1264, 660 // the invisible window
	filmViewW, filmViewH = 640, 400  // the part of it a film shows (the C64 screen, doubled)
)

type noHost struct{}

func (noHost) OpenFile(string, []Filter, string) (string, bool)                 { return "", false }
func (noHost) SaveFile(string, []Filter, string, string, string) (string, bool) { return "", false }
func (noHost) Ask(string, string) int                                           { return 1 }
func (noHost) Info(string, string)                                              {}
func (noHost) Quit()                                                            {}
func (noHost) SetTitle(string)                                                  {}
func (noHost) ReadFile(string) ([]byte, error)                                  { return nil, fmt.Errorf("film") }
func (noHost) WriteFile(string, []byte) error                                   { return fmt.Errorf("film") }

// newGhost: a copy of the program for a film; it saves nothing and makes no sound.
func (a *App) newGhost(p *game.Project) *App {
	g := &App{host: noHost{}, menuOpen: -1, flash: map[int]int64{}, ghost: true}
	g.set = a.set
	g.set.Mute, g.set.Recent, g.set.TestWalls, g.set.TestGod = true, nil, false, false
	g.applyTheme()
	g.palIdx, g.pal = a.palIdx, a.pal
	g.ui.in = &g.in
	g.openGameEditor()
	g.ge.p = p
	g.Resize(filmW, filmH)
	g.in.MX, g.in.MY = filmW/2, filmH/2
	return g
}

// what the parts of a script do
const (
	fTo    = iota // the mouse goes to a widget (id)
	fCell         // … to a cell of the map (or of the picture in an editor)
	fClick        // a click (n: button)
	fDrag         // cells painted with the button held
	fKey          // a key (txt: how it is shown)
	fType         // text typed
	fWait         // a pause
	fDo           // f, at once
	fWide         // the whole window for a moment
	fShow         // a key is named (nothing is pressed)
	fPlay         // the game runs with a scripted joystick
	fSlide        // from a widget's place to another with the button held (id → id2)
)

type fop struct {
	kind    int
	id, id2 string
	x, y, n int
	grid    [4]int // place in a grid of characters or sprites: column, row, columns, rows
	txt     [2]string
	cells   [][2]int
	cellsOf func(g *App) [][2]int // … found when the film is there
	key     KeyEvent
	f       func(g *App)
}

type film struct {
	g     *App
	ops   []fop
	i, t  int // the part running and its time (ms)
	begun bool
	done  bool
	err   string
	fast  bool

	mx, my, sx, sy float64 // mouse, and where it started from
	tx, ty         float64
	camX, camY     float64 // middle of the view
	zoom           float64 // 0: the whole window … 1: 1:1
	wide           bool
	ring           gfx.Rect // the goal of the mouse
	ringOn         bool
	click          int // ms since the click
	badge          string
	badgeT         int
	pos            int // place in cells or text

	emu    *c64emu.Machine
	joy    []joyPart
	joyI   int
	joyT   int
	emuAcc int
	offX   int // from there to the middle of the player
	offY   int
	oact   int // where the game keeps the player and the enemies

	target string // the last widget (for "Where is it?")
}

type joyPart struct {
	joy         byte
	fire, space bool
	n           int
	to          int  // walk to this column of the room (-1: a time)
	vert        bool // … to this row
}

func newFilm(g *App, ops []fop) *film {
	return &film{g: g, ops: ops, mx: filmW / 2, my: filmH / 2, camX: filmW / 2, camY: filmH / 2, click: 9999, badgeT: 9999, zoom: 1}
}

// total: about how long it runs (ms), for the progress line.
func (o *fop) dur() int {
	switch o.kind {
	case fTo, fCell:
		return 900
	case fClick:
		return 350
	case fDrag:
		return 200 + 90*len(o.cells)
	case fSlide:
		return 1100
	case fKey:
		return 800
	case fType:
		return 60*len([]rune(o.txt[lang()])) + 300
	case fWait:
		return o.n
	case fShow:
		return 1000
	case fWide:
		return o.n + 500
	case fPlay:
		n := 0
		for _, p := range parseJoy(o.txt[0]) {
			n += p.n
		}
		return n * 20
	}
	return 0
}

func (f *film) progress() float64 {
	all, now := 0, 0
	for i := range f.ops {
		d := f.ops[i].dur()
		all += d
		if i < f.i {
			now += d
		} else if i == f.i {
			now += min(d, f.t)
		}
	}
	if all == 0 {
		return 1
	}
	return float64(now) / float64(all)
}

// parseJoy: "R60 RU20 .10 F4": directions L R U D, F fire, S space, a dot: nothing; frames.
// "G14": walk to column 14 of the room, "V6": to row 6.
func parseJoy(s string) []joyPart {
	var out []joyPart
	for _, w := range strings.Fields(s) {
		p := joyPart{to: -1}
		for _, c := range w {
			switch {
			case c >= '0' && c <= '9':
				p.n = p.n*10 + int(c-'0')
			case c == 'G':
				p.to = 0
			case c == 'V':
				p.to, p.vert = 0, true
			case c == 'U':
				p.joy |= 1
			case c == 'D':
				p.joy |= 2
			case c == 'L':
				p.joy |= 4
			case c == 'R':
				p.joy |= 8
			case c == 'F':
				p.fire = true
			case c == 'S':
				p.space = true
			}
		}
		if p.to >= 0 {
			p.to, p.n = p.n, 60
		}
		out = append(out, p)
	}
	return out
}

func (f *film) frame() {
	f.g.in.MX, f.g.in.MY = int(f.mx), int(f.my)
	f.g.Frame()
	if f.g.RunDeferred() {
		f.g.Frame()
	}
}

func (f *film) fail(s string, v ...any) {
	if f.err == "" {
		f.err = fmt.Sprintf("part %d: ", f.i) + fmt.Sprintf(s, v...)
	}
}

// markOf finds a widget; its side panel scrolls when it is out of sight.
func (f *film) markOf(id string) (gfx.Rect, bool) {
	g := f.g
	for k := 0; k < 8; k++ {
		f.frame()
		mk, ok := g.ui.marks[id]
		if !ok {
			if k > 1 {
				break
			}
			continue
		}
		r := mk.r
		if mk.panel == "" || r.Y >= mk.clip.Y+4 && r.Y+min(r.H, 60) <= mk.clip.Bottom()-4 {
			return r, true
		}
		old := g.edScroll[mk.panel]
		g.edScroll[mk.panel] = old + r.Y - mk.clip.Y - mk.clip.H/3
		f.frame()
		if g.edScroll[mk.panel] == old {
			return r, true // (as far as it goes)
		}
	}
	f.fail("no widget %q", id)
	return gfx.Rect{}, false
}

// cellRect: a cell of the map, of the screen or of the sprite in the editor that is open.
func (f *film) cellRect(x, y int) gfx.Rect {
	g := f.g
	switch {
	case g.mp != nil && g.mp.open:
		e := g.mp
		z := e.zoom
		return gfx.Rect{X: e.canvas.X + (x*8-e.sx)*z, Y: e.canvas.Y + (y*8-e.sy)*z, W: 8 * z, H: 8 * z}
	case g.pet != nil && g.pet.open:
		z := g.pet.zoom
		return gfx.Rect{X: g.pet.canvas.X + x*8*z, Y: g.pet.canvas.Y + y*8*z, W: 8 * z, H: 8 * z}
	case g.spr != nil && g.spr.open:
		z := g.spr.z
		return gfx.Rect{X: g.spr.canvas.X + x*z, Y: g.spr.canvas.Y + y*z, W: z, H: z}
	case g.ge.view == 1:
		z := g.ge.scrZ
		return gfx.Rect{X: g.ge.scrX + x*8*z, Y: g.ge.scrY + y*8*z, W: 8 * z, H: 8 * z}
	}
	e := g.ge
	z := e.zoom
	return gfx.Rect{X: e.canvas.X + (x*8-e.sx)*z, Y: e.canvas.Y + (y*8-e.sy)*z, W: 8 * z, H: 8 * z}
}

func mid(r gfx.Rect) (float64, float64) {
	return float64(r.X + r.W/2), float64(r.Y + min(r.H/2, 60))
}

func ease(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}

// step runs the film for dt milliseconds.
func (f *film) step(dt int) {
	g := f.g
	f.click += dt
	f.badgeT += dt
	g.now += int64(dt)
	g.ui.now = g.now
	if f.done {
		return
	}
	if f.i >= len(f.ops) {
		f.done = true
		return
	}
	o := &f.ops[f.i]
	next := func() { f.i++; f.t, f.begun, f.pos = 0, false, 0 }
	first := !f.begun
	f.begun = true
	f.t += dt
	press := func(btn int) {
		g.in.Down[btn], g.in.Pressed[btn] = true, true
		f.click = 0
		f.frame()
	}
	release := func(btn int) {
		g.in.Down[btn], g.in.Released[btn] = false, true
		f.frame()
	}
	goTo := func(ms int) bool { // true: arrived
		if f.fast || f.t >= ms {
			f.mx, f.my = f.tx, f.ty
			f.frame()
			return true
		}
		k := ease(float64(f.t) / float64(ms))
		f.mx, f.my = f.sx+(f.tx-f.sx)*k, f.sy+(f.ty-f.sy)*k
		f.frame()
		return false
	}
	switch o.kind {
	case fTo, fCell:
		if first {
			f.sx, f.sy = f.mx, f.my
			if o.kind == fTo {
				r, ok := f.markOf(o.id)
				if !ok {
					next()
					return
				}
				if o.grid[2] < 0 { // the picker of sprites
					cw, ch := 54, 48
					if len(g.ge.p.Sprites) > 30 {
						cw, ch = 30, 26
					}
					per := max(1, r.W/cw)
					r = gfx.Rect{X: r.X + o.grid[0]%per*cw, Y: r.Y + o.grid[0]/per*ch, W: cw - 2, H: ch - 2}
				} else if o.grid[2] > 0 {
					cw, ch := r.W/o.grid[2], r.H/o.grid[3]
					r = gfx.Rect{X: r.X + o.grid[0]*cw, Y: r.Y + o.grid[1]*ch, W: cw, H: ch}
				}
				f.ring, f.target = r, o.id
			} else {
				f.frame()
				f.ring = f.cellRect(o.x, o.y)
				if f.ring.X < 0 || f.ring.Y < 0 || f.ring.X > filmW || f.ring.Y > filmH {
					f.fail("cell %d,%d is out of sight", o.x, o.y)
				}
			}
			f.ringOn = true
			f.tx, f.ty = mid(f.ring)
		}
		if goTo(750) && (f.fast || f.t >= 900) {
			next()
		}
	case fClick:
		if first {
			press(o.n)
			if f.fast {
				release(o.n)
				f.frame()
				next()
				return
			}
			f.pos = 1
			return
		}
		if f.pos == 1 && f.t >= 110 {
			release(o.n)
			f.pos = 2
			f.ringOn = false
		} else {
			f.frame()
		}
		if f.pos == 2 && f.t >= 350 {
			next()
		}
	case fDrag:
		if first {
			if o.cellsOf != nil {
				o.cells = o.cellsOf(g)
			}
			f.ringOn = false
			f.frame()
			f.mx, f.my = mid(f.cellRect(o.cells[0][0], o.cells[0][1]))
			f.frame()
			press(o.n)
			f.pos = 1
		}
		for f.pos < len(o.cells) && (f.fast || f.t >= 200+f.pos*90) {
			f.mx, f.my = mid(f.cellRect(o.cells[f.pos][0], o.cells[f.pos][1]))
			f.frame()
			f.pos++
		}
		if f.pos >= len(o.cells) {
			release(o.n)
			next()
			return
		}
		f.frame()
	case fSlide:
		if first {
			f.ringOn = false
			r, ok := f.markOf(o.id)
			q, ok2 := f.markOf(o.id2)
			if !ok || !ok2 {
				next()
				return
			}
			f.mx, f.my = mid(r)
			f.sx, f.sy = f.mx, f.my
			f.tx, f.ty = mid(q)
			f.frame()
			press(0)
		}
		n := 1000
		if f.fast { // (all places between must be touched)
			for k := 0; k <= 40; k++ {
				f.mx, f.my = f.sx+(f.tx-f.sx)*float64(k)/40, f.sy+(f.ty-f.sy)*float64(k)/40
				f.frame()
			}
		}
		if goTo(n) {
			release(0)
			next()
		}
	case fKey:
		if first {
			f.badge, f.badgeT = o.txt[lang()], 0
			f.ringOn = false
		}
		if f.pos == 0 && (f.fast || f.t >= 350) {
			f.pos = 1
			g.KeyDown(o.key.Key, o.key.Mods)
			f.frame()
			g.KeyUp(o.key.Key, Mods{})
			g.in.Mods = Mods{}
			f.frame()
		} else {
			f.frame()
		}
		if f.fast || f.t >= 800 {
			next()
		}
	case fShow:
		if first {
			f.badge, f.badgeT = o.txt[lang()], 0
			f.ringOn = false
		}
		f.frame()
		if f.fast || f.t >= 1000 {
			next()
		}
	case fType:
		s := []rune(o.txt[lang()])
		f.ringOn = false
		for f.pos < len(s) && (f.fast || f.t >= f.pos*60) {
			g.Char(s[f.pos])
			f.pos++
			f.frame()
		}
		if f.pos >= len(s) && (f.fast || f.t >= len(s)*60+300) {
			next()
		} else {
			f.frame()
		}
	case fWait:
		f.ringOn = false
		f.frame()
		if f.fast || f.t >= o.n {
			next()
		}
	case fDo:
		o.f(g)
		f.frame()
		next()
	case fWide:
		f.wide = f.t < o.n
		f.frame()
		if f.fast || f.t >= o.n+500 {
			f.wide = false
			next()
		}
	case fPlay:
		if f.fast && o.n == 0 { // (seen only; the test plays it)
			next()
			return
		}
		if first {
			f.startGame()
			f.joy, f.joyI, f.joyT, f.emuAcc = parseJoy(o.txt[0]), 0, 0, 0
			if f.emu == nil {
				next()
				return
			}
		}
		f.emuAcc += dt
		for (f.emuAcc >= 20 || f.fast) && f.joyI < len(f.joy) {
			f.emuAcc -= 20
			p := &f.joy[f.joyI]
			if p.to >= 0 {
				p.joy, p.n = f.walk(p.to, p.vert), 400
				if p.joy == 0 {
					p.n = 0
				}
			}
			f.emu.Joy, f.emu.Fire, f.emu.Space = p.joy, p.fire, p.space
			f.emu.Run(1)
			if f.joyT++; f.joyT >= p.n {
				f.joyI, f.joyT = f.joyI+1, 0
			}
		}
		if f.joyI >= len(f.joy) {
			if !f.fast {
				f.emu = nil
			}
			next()
		}
	}
}

// startGame builds the game of the film and starts it (past the title).
func (f *film) startGame() {
	g := f.g
	g.gameLinkSyncAll()
	src, _, err := g.ge.p.Source()
	if err != nil {
		f.fail("game: %v", err)
		return
	}
	r, err := asm6502.Assemble(src)
	if err != nil {
		f.fail("game: %v", err)
		return
	}
	f.oact = r.Labels["oact"]
	m := c64emu.New(r.PRG(), uint16(r.Labels["start"]))
	for i := 0; i < 400 && m.RAM[0x15] != 1; i++ {
		m.Fire = i > 20 && i/6%2 == 0
		m.Run(1)
	}
	if m.RAM[0x15] != 1 {
		f.fail("the game does not start")
		return
	}
	m.Fire = false
	m.Run(10)
	f.offX, f.offY = int(m.RAM[r.Labels["tcxo"]]), int(m.RAM[r.Labels["tcyo"]])
	f.emu = m
}

// walk: the direction to a column (or row) of the room (0: there).
func (f *film) walk(to int, vert bool) byte {
	if f.emu.RAM[0x15] != 1 { // the game is over
		return 0
	}
	p := f.oact
	if vert {
		switch d := to*8 + 4 - (int(f.emu.RAM[p+48]) + f.offY) + 32; {
		case d > 2:
			return 2
		case d < -2:
			return 1
		}
		return 0
	}
	switch d := to*8 + 4 - int(int16(uint16(f.emu.RAM[p+16])|uint16(f.emu.RAM[p+32])<<8)) - f.offX; {
	case d > 2:
		return 8
	case d < -2:
		return 4
	}
	return 0
}

// run plays the whole film at once (for the state after it).
func (f *film) run() {
	f.fast = true
	for n := 0; !f.done && n < 10000; n++ {
		f.step(20)
	}
	f.fast = false
}

// camera moves the view.
func (f *film) camera(dt, vw, vh int) {
	goal := 1.0
	if f.wide {
		goal = 0
	}
	step := float64(dt) / 450
	if f.zoom < goal {
		f.zoom = math.Min(goal, f.zoom+step)
	} else {
		f.zoom = math.Max(goal, f.zoom-step)
	}
	// where the mouse is, or where it goes; it may move freely in the middle of the view
	x, y := f.mx, f.my
	if f.ringOn {
		x, y = f.tx, f.ty
	}
	cx, cy := f.camX, f.camY
	mx, my := float64(vw)*0.30, float64(vh)*0.27
	if d := x - cx; d > mx {
		cx = x - mx
	} else if d < -mx {
		cx = x + mx
	}
	if d := y - cy; d > my {
		cy = y - my
	} else if d < -my {
		cy = y + my
	}
	cx = math.Max(float64(vw/2), math.Min(float64(filmW-vw/2), cx))
	cy = math.Max(float64(vh/2), math.Min(float64(filmH-vh/2), cy))
	k := math.Min(1, float64(dt)/220)
	f.camX += (cx - f.camX) * k
	f.camY += (cy - f.camY) * k
}

// draw shows the film in r.
func (f *film) draw(m *gfx.Image, r gfx.Rect, th *Theme) {
	old := m.SetClip(r.Intersect(m.Clip))
	defer m.SetClip(old)
	if f.emu != nil {
		f.drawGame(m, r)
		return
	}
	src := f.g.img
	// the part shown: between the whole window and 1:1
	z := ease(f.zoom)
	full := float64(filmW)
	if float64(filmH)*float64(r.W)/float64(r.H) > full {
		full = float64(filmH) * float64(r.W) / float64(r.H)
	}
	w := full + (float64(r.W)-full)*z
	h := w * float64(r.H) / float64(r.W)
	x0 := filmW/2 + (f.camX-filmW/2)*z - w/2
	y0 := filmH/2 + (f.camY-filmH/2)*z - h/2
	s := w / float64(r.W)
	if z == 1 {
		x0, y0 = math.Round(x0), math.Round(y0)
	}
	c := m.Clip
	at := func(x, y int) uint32 {
		if x < 0 || y < 0 || x >= src.W || y >= src.H {
			return th.Bg
		}
		return src.Pix[y*src.W+x]
	}
	for y := c.Y; y < c.Bottom(); y++ {
		fy := y0 + float64(y-r.Y)*s
		for x := c.X; x < c.Right(); x++ {
			fx := x0 + float64(x-r.X)*s
			if s <= 1.001 {
				m.Pix[y*m.W+x] = at(int(fx+0.001), int(fy+0.001))
				continue
			}
			p, q, u, v := at(int(fx), int(fy)), at(int(fx+s/2), int(fy)), at(int(fx), int(fy+s/2)), at(int(fx+s/2), int(fy+s/2))
			rb := (p & 0xFF00FF) + (q & 0xFF00FF) + (u & 0xFF00FF) + (v & 0xFF00FF)
			g := (p & 0xFF00) + (q & 0xFF00) + (u & 0xFF00) + (v & 0xFF00)
			m.Pix[y*m.W+x] = rb>>2&0xFF00FF | g>>2&0xFF00
		}
	}
	px := func(x, y float64) (int, int) { return r.X + int((x-x0)/s), r.Y + int((y-y0)/s) }
	if f.ringOn {
		ax, ay := px(float64(f.ring.X), float64(f.ring.Y))
		bx, by := px(float64(f.ring.Right()), float64(f.ring.Bottom()))
		k := 2 + int(3*(0.5+0.5*math.Sin(float64(f.g.now%700)/700*2*math.Pi)))
		for i := 0; i < 3; i++ {
			m.FrameA(gfx.Rect{X: ax - k - i, Y: ay - k - i, W: bx - ax + 2*(k+i), H: by - ay + 2*(k+i)}, 0xFF3070, 230)
		}
	}
	cx, cy := px(f.mx, f.my)
	if f.click < 350 {
		rad := 6 + f.click/18
		al := 255 - f.click*255/350
		for a := 0; a < 64; a++ {
			for w := 0; w < 3; w++ {
				X := cx + int(float64(rad+w)*math.Cos(float64(a)*math.Pi/32))
				Y := cy + int(float64(rad+w)*math.Sin(float64(a)*math.Pi/32))
				m.FillA(gfx.Rect{X: X, Y: Y, W: 2, H: 2}, 0xFF3070, al)
			}
		}
	}
	drawPointer(m, cx, cy)
	if f.badgeT < 1300 && f.badge != "" {
		filmBadge(m, r, f.badge)
	}
}

func filmBadge(m *gfx.Image, r gfx.Rect, s string) {
	w := font.H2.Width(s) + 28
	b := gfx.Rect{X: r.X + (r.W-w)/2, Y: r.Bottom() - 52, W: w, H: 36}
	m.FillA(gfx.Rect{X: b.X + 3, Y: b.Y + 3, W: b.W, H: b.H}, 0, 120)
	m.RoundRect(b, 4, 0x202028)
	m.Frame(b, 0xFFFFFF)
	m.TextC(font.H2, b, s, 0xFFFFFF)
}

// drawGame: the C64 screen, and the joystick below it.
func (f *film) drawGame(m *gfx.Image, r gfx.Rect) {
	pal := f.g.pal.Colors
	c := m.Clip
	for y := c.Y; y < c.Bottom(); y++ {
		sy := 35 + (y-r.Y)*200/r.H
		row := f.emu.Pixels[sy*c64emu.ScreenW:]
		for x := c.X; x < c.Right(); x++ {
			m.Pix[y*m.W+x] = pal[row[32+(x-r.X)*320/r.W]&15]
		}
	}
	if f.joyI >= len(f.joy) {
		return
	}
	// the joystick: cross and fire button
	p := f.joy[f.joyI]
	bx, by := r.Right()-86, r.Y+10
	m.FillA(gfx.Rect{X: bx - 6, Y: by - 6, W: 86, H: 60}, 0, 150)
	key := func(x, y int, on bool) {
		col := uint32(0x606068)
		if on {
			col = 0xFF3070
		}
		m.Fill(gfx.Rect{X: x, Y: y, W: 14, H: 14}, col)
	}
	key(bx+16, by, p.joy&1 != 0)
	key(bx+16, by+32, p.joy&2 != 0)
	key(bx, by+16, p.joy&4 != 0)
	key(bx+32, by+16, p.joy&8 != 0)
	col := uint32(0x606068)
	if p.fire || p.space {
		col = 0xFF3070
	}
	circle(m, bx+62, by+23, 9, col)
}

var pointerShape = []string{
	"X..........", "XX.........", "XoX........", "XooX.......", "XoooX......", "XooooX.....", "XoooooX....", "XooooooX...",
	"XoooooooX..", "XooooooooX.", "XoooooXXXXX", "XooXooX....", "XoXXooX....", "XX..XooX...", "X...XooX...", ".....XX....",
}

func drawPointer(m *gfx.Image, x, y int) {
	put := func(X, Y int, c uint32) {
		if m.Clip.Contains(X, Y) {
			m.Set(X, Y, c)
		}
	}
	for yy, l := range pointerShape {
		for xx := range l {
			if l[xx] == '.' {
				continue
			}
			c := uint32(0xFFFFFF)
			if l[xx] == 'X' {
				c = 0
			}
			put(x+xx, y+yy, c)
		}
	}
}

// --- the words of the scripts -----------------------------------------------------------------------

func to(id string) fop { return fop{kind: fTo, id: id} }

// at: a place in a grid (the character set …).
func at(id string, col, row, cols, rows int) fop {
	return fop{kind: fTo, id: id, grid: [4]int{col, row, cols, rows}}
}

// show: a key that is named only.
func show(en, de string) fop { return fop{kind: fShow, txt: [2]string{en, de}} }
func cell(x, y int) fop      { return fop{kind: fCell, x: x, y: y} }
func click1() fop            { return fop{kind: fClick} }
func rclick() fop            { return fop{kind: fClick, n: 1} }
func wait(ms int) fop        { return fop{kind: fWait, n: ms} }
func do(f func(g *App)) fop  { return fop{kind: fDo, f: f} }
func wide() fop              { return fop{kind: fWide, n: 1000} }

// wideFor: the whole window for so many ms.
func wideFor(ms int) fop        { return fop{kind: fWide, n: ms} }
func play(joy string) fop       { return fop{kind: fPlay, txt: [2]string{joy, joy}} }
func drag(c ...[2]int) fop      { return fop{kind: fDrag, cells: c} }
func rdrag(c ...[2]int) fop     { return fop{kind: fDrag, cells: c, n: 1} }
func slide(from, to string) fop { return fop{kind: fSlide, id: from, id2: to} }
func typed(en, de string) fop   { return fop{kind: fType, txt: [2]string{en, de}} }
func key(k int, m Mods, en, de string) fop {
	return fop{kind: fKey, key: KeyEvent{k, m}, txt: [2]string{en, de}}
}

// tap: to a widget and a click.
func tap(id string) []fop { return []fop{to(id), click1()} }

// tapN: n clicks on a widget (the + of a number …).
func tapN(id string, n int) []fop {
	l := []fop{to(id)}
	for i := 0; i < n; i++ {
		l = append(l, click1())
	}
	return l
}

func tapCell(x, y int) []fop { return []fop{cell(x, y), click1()} }

// script joins parts: a single one or a list.
func script(parts ...any) []fop {
	var out []fop
	for _, p := range parts {
		switch v := p.(type) {
		case fop:
			out = append(out, v)
		case []fop:
			out = append(out, v...)
		default:
			panic("film: part of a script")
		}
	}
	return out
}

// box: the cells from (x0, y0) to (x1, y1), row by row like a hand paints them.
func box(x0, y0, x1, y1 int) [][2]int {
	var out [][2]int
	for y := y0; y <= y1; y++ {
		for i := 0; i <= x1-x0; i++ {
			x := x0 + i
			if (y-y0)%2 == 1 {
				x = x1 - i
			}
			out = append(out, [2]int{x, y})
		}
	}
	return out
}
