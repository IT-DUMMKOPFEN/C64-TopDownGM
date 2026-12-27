package app

import (
	"fmt"

	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// doorSame does f with the other cells of the door block (or of the door the cells touch) of a
// door on the map, so that the whole door keeps one setting.
func (a *App) doorSame(t *game.Action, f func(*game.Action), changed bool) {
	e := a.ge
	if !changed || t == &e.tpl {
		return
	}
	kind := t.Kind
	seen := map[[2]int]bool{{t.X, t.Y}: true}
	todo := [][2]int{{t.X, t.Y}}
	if b := e.p.DoorBlockAt(t.X, t.Y); b != nil {
		for y := 0; y < e.p.Map.TileH; y++ {
			for x := 0; x < e.p.Map.TileW; x++ {
				todo = append(todo, [2]int{b.X + x, b.Y + y})
			}
		}
	}
	for len(todo) > 0 {
		q := todo[0]
		todo = todo[1:]
		if ac := e.p.ActionAt(q[0], q[1]); ac != nil && ac.Kind == kind {
			f(ac)
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				n := [2]int{q[0] + d[0], q[1] + d[1]}
				if !seen[n] {
					seen[n] = true
					todo = append(todo, n)
				}
			}
		}
	}
}

// doorPanel: when a door of the story is open.
func (a *App) doorPanel(x, y, w int, t *game.Action, push func()) int {
	u := &a.ui
	row := func(id, label, zero, tip string, v *int) {
		a.img.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 20}, label, a.th.Text)
		y += 20
		r := gfx.Rect{X: x, Y: y, W: w, H: 22}
		nv := u.SpinnerText(id, r, *v, 0, 100, 1, func(v int) string {
			if v == 0 {
				return T(zero)
			}
			return fmt.Sprintf(T("story point %d"), v)
		})
		u.Tip(id, r, tip)
		y += 26
		if nv != *v {
			push()
			*v = nv
			a.doorSame(t, func(ac *game.Action) { ac.N, ac.Until = t.N, t.Until }, true)
		}
	}
	row("ge_dopen", "Opens", "from the start", "The door is a wall until this story point is reached; 0: it is open from the start.", &t.N)
	row("ge_dclose", "Closes again", "never", "From this story point on the door is closed again; 0: it stays open.", &t.Until)
	y = a.panelText(x, y, w, "A door that is closed from the start and opened by the story: “Opens” from a point on. A door that closes behind the player: open from the start, “Closes again” from a point on.", true)
	return a.doorBlockText(x, y, w, t)
}

// doorBlockText: which door block the action moves.
func (a *App) doorBlockText(x, y, w int, t *game.Action) int {
	e := a.ge
	if t != &e.tpl {
		if b := e.p.DoorBlockAt(t.X, t.Y); b != nil {
			name := fmt.Sprintf(T("Block %d"), b.Tile)
			if n := e.p.Map.TileName(b.Tile); n != "" {
				name = n
			}
			return a.panelText(x, y, w, fmt.Sprintf(T("It moves the door block here: %s"), name), false) + 4
		}
	}
	return a.panelText(x, y, w, "Without a door block these cells are walls and show the door character when open. For a door with its own pictures make a block with 2 or more pictures in the map editor (F9), tick “This block is a door” and place it here.", true) + 4
}
