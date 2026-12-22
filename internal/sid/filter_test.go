package sid

import "testing"

// A low pass filter with a low cutoff makes a bright saw wave much quieter at high pitch.
func TestFilter(t *testing.T) {
	level := func(filter bool) float64 {
		c := New()
		c.Write(0x00, 0x00)
		c.Write(0x01, 0x40) // high saw
		c.Write(0x05, 0x00)
		c.Write(0x06, 0xF0)
		c.Write(0x04, 0x21)
		if filter {
			c.Write(0x15, 0)
			c.Write(0x16, 10) // low cutoff
			c.Write(0x17, 0x01)
			c.Write(0x18, 0x1F) // low pass, volume 15
		} else {
			c.Write(0x18, 0x0F)
		}
		buf := make([]int16, 4410)
		c.Render(buf)
		sum := 0.0
		for _, v := range buf[2000:] {
			sum += float64(v) * float64(v)
		}
		return sum
	}
	if dry, wet := level(false), level(true); wet > dry/4 {
		t.Fatalf("filter does not cut: %.0f → %.0f", dry, wet)
	}
}
