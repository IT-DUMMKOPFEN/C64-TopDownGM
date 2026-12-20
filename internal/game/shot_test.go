package game

import (
	"image"
	"image/png"
	"os"
	"testing"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/c64emu"
)

func savePNG(t *testing.T, m *c64emu.Machine, path string) {
	pal := &c64.Palettes[c64.FindPalette(c64.DefaultPalette)]
	img := image.NewRGBA(image.Rect(0, 0, c64emu.ScreenW, c64emu.ScreenH))
	for i, c := range m.Pixels {
		v := pal.Colors[c&15]
		o := i * 4
		img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = byte(v>>16), byte(v>>8), byte(v), 255
	}
	f, _ := os.Create(path)
	png.Encode(f, img)
	f.Close()
}
