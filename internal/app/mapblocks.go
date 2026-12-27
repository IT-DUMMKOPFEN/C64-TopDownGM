package app

import (
	"fmt"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/charmap"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/gfx"
)

// --- Map editor: colours of single cells and the blocks ------------------------------------------

// pen: the colour the painting tools give a cell (NoColor: that of the character).
func (e *mapEditor) penColor() byte {
	if e.penCol < 0 {
		return charmap.NoColor
	}
	if e.p.Multi {
		return byte(e.penCol & 7)
	}
	return byte(e.penCol & 15)
}

// colorArea gives the connected cells with the character and colour of (x, y) the colour v.
func (e *mapEditor) colorArea(x, y int, v byte) {
	p := e.p
	c, old := p.At(x, y), p.CellColor(x, y)
	if old == v {
		return
	}
	stack := [][2]int{{x, y}}
	for len(stack) > 0 {
		q := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if q[0] < 0 || q[1] < 0 || q[0] >= p.W || q[1] >= p.H || p.At(q[0], q[1]) != c || p.CellColor(q[0], q[1]) != old {
			continue
		}
		p.SetCellColor(q[0], q[1], v)
		stack = append(stack, [2]int{q[0] + 1, q[1]}, [2]int{q[0] - 1, q[1]}, [2]int{q[0], q[1] + 1}, [2]int{q[0], q[1] - 1})
	}
}

// colorSel colours the selection.
func (e *mapEditor) colorSel() {
	if !e.sel {
		return
	}
	e.push()
	x0, y0, x1, y1 := e.selRect()
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			e.p.SetCellColor(x, y, e.penColor())
		}
	}
}

// mapColorSection: the colour the tools paint with.
func (a *App) mapColorSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	if u.ButtonEx("mp_pcauto", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Colour of the character", e.penCol < 0, true) {
		e.penCol = -1
	}
	u.Tip("mp_pcauto", gfx.Rect{X: x, Y: y, W: w, H: 22}, "The cells show the colour their character has in the set")
	y += 28
	pick := func(c int) { e.penCol = c }
	if e.p.Multi {
		y += a.mapSwatches("mp_pcol", x, y, w, 8, e.penCol, pick) + 2
	} else {
		y += a.toolPalette("mp_pcol", x, y, w, e.penCol, pick) + 4
	}
	bw := (w - 4) / 2
	if u.ButtonEx("mp_pcbrush", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Colour brush (C)", e.tool == mapColor, true) {
		e.useColorBrush()
	}
	u.Tip("mp_pcbrush", gfx.Rect{X: x, Y: y, W: bw, H: 22}, T(mapToolTips[mapColor]))
	if u.ButtonEx("mp_pcsel", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Colour selection", false, e.sel) && e.sel {
		e.colorSel()
	}
	y += 28
	y = a.panelText(x, y, w, "All tools paint with this colour. The colour brush changes only the colour of the cells on the map: right button back to the colour of the character, Shift+click the whole area.", true)
	return y + 4
}

// mapCells draws w × h characters with their own colours at (x, y), s: pixel size.
func (a *App) mapCells(x, y, s, w int, cells []uint16, own []byte) {
	p := a.mp.p
	for i, c := range cells {
		v := byte(charmap.NoColor)
		if i < len(own) {
			v = own[i]
		}
		a.mapGlyphIn(x+i%w*8*s, y+i/w*8*s, s, c, p.ColorOf(c, v))
	}
}

// tileLabel: a block with its number and name.
func (e *mapEditor) tileLabel(k int) string {
	s := fmt.Sprintf(T("Block %d"), k)
	if n := e.p.TileName(k); n != "" {
		s += " · " + n
	}
	return s
}

// ticks: the time in frames of the C64 (1/50 s) for the previews.
func (a *App) ticks() int { return int(a.now / 20) }

// mapBlocksSection: the blocks of the map.
func (a *App) mapBlocksSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, "Size", th.Text)
	tw := u.Spinner("mp_tw", gfx.Rect{X: x + 92, Y: y, W: (w - 100) / 2, H: 22}, p.TileW, 1, charmap.MaxTileDim, 1, "")
	th2 := u.Spinner("mp_th", gfx.Rect{X: x + 96 + (w-100)/2, Y: y, W: (w - 100) / 2, H: 22}, p.TileH, 1, charmap.MaxTileDim, 1, "")
	if tw != p.TileW || th2 != p.TileH {
		e.push()
		e.p.SetTileSize(tw, th2)
	}
	y += 28
	bwPx, bhPx := p.TileW*8, p.TileH*8
	s := 1
	if bwPx <= 32 && bhPx <= 32 {
		s = 2
	}
	cw, chh := bwPx*s+6, bhPx*s+6
	cols := max(1, w/cw)
	for k := range p.Tiles {
		cx, cy := x+(k%cols)*cw, y+(k/cols)*chh
		r := gfx.Rect{X: cx, Y: cy, W: cw - 2, H: chh - 2}
		m.Fill(r, pal[p.BG&15])
		ph := p.Phase(k, p.PhaseAt(k, a.ticks()))
		a.mapCells(cx+2, cy+2, s, p.TileW, ph.Cells, ph.Colors)
		if p.Alive(k) {
			a.needAnim = true
			m.Fill(gfx.Rect{X: r.Right() - 5, Y: r.Y + 1, W: 4, H: 4}, 0xFFD040)
		}
		if k == e.block {
			m.Frame(r, 0xFFFFFF)
			m.Frame(r.Inset(1), th.Accent)
		}
		if c, _ := u.press("mp_blk"+itoa(k), r, 0); c {
			e.block, e.phase = k, 0
			e.tool = mapBlock
			e.pasting = false
		}
		u.Tip("mp_blk"+itoa(k), r, e.tileLabel(k))
	}
	if len(p.Tiles) > 0 {
		y += ((len(p.Tiles)+cols-1)/cols)*chh + 4
	} else {
		y = a.panelText(x, y, w, "No blocks yet. Make one with “New block” or from a selection on the map (Ctrl+B).", true)
	}
	bw := (w - 4) / 2
	if u.Button("mp_bnew", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "New block") {
		e.push()
		t := make([]uint16, p.TileW*p.TileH)
		for i := range t {
			t[i] = p.Empty
		}
		e.block, e.phase = e.p.AddTile(t), 0
	}
	if u.ButtonEx("mp_bsel", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "From selection", false, e.sel) && e.sel {
		if n := e.selToBlocks(); n > 0 {
			a.setStatus(fmt.Sprintf(T("%d new blocks"), n))
		}
	}
	y += 26
	has := len(p.Tiles) > 0 && e.block < len(p.Tiles)
	if u.ButtonEx("mp_bdup", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Duplicate", false, has) && has {
		e.push()
		e.block = e.p.CopyTile(e.block)
	}
	if u.ButtonEx("mp_bdel", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Delete", false, has) && has {
		e.push()
		e.p.DeleteTile(e.block)
		e.block, e.phase = clampI(e.block, 0, max(0, len(e.p.Tiles)-1)), 0
	}
	y += 28
	y = u.mapCheck(a, "mp_snap", x, y, w, "Blocks on the block raster", &e.snap)
	return y + 4
}

// mapBlockEditor: name, pictures, times and door of the block chosen, and its characters.
func (a *App) mapBlockEditor(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	in := &a.in
	pal := a.pal.Colors
	p := e.p
	k := e.block
	// the name
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 60, H: 24}, "Name", th.Text)
	if e.nameTF == nil {
		e.nameTF = &textField{maxLen: 24}
	}
	if !e.nameTF.focus && (e.nameOf != k || e.nameTF.String() != p.TileName(k)) {
		e.nameTF.Set(p.TileName(k))
		e.nameOf = k
	}
	if e.nameTF.focus && e.nameOf != k { // another block was chosen
		e.nameTF.focus = false
	}
	nr := gfx.Rect{X: x + 62, Y: y, W: w - 62, H: 24}
	if e.nameTF.focus && in.Pressed[0] && !nr.Contains(in.MX, in.MY) {
		e.nameTF.focus = false
	}
	e.nameTF.Draw(a, "mp_bname", nr)
	if s := e.nameTF.String(); e.nameTF.focus && e.nameOf == k && s != p.TileName(k) {
		if e.nameUndo != k+1 {
			e.push()
			e.nameUndo = k + 1
		} else {
			e.changes++
		}
		p.SetTileInfo(k, s, p.TileFlag(k))
	}
	if !e.nameTF.focus {
		e.nameUndo = 0
	}
	y += 30
	// the pictures
	n := p.Phases(k)
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Pictures", th.Text)
	r := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
	if nn := u.Spinner("mp_bph", r, n, 1, charmap.TilePhases, 1, ""); nn != n {
		e.push()
		p.SetPhases(k, nn)
		if nn > n {
			e.phase = nn - 1
		}
		n = nn
	}
	u.Tip("mp_bph", r, "1: stands still · 2–8: the block changes its picture in the game (steam, water, a door …)")
	y += 26
	e.phase = clampI(e.phase, 0, n-1)
	door := p.Info(k).Door
	if n > 1 {
		bw := w / 8
		for i := 0; i < n; i++ {
			br := gfx.Rect{X: x + i*bw, Y: y, W: bw - 2, H: 22}
			if u.ButtonEx("mp_bp"+itoa(i), br, itoa(i+1), e.phase == i, true) {
				e.phase = i
			}
			tip := fmt.Sprintf(T("Picture %d"), i+1)
			if door && i == 0 {
				tip += " · " + T("closed")
			} else if door && i == n-1 {
				tip += " · " + T("open")
			}
			u.Tip("mp_bp"+itoa(i), br, tip)
		}
		y += 28
		t := p.Phase(k, e.phase).Time
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Shows for", th.Text)
		tr := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
		if nt := u.SpinnerText("mp_bt", tr, t, 1, 1000, 1, func(v int) string { return fmt.Sprintf(T("%d · %.2f s"), v, float64(v)/50) }); nt != t {
			e.push()
			p.SetPhaseTime(k, e.phase, nt)
		}
		u.Tip("mp_bt", tr, "How long this picture shows, in frames (50 = one second). Each picture has its own time.")
		y += 26
		if v := u.Checkbox("mp_bdoor", gfx.Rect{X: x, Y: y, W: w, H: 20}, "This block is a door", door); v != door {
			e.push()
			p.Info(k).Door = v
			door = v
		}
		y += 26
		if door {
			y = a.panelText(x, y, w, "Picture 1 is the closed door (a wall), the last picture the open one; pictures between them are its movement. By itself it opens and closes in these times. With an action “Door” (story), “Gate” or “Locked door” on it, the game opens and closes it.", true) + 2
			bw := (w - 4) / 2
			for i, l := range []string{"Door closed", "Door open"} {
				ph := []int{0, n - 1}[i]
				if u.ButtonEx("mp_bd"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, l, e.phase == ph, true) {
					e.phase = ph
				}
			}
			y += 28
		}
	}
	// the characters of the picture, and beside it how it moves
	ph := p.Phase(k, e.phase)
	avail := w
	if n > 1 {
		avail = w * 2 / 3
	}
	s := clampI(avail/(p.TileW*8), 1, 6)
	s = min(s, max(1, 240/(p.TileH*8)))
	br := gfx.Rect{X: x, Y: y, W: p.TileW * 8 * s, H: p.TileH * 8 * s}
	m.Fill(br, pal[p.BG&15])
	a.mapCells(x, y, s, p.TileW, ph.Cells, ph.Colors)
	m.Frame(br.Inset(-1), th.Border)
	u.mark("mp_bedit", br)
	if n > 1 {
		a.needAnim = true
		now := p.Phase(k, p.PhaseAt(k, a.ticks()))
		ps := clampI((w-br.W-10)/(p.TileW*8), 1, 3)
		pr := gfx.Rect{X: br.Right() + 10, Y: y, W: p.TileW * 8 * ps, H: p.TileH * 8 * ps}
		m.Fill(pr, pal[p.BG&15])
		a.mapCells(pr.X, pr.Y, ps, p.TileW, now.Cells, now.Colors)
		m.Frame(pr.Inset(-1), th.Border)
	}
	if u.hover(br) && !u.blocked {
		cx, cy := (in.MX-x)/(8*s), (in.MY-y)/(8*s)
		m.Frame(gfx.Rect{X: x + cx*8*s, Y: y + cy*8*s, W: 8 * s, H: 8 * s}, 0xFFFFFF)
		if i := cy*p.TileW + cx; i >= 0 && i < len(ph.Cells) {
			c, v := ph.Cells[i], ph.Colors[i]
			switch {
			case in.Down[0] && in.Mods.Alt:
				e.setChar(int(c))
				e.takeColor(v)
			case in.Down[0] || in.Down[1]:
				if in.Pressed[0] || in.Pressed[1] {
					e.push()
				}
				switch {
				case e.tool == mapColor && in.Down[1]:
					v = charmap.NoColor
				case e.tool == mapColor:
					v = e.penColor()
				case in.Down[1]:
					c, v = p.Empty, charmap.NoColor
				default:
					c, v = e.ch, e.penColor()
				}
				p.SetPhaseCell(k, e.phase, i, c, v)
			}
		}
	}
	y += br.H + 6
	y = a.panelText(x, y, w, "Click puts the character into the block, right click empties a cell, Alt+click takes it. With the colour brush only the colour changes.", true)
	return y + 4
}

// takeColor: the colour of a cell becomes the colour painted with.
func (e *mapEditor) takeColor(v byte) {
	e.penCol = -1
	if v != charmap.NoColor {
		e.penCol = int(v)
	}
}

// mapColorName: the colour of a cell for the status line.
func (e *mapEditor) colorName(x, y int) string {
	v := e.p.CellColor(x, y)
	if v == charmap.NoColor {
		return ""
	}
	return " · " + T(c64.ColorNames[e.p.ColorAt(x, y)&15&^e.mcBit()])
}

func (e *mapEditor) mcBit() byte {
	if e.p.Multi {
		return 8
	}
	return 0
}

// useColorBrush chooses the colour brush, with a colour.
func (e *mapEditor) useColorBrush() {
	e.tool, e.pasting = mapColor, false
	if e.penCol < 0 {
		e.penCol = 1
	}
}
