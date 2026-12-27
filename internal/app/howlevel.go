package app

import "c64topdowngm/internal/game"

// --- The example of the short guides ------------------------------------------------------------------

// Characters of the example: single ones without a picture in the tutorial set, and the first
// characters of some tiles.
const (
	howKey    = 201
	howSwitch = 208
	howFlag   = 209
	howGrass  = 64 + 3  // 2 × 2
	howPath   = 64 + 11 // 2 × 2
	howTree   = 64 + 23 // 2 × 2
	howWater  = 64 + 35 // two pictures
	howBrick  = 64 + 43
	howWood   = 64 + 58
)

var (
	howDoor  = cellsOf(24, 8, 25, 11)
	howChest = cellsOf(12, 13, 13, 14)
	howSign  = cellsOf(14, 8, 15, 9)
	howPort  = cellsOf(32, 8, 33, 9)
	howPool  = cellsOf(14, 14, 19, 17)
)

// howLevel: two rooms of grass with trees around them and the pictures of the objects asked for,
// without their actions; the trees and walls are walls already.
//
//	door chest key switch diamond heart sign flag portal pool path nowalls
func howLevel(de bool, objects ...string) *game.Project {
	old := tutMode
	tutMode = true
	defer func() { tutMode = old }()
	d, mp := tutLoad(), tutMap()
	p := game.NewGame(true, game.HUDBottom, 2, 1)
	m := p.Map
	m.Chars, m.Colors = mp.Chars, mp.Colors
	m.MC1, m.MC2, m.Empty = mp.MC1, mp.MC2, howGrass
	p.BG, p.Border = mp.BG, mp.Border
	p.Sprites = tutSprites()
	p.SprMC1, p.SprMC2 = d.SprMC1&15, d.SprMC2&15
	tutFiguresOf(p)
	for i := range p.Shot.Frames {
		p.Shot.Frames[i] = d.Shot + i%2
		p.EShot.Frames[i] = d.EnemyShot + i%2
	}
	p.HUD.Chars, p.HUD.Colors, p.HUD.Fields = tutHUD()
	for x := 1; x < 39; x++ {
		p.HUD.Chars[3*40+x] = 32
	}
	p.Title = de2(de, "MY C64 GAME", "MEIN C64 SPIEL")
	has := map[string]bool{}
	for _, o := range objects {
		has[o] = true
	}
	tile := func(x, y, sx, sy int) { // the tile (2 × 2) at sx, sy of the tutorial
		for i := 0; i < 4; i++ {
			m.Set(x+i%2, y+i/2, mp.At(sx+i%2, sy+i/2))
		}
	}
	wall := func(x, y int) {
		if !has["nowalls"] {
			for i := 0; i < 4; i++ {
				p.SetAction(game.Action{X: x + i%2, Y: y + i/2, Kind: game.ActWall})
			}
		}
	}
	for y := 0; y < m.H; y += 2 {
		for x := 0; x < m.W; x += 2 {
			switch {
			case y == 0 || y == m.H-2 || x == 0 || x == m.W-2 || x == 40 && (y < 6 || y > 12):
				tile(x, y, 0, 0)
				wall(x, y)
			case has["door"] && x == 24 && (y < 8 || y > 10):
				tile(x, y, 80, 20)
				wall(x, y)
			case has["door"] && x == 24:
				tile(x, y, 80, 28)
			case has["path"] && (y == 8 || y == 10):
				tile(x, y, 22, 8)
			case has["pool"] && x >= 14 && x < 20 && y >= 14 && y < 18:
				tile(x, y, 88, 6)
			default:
				tile(x, y, 2, 2)
			}
		}
	}
	tile(30, 4, 6, 2) // some flowers
	tile(8, 14, 6, 2)
	tile(56, 14, 6, 2)
	own := func(n int, rows [8]byte, col byte) { m.Chars[n], m.Colors[n] = rows, col&7 }
	own(howKey, [8]byte{0x30, 0x48, 0x48, 0x30, 0x10, 0x18, 0x10, 0x18}, game.KeyColors[1])
	own(howSwitch, [8]byte{0x00, 0x06, 0x0c, 0x18, 0x30, 0x7e, 0x7e, 0x00}, 7)
	own(howFlag, [8]byte{0x40, 0x7c, 0x7e, 0x7c, 0x40, 0x40, 0x40, 0xe0}, 1)
	if has["chest"] {
		tile(12, 13, 20, 24)
	}
	if has["sign"] {
		tile(14, 8, 62, 14)
	}
	if has["portal"] {
		tile(32, 8, 44, 24)
	}
	for o, c := range map[string][3]int{"key": {12, 9, howKey}, "switch": {13, 9, howSwitch}, "flag": {22, 9, howFlag},
		"diamond": {12, 9, int(mp.At(d.EnergyCells[0][0], d.EnergyCells[0][1]))}, "heart": {17, 9, int(mp.At(d.LifeCells[0][0], d.LifeCells[0][1]))}} {
		if has[o] {
			m.Set(c[0], c[1], uint16(c[2]))
		}
	}
	p.EnergyChar, p.LifeChar, p.DoorChar = howGrass, howGrass, howGrass
	g := m.Colors[howGrass] & 15
	p.EnergyColor, p.LifeColor, p.DoorColor = g, g, g
	p.SetAction(game.Action{X: 6, Y: 9, Kind: game.ActStart, N: 1})
	return p
}
