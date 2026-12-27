package game

import (
	"testing"

	"c64topdowngm/internal/c64emu"
	"c64topdowngm/internal/charmap"
)

// looksLike: screen cell x, y shows the C64 letter or graphic c (by its pixels).
func looksLike(p *Project, m *c64emu.Machine, x, y int, c byte) bool {
	want := p.SysCharset()[int(c)*8 : int(c)*8+8]
	for yy := 0; yy < 8; yy++ {
		var b byte
		for xx := 0; xx < 8; xx++ {
			if m.Pixels[(y*8+yy+35)*c64emu.ScreenW+x*8+xx+32]&15 != p.BG&15 {
				b |= 0x80 >> xx
			}
		}
		if b != want[yy] {
			return false
		}
	}
	return true
}

func cellColor(p *Project, m *c64emu.Machine, x, y int) byte {
	fox, foy := FieldOrigin(p.HUD.Pos)
	return m.Color[(foy+y)*40+fox+x] & 15
}

func TestDialogPlaces(t *testing.T) {
	for _, full := range []bool{false, true} {
		for hud := HUDTop; hud <= HUDLeft; hud++ {
			for pos := 0; pos < DlgPlaces; pos++ {
				p := emptyGame()
				p.SetHUDPos(hud)
				p.fixEdges()
				p.Story[0] = "HELLO WORLD THIS IS A TEST.\nLINE TWO."
				p.SetAction(Action{X: 9, Y: 5, Kind: ActStory, N: 1})
				fw, fh := FieldSize(hud)
				d := &p.Dialog
				d.Pos, d.Centre, d.X, d.Y = pos, pos == DlgTop, 3, fh-6
				d.Resize(20+pos, 6)
				d.SetFrame(pos, 7, 1)
				p.fixDialog()
				if full {
					for i := 0; i < 192; i++ {
						p.Map.Chars[64+i][3] = byte(i)
						p.Map.Set(fw+1+i%(fw-2), 1+i/(fw-2), uint16(64+i))
					}
					for i := 0; i < 30; i++ {
						p.Map.Set(fw+1+i%(fw-2), 10, uint16(i))
					}
				}
				m := startGame(t, p)
				m.Joy = 8
				for i := 0; i < 80 && m.RAM[0x23] == 0; i++ {
					m.Run(1)
				}
				m.Joy = 0
				m.Run(5)
				if m.RAM[0x23] != 1 {
					t.Fatal("no dialog")
				}
				bx, by := p.DialogAt()
				fox, foy := FieldOrigin(hud)
				for i, c := range p.DialogPage(p.Story[0]) {
					if !looksLike(p, m, fox+bx+i%d.W, foy+by+i/d.W, c) {
						t.Fatalf("full %v hud %d place %d: cell %d,%d is not $%02x", full, hud, pos, i%d.W, i/d.W, c)
					}
				}
				press(m)
				m.Run(5)
				if m.RAM[0x23] != 0 {
					t.Fatal("dialog not closed")
				}
			}
		}
	}
}

func TestOwnColours(t *testing.T) {
	for hud := HUDTop; hud <= HUDLeft; hud++ {
		p := emptyGame()
		p.SetHUDPos(hud)
		p.fixEdges()
		c := p.Map.At(0, 0)
		for i := 0; i < 8; i++ {
			p.Map.SetWith(8+i, 3, c, byte(i))
			p.Map.Set(8+i, 4, c)
		}
		m := startGame(t, p)
		for i := 0; i < 8; i++ {
			if a, b := cellColor(p, m, 8+i, 3), cellColor(p, m, 8+i, 4); a != byte(i) || b != p.Map.Colors[c]&15 {
				t.Errorf("hud %d: colours %d, %d", hud, a, b)
			}
		}
	}
}

// block: 1 × 4 characters, picture i shows chars[i].
func block(p *Project, door bool, times []int, chars ...uint16) int {
	m := p.Map
	m.SetTileSize(1, 4)
	k := m.AddTile(make([]uint16, 4))
	m.SetPhases(k, len(chars))
	for i, c := range chars {
		m.Chars[c], m.Colors[c] = [8]byte{byte(i + 1), 255}, 3
		for j := 0; j < 4; j++ {
			m.SetPhaseCell(k, i, j, c, charmap.NoColor)
		}
		m.SetPhaseTime(k, i, times[i])
	}
	m.Info(k).Door = door
	return k
}

func TestBlocks(t *testing.T) {
	// a door that opens and closes by itself lets the player through only while it is open
	p := emptyGame()
	p.Map.Stamp(block(p, true, []int{60, 5, 80}, 70, 71, 72), 12, 4)
	for y := 1; y < 20; y++ {
		if y < 4 || y > 7 {
			p.SetAction(Action{X: 12, Y: y, Kind: ActWall})
		}
	}
	m := startGame(t, p)
	pics := map[byte]bool{}
	x := 0
	for i := 0; i < 400 && x < 14*8; i++ {
		m.Joy = 8
		m.Run(1)
		pics[m.RAM[0xb320]] = true
		x, _ = ppos(m)
		if x > 11*8 && x < 12*8 && m.RAM[0xb320] == 0 {
			t.Fatalf("closed on the player at %d", x)
		}
	}
	if x < 14*8 || len(pics) != 3 {
		t.Fatalf("x %d, pictures %v", x, pics)
	}
	// doors of the story, with and without a block: closed until point 1; open until point 1
	for _, with := range []bool{true, false} {
		for _, scroll := range []bool{false, true} {
			for _, until := range []bool{false, true} {
				p := emptyGame()
				p.Story = make([]string, 100)
				if until {
					p.SetAction(Action{X: 20, Y: 5, Kind: ActStory, N: 1})
				}
				for y := 1; y < 40; y++ {
					a := Action{X: 12, Y: y, Kind: ActDoor, N: 1}
					if until {
						a.N, a.Until = 0, 1
					}
					p.SetAction(a)
				}
				if with {
					p.Map.Stamp(block(p, true, []int{8, 8, 8}, 70, 71, 72), 12, 4)
				}
				p.Scroll = scroll
				m := startGame(t, p)
				pos := func(joy byte, n int) int {
					m.Joy = joy
					m.Run(n)
					m.Joy = 0
					m.Run(2)
					x, _ := ppos(m)
					if scroll {
						x -= 320
					}
					return x
				}
				x := pos(8, 100)
				if !until {
					if x > 12*8 {
						t.Errorf("block %v scroll %v: through the closed door: %d", with, scroll, x)
					}
					continue
				}
				if x < 21*8 || m.RAM[0x1c] != 1 {
					t.Fatalf("block %v scroll %v: not through the open door: %d, story %d", with, scroll, x, m.RAM[0x1c])
				}
				if x = pos(4, 200); x < 12*8 {
					t.Errorf("block %v scroll %v: the door did not close: %d", with, scroll, x)
				}
			}
		}
	}
}

// Soft scrolling: cells with colours of their own are characters of their own.
func TestScrollColours(t *testing.T) {
	p := scrollGame(HUDBottom)
	for i := 0; i < 60; i++ {
		x, y := 15+i%20, 8+i/20
		p.Map.SetWith(x, y, 2, byte(1+i%7))
	}
	m := startGame(t, p)
	m.HideSprites = true
	m.Run(20)
	if bad, first := fieldDiff(p, m); bad > 0 {
		t.Fatalf("%d pixels wrong, first %s", bad, first)
	}
}
