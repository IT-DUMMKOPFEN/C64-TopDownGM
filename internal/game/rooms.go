package game

// --- rooms: copy, swap, a start for the test --------------------------------------------------------

// roomRect: the first cell and the size of room n.
func (p *Project) roomRect(n int) (x0, y0, w, h int) {
	fw, fh := FieldSize(p.HUD.Pos)
	nsx, _ := p.Sections()
	return (n % nsx) * fw, (n / nsx) * fh, fw, fh
}

// Rooms: the number of rooms.
func (p *Project) Rooms() int {
	nsx, nsy := p.Sections()
	return nsx * nsy
}

// RoomSong: the tune of room n (0: keep the tune).
func (p *Project) RoomSong(n int) int {
	if n >= 0 && n < len(p.RoomSongs) {
		return p.RoomSongs[n]
	}
	return 0
}

// SetRoomSong sets the tune of room n.
func (p *Project) SetRoomSong(n, song int) {
	if n < 0 || n >= p.Rooms() {
		return
	}
	for len(p.RoomSongs) < p.Rooms() {
		p.RoomSongs = append(p.RoomSongs, 0)
	}
	p.RoomSongs[n] = max(0, song)
}

// CopyRoom puts the characters, actions, closed edges and tune of room src over room dst.
// Starts and goals are not copied (their numbers must stay unique).
func (p *Project) CopyRoom(src, dst int) {
	if src == dst || src < 0 || dst < 0 || src >= p.Rooms() || dst >= p.Rooms() {
		return
	}
	sx, sy, w, h := p.roomRect(src)
	dx, dy, _, _ := p.roomRect(dst)
	var keep []Action
	for _, a := range p.Actions {
		if a.X < dx || a.Y < dy || a.X >= dx+w || a.Y >= dy+h {
			keep = append(keep, a)
		}
	}
	for _, a := range p.Actions {
		if a.X >= sx && a.Y >= sy && a.X < sx+w && a.Y < sy+h && a.Kind != ActStart && a.Kind != ActGoal {
			a.X, a.Y = a.X-sx+dx, a.Y-sy+dy
			keep = append(keep, a)
		}
	}
	p.Actions = keep
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p.Map.SetWith(dx+x, dy+y, p.Map.At(sx+x, sy+y), p.Map.CellColor(sx+x, sy+y))
		}
	}
	p.fixEdges()
	p.Edges[dst] = p.Edges[src]
	p.SetRoomSong(dst, p.RoomSong(src))
}

// SwapRooms exchanges two rooms with everything on them.
func (p *Project) SwapRooms(a, b int) {
	if a == b || a < 0 || b < 0 || a >= p.Rooms() || b >= p.Rooms() {
		return
	}
	ax, ay, w, h := p.roomRect(a)
	bx, by, _, _ := p.roomRect(b)
	for i := range p.Actions {
		ac := &p.Actions[i]
		switch {
		case ac.X >= ax && ac.Y >= ay && ac.X < ax+w && ac.Y < ay+h:
			ac.X, ac.Y = ac.X-ax+bx, ac.Y-ay+by
		case ac.X >= bx && ac.Y >= by && ac.X < bx+w && ac.Y < by+h:
			ac.X, ac.Y = ac.X-bx+ax, ac.Y-by+ay
		}
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			ca, cb := p.Map.At(ax+x, ay+y), p.Map.At(bx+x, by+y)
			ka, kb := p.Map.CellColor(ax+x, ay+y), p.Map.CellColor(bx+x, by+y)
			p.Map.SetWith(ax+x, ay+y, cb, kb)
			p.Map.SetWith(bx+x, by+y, ca, ka)
		}
	}
	p.fixEdges()
	p.Edges[a], p.Edges[b] = p.Edges[b], p.Edges[a]
	sa, sb := p.RoomSong(a), p.RoomSong(b)
	p.SetRoomSong(a, sb)
	p.SetRoomSong(b, sa)
}

// TestFrom: a copy of the game that starts in room n (on a free cell near its middle) – for the
// test. With god the player cannot be hurt.
func (p *Project) TestFrom(n int, god bool) *Project {
	q := p.Clone()
	q.God = god
	if n < 0 || n >= p.Rooms() {
		return q
	}
	x0, y0, w, h := q.roomRect(n)
	free := func(x, y int) bool {
		if x < 0 || y < 0 || x >= q.Map.W || y >= q.Map.H {
			return false
		}
		if a := q.ActionAt(x, y); a != nil {
			return false
		}
		// the cell and its right and lower neighbour (the player is about 2 × 2 cells)
		for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			if a := q.ActionAt(x+d[0], y+d[1]); a != nil && (a.Kind == ActWall || a.Kind == ActDeath || a.Kind == ActDoor || a.Kind == ActGate || a.Kind == ActLock) {
				return false
			}
		}
		return true
	}
	cx, cy := x0+w/2, y0+h/2
	bx, by := -1, -1
	for r := 0; r < max(w, h) && bx < 0; r++ {
		for dy := -r; dy <= r && bx < 0; dy++ {
			for dx := -r; dx <= r; dx++ {
				x, y := cx+dx, cy+dy
				if x >= x0 && y >= y0 && x < x0+w-1 && y < y0+h-1 && free(x, y) {
					bx, by = x, y
					break
				}
			}
		}
	}
	if bx < 0 {
		return q
	}
	used := map[int]bool{}
	for _, a := range q.Actions {
		if a.Kind == ActStart {
			used[a.N] = true
		}
	}
	other := 32
	for other > 1 && used[other] {
		other--
	}
	for i := range q.Actions {
		if q.Actions[i].Kind == ActStart && q.Actions[i].N == 1 {
			q.Actions[i].N = other // the real start 1 stays, under another number
		}
	}
	q.SetAction(Action{X: bx, Y: by, Kind: ActStart, N: 1})
	return q
}
