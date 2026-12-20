package app

import (
	"time"

	"c64topdowngm/internal/audio"
	"c64topdowngm/internal/c64emu"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/gfx"
	"c64topdowngm/internal/sid"
)

// --- The game test: the generated program runs in the built-in C64 emulator -------------------

// emuDialog runs a C64 program in the small emulator; the cursor keys are the joystick.
type emuDialog struct {
	m       *c64emu.Machine
	last    time.Time
	joyLeft int // frames the joystick stays pushed after a short press
	tap     byte
	title   string
	game    bool
	hint    string
	sid     *sid.Chip
	pcm     []int16
}

func (d *emuDialog) Title() string {
	if d.title == "" {
		return T("Viewer (as on the C64)")
	}
	return T(d.title)
}
func (d *emuDialog) Size(a *App) (int, int) {
	return min(a.W-40, c64emu.ScreenW*2+60), min(a.H-40, c64emu.ScreenH*2+150)
}
func (d *emuDialog) Key(a *App, k KeyEvent) {
	dirs := map[int]byte{KeyUp: 1, KeyDown: 2, KeyLeft: 4, KeyRight: 8}
	if b, ok := dirs[k.Key]; ok {
		d.tap, d.joyLeft = b, 4
		d.m.Joy |= b
	}
	if k.Key == KeySpace {
		d.m.Space = true
	}
	if k.Key == 'M' && !k.Mods.Ctrl {
		a.set.Mute = !a.set.Mute
		a.saveSettings()
		if a.set.Mute {
			audio.Stop()
			a.setStatus(T("Sound off (M)"))
		} else {
			a.setStatus(T("Sound on (M)"))
		}
	}
	if k.Key == KeyEsc {
		a.closeModal(true)
	}
}
func (d *emuDialog) Draw(a *App, r gfx.Rect) {
	m := a.img
	th := a.th
	// 50 frames per second of wall time (at most 5 frames at once)
	n := min(5, int(time.Since(d.last)/(20*time.Millisecond)))
	// the joystick: cursor keys held (a short press counts for 4 frames), fire: Ctrl or Enter
	var held byte
	for k, b := range map[int]byte{KeyUp: 1, KeyDown: 2, KeyLeft: 4, KeyRight: 8} {
		if a.in.Held[k] {
			held |= b
		}
	}
	d.m.Fire = a.in.Mods.Ctrl || a.in.Held[KeyEnter]
	for i := 0; i < n; i++ {
		joy := held
		if d.joyLeft > 0 {
			joy |= d.tap
			d.joyLeft--
		}
		d.m.Joy = joy
		if d.sid == nil {
			d.sid = sid.New()
			d.m.SID = d.sid
			d.pcm = make([]int16, sid.Rate/50)
		}
		d.m.Run(1)
		if !a.set.Mute {
			d.sid.Render(d.pcm)
			if audio.Queued() > sid.Rate/5 {
				audio.Stop() // behind: start again with this frame
			}
			audio.Push(d.pcm)
		}
	}
	if n > 0 {
		d.last = d.last.Add(time.Duration(n) * 20 * time.Millisecond)
	}
	a.needAnim = true
	if d.m.Stopped {
		a.closeModal(false)
		a.setStatus(T("The viewer ended (space) – on the C64 it makes a reset"))
		return
	}
	box := gfx.Rect{X: r.X + 10, Y: r.Y + 6, W: r.W - 20, H: r.H - 50}
	sw, sh := c64emu.ScreenW, c64emu.ScreenH
	sc := float64(min(box.W*100/sw, box.H*100/sh)) / 100 // whole numbers from 2× on
	if sc >= 2 {
		sc = float64(int(sc))
	}
	dw, dh := int(float64(sw)*sc), int(float64(sh)*sc)
	dx, dy := box.X+(box.W-dw)/2, box.Y+(box.H-dh)/2
	for y := 0; y < dh; y++ {
		Y := dy + y
		if Y < m.Clip.Y || Y >= m.Clip.Bottom() {
			continue
		}
		row := d.m.Pixels[min(sh-1, int(float64(y)/sc))*sw:]
		for x := 0; x < dw; x++ {
			if X := dx + x; X >= m.Clip.X && X < m.Clip.Right() {
				m.Pix[Y*m.W+X] = a.pal.Colors[row[min(sw-1, int(float64(x)/sc))]&15]
			}
		}
	}
	m.Frame(gfx.Rect{X: dx - 1, Y: dy - 1, W: dw + 2, H: dh + 2}, th.Border)
	hint := "Cursor keys = joystick in port 2 · Space ends the viewer · Esc closes"
	if d.game {
		hint = "Cursor keys = joystick · Ctrl or Enter = fire · M = sound on/off · Space ends · Esc closes"
	}
	if d.hint != "" {
		hint = d.hint
	}
	m.TextC(font.UI, gfx.Rect{X: r.X, Y: r.Bottom() - 36, W: r.W, H: 24}, T(hint), th.TextDim)
}
