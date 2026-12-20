package game

import "testing"

// An enemy with its own speed: ¼ pixel per frame walks a quarter of the way of one with
// 1 pixel; speed 0 takes the speed of its type.
func TestEnemySpeed(t *testing.T) {
	dist := func(speed int) int {
		p := testGame()
		p.Actions = nil
		p.SetAction(Action{X: 5, Y: 5, Kind: ActStart, N: 1})
		p.SetAction(Action{X: 36, Y: 17, Kind: ActEnemy, Enemy: 0, AI: AIChase, Speed: speed})
		m := startGame(t, p)
		if m.RAM[0xbf10+1] == 0 {
			t.Fatal("no speed set")
		}
		x0, y0 := int(m.RAM[0xbc20+16+1])|int(m.RAM[0xbc20+32+1])<<8, int(m.RAM[0xbc20+48+1])
		m.Run(30)
		x0, y0 = int(m.RAM[0xbc20+16+1])|int(m.RAM[0xbc20+32+1])<<8, int(m.RAM[0xbc20+48+1])
		m.Run(40)
		x1, y1 := int(m.RAM[0xbc20+16+1])|int(m.RAM[0xbc20+32+1])<<8, int(m.RAM[0xbc20+48+1])
		d := x1 - x0
		if d < 0 {
			d = -d
		}
		dy := y1 - y0
		if dy < 0 {
			dy = -dy
		}
		return d + dy
	}
	slow, half, fast, typ := dist(1), dist(2), dist(4), dist(0)
	t.Logf("½ px: %d", half)
	t.Logf("¼ px: %d, 1 px: %d, type (1 px): %d", slow, fast, typ)
	if fast < 20 || slow*2 > fast || typ < 20 {
		t.Fatalf("speeds wrong: ¼ px %d, 1 px %d, type %d", slow, fast, typ)
	}
}
