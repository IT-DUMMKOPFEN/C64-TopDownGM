// Package charmap holds a character map project for the map editor: a hires
// character set (256 characters like one C64 set, or more like CharPad Pro,
// one colour per character), blocks of characters ("tiles", all of the same
// size) and a map made of characters. Blocks are stamped onto the map freely;
// when the project is saved as a CharPad file (.ctm) the map is cut into
// blocks again.
package charmap

import "fmt"

// Limits of a project.
const (
	SetChars   = 256   // characters of one C64 character set
	MaxChars   = 65536 // characters of a project (as in CharPad files)
	MaxTileDim = 16
	MaxMapDim  = 4096
)

// Project: one map with its character set and blocks.
type Project struct {
	Chars  [][8]byte // the pixels of each character; at least 256
	Colors []byte    // colour of each character (colour RAM, 0..15; multicolour: 8..15 = MC, colour 0..7)
	BG     byte      // $D021
	Border byte      // $D020
	Multi  bool      // multicolour project: characters with colour 8..15 show in multicolour
	MC1    byte      // $D022 (multicolour 1)
	MC2    byte      // $D023 (multicolour 2)

	TileW, TileH int        // size of a block in characters
	Tiles        [][]uint16 // block k: TileW*TileH characters, row by row
	TileNames    []string   // name of each block (may be shorter than Tiles)
	TileFlags    []byte     // 8 flag bits of each block (may be shorter than Tiles)

	W, H   int      // map size in characters
	Map    []uint16 // character of each map cell, row by row
	Events []byte   // event layer: one byte per map cell (0 = none); nil when unused
	Empty  uint16   // character of empty cells (for new rows and padding)

	Anims []Anim // animated characters
	// CharFlags: 8 flag bits of each character (from CharPad;
	// the low 4 bits are the CharPad material).
	CharFlags []byte
}

// Anim: a character that shows the pixels of Count characters from Base on, one after the
// other, Speed frames (1/50 s) each. The map uses the character Base.
type Anim struct {
	Base  uint16 `json:"base"`
	Count int    `json:"count"`
	Speed int    `json:"speed"`
}

// New makes an empty project: 256 empty characters, light blue on blue.
func New(w, h, tw, th int) *Project {
	p := &Project{BG: 6, Border: 14, MC1: 11, MC2: 12, TileW: clamp(tw, 1, MaxTileDim), TileH: clamp(th, 1, MaxTileDim), Empty: 32}
	p.SetCount(SetChars)
	p.W, p.H = clamp(w, 1, MaxMapDim), clamp(h, 1, MaxMapDim)
	p.Map = make([]uint16, p.W*p.H)
	for i := range p.Map {
		p.Map[i] = p.Empty
	}
	return p
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// N: the number of characters of the set.
func (p *Project) N() int { return len(p.Chars) }

// SetCount changes the size of the character set (at least 256); new characters are empty
// and light blue.
func (p *Project) SetCount(n int) {
	n = clamp(n, SetChars, MaxChars)
	for len(p.Chars) < n {
		p.Chars = append(p.Chars, [8]byte{})
		p.Colors = append(p.Colors, 14)
	}
	for len(p.CharFlags) < len(p.Chars) {
		p.CharFlags = append(p.CharFlags, 0)
	}
	p.Chars, p.Colors, p.CharFlags = p.Chars[:n], p.Colors[:n], p.CharFlags[:n]
}

// Clone makes a deep copy (for undo).
func (p *Project) Clone() *Project {
	q := *p
	q.Chars = append([][8]byte(nil), p.Chars...)
	q.Colors = append([]byte(nil), p.Colors...)
	q.Map = append([]uint16(nil), p.Map...)
	q.Tiles = make([][]uint16, len(p.Tiles))
	for i, t := range p.Tiles {
		q.Tiles[i] = append([]uint16(nil), t...)
	}
	q.TileNames = append([]string(nil), p.TileNames...)
	q.TileFlags = append([]byte(nil), p.TileFlags...)
	if p.Events != nil {
		q.Events = append([]byte(nil), p.Events...)
	}
	q.Anims = append([]Anim(nil), p.Anims...)
	q.CharFlags = append([]byte(nil), p.CharFlags...)
	return &q
}

// Event and SetEvent: the event layer.
func (p *Project) Event(x, y int) byte {
	if p.Events == nil || x < 0 || y < 0 || x >= p.W || y >= p.H {
		return 0
	}
	return p.Events[y*p.W+x]
}

// At returns the character of a map cell (Empty outside the map).
func (p *Project) At(x, y int) uint16 {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return p.Empty
	}
	return p.Map[y*p.W+x]
}

// Set changes a map cell (cells outside the map are ignored).
func (p *Project) Set(x, y int, c uint16) {
	if x >= 0 && y >= 0 && x < p.W && y < p.H {
		p.Map[y*p.W+x] = c
	}
}

// Stamp puts block k with its top left corner at (x, y).
func (p *Project) Stamp(k, x, y int) {
	if k < 0 || k >= len(p.Tiles) {
		return
	}
	t := p.Tiles[k]
	for ty := 0; ty < p.TileH; ty++ {
		for tx := 0; tx < p.TileW; tx++ {
			p.Set(x+tx, y+ty, t[ty*p.TileW+tx])
		}
	}
}

// Resize changes the map size; the map keeps its top left part, new cells are empty.
func (p *Project) Resize(w, h int) {
	w, h = clamp(w, 1, MaxMapDim), clamp(h, 1, MaxMapDim)
	m := make([]uint16, w*h)
	var ev []byte
	if p.Events != nil {
		ev = make([]byte, w*h)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m[y*w+x] = p.At(x, y)
			if ev != nil {
				ev[y*w+x] = p.Event(x, y)
			}
		}
	}
	p.W, p.H, p.Map, p.Events = w, h, m, ev
}

// HighChar: the highest character used on the map or in a block.
func (p *Project) HighChar() int {
	hi := int(p.Empty)
	for _, c := range p.Map {
		hi = max(hi, int(c))
	}
	for _, t := range p.Tiles {
		for _, c := range t {
			hi = max(hi, int(c))
		}
	}
	return hi
}

// UsedChars: the number of characters to save: the whole set (256 or more).
func (p *Project) UsedChars() int { return max(p.N(), p.HighChar()+1) }

// CharPixel returns the colour of pixel (x, y) of character c: hires, or in a multicolour
// project for a character with colour 8..15 one of background, MC1, MC2 and colour 0..7
// for each pair of pixels.
func (p *Project) CharPixel(c uint16, x, y int) byte { return p.FramePixel(c, c, x, y) }

func (p *Project) String() string {
	return fmt.Sprintf("map %d×%d, %d characters, %d blocks of %d×%d", p.W, p.H, p.UsedChars(), len(p.Tiles), p.TileW, p.TileH)
}

// commonChar: the character used most often on the map (the usual "empty" character).
func (p *Project) commonChar() uint16 {
	n := map[uint16]int{}
	best := uint16(0)
	for _, c := range p.Map {
		n[c]++
		if n[c] > n[best] {
			best = c
		}
	}
	return best
}
