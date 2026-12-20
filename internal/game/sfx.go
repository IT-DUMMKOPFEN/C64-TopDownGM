package game

import (
	"fmt"
	"strings"
)

// Sound: a ready-made sound effect for SID voice 3.
type Sound struct {
	Name  string `json:"name"`
	Wave  byte   `json:"wave"` // control register without gate: $10 triangle, $20 saw, $40 pulse, $80 noise
	AD    byte   `json:"ad"`
	SR    byte   `json:"sr"`
	Freq  int    `json:"freq"`  // start frequency (SID value)
	Delta int    `json:"delta"` // change per frame (signed)
	Len   int    `json:"len"`   // frames
	Pulse int    `json:"pulse"` // pulse width (12 bit)
}

// SoundLibrary: the sounds to choose from.
var SoundLibrary = []Sound{
	{"Laser", 0x40, 0x00, 0xA0, 0x3000, -0x300, 12, 0x800},
	{"Pew", 0x10, 0x00, 0x90, 0x2400, -0x200, 10, 0},
	{"Explosion", 0x80, 0x0A, 0x09, 0x1800, -0x80, 30, 0},
	{"Small hit", 0x80, 0x00, 0x60, 0x2800, -0x100, 6, 0},
	{"Pickup", 0x10, 0x00, 0xA0, 0x1000, 0x280, 10, 0},
	{"Power up", 0x40, 0x00, 0xC0, 0x0800, 0x180, 30, 0x400},
	{"Door", 0x80, 0x48, 0x48, 0x0300, 0x10, 30, 0},
	{"Chime", 0x10, 0x09, 0x09, 0x3800, 0, 40, 0},
	{"Blip", 0x40, 0x00, 0x50, 0x2000, 0, 3, 0x800},
	{"Whoosh", 0x80, 0x88, 0x00, 0x0400, 0x100, 16, 0},
	{"Death", 0x20, 0x0C, 0x0C, 0x2000, -0x60, 50, 0},
	{"Fanfare", 0x20, 0x09, 0xA9, 0x1000, 0x100, 40, 0},
	{"Thud", 0x10, 0x00, 0x80, 0x0500, -0x20, 10, 0},
	{"Zap", 0x20, 0x00, 0x80, 0x4000, -0x700, 8, 0},
}

// default sound of each event (index into SoundLibrary)
var defaultSound = [SndEvents]int{0, 3, 2, 12, 10, 4, 5, 6, 7, 8, 9, 11, -1, -1}

// sfxTables: the sounds used by the game as tables (sound n = index into these tables).
func sfxTables(used []Sound) string {
	var cols [10][]string
	for _, s := range used {
		d := s.Delta & 0xFFFF
		v := []int{int(s.Wave), int(s.AD), int(s.SR), s.Freq & 255, s.Freq >> 8 & 255, d & 255, d >> 8, s.Len, s.Pulse & 255, s.Pulse >> 8 & 15}
		if s.Pulse == 0 {
			v[9] = 8 // a square wave
		}
		for k := range cols {
			cols[k] = append(cols[k], fmt.Sprintf("$%02x", v[k]&255))
		}
	}
	if len(used) == 0 {
		for k := range cols {
			cols[k] = []string{"0"}
		}
	}
	names := []string{"sfwav", "sfad", "sfsr", "sffl", "sffh", "sfdl", "sfdh", "sflen", "sfpl", "sfph"}
	var sb strings.Builder
	for k, n := range names {
		fmt.Fprintf(&sb, "%-8s!byte %s\n", n, strings.Join(cols[k], ","))
	}
	return sb.String()
}

// SoundAt: sound i of the project (the library first, then the project's own sounds).
func (p *Project) SoundAt(i int) (Sound, bool) {
	if i >= 0 && i < len(SoundLibrary) {
		return SoundLibrary[i], true
	}
	if k := i - len(SoundLibrary); k >= 0 && k < len(p.CustomSounds) {
		return p.CustomSounds[k], true
	}
	return Sound{}, false
}

// NumSounds: library sounds plus own sounds.
func (p *Project) NumSounds() int { return len(SoundLibrary) + len(p.CustomSounds) }

// sfxAsm: the sound player (voice 3); "sound" starts sound A, "sfxplay" runs every frame.
const sfxAsm = `
; start sound a (index of the game's sound table; $ff = none)
sound   cmp #$ff
        beq +
        tax
        lda #0
        sta $d412               ; gate off: restart the envelope
        lda sfad,x
        sta $d413
        lda sfsr,x
        sta $d414
        lda sffl,x
        sta sff
        sta $d40e
        lda sffh,x
        sta sff+1
        sta $d40f
        lda sfdl,x
        sta sfd
        lda sfdh,x
        sta sfd+1
        lda sfpl,x
        sta $d410
        lda sfph,x
        sta $d411
        lda sflen,x
        sta sft
        lda sfwav,x
        sta sfw
        ora #1
        sta $d412
        lda #$0f
        sta $d418
+       rts

sfxplay lda sft
        beq +
        dec sft
        bne ++
        lda sfw                 ; end: gate off
        sta $d412
+       rts
++      lda sff
        clc
        adc sfd
        sta sff
        sta $d40e
        lda sff+1
        adc sfd+1
        sta sff+1
        sta $d40f
        rts
`
