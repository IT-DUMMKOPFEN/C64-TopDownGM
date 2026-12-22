package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"path/filepath"
	"strings"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/charmap"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- Map editor: window, panels, menus, files ----------------------------------------------------

func romChar(c int) []byte { return c64.CharsetUpper[c*8 : c*8+8] }

func (a *App) mapFrame() {
	e := a.mp
	a.edBegin(a.mapKeys)
	if !e.open {
		return
	}
	L := a.edLayout()
	a.edCanvasBack(L.area)
	e.canvas = L.area.Inset(6)
	e.clampView()
	a.mapCanvasInput()
	a.mapDrawCanvas()
	a.edPanel("mp.left", L.left, true, a.mapLeft)
	a.edPanel("mp.right", L.right, false, a.mapRight)
	a.edTools(L.tools, a.mapToolBtns(), nil)
	left := T(mapToolNames[e.tool]) + ": " + T(mapToolTips[e.tool])
	if e.pasting {
		left = T("Click to paste the copy; right button or Esc stops")
	}
	if a.status != "" && a.now-a.statusTime < 5000 {
		left = a.status
	}
	mid := ""
	if e.hover {
		c := e.p.At(e.hx, e.hy)
		mid = fmt.Sprintf(T("X %d  Y %d  ·  room %d,%d  ·  $%02X"), e.hx, e.hy, e.hx/max(1, e.roomW), e.hy/max(1, e.roomH), c)
	}
	right := fmt.Sprintf(T("%d × %d characters  ·  %d blocks  ·  zoom %d×"), e.p.W, e.p.H, len(e.p.Tiles), e.zoom)
	a.edStatus(L.status, left, mid, right)
	a.edMenus(a.edTitle("Map editor", linkMap), "mapeditor", a.mapMenus(), a.edCloseLabel("Close the map editor"), a.closeMapEditor)
	a.edEnd()
}

func (a *App) mapToolBtns() []toolBtn {
	e := a.mp
	var b []toolBtn
	for i := 0; i < mapToolCount; i++ {
		i := i
		b = append(b, edToolBtn("mp_t"+itoa(i), mapToolIcons[i], T(mapToolNames[i])+": "+T(mapToolTips[i]),
			func() bool { return e.tool == i }, func() { e.tool = i; e.pasting = false }))
	}
	z := func(d int) func() {
		return func() { e.setZoom(e.zoom+d, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2) }
	}
	return append(b,
		toolBtn{},
		edToolBtn("mp_zin", "zoomin", "Zoom in (+)", nil, z(1)),
		edToolBtn("mp_zout", "zoomout", "Zoom out (−)", nil, z(-1)),
		edToolBtn("mp_grid", "grid", "Character grid (G)", func() bool { return e.grid }, func() { e.grid = !e.grid }),
		toolBtn{},
		edToolBtn("mp_undo", "undo", "Undo (Ctrl+Z)", nil, e.doUndo),
		edToolBtn("mp_redo", "redo", "Redo (Ctrl+Y)", nil, e.doRedo),
		toolBtn{},
		edToolBtn("mp_help", "help", "Map editor help (F1)", nil, func() { a.openHelp("mapeditor") }),
	)
}

func (a *App) mapMenus() []*Menu {
	e := a.mp
	hasSel := func() bool { return e.sel }
	exp := func(kind string) func() { return func() { a.later(func() { a.mapExport(kind) }) } }
	return []*Menu{
		{Title: "File", Items: []MenuItem{
			item("Save the game", "Ctrl+S", func() { a.later(func() { a.edSaveGame(linkMap) }) }),
			sep(),
			item("Import a CharPad project (.ctm) …", "Ctrl+O", func() { a.later(a.mapOpen) }),
			item("Import a character set …", "", func() { a.later(a.mapLoadCharset) }),
			sep(),
			head("Export"),
			item("CharPad 9 (CharPad Pro / Free 2.8) …", "", func() { a.later(func() { e.version = 9; a.mapSave() }) }),
			item("CharPad 5 (older CharPad 2.x) …", "", func() { a.later(func() { e.version = 5; a.mapSave() }) }),
			item("Map as picture (.png) …", "", exp("png")),
			sep(),
			item(a.edCloseLabel("Close the map editor"), "", func() { a.later(a.closeMapEditor) }),
		}},
		{Title: "Edit", Items: []MenuItem{
			item("Undo", "Ctrl+Z", e.doUndo),
			item("Redo", "Ctrl+Y", e.doRedo),
			sep(),
			item("Select all", "Ctrl+A", func() { e.tool = mapSelect; e.sel, e.s0x, e.s0y, e.s1x, e.s1y = true, 0, 0, e.p.W-1, e.p.H-1 }),
			{Label: "Copy", Key: "Ctrl+C", Action: e.copySel, Enabled: hasSel},
			{Label: "Cut", Key: "Ctrl+X", Action: func() { e.copySel(); e.deleteSel() }, Enabled: hasSel},
			{Label: "Paste", Key: "Ctrl+V", Action: func() { e.pasting = true }, Enabled: func() bool { return e.clip != nil }},
			{Label: "Delete", Key: "Del", Action: e.deleteSel, Enabled: hasSel},
			sep(),
			{Label: "Selection → new blocks", Key: "Ctrl+B", Action: func() {
				if n := e.selToBlocks(); n > 0 {
					a.setStatus(fmt.Sprintf(T("%d new blocks"), n))
				}
			}, Enabled: hasSel},
		}},
		{Title: "View", Items: []MenuItem{
			check("Character grid", "G", func() bool { return e.grid }, func() { e.grid = !e.grid }),
			check("Block grid", "", func() bool { return e.blockGrid }, func() { e.blockGrid = !e.blockGrid }),
			check("Rooms of the game", "", func() bool { return e.roomGrid }, func() { e.roomGrid = !e.roomGrid }),
			check("Actions of the game", "A", func() bool { return e.showActs }, func() { e.showActs = !e.showActs }),
			sep(),
			item("Zoom in", "+", func() { e.setZoom(e.zoom+1, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2) }),
			item("Zoom out", "−", func() { e.setZoom(e.zoom-1, e.canvas.X+e.canvas.W/2, e.canvas.Y+e.canvas.H/2) }),
			item("To the start of the map", "Home", func() { e.sx, e.sy = 0, 0 }),
		}},
		{Title: "Help", Items: []MenuItem{
			item("Map editor help", "F1", func() { a.openHelp("mapeditor") }),
		}},
	}
}

// mapLeft: the character, its colour, the character set and the screen colours.
func (a *App) mapLeft(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	var open bool
	if y, open = a.edSection("mp.Char", "Character", y, 0); open {
		y = a.mapCharSection(x, y, w)
	}
	if y, open = a.edSection("mp.Set", "Character set", y, 0); open {
		pages := (p.N() + charmap.SetChars - 1) / charmap.SetChars
		e.page = clampI(e.page, 0, pages-1)
		base := e.page * charmap.SetChars
		if pages > 1 {
			if u.Button("mp_pprev", gfx.Rect{X: x, Y: y, W: 26, H: 22}, "◂") {
				e.page = (e.page + pages - 1) % pages
			}
			mid := gfx.Rect{X: x + 30, Y: y, W: w - 60, H: 22}
			m.TextC(font.UI, mid, fmt.Sprintf(T("Page %d/%d · $%03X–$%03X"), e.page+1, pages, base, min(p.N(), base+256)-1), th.Text)
			if u.Button("mp_pnext", gfx.Rect{X: x + w - 26, Y: y, W: 26, H: 22}, "▸") {
				e.page = (e.page + 1) % pages
			}
			base = e.page * charmap.SetChars
			y += 26
		}
		// 16 × 16 characters, each 8 × 8 pixels (2× when the panel is wide enough)
		cell := w / 16
		s := max(1, (cell-2)/8)
		grid := gfx.Rect{X: x, Y: y, W: cell * 16, H: cell * 16}
		m.Fill(grid, pal[p.BG&15])
		for i := 0; i < charmap.SetChars && base+i < p.N(); i++ {
			c := base + i
			cx, cy := x+(i%16)*cell, y+(i/16)*cell
			a.mapGlyph(cx+(cell-8*s)/2, cy+(cell-8*s)/2, s, uint16(c))
			if uint16(c) == e.ch {
				m.Frame(gfx.Rect{X: cx, Y: cy, W: cell, H: cell}, 0xFFFFFF)
			}
		}
		u.mark("mp_charset", grid)
		if u.hover(grid) {
			c := base + ((a.in.MY-y)/cell)*16 + (a.in.MX-x)/cell
			if c >= base && c < min(p.N(), base+256) {
				u.Tip("mp_cs", grid, fmt.Sprintf("$%s (%d) · %s", mapHex(p, c), c, fmt.Sprintf(T("used %d×"), a.mapUses(uint16(c)))))
				if a.in.Pressed[0] {
					e.ch = uint16(c)
					if e.tool != mapFill && e.tool != mapRect {
						e.tool = mapDraw
					}
					e.pasting = false
				}
			}
		}
		y += grid.H + 6
		y = a.panelText(x, y, w, "Q / W: previous / next character · Alt+click on the map takes a character", true)
		y += 4
	}
	colRow := func(key, title, id string, cur *byte) {
		var open bool
		if y, open = a.edSection(key, title, y, 0); !open {
			return
		}
		y += a.toolPalette(id, x, y, w, int(*cur&15), func(c int) {
			if *cur != byte(c) {
				e.push()
				*cur = byte(c)
			}
		}) + 8
	}
	colRow("mp.BG", "Background ($D021)", "mp_bg", &e.p.BG)
	if e.mc {
		colRow("mp.MC1", "Multicolour 1 ($D022)", "mp_mc1", &e.p.MC1)
		colRow("mp.MC2", "Multicolour 2 ($D023)", "mp_mc2", &e.p.MC2)
	}
	colRow("mp.Border", "Border ($D020)", "mp_bo", &e.p.Border)
	return y
}

// mapUses: how many cells of the map show character c.
func (a *App) mapUses(c uint16) int {
	n := 0
	for _, v := range a.mp.p.Map {
		if v == c {
			n++
		}
	}
	return n
}

// mapRight: the rooms (map size), the room preview with HUD, the blocks and the block editor.
func (a *App) mapRight(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	var open bool
	if y, open = a.edSection("mp.Rooms", "Rooms", y, 0); open {
		rw, rh := max(1, e.roomW), max(1, e.roomH)
		nx, ny := (p.W+rw-1)/rw, (p.H+rh-1)/rh
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, "Across", th.Text)
		nnx := u.Spinner("mp_rx", gfx.Rect{X: x + 92, Y: y, W: w - 92, H: 22}, nx, 1, maxRoomsAcross, 1, "")
		y += 26
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, "Down", th.Text)
		nny := u.Spinner("mp_ry", gfx.Rect{X: x + 92, Y: y, W: w - 92, H: 22}, ny, 1, maxRoomsDown, 1, "")
		y += 28
		if nnx != nx || nny != ny || p.W != nx*rw || p.H != ny*rh {
			e.push()
			e.p.Resize(nnx*rw, nny*rh)
			e.fixSel()
			e.clampView()
		}
		y = a.panelText(x, y, w, fmt.Sprintf(T("A room is %d × %d characters (the play field beside the HUD). The map is %d × %d characters; new rooms come at the right and at the bottom, removed ones go from there."), rw, rh, p.W, p.H), true)
		y += 4
	}
	if y, open = a.edSection("mp.Preview", "Room with HUD", y, 0); open {
		y = a.mapRoomPreview(x, y, w)
	}
	if y, open = a.edSection("mp.Auto", "Auto tiles", y, 0); open {
		y = a.mapAutoSection(x, y, w)
	}
	if y, open = a.edSection("mp.Blocks", "Blocks", y, 0); open {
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
		for k, t := range p.Tiles {
			cx, cy := x+(k%cols)*cw, y+(k/cols)*chh
			r := gfx.Rect{X: cx, Y: cy, W: cw - 2, H: chh - 2}
			m.Fill(r, pal[p.BG&15])
			for ty := 0; ty < p.TileH; ty++ {
				for tx := 0; tx < p.TileW; tx++ {
					a.mapGlyph(cx+2+tx*8*s, cy+2+ty*8*s, s, t[ty*p.TileW+tx])
				}
			}
			if k == e.block {
				m.Frame(r, 0xFFFFFF)
				m.Frame(r.Inset(1), th.Accent)
			}
			if c, _ := u.press("mp_blk"+itoa(k), r, 0); c {
				e.block = k
				e.tool = mapBlock
				e.pasting = false
			}
			u.Tip("mp_blk"+itoa(k), r, fmt.Sprintf(T("Block %d"), k))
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
			e.block = e.p.AddTile(t)
		}
		if u.ButtonEx("mp_bsel", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "From selection", false, e.sel) && e.sel {
			if n := e.selToBlocks(); n > 0 {
				a.setStatus(fmt.Sprintf(T("%d new blocks"), n))
			}
		}
		y += 26
		has := len(p.Tiles) > 0
		if u.ButtonEx("mp_bdup", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "Duplicate", false, has) && has {
			e.push()
			e.block = e.p.AddTile(append([]uint16(nil), e.p.Tiles[e.block]...))
		}
		if u.ButtonEx("mp_bdel", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Delete", false, has) && has {
			e.push()
			e.p.DeleteTile(e.block)
			e.block = clampI(e.block, 0, max(0, len(e.p.Tiles)-1))
		}
		y += 28
		y = u.mapCheck(a, "mp_snap", x, y, w, "Blocks on the block raster", &e.snap)
		y += 4
	}
	if len(p.Tiles) > 0 && e.block < len(p.Tiles) {
		if y, open = a.edSection("mp.BlockEd", fmt.Sprintf(T("Block %d"), e.block), y, 0); open {
			t := p.Tiles[e.block]
			s := clampI(w/(p.TileW*8), 1, 6)
			s = min(s, max(1, 240/(p.TileH*8)))
			r := gfx.Rect{X: x, Y: y, W: p.TileW * 8 * s, H: p.TileH * 8 * s}
			m.Fill(r, pal[p.BG&15])
			for ty := 0; ty < p.TileH; ty++ {
				for tx := 0; tx < p.TileW; tx++ {
					a.mapGlyph(x+tx*8*s, y+ty*8*s, s, t[ty*p.TileW+tx])
				}
			}
			m.Frame(r.Inset(-1), th.Border)
			if u.hover(r) {
				cx, cy := (a.in.MX-x)/(8*s), (a.in.MY-y)/(8*s)
				m.Frame(gfx.Rect{X: x + cx*8*s, Y: y + cy*8*s, W: 8 * s, H: 8 * s}, 0xFFFFFF)
				i := cy*p.TileW + cx
				if i >= 0 && i < len(t) {
					switch {
					case a.in.Down[0] && a.in.Mods.Alt:
						e.setChar(int(t[i]))
					case a.in.Pressed[0] || (a.in.Down[0] && t[i] != e.ch):
						if a.in.Pressed[0] {
							e.push()
						}
						t[i] = e.ch
					case a.in.Pressed[1] || (a.in.Down[1] && t[i] != p.Empty):
						if a.in.Pressed[1] {
							e.push()
						}
						t[i] = p.Empty
					}
				}
			}
			y += r.H + 6
			y = a.panelText(x, y, w, "Click puts the character into the block, right click empties a cell, Alt+click takes it.", true)
			y += 4
		}
	}
	if y, open = a.edSection("mp.Map", "Empty character", y, 0); open {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 160, H: 22}, "Empty character", th.Text)
		ec := u.Spinner("mp_empty", gfx.Rect{X: x + 162, Y: y, W: w - 162, H: 22}, int(p.Empty), 0, p.N()-1, 1, "")
		if uint16(ec) != p.Empty {
			e.push()
			e.p.Empty = uint16(ec)
		}
		u.Tip("mp_empty", gfx.Rect{X: x + 162, Y: y, W: w - 162, H: 22}, "The character of empty cells: eraser, new rooms and padding")
		y += 30
		y = a.panelText(x, y, w, fmt.Sprintf(T("%d characters used"), p.UsedChars()), true)
	}
	return y
}

// mapRoomPreview: a room of the map as the game shows it, with the HUD of the game.
func (a *App) mapRoomPreview(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	gp := a.ge.p
	p := e.p
	rw, rh := max(1, e.roomW), max(1, e.roomH)
	nx, ny := (p.W+rw-1)/rw, (p.H+rh-1)/rh
	room := e.preview
	if room < 0 || room >= nx*ny {
		room = 0
	}
	if e.hover && e.preview < 0 {
		room = (e.hy/rh)*nx + e.hx/rw
	}
	scr := a.roomPixels(gp, p, room)
	sc := float64(w) / 320
	h := int(200 * sc)
	pal := a.pal.Colors
	for yy := 0; yy < h; yy++ {
		sy := min(199, int(float64(yy)/sc))
		for xx := 0; xx < w; xx++ {
			sx := min(319, int(float64(xx)/sc))
			m.Fill(gfx.Rect{X: x + xx, Y: y + yy, W: 1, H: 1}, pal[scr[sy*320+sx]&15])
		}
	}
	pr := gfx.Rect{X: x, Y: y, W: w, H: h}
	m.Frame(pr.Inset(-1), a.th.Border)
	u.mark("mp_preview", pr)
	y += h + 6
	label := fmt.Sprintf(T("Room %d,%d"), room%nx, room/nx)
	if e.preview < 0 {
		label += " · " + T("the room under the mouse")
	}
	y = a.panelText(x, y, w, label, true)
	bw := (w - 8) / 3
	if u.Button("mp_pvprev", gfx.Rect{X: x, Y: y, W: bw, H: 22}, "◂") {
		e.preview = (room + nx*ny - 1) % (nx * ny)
	}
	if u.ButtonEx("mp_pvauto", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Mouse", e.preview < 0, true) {
		e.preview = -1
	}
	u.Tip("mp_pvauto", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 22}, "Show the room under the mouse")
	if u.Button("mp_pvnext", gfx.Rect{X: x + 2*(bw+4), Y: y, W: bw, H: 22}, "▸") {
		e.preview = (room + 1) % (nx * ny)
	}
	return y + 30
}

// most rooms of a map (the game has at most 255)
const maxRoomsAcross, maxRoomsDown = 16, 15

// roomPixels: room n of map mp as the game shows it on the C64 screen, with the HUD of game gp
// (320 × 200 colour numbers).
func (a *App) roomPixels(gp *game.Project, mp *charmap.Project, n int) []byte {
	px := make([]byte, 320*200)
	for i := range px {
		px[i] = mp.BG & 15
	}
	cell := func(col, row int, bits [8]byte, fg byte, mc bool) {
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				c := mp.BG & 15
				if mc && fg >= 8 {
					switch bits[y] >> (6 - uint(x&6)) & 3 {
					case 1:
						c = mp.MC1 & 15
					case 2:
						c = mp.MC2 & 15
					case 3:
						c = fg & 7
					}
				} else if bits[y]&(0x80>>uint(x)) != 0 {
					c = fg & 15
				}
				px[(row*8+y)*320+col*8+x] = c
			}
		}
	}
	fw, fh := game.FieldSize(gp.HUD.Pos)
	fox, foy := game.FieldOrigin(gp.HUD.Pos)
	nx := max(1, (mp.W+fw-1)/fw)
	sx, sy := n%nx, n/nx
	for y := 0; y < fh; y++ {
		for x := 0; x < fw; x++ {
			mx, my := sx*fw+x, sy*fh+y
			c := mp.Empty
			if mx < mp.W && my < mp.H {
				c = mp.At(mx, my)
			}
			if int(c) < mp.N() {
				cell(fox+x, foy+y, mp.Chars[c], mp.Colors[c], mp.Multi)
			}
		}
	}
	hox, hoy := game.HUDOrigin(gp.HUD.Pos)
	hw, hh := game.HUDSize(gp.HUD.Pos)
	side := gp.HUD.Pos >= game.HUDRight
	for y := 0; y < hh; y++ {
		for x := 0; x < hw; x++ {
			i := y*hw + x
			if i >= len(gp.HUD.Chars) {
				continue
			}
			ch := gp.HUD.Chars[i]
			var g [8]byte
			if side {
				if int(ch) < mp.N() {
					g = mp.Chars[ch]
				}
			} else {
				copy(g[:], gameSysCharset()[int(ch)*8:])
			}
			k := gp.HUD.Colors[i]
			if mp.Multi && !side {
				k &= 7
			}
			cell(hox+x, hoy+y, g, k, side && mp.Multi)
		}
	}
	return px
}

// mapCheck: a checkbox in a panel.
func (u *UI) mapCheck(a *App, id string, x, y, w int, label string, v *bool) int {
	*v = u.Checkbox(id, gfx.Rect{X: x, Y: y, W: w, H: 20}, label, *v)
	return y + 24
}

// --- files --------------------------------------------------------------------------------------

var mapCTMFilter = []Filter{{Name: "CharPad project (*.ctm)", Pattern: "*.ctm"}}

func (a *App) mapDir() string {
	if a.mp.path != "" {
		return filepath.Dir(a.mp.path)
	}
	return a.gameDir()
}

func (a *App) mapOpen() {
	p, ok := a.host.OpenFile("Import a CharPad project", append(mapCTMFilter, Filter{Name: "All files", Pattern: "*"}), a.mapDir())
	if !ok {
		return
	}
	a.mapOpenPath(p)
}

// mapOpenPath imports a CharPad project: it becomes the map (padded to whole rooms, in the mode of
// the game).
func (a *App) mapOpenPath(path string) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	p, rep, err := charmap.ReadCTM(data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
		return
	}
	e := a.mp
	note := game.FitMap(p, e.mc, e.p.MC1, e.p.MC2, e.roomW, e.roomH)
	e.push()
	e.p, e.path, e.sel, e.sx, e.sy, e.block = p, path, false, 0, 0, 0
	e.setChar(int(e.ch))
	if rep.Version == 5 || rep.Version == 9 {
		e.version = rep.Version
	}
	msg := fmt.Sprintf(T("%s: CharPad %d, %d × %d characters, %d blocks"), filepath.Base(path), rep.Version, p.W, p.H, len(p.Tiles))
	for _, n := range append(rep.Notes, note) {
		if n != "" {
			msg += " · " + T(n)
		}
	}
	a.setStatus(msg)
}

// mapSave exports the map as a CharPad file (version e.version).
func (a *App) mapSave() {
	e := a.mp
	name := "map.ctm"
	if e.path != "" {
		name = filepath.Base(e.path)
	} else if a.ge.path != "" {
		name = strings.TrimSuffix(filepath.Base(a.ge.path), filepath.Ext(a.ge.path)) + ".ctm"
	}
	path, ok := a.host.SaveFile(fmt.Sprintf(T("Export as CharPad %d"), e.version), mapCTMFilter, a.mapDir(), name, "ctm")
	if !ok {
		return
	}
	data, added, err := e.p.WriteCTM(e.version)
	if err == nil {
		err = a.host.WriteFile(path, data)
	}
	if err != nil {
		a.host.Info(AppName, T(err.Error()))
		return
	}
	e.path = path
	msg := fmt.Sprintf(T("Exported as CharPad %d: %s"), e.version, filepath.Base(path))
	if added > 0 {
		msg += " · " + fmt.Sprintf(T("%d blocks were made from the map"), added)
	}
	a.setStatus(msg)
}

func (a *App) mapLoadCharset() {
	p, ok := a.host.OpenFile("Import a character set", []Filter{
		{Name: "Character sets (*.c64font, *.ctm, *.64c, *.bin, *.chr)", Pattern: "*.c64font;*.ctm;*.64c;*.bin;*.chr"},
		{Name: "All files", Pattern: "*"},
	}, a.mapDir())
	if ok {
		a.mapLoadCharsetPath(p)
	}
}

func (a *App) mapLoadCharsetPath(path string) {
	data, err := a.host.ReadFile(path)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e := a.mp
	var chars []byte
	var colors []byte
	switch strings.ToLower(filepath.Ext(path)) {
	case ".c64font":
		f, err := c64.LoadFont(data)
		if err != nil {
			a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
			return
		}
		chars = f.Data[:]
	case ".ctm":
		q, _, err := charmap.ReadCTM(data)
		if err != nil {
			a.host.Info(AppName, filepath.Base(path)+": "+T(err.Error()))
			return
		}
		for i := 0; i < q.N(); i++ {
			chars = append(chars, q.Chars[i][:]...)
		}
		colors = q.Colors
	default:
		switch len(data) {
		case 2050, 1026, 4098, 514:
			data = data[2:]
		case 2048, 1024, 4096, 512:
		default:
			a.host.Info(AppName, T("A character set has 2048 bytes (or 1024 for 128 characters), with or without load address."))
			return
		}
		chars = data
	}
	e.push()
	n := min(len(chars)/8, charmap.MaxChars)
	e.p.SetCount(max(e.p.N(), n))
	for c := 0; c < n; c++ {
		copy(e.p.Chars[c][:], chars[c*8:c*8+8])
	}
	for i, c := range colors {
		if i < len(e.p.Colors) {
			e.p.Colors[i] = c & 15
		}
	}
	a.setStatus(fmt.Sprintf(T("%s: %d characters loaded"), filepath.Base(path), n))
}

func (a *App) mapExport(kind string) {
	e := a.mp
	if kind != "png" {
		return
	}
	var buf bytes.Buffer
	png.Encode(&buf, a.mapImage())
	name := "map.png"
	if a.ge.path != "" {
		name = strings.TrimSuffix(filepath.Base(a.ge.path), filepath.Ext(a.ge.path)) + "-map.png"
	}
	p, ok := a.host.SaveFile("Save the map as picture", []Filter{{Name: "PNG (*.png)", Pattern: "*.png"}}, a.mapDir(), name, "png")
	if !ok {
		return
	}
	if err := a.host.WriteFile(p, buf.Bytes()); err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	_ = e
	a.setStatus(fmt.Sprintf(T("Saved: %s (%d bytes)"), filepath.Base(p), buf.Len()))
}

// mapImage: the whole map as a picture.
func (a *App) mapImage() *image.RGBA {
	p := a.mp.p
	pal := a.pal.Colors
	img := image.NewRGBA(image.Rect(0, 0, p.W*8, p.H*8))
	for y := 0; y < p.H*8; y++ {
		for x := 0; x < p.W*8; x++ {
			c := pal[p.Pixel(x, y)]
			img.SetRGBA(x, y, color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255})
		}
	}
	return img
}

func (a *App) mapDropped(p string) {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".ctm":
		a.mapOpenPath(p)
	case ".c64font", ".64c", ".chr":
		a.mapLoadCharsetPath(p)
	default:
		a.setStatus(T("The map editor takes .ctm projects and character sets"))
	}
}

func mapHex(p *charmap.Project, c int) string {
	if p.N() > 256 {
		return fmt.Sprintf("%03X", c)
	}
	return fmt.Sprintf("%02X", c)
}

// mapAutoSection: the group of 16 characters of the auto-tile tool.
func (a *App) mapAutoSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	p := e.p
	y = a.panelText(x, y, w, "Choose the first of 16 characters in a row: character base + n has edges where its neighbours do not belong to the group (n = up 1 + right 2 + down 4 + left 8). Then paint with the auto-tile tool (9).", true)
	if u.Button("mp_autobase", gfx.Rect{X: x, Y: y, W: w, H: 24}, fmt.Sprintf(T("The character $%s as base"), mapHex(p, int(e.ch)))) {
		if int(e.ch)+16 <= p.N() {
			e.autoBase = int(e.ch)
			e.tool = mapAuto
		} else {
			a.setStatus(T("There are not 16 characters from this one on"))
		}
	}
	y += 30
	if e.autoBase >= 0 && e.autoBase+16 <= p.N() {
		s := clampI((w-8)/(4*10), 1, 3)
		cell := 8*s + 6
		for n := 0; n < 16; n++ {
			cx, cy := x+(n%4)*cell, y+(n/4)*cell
			m.Fill(gfx.Rect{X: cx, Y: cy, W: 8 * s, H: 8 * s}, a.pal.Colors[p.BG&15])
			a.mapGlyph(cx, cy, s, uint16(e.autoBase+n))
		}
		ty := a.panelText(x+4*cell+6, y, w-4*cell-6, fmt.Sprintf(T("$%s–$%s: none, up, right, up+right, down … (all four)"), mapHex(p, e.autoBase), mapHex(p, e.autoBase+15)), true)
		y = max(ty, y+4*cell)
	}
	return y + 6
}
