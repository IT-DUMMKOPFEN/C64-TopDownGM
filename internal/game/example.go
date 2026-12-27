package game

// Example: a small ready game to try the editor: four sections, walls, water, a door that opens
// after talking to a figure, pickups, enemies with all behaviours and a goal.
func Example() *Project {
	p := New()
	p.Title = "THE LOST KEY"
	p.Border, p.BG = 0, 0
	m := p.Map
	m.BG = 0
	glyphs := map[int][8]byte{
		1: {0xff, 0x88, 0x88, 0xff, 0x22, 0x22, 0xff, 0x00}, // brick
		2: {0x00, 0x08, 0x00, 0x40, 0x00, 0x02, 0x20, 0x00}, // grass
		3: {0x00, 0x66, 0x99, 0x00, 0x66, 0x99, 0x00, 0x00}, // water
		4: {0xff, 0x81, 0xbd, 0xa5, 0xa5, 0xbd, 0x81, 0xff}, // door
		5: {0x00, 0x6c, 0xfe, 0xfe, 0x7c, 0x38, 0x10, 0x00}, // heart
		6: {0x0c, 0x18, 0x30, 0x7e, 0x0c, 0x18, 0x30, 0x00}, // bolt
		7: {0x18, 0x3c, 0x7e, 0xff, 0x7e, 0x18, 0x18, 0x3c}, // tree
		8: {0x3c, 0x42, 0x99, 0xa5, 0xa5, 0x99, 0x42, 0x3c}, // goal
	}
	cols := map[int]byte{1: 8, 2: 5, 3: 14, 4: 9, 5: 2, 6: 7, 7: 5, 8: 7}
	for c, g := range glyphs {
		m.Chars[c] = g
		m.Colors[c] = cols[c]
	}
	m.Empty = 2
	for i := range m.Map {
		m.Map[i] = 2
	}
	wall := func(x, y int) {
		m.Set(x, y, 1)
		p.SetAction(Action{X: x, Y: y, Kind: ActWall})
	}
	for x := 0; x < 80; x++ {
		wall(x, 0)
		wall(x, 39)
	}
	for y := 0; y < 40; y++ {
		wall(0, y)
		wall(79, y)
	}
	// a wall between the left and the right half, with a door (open from story point 1)
	for y := 1; y < 39; y++ {
		if y == 10 {
			m.Set(40, y, 4)
			p.SetAction(Action{X: 40, Y: y, Kind: ActDoor, N: 1})
			continue
		}
		wall(40, y)
	}
	// a pond (deadly) and trees (walls)
	for y := 26; y < 32; y++ {
		for x := 12; x < 22; x++ {
			m.Set(x, y, 3)
			p.SetAction(Action{X: x, Y: y, Kind: ActDeath})
		}
	}
	for _, t := range [][2]int{{30, 5}, {33, 7}, {28, 14}, {55, 25}, {60, 30}, {66, 22}, {50, 33}} {
		m.Set(t[0], t[1], 7)
		p.SetAction(Action{X: t[0], Y: t[1], Kind: ActWall})
	}
	// pickups
	m.Set(20, 15, 6)
	p.SetAction(Action{X: 20, Y: 15, Kind: ActEnergy})
	m.Set(60, 8, 5)
	p.SetAction(Action{X: 60, Y: 8, Kind: ActLife})
	p.EnergyChar, p.LifeChar, p.DoorChar = 2, 2, 2
	p.EnergyColor, p.LifeColor, p.DoorColor = 5, 5, 5
	// start, a figure to talk to, enemies, the goal
	p.SetAction(Action{X: 4, Y: 4, Kind: ActStart, N: 1})
	p.SetAction(Action{X: 10, Y: 8, Kind: ActEnemy, Enemy: 4, AI: AIStory, N: 1})
	p.SetAction(Action{X: 30, Y: 12, Kind: ActEnemy, Enemy: 0, AI: AIRandom})
	p.SetAction(Action{X: 25, Y: 34, Kind: ActEnemy, Enemy: 1, AI: AIWait})
	p.SetAction(Action{X: 60, Y: 14, Kind: ActEnemy, Enemy: 2, AI: AIChase})
	p.SetAction(Action{X: 70, Y: 30, Kind: ActEnemy, Enemy: 3, AI: AIFlee})
	p.SetAction(Action{X: 55, Y: 36, Kind: ActEnemy, Enemy: 1, AI: AIRandom})
	m.Set(74, 34, 8)
	p.SetAction(Action{X: 74, Y: 34, Kind: ActGoal, N: 1, Target: 0})
	p.Story[0] = "HELLO, STRANGER! THE OLD DOOR IN THE EAST IS OPEN NOW. // FIND THE GOLDEN RING IN THE SOUTH EAST - AND WATCH OUT FOR THE POND!"
	p.Enemies[1].Shoots = true
	p.Enemies[2].Speed = 1
	p.Enemies[3].Points = 250
	p.Enemies[4].Name = "Old man"
	// HUD at the bottom: a frame and labels
	p.SetHUDPos(HUDBottom)
	hw, hh := HUDSize(HUDBottom)
	for y := 0; y < hh; y++ {
		for x := 0; x < hw; x++ {
			i := y*hw + x
			switch {
			case y == 0 || y == hh-1:
				p.HUD.Chars[i] = 0x40
			case x == 0 || x == hw-1:
				p.HUD.Chars[i] = 0x5d
			}
			p.HUD.Colors[i] = 11
		}
	}
	p.HUD.Chars[0], p.HUD.Chars[hw-1], p.HUD.Chars[(hh-1)*hw], p.HUD.Chars[hh*hw-1] = 0x70, 0x6e, 0x6d, 0x7d
	label := func(x, y int, s string, col byte) {
		for i, c := range screenCodes(s) {
			p.HUD.Chars[y*hw+x+i] = c
			p.HUD.Colors[y*hw+x+i] = col
		}
	}
	label(2, 1, "ENERGY", 7)
	label(20, 1, "SCORE", 7)
	label(30, 1, "LIVES", 7)
	label(2, 3, "STORY", 7)
	p.HUD.Fields = []HUDField{
		{Kind: FieldEnergy, X: 9, Y: 1, Len: 8},
		{Kind: FieldScore, X: 20, Y: 2},
		{Kind: FieldHearts, X: 30, Y: 2, Len: 5},
		{Kind: FieldStory, X: 9, Y: 3},
	}
	for i := 9; i < 17; i++ {
		p.HUD.Colors[1*hw+i] = 5
	}
	for i := 30; i < 35; i++ {
		p.HUD.Colors[2*hw+i] = 2
	}
	for i := 20; i < 26; i++ {
		p.HUD.Colors[2*hw+i] = 1
	}
	for i := 9; i < 12; i++ {
		p.HUD.Colors[3*hw+i] = 1
	}
	p.reserveFont()
	return p
}
