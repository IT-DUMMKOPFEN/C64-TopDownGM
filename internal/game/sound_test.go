package game

import (
	"math/rand"
	"testing"
)

type sidLog struct{ gates []int } // frames with a gate-on write to voice 3

func (l *sidLog) Write(reg, val byte) {
	if reg == 0x12 && val&1 != 0 {
		l.gates = append(l.gates, int(val))
	}
}

// The walking sound of the player plays again and again while he walks, and not while he stands.
func TestWalkSound(t *testing.T) {
	p := testGame()
	p.Actions = nil
	p.SetAction(Action{X: 5, Y: 5, Kind: ActStart, N: 1})
	s := RandomSound(GenWalk, rand.New(rand.NewSource(1)))
	s.Wave = 0x80
	p.Sounds[SndWalk] = p.AddSound(s)
	m := startGame(t, p)
	log := &sidLog{}
	m.SID = log
	m.Run(50)
	stand := len(log.gates)
	m.Joy = 8
	m.Run(100)
	m.Joy = 0
	walk := len(log.gates) - stand
	t.Logf("gate-on writes: standing %d, walking %d (rate %d)", stand, walk, walkRate(p, SndWalk))
	if stand != 0 || walk < 100/walkRate(p, SndWalk)-2 {
		t.Fatalf("walking sound wrong: standing %d, walking %d", stand, walk)
	}
}

// Every kind of the generator makes an audible sound of a sensible length.
func TestSoundGenerator(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for k := 0; k < GenKinds; k++ {
		for i := 0; i < 20; i++ {
			s := RandomSound(k, r)
			pcm := SoundPCM(s)
			peak := 0
			for _, v := range pcm {
				if int(v) > peak {
					peak = int(v)
				}
			}
			min := 1000
			if k == GenWalk || k == GenEnemyWalk {
				min = 400 // soft on purpose
			}
			if peak < min || len(pcm) < 882*2 {
				t.Fatalf("%s: %+v gives %d samples, peak %d", GenKindNames[k], s, len(pcm), peak)
			}
		}
	}
	// own sounds: removing one moves the numbers of the events
	p := testGame()
	a := p.AddSound(Sound{Name: "A", Wave: 0x10, Len: 5})
	b := p.AddSound(Sound{Name: "B", Wave: 0x10, Len: 5})
	p.Sounds[SndShot], p.Sounds[SndWalk] = a, b
	p.RemoveSound(0)
	if p.Sounds[SndShot] != -1 || p.Sounds[SndWalk] != a {
		t.Fatalf("after removing: %v", p.Sounds)
	}
	if _, _, err := p.PRG(); err != nil {
		t.Fatal(err)
	}
}
