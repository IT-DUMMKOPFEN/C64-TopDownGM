package app

import (
	"bytes"
	"encoding/json"

	"c64topdowngm/internal/charmap"
	"fmt"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/game"
)

// --- C64 TopDown GM: the PETSCII, sprite and character editors inside the game editor ----------
//
// The three full-window editors open on top of the game editor (they come first in
// frameOnce) and lead back to it when they are closed. Opened "for the game"
// they are linked: they get a copy of the game's data and give it back when they are closed
// (one undo step in the game editor):
//   - sprite editor:     the sprites of the game (and multicolour 1 and 2)
//   - character editor:  the first 256 characters of the map
//   - PETSCII editor:    the HUD when it is at the top or bottom (C64 letters and graphics)
// They always work on the data of the game; files are imported and exported in their File menu.

const (
	linkNone = iota
	linkSprites
	linkChars
	linkHUD
	linkMap
)

// sprMax: the most sprites the sprite editor holds (the game has room for 158).
var sprMax = game.MaxSprites

// gameLinked tells whether an editor (linkSprites, linkChars, linkHUD) is linked to the game.
func (a *App) gameLinked(k int) bool {
	if a.ge == nil {
		return false
	}
	switch k {
	case linkSprites:
		return a.ge.linkSpr && a.spr != nil
	case linkChars:
		return a.ge.linkFnt && a.fnt != nil
	case linkHUD:
		return a.ge.linkPet && a.pet != nil
	case linkMap:
		return a.ge.linkMap && a.mp != nil
	}
	return false
}

// edTitle: the title of an editor, with what it is linked to.
func (a *App) edTitle(title string, k int) string {
	if k == linkChars {
		title = "Character editor"
	}
	if a.gameLinked(k) {
		switch k {
		case linkSprites:
			return T(title) + " – " + T("sprites of the game")
		case linkChars:
			return T(title) + " – " + T("characters of the map")
		case linkHUD:
			return T(title) + " – " + T("HUD of the game")
		case linkMap:
			return T(title) + " – " + T("map of the game")
		}
	}
	return title
}

// edCloseLabel: the close item of an editor ("Back to the game editor" in the game editor).
func (a *App) edCloseLabel(label string) string {
	return "Back to the game editor"
}

// edClosed: an editor has been closed; give linked data back, tell where we are.
func (a *App) edClosed(k int) {
	if a.gameLinked(k) {
		live := (k == linkChars && a.ge.liveFnt) || (k == linkSprites && a.ge.liveSpr) || (k == linkMap && a.ge.liveMap)
		switch k {
		case linkChars:
			a.ge.liveFnt = false
		case linkSprites:
			a.ge.liveSpr = false
		case linkMap:
			a.ge.liveMap = false
		}
		if a.gameLinkBack(k) || live {
			a.setStatus(T("Changes taken into the game (undo: Ctrl+Z)"))
		} else {
			a.setStatus(T("Back to the game editor (no changes)"))
		}
	} else {
		a.setStatus("Back to the game editor")
	}
	switch k {
	case linkSprites:
		a.ge.linkSpr = false
		a.spr.dirty = false
	case linkChars:
		a.ge.linkFnt = false
		a.fnt.dirty = false
	case linkHUD:
		a.ge.linkPet = false
		a.pet.dirty = false
	case linkMap:
		a.ge.linkMap = false
		a.mp.dirty = false
	}
}

// edSaveGame (Ctrl+S in an editor): the editor's data goes into the game and the game is saved.
// The editor stays open.
func (a *App) edSaveGame(k int) {
	if a.gameLinked(k) {
		a.gameLinkBack(k)
	}
	a.gameSave(false)
	if a.ge.dirty {
		return // not saved (cancelled)
	}
	switch k {
	case linkSprites:
		a.spr.dirty = false
	case linkChars:
		a.fnt.dirty = false
	case linkHUD:
		a.pet.dirty = false
	case linkMap:
		a.mp.dirty = false
	}
}

// gameLiveChars: the linked character editor gives its characters to the game after every change
// (when the mouse is up), so the map shows them however one goes back.
func (a *App) gameLiveChars() {
	if a.in.Down[0] || a.in.Down[1] {
		return
	}
	if a.gameLinked(linkChars) && !a.fnt.drawing && a.gameLinkBack(linkChars) {
		a.ge.liveFnt = true
	}
	if a.gameLinked(linkSprites) && a.spr.open && a.gameLinkBack(linkSprites) {
		a.ge.liveSpr = true
	}
	if a.gameLinked(linkMap) && a.mp.open && a.mp.changes != a.mp.synced {
		a.mp.synced = a.mp.changes
		if a.gameSetMap(a.mp.p) {
			a.ge.liveMap = true
		}
	}
}

// gameLinkSyncAll gives the data of all open linked editors to the game (before quitting).
func (a *App) gameLinkSyncAll() {
	for _, k := range []int{linkSprites, linkChars, linkHUD, linkMap} {
		if a.gameLinked(k) {
			a.gameLinkBack(k)
			switch k {
			case linkSprites:
				a.spr.dirty = false
			case linkChars:
				a.fnt.dirty = false
			case linkHUD:
				a.pet.dirty = false
			case linkMap:
				a.mp.dirty = false
			}
		}
	}
}

// --- opening -----------------------------------------------------------------------------------

// gameEditSprites opens the sprite editor with the sprites of the game.
func (a *App) gameEditSprites() {
	e := a.ge
	a.openSprites()
	s := a.spr
	b := c64.NewSpriteBank()
	if len(e.p.Sprites) > 0 {
		b.Sprites = append([]c64.Sprite(nil), e.p.Sprites...)
	}
	b.BG, b.MC1, b.MC2 = e.p.BG&15, e.p.SprMC1&15, e.p.SprMC2&15
	s.bank = b
	s.cur = clampI(e.sprSel, 0, len(b.Sprites)-1)
	s.undo, s.redo = nil, nil
	s.path, s.dirty = "", false
	s.groupView, s.pickSlot, s.groupBefore = false, -1, nil
	s.playing = false
	e.linkSpr = true
	a.setStatus(T("Sprite editor: the sprites of the game – close it to take the changes into the game"))
}

// gameEditChars opens the character editor with the characters of the map.
func (a *App) gameEditChars() {
	e := a.ge
	a.openFontEditor()
	f := c64.NewFont(-1)
	mp := e.p.Map
	for i := 0; i < 256 && i < len(mp.Chars); i++ {
		copy(f.Data[i*8:i*8+8], mp.Chars[i][:])
	}
	f.BG = e.p.BG & 15
	f.FG = gameMainColor(mp.Colors, f.BG)
	f.MC1, f.MC2 = mp.MC1&15, mp.MC2&15
	f.Multi = mp.Multi
	if f.Multi {
		f.FG &= 7
	}
	n := a.fnt
	*n.f = *f
	n.undo, n.redo = nil, nil
	n.path, n.dirty = "", false
	n.cmap, n.cmapName = nil, ""
	n.selA, n.selB = n.cur, n.cur
	e.linkFnt, e.liveFnt = true, false
	if mp.N() > 256 {
		a.setStatus(fmt.Sprintf(T("Character editor: characters 0–255 of %d – close it to take the changes into the game"), mp.N()))
	} else {
		a.setStatus(T("Character editor: the characters of the map – close it to take the changes into the game"))
	}
}

// gameMainColor: the most used character colour (not the background) for the display.
func gameMainColor(cols []byte, bg byte) byte {
	var n [16]int
	for _, c := range cols {
		n[c&15]++
	}
	best, bc := 1, -1
	for c := 0; c < 16; c++ {
		if byte(c) != bg && n[c] > bc {
			best, bc = c, n[c]
		}
	}
	return byte(best)
}

// gameEditHUD opens the PETSCII editor with the HUD (top or bottom HUD).
func (a *App) gameEditHUD() {
	e := a.ge
	if e.p.HUD.Pos >= game.HUDRight {
		a.host.Info(AppName, T("The HUD on the left or right uses the characters of the map, not the C64 letters.\n\nPaint it in the game editor (view \"Screen with HUD\"), or change its characters in the character editor."))
		return
	}
	a.openPetscii()
	s := c64.NewPetscii(e.p.BG, e.p.Border)
	hw, hh := game.HUDSize(e.p.HUD.Pos)
	ox, oy := game.HUDOrigin(e.p.HUD.Pos)
	for y := 0; y < hh; y++ {
		for x := 0; x < hw; x++ {
			i := y*hw + x
			if i < len(e.p.HUD.Chars) {
				s.Chars[(oy+y)*40+ox+x] = e.p.HUD.Chars[i]
				s.Colors[(oy+y)*40+ox+x] = e.p.HUD.Colors[i] & 15
			}
		}
	}
	p := a.pet
	p.scr = *s
	p.undo, p.redo = nil, nil
	p.path, p.dirty = "", false
	p.sel, p.moving, p.cursor = false, false, -1
	e.linkPet = true
	a.setStatus(fmt.Sprintf(T("PETSCII editor: the HUD is in rows %d–%d – close it to take the changes into the game"), oy+1, oy+hh))
}

// --- giving the data back ----------------------------------------------------------------------

// gameLinkBack copies the data of a linked editor into the game. It returns true when
// something changed (one undo step).
func (a *App) gameLinkBack(k int) bool {
	e := a.ge
	switch k {
	case linkSprites:
		b := a.spr.bank
		sp := b.Sprites
		if len(e.p.Sprites) == 0 && len(sp) == 1 && sp[0].Data == ([c64.SpriteBytes]byte{}) {
			sp = nil // the empty start sprite of an empty game
		}
		if spritesEqual(sp, e.p.Sprites) && b.MC1&15 == e.p.SprMC1&15 && b.MC2&15 == e.p.SprMC2&15 {
			return false
		}
		e.push()
		e.p.Sprites = append([]c64.Sprite(nil), sp...)
		e.p.SprMC1, e.p.SprMC2 = b.MC1&15, b.MC2&15
		gameDropMissingSprites(e.p)
		if e.sprSel >= len(e.p.Sprites) {
			e.sprSel = len(e.p.Sprites) - 1
		}
		return true
	case linkChars:
		mp := e.p.Map
		f := a.fnt.f
		same := true
		for i := 0; i < 256 && i < len(mp.Chars); i++ {
			var c [8]byte
			copy(c[:], f.Data[i*8:i*8+8])
			if c != mp.Chars[i] {
				same = false
				break
			}
		}
		if mp.Multi && (f.MC1&15 != mp.MC1&15 || f.MC2&15 != mp.MC2&15) {
			same = false
		}
		if same {
			return false
		}
		e.push()
		for i := 0; i < 256 && i < len(mp.Chars); i++ {
			copy(mp.Chars[i][:], f.Data[i*8:i*8+8])
		}
		if mp.Multi {
			mp.MC1, mp.MC2 = f.MC1&15, f.MC2&15
		}
		e.p.Map = mp
		return true
	case linkHUD:
		h := &e.p.HUD
		hw, hh := game.HUDSize(h.Pos)
		ox, oy := game.HUDOrigin(h.Pos)
		if h.Pos >= game.HUDRight || len(h.Chars) < hw*hh || len(h.Colors) < hw*hh {
			return false
		}
		s := &a.pet.scr
		same := true
		for y := 0; y < hh && same; y++ {
			for x := 0; x < hw; x++ {
				i, j := y*hw+x, (oy+y)*40+ox+x
				if h.Chars[i] != s.Chars[j] || h.Colors[i]&15 != s.Colors[j]&15 {
					same = false
					break
				}
			}
		}
		if same {
			return false
		}
		e.push()
		nc := make([]byte, hw*hh)
		ncol := make([]byte, hw*hh)
		for y := 0; y < hh; y++ {
			for x := 0; x < hw; x++ {
				nc[y*hw+x] = s.Chars[(oy+y)*40+ox+x]
				ncol[y*hw+x] = s.Colors[(oy+y)*40+ox+x] & 15
			}
		}
		h.Chars, h.Colors = nc, ncol
		return true
	case linkMap:
		return a.gameSetMap(a.mp.p)
	}
	return false
}

// gameSetMap puts a map (from the map editor) into the game: one undo step when it is different.
// Rooms keep their closed edges where they still exist; actions outside the map go.
func (a *App) gameSetMap(mp *charmap.Project) bool {
	e := a.ge
	old, _ := json.Marshal(e.p.Map)
	nw, _ := json.Marshal(mp)
	if bytes.Equal(old, nw) && e.p.BG == mp.BG&15 && e.p.Border == mp.Border&15 {
		return false
	}
	e.push()
	osx, _ := e.p.Sections()
	oldEdges := append([]byte(nil), e.p.Edges...)
	e.p.Map = mp.Clone()
	e.p.BG, e.p.Border = mp.BG&15, mp.Border&15
	nsx, nsy := e.p.Sections()
	e.p.Edges = make([]byte, nsx*nsy)
	for i, ed := range oldEdges {
		if sx, sy := i%max(1, osx), i/max(1, osx); sx < nsx && sy < nsy {
			e.p.Edges[sy*nsx+sx] = ed
		}
	}
	var keep []game.Action
	for _, ac := range e.p.Actions {
		if ac.X < mp.W && ac.Y < mp.H {
			keep = append(keep, ac)
		}
	}
	e.p.Actions = keep
	return true
}

// gameEditMap opens the map editor with the map of the game.
func (a *App) gameEditMap() {
	e := a.ge
	a.menuOpen = -1
	fw, fh := game.FieldSize(e.p.HUD.Pos)
	if a.mp == nil {
		a.mp = &mapEditor{zoom: 2, snap: true, blockGrid: true, roomGrid: true, showActs: true, autoBase: -1, version: 9, preview: -1}
	}
	m := a.mp
	m.p = e.p.Map.Clone()
	m.p.BG, m.p.Border = e.p.BG&15, e.p.Border&15
	m.mc = e.p.Map.Multi
	m.roomW, m.roomH = fw, fh
	game.FitMap(m.p, m.mc, m.p.MC1, m.p.MC2, fw, fh) // whole rooms
	m.undo, m.redo = nil, nil
	m.sel, m.pasting, m.stroke, m.dragging = false, false, false, false
	m.block = clampI(m.block, 0, max(0, len(m.p.Tiles)-1))
	m.setChar(int(m.ch))
	m.sx, m.sy = e.sx, e.sy
	m.open, m.dirty = true, false
	m.changes, m.synced = 0, 0
	e.linkMap = true
	a.setStatus(T("Map editor: the map of the game – go back to take the changes into the game"))
}

func spritesEqual(a, b []c64.Sprite) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// gameDropMissingSprites empties places of figures whose sprite no longer exists.
func gameDropMissingSprites(p *game.Project) {
	n := len(p.Sprites)
	fix := func(v *int) {
		if *v >= n {
			*v = -1
		}
	}
	actors := append([]*game.Actor{&p.Player}, nil)[:1]
	for i := range p.Enemies {
		actors = append(actors, &p.Enemies[i])
	}
	for _, ac := range actors {
		for d := range ac.Frames {
			for k := range ac.Frames[d] {
				fix(&ac.Frames[d][k])
			}
		}
	}
	for k := range p.Shot.Frames {
		fix(&p.Shot.Frames[k])
	}
	for k := range p.EShot.Frames {
		fix(&p.EShot.Frames[k])
	}
}

// gameCloseLabel: closing the game editor quits the program.
func gameCloseLabel() string { return "Quit" }
