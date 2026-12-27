package game

import (
	"testing"

	"c64topdowngm/internal/asm6502"
	"c64topdowngm/internal/c64emu"
)

// One key opens a locked door of several cells – with and without soft scrolling.
func TestLargeLockedDoor(t *testing.T) {
	for _, scroll := range []bool{false, true} {
		p := emptyGame()
		p.Scroll = scroll
		for y := 3; y < 8; y++ {
			p.SetAction(Action{X: 12, Y: y, Kind: ActLock, N: 1})
			p.SetAction(Action{X: 13, Y: y, Kind: ActLock, N: 1})
		}
		p.SetAction(Action{X: 7, Y: 5, Kind: ActKey, N: 1})
		m := startGame(t, p)
		if x, _ := walk(m, 8, 120); x < 15*8 || m.RAM[0xbf34] != 0 {
			t.Errorf("scroll %v: x %d keys %d", scroll, x, m.RAM[0xbf34])
		}
	}
}

// A story point on several cells shows its dialog once per touch; the question may be the last
// page after "//".
func TestStoryOncePerTouch(t *testing.T) {
	for _, scroll := range []bool{false, true} {
		p := emptyGame()
		p.Scroll = scroll
		for x := 9; x < 12; x++ {
			p.SetAction(Action{X: x, Y: 5, Kind: ActStory, N: 1})
		}
		p.Story[0] = "THE DOOR IS LOCKED. // ?SHALL I OPEN IT"
		src, _, err := p.Source()
		if err != nil {
			t.Fatal(err)
		}
		r, err := asm6502.Assemble(src)
		if err != nil {
			t.Fatal(err)
		}
		dlg := func(m *c64emu.Machine) byte { return m.RAM[r.Labels["dlg"]] }
		m := startGame(t, p)
		for i := 0; i < 100 && dlg(m) == 0; i++ {
			walk(m, 8, 1)
		}
		if dlg(m) == 0 {
			t.Fatal("no dialog")
		}
		fire := func() {
			m.Run(80)
			m.Fire = true
			m.Run(4)
			m.Fire = false
			m.Run(20)
		}
		fire()
		if m.RAM[r.Labels["dlgq"]] != 1 || dlg(m) == 0 {
			t.Errorf("scroll %v: no question", scroll)
		}
		fire()
		if dlg(m) != 0 || m.RAM[r.Labels["story"]] != 1 {
			t.Errorf("scroll %v: dialog %d story %d", scroll, dlg(m), m.RAM[r.Labels["story"]])
		}
		if walk(m, 8, 60); dlg(m) != 0 {
			t.Errorf("scroll %v: the dialog comes again in the next cell", scroll)
		}
		for i := 0; i < 100 && dlg(m) == 0; i++ {
			walk(m, 4, 1)
		}
		if dlg(m) == 0 {
			t.Errorf("scroll %v: back at the sign it can be read again", scroll)
		}
	}
}
