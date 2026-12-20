package game

import "c64topdowngm/internal/sid"

// SoundPCM plays a sound effect as the C64 game does (the "sound" and "sfxplay" routines of the
// engine on SID voice 3, 50 frames per second) and returns it as samples at sid.Rate.
func SoundPCM(s Sound) []int16 {
	c := sid.New()
	const fpf = sid.Rate / 50
	w := func(r, v int) { c.Write(byte(r), byte(v)) }
	pulse := s.Pulse & 0xFFF
	if pulse == 0 {
		pulse = 0x800
	}
	w(0x12, 0)
	w(0x13, int(s.AD))
	w(0x14, int(s.SR))
	f := s.Freq & 0xFFFF
	w(0x0e, f&255)
	w(0x0f, f>>8)
	w(0x10, pulse&255)
	w(0x11, pulse>>8)
	w(0x12, int(s.Wave)|1)
	w(0x18, 15)
	var out []int16
	t := s.Len & 255
	buf := make([]int16, fpf)
	quiet := 0
	for frame := 0; frame < 50*4; frame++ {
		c.Render(buf)
		out = append(out, buf...)
		// sfxplay
		if t > 0 {
			t--
			if t == 0 {
				w(0x12, int(s.Wave))
			} else {
				f = (f + s.Delta) & 0xFFFF
				w(0x0e, f&255)
				w(0x0f, f>>8)
			}
		} else {
			peak := 0
			for _, v := range buf {
				if v > int16(peak) {
					peak = int(v)
				} else if -int(v) > peak {
					peak = -int(v)
				}
			}
			if peak < 120 {
				if quiet++; quiet > 3 {
					break
				}
			} else {
				quiet = 0
			}
		}
	}
	return out
}
