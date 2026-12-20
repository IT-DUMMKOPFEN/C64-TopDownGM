package charmap

// FramePixel: the colour of pixel (x, y) of character f shown in the colour of character c
// (an animated character shows the pixels of its frames in its own colour).
func (p *Project) FramePixel(c, f uint16, x, y int) byte {
	if int(c) >= len(p.Chars) || int(f) >= len(p.Chars) {
		return p.BG & 15
	}
	b, col := p.Chars[f][y], p.Colors[c]&15
	if p.Multi && col >= 8 {
		switch (b >> (6 - uint(x&6))) & 3 {
		case 0:
			return p.BG & 15
		case 1:
			return p.MC1 & 15
		case 2:
			return p.MC2 & 15
		}
		return col & 7
	}
	if b&(0x80>>uint(x)) != 0 {
		return col
	}
	return p.BG & 15
}

// FlipH mirrors the character left to right (multicolour: the pixel pairs).
func FlipH(ch *[8]byte, mc bool) {
	for y := range ch {
		b, r := ch[y], byte(0)
		if mc {
			for i := 0; i < 4; i++ {
				r = r<<2 | (b>>(2*uint(i)))&3
			}
		} else {
			for i := 0; i < 8; i++ {
				r = r<<1 | (b>>uint(i))&1
			}
		}
		ch[y] = r
	}
}

// FlipV mirrors the character top to bottom.
func FlipV(ch *[8]byte) {
	for y := 0; y < 4; y++ {
		ch[y], ch[7-y] = ch[7-y], ch[y]
	}
}

// Shift moves the pixels by one pixel (multicolour: one pair) with wrap-around.
func Shift(ch *[8]byte, dx, dy int, mc bool) {
	n := uint(1)
	if mc {
		n = 2
	}
	for y := range ch {
		b := ch[y]
		switch {
		case dx > 0:
			b = b>>n | b<<(8-n)
		case dx < 0:
			b = b<<n | b>>(8-n)
		}
		ch[y] = b
	}
	switch {
	case dy > 0:
		l := ch[7]
		copy(ch[1:], ch[:7])
		ch[0] = l
	case dy < 0:
		f := ch[0]
		copy(ch[:7], ch[1:])
		ch[7] = f
	}
}

// Invert swaps set and empty pixels (multicolour: pens 0 ↔ 3 and 1 ↔ 2).
func Invert(ch *[8]byte) {
	for y := range ch {
		ch[y] = ^ch[y]
	}
}
