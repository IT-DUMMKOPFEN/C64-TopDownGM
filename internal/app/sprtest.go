package app

import (
	"fmt"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- Sprite editor: figures of several sprites in motion -------------------------------------------

// sprTest: what the test shows: sprites in a row of the list, or a figure of the game.
type sprTest struct {
	w, h   int
	first  int
	frames int
	byPart bool // all pictures of the first sprite, then all of the second … (else picture by picture)
	speed  int  // frames of the C64 per picture
	pong   bool
	play   bool
	start  int64
	at     int // the picture shown while it stands
	figure int // 0 own choice, 1 player, 2..6 enemies 1..5
	dir    int // … direction
	big    bool
}

var sprTestSizes = [][2]int{{1, 1}, {1, 2}, {2, 1}, {2, 2}, {2, 3}, {3, 2}, {3, 3}, {4, 2}, {4, 4}}

// testPart: one sprite of a picture and where it is (pixels from the top left).
type testPart struct {
	spr    int
	x, y   int
	mirror bool
}

// testPicture: the sprites of picture n of the test; the size of the whole.
func (a *App) testPicture(n int) (parts []testPart, w, h int) {
	t := &a.spr.test
	if t.figure == 0 {
		w, h = t.w*c64.SpriteW, t.h*c64.SpriteH
		for i := 0; i < t.w*t.h; i++ {
			s := t.first + n*t.w*t.h + i
			if t.byPart {
				s = t.first + i*t.frames + n
			}
			parts = append(parts, testPart{spr: s, x: i % t.w * c64.SpriteW, y: i / t.w * c64.SpriteH})
		}
		return parts, w, h
	}
	p := a.ge.p
	ac := &p.Player
	if t.figure > 1 {
		ac = &p.Enemies[t.figure-2]
	}
	dir, mirror := t.dir, false
	if ac.Mirror && dir >= 5 && dir <= 7 {
		dir, mirror = map[int]int{5: 3, 6: 2, 7: 1}[dir], true
	}
	return []testPart{{spr: ac.Frames[dir][[]int{0, 1, 2, 1}[n%4]], mirror: mirror}}, c64.SpriteW, c64.SpriteH
}

// testCount: how many pictures the test has.
func (a *App) testCount() int {
	t := &a.spr.test
	switch {
	case t.figure == 0:
		return max(1, t.frames)
	}
	return 4 // 1 2 3 2
}

// testAt: the picture to show now.
func (a *App) testAt() int {
	t := &a.spr.test
	n := a.testCount()
	if !t.play || n < 2 {
		return clampI(t.at, 0, n-1)
	}
	a.needAnim = true
	k := int((a.now - t.start) / int64(20*max(1, t.speed)))
	if t.pong {
		if k %= 2*n - 2; k >= n {
			k = 2*n - 2 - k
		}
		return k
	}
	return k % n
}

// drawTest draws picture n at (x, y), z: pixel size.
func (a *App) drawTest(n, x, y, z int) {
	b := a.spr.bank
	parts, _, _ := a.testPicture(n)
	for _, p := range parts {
		if p.spr < 0 || p.spr >= len(b.Sprites) {
			continue
		}
		s := b.Sprites[p.spr]
		if p.mirror {
			s.FlipH()
		}
		a.drawSprite(b, &s, x+p.x*z, y+p.y*z, z, z, 255)
	}
}

// sprTestPanel: figures of several sprites in motion (big players and bosses).
func (a *App) sprTestPanel(x, y, w int) int {
	e := a.spr
	t := &e.test
	u := &a.ui
	m := a.img
	th := a.th
	b := e.bank
	if t.w == 0 {
		*t = sprTest{w: 1, h: 2, frames: 2, speed: 8, dir: 2}
	}
	// what
	names := []string{T("Sprites from the list"), T("Player")}
	for i := range a.ge.p.Enemies {
		names = append(names, fmt.Sprintf(T("Enemy type %d"), i+1))
	}
	t.figure = clampI(t.figure, 0, len(names)-1)
	if u.Button("sp_tfl", gfx.Rect{X: x, Y: y, W: 26, H: 24}, "◂") {
		t.figure, t.at = (t.figure+len(names)-1)%len(names), 0
	}
	mid := gfx.Rect{X: x + 30, Y: y, W: w - 60, H: 24}
	m.Fill(mid, th.Btn)
	m.Frame(mid, th.BtnBorder)
	m.TextC(font.UI, mid, gfx.Elide(font.UI, names[t.figure], mid.W-8), th.Text)
	if c, _ := u.press("sp_tfm", mid, 0); c {
		t.figure, t.at = (t.figure+1)%len(names), 0
	}
	u.Tip("sp_tfm", mid, "Sprites in a row of the list, or a figure of the game")
	if u.Button("sp_tfr", gfx.Rect{X: x + w - 26, Y: y, W: 26, H: 24}, "▸") {
		t.figure, t.at = (t.figure+1)%len(names), 0
	}
	y += 30
	num := func(id, label string, v *int, lo, hi int, tip string, show func(int) string) {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 96, H: 22}, label, th.Text)
		r := gfx.Rect{X: x + 96, Y: y, W: w - 96, H: 22}
		if show == nil {
			show = itoa
		}
		*v = u.SpinnerText(id, r, clampI(*v, lo, hi), lo, hi, 1, show)
		if tip != "" {
			u.Tip(id, r, tip)
		}
		y += 26
	}
	switch {
	case t.figure == 0:
		bw := (w - 8) / 5
		for i, s := range sprTestSizes {
			r := gfx.Rect{X: x + i%5*(bw+2), Y: y + i/5*25, W: bw, H: 22}
			if u.ButtonEx("sp_ts"+itoa(i), r, fmt.Sprintf("%d×%d", s[0], s[1]), t.w == s[0] && t.h == s[1], true) {
				t.w, t.h = s[0], s[1]
			}
			u.Tip("sp_ts"+itoa(i), r, fmt.Sprintf("%d sprites across, %d down", s[0], s[1]))
		}
		y += (len(sprTestSizes)+4)/5*25 + 4
		num("sp_tf", "From sprite", &t.first, 0, len(b.Sprites)-1, "The first sprite of the first picture", nil)
		num("sp_tn", "Pictures", &t.frames, 1, 16, "", nil)
		if t.w*t.h > 1 && t.frames > 1 {
			y = a.panelText(x, y, w, "Order of the sprites in the list:", true)
			for i, n := range []string{"Picture by picture", "Part by part"} {
				if u.Radio("sp_to"+itoa(i), gfx.Rect{X: x, Y: y, W: w, H: 20}, n, t.byPart == (i == 1)) {
					t.byPart = i == 1
				}
				u.Tip("sp_to"+itoa(i), gfx.Rect{X: x, Y: y, W: w, H: 20}, []string{"All sprites of picture 1, then all of picture 2 …", "All pictures of the first sprite, then all of the second …"}[i])
				y += 22
			}
			y += 4
		}
	default:
		num("sp_td", "Direction", &t.dir, 0, game.Dirs-1, "", func(v int) string { return T(game.DirNames[v]) })
	}
	num("sp_tv", "Frames per picture", &t.speed, 1, 50, "How long each picture shows (50 = one second)", nil)
	// the picture
	n := a.testAt()
	parts, pw, ph := a.testPicture(n)
	z := clampI(min((w-10)/pw, 200/ph), 1, 4)
	box := gfx.Rect{X: x, Y: y, W: w, H: ph*z + 10}
	m.Fill(box, a.pal.Colors[b.BG])
	a.drawTest(n, x+(w-pw*z)/2, y+5, z)
	m.Frame(box.Inset(-1), th.Border)
	u.mark("sp_test", box)
	y += box.H + 6
	bw := (w - 8) / 3
	label := "Play"
	if t.play {
		label = "Stop"
	}
	if u.ButtonEx("sp_tplay", gfx.Rect{X: x, Y: y, W: bw, H: 24}, label, t.play, true) {
		t.at, t.play, t.start = n, !t.play, a.now
	}
	if u.Button("sp_tprev", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "◂") {
		t.play, t.at = false, (n+a.testCount()-1)%a.testCount()
	}
	if u.Button("sp_tnext", gfx.Rect{X: x + 2*(bw+4), Y: y, W: bw, H: 24}, "▸") {
		t.play, t.at = false, (n+1)%a.testCount()
	}
	y += 28
	list := ""
	missing := false
	for i, p := range parts {
		if i > 0 {
			list += ", "
		}
		if p.spr < 0 || p.spr >= len(b.Sprites) {
			list += "–"
			missing = true
		} else {
			list += itoa(p.spr)
		}
	}
	y = a.panelText(x, y, w, fmt.Sprintf(T("Picture %d of %d: sprites %s"), n+1, a.testCount(), list), true)
	t.pong = u.Checkbox("sp_tpp", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Ping-pong", t.pong)
	y += 26
	t.big = u.Checkbox("sp_tbig", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Show it large in the middle", t.big)
	y += 26
	same := len(parts) > 1 && !missing
	gw, gh := pw/c64.SpriteW, len(parts)/max(1, pw/c64.SpriteW)
	if u.ButtonEx("sp_tedit", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Edit this picture as a group", false, same) && same {
		e.push()
		b.GroupW, b.GroupH, b.Group = gw, gh, nil
		for _, p := range parts {
			b.Group = append(b.Group, p.spr)
		}
		b.ClampGroup()
		e.groupView, e.pickSlot, t.play, t.big, t.at = true, -1, false, false, n
	}
	u.Tip("sp_tedit", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Its sprites become the sprite group in the middle: draw across them")
	return y + 30
}

// sprTestLarge shows the test over the work area.
func (a *App) sprTestLarge(area gfx.Rect) {
	m := a.img
	n := a.testAt()
	_, pw, ph := a.testPicture(n)
	z := max(1, min((area.W-40)/pw, (area.H-40)/ph))
	z = min(z, 12)
	m.Fill(area, a.pal.Colors[a.spr.bank.BG])
	a.drawTest(n, area.X+(area.W-pw*z)/2, area.Y+(area.H-ph*z)/2, z)
}
