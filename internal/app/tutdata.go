package app

import (
	"bytes"
	"embed"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/png"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/charmap"
	"c64topdowngm/internal/game"
)

// --- The data of the tutorial game "PIXEL QUEST" ---------------------------------------------------
//
// tutdata/ is made by tools/maketutorial.py from the artwork in tools/tutorial_art.py (drawn for
// this program): 16 × 16 tiles as C64 characters (the map of 6 rooms), the figures as sprites,
// and three pictures put together from them.

//go:embed tutdata/tutorial.json tutdata/title.png tutdata/gameover.png tutdata/won.png
//go:embed tutdata/tutorial_mc.json tutdata/title_mc.png tutdata/gameover_mc.png tutdata/won_mc.png
var tutFiles embed.FS

// tutMode: the tutorial of a multicolour game (other characters, sprites and pictures, the same
// map layout and character numbers, so every step works in both).
var tutMode bool

func tutSuffix() string {
	if tutMode {
		return "_mc"
	}
	return ""
}

type tutData struct {
	W, H        int
	BG, Border  byte
	Empty       int
	Chars       []string
	Colors      []byte
	Map         []int
	Walls       []string
	Deaths      []string
	FloorChar   int      `json:"floorChar"`
	DoorChar    int      `json:"doorChar"`
	EnergyCells [][2]int `json:"energyCells"`
	LifeCells   [][2]int `json:"lifeCells"`
	Sprites     []struct {
		Data  string
		Color byte
	}
	Figures []struct {
		Name  string
		First int
	}
	Shot      int
	EnemyShot int  `json:"enemyShot"`
	Multi     bool `json:"multi"`
	MC1       byte `json:"mc1"`
	MC2       byte `json:"mc2"`
	SprMulti  bool `json:"sprMulti"`
	SprMC1    byte `json:"sprMC1"`
	SprMC2    byte `json:"sprMC2"`
}

var tutCache = map[bool]*tutData{}

func tutLoad() *tutData {
	if d := tutCache[tutMode]; d != nil {
		return d
	}
	b, err := tutFiles.ReadFile("tutdata/tutorial" + tutSuffix() + ".json")
	if err != nil {
		panic(err)
	}
	d := &tutData{}
	if err := json.Unmarshal(b, d); err != nil {
		panic(err)
	}
	// the first 64 characters are the font: the graphics come behind it
	font := make([]string, charmap.FontChars)
	cols := make([]byte, charmap.FontChars)
	for c := range font {
		font[c], cols[c] = hex.EncodeToString(romChar(c)), 1
	}
	d.Chars, d.Colors = append(font, d.Chars...), append(cols, d.Colors...)
	for i := range d.Map {
		d.Map[i] += charmap.FontChars
	}
	d.Empty += charmap.FontChars
	d.FloorChar += charmap.FontChars
	d.DoorChar += charmap.FontChars
	tutCache[tutMode] = d
	return d
}

// tutMap: the map of the six rooms.
func tutMap() *charmap.Project {
	d := tutLoad()
	p := charmap.New(d.W, d.H, 1, 1)
	p.BG, p.Border = d.BG, d.Border
	p.Multi, p.MC1, p.MC2 = d.Multi, d.MC1, d.MC2
	if !d.Multi {
		p.MC1, p.MC2 = 11, 12
	}
	p.SetCount(max(256, len(d.Chars)))
	for i, h := range d.Chars {
		b, _ := hex.DecodeString(h)
		copy(p.Chars[i][:], b)
		p.Colors[i] = d.Colors[i]
	}
	for i := len(d.Chars); i < len(p.Colors); i++ {
		p.Colors[i] = 1
	}
	for i, c := range d.Map {
		p.Map[i] = uint16(c)
	}
	p.Empty = uint16(d.Empty)
	return p
}

// tutSprites: the sprites of the tutorial (hires, white on black like the originals).
func tutSprites() []c64.Sprite {
	d := tutLoad()
	var out []c64.Sprite
	for _, s := range d.Sprites {
		var sp c64.Sprite
		b, _ := hex.DecodeString(s.Data)
		copy(sp.Data[:], b)
		sp.Color = s.Color & 15
		sp.Multi = d.SprMulti
		out = append(out, sp)
	}
	return out
}

// tutPicture: one of the three pictures (title, gameover, won).
func tutPicture(name string) *game.Picture {
	b, err := tutFiles.ReadFile("tutdata/" + name + tutSuffix() + ".png")
	if err != nil {
		return nil
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	pm, ok := img.(*image.Paletted)
	if !ok {
		return nil
	}
	px := make([]int, 320*200)
	for i := range px {
		px[i] = int(pm.Pix[i]) & 15
	}
	pic := game.PictureFromPixels(px, tutMode, 0)
	pic.Border = 0
	return pic
}

// tutCellSet: "x,y" strings → cells.
func tutCellSet(list []string) [][2]int {
	var out [][2]int
	for _, s := range list {
		var x, y int
		for i, part := range bytes.Split([]byte(s), []byte(",")) {
			v := 0
			for _, c := range part {
				v = v*10 + int(c-'0')
			}
			if i == 0 {
				x = v
			} else {
				y = v
			}
		}
		out = append(out, [2]int{x, y})
	}
	return out
}
