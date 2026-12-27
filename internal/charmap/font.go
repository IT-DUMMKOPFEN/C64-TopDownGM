package charmap

// FontChars: the first characters of the set (@ … ?) are the letters of the game: HUD, dialogs and
// the titles show them. The graphics of the map use the characters from here on.
const FontChars = 64

// ReserveFont makes the characters 0..63 the font: graphics the map uses there move to free
// characters behind them (also counts uses outside the map), and empty places get their letter from
// letter. The map tells which character went where (nil: nothing moved).
func (p *Project) ReserveFont(letter func(c int) [8]byte, also ...uint16) map[uint16]uint16 {
	used := map[uint16]bool{}
	for _, c := range p.Map {
		used[c] = true
	}
	for _, t := range p.Tiles {
		for _, c := range t {
			used[c] = true
		}
	}
	for _, in := range p.TileInfos {
		for _, m := range in.More {
			for _, c := range m.Cells {
				used[c] = true
			}
		}
	}
	for _, c := range also {
		used[c] = true
	}
	span := map[uint16]int{} // animations keep their characters in a row
	for _, a := range p.Anims {
		if used[a.Base] && a.Count > 1 {
			span[a.Base] = a.Count
			for i := 1; i < a.Count; i++ {
				used[a.Base+uint16(i)] = true
			}
		}
	}
	for c := range used {
		if int(c) >= p.N() {
			delete(used, c)
		}
	}
	graphic := func(c uint16) bool {
		return used[c] && p.Chars[c] != letter(int(c)) && !(p.Chars[c] == [8]byte{} && (c == p.Empty || c == 32))
	}
	free := func(c int) bool {
		return c >= p.N() || !used[uint16(c)] && p.Chars[c] == [8]byte{} && p.AnimOf(uint16(c)) == nil
	}
	moved := map[uint16]uint16{}
	place := func(n int) int {
	next:
		for c := FontChars; ; c++ {
			for i := 0; i < n; i++ {
				if !free(c + i) {
					continue next
				}
			}
			return c
		}
	}
	for c := 0; c < FontChars; c++ {
		n := max(1, span[uint16(c)])
		if _, ok := moved[uint16(c)]; ok || c >= p.N() || n == 1 && !graphic(uint16(c)) {
			continue
		}
		to := place(n)
		if to+n > MaxChars {
			break
		}
		if to+n > p.N() {
			p.SetCount(to + n)
		}
		for i := 0; i < n; i++ {
			a, b := uint16(c+i), uint16(to+i)
			moved[a], used[b] = b, true
			p.Chars[b], p.Colors[b] = p.Chars[a], p.Colors[a]
			p.SetProp(b, p.Prop(a))
			p.SetCharFlag(b, p.CharFlag(a))
		}
	}
	for i := range p.Anims {
		if b, ok := moved[p.Anims[i].Base]; ok {
			p.Anims[i].Base = b
		}
	}
	for i := range p.ColAnims {
		if b, ok := moved[p.ColAnims[i].Char]; ok {
			p.ColAnims[i].Char = b
		}
	}
	swap := func(l []uint16) {
		for i, c := range l {
			if b, ok := moved[c]; ok {
				l[i] = b
			}
		}
	}
	swap(p.Map)
	for _, t := range p.Tiles {
		swap(t)
	}
	for _, in := range p.TileInfos {
		for _, m := range in.More {
			swap(m.Cells)
		}
	}
	if b, ok := moved[p.Empty]; ok {
		p.Empty = b
	}
	for c := 0; c < FontChars; c++ {
		_, gone := moved[uint16(c)]
		if gone {
			p.SetProp(uint16(c), 0)
		}
		if gone || p.Chars[c] == [8]byte{} {
			p.Chars[c] = letter(c)
			if c != 32 {
				p.Colors[c] = 1
			}
		}
	}
	if len(moved) == 0 {
		return nil
	}
	return moved
}
