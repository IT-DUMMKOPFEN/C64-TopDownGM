package game

import (
	"strings"
	"testing"

	"c64topdowngm/internal/c64emu"
	"c64topdowngm/internal/charmap"
)

// a game without enemies, the player at 5,5 (HUD at the bottom: play field 40 × 20)
func emptyGame() *Project {
	p := testGame()
	var keep []Action
	for _, a := range p.Actions {
		if a.Kind != ActEnemy && a.Kind != ActStory {
			keep = append(keep, a)
		}
	}
	p.Actions = keep
	return p
}

func walk(m *c64emu.Machine, joy byte, frames int) (int, int) {
	m.Joy = joy
	m.Run(frames)
	m.Joy = 0
	m.Run(2)
	return ppos(m)
}

// A locked door pushes the player back; with the key of its colour it opens and the key is gone.
func TestKeysAndLocks(t *testing.T) {
	p := emptyGame()
	p.SetAction(Action{X: 10, Y: 5, Kind: ActLock, N: 2})
	p.HUD.Fields = append(p.HUD.Fields, HUDField{Kind: FieldKeys, X: 10, Y: 2})
	m := startGame(t, p)
	if x, _ := walk(m, 8, 80); x > 10*8 {
		t.Fatalf("through the locked door without a key: x %d", x)
	}
	p.SetAction(Action{X: 7, Y: 5, Kind: ActKey, N: 1}) // a red key does not fit
	m = startGame(t, p)
	if x, _ := walk(m, 8, 80); x > 10*8 || m.RAM[0xbf34] != 1 {
		t.Fatalf("red key: x %d keys %d", x, m.RAM[0xbf34])
	}
	p.SetAction(Action{X: 7, Y: 5, Kind: ActKey, N: 2}) // the blue key
	m = startGame(t, p)
	m.Run(1)
	x, _ := walk(m, 8, 8)
	if m.RAM[0xbf34] != 2 {
		t.Fatalf("blue key not taken: x %d keys %d", x, m.RAM[0xbf34])
	}
	if hud := m.RAM[0xc000+20*40+2*40+10+1]; hud != 0xfa {
		t.Errorf("HUD: no key glyph (%02x)", hud)
	}
	if x, _ = walk(m, 8, 80); x < 12*8 || m.RAM[0xbf34] != 0 {
		t.Fatalf("blue door: x %d keys %d", x, m.RAM[0xbf34])
	}
}

// A switch opens the gates with its number.
func TestSwitchesAndGates(t *testing.T) {
	p := emptyGame()
	for y := 1; y < 20; y++ {
		p.SetAction(Action{X: 12, Y: y, Kind: ActGate, N: 3})
	}
	m := startGame(t, p)
	if x, _ := walk(m, 8, 80); x > 12*8 {
		t.Fatalf("through the closed gate: x %d", x)
	}
	p.SetAction(Action{X: 8, Y: 5, Kind: ActSwitch, N: 3})
	m = startGame(t, p)
	if x, _ := walk(m, 8, 100); x < 14*8 {
		t.Fatalf("gate did not open: x %d (switches %02x)", x, m.RAM[0xbf35])
	}
}

// After touching a save point the player starts there after losing a life.
func TestSavePoint(t *testing.T) {
	p := emptyGame()
	p.SetAction(Action{X: 9, Y: 5, Kind: ActCheck})
	for y := 1; y < 20; y++ {
		p.SetAction(Action{X: 14, Y: y, Kind: ActDeath})
	}
	m := startGame(t, p)
	m.Joy = 8
	for i := 0; i < 150 && m.RAM[0x1d] == 3; i++ {
		m.Run(1)
	}
	m.Joy = 0
	m.Run(2)
	x, _ := ppos(m)
	if m.RAM[0x1d] != 2 || m.RAM[0xbf37] != 1 || x < 6*8 || x > 11*8 {
		t.Fatalf("lives %d, save point %d, x %d", m.RAM[0x1d], m.RAM[0xbf37], x)
	}
}

// Patrolling enemies stay on their axis and turn at walls.
func TestPatrol(t *testing.T) {
	p := emptyGame()
	p.SetAction(Action{X: 20, Y: 12, Kind: ActEnemy, AI: AIPatrolH})
	p.SetAction(Action{X: 30, Y: 4, Kind: ActEnemy, AI: AIPatrolV})
	m := startGame(t, p)
	y1, x2 := m.RAM[0xbc20+48+1], int(m.RAM[0xbc20+16+2])|int(m.RAM[0xbc20+32+2])<<8
	minX, maxX := 999, 0
	for i := 0; i < 600; i++ {
		m.Run(1)
		x := int(m.RAM[0xbc20+16+1]) | int(m.RAM[0xbc20+32+1])<<8
		minX, maxX = min(minX, x), max(maxX, x)
		if m.RAM[0xbc20+48+1] != y1 {
			t.Fatal("left/right patrol left its row")
		}
		if xx := int(m.RAM[0xbc20+16+2]) | int(m.RAM[0xbc20+32+2])<<8; xx != x2 {
			t.Fatal("up/down patrol left its column")
		}
	}
	if minX > 20 || maxX < 200 {
		t.Fatalf("patrol did not turn at the walls: %d..%d", minX, maxX)
	}
}

// Shot patterns: a cross fires four shots at once; a boss with half its hits gets faster.
func TestShotPatternsBoss(t *testing.T) {
	p := emptyGame()
	p.Enemies[0].Shoots, p.Enemies[0].Shots = true, ShotCross
	p.SetAction(Action{X: 20, Y: 10, Kind: ActEnemy, AI: AIWait})
	m := startGame(t, p)
	most := 0
	for i := 0; i < 400; i++ {
		m.Run(1)
		n := 0
		for s := 10; s < 16; s++ {
			if m.RAM[0xbc20+s] != 0 {
				n++
			}
		}
		most = max(most, n)
	}
	if most < 4 {
		t.Fatalf("cross pattern: at most %d shots", most)
	}
	// boss: 4 hits, 2 left → angry
	p = emptyGame()
	p.Enemies[0].Boss, p.Enemies[0].Hits = true, 4
	p.SetAction(Action{X: 30, Y: 10, Kind: ActEnemy, AI: AIPatrolH, Speed: 4})
	speed := func(hp byte) int {
		m := startGame(t, p)
		m.RAM[0xbc20+128+1] = hp
		minX, maxX := 999, 0
		for i := 0; i < 15; i++ { // (before the wall)
			m.Run(1)
			x := int(m.RAM[0xbc20+16+1]) | int(m.RAM[0xbc20+32+1])<<8
			minX, maxX = min(minX, x), max(maxX, x)
		}
		return maxX - minX
	}
	if calm, angry := speed(4), speed(2); angry < calm*3/2 {
		t.Fatalf("boss not faster: %d → %d pixels", calm, angry)
	}
}

// A question: "no" leaves the story point open, "yes" counts it.
func TestQuestion(t *testing.T) {
	for _, yes := range []bool{false, true} {
		p := testGame()
		p.Story[0] = "WILL YOU HELP ME?\n?HELP THE OLD MAN"
		m := startGame(t, p)
		m.Joy = 8
		for i := 0; i < 100 && m.RAM[0x23] == 0; i++ {
			m.Run(1)
		}
		m.Joy = 0
		m.Run(5)
		if m.RAM[0x23] != 1 || m.RAM[0x1c] != 0 {
			t.Fatalf("dialog %d, story %d", m.RAM[0x23], m.RAM[0x1c])
		}
		if !yes {
			m.Joy = 8
			m.Run(3)
			m.Joy = 0
		}
		m.Run(3)
		press(m)
		m.Run(5)
		if m.RAM[0x23] != 0 {
			t.Fatal("dialog still open")
		}
		if want := map[bool]byte{false: 0, true: 1}[yes]; m.RAM[0x1c] != want {
			t.Fatalf("yes=%v: story %d", yes, m.RAM[0x1c])
		}
	}
}

// Animated characters change their pixels; room tunes; highscores.
func TestAnimsSongsHighscores(t *testing.T) {
	p := emptyGame()
	p.Map.Chars[2] = [8]byte{1, 2, 3, 4, 5, 6, 7, 8}
	p.Map.Chars[3] = [8]byte{9, 9, 9, 9, 9, 9, 9, 9}
	p.Map.Set(3, 3, 2)
	p.Map.Anims = []charmap.Anim{{Base: 2, Count: 2, Speed: 5}}
	p.Highscores = true
	prg, rep, err := p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	_ = rep
	m := c64emu.New(prg, 0x0810)
	m.Run(30)
	press(m)
	m.Run(40)
	seen := map[byte]bool{}
	loc := m.RAM[0xc000+3*40+3]
	for i := 0; i < 30; i++ {
		m.Run(1)
		seen[m.RAM[0xc800+int(loc)*8]] = true
	}
	if !seen[1] || !seen[9] {
		t.Fatalf("animation frames seen: %v", seen)
	}
	// highscores: lose all lives with a score
	m.RAM[0x1f], m.RAM[0x20], m.RAM[0x21] = 0, 0x12, 0x50
	m.RAM[0x1d] = 1
	m.RAM[0x38] = 1
	m.Run(20)
	press(m)
	m.Run(20)
	if got := screenText(m, 6); got[15:26] != "HIGH SCORES" {
		t.Fatalf("highscore screen: %q", got)
	}
	if got := screenText(m, 10); got[15:25] != "1.  001250" {
		t.Fatalf("first place: %q", got)
	}
	if songs, _, _ := p.Source(); !contains(songs, "secsong") {
		t.Fatal("no room tunes")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (len(sub) == 0 || indexOf(s, sub) >= 0)
}
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// Rooms: copy and swap; a test that starts in another room without damage.
func TestRoomsAndTestStart(t *testing.T) {
	p := emptyGame()
	p.SetAction(Action{X: 45, Y: 5, Kind: ActEnemy}) // room 1
	p.Map.Set(45, 6, 1)
	p.Edges[1] = 3
	p.CopyRoom(1, 2)
	if p.ActionAt(5, 25) == nil || p.Map.At(5, 26) != 1 || p.Edges[2] != 3 {
		t.Fatal("room not copied")
	}
	p.SwapRooms(0, 3)
	if s := p.ActionAt(45, 25); s == nil || s.Kind != ActStart {
		t.Fatal("start not swapped")
	}
	p = emptyGame()
	for y := 1; y < 20; y++ {
		p.SetAction(Action{X: 14, Y: y, Kind: ActDeath})
	}
	q := p.TestFrom(1, true)
	m := startGame(t, q)
	if m.RAM[0x1b] != 1 {
		t.Fatalf("test starts in room %d", m.RAM[0x1b])
	}
	q = p.TestFrom(0, true)
	m = startGame(t, q)
	walk(m, 8, 150)
	if m.RAM[0x1d] != 3 {
		t.Fatalf("hurt in the test without damage: lives %d", m.RAM[0x1d])
	}
}

// The check finds the typical problems.
func TestCheck(t *testing.T) {
	p := emptyGame()
	p.Actions = append(p.Actions, Action{X: 10, Y: 10, Kind: ActLock, N: 1}, Action{X: 11, Y: 10, Kind: ActGate, N: 2},
		Action{X: 12, Y: 10, Kind: ActStory, N: 3})
	p.Actions = append(p.Actions, Action{X: 2, Y: 2, Kind: ActStart, N: 1})
	for i := range p.Edges {
		p.Edges[i] = 15
	}
	texts := ""
	for _, q := range p.Check() {
		texts += q.String() + "\n"
	}
	for _, want := range []string{"no goal ends", "no key", "Gate 2 has no switch", "Story point 3 can never", "cannot be reached"} {
		if !strings.Contains(strings.ToLower(texts), strings.ToLower(want)) {
			t.Errorf("missing %q in:\n%s", want, texts)
		}
	}
}
