package app

import (
	"fmt"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/charmap"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- PETSCII editor: only the HUD or the box of the dialogs can be painted -------------------------

// petTarget: what the PETSCII editor paints: the cells of the game and where they are on the screen.
func (a *App) petTarget() (chars, colors *[]byte, x, y, w, h int) {
	p := a.ge.p
	if a.ge.petDialog {
		fox, foy := game.FieldOrigin(p.HUD.Pos)
		dx, dy := p.DialogAt()
		return &p.Dialog.Chars, &p.Dialog.Colors, fox + dx, foy + dy, p.Dialog.W, p.Dialog.H
	}
	x, y = game.HUDOrigin(p.HUD.Pos)
	w, h = game.HUDSize(p.HUD.Pos)
	return &p.HUD.Chars, &p.HUD.Colors, x, y, w, h
}

// petLimited: the editor is linked to the game; only e.area can change.
func (a *App) petLimited() bool { return a.gameLinked(linkHUD) && a.pet.areaW > 0 }

func (e *petEditor) inArea(cell int) bool {
	x, y := cell%c64.PetCols, cell/c64.PetCols
	return e.areaW == 0 || x >= e.areaX && y >= e.areaY && x < e.areaX+e.areaW && y < e.areaY+e.areaH
}

// keepArea takes back what a tool did outside the area.
func (e *petEditor) keepArea() {
	if e.areaW == 0 {
		return
	}
	for i := range e.scr.Chars {
		if !e.inArea(i) {
			e.scr.Chars[i], e.scr.Colors[i] = 32, 14
		}
	}
	if e.cursor >= 0 && !e.inArea(e.cursor) {
		x := clampI(e.cursor%c64.PetCols, e.areaX, e.areaX+e.areaW-1)
		y := clampI(e.cursor/c64.PetCols, e.areaY, e.areaY+e.areaH-1)
		e.cursor = y*c64.PetCols + x
	}
}

// openPetArea opens the PETSCII editor with the HUD or the box of the dialogs.
func (a *App) openPetArea(dialog bool) {
	e := a.ge
	a.openPetscii()
	e.petDialog = dialog
	if dialog && e.p.Scrolls() { // (always this size)
		e.p.Dialog.Resize(37, 7)
	}
	s := c64.NewPetscii(e.p.BG, e.p.Border)
	chars, colors, ox, oy, w, h := a.petTarget()
	for i := range *chars {
		if i < w*h {
			j := (oy+i/w)*c64.PetCols + ox + i%w
			s.Chars[j], s.Colors[j] = (*chars)[i], (*colors)[i]&15
		}
	}
	p := a.pet
	p.scr = *s
	p.areaX, p.areaY, p.areaW, p.areaH = ox, oy, w, h
	p.undo, p.redo = nil, nil
	p.path, p.dirty = "", false
	p.sel, p.moving, p.selecting, p.brush, p.cursor = false, false, false, nil, -1
	e.p.Map.BG = e.p.BG
	p.room = a.roomPixels(e.p, e.p.Map, e.section)
	e.linkPet = true
	if dialog {
		a.setStatus(T("PETSCII editor: paint the frame of the dialogs inside the marked box – go back to take it into the game"))
	} else {
		a.setStatus(fmt.Sprintf(T("PETSCII editor: the HUD is in rows %d–%d – close it to take the changes into the game"), oy+1, oy+h))
	}
}

// petBack gives the cells to the game; true when they changed.
func (a *App) petBack() bool {
	e := a.ge
	chars, colors, ox, oy, w, h := a.petTarget()
	if len(*chars) != w*h || len(*colors) != w*h || a.pet.areaW != w || a.pet.areaH != h {
		return false
	}
	nc, nk := make([]byte, w*h), make([]byte, w*h)
	same := true
	for i := range nc {
		j := (oy+i/w)*c64.PetCols + ox + i%w
		nc[i], nk[i] = a.pet.scr.Chars[j], a.pet.scr.Colors[j]&15
		same = same && nc[i] == (*chars)[i] && nk[i] == (*colors)[i]&15
	}
	if same {
		return false
	}
	e.push()
	chars, colors, _, _, _, _ = a.petTarget() // (push may have copied the project)
	*chars, *colors = nc, nk
	if e.petDialog {
		e.p.Dialog.Frame = game.FrameOwn
	}
	return true
}

// petDrawArea shows the room around the area, dimmed, and the edge of the area.
func (a *App) petDrawArea() {
	e := a.pet
	m := a.img
	z := e.zoom
	cr := e.canvas
	pal := a.pal.Colors
	if len(e.room) == 320*200 {
		for y := 0; y < 200; y++ {
			for x := 0; x < 320; x++ {
				if !e.inArea(y/8*c64.PetCols + x/8) {
					m.Fill(gfx.Rect{X: cr.X + x*z, Y: cr.Y + y*z, W: z, H: z}, pal[e.room[y*320+x]&15])
				}
			}
		}
	}
	ar := gfx.Rect{X: cr.X + e.areaX*8*z, Y: cr.Y + e.areaY*8*z, W: e.areaW * 8 * z, H: e.areaH * 8 * z}
	dim := func(r gfx.Rect) {
		if r.W > 0 && r.H > 0 {
			m.FillA(r, 0x000000, 130)
		}
	}
	dim(gfx.Rect{X: cr.X, Y: cr.Y, W: cr.W, H: ar.Y - cr.Y})
	dim(gfx.Rect{X: cr.X, Y: ar.Bottom(), W: cr.W, H: cr.Bottom() - ar.Bottom()})
	dim(gfx.Rect{X: cr.X, Y: ar.Y, W: ar.X - cr.X, H: ar.H})
	dim(gfx.Rect{X: ar.Right(), Y: ar.Y, W: cr.Right() - ar.Right(), H: ar.H})
	dashedFrame(m, ar.Inset(-1), 0xFFD040, 0, 0)
	label := T("HUD")
	p := a.ge.p
	if a.ge.petDialog {
		label = T("Dialog box")
		tw, th := p.Dialog.TextSize() // where the text goes
		dashedFrame(m, gfx.Rect{X: ar.X + 16*z, Y: ar.Y + 8*z, W: tw * 8 * z, H: th * 8 * z}, 0x60FFFF, 0, 0)
		if ar.H >= 40 {
			m.Text(font.UI, ar.X+16*z+4, ar.Y+8*z+2, T("Text"), 0x60FFFF)
		}
	} else {
		for _, f := range p.HUD.Fields { // the values the game writes there
			fr := gfx.Rect{X: ar.X + f.X*8*z, Y: ar.Y + f.Y*8*z, W: gameFieldWidth(f) * 8 * z, H: 8 * z}
			m.FillA(fr, 0xFFD040, 60)
			m.Frame(fr, 0xFFD040)
			if z >= 2 {
				m.Text(font.UI, fr.X+2, fr.Y, T(game.FieldNames[f.Kind]), 0xFFFFFF)
			}
		}
	}
	ly := ar.Y - font.UI.Height - 5
	if ly < cr.Y {
		ly = ar.Bottom() + 4
	}
	m.Text(font.UI, ar.X+4, ly, label, 0xFFD040)
}

// --- the box of the dialogs in the game editor ----------------------------------------------------

// dialogOver draws the box with a text into a picture of the screen (320 × 200 colour numbers).
func (a *App) dialogOver(px []byte, gp *game.Project, mp *charmap.Project, text string) {
	d := gp.Box()
	cs := gp.SysCharset()
	fox, foy := game.FieldOrigin(gp.HUD.Pos)
	dx, dy := gp.DialogAt()
	page := gp.DialogPage(text)
	for i, c := range page {
		k := d.Colors[i] & 15
		if mp.Multi {
			k &= 7
		}
		X, Y := (fox+dx+i%d.W)*8, (foy+dy+i/d.W)*8
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				v := mp.BG & 15
				if cs[int(c)*8+y]&(0x80>>x) != 0 {
					v = k
				}
				px[(Y+y)*320+X+x] = v
			}
		}
	}
}

// dialogSample: the text shown in the previews.
func (a *App) dialogSample() string {
	e := a.ge
	if e.storyN < len(e.p.Story) && e.p.Story[e.storyN] != "" {
		return e.p.Story[e.storyN]
	}
	return T("THIS IS HOW A DIALOG LOOKS IN THE GAME.")
}

// dialogPanel: place, size, frame and colours of the box.
func (a *App) dialogPanel(x, y, w int) int {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	d := &p.Dialog
	// the preview
	p.Map.BG = p.BG // (the map shows the background of the game)
	px := a.roomPixels(p, p.Map, e.section)
	a.dialogOver(px, p, p.Map, a.dialogSample())
	h := w * 200 / 320
	pal := a.pal.Colors
	for yy := 0; yy < h; yy++ {
		for xx := 0; xx < w; xx++ {
			m.Fill(gfx.Rect{X: x + xx, Y: y + yy, W: 1, H: 1}, pal[px[yy*200/h*320+xx*320/w]&15])
		}
	}
	m.Frame(gfx.Rect{X: x, Y: y, W: w, H: h}.Inset(-1), th.Border)
	u.mark("ge_dlgprev", gfx.Rect{X: x, Y: y, W: w, H: h})
	y += h + 6
	if v := u.Checkbox("ge_dlgshow", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Show it large on the screen (F3)", e.showDlg); v != e.showDlg {
		e.showDlg = v
		if v {
			e.view, e.tool = 1, geHUDChar
		}
	}
	y += 26
	bw := (w - 4) / 2
	fw, fh := game.FieldSize(p.HUD.Pos)
	num := func(id, label string, v, lo, hi int) int {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, label, th.Text)
		nv := u.Spinner(id, gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, v, lo, hi, 1, "")
		y += 26
		return nv
	}
	if p.Scrolls() {
		y = a.panelText(x, y, w, "With soft scrolling the box is always in the middle, 37 × 7 characters.", true) + 4
	} else {
		y = a.panelText(x, y, w, "Where:", false)
		for i, n := range game.DlgPlaceNames {
			if u.ButtonEx("ge_dlgp"+itoa(i), gfx.Rect{X: x + i%2*(bw+4), Y: y + i/2*24, W: bw, H: 22}, n, d.Pos == i, true) && d.Pos != i {
				px, py := p.DialogAt()
				e.push()
				d = &e.p.Dialog
				d.Pos = i
				if i == game.DlgFree { // it starts where the box is
					d.X, d.Y = px, py
				}
			}
		}
		y += (game.DlgPlaces+1)/2*24 + 4
		p = e.p
		if d.Pos == game.DlgFree {
			nx, ny := num("ge_dlgx", "Column", d.X, 0, fw-d.W), num("ge_dlgy", "Row", d.Y, 0, fh-d.H)
			if nx != d.X || ny != d.Y {
				e.push()
				d = &e.p.Dialog
				d.X, d.Y = nx, ny
			}
		}
		nw, nh := num("ge_dlgw", "Width", d.W, game.DlgMinW, fw), num("ge_dlgh", "Height", d.H, game.DlgMinH, min(game.DlgMaxH, fh))
		if nw != d.W || nh != d.H {
			e.push()
			d = &e.p.Dialog
			d.Resize(nw, nh)
			d.X, d.Y = clampI(d.X, 0, fw-nw), clampI(d.Y, 0, fh-nh)
		}
	}
	box := p.Box()
	tw, tl := box.TextSize()
	y = a.panelText(x, y, w, fmt.Sprintf(T("Room for %d lines of %d characters; longer texts get more pages (fire)."), tl, tw), true)
	for i, n := range []string{"Text from the left", "Text centred"} {
		if u.ButtonEx("ge_dlga"+itoa(i), gfx.Rect{X: x + i*(bw+4), Y: y, W: bw, H: 22}, n, d.Centre == (i == 1), true) && d.Centre != (i == 1) {
			e.push()
			d = &e.p.Dialog
			d.Centre = i == 1
		}
	}
	y += 30
	y = a.panelText(x, y, w, "Frame:", false)
	fc, tc := d.FrameColors()
	redraw := func(kind int, f, t byte) {
		e.push()
		d = &e.p.Dialog
		if kind != game.FrameOwn {
			d.SetFrame(kind, f, t)
			return
		}
		for i := range d.Colors { // painted: the edge and the inside
			X, Y := i%d.W, i/d.W
			if X == 0 || Y == 0 || X == d.W-1 || Y == d.H-1 {
				if f != fc {
					d.Colors[i] = f
				}
			} else if t != tc {
				d.Colors[i] = t
			}
		}
	}
	for i, n := range game.FrameNames {
		if u.ButtonEx("ge_dlgf"+itoa(i), gfx.Rect{X: x + i%2*(bw+4), Y: y + i/2*24, W: bw, H: 22}, n, d.Frame == i, true) && d.Frame != i {
			redraw(i, fc, tc)
		}
	}
	y += (game.FrameKinds+1)/2*24 + 4
	if u.ButtonEx("ge_dlgpaint", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Paint the frame in the PETSCII editor …", d.Frame == game.FrameOwn, true) {
		a.later(func() { a.openPetArea(true) })
	}
	u.Tip("ge_dlgpaint", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Every cell of the box with any C64 character and colour. The text takes the colour of the cells it is in; reversed spaces inside make a filled box.")
	y += 30
	pick := func(id, label string, cur byte, set func(byte)) {
		y = a.panelText(x, y, w, label, true)
		if p.Map.Multi {
			y += a.mapSwatches(id, x, y, w, 8, int(cur&7), func(v int) { set(byte(v)) }) + 2
		} else {
			y += a.toolPalette(id, x, y, w, int(cur), func(v int) { set(byte(v)) }) + 4
		}
	}
	pick("ge_dlgfc", "Colour of the frame:", fc, func(v byte) { redraw(d.Frame, v, tc) })
	pick("ge_dlgtc", "Colour of the text:", tc, func(v byte) { redraw(d.Frame, fc, v) })
	return y + 4
}

// --- the letters of the game ----------------------------------------------------------------------

var sysCS struct {
	font [charmap.FontChars][8]byte
	cs   []byte
}

// gameSysCharset: the characters of the HUD and the dialogs, with the letters of the game.
func (a *App) gameSysCharset() []byte {
	mp := a.ge.p.Map
	if len(mp.Chars) < charmap.FontChars {
		return a.ge.p.SysCharset()
	}
	if f := [charmap.FontChars][8]byte(mp.Chars[:charmap.FontChars]); sysCS.cs == nil || f != sysCS.font {
		sysCS.font, sysCS.cs = f, a.ge.p.SysCharset()
	}
	return sysCS.cs
}
