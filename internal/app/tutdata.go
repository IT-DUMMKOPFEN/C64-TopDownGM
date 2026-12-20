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
var tutFiles embed.FS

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
	EnemyShot int `json:"enemyShot"`
}

var tutCache *tutData

func tutLoad() *tutData {
	if tutCache != nil {
		return tutCache
	}
	b, err := tutFiles.ReadFile("tutdata/tutorial.json")
	if err != nil {
		panic(err)
	}
	d := &tutData{}
	if err := json.Unmarshal(b, d); err != nil {
		panic(err)
	}
	tutCache = d
	return d
}

// tutMap: the map of the six rooms.
func tutMap() *charmap.Project {
	d := tutLoad()
	p := charmap.New(d.W, d.H, 1, 1)
	p.BG, p.Border = d.BG, d.Border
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
		out = append(out, sp)
	}
	return out
}

// tutPicture: one of the three pictures (title, gameover, won).
func tutPicture(name string) *game.Picture {
	b, err := tutFiles.ReadFile("tutdata/" + name + ".png")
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
	pic := game.PictureFromPixels(px, false, 0)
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
