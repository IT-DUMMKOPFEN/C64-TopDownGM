package app

import (
	"testing"

	"c64topdowngm/internal/game"
)

// The map editor works on the map of the game: painting and a new room come back into the game
// (one undo step), the closed edges of the rooms stay, the preview shows a room with the HUD.
func TestMapEditor(t *testing.T) {
	a := newTestApp(t)
	a.tutLoadMap()
	p := a.ge.p
	p.Edges[1] = 5 // room 1,0
	a.tutPut(game.Action{X: tutStart1[0], Y: tutStart1[1], Kind: game.ActStart, N: 1})
	a.gameEditMap()
	if a.mp == nil || !a.mp.open || !a.gameLinked(linkMap) {
		t.Fatal("map editor not open")
	}
	a.Frame()
	if _, ok := a.ui.marks["mp_preview"]; !ok {
		t.Fatal("no room preview")
	}
	m := a.mp
	if m.roomW != 40 || m.roomH != 20 {
		t.Fatalf("room %d × %d", m.roomW, m.roomH)
	}
	m.ch = 5
	m.tool = mapDraw
	m.sx, m.sy = 0, 0
	cv := m.canvas
	click(a, cv.X+3*8*m.zoom+4, cv.Y+2*8*m.zoom+4) // cell 3,2
	if m.p.At(3, 2) != 5 {
		t.Fatalf("cell 3,2 = %d", m.p.At(3, 2))
	}
	// one more room across
	m.push()
	m.p.Resize(m.p.W+m.roomW, m.p.H)
	undo := len(a.ge.undo)
	a.closeMapEditor()
	p = a.ge.p
	if p.Map.At(3, 2) != 5 || p.Map.W != 160 || len(a.ge.undo) != undo+1 {
		t.Fatalf("game map: cell %d, width %d, undo %d → %d", p.Map.At(3, 2), p.Map.W, undo, len(a.ge.undo))
	}
	nsx, _ := p.Sections()
	if nsx != 4 || p.Edges[1] != 5 || p.Edges[4+1] != 0 {
		t.Fatalf("edges %v (%d across)", p.Edges, nsx)
	}
	if _, _, err := p.PRG(); err != nil {
		t.Fatal(err)
	}
}

// A new game: mode, HUD position and rooms as chosen.
func TestNewGameDialog(t *testing.T) {
	a := newTestApp(t)
	a.gameNewGame(true, game.HUDRight, 4, 3)
	p := a.ge.p
	if !p.Map.Multi || p.HUD.Pos != game.HUDRight || p.Map.W != 120 || p.Map.H != 75 {
		t.Fatalf("multi %v hud %d map %d × %d", p.Map.Multi, p.HUD.Pos, p.Map.W, p.Map.H)
	}
	a.modal = &newGameDialog{}
	a.Frame()
	if _, ok := a.ui.marks["ng_hp2"]; !ok {
		t.Fatal("no HUD choice in the dialog")
	}
}
