package game

import (
	"errors"
	"sort"

	"c64dpainter/internal/fli"
)

// PictureFromFile reads a C64 picture (Koala, Art Studio, … – what the paint program opens).
func PictureFromFile(name string, data []byte) (*Picture, error) {
	p, err := fli.ReadC64(name, data)
	if err != nil {
		return nil, err
	}
	if p.Frame2 != nil {
		return nil, errors.New("interlace pictures cannot be used")
	}
	bg := -1
	if p.Multicolor && (len(data) == 10003 || len(data) == 10001) {
		bg = int(data[len(data)-1] & 15)
	}
	return PictureFromPixels(p.Frame1, p.Multicolor, bg), nil
}

// PictureFromPixels makes a bitmap from 320 × 200 colours (multicolour: pairs of equal pixels).
// bg < 0: the most common colour.
func PictureFromPixels(px []int, multi bool, bg int) *Picture {
	pic := &Picture{Multi: multi, Bitmap: make([]byte, 8000), Screen: make([]byte, 1000), Color: make([]byte, 1000)}
	if bg < 0 {
		var n [16]int
		for _, c := range px {
			n[c&15]++
		}
		bg = 0
		for c := range n {
			if n[c] > n[bg] {
				bg = c
			}
		}
	}
	pic.BG = byte(bg)
	for cy := 0; cy < 25; cy++ {
		for cx := 0; cx < 40; cx++ {
			var n [16]int
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x++ {
					n[px[(cy*8+y)*320+cx*8+x]&15]++
				}
			}
			var cols []int
			for c := range n {
				if n[c] > 0 && (!multi || c != bg) {
					cols = append(cols, c)
				}
			}
			sort.Slice(cols, func(i, j int) bool { return n[cols[i]] > n[cols[j]] })
			cell := cy*40 + cx
			if multi {
				for len(cols) < 3 {
					cols = append(cols, bg)
				}
				pens := []int{bg, cols[0], cols[1], cols[2]}
				pic.Screen[cell] = byte(cols[0]<<4 | cols[1])
				pic.Color[cell] = byte(cols[2])
				for y := 0; y < 8; y++ {
					var b byte
					for x := 0; x < 4; x++ {
						c := px[(cy*8+y)*320+cx*8+x*2] & 15
						b = b<<2 | byte(nearestPen(c, pens))
					}
					pic.Bitmap[cell*8+y] = b
				}
			} else {
				for len(cols) < 2 {
					cols = append(cols, 0)
				}
				fg, bk := cols[0], cols[1]
				pic.Screen[cell] = byte(fg<<4 | bk)
				for y := 0; y < 8; y++ {
					var b byte
					for x := 0; x < 8; x++ {
						b <<= 1
						if px[(cy*8+y)*320+cx*8+x]&15 == fg {
							b |= 1
						}
					}
					pic.Bitmap[cell*8+y] = b
				}
			}
		}
	}
	return pic
}

func nearestPen(c int, pens []int) int {
	for i, p := range pens {
		if p == c {
			return i
		}
	}
	return 0
}

// Pixels: the picture as 320 × 200 colours (for the editor and tests).
func (p *Picture) Pixels() []int {
	px := make([]int, 320*200)
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			cell := (y/8)*40 + x/8
			b := p.Bitmap[cell*8+y%8]
			s := p.Screen[cell]
			var c byte
			if p.Multi {
				switch b >> (6 - uint(x&6)) & 3 {
				case 0:
					c = p.BG
				case 1:
					c = s >> 4
				case 2:
					c = s & 15
				default:
					c = p.Color[cell] & 15
				}
			} else if b&(0x80>>uint(x&7)) != 0 {
				c = s >> 4
			} else {
				c = s & 15
			}
			px[y*320+x] = int(c & 15)
		}
	}
	return px
}
