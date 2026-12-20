package game

import (
	"fmt"
	"math/rand"
)

// Kinds of the sound generator.
const (
	GenShot = iota
	GenDeath
	GenExplosion
	GenWalk
	GenEnemyDeath
	GenEnemyWalk
	GenKinds
)

// GenKindNames: the names of the generator's kinds.
var GenKindNames = [GenKinds]string{"Shot", "Death", "Explosion", "Walk", "Enemy death", "Enemy walk"}

// GenKindEvent: the event a sound of this kind is meant for.
var GenKindEvent = [GenKinds]int{SndShot, SndPlayerDead, SndEnemyDead, SndWalk, SndEnemyDead, SndEnemyWalk}

func rnd(r *rand.Rand, lo, hi int) int { return lo + r.Intn(hi-lo+1) }

func pick[T any](r *rand.Rand, v ...T) T { return v[r.Intn(len(v))] }

// RandomSound makes a sound of a kind with random settings that suit it.
func RandomSound(kind int, r *rand.Rand) Sound {
	var s Sound
	switch kind {
	case GenShot:
		s.Wave = pick[byte](r, 0x40, 0x40, 0x20, 0x10, 0x80)
		s.AD = byte(rnd(r, 5, 9))
		s.SR = byte(pick(r, 0x00, 0x40, 0x80, 0xA0) | rnd(r, 4, 9))
		s.Freq = rnd(r, 0x1800, 0x4800)
		s.Delta = -rnd(r, 0x100, 0x700)
		s.Len = rnd(r, 6, 14)
		if s.Wave == 0x80 {
			s.Delta /= 3
		}
	case GenDeath:
		s.Wave = pick[byte](r, 0x20, 0x10, 0x40)
		s.AD = byte(rnd(r, 0, 2)<<4 | rnd(r, 9, 12))
		s.SR = byte(rnd(r, 6, 10)<<4 | rnd(r, 9, 11))
		s.Freq = rnd(r, 0x1000, 0x3000)
		s.Delta = -rnd(r, 0x28, 0x90)
		s.Len = rnd(r, 35, 60)
	case GenExplosion:
		s.Wave = 0x80
		s.AD = byte(rnd(r, 0, 2)<<4 | rnd(r, 9, 11))
		s.SR = byte(rnd(r, 0, 3)<<4 | rnd(r, 8, 10))
		s.Freq = rnd(r, 0x0800, 0x2800)
		s.Delta = -rnd(r, 0x20, 0xC0)
		s.Len = rnd(r, 16, 36)
	case GenWalk:
		s.Wave = pick[byte](r, 0x80, 0x80, 0x10, 0x40)
		s.AD = byte(rnd(r, 1, 4))
		s.SR = byte(rnd(r, 1, 3))
		s.Freq = rnd(r, 0x0300, 0x1400)
		if s.Wave != 0x80 {
			s.Freq = rnd(r, 0x0200, 0x0900)
		}
		s.Delta = rnd(r, -0x40, 0x10)
		s.Len = rnd(r, 2, 4)
	case GenEnemyDeath:
		s.Wave = pick[byte](r, 0x10, 0x20, 0x40, 0x80)
		s.AD = byte(rnd(r, 5, 9))
		s.SR = byte(rnd(r, 0, 4)<<4 | rnd(r, 5, 8))
		s.Freq = rnd(r, 0x0800, 0x3400)
		s.Delta = pick(r, -1, 1, -1) * rnd(r, 0x180, 0x500)
		s.Len = rnd(r, 8, 18)
	default: // enemy walk: lower and softer than the player
		s.Wave = pick[byte](r, 0x80, 0x10, 0x20)
		s.AD = byte(rnd(r, 1, 3))
		s.SR = byte(rnd(r, 0, 2))
		s.Freq = rnd(r, 0x0180, 0x0800)
		s.Delta = rnd(r, -0x20, 0x20)
		s.Len = rnd(r, 2, 3)
	}
	if s.Wave == 0x40 {
		s.Pulse = rnd(r, 0x200, 0x800)
	}
	s.Freq &= 0xFFFF
	return s
}

// GenName: "Shot 2" – the next free name for a sound with this name (the kind, maybe translated).
func (p *Project) GenName(base string) string {
	for n := 1; ; n++ {
		name := fmt.Sprintf("%s %d", base, n)
		used := false
		for _, s := range p.CustomSounds {
			if s.Name == name {
				used = true
				break
			}
		}
		if !used {
			return name
		}
	}
}

// AddSound adds an own sound and returns its number (to put into Sounds).
func (p *Project) AddSound(s Sound) int {
	p.CustomSounds = append(p.CustomSounds, s)
	return len(SoundLibrary) + len(p.CustomSounds) - 1
}

// RemoveSound removes own sound k; events with it get no sound, later numbers move down.
func (p *Project) RemoveSound(k int) {
	if k < 0 || k >= len(p.CustomSounds) {
		return
	}
	idx := len(SoundLibrary) + k
	p.CustomSounds = append(p.CustomSounds[:k], p.CustomSounds[k+1:]...)
	for e := range p.Sounds {
		switch {
		case p.Sounds[e] == idx:
			p.Sounds[e] = -1
		case p.Sounds[e] > idx:
			p.Sounds[e]--
		}
	}
}

// Describe: a short line about the settings of a sound.
func (s Sound) Describe() string {
	w := map[byte]string{0x10: "Triangle", 0x20: "Saw", 0x40: "Pulse", 0x80: "Noise"}[s.Wave&0xF0]
	if w == "" {
		w = fmt.Sprintf("$%02X", s.Wave)
	}
	return fmt.Sprintf("%s · %d frames · ADSR %X%X%X%X · $%04X %+d", w, s.Len, s.AD>>4, s.AD&15, s.SR>>4, s.SR&15, s.Freq, s.Delta)
}
