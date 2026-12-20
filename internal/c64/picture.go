// Package c64 bildet den Multicolor-Bitmap-Modus des C64 exakt nach.
//
// Ein Bild besteht aus 160×200 Bildpunkten mit je einem Bitpaar:
//
//	%00 → Hintergrundfarbe ($D021, global)
//	%01 → Bits 4–7 des Bildschirmspeichers (Screen RAM) der Zelle
//	%10 → Bits 0–3 des Bildschirmspeichers der Zelle
//	%11 → Farbspeicher (Color RAM, $D800) der Zelle
//
// Eine Zelle ist 4×8 Bildpunkte groß (40×25 Zellen). Pro Zelle sind also
// höchstens vier Farben möglich, davon eine global.
package c64

const (
	W     = 160
	H     = 200
	Cols  = 40
	Rows  = 25
	Cells = Cols * Rows
)

// Picture enthält genau die Daten, die der C64 anzeigt.
type Picture struct {
	Bits     [W * H]uint8 // Bitpaar je Bildpunkt (0..3)
	Screen   [Cells]uint8 // Bildschirmspeicher: hohes Nibble = %01, niedriges = %10
	ColorRAM [Cells]uint8 // Farbspeicher (nur Bits 0–3) = %11
	BG       uint8        // Hintergrundfarbe $D021 = %00
	Border   uint8        // Rahmenfarbe $D020 (nur für PRG/Anzeige)

	// Paint layers of the editor (see layers.go). Bits, Screen and ColorRAM
	// then hold the composite of the visible layers.
	Layered bool
	L       [][HW * H]uint8 // 0 = transparent, 1..16 = color+1, 17 = background
	Hide    []bool
	Free    []bool   // free layers ignore the color rules (see layers.go)
	Names   []string // "" = default name
	Active  int      // layer that tools paint into

	// Graphics mode (see hires.go). Hires pictures keep the color of every
	// pixel in HP (320 × 200); Bits, Screen and ColorRAM are not used.
	Mode Mode
	HP   [HW * H]uint8

	// Sprites in the opened side border (side.go, multicolor only).
	SideOn bool
	Side   SideSprites
}

// ConflictMode bestimmt, was passiert, wenn eine Zelle schon vier Farben hat.
type ConflictMode int

const (
	ConflictBlock   ConflictMode = iota // Bildpunkt wird nicht gesetzt
	ConflictReplace                     // seltenste Zellfarbe wird ersetzt
	ConflictNearest                     // ähnlichste vorhandene Zellfarbe wird genutzt

	// ConflictProtect (added to a mode) protects the other layers: a clash
	// may only replace colors that no other layer uses in the cell.
	ConflictProtect ConflictMode = 16
)

// PlotResult beschreibt das Ergebnis eines Setzvorgangs.
type PlotResult int

const (
	PlotOK PlotResult = iota
	PlotBlocked
	PlotReplaced
	PlotSubstituted
)

// Clone returns a deep copy (the layers are copied too).
func (p *Picture) Clone() *Picture {
	q := *p
	q.L = append([][HW * H]uint8(nil), p.L...)
	q.Hide = append([]bool(nil), p.Hide...)
	q.Free = append([]bool(nil), p.Free...)
	q.Names = append([]string(nil), p.Names...)
	return &q
}

// CellOf liefert den Zellindex eines Bildpunkts.
func CellOf(x, y int) int { return (y>>3)*Cols + (x >> 2) }

// SlotColor liefert die Farbe eines Bitpaars in einer Zelle.
func (p *Picture) SlotColor(cell, slot int) uint8 {
	switch slot {
	case 0:
		return p.BG
	case 1:
		return p.Screen[cell] >> 4
	case 2:
		return p.Screen[cell] & 15
	default:
		return p.ColorRAM[cell] & 15
	}
}

// ColorAt liefert die sichtbare Farbe eines Bildpunkts.
func (p *Picture) ColorAt(x, y int) uint8 {
	if p.Hires() {
		if x < 0 || y < 0 || x >= HW || y >= H {
			return p.BG
		}
		return p.HP[y*HW+x]
	}
	if x < 0 || y < 0 || x >= W || y >= H {
		if side, sx, ok := SideAt(x); ok && p.SideActive() && y >= 0 && y < H {
			return p.SideColorAt(side, sx, y)
		}
		return p.BG
	}
	if p.Layered && len(p.Free) > 0 {
		// a free layer pixel on top shows its own color
		i := y*W + x
		for l := len(p.L) - 1; l >= 0; l-- {
			if p.Hide[l] {
				continue
			}
			if c, ok := p.layerColor(p.L[l][i]); ok {
				if p.Free[l] {
					return c
				}
				break
			}
		}
	}
	return p.SlotColor(CellOf(x, y), int(p.Bits[y*W+x]))
}

func rgbOf(c uint32) (int, int, int) { return int(c >> 16 & 255), int(c >> 8 & 255), int(c & 255) }

// Bitmap liefert die 8000 Byte Bitmap im C64-Speicherlayout.
func (p *Picture) Bitmap() []byte {
	out := make([]byte, 8000)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			off := ((y>>3)*Cols+(x>>2))*8 + (y & 7)
			shift := uint(6 - 2*(x&3))
			out[off] |= (p.Bits[y*W+x] & 3) << shift
		}
	}
	return out
}
