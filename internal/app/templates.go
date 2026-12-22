package app

import (
	"math/rand"

	"c64topdowngm/internal/game"
)

// --- templates for a new game: ready figures, sounds and a first room -------------------------------

const (
	tplEmpty = iota
	tplAdventure
	tplAction
	tplMaze
	tplCount
)

var tplNames = [tplCount]string{"Empty", "Adventure", "Action", "Labyrinth"}
var tplTips = [tplCount]string{
	"An empty map, no figures – everything from the beginning",
	"Like Zelda: a village room, figures that walk and chase, a story figure, a key and a locked door",
	"Like Gauntlet: many enemies that shoot in patterns, a boss, extra energy",
	"Walls and gates: no shooting, patrolling guards, switches, keys and save points",
}

// gameApplyTemplate fills the new game e.p with the characters and figures of the tutorial
// (in the mode of the game) and a first room in the style of the template.
func (a *App) gameApplyTemplate(t int) {
	if t == tplEmpty {
		return
	}
	e := a.ge
	p := e.p
	old := tutMode
	tutMode = p.Map.Multi
	defer func() { tutMode = old }()
	d := tutLoad()
	mp := tutMap()
	fw, fh := game.FieldSize(p.HUD.Pos)
	w, h := p.Map.W, p.Map.H
	// the characters of the tutorial; room 0 from its village, the other rooms grass with walls
	p.Map.Chars, p.Map.Colors = mp.Chars, mp.Colors
	p.Map.MC1, p.Map.MC2, p.Map.Empty = mp.MC1, mp.MC2, uint16(d.FloorChar)
	p.BG, p.Border = mp.BG, mp.Border
	for i := range p.Map.Map {
		p.Map.Map[i] = uint16(d.FloorChar)
	}
	walls, deaths := map[[2]int]bool{}, map[[2]int]bool{}
	for _, c := range tutCellSet(d.Walls) {
		walls[c] = true
	}
	for _, c := range tutCellSet(d.Deaths) {
		deaths[c] = true
	}
	tree := mp.At(0, 0) // the forest edge of the tutorial (a wall)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < mp.W && y < mp.H {
				p.Map.Set(x, y, mp.At(x, y))
				switch {
				case walls[[2]int{x, y}]:
					p.SetAction(game.Action{X: x, Y: y, Kind: game.ActWall})
				case deaths[[2]int{x, y}]:
					p.SetAction(game.Action{X: x, Y: y, Kind: game.ActDeath})
				}
			}
		}
	}
	// the outer edge of the map: trees
	for x := 0; x < w; x++ {
		for _, y := range []int{0, h - 1} {
			p.Map.Set(x, y, tree)
			p.SetAction(game.Action{X: x, Y: y, Kind: game.ActWall})
		}
	}
	for y := 0; y < h; y++ {
		for _, x := range []int{0, w - 1} {
			p.Map.Set(x, y, tree)
			p.SetAction(game.Action{X: x, Y: y, Kind: game.ActWall})
		}
	}
	// figures and sounds
	p.Sprites = tutSprites()
	if d.SprMulti {
		p.SprMC1, p.SprMC2 = d.SprMC1&15, d.SprMC2&15
	}
	a.tutFigures()
	p = e.p
	for i := range p.Shot.Frames {
		p.Shot.Frames[i] = d.Shot + i%2
		p.EShot.Frames[i] = d.EnemyShot + i%2
	}
	r := rand.New(rand.NewSource(int64(t)))
	ws := game.RandomSound(game.GenWalk, r)
	ws.Name = p.GenName(T(game.GenKindNames[game.GenWalk]))
	p.Sounds[game.SndWalk] = p.AddSound(ws)
	title := "MY " + map[int]string{tplAdventure: "ADVENTURE", tplAction: "ACTION GAME", tplMaze: "LABYRINTH"}[t]
	p.Title = title
	if p.HUD.Pos == game.HUDBottom || p.HUD.Pos == game.HUDTop {
		p.HUD.Chars, p.HUD.Colors, p.HUD.Fields = tutHUD()
		put := func(x, y int, s string, c byte) {
			for i, r := range s {
				code := byte(r)
				if code >= 64 && code < 96 {
					code -= 64
				}
				p.HUD.Chars[y*40+x+i], p.HUD.Colors[y*40+x+i] = code, c
			}
		}
		put(2, 3, "                                    ", 13)
		put((40-len(title))/2, 3, title, 13)
		if t != tplAction {
			put(31, 2, "KEYS", 7)
			p.HUD.Fields = append(p.HUD.Fields, game.HUDField{Kind: game.FieldKeys, X: 36, Y: 2})
		}
	}
	p.EnergyChar, p.LifeChar, p.DoorChar = byte(d.Empty), byte(d.Empty), byte(d.DoorChar)
	p.EnergyColor, p.LifeColor, p.DoorColor = mp.Colors[d.Empty]&15, mp.Colors[d.Empty]&15, mp.Colors[d.DoorChar]&15
	// the first room: start, enemies and things of the template
	cx, cy := min(fw, w)/2, min(fh, h)/2
	free := func(x, y int) bool { return p.ActionAt(x, y) == nil && !walls[[2]int{x, y}] }
	// own characters for keys, locks, switches and save points (free places of the tutorial set)
	glyph := func(n int, rows [8]byte, col byte) uint16 {
		if n < len(p.Map.Chars) {
			p.Map.Chars[n] = rows
			p.Map.Colors[n] = col & 7
		}
		return uint16(n)
	}
	keyRows := [8]byte{0x30, 0x48, 0x48, 0x30, 0x10, 0x18, 0x10, 0x18}
	lockRows := [8]byte{0x7e, 0x42, 0x5a, 0x5a, 0x42, 0x66, 0x42, 0x7e}
	charOf := func(ac game.Action) (uint16, bool) {
		switch ac.Kind {
		case game.ActKey:
			return glyph(200+ac.N, keyRows, game.KeyColors[clampI(ac.N, 1, 3)]), true
		case game.ActLock:
			return glyph(204+ac.N, lockRows, game.KeyColors[clampI(ac.N, 1, 3)]), true
		case game.ActSwitch:
			return glyph(208, [8]byte{0x00, 0x06, 0x0c, 0x18, 0x30, 0x7e, 0x7e, 0x00}, 7), true
		case game.ActGoal:
			return glyph(210, [8]byte{0x18, 0x3c, 0x7e, 0xdb, 0x18, 0x18, 0x18, 0x18}, 5), true
		case game.ActCheck:
			return glyph(209, [8]byte{0x40, 0x7c, 0x7e, 0x7c, 0x40, 0x40, 0x40, 0xe0}, 1), true
		}
		return 0, false
	}
	place := func(x, y int, ac game.Action) {
		for r := 0; r < 8; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					xx, yy := x+dx, y+dy
					if xx > 1 && yy > 1 && xx < w-2 && yy < h-2 && free(xx, yy) && free(xx+1, yy) && free(xx, yy+1) {
						ac.X, ac.Y = xx, yy
						p.SetAction(ac)
						if c, ok := charOf(ac); ok {
							p.Map.Set(xx, yy, c)
						}
						return
					}
				}
			}
		}
	}
	place(tutStart1[0], tutStart1[1], game.Action{Kind: game.ActStart, N: 1})
	switch t {
	case tplAdventure:
		p.Story = make([]string, 100)
		p.Story[0] = "WELCOME, TRAVELLER! THE RED KEY OPENS THE OLD DOOR BY THE TREES.\n?WILL YOU HELP US"
		place(cx, cy-3, game.Action{Kind: game.ActEnemy, Enemy: 4, AI: game.AIStory, N: 1})
		place(cx+8, cy+3, game.Action{Kind: game.ActEnemy, Enemy: 0, AI: game.AIRandom})
		place(cx-8, cy+4, game.Action{Kind: game.ActEnemy, Enemy: 1, AI: game.AIChase, Speed: 2})
		place(cx+12, cy-4, game.Action{Kind: game.ActKey, N: 1})
		place(cx+14, cy+6, game.Action{Kind: game.ActLock, N: 1})
		place(cx+16, cy+6, game.Action{Kind: game.ActCheck})
		place(cx+17, cy+3, game.Action{Kind: game.ActGoal, N: 1})
		place(cx-12, cy, game.Action{Kind: game.ActEnergy})
	case tplAction:
		p.Enemies[2].Shoots, p.Enemies[2].Shots = true, game.ShotSpread
		p.Enemies[3].Shoots, p.Enemies[3].Shots, p.Enemies[3].Boss, p.Enemies[3].Hits = true, game.ShotCross, true, 8
		p.Highscores = true
		for i, ac := range []game.Action{
			{Kind: game.ActEnemy, Enemy: 0, AI: game.AIChase}, {Kind: game.ActEnemy, Enemy: 1, AI: game.AIChase, Speed: 6},
			{Kind: game.ActEnemy, Enemy: 2, AI: game.AIWait}, {Kind: game.ActEnemy, Enemy: 3, AI: game.AIPatrolH},
		} {
			place(cx-10+i*7, cy-4+(i%2)*8, ac)
		}
		place(cx, cy+6, game.Action{Kind: game.ActEnergy})
		place(cx+4, cy+6, game.Action{Kind: game.ActLife})
		place(cx+16, cy-6, game.Action{Kind: game.ActGoal, N: 1})
	case tplMaze:
		p.Shot = game.Shot{Frames: [4]int{-1, -1, -1, -1}, Speed: 1}
		place(cx-6, cy-5, game.Action{Kind: game.ActEnemy, Enemy: 0, AI: game.AIPatrolH, Speed: 3})
		place(cx+6, cy+2, game.Action{Kind: game.ActEnemy, Enemy: 1, AI: game.AIPatrolV, Speed: 3})
		place(cx-10, cy+5, game.Action{Kind: game.ActSwitch, N: 1})
		place(cx+10, cy-2, game.Action{Kind: game.ActCheck})
		place(cx+2, cy+6, game.Action{Kind: game.ActKey, N: 2})
		place(cx+12, cy+6, game.Action{Kind: game.ActLock, N: 2})
		if fw < w {
			place(fw+fw/2, fh/2, game.Action{Kind: game.ActGoal, N: 1})
			for y := 1; y < min(fh, h)-1; y++ { // the way to the next room: a gate
				p.SetAction(game.Action{X: fw - 1, Y: y, Kind: game.ActGate, N: 1})
				p.Map.Set(fw-1, y, tree)
			}
		}
	}
	e.undo, e.redo, e.dirty = nil, nil, false
	e.gen++
}
