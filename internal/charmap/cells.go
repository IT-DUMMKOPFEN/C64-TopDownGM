package charmap

// NoColor: a map cell or a block cell without a colour of its own shows the colour of its character.
const NoColor = 255

// CellColor: the own colour of a map cell (NoColor: none).
func (p *Project) CellColor(x, y int) byte {
	if len(p.CellColors) != p.W*p.H || x < 0 || y < 0 || x >= p.W || y >= p.H {
		return NoColor
	}
	return p.CellColors[y*p.W+x]
}

// SetCellColor gives a map cell its own colour (NoColor: that of the character again).
func (p *Project) SetCellColor(x, y int, v byte) {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return
	}
	if len(p.CellColors) != p.W*p.H {
		if v == NoColor {
			return
		}
		p.CellColors = make([]byte, p.W*p.H)
		for i := range p.CellColors {
			p.CellColors[i] = NoColor
		}
	}
	p.CellColors[y*p.W+x] = v
}

// SetWith changes a map cell and its colour.
func (p *Project) SetWith(x, y int, c uint16, color byte) {
	p.Set(x, y, c)
	p.SetCellColor(x, y, color)
}

// ColorOf: the colour character c shows with the own colour own (NoColor: its own one). In a
// multicolour map a character stays hires or multicolour: own colours are 0..7 there.
func (p *Project) ColorOf(c uint16, own byte) byte {
	var col byte
	if int(c) < len(p.Colors) {
		col = p.Colors[c] & 15
	}
	switch {
	case own == NoColor:
		return col
	case p.Multi:
		return own&7 | col&8
	}
	return own & 15
}

// ColorAt: the colour a map cell shows.
func (p *Project) ColorAt(x, y int) byte { return p.ColorOf(p.At(x, y), p.CellColor(x, y)) }

// TilePhases: the most pictures of a block.
const TilePhases = 8

// TilePhase: one picture of a block.
type TilePhase struct {
	Cells  []uint16 `json:"cells"`
	Colors []byte   `json:"colors,omitempty"` // own colours (NoColor: that of the character)
	Time   int      `json:"time"`             // so many frames (1/50 s) it shows
}

// TileInfo: what a block has besides the characters of its first picture (Project.Tiles).
type TileInfo struct {
	Colors []byte      `json:"colors,omitempty"` // own colours of the first picture
	Time   int         `json:"time,omitempty"`   // frames the first picture shows
	More   []TilePhase `json:"more,omitempty"`   // pictures 2 … 8
	// Door: the first picture is closed (solid), the last one open; the ones between are its movement
	Door bool `json:"door,omitempty"`
}

func (t TileInfo) clone() TileInfo {
	t.Colors = append([]byte(nil), t.Colors...)
	more := t.More
	t.More = nil
	for _, m := range more {
		m.Cells, m.Colors = append([]uint16(nil), m.Cells...), append([]byte(nil), m.Colors...)
		t.More = append(t.More, m)
	}
	return t
}

// Info: the further data of block k (never nil for a block that exists).
func (p *Project) Info(k int) *TileInfo {
	if k < 0 || k >= len(p.Tiles) {
		return &TileInfo{}
	}
	for len(p.TileInfos) < len(p.Tiles) {
		p.TileInfos = append(p.TileInfos, TileInfo{})
	}
	return &p.TileInfos[k]
}

// Phases: the number of pictures of block k.
func (p *Project) Phases(k int) int {
	if k >= len(p.TileInfos) {
		return 1
	}
	return 1 + len(p.TileInfos[k].More)
}

// Phase: picture n (0 …) of block k. Colors has an entry for every cell.
func (p *Project) Phase(k, n int) TilePhase {
	size := p.TileW * p.TileH
	var ph TilePhase
	in := p.Info(k)
	if n <= 0 || n > len(in.More) {
		ph = TilePhase{Colors: in.Colors, Time: in.Time}
		if k >= 0 && k < len(p.Tiles) {
			ph.Cells = p.Tiles[k]
		}
	} else {
		ph = in.More[n-1]
	}
	if len(ph.Cells) != size {
		c := make([]uint16, size)
		for i := range c {
			c[i] = p.Empty
			if i < len(ph.Cells) {
				c[i] = ph.Cells[i]
			}
		}
		ph.Cells = c
	}
	if len(ph.Colors) != size {
		ph.Colors = blankColors(size)
	}
	if ph.Time <= 0 {
		ph.Time = 8
	}
	return ph
}

func blankColors(n int) []byte {
	c := make([]byte, n)
	for i := range c {
		c[i] = NoColor
	}
	return c
}

// SetPhaseCell changes cell i of picture n of block k.
func (p *Project) SetPhaseCell(k, n, i int, c uint16, color byte) {
	if k < 0 || k >= len(p.Tiles) || i < 0 || i >= p.TileW*p.TileH {
		return
	}
	ph := p.Phase(k, n) // (complete slices)
	ph.Cells[i], ph.Colors[i] = c, color
	in := p.Info(k)
	if n <= 0 || n > len(in.More) {
		p.Tiles[k], in.Colors = ph.Cells, ph.Colors
	} else {
		in.More[n-1] = ph
	}
}

// SetPhaseTime: picture n of block k shows t frames.
func (p *Project) SetPhaseTime(k, n, t int) {
	in := p.Info(k)
	t = clamp(t, 1, 1000)
	if n <= 0 || n > len(in.More) {
		in.Time = t
	} else {
		in.More[n-1].Time = t
	}
}

// SetPhases gives block k n pictures (1 … TilePhases); new ones start as copies of the last.
func (p *Project) SetPhases(k, n int) {
	if k < 0 || k >= len(p.Tiles) {
		return
	}
	in := p.Info(k)
	n = clamp(n, 1, TilePhases)
	for len(in.More) < n-1 {
		last := p.Phase(k, len(in.More))
		in.More = append(in.More, TilePhase{Cells: append([]uint16(nil), last.Cells...), Colors: append([]byte(nil), last.Colors...), Time: last.Time})
	}
	in.More = in.More[:n-1]
	if in.Time == 0 {
		in.Time = 8
	}
}

// PhaseAt: the picture block k shows at frame t: a loop; a door goes open and back.
func (p *Project) PhaseAt(k, t int) int {
	n := p.Phases(k)
	if n < 2 {
		return 0
	}
	var order []int
	for i := 0; i < n; i++ {
		order = append(order, i)
	}
	if p.Info(k).Door {
		for i := n - 2; i > 0; i-- {
			order = append(order, i)
		}
	}
	sum := 0
	for _, i := range order {
		sum += p.Phase(k, i).Time
	}
	t %= sum
	for _, i := range order {
		if t -= p.Phase(k, i).Time; t < 0 {
			return i
		}
	}
	return 0
}

// Placed: a block with several pictures that stands on the map.
type Placed struct{ Tile, X, Y int }

// Alive: block k changes its picture in the game.
func (p *Project) Alive(k int) bool { return p.Phases(k) > 1 }

// PlacedTiles finds the blocks with several pictures on the map: wherever their first picture is.
func (p *Project) PlacedTiles() []Placed {
	var out []Placed
	var taken []bool
	for k := range p.Tiles {
		if !p.Alive(k) {
			continue
		}
		cells := p.Phase(k, 0).Cells
		blank := true
		for _, c := range cells {
			blank = blank && c == p.Empty
		}
		if blank {
			continue
		}
		if taken == nil {
			taken = make([]bool, p.W*p.H)
		}
		for y := 0; y+p.TileH <= p.H; y++ {
		next:
			for x := 0; x+p.TileW <= p.W; x++ {
				for i, c := range cells {
					if j := (y+i/p.TileW)*p.W + x + i%p.TileW; taken[j] || p.Map[j] != c {
						continue next
					}
				}
				for i := range cells {
					taken[(y+i/p.TileW)*p.W+x+i%p.TileW] = true
				}
				out = append(out, Placed{k, x, y})
			}
		}
	}
	return out
}

// CopyTile adds a copy of block k with everything it has and returns its number.
func (p *Project) CopyTile(k int) int {
	n := p.AddTile(append([]uint16(nil), p.Tiles[k]...))
	in := p.Info(k).clone()
	*p.Info(n) = in
	p.SetTileInfo(n, p.TileName(k), p.TileFlag(k))
	return n
}
