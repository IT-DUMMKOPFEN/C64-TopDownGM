package c64

import (
	"image"
	"image/draw"
	"math"
)

// FitMode controls how an image is mapped onto the 320×200 screen.
type FitMode int

const (
	FitStretch FitMode = iota // stretch to 320×200
	FitContain                // keep aspect ratio, black borders
	FitCover                  // keep aspect ratio, crop the overflow
)

// PairMode controls how two horizontal screen pixels become one multicolor pixel.
type PairMode int

const (
	PairAverage PairMode = iota // average of both pixels
	PairLeft                    // take the left pixel
	PairRight                   // take the right pixel
)

// DitherMode selects the dithering method.
type DitherMode int

const (
	DitherNone DitherMode = iota
	DitherBayer2
	DitherBayer4
	DitherBayer8
	DitherCluster
	DitherLines
	DitherNoise
	DitherFloyd
	DitherAtkinson
	DitherJarvis
	DitherStucki
	DitherBurkes
	DitherSierra
	DitherSierraLite
	DitherBlueNoise   // ordered, void-and-cluster blue noise (no visible grid)
	DitherYliluoma    // pattern dithering that mixes two palette colors
	DitherCellPattern // ordered pattern aligned to the color cells
	ditherCount
)

// Adjust holds image adjustments. The zero value changes nothing.
type Adjust struct {
	Brightness int // -100..100
	Contrast   int // -100..100
	Saturation int // -100..100 (-100 = grey, +100 = double)
	Hue        int // -180..180 degrees
	Gamma      int // -100..100 (positive = brighter mid-tones)
	// AutoLevels stretches the picture to the full range first (as
	// "normalize" in Retropixels): 0 off, 1 each color channel, 2 brightness.
	AutoLevels int
}

// AutoLevelNames are the display names of the automatic contrast modes.
var AutoLevelNames = []string{"Off", "Each channel", "Brightness"}

// autoLevels stretches the colors to the full range.
func autoLevels(px [][3]int, mode int) [][3]int {
	if mode <= 0 || len(px) == 0 {
		return px
	}
	bounds := func(val func(c [3]int) int, cut int) (float64, float64) {
		var h [256]int
		for _, c := range px {
			h[clamp(val(c))]++
		}
		lo, hi, n := 0, 255, 0
		for lo < 255 && n+h[lo] <= cut {
			n += h[lo]
			lo++
		}
		n = 0
		for hi > 0 && n+h[hi] <= cut {
			n += h[hi]
			hi--
		}
		if hi-lo < 16 { // nearly flat: leave it
			return 0, 255
		}
		return float64(lo), float64(hi)
	}
	out := make([][3]int, len(px))
	if mode == 1 {
		var lo, hi [3]float64
		for ch := 0; ch < 3; ch++ {
			ch := ch
			// each channel from its darkest to its brightest value (as the
			// "normalize" of Retropixels); ignoring a few pixels here would
			// shift the colors of pictures with a color cast
			lo[ch], hi[ch] = bounds(func(c [3]int) int { return c[ch] }, 0)
		}
		for i, c := range px {
			for ch := 0; ch < 3; ch++ {
				out[i][ch] = clamp(int(math.Round((float64(c[ch]) - lo[ch]) * 255 / (hi[ch] - lo[ch]))))
			}
		}
		return out
	}
	// brightness: the darkest and brightest 0.1 % are ignored, so single
	// pixels do not spoil it; the colors keep their hue
	lo, hi := bounds(func(c [3]int) int { return (c[0]*299 + c[1]*587 + c[2]*114) / 1000 }, len(px)/1000)
	for i, c := range px {
		for ch := 0; ch < 3; ch++ {
			out[i][ch] = clamp(int(math.Round((float64(c[ch]) - lo) * 255 / (hi - lo))))
		}
	}
	return out
}

// ConvertOptions controls converting PNG/BMP images to multicolor.
type ConvertOptions struct {
	Fit        FitMode
	Pair       PairMode
	Dither     DitherMode
	Strength   int // dithering strength 0..100
	Serpentine bool
	BG         int // -1 = automatic
	Adjust     Adjust
	Match      ColorMatch // how similar colors are measured
	Cells      CellMethod // how the three colors of a cell are chosen
}

// CellMethod selects how the colors of the 4×8 cells are chosen.
type CellMethod int

const (
	CellsBestFit  CellMethod = iota // the three colors that fit the cell best
	CellsFrequent                   // the three most frequent colors (Retropixels)
	CellsFixed                      // the same three colors in all cells
	cellMethodCount
)

// ResamplePairs is Resample with a choice of how pixel pairs are merged.
func ResamplePairs(src image.Image, fit FitMode, pair PairMode) [][3]int {
	b := src.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	out := make([][3]int, W*H)
	// target area on the 320×200 screen
	dx, dy, dw, dh := 0.0, 0.0, 320.0, 200.0
	// 160×200 images already are multicolor pixels
	isFat := b.Dx() == 160 && b.Dy() == 200
	if !isFat && fit != FitStretch {
		sa := sw / sh
		ta := 320.0 / 200.0
		if (fit == FitContain) == (sa > ta) {
			dw = 320
			dh = 320 / sa
		} else {
			dh = 200
			dw = 200 * sa
		}
		dx = (320 - dw) / 2
		dy = (200 - dh) / 2
	}
	// source as premultiplied RGBA (= blended over black)
	src2 := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(src2, src2.Bounds(), src, b.Min, draw.Src)
	rgba := make([][3]int, b.Dx()*b.Dy())
	for i := range rgba {
		p := src2.Pix[i*4 : i*4+3]
		rgba[i] = [3]int{int(p[0]), int(p[1]), int(p[2])}
	}
	for ty := 0; ty < H; ty++ {
		for tx := 0; tx < W; tx++ {
			// the target pixel covers (2tx..2tx+2, ty..ty+1) on the 320×200 screen
			hx0, hx1 := float64(tx*2), float64(tx*2+2)
			if pair == PairLeft && !isFat {
				hx1 = hx0 + 1
			} else if pair == PairRight && !isFat {
				hx0 = hx0 + 1
			}
			x0 := (hx0 - dx) / dw * sw
			x1 := (hx1 - dx) / dw * sw
			y0 := (float64(ty) - dy) / dh * sh
			y1 := (float64(ty+1) - dy) / dh * sh
			if x1 <= 0 || y1 <= 0 || x0 >= sw || y0 >= sh {
				continue // outside → black
			}
			ix0, ix1 := int(math.Floor(x0+1e-6)), int(math.Ceil(x1-1e-6))
			iy0, iy1 := int(math.Floor(y0+1e-6)), int(math.Ceil(y1-1e-6))
			if ix1 <= ix0 {
				ix1 = ix0 + 1
			}
			if iy1 <= iy0 {
				iy1 = iy0 + 1
			}
			var sr, sg, sb, n int
			for y := iy0; y < iy1; y++ {
				if y < 0 || y >= b.Dy() {
					continue
				}
				for x := ix0; x < ix1; x++ {
					if x < 0 || x >= b.Dx() {
						continue
					}
					c := rgba[y*b.Dx()+x]
					sr += c[0]
					sg += c[1]
					sb += c[2]
					n++
				}
			}
			if n > 0 {
				out[ty*W+tx] = [3]int{sr / n, sg / n, sb / n}
			}
		}
	}
	return out
}

// ApplyAdjust applies brightness, contrast, saturation, hue and gamma.
func ApplyAdjust(px [][3]int, a Adjust) [][3]int {
	px = autoLevels(px, a.AutoLevels)
	a.AutoLevels = 0
	out := make([][3]int, len(px))
	if a == (Adjust{}) {
		copy(out, px)
		return out
	}
	// lookup table for gamma, brightness and contrast
	var lut [256]float64
	gamma := math.Pow(2, float64(a.Gamma)/100)
	C := float64(a.Contrast) * 2.55
	cf := (259 * (C + 255)) / (255 * (259 - C))
	for i := range lut {
		v := math.Pow(float64(i)/255, 1/gamma) * 255
		v += float64(a.Brightness) * 1.28
		v = cf*(v-128) + 128
		lut[i] = v
	}
	sat := 1 + float64(a.Saturation)/100
	if sat < 0 {
		sat = 0
	}
	// hue rotation around the grey axis
	h := float64(a.Hue) * math.Pi / 180
	cosA, sinA := math.Cos(h), math.Sin(h)
	m := [3][3]float64{
		{0.213 + cosA*0.787 - sinA*0.213, 0.715 - cosA*0.715 - sinA*0.715, 0.072 - cosA*0.072 + sinA*0.928},
		{0.213 - cosA*0.213 + sinA*0.143, 0.715 + cosA*0.285 + sinA*0.140, 0.072 - cosA*0.072 - sinA*0.283},
		{0.213 - cosA*0.213 - sinA*0.787, 0.715 - cosA*0.715 + sinA*0.715, 0.072 + cosA*0.928 + sinA*0.072},
	}
	for i, c := range px {
		r, g, b := lut[clamp(c[0])], lut[clamp(c[1])], lut[clamp(c[2])]
		if a.Hue != 0 {
			r, g, b = m[0][0]*r+m[0][1]*g+m[0][2]*b, m[1][0]*r+m[1][1]*g+m[1][2]*b, m[2][0]*r+m[2][1]*g+m[2][2]*b
		}
		if sat != 1 {
			y := 0.299*r + 0.587*g + 0.114*b
			r, g, b = y+(r-y)*sat, y+(g-y)*sat, y+(b-y)*sat
		}
		out[i] = [3]int{clamp(int(math.Round(r))), clamp(int(math.Round(g))), clamp(int(math.Round(b)))}
	}
	return out
}

// --- ordered dithering matrices (values 0..n-1) -------------------------------------

var all16 = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func contains(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// ResampleScreen maps an image onto the 320×200 screen (RGB, box filter).
// A 160×200 image is treated as multicolor pixels and doubled horizontally.
func ResampleScreen(src image.Image, fit FitMode) [][3]int {
	b := src.Bounds()
	if b.Dx() == 160 && b.Dy() == 200 {
		fat := ResamplePairs(src, fit, PairAverage)
		out := make([][3]int, 320*200)
		for y := 0; y < 200; y++ {
			for x := 0; x < 320; x++ {
				out[y*320+x] = fat[y*W+x/2]
			}
		}
		return out
	}
	// 320×200 = treat each screen pixel as two "fat" halves of a 640-wide image
	sw, sh := float64(b.Dx()), float64(b.Dy())
	dx, dy, dw, dh := 0.0, 0.0, 320.0, 200.0
	if fit != FitStretch {
		sa := sw / sh
		if (fit == FitContain) == (sa > 1.6) {
			dw, dh = 320, 320/sa
		} else {
			dh, dw = 200, 200*sa
		}
		dx, dy = (320-dw)/2, (200-dh)/2
	}
	src2 := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(src2, src2.Bounds(), src, b.Min, draw.Src)
	out := make([][3]int, 320*200)
	for ty := 0; ty < 200; ty++ {
		y0 := (float64(ty) - dy) / dh * sh
		y1 := (float64(ty+1) - dy) / dh * sh
		for tx := 0; tx < 320; tx++ {
			x0 := (float64(tx) - dx) / dw * sw
			x1 := (float64(tx+1) - dx) / dw * sw
			if x1 <= 0 || y1 <= 0 || x0 >= sw || y0 >= sh {
				continue
			}
			ix0, ix1 := int(math.Floor(x0+1e-6)), int(math.Ceil(x1-1e-6))
			iy0, iy1 := int(math.Floor(y0+1e-6)), int(math.Ceil(y1-1e-6))
			if ix1 <= ix0 {
				ix1 = ix0 + 1
			}
			if iy1 <= iy0 {
				iy1 = iy0 + 1
			}
			var sr, sg, sb, n int
			for y := max(iy0, 0); y < min(iy1, b.Dy()); y++ {
				row := src2.Pix[y*src2.Stride:]
				for x := max(ix0, 0); x < min(ix1, b.Dx()); x++ {
					sr += int(row[x*4])
					sg += int(row[x*4+1])
					sb += int(row[x*4+2])
					n++
				}
			}
			if n > 0 {
				out[ty*320+tx] = [3]int{sr / n, sg / n, sb / n}
			}
		}
	}
	return out
}
