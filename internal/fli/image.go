package fli

// Picture size of all modes.
const W, H = 320, 200

// Adjust: "Prepare" – brightness -100..100, contrast -100..100, gamma % (100 neutral), saturation % (100 neutral).
type Adjust struct {
	Brightness, Contrast, Gamma, Saturation int
}

// Source: any picture as 0xRRGGBB pixels (transparent parts become white, like FlipperJ).
type Source struct {
	W, H int
	Px   []uint32
}

func (s *Source) at(x, y int) uint32 {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= s.W {
		x = s.W - 1
	}
	if y >= s.H {
		y = s.H - 1
	}
	return s.Px[y*s.W+x]
}
