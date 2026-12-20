package c64

import (
	"sort"
)

// --- Hires modes ---------------------------------------------------------------------
//
// Besides multicolor a picture can be in the standard bitmap mode ("hires"):
// 320 × 200 pixels, every 8 × 8 cell has two colors (screen RAM: high nibble
// for the set bits, low nibble for the clear bits) and there is no common
// background. "Hires free" has the same size but no color rules at all; it
// is reduced to two colors per cell when it is exported for the C64.
//
// Hires pictures always use the layers (L). The pixel values are the same as
// in multicolor; pixels where no visible layer paints show the paper color
// (BG). HP holds the composite: the color of every pixel.

// Mode is the graphics mode of a picture.
type Mode uint8

const (
	ModeMulti Mode = iota // multicolor bitmap, 160 × 200, 4 × 8 cells, BG + 3 colors
	ModeHires             // standard bitmap, 320 × 200, 8 × 8 cells, 2 colors
	ModeFree              // 320 × 200 with all colors (no rules)
	modeCount
)

// HW is the width of a hires picture.
const HW = 320

// Hires reports whether the picture is 320 pixels wide.
func (p *Picture) Hires() bool { return p.Mode != ModeMulti }

// Width returns the width in pixels (160 multicolor, 320 hires).
func (p *Picture) Width() int {
	if p.Hires() {
		return HW
	}
	return W
}

// CellW returns the width of a color cell in pixels (4 or 8).
func (p *Picture) CellW() int {
	if p.Hires() {
		return 8
	}
	return 4
}

// CellOrigin returns the top left pixel of a cell.
func (p *Picture) CellOrigin(cell int) (int, int) {
	return (cell % Cols) * p.CellW(), (cell / Cols) * 8
}

// hVisibleCellColors returns the visible colors of a cell, most frequent first.
func (p *Picture) hVisibleCellColors(cell int) []int {
	var cnt [16]int
	cx, cy := p.CellOrigin(cell)
	for y := cy; y < cy+8; y++ {
		for x := cx; x < cx+8; x++ {
			cnt[p.HP[y*HW+x]]++
		}
	}
	var cols []int
	for k := 0; k < 16; k++ {
		if cnt[k] > 0 {
			cols = append(cols, k)
		}
	}
	sort.SliceStable(cols, func(i, j int) bool { return cnt[cols[i]] > cnt[cols[j]] })
	return cols
}

// HiresData returns the bitmap (8000 bytes) and the screen RAM (1000 bytes)
// of the visible hires picture. Cells with more than two colors ("Hires
// free") keep their two most frequent colors; the other pixels get the
// nearer of the two.
func (p *Picture) HiresData(pal *Palette) (bitmap, screen []byte) {
	bitmap = make([]byte, 8000)
	screen = make([]byte, 1000)
	for cell := 0; cell < Cells; cell++ {
		cols := p.hVisibleCellColors(cell)
		var fg, bg int
		switch len(cols) {
		case 1:
			fg, bg = int(p.BG), cols[0]
			if fg == bg {
				fg = 0
			}
		default:
			// the paper color (if used) stays in the low nibble
			fg, bg = cols[0], cols[1]
			if fg == int(p.BG) {
				fg, bg = bg, fg
			}
		}
		screen[cell] = byte(fg<<4 | bg)
		cx, cy := p.CellOrigin(cell)
		for y := 0; y < 8; y++ {
			var b byte
			for x := 0; x < 8; x++ {
				c := int(p.HP[(cy+y)*HW+cx+x])
				on := c == fg
				if c != fg && c != bg && pal != nil {
					on = colorDistPal(pal, c, fg) < colorDistPal(pal, c, bg)
				}
				if on {
					b |= 0x80 >> x
				}
			}
			bitmap[cell*8+y] = b
		}
	}
	return
}

func colorDistPal(pal *Palette, a, b int) int {
	r1, g1, b1 := rgbOf(pal.Colors[a&15])
	r2, g2, b2 := rgbOf(pal.Colors[b&15])
	return ColorDist(r1, g1, b1, r2, g2, b2)
}

// SetHiresData fills a hires picture (without layers) from a bitmap and the
// screen RAM. The paper color becomes the most frequent color.
func (p *Picture) SetHiresData(bitmap, screen []byte) {
	if p.Mode == ModeMulti {
		p.Mode = ModeHires
	}
	var hist [16]int
	for cell := 0; cell < Cells; cell++ {
		fg, bg := screen[cell]>>4, screen[cell]&15
		cx, cy := p.CellOrigin(cell)
		for y := 0; y < 8; y++ {
			b := bitmap[cell*8+y]
			for x := 0; x < 8; x++ {
				c := bg
				if b&(0x80>>x) != 0 {
					c = fg
				}
				p.HP[(cy+y)*HW+cx+x] = c
				hist[c]++
			}
		}
	}
	best := 0
	for c := range hist {
		if hist[c] > hist[best] {
			best = c
		}
	}
	p.BG = uint8(best)
}

// --- hires file formats ----------------------------------------------------------------

// Art Studio hires (.art, .aas, .hpi): load address $2000, bitmap (8000),
// screen RAM (1000), border color; 9009 bytes with padding.
const artSize = 9009

// SaveART writes an Art Studio hires picture (load address $2000).
func (p *Picture) SaveART(pal *Palette) []byte {
	bm, scr := p.HiresData(pal)
	out := []byte{0x00, 0x20}
	out = append(out, bm...)
	out = append(out, scr...)
	out = append(out, p.Border&15)
	for len(out) < artSize {
		out = append(out, 0)
	}
	return out
}

// --- conversion ------------------------------------------------------------------------
