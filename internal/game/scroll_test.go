package game

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"c64topdowngm/internal/asm6502"
	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/c64emu"
)

// a scrolling test game: 3 × 2 rooms, HUD below or above, walls around, a pattern on the floor
func scrollGame(pos int) *Project {
	p := testGame()
	p.SetHUDPos(pos)
	p.Map.Resize(120, 40)
	for y := 0; y < 40; y++ {
		for x := 0; x < 120; x++ {
			c := uint16(32)
			if (x+y)%7 == 0 {
				c = 2
			}
			p.Map.Set(x, y, c)
		}
	}
	p.Map.Chars[2] = [8]byte{0x18, 0x18, 0, 0, 0, 0, 0, 0}
	p.Map.Colors[2] = 5
	p.Actions = nil
	p.SetAction(Action{X: 20, Y: 10, Kind: ActStart, N: 1})
	p.Scroll = true
	p.HUD.Fields = []HUDField{{Kind: FieldEnergy, X: 1, Y: 2, Len: 8}, {Kind: FieldScore, X: 20, Y: 2}, {Kind: FieldLives, X: 30, Y: 2}}
	p.fixEdges()
	for i := range p.Edges {
		p.Edges[i] = 0
	}
	return p
}

func TestScrollBuilds(t *testing.T) {
	for _, pos := range []int{HUDTop, HUDBottom} {
		p := scrollGame(pos)
		if _, rep, err := p.PRG(); err != nil {
			t.Fatalf("hud %d: %v", pos, err)
		} else {
			t.Logf("hud %d: end $%04x free %d", pos, rep.End, rep.Free)
		}
	}
}

func shotPNG(m *c64emu.Machine, path string) {
	pal := c64.Palettes[c64.FindPalette(c64.DefaultPalette)]
	img := image.NewRGBA(image.Rect(0, 0, c64emu.ScreenW, c64emu.ScreenH))
	for i, v := range m.Pixels {
		c := pal.Colors[v&15]
		img.SetRGBA(i%c64emu.ScreenW, i/c64emu.ScreenW, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
	}
	f, _ := os.Create(path)
	png.Encode(f, img)
	f.Close()
}

func TestScrollRuns(t *testing.T) {
	for _, pos := range []int{HUDBottom, HUDTop} {
		p := scrollGame(pos)
		m := startGame(t, p)
		m.Run(10)
		dir := os.Getenv("SHOTS")
		if dir != "" {
			shotPNG(m, fmt.Sprintf("%s/scroll%d_a.png", dir, pos))
		}
		x0, _ := ppos(m)
		m.Joy = 8
		m.Run(100)
		m.Joy = 0
		m.Run(3)
		x1, _ := ppos(m)
		camx := int(m.RAM[0xbf9b]) | int(m.RAM[0xbf9c])<<8
		t.Logf("hud %d: player x %d → %d, camx %d, sec %d", pos, x0, x1, camx, m.RAM[0x1b])
		if dir != "" {
			shotPNG(m, fmt.Sprintf("%s/scroll%d_b.png", dir, pos))
		}
	}
}

// the field as the map shows it at the camera of the game (static), compared pixel by pixel
func fieldDiff(p *Project, m *c64emu.Machine) (int, string) {
	camx := int(m.RAM[0xbf9b]) | int(m.RAM[0xbf9c])<<8
	camy := int(int16(uint16(m.RAM[0xbf9d]) | uint16(m.RAM[0xbf9e])<<8))
	return fieldDiffAt(p, m, camx, camy)
}

func fieldDiffAt(p *Project, m *c64emu.Machine, camx, camy int) (int, string) {
	return fieldDiffCam(p, m, camx, camy, int(m.RAM[0x19]), int(m.RAM[0x1a]))
}

func fieldDiffCam(p *Project, m *c64emu.Machine, camx, camy, secx, secy int) (int, string) {
	ftop := 99
	if p.HUD.Pos == HUDBottom {
		ftop = 55
	}
	bad := 0
	first := ""
	for line := ftop; line < ftop+148; line++ {
		for xs := 7; xs < 311; xs++ {
			wx := (secx-1)*320 + camx + xs - 7
			wy := (secy-1)*160 + camy + line - ftop
			want := p.BG & 15
			if wx >= 0 && wy >= 0 && wx < p.Map.W*8 && wy < p.Map.H*8 {
				c := p.Map.At(wx/8, wy/8)
				if p.Map.Chars[c][wy&7]&(0x80>>(wx&7)) != 0 {
					want = p.Map.Colors[c] & 15
				}
			}
			got := m.Pixels[(line-16)*c64emu.ScreenW+32+xs] & 15
			if got != want {
				if bad == 0 {
					first = fmt.Sprintf("line %d x %d: got %d want %d (cam %d,%d)", line, xs, got, want, camx, camy)
				}
				bad++
			}
		}
	}
	return bad, first
}

// every fine position, both HUD places: the field shows the map at the camera
func TestScrollPicture(t *testing.T) {
	for _, pos := range []int{HUDBottom, HUDTop} {
		p := scrollGame(pos)
		p.Enemies = p.Enemies // no enemies on the map
		m := startGame(t, p)
		m.HideSprites = true
		m.Run(5)
		checks := 0
		for _, mv := range []struct {
			joy byte
			n   int
		}{{8, 1}, {8, 1}, {8, 1}, {8, 1}, {8, 1}, {8, 1}, {8, 1}, {8, 1}, {8, 1}, {8, 40}, {2, 1}, {2, 1}, {2, 1}, {2, 1}, {2, 1}, {2, 1}, {2, 1}, {2, 1}, {2, 30}, {5, 1}, {5, 1}, {5, 1}, {5, 1}, {5, 1}, {5, 1}, {5, 1}, {5, 50}} {
			m.Joy = mv.joy
			m.Run(mv.n)
			m.Joy = 0
			hist := ""
			still := 0
			for f := 0; f < 100 && still < 4; f++ { // the camera settles, the screen is shown
				c0 := int(m.RAM[0xbf9b]) | int(m.RAM[0xbf9d])<<16
				m.Run(1)
				hist += fmt.Sprintf("%d,%d ", int(m.RAM[0xbf9b])|int(m.RAM[0xbf9c])<<8, m.RAM[0xbf9d])
				if c0 == int(m.RAM[0xbf9b])|int(m.RAM[0xbf9d])<<16 {
					still++
				} else {
					still = 0
				}
			}
			m.Fire = false
			if bad, first := fieldDiff(p, m); bad > 0 {
				t.Errorf("hud %d: %d pixels wrong, first %s; camera %s", pos, bad, first, hist)
				camx := int(m.RAM[0xbf9b]) | int(m.RAM[0xbf9c])<<8
				camy := int(int16(uint16(m.RAM[0xbf9d]) | uint16(m.RAM[0xbf9e])<<8))
				for dy := -9; dy <= 9; dy++ {
					for dx := -9; dx <= 9; dx++ {
						if b, _ := fieldDiffAt(p, m, camx+dx, camy+dy); b < 50 {
							t.Logf("matches cam %+d,%+d (%d bad)", dx, dy, b)
						}
					}
				}
				t.Logf("cbx %d cby %d front %d afs %02x afx %02x ald18 %02x ahd18 %02x", m.RAM[0xbf9f], m.RAM[0xbfa0], m.RAM[0xbfa6], m.RAM[0xbfb0], m.RAM[0xbfb1], m.RAM[0xbfb2], m.RAM[0xbfb3])
				shotPNG(m, fmt.Sprintf("/tmp/ss/bad%d.png", pos))
				break
			}
			checks++
		}
		t.Logf("hud %d: %d positions right", pos, checks)
	}
}

// while moving: every frame shows the map at the camera latched for it (no tearing, no lag)
func TestScrollMotion(t *testing.T) {
	for _, pos := range []int{HUDBottom, HUDTop} {
		p := scrollGame(pos)
		src, _, _ := p.Source()
		r, err := asm6502.Assemble(src)
		if err != nil {
			t.Fatal(err)
		}
		m := startGame(t, p)
		m.HideSprites = true
		m.Run(30)
		latch := uint16(r.Labels["latch"])
		fend := 203
		if pos == HUDTop {
			fend = 247
		}
		type cam struct{ x, y, sx, sy int }
		var shown, next *cam
		checked, bad := 0, 0
		joys := []byte{8, 8, 2, 2, 10, 4, 4, 1, 5, 5, 9, 6, 8, 1}
		for _, j := range joys {
			m.Joy = j
			end := m.Frame + 25
			lastLine := -1
			for m.Frame < end {
				if m.CPU.PC == latch && m.RAM[0xbfa7] == 1 {
					next = &cam{int(m.RAM[0xbf9b]) | int(m.RAM[0xbf9c])<<8, int(int16(uint16(m.RAM[0xbf9d]) | uint16(m.RAM[0xbf9e])<<8)), int(m.RAM[0x19]), int(m.RAM[0x1a])}
				}
				m.CPU.Step()
				ln := m.Line()
				if ln == fend && lastLine != fend {
					if shown != nil {
						checked++
						if b, first := fieldDiffCam(p, m, shown.x, shown.y, shown.sx, shown.sy); b > 0 {
							bad++
							if bad < 4 {
								t.Errorf("hud %d frame %d: %d pixels wrong, %s", pos, m.Frame, b, first)
								R := m.RAM[:]
								t.Logf("shf %d,%d cb %d,%d front %d afs %02x afx %02x scr r1c0 A %02x B %02x col %02x", int8(R[0xbfaa]), int8(R[0xbfab]), R[0xbf9f], R[0xbfa0], R[0xbfa6], R[0xbfb0], R[0xbfb1], R[0xc000+6*40], R[0xc400+6*40], m.Color[6*40])
							}
						}
					}
				}
				if ln == 0 && lastLine != 0 {
					// the camera latched in the frame before is shown in this one
					shown = next
				}
				lastLine = ln
			}
		}
		t.Logf("hud %d: %d frames checked, %d wrong", pos, checked, bad)
	}
}

// a music player that takes about 3000 cycles a frame
func heavySID(load int) []byte { return musicSID(load, 12) }

// a music player that takes about n * 250 cycles a frame
func musicSID(load, n int) []byte {
	src := "*= $" + hex4(load) + `
init    rts
play    ldy #` + fmt.Sprint(n) + `
--      ldx #50
-       dex
        bne -
        dey
        bne --
        rts
`
	r, err := asm6502.Assemble(src)
	if err != nil {
		panic(err)
	}
	h := make([]byte, 0x7C)
	copy(h, "PSID")
	h[5], h[7] = 2, 0x7C
	h[10], h[11] = byte(r.Labels["init"]>>8), byte(r.Labels["init"])
	h[12], h[13] = byte(r.Labels["play"]>>8), byte(r.Labels["play"])
	h[15], h[17] = 1, 1
	return append(h, r.PRG()...)
}

// with music and enemies the main loop still keeps up with every frame
func TestScrollTiming(t *testing.T) {
	// flip: 0 scrolling, 1 flip screen, 2 scrolling with one colour
	for _, cfg := range []struct{ pos, music, enemies, flip, maxMiss int }{
		{HUDBottom, 0, 0, 0, 0}, {HUDTop, 0, 0, 0, 0}, {HUDBottom, 7, 3, 0, 999}, {HUDTop, 7, 3, 0, 999},
		{HUDBottom, 12, 6, 0, 999}, {HUDBottom, 12, 6, 1, 999}, {HUDBottom, 7, 3, 2, 999}, {HUDTop, 7, 3, 2, 999}, {HUDBottom, 12, 6, 2, 999}} {
		pos := cfg.pos
		p := scrollGame(pos)
		p.Scroll = cfg.flip != 1
		p.ScrollOneColor = cfg.flip == 2
		if cfg.music > 0 {
			p.SID = musicSID(0x7800, cfg.music)
		}
		for i := 0; i < cfg.enemies; i++ {
			p.SetAction(Action{X: 8 + i*5, Y: 4 + i%3*5, Kind: ActEnemy, Enemy: i % 3, AI: AIChase})
		}
		p.Enemies[1].Shoots = true
		p.God = true
		src, _, _ := p.Source()
		r, err := asm6502.Assemble(src)
		if err != nil {
			t.Fatal(err)
		}
		m := startGame(t, p)
		m.Run(20)
		g := uint16(r.Labels["gloop"])
		last, over, loops := m.RAM[0x14], 0, 0
		joys := []byte{8, 10, 2, 6, 4, 5, 1, 9}
		for _, j := range joys {
			m.Joy = j
			end := m.Frame + 40
			for m.Frame < end {
				if m.CPU.PC == g {
					ff := m.RAM[0x14]
					if ff-last > 1 {
						over++
					}
					last = ff
					loops++
				}
				m.CPU.Step()
			}
		}
		t.Logf("hud %d music %d enemies %d flip %d: %d loops, %d frames missed", pos, cfg.music, cfg.enemies, cfg.flip, loops, over)
		if over > cfg.maxMiss {
			t.Errorf("hud %d: the main loop missed %d frames", pos, over)
		}
	}
}

// rooms, actions and dialogs while scrolling: walk into the next rooms, collect, talk, die
func TestScrollRooms(t *testing.T) {
	p := scrollGame(HUDBottom)
	p.Map.Resize(120, 40)
	p.SetAction(Action{X: 60, Y: 10, Kind: ActEnergy})        // room 1,0
	for dy := -2; dy <= 2; dy++ { // room 1,1: a story point (5 × 5 cells)
		for dx := -2; dx <= 2; dx++ {
			p.SetAction(Action{X: 50 + dx, Y: 30 + dy, Kind: ActStory, N: 1})
		}
	}
	p.Story = []string{"HELLO FROM BELOW"}
	p.Energy, p.EnergyAmount = 64, 16
	m := startGame(t, p)
	m.HideSprites = true
	m.RAM[0x1e] = 20 // energy low
	x0, _ := ppos(m)
	m.Joy = 8
	for i := 0; i < 400 && m.RAM[0x1b] != 1; i++ {
		m.Run(1)
	}
	if m.RAM[0x1b] != 1 {
		x1, _ := ppos(m)
		t.Fatalf("not in room 1: room %d, x %d → %d", m.RAM[0x1b], x0, x1)
	}
	// on to the energy at 60,10 (the player walks on y = 10 already)
	for i := 0; i < 200 && m.RAM[0x1e] == 20; i++ {
		m.Run(1)
	}
	if m.RAM[0x1e] == 20 {
		t.Errorf("the energy in room 1 was not collected (energy %d)", m.RAM[0x1e])
	}
	// down into room 4 (1,1), then to the story point
	m.Joy = 2
	for i := 0; i < 400 && m.RAM[0x1b] != 4; i++ {
		m.Run(1)
	}
	if m.RAM[0x1b] != 4 {
		t.Fatalf("not in room 4: room %d", m.RAM[0x1b])
	}
	m.Joy = 0
	m.Run(60)
	p.Map.Set(60, 10, uint16(p.EnergyChar)) // collected
	if bad, first := fieldDiff(p, m); bad > 0 {
		t.Errorf("room 4: %d pixels wrong, %s; sok %v smap %v sroom %v", bad, first, m.RAM[0xbf92:0xbf9b], m.RAM[0xbf80:0xbf89], m.RAM[0xbf89:0xbf92])
		shotPNG(m, "/tmp/ss/room4.png")
		camx := int(m.RAM[0xbf9b]) | int(m.RAM[0xbf9c])<<8
		camy := int(m.RAM[0xbf9d]) | int(m.RAM[0xbf9e])<<8
		for dy := -16; dy <= 16; dy++ {
			for dx := -16; dx <= 16; dx++ {
				if b, _ := fieldDiffAt(p, m, camx+dx, camy+dy); b < 50 {
					t.Logf("matches %+d,%+d: %d", dx, dy, b)
				}
			}
		}
		t.Logf("lines wrong: %v dlg %d cb %d,%d afs %02x pfs %02x commit %d bbok %d w %d,%d tb %d,%d", wrongLines(p, m)[:3], m.RAM[0x23], m.RAM[0xbf9f], m.RAM[0xbfa0], m.RAM[0xbfb0], m.RAM[0xbfac], m.RAM[0xbfa7], m.RAM[0xbfa5], int8(m.RAM[0xbfc1]), int8(m.RAM[0xbfc2]), m.RAM[0xbfa2], m.RAM[0xbfa3])
	}
	// to the story point at 50,30: window 400,240 (room 4 is in the middle)
	for i := 0; i < 400 && m.RAM[0x23] == 0; i++ {
		px, py := ppos(m)
		wy := int(int8(m.RAM[0xbfa1]))*8 + py
		j := byte(0)
		if px < 396 {
			j |= 8
		} else if px > 400 {
			j |= 4
		}
		if wy < 228 {
			j |= 2
		} else if wy > 232 {
			j |= 1
		}
		m.Joy = j
		m.Run(1)
	}
	if m.RAM[0x23] == 0 {
		t.Errorf("the dialog of the story point did not open")
	}
	m.Joy = 0
	m.Run(10)
	shotPNG(m, "/tmp/ss/scroll_dialog.png")
}

func wrongLines(p *Project, m *c64emu.Machine) []int {
	var out []int
	camx := int(m.RAM[0xbf9b]) | int(m.RAM[0xbf9c])<<8
	camy := int(m.RAM[0xbf9d]) | int(m.RAM[0xbf9e])<<8
	for line := 55; line < 203; line++ {
		for xs := 7; xs < 311; xs++ {
			wx := (int(m.RAM[0x19])-1)*320 + camx + xs - 7
			wy := (int(m.RAM[0x1a])-1)*160 + camy + line - 55
			want := p.BG & 15
			if wx >= 0 && wy >= 0 && wx < p.Map.W*8 && wy < p.Map.H*8 {
				c := p.Map.At(wx/8, wy/8)
				if p.Map.Chars[c][wy&7]&(0x80>>(wx&7)) != 0 {
					want = p.Map.Colors[c] & 15
				}
			}
			if m.Pixels[(line-16)*c64emu.ScreenW+32+xs]&15 != want {
				out = append(out, line)
				break
			}
		}
	}
	return out
}
