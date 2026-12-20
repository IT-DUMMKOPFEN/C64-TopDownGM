// Package sid is a small SID (MOS 6581/8580) for listening to sound effects and music in the program:
// three voices with triangle, saw, pulse and noise (combined waveforms as AND), ring modulation, sync,
// the ADSR envelope and the master volume. The filter is not emulated. Register writes are applied in
// order, so a gate switched off and on again in the same frame restarts the envelope as on a C64.
package sid

const (
	clockPAL = 985248
	Rate     = 44100 // samples per second
)

// attack times in ms; decay and release take three times as long
var attackMs = [16]float64{2, 8, 16, 24, 38, 56, 68, 80, 100, 250, 500, 800, 1000, 3000, 5000, 8000}

type voice struct {
	freq, pw  uint16
	ctrl      byte
	ad, sr    byte
	acc       uint32 // 24 bit phase
	noise     uint32 // 23 bit shift register
	env       float64
	state     int // 0 attack, 1 decay/sustain, 2 release
	msbRising bool
}

// Chip is the sound chip.
type Chip struct {
	v   [3]voice
	vol byte
	// Regs: the last values written ($D400 + n)
	Regs [32]byte
}

// New SID.
func New() *Chip {
	c := &Chip{}
	for i := range c.v {
		c.v[i].noise = 0x7FFFF8
		c.v[i].state = 2
	}
	return c
}

// Reset: silence.
func (c *Chip) Reset() { *c = *New() }

// Write one register (0 … $18).
func (c *Chip) Write(reg, val byte) {
	reg &= 0x1F
	c.Regs[reg] = val
	if reg >= 21 {
		if reg == 0x18 {
			c.vol = val & 15
		}
		return
	}
	v := &c.v[reg/7]
	switch reg % 7 {
	case 0:
		v.freq = v.freq&0xFF00 | uint16(val)
	case 1:
		v.freq = v.freq&0x00FF | uint16(val)<<8
	case 2:
		v.pw = v.pw&0x0F00 | uint16(val)
	case 3:
		v.pw = v.pw&0x00FF | uint16(val&15)<<8
	case 4:
		if val&1 != 0 && v.ctrl&1 == 0 {
			v.state = 0 // gate on: attack
		} else if val&1 == 0 && v.ctrl&1 != 0 {
			v.state = 2 // gate off: release
		}
		if val&8 != 0 { // test bit
			v.acc = 0
			v.noise = 0x7FFFF8
		}
		v.ctrl = val
	case 5:
		v.ad = val
	case 6:
		v.sr = val
	}
}

// Render fills out with mono samples at Rate.
func (c *Chip) Render(out []int16) {
	step := float64(clockPAL) / Rate
	inc := [3]uint32{}
	for i := range c.v {
		inc[i] = uint32(float64(c.v[i].freq) * step)
	}
	for n := range out {
		// phase accumulators (sync looks at the msb of the voice before)
		for i := range c.v {
			v := &c.v[i]
			if v.ctrl&8 != 0 {
				continue
			}
			old := v.acc
			v.acc = (v.acc + inc[i]) & 0xFFFFFF
			v.msbRising = old&0x800000 == 0 && v.acc&0x800000 != 0
			// noise: clocked on every rising edge of bit 19
			edges := (uint64(old)+uint64(inc[i])+0x80000)>>20 - (uint64(old)+0x80000)>>20
			for ; edges > 0; edges-- {
				bit := (v.noise>>22 ^ v.noise>>17) & 1
				v.noise = (v.noise<<1 | bit) & 0x7FFFFF
			}
		}
		for i := range c.v {
			v := &c.v[i]
			if v.ctrl&2 != 0 && c.v[(i+2)%3].msbRising {
				v.acc = 0
			}
		}
		mix := 0.0
		for i := range c.v {
			v := &c.v[i]
			c.envelope(v)
			w := c.wave(i)
			if w < 0 {
				continue
			}
			mix += (float64(w) - 2048) * v.env
		}
		s := mix * float64(c.vol) / 15 * 5
		if s > 32767 {
			s = 32767
		} else if s < -32768 {
			s = -32768
		}
		out[n] = int16(s)
	}
}

// wave: the 12 bit output of voice i (-1 when no waveform is selected).
func (c *Chip) wave(i int) int {
	v := &c.v[i]
	sel := v.ctrl >> 4
	if sel == 0 {
		return -1
	}
	acc := v.acc
	out := 0xFFF
	if sel&1 != 0 { // triangle (ring modulation: the msb of the voice before)
		msb := acc & 0x800000
		if v.ctrl&4 != 0 {
			msb ^= c.v[(i+2)%3].acc & 0x800000
		}
		t := acc >> 11 & 0xFFF
		if msb != 0 {
			t ^= 0xFFF
		}
		out &= int(t<<1) & 0xFFF
	}
	if sel&2 != 0 { // saw
		out &= int(acc >> 12)
	}
	if sel&4 != 0 { // pulse
		if acc>>12 >= uint32(v.pw) {
			out &= 0xFFF
		} else {
			out &= 0
		}
	}
	if sel&8 != 0 { // noise
		n := v.noise
		w := (n>>20&1)<<11 | (n>>18&1)<<10 | (n>>14&1)<<9 | (n>>11&1)<<8 | (n>>9&1)<<7 | (n>>5&1)<<6 | (n>>2&1)<<5 | (n&1)<<4
		out &= int(w)
	}
	return out
}

func (c *Chip) envelope(v *voice) {
	per := 1000.0 / Rate // ms per sample
	switch v.state {
	case 0:
		v.env += per / attackMs[v.ad>>4]
		if v.env >= 1 {
			v.env = 1
			v.state = 1
		}
	case 1:
		sus := float64(v.sr>>4) / 15
		if v.env > sus {
			// exponential, reaches the sustain level in about the decay time
			k := per / (attackMs[v.ad&15] * 3) * 4.6
			v.env -= (v.env - sus + 0.002) * k
			if v.env < sus {
				v.env = sus
			}
		}
	case 2:
		if v.env > 0 {
			k := per / (attackMs[v.sr&15] * 3) * 4.6
			v.env -= (v.env + 0.002) * k
			if v.env < 0 {
				v.env = 0
			}
		}
	}
}
