package game

import (
	"errors"
	"path/filepath"
	"strings"

	"c64dpainter/internal/c64"
)

// LoadSprites reads sprites: C64 DPainter (.c64sprites), SpritePad (.spd / .spr) or raw data
// (.bin, .raw, .prg: 64 bytes per sprite, the 64th with the multicolour flag and the colour).
// It returns the sprites and the two common multicolours.
func LoadSprites(name string, data []byte) ([]c64.Sprite, byte, byte, error) {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".c64sprites" || (len(data) > 0 && data[0] == '{') {
		b, err := c64.LoadSpriteBank(data)
		if err != nil {
			return nil, 0, 0, err
		}
		return b.Sprites, b.MC1, b.MC2, nil
	}
	mc1, mc2 := byte(11), byte(12)
	body := data
	switch {
	case len(data) >= 9 && string(data[:3]) == "SPD":
		n := int(data[4]) + 1
		mc1, mc2 = data[7]&15, data[8]&15
		body = data[9:]
		if len(body) > n*64 {
			body = body[:n*64]
		}
	case ext == ".spd" || ext == ".spr":
		if len(data) < 3+64 {
			return nil, 0, 0, errors.New("not a SpritePad file")
		}
		mc1, mc2 = data[1]&15, data[2]&15
		body = data[3:]
	case ext == ".prg":
		if len(data) < 2+63 {
			return nil, 0, 0, errors.New("too short for a sprite")
		}
		body = data[2:]
	}
	var out []c64.Sprite
	for i := 0; i+63 <= len(body); i += 64 {
		var s c64.Sprite
		copy(s.Data[:], body[i:i+63])
		info := byte(0x81)
		if i+63 < len(body) {
			info = body[i+63]
		}
		s.Multi = info&0x80 != 0
		s.Color = info & 15
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, 0, 0, errors.New("no sprites found")
	}
	return out, mc1, mc2, nil
}
