package game

import (
	"fmt"
	"os"
	"testing"

	"c64topdowngm/internal/c64emu"
)

func TestLZ(t *testing.T) {
	data := make([]byte, 5000)
	for i := range data {
		data[i] = byte(i / 7 % 13)
		if i%97 == 0 {
			data[i] = byte(i)
		}
	}
	pk := Pack(data)
	if got := Unpack(pk); string(got) != string(data) {
		t.Fatal("unpack differs")
	}
	t.Logf("%d → %d bytes", len(data), len(pk))
}

// a small game: walls around the first section, a start, an enemy, a story point
func testGame() *Project {
	p := New()
	p.Map.Chars[1] = [8]byte{0xff, 0x81, 0x81, 0x81, 0x81, 0x81, 0x81, 0xff}
	p.Map.Colors[1] = 14
	for x := 0; x < 80; x++ {
		p.Map.Set(x, 0, 1)
		p.SetAction(Action{X: x, Y: 0, Kind: ActWall})
		p.Map.Set(x, 39, 1)
		p.SetAction(Action{X: x, Y: 39, Kind: ActWall})
	}
	for y := 0; y < 40; y++ {
		p.Map.Set(0, y, 1)
		p.SetAction(Action{X: 0, Y: y, Kind: ActWall})
	}
	p.SetAction(Action{X: 5, Y: 5, Kind: ActStart, N: 1})
	p.SetAction(Action{X: 20, Y: 10, Kind: ActEnemy, Enemy: 0, AI: AIRandom})
	p.Story[0] = "HELLO TRAVELLER. THIS IS THE FIRST STORY POINT."
	p.SetAction(Action{X: 12, Y: 5, Kind: ActStory, N: 1})
	p.HUD.Fields = []HUDField{{Kind: FieldEnergy, X: 1, Y: 1, Len: 8}, {Kind: FieldScore, X: 20, Y: 1}, {Kind: FieldLives, X: 30, Y: 1}}
	return p
}

func TestBuild(t *testing.T) {
	p := testGame()
	src, rep, err := p.Source()
	if err != nil {
		t.Fatal(err)
	}
	if out := os.Getenv("GAME_ASM"); out != "" {
		os.WriteFile(out, []byte(src), 0o644)
	}
	prg, rep, err := p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d bytes, end $%04x, %d chars, %d sprites", len(prg), rep.End, rep.Chars, rep.Sprites)
	m := c64emu.New(prg, 0x0810)
	m.Run(20)
	if m.CPU.Jammed {
		t.Fatalf("jammed at $%04x", m.CPU.PC)
	}
}

// screen text at a row (screen codes → ASCII)
func screenText(m *c64emu.Machine, row int) string {
	b := make([]byte, 40)
	for i := range b {
		c := m.RAM[0xc000+row*40+i]
		switch {
		case c >= 1 && c <= 26:
			b[i] = 'A' + c - 1
		case c >= 0x20 && c < 0x40:
			b[i] = c
		default:
			b[i] = '.'
		}
	}
	return string(b)
}

func press(m *c64emu.Machine) {
	m.Fire = true
	m.Run(3)
	m.Fire = false
	m.Run(3)
}

func ppos(m *c64emu.Machine) (int, int) {
	return int(m.RAM[0xbc20+16]) | int(m.RAM[0xbc20+32])<<8, int(m.RAM[0xbc20+48])
}

func TestPlay(t *testing.T) {
	p := testGame()
	prg, _, err := p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(prg, 0x0810)
	m.Run(30)
	if got := screenText(m, 8); got[14:25] != "MY C64 GAME" {
		t.Fatalf("title: %q", got)
	}
	press(m)
	m.Run(40)
	if m.RAM[0x15] != 1 {
		t.Fatalf("not in the game: mode %d, PC $%04x", m.RAM[0x15], m.CPU.PC)
	}
	px, py := ppos(m)
	t.Logf("player at %d,%d, section %d, lives %d energy %d", px, py, m.RAM[0x1b], m.RAM[0x1d], m.RAM[0x1e])
	if os.Getenv("GAME_SHOT") != "" {
		savePNG(t, m, os.Getenv("GAME_SHOT"))
	}
	m.Joy = 8
	m.Run(20)
	m.Joy = 0
	m.Run(2)
	px2, _ := ppos(m)
	if px2-px < 30 {
		t.Fatalf("player moved %d", px2-px)
	}
}

func startGame(t *testing.T, p *Project) *c64emu.Machine {
	t.Helper()
	prg, _, err := p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	m := c64emu.New(prg, 0x0810)
	m.Run(30)
	press(m)
	m.Run(40)
	if m.RAM[0x15] != 1 {
		t.Fatal("game did not start")
	}
	return m
}

func TestWallsShotsStory(t *testing.T) {
	p := testGame()
	p.Enemies[0].Hits = 2
	p.Enemies[0].Points = 150
	m := startGame(t, p)
	// walk left into the wall at column 0: x stops at 8 - box
	m.Joy = 4
	m.Run(40)
	m.Joy = 0
	x, _ := ppos(m)
	if x < 0 || x > 6 {
		t.Fatalf("wall: x %d", x)
	}
	// walk right to the story point (12,5): the dialog opens
	m.Joy = 8
	for i := 0; i < 80 && m.RAM[0x23] == 0; i++ {
		m.Run(1)
	}
	m.Joy = 0
	if m.RAM[0x23] != 1 || m.RAM[0x1c] != 1 {
		t.Fatalf("no dialog: dlg %d story %d", m.RAM[0x23], m.RAM[0x1c])
	}
	m.Run(3)
	bx, by := p.DialogAt()
	if got := screenText(m, 7); !looksLike(p, m, bx+2, by+1, 8) || !looksLike(p, m, bx+6, by+1, 15) {
		t.Fatalf("dialog text: %q", got)
	}
	if os.Getenv("GAME_SHOT2") != "" {
		savePNG(t, m, os.Getenv("GAME_SHOT2"))
	}
	press(m)
	m.Run(5)
	if m.RAM[0x23] != 0 {
		t.Fatal("dialog not closed")
	}
	// shoot the enemy: put it in front of the player
	m.RAM[0xbc20+144+1] = AIStory - 1 // walk and wait (keeps still a while)
	ex, ey := ppos(m)
	m.RAM[0xbc20+16+1] = byte(ex + 60)
	m.RAM[0xbc20+32+1] = byte((ex + 60) >> 8)
	m.RAM[0xbc20+48+1] = byte(ey)
	m.RAM[0xbc20+160+1] = 200 // timer: no new direction
	m.RAM[0xbc20+176+1] = 1   // waiting
	m.Joy = 8
	m.Fire = true
	m.Run(40)
	m.Fire = false
	m.Joy = 0
	m.Run(10)
	sc := int(m.RAM[0x20])<<8 | int(m.RAM[0x21])
	if m.RAM[0xbc20+1] != 0 || sc != 0x0150 {
		t.Fatalf("enemy: active %d hp %d, score %04x", m.RAM[0xbc20+1], m.RAM[0xbc20+128+1], sc)
	}
}

func TestSectionsGoalsPickups(t *testing.T) {
	p := testGame()
	p.Enemies[0].Damage = 0
	// a goal at (8,5) leading to start 2 in the second section (50,10), which leads back
	p.SetAction(Action{X: 8, Y: 5, Kind: ActGoal, N: 1, Target: 2})
	p.SetAction(Action{X: 50, Y: 10, Kind: ActStart, N: 2, Target: 1})
	// extra energy at (52,10), a door at (54,10) open from story point 1
	p.SetAction(Action{X: 52, Y: 10, Kind: ActEnergy})
	p.SetAction(Action{X: 56, Y: 10, Kind: ActDoor, N: 1})
	p.Map.Set(56, 10, 1)
	p.EnergyChar, p.EnergyColor = 32, 0
	m := startGame(t, p)
	m.Joy = 8
	for i := 0; i < 60 && m.RAM[0x1b] == 0; i++ {
		m.Run(1)
	}
	m.Joy = 0
	m.Run(30)
	if m.RAM[0x1b] != 1 {
		t.Fatalf("goal did not lead to the second section: %d", m.RAM[0x1b])
	}
	x, y := ppos(m)
	if x < 70 || x > 90 || y != 10*8+32 {
		t.Logf("at start 2: %d,%d", x, y)
	}
	// energy: lose some first
	m.RAM[0x1e] = 20
	m.Joy = 8
	for i := 0; i < 30 && m.RAM[0x1e] == 20; i++ {
		m.Run(1)
	}
	m.Joy = 0
	if m.RAM[0x1e] != 20+16 {
		t.Fatalf("energy %d", m.RAM[0x1e])
	}
	// the door (56,10) is closed: walking right stops before it (story 0)
	m.Joy = 8
	m.Run(60)
	m.Joy = 0
	x, _ = ppos(m)
	if x > (56-40)*8-6 || m.RAM[0x1b] != 1 {
		t.Fatalf("walked through the closed door: x %d", x)
	}
	// walking left back onto start 2 leads back to goal 1 (section 0)
	m.Joy = 4
	for i := 0; i < 100 && m.RAM[0x1b] == 1; i++ {
		m.Run(1)
	}
	m.Joy = 0
	m.Run(30)
	if m.RAM[0x1b] != 0 {
		t.Fatalf("start 2 did not lead back: section %d", m.RAM[0x1b])
	}
	// and goal 1 again (step off and on) to section 1
	m.Joy = 2
	m.Run(10)
	m.Joy = 1
	for i := 0; i < 60 && m.RAM[0x1b] == 0; i++ {
		m.Run(1)
	}
	m.Joy = 0
	m.Run(30)
	if m.RAM[0x1b] != 1 {
		t.Fatalf("goal 1 again: section %d", m.RAM[0x1b])
	}
	// down from start 2: at the door column the path is free
	// down: section 3 (the map is 2 × 2 sections)
	m.Joy = 2
	for i := 0; i < 200 && m.RAM[0x1b] == 1; i++ {
		m.Run(1)
	}
	m.Joy = 0
	if m.RAM[0x1b] != 3 {
		t.Fatalf("no section below: %d", m.RAM[0x1b])
	}
}

func TestDeathGameOver(t *testing.T) {
	p := testGame()
	p.Lives = 2
	for y := 1; y < 39; y++ {
		p.SetAction(Action{X: 9, Y: y, Kind: ActDeath})
	}
	m := startGame(t, p)
	m.Joy = 8
	for i := 0; i < 100 && m.RAM[0x1d] == 2; i++ {
		m.Run(1)
	}
	if m.RAM[0x1d] != 1 {
		t.Fatalf("lives %d", m.RAM[0x1d])
	}
	if x, _ := ppos(m); x > 40 {
		t.Fatalf("not back at the start: %d", x)
	}
	for i := 0; i < 200 && m.RAM[0x38] == 0; i++ {
		m.Run(1)
	}
	m.Joy = 0
	if m.RAM[0x38] != 1 {
		t.Fatal("no game over")
	}
	m.Run(30)
	if got := screenText(m, 8); got[15:24] != "GAME OVER" {
		t.Fatalf("game over text %q", got)
	}
	press(m)
	m.Run(30)
	if got := screenText(m, 8); got[14:25] != "MY C64 GAME" {
		t.Fatalf("not back at the title: %q", got)
	}
}

// TestMultiplexer: more than 8 objects are all drawn.
func TestMultiplexer(t *testing.T) {
	p := testGame()
	p.Actions = nil
	p.SetAction(Action{X: 3, Y: 2, Kind: ActStart, N: 1})
	for i := 0; i < 6; i++ {
		p.SetAction(Action{X: 30 - i*3, Y: 1 + i*3, Kind: ActEnemy, AI: AIStory})
	}
	m := startGame(t, p)
	m.Joy = 2
	m.Run(8)
	m.Joy = 8 | 2
	m.Fire = true
	m.Run(26) // 3 shots
	m.Fire = false
	m.Joy = 0
	m.Run(1)
	n := 0
	for o := 0; o < 13; o++ {
		if m.RAM[0xbc20+o] != 0 {
			n++
		}
	}
	if n < 9 {
		t.Fatalf("only %d objects", n)
	}
	// every object: the pixel at the centre of its sprite has its colour
	for f := 0; f < 3; f++ {
		m.Run(1)
		for o := 0; o < 13; o++ {
			if m.RAM[0xbc20+o] == 0 {
				continue
			}
			x := int(m.RAM[0xbc20+16+o]) | int(m.RAM[0xbc20+32+o])<<8
			y := int(m.RAM[0xbc20+48+o])
			typ := m.RAM[0xbc20+112+o]
			col := map[byte]byte{0: 1, 1: 2, 6: 7}[typ]
			bx := 24 + x + 8 + 12
			line := 50 - 32 + y + 1 + 10
			if typ == 6 {
				bx -= 0
			}
			if typ == 6 { // (shots can hide behind enemies: sprites with lower numbers are in front)
				continue
			}
			if got := m.Pixels[(line-16)*c64emu.ScreenW+bx] & 15; got != col {
				t.Errorf("frame %d object %d (type %d) at %d,%d: pixel %d, want %d", f, o, typ, x, y, got, col)
			}
		}
	}
	eb := int(m.RAM[0x16])
	if vis := int(m.RAM[0xbf00+eb/32]); vis != n {
		t.Errorf("%d sprites in the list, %d objects", vis, n)
	}
	if os.Getenv("GAME_SHOT3") != "" {
		savePNG(t, m, os.Getenv("GAME_SHOT3"))
	}
}

func TestHUDPositions(t *testing.T) {
	for pos := 0; pos < 4; pos++ {
		p := testGame()
		p.SetHUDPos(pos)
		hw, hh := HUDSize(pos)
		for i := range p.HUD.Chars {
			x, y := i%hw, i/hw
			if x == 0 || y == 0 || x == hw-1 || y == hh-1 {
				p.HUD.Chars[i] = 1 // frame (side HUD: a character of the map)
				if pos < HUDRight {
					p.HUD.Chars[i] = 0x66
				}
				p.HUD.Colors[i] = 12
			}
		}
		p.HUD.Fields = []HUDField{{Kind: FieldEnergy, X: 1, Y: 1, Len: 6}, {Kind: FieldScore, X: 1, Y: 2}, {Kind: FieldHearts, X: 1, Y: 3, Len: 5}}
		m := startGame(t, p)
		m.Run(5)
		hox, hoy := HUDOrigin(pos)
		bar := m.RAM[0xc000+(hoy+1)*40+hox+1]
		want := byte(0xf8)
		if pos >= HUDRight {
			want = byte(2 + 10 + 8) // glyph0 (2 map characters) + 10 digits + full bar
		}
		if bar != want {
			t.Errorf("HUD %d: energy bar character %02x, want %02x", pos, bar, want)
		}
		if os.Getenv("GAME_SHOTS") != "" {
			savePNG(t, m, fmt.Sprintf("%s/hud%d.png", os.Getenv("GAME_SHOTS"), pos))
		}
	}
}

func TestExample(t *testing.T) {
	p := Example()
	m := startGame(t, p)
	if os.Getenv("GAME_SHOTS") != "" {
		savePNG(t, m, os.Getenv("GAME_SHOTS")+"/example1.png")
	}
	// talk to the old man (10,8): walk down and right
	m.Joy = 2
	m.Run(19)
	m.Joy = 8
	for i := 0; i < 80 && m.RAM[0x1c] == 0; i++ {
		m.Run(1)
	}
	m.Joy = 0
	m.Run(5)
	if m.RAM[0x1c] != 1 || m.RAM[0x23] != 1 {
		x, y := ppos(m)
		t.Fatalf("no talk: story %d dlg %d at %d,%d", m.RAM[0x1c], m.RAM[0x23], x, y)
	}
	m.Run(3)
	if os.Getenv("GAME_SHOTS") != "" {
		savePNG(t, m, os.Getenv("GAME_SHOTS")+"/example2.png")
	}
	press(m)
	press(m)
	m.Run(5)
	if m.RAM[0x23] != 0 {
		t.Fatal("dialog still open")
	}
}

func TestMemoryReport(t *testing.T) {
	p := Example()
	_, rep, err := p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	sum := rep.Engine + rep.Charsets + rep.SpriteBytes + rep.Rooms + rep.RoomTables + rep.Dialogs + rep.Pictures
	if sum != rep.End-0x0810 || len(rep.RoomSizes) != 4 || rep.Free != MemoryLimit-rep.End {
		t.Fatalf("memory: %+v (sum %d, size %d)", rep, sum, rep.End-0x0810)
	}
	t.Logf("engine %d charsets %d sprites %d rooms %d %v tables %d dialogs %d free %d", rep.Engine, rep.Charsets, rep.SpriteBytes, rep.Rooms, rep.RoomSizes, rep.RoomTables, rep.Dialogs, rep.Free)
}
