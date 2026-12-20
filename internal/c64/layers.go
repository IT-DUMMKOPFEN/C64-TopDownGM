package c64

// Layer pixel values.
const (
	LayerClear uint8 = 0  // transparent
	LayerBG    uint8 = 17 // the background color ($D021), follows its changes
)

// layerColor decodes a layer pixel value.
func (p *Picture) layerColor(v uint8) (c uint8, opaque bool) {
	switch {
	case v == LayerClear:
		return 0, false
	case v == LayerBG:
		return p.BG, true
	}
	return v - 1, true
}

// --- layer list operations ----------------------------------------------
