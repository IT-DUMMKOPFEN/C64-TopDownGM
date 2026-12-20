package c64

// --- Side border sprites (experimental, multicolor only) -------------------------------
//
// With the side border opened, sprites are visible left and right of the
// bitmap. The editor keeps one strip per side: 12 multicolor pixels (one
// sprite width, 24 screen pixels) × 200 lines, split into 10 sprites of
// 21 lines that are shown one below the other (a sprite multiplexer in the
// C64 program).
//
// Every 12 × 21 block has its own sprite color; multicolor 1 ($D025) and
// multicolor 2 ($D026) are shared by all blocks. Transparent pixels show the
// background color ($D021), as the open border does on the C64.

const (
	SideW     = 12 // multicolor pixels per strip
	SideRows  = 10 // sprites per strip
	SideCount = 2  // left, right
)

// SideSprites holds the two strips. Pixels: 0 = transparent, 1..16 = color+1.
type SideSprites struct {
	MC1, MC2 uint8
	Col      [SideCount][SideRows]uint8
	Pix      [SideCount][SideW * H]uint8
}

// SideActive reports whether the side border strips are in use.
func (p *Picture) SideActive() bool { return p.SideOn && p.Mode == ModeMulti }

// SideAt maps a picture x coordinate to a strip: left strip x = -12..-1,
// right strip x = 160..171.
func SideAt(x int) (side, sx int, ok bool) {
	switch {
	case x >= -SideW && x < 0:
		return 0, x + SideW, true
	case x >= W && x < W+SideW:
		return 1, x - W, true
	}
	return 0, 0, false
}

// SideColorAt returns the visible color of a strip pixel.
func (p *Picture) SideColorAt(side, sx, y int) uint8 {
	if y < 0 || y >= H || sx < 0 || sx >= SideW {
		return p.BG
	}
	v := p.Side.Pix[side][y*SideW+sx]
	if v == 0 {
		return p.BG
	}
	return v - 1
}
