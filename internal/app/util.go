package app

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"  // image files for the editors
	_ "image/jpeg" // image files for the editors
	_ "image/png"  // image files for the editors
	"path/filepath"
	"strconv"
	"strings"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/gfx"
)

// --- small helpers ------------------------------------------------------------------------------

func itoa(v int) string { return strconv.Itoa(v) }

func floorDiv(a, b int) int {
	q := a / b
	if (a%b != 0) && ((a < 0) != (b < 0)) {
		q--
	}
	return q
}

func absI(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// decodeImage reads a PNG, GIF, JPEG or BMP file.
func decodeImage(data []byte, path string) (image.Image, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".bmp" || (len(data) > 2 && data[0] == 'B' && data[1] == 'M') {
		return c64.DecodeBMP(data)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Cannot read image: %v", err)
	}
	return img, nil
}

func (a *App) rememberDir(p string) {
	a.set.LastDir = filepath.Dir(p)
	a.saveSettings()
}

// FixDoubleExt removes a doubled file extension ("game.prg.prg" → "game.prg"),
// which some system save dialogs produce.
func FixDoubleExt(p string) string {
	for {
		ext := filepath.Ext(p)
		if ext == "" {
			return p
		}
		rest := strings.TrimSuffix(p, ext)
		if !strings.EqualFold(filepath.Ext(rest), ext) {
			return p
		}
		p = rest
	}
}

// dashedFrame draws a dashed frame; phase moves the pattern.
func dashedFrame(m *gfx.Image, r gfx.Rect, c1, c2 uint32, phase int) {
	p := 0
	put := func(x, y int) {
		if ((p+phase)/4)&1 == 0 {
			m.Set(x, y, c1)
		} else {
			m.Set(x, y, c2)
		}
		p++
	}
	for x := r.X; x < r.Right(); x++ {
		put(x, r.Y)
	}
	for y := r.Y + 1; y < r.Bottom(); y++ {
		put(r.Right()-1, y)
	}
	for x := r.Right() - 2; x >= r.X; x-- {
		put(x, r.Bottom()-1)
	}
	for y := r.Bottom() - 2; y > r.Y; y-- {
		put(r.X, y)
	}
}

// forLine calls f for every point of a line (Bresenham).
func forLine(x0, y0, x1, y1 int, f func(x, y int)) {
	dx := absI(x1 - x0)
	dy := -absI(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	e := dx + dy
	for {
		f(x0, y0)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * e
		if e2 >= dy {
			e += dy
			x0 += sx
		}
		if e2 <= dx {
			e += dx
			y0 += sy
		}
	}
}
