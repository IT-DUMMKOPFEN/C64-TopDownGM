package game

import (
	"fmt"
	"sort"
	"strings"
)

// Problem: something that may keep the game from working, with the cell to show (X < 0: none).
type Problem struct {
	Text  string // English; the editor translates the parts (see Args)
	Args  []any
	X, Y  int
	Error bool // the game cannot be built or not be won; else a warning
}

// Check looks for problems before the export: starts and goals, rooms that cannot be reached,
// figures without sprites, story points, keys and switches, actions per room, memory.
func (p *Project) Check() []Problem {
	var out []Problem
	add := func(err bool, x, y int, text string, args ...any) {
		out = append(out, Problem{Text: text, Args: args, X: x, Y: y, Error: err})
	}
	nsx, nsy := p.Sections()
	fw, fh := FieldSize(p.HUD.Pos)
	starts, goals := map[int]*Action{}, map[int]*Action{}
	keys, locks := map[int]bool{}, map[int]*Action{}
	switches, gates := map[int]bool{}, map[int]*Action{}
	stories, doors := map[int]*Action{}, map[int]*Action{}
	won := false
	for i := range p.Actions {
		a := &p.Actions[i]
		switch a.Kind {
		case ActStart:
			starts[a.N] = a
		case ActGoal:
			goals[a.N] = a
			if a.Target == 0 {
				won = true
			}
		case ActKey:
			keys[a.N] = true
		case ActLock:
			locks[a.N] = a
		case ActSwitch:
			switches[a.N] = true
		case ActGate:
			gates[a.N] = a
		case ActStory:
			stories[a.N] = a
		case ActEnemy:
			if a.AI == AIStory {
				stories[a.N] = a
			}
		case ActDoor:
			doors[a.N] = a
		}
	}
	if starts[1] == nil {
		add(true, -1, -1, "There is no start 1: the game does not know where to begin.")
	}
	if !won {
		add(false, -1, -1, "No goal ends the game (a goal that leads to start 0): the game cannot be won.")
	}
	for _, g := range goals {
		if g.Target > 0 && starts[g.Target] == nil {
			add(true, g.X, g.Y, "Goal %d leads to start %d, which does not exist.", g.N, g.Target)
		}
	}
	for _, s := range starts {
		if s.Target > 0 && goals[s.Target] == nil {
			add(false, s.X, s.Y, "Start %d leads back to goal %d, which does not exist.", s.N, s.Target)
		}
	}
	// rooms that cannot be reached (open edges, goals → starts) from start 1
	if s := starts[1]; s != nil {
		seen := make([]bool, nsx*nsy)
		var todo []int
		visit := func(r int) {
			if r >= 0 && r < len(seen) && !seen[r] {
				seen[r] = true
				todo = append(todo, r)
			}
		}
		sx, sy := p.SectionOf(s.X, s.Y)
		visit(sy*nsx + sx)
		edge := func(r int) byte {
			if r < len(p.Edges) {
				return p.Edges[r]
			}
			return 0
		}
		for len(todo) > 0 {
			r := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			x, y := r%nsx, r/nsx
			if e := edge(r); e&1 == 0 && y > 0 {
				visit(r - nsx)
			}
			if e := edge(r); e&2 == 0 && x < nsx-1 {
				visit(r + 1)
			}
			if e := edge(r); e&4 == 0 && y < nsy-1 {
				visit(r + nsx)
			}
			if e := edge(r); e&8 == 0 && x > 0 {
				visit(r - 1)
			}
			for _, g := range goals {
				if gx, gy := p.SectionOf(g.X, g.Y); gy*nsx+gx == r && g.Target > 0 {
					if st := starts[g.Target]; st != nil {
						tx, ty := p.SectionOf(st.X, st.Y)
						visit(ty*nsx + tx)
					}
				}
			}
		}
		for r, ok := range seen {
			if !ok {
				add(false, (r%nsx)*fw+fw/2, (r/nsx)*fh+fh/2, "Room %d,%d cannot be reached (closed edges, no goal leads there).", r%nsx, r/nsx)
			}
		}
	}
	// figures without sprites
	noSprites := func(ac *Actor) bool {
		for _, f := range ac.Frames {
			for _, s := range f {
				if s >= 0 && s < len(p.Sprites) {
					return false
				}
			}
		}
		return true
	}
	if noSprites(&p.Player) {
		add(false, -1, -1, "The player has no sprites: a ready-made shape is used.")
	}
	usedType := map[int]*Action{}
	for i := range p.Actions {
		if a := &p.Actions[i]; a.Kind == ActEnemy {
			usedType[a.Enemy] = a
		}
	}
	for t := 0; t < 5; t++ {
		if a := usedType[t]; a != nil && noSprites(&p.Enemies[t]) {
			add(false, a.X, a.Y, "Enemy type %d has no sprites: a ready-made shape is used.", t+1)
		}
	}
	// story points
	var ns []int
	for n := range stories {
		ns = append(ns, n)
	}
	sort.Ints(ns)
	for _, n := range ns {
		a := stories[n]
		if n > 1 && stories[n-1] == nil {
			add(true, a.X, a.Y, "Story point %d can never be reached: story point %d is missing.", n, n-1)
		}
		if n-1 >= len(p.Story) || strings.TrimSpace(p.Story[n-1]) == "" {
			add(false, a.X, a.Y, "Story point %d has no dialog.", n)
		}
	}
	for n, d := range doors {
		if n > 0 && stories[n] == nil {
			add(true, d.X, d.Y, "A door opens at story point %d, which does not exist.", n)
		}
	}
	for i := range p.Actions {
		if a := &p.Actions[i]; a.Kind == ActDoor && a.Until > 0 {
			if stories[a.Until] == nil {
				add(true, a.X, a.Y, "A door closes at story point %d, which does not exist.", a.Until)
				break
			}
			if a.Until <= a.N {
				add(false, a.X, a.Y, "The door at %d,%d closes at story point %d, before it opens (%d).", a.X, a.Y, a.Until, a.N)
				break
			}
		}
	}
	// blocks with several pictures
	inRoom := map[int]int{}
	for _, b := range p.Map.PlacedTiles() {
		sx, sy := p.SectionOf(b.X, b.Y)
		if ex, ey := p.SectionOf(b.X+p.Map.TileW-1, b.Y+p.Map.TileH-1); ex != sx || ey != sy {
			name := p.Map.TileName(b.Tile)
			if name == "" {
				name = fmt.Sprint(b.Tile)
			}
			add(false, b.X, b.Y, "The block %q at %d,%d lies across the edge of a room: it does not move in the game.", name, b.X, b.Y)
			continue
		}
		inRoom[sy*nsx+sx]++
	}
	if n := len(inRoom); n > 0 && p.Scrolls() {
		add(false, -1, -1, "With soft scrolling blocks with several pictures stand still; doors on them still open and close.")
	}
	for r := 0; r < nsx*nsy; r++ {
		if n := inRoom[r]; n > MaxRoomBlocks {
			add(false, r%nsx*fw+fw/2, r/nsx*fh+fh/2, "Room %d,%d has %d blocks that change their picture; at most %d move.", r%nsx, r/nsx, n, MaxRoomBlocks)
		}
	}
	for c, l := range locks {
		if !keys[c] {
			add(true, l.X, l.Y, "A locked door (%s) has no key of its colour.", KeyNames[clamp(c, 1, 3)])
		}
	}
	for n, g := range gates {
		if !switches[n] {
			add(true, g.X, g.Y, "Gate %d has no switch.", n)
		}
	}
	// actions and enemies per room
	for r := 0; r < nsx*nsy; r++ {
		x, y := r%nsx, r/nsx
		if n := p.EnemiesIn(x, y); n > 6 {
			add(false, x*fw+fw/2, y*fh+fh/2, "Room %d,%d has %d enemies; only 6 appear.", x, y, n)
		}
		if n := p.EnemiesIn(x, y); p.Scrolls() && n > 3 && n <= 6 {
			add(false, x*fw+fw/2, y*fh+fh/2, "Room %d,%d has %d enemies; with soft scrolling more than 3 can slow the game down.", x, y, n)
		}
		n := 0
		for _, a := range p.Actions {
			if a.Kind != ActWall && a.Kind != ActDeath {
				if ax, ay := p.SectionOf(a.X, a.Y); ax == x && ay == y {
					n++
				}
			}
		}
		if n > maxActs {
			add(false, x*fw+fw/2, y*fh+fh/2, "Room %d,%d has %d actions; only %d work.", x, y, n, maxActs)
		}
	}
	// building and memory
	if _, rep, err := p.PRG(); err != nil {
		add(true, -1, -1, "The game cannot be built: %s", err.Error())
	} else if rep.Free < 1024 {
		add(false, -1, -1, "The memory is almost full: %d bytes free.", rep.Free)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Error && !out[j].Error })
	return out
}

// String: the problem in English.
func (q Problem) String() string { return fmt.Sprintf(q.Text, q.Args...) }
