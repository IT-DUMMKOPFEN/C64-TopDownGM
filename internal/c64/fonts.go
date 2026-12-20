package c64

import (
	_ "embed"
)

// The C64 character ROM (upper case/graphics and lower case), 256 × 8 bytes
// each. See charset/NOTICE.txt.
//
//go:embed charset/upper.bin
var CharsetUpper []byte

//go:embed charset/lower.bin
var CharsetLower []byte

// ScreenCode converts a character into a C64 screen code of the upper case
// (lower == false) or the lower case character set. Unknown characters
// become a space.
func ScreenCode(r rune, lower bool) uint8 {
	switch {
	case r == '@':
		return 0
	case r >= 'A' && r <= 'Z':
		if lower {
			return uint8(r-'A') + 65
		}
		return uint8(r-'A') + 1
	case r >= 'a' && r <= 'z':
		return uint8(r-'a') + 1
	case r >= ' ' && r <= '?':
		return uint8(r)
	case r == '[':
		return 27
	case r == '£':
		return 28
	case r == ']':
		return 29
	case r == '↑' || r == '^':
		return 30
	case r == '←' || r == '_':
		return 31
	}
	return 32
}

// TextFont selects a font of the text tool.
type TextFont int

const (
	FontWide   TextFont = iota // C64 characters, every pixel a multicolor pixel (16 × 8 screen pixels)
	FontTall                   // the same, twice as high (16 × 16)
	FontNarrow                 // own 3 × 7 font in one cell (8 × 8 screen pixels)
	textFontCount
)
