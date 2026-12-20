package app

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"

	"c64dpainter/internal/asm6502"
	"c64dpainter/internal/c64"
	"c64dpainter/internal/game"
)

func shotApp(a *App, path string) {
	if path == "" {
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, a.img.W, a.img.H))
	for i, c := range a.img.Pix {
		img.SetRGBA(i%a.img.W, i/a.img.W, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
	}
	f, _ := os.Create(path)
	png.Encode(f, img)
	f.Close()
}

func TestGameEditor(t *testing.T) {
	a := newTestApp(t)
	a.openGameEditor()
	e := a.ge
	p := e.p
	p.Map.Chars[1] = [8]byte{0xff, 0x81, 0x81, 0x81, 0x81, 0x81, 0x81, 0xff}
	p.Map.Colors[1] = 14
	for x := 0; x < p.Map.W; x++ {
		p.Map.Set(x, 0, 1)
		p.Map.Set(x, p.Map.H-1, 1)
	}
	// sprites: two circles of different colours
	for i := 0; i < 4; i++ {
		var s c64.Sprite
		s.Color = byte(i + 1)
		for y := 4; y < 16; y++ {
			for x := 6; x < 18; x++ {
				if (x-12)*(x-12)+(y-10)*(y-10) < 30 {
					s.Set(x, y, 1)
				}
			}
		}
		p.Sprites = append(p.Sprites, s)
	}
	a.Frame()
	// paint walls by dragging, a start, an enemy
	e.kind, e.tool = game.ActWall, gePaint
	cx, cy := e.canvas.X+e.zoom*8*3+4, e.canvas.Y+e.zoom*8*0+4
	a.MouseMove(cx, cy)
	a.Frame()
	a.MouseDown(0, cx, cy, false)
	a.Frame()
	for i := 1; i <= 10; i++ {
		a.MouseMove(cx+i*e.zoom*8, cy)
		a.Frame()
	}
	a.MouseUp(0, cx+10*e.zoom*8, cy)
	a.Frame()
	walls := 0
	for _, ac := range p.Actions {
		if ac.Kind == game.ActWall {
			walls++
		}
	}
	if walls != 11 {
		t.Fatalf("%d walls painted", walls)
	}
	p.SetAction(game.Action{X: 5, Y: 5, Kind: game.ActStart, N: 1})
	p.SetAction(game.Action{X: 20, Y: 8, Kind: game.ActEnemy, AI: game.AIChase})
	p.Player.Frames[game.DirStand] = game.Frames{0, -1, -1}
	p.Enemies[0].Frames[game.DirStand] = game.Frames{1, 2, 3}
	p.HUD.Fields = []game.HUDField{{Kind: game.FieldEnergy, X: 1, Y: 1, Len: 8}, {Kind: game.FieldScore, X: 20, Y: 1}}
	e.selX, e.selY, e.tool = 20, 8, geSelect
	a.Frame()
	shotApp(a, os.Getenv("GE_SHOT1"))
	e.view = 1
	e.tool = geHUDChar
	a.Frame()
	shotApp(a, os.Getenv("GE_SHOT2"))
	// test in the emulator
	a.gameTest()
	d, ok := a.modal.(*mapViewerDialog)
	if !ok {
		t.Fatalf("no test dialog (%s)", e.report)
	}
	for i := 0; i < 60; i++ {
		d.last = d.last.Add(-40 * time.Millisecond)
		a.Frame()
	}
	a.KeyDown(KeyEnter, Mods{})
	for i := 0; i < 20; i++ {
		d.last = d.last.Add(-40 * time.Millisecond)
		a.Frame()
	}
	a.KeyUp(KeyEnter, Mods{})
	for i := 0; i < 40; i++ {
		d.last = d.last.Add(-40 * time.Millisecond)
		a.Frame()
	}
	if d.m.RAM[0x15] != 1 {
		t.Fatalf("game not started in the test dialog")
	}
	m := d.m
	t.Logf("d015 %02x hud %02x spr y %d x %d sec %d px %d", m.VIC[0x15], m.RAM[0xc000+21*40+1], m.VIC[1], m.VIC[0], m.RAM[0x1b], m.RAM[0xbc20+16])
	if src, _, err := p.Source(); err == nil {
		if r, err := asm6502.Assemble(src); err == nil {
			for i := 0; i < 5; i++ {
				m.Run(1)
				best, bv := "", 0
				for k, v := range r.Labels {
					if v <= int(m.CPU.PC) && v > bv && v >= 0x800 {
						best, bv = k, v
					}
				}
				t.Logf("PC $%04x in %s; fflag %d d01a %02x d012 %d d011 %02x evi %d evbase %d ready %d P %02x line %d", m.CPU.PC, best, m.RAM[0x14], m.VIC[0x1a], m.VIC[0x12], m.VIC[0x11], m.RAM[0x18], m.RAM[0x16], m.RAM[0x17], m.CPU.P, m.Line())
			}
		}
	}
	shotApp(a, os.Getenv("GE_SHOT3"))
	a.modal = nil
	// save and load
	data, err := p.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	q, err := game.Load(data)
	if err != nil || len(q.Actions) != len(p.Actions) || len(q.Sprites) != 4 {
		t.Fatalf("load: %v", err)
	}
}
