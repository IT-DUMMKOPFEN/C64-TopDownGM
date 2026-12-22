package app

import (
	"fmt"
	"time"

	"c64topdowngm/internal/c64emu"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- Room overview: all rooms as small pictures; show, test, copy, paste, swap, tune ----------------

type roomsDialog struct {
	sel    int
	clip   int // room copied (-1: none)
	swap   bool
	thumbs map[int][]uint32
	gen    int
	tw, th int
}

func (d *roomsDialog) Title() string          { return "Rooms" }
func (d *roomsDialog) Size(a *App) (int, int) { return min(a.W-40, 900), min(a.H-40, 640) }

func (a *App) openRooms() {
	a.modal = &roomsDialog{sel: a.ge.section, clip: -1}
}

func (d *roomsDialog) Draw(a *App, r gfx.Rect) {
	e := a.ge
	p := e.p
	u := &a.ui
	m := a.img
	th := a.th
	nsx, nsy := p.Sections()
	n := nsx * nsy
	d.sel = clampI(d.sel, 0, n-1)
	d.tw, d.th = 128, 80
	if d.thumbs == nil || d.gen != e.gen {
		d.thumbs, d.gen = map[int][]uint32{}, e.gen
	}
	// the grid of rooms (as on the map: nsx across)
	cw, ch := d.tw+8, d.th+22
	gridH := r.H - 120
	per := max(1, min(nsx, (r.W)/cw))
	rows := (n + per - 1) / per
	y0 := r.Y
	for i := 0; i < n; i++ {
		cx, cy := r.X+(i%per)*cw, y0+(i/per)*ch
		if cy+ch > r.Y+gridH {
			break
		}
		tr := gfx.Rect{X: cx, Y: cy, W: d.tw, H: d.th}
		img := d.thumbs[i]
		if img == nil {
			img = a.roomThumb(i, d.tw, d.th)
			d.thumbs[i] = img
		}
		for yy := 0; yy < d.th; yy++ {
			copy(m.Pix[(tr.Y+yy)*m.W+tr.X:(tr.Y+yy)*m.W+tr.X+d.tw], img[yy*d.tw:(yy+1)*d.tw])
		}
		col := th.Border
		if i == d.sel {
			col = th.Accent
			m.Frame(tr.Inset(-2), col)
		}
		m.Frame(tr.Inset(-1), col)
		lbl := fmt.Sprintf(T("Room %d,%d"), i%nsx, i/nsx)
		if s := p.RoomSong(i); s > 0 {
			lbl += fmt.Sprintf(" ♪%d", s)
		}
		m.TextL(font.UI, gfx.Rect{X: cx, Y: cy + d.th + 2, W: d.tw, H: 18}, lbl, th.TextDim)
		if u.hover(tr) && a.in.Pressed[0] {
			if d.swap {
				e.push()
				p.SwapRooms(d.sel, i)
				d.swap = false
				a.setStatus(fmt.Sprintf(T("Rooms %d and %d swapped"), d.sel, i))
			}
			d.sel = i
			if a.in.Double {
				a.roomsShow(i)
				a.closeModal(false)
				return
			}
		}
	}
	_ = rows
	u.mark("rooms_grid", gfx.Rect{X: r.X, Y: y0, W: per * cw, H: gridH})
	// the selected room
	y := r.Y + gridH + 6
	sx, sy := d.sel%nsx, d.sel/nsx
	m.TextL(font.UIB, gfx.Rect{X: r.X, Y: y, W: 300, H: 20}, fmt.Sprintf(T("Room %d,%d"), sx, sy), th.Text)
	if p.SID != nil {
		m.TextL(font.UI, gfx.Rect{X: r.X + 320, Y: y, W: 150, H: 22}, "Tune of the room", th.Text)
		show := func(v int) string {
			if v == 0 {
				return T("keep the tune")
			}
			return fmt.Sprintf(T("tune %d"), v)
		}
		if v := u.SpinnerText("rooms_song", gfx.Rect{X: r.X + 470, Y: y, W: 170, H: 22}, p.RoomSong(d.sel), 0, 32, 1, show); v != p.RoomSong(d.sel) {
			e.push()
			p.SetRoomSong(d.sel, v)
		}
		u.Tip("rooms_song", gfx.Rect{X: r.X + 470, Y: y, W: 170, H: 22}, "The tune (sub-tune of the SID file) that starts when the player enters this room; “keep” leaves the tune that plays")
	}
	y += 30
	bw := (r.W - 5*6) / 6
	btn := func(i int, id, label, tip string, on bool) bool {
		br := gfx.Rect{X: r.X + i*(bw+6), Y: y, W: bw, H: 28}
		c := u.ButtonEx(id, br, label, false, on)
		u.Tip(id, br, tip)
		return c && on
	}
	if btn(0, "rooms_show", "Show on the map", "Shows this room in the map view (also: double click)", true) {
		a.roomsShow(d.sel)
		a.closeModal(false)
		return
	}
	if btn(1, "rooms_test", "Test from here", "Starts the game test in this room (Shift+F5)", true) {
		room := d.sel
		a.closeModal(false)
		a.later(func() { a.gameTestFrom(room) })
		return
	}
	if btn(2, "rooms_copy", "Copy", "Remembers this room", true) {
		d.clip = d.sel
		a.setStatus(fmt.Sprintf(T("Room %d,%d copied"), sx, sy))
	}
	if btn(3, "rooms_paste", "Paste here", "Puts the copied room over this one: characters, actions (without starts and goals), edges, tune", d.clip >= 0 && d.clip != d.sel) {
		e.push()
		p.CopyRoom(d.clip, d.sel)
		a.setStatus(fmt.Sprintf(T("Room %d,%d pasted"), sx, sy))
	}
	label := "Swap with …"
	if d.swap {
		label = "Click a room …"
	}
	if btn(4, "rooms_swap", label, "Exchanges this room with the next room you click", true) {
		d.swap = !d.swap
	}
	if btn(5, "rooms_close", "Close", "", true) {
		a.closeModal(false)
	}
}

// roomsShow: the map view at room n.
func (a *App) roomsShow(n int) {
	e := a.ge
	fw, fh := game.FieldSize(e.p.HUD.Pos)
	nsx, _ := e.p.Sections()
	e.view, e.section = 0, n
	e.sx, e.sy = (n%nsx)*fw*8, (n/nsx)*fh*8
	e.clampView()
}

// roomThumb: room n as the game shows it (with HUD), w × h pixels.
func (a *App) roomThumb(n, w, h int) []uint32 {
	px := a.roomPixels(a.ge.p, a.ge.p.Map, n)
	out := make([]uint32, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out[y*w+x] = a.pal.Colors[px[(y*200/h)*320+x*320/w]&15]
		}
	}
	return out
}

// gameTestFrom: the game test, starting in room n (-1: the room of the map view), without damage
// when the setting says so.
func (a *App) gameTestFrom(n int) {
	e := a.ge
	if n < 0 {
		n = e.section
	}
	q := e.p.TestFrom(n, a.set.TestGod)
	prg, rep, err := q.PRG()
	if err != nil {
		a.host.Info(AppName, T("The game cannot be built:")+"\n\n"+T(err.Error()))
		return
	}
	_ = rep
	e.tests++
	a.modal = &emuDialog{m: c64emu.New(prg, prgStart(prg)), last: time.Now(), title: "Game test from a room", game: true, proj: q,
		hint: "Cursor keys = joystick · Ctrl or Enter = fire · W = walls and deadly cells · M = sound · Esc closes"}
	nsx, _ := e.p.Sections()
	a.setStatus(fmt.Sprintf(T("Test from room %d,%d – press fire on the title"), n%nsx, n/nsx))
}
