package app

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/c64emu"
)

// The tutorial: every step that can do its work does it ("Show me"), and is then done;
// the finished game builds, fits in memory and runs.
type saveHost struct {
	nullHost
	dir string
}

func (h saveHost) SaveFile(_ string, _ []Filter, _, name, _ string) (string, bool) {
	return h.dir + "/" + name, true
}
func (h saveHost) WriteFile(p string, d []byte) error { return os.WriteFile(p, d, 0o644) }

func TestTutorial(t *testing.T)   { runTutorial(t, false) }
func TestTutorialMC(t *testing.T) { runTutorial(t, true) }

func runTutorial(t *testing.T, mc bool) {
	defer func() { tutMode = false }()
	a := newTestApp(t)
	a.host = saveHost{dir: t.TempDir()}
	a.startTutorialMode(mc, true)
	if a.tut == nil {
		t.Fatal("tutorial not started")
	}
	if a.ge.p.Map.Multi != mc {
		t.Fatal("wrong graphics mode")
	}
	shots := os.Getenv("TUT_SHOTS")
	if shots != "" && mc {
		shots += "/mc"
		os.MkdirAll(shots, 0o755)
	}
	for i := range a.tut.steps {
		a.tutGo(i)
		a.Frame()
		a.Frame()
		if shots != "" {
			shotApp(a, fmt.Sprintf("%s/step%02d.png", shots, i+1))
		}
		s := &a.tut.steps[i]
		for k := 0; k < 2 && s.show != nil && (k == 0 || !s.done(a)); k++ {
			s.show(a) // the editors: the first "Show me" opens, the second closes
			a.RunDeferred()
			a.modal = nil // the game test
			a.Frame()
		}
		if s.done != nil && !s.done(a) {
			t.Errorf("step %d (%s) not done after “Show me”", i+1, s.title[0])
		}
	}
	prg, rep, err := a.ge.p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PRG %d bytes, free %d", len(prg), rep.Free)
	m := c64emu.New(prg, prgStart(prg))
	m.Run(150)
	emuShot(t, m, shots, "title")
	m.Fire = true // start the game
	m.Run(10)
	m.Fire = false
	m.Run(120)
	emuShot(t, m, shots, "room1")
	m.Joy = 8 // walk right towards the sage
	m.Run(60)
	m.Joy = 0
	m.Run(30)
	emuShot(t, m, shots, "room1b")
	if m.Stopped {
		t.Fatal("the game stopped")
	}
	if got := m.VIC[0x16]&0x10 != 0; got != mc {
		t.Errorf("multicolour bit of $D016 = %v, want %v", got, mc)
	}
	if mc && (m.VIC[0x22]&15 != a.ge.p.Map.MC1 || m.VIC[0x23]&15 != a.ge.p.Map.MC2) {
		t.Errorf("$D022/$D023 = %d/%d, want %d/%d", m.VIC[0x22]&15, m.VIC[0x23]&15, a.ge.p.Map.MC1, a.ge.p.Map.MC2)
	}
}

// emuShot saves the emulator screen as PNG (dir "" = nothing).
func emuShot(t *testing.T, m *c64emu.Machine, dir, name string) {
	if dir == "" {
		return
	}
	pal := c64.Palettes[c64.FindPalette("PIXCEN_Colodore")].Colors
	img := image.NewRGBA(image.Rect(0, 0, c64emu.ScreenW, c64emu.ScreenH))
	for i, c := range m.Pixels {
		v := pal[c&15]
		img.SetRGBA(i%c64emu.ScreenW, i/c64emu.ScreenW, color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255})
	}
	f, err := os.Create(dir + "/" + name + ".png")
	if err != nil {
		t.Fatal(err)
	}
	png.Encode(f, img)
	f.Close()
}

// Clicking only "Next" (never "Show me"): the skipped steps are done by themselves, so the map,
// the sprites and the pictures are there in every later step and the game builds.
func TestTutorialNextOnly(t *testing.T)   { runNextOnly(t, false) }
func TestTutorialNextOnlyMC(t *testing.T) { runNextOnly(t, true) }

func runNextOnly(t *testing.T, mc bool) {
	defer func() { tutMode = false }()
	a := newTestApp(t)
	a.startTutorialMode(mc, true)
	for i := range a.tut.steps {
		a.tutGo(i)
		a.Frame()
		if i > 2 && !a.tutIsMap() {
			t.Fatalf("step %d: no map", i+1)
		}
	}
	for i, s := range a.tut.steps {
		if !s.noAuto && s.done != nil && !s.done(a) {
			t.Errorf("step %d (%s) not done", i+1, s.title[0])
		}
	}
	if len(a.ge.p.Sprites) == 0 || a.ge.p.TitlePic == nil {
		t.Fatal("no sprites or pictures")
	}
	if _, _, err := a.ge.p.PRG(); err != nil {
		t.Fatal(err)
	}
}
