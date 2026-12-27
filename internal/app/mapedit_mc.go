package app

import (
	"fmt"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/charmap"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/gfx"
)

// --- Map editor: the character with its pixel editor and colours ----------------------------------

// mapIconBtn: a small button with an icon.
func (a *App) mapIconBtn(id string, r gfx.Rect, icon, tip string, enabled bool) bool {
	u := &a.ui
	c := u.ButtonEx(id, r, "", false, enabled)
	fg := a.th.Text
	if !enabled {
		fg = a.th.TextDim
	}
	drawIcon(a.img, icon, r.X+(r.W-16)/2, r.Y+(r.H-16)/2, fg, a.th.Accent)
	u.Tip(id, r, tip)
	return c && enabled
}

// mapSwatches: n colours in one row (from colour 0); returns the height.
func (a *App) mapSwatches(id string, x, y, w, n, cur int, pick func(int)) int {
	u := &a.ui
	m := a.img
	sw := w / n
	for i := 0; i < n; i++ {
		br := gfx.Rect{X: x + i*sw, Y: y, W: sw - 2, H: 18}
		m.Fill(br, a.pal.Colors[i])
		m.Frame(br, a.th.BtnBorder)
		if cur == i {
			m.Frame(br.Inset(-1), a.th.Accent)
			m.Frame(br.Inset(-2), a.th.Accent)
		}
		if c, _ := u.press(id+itoa(i), br, 0); c {
			pick(i)
		}
		u.Tip(id+itoa(i), br, c64.ColorNames[i])
	}
	return 24
}

// mapCharSection: the character with its pixel editor, its colour and its animation.
func (a *App) mapCharSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	pal := a.pal.Colors
	p := e.p
	in := &a.in
	c := e.ch
	mc := p.IsMC(c)
	// title line
	mode := "Hires"
	if mc {
		mode = "Multicolour"
	}
	m.Text(font.UI, x, y+2, fmt.Sprintf("$%s  (%d)  ·  %s", mapHex(p, int(c)), c, T(mode)), th.Text)
	y += 20
	// the pixel editor: 8 × 8 cells (multicolour: 4 wide pixels)
	cs := clampI((w-64)/8, 8, 20)
	gr := gfx.Rect{X: x, Y: y, W: 8 * cs, H: 8 * cs}
	u.mark("mp_pix", gr)
	for yy := 0; yy < 8; yy++ {
		for xx := 0; xx < 8; xx++ {
			m.Fill(gfx.Rect{X: x + xx*cs, Y: y + yy*cs, W: cs, H: cs}, pal[p.CharPixel(c, xx, yy)])
		}
	}
	for i := 1; i < 8; i++ {
		al := 50
		if mc && i%2 == 1 {
			al = 0
		}
		if al > 0 {
			for yy := gr.Y; yy < gr.Bottom(); yy++ {
				m.BlendPix(x+i*cs, yy, 0x808080, al)
			}
		}
		for xx := gr.X; xx < gr.Right(); xx++ {
			m.BlendPix(xx, y+i*cs, 0x808080, 50)
		}
	}
	m.Frame(gr.Inset(-1), th.Border)
	e.ceGrid = gr
	if !u.blocked {
		hov := u.hover(gr)
		px, py := (in.MX-x)/cs, (in.MY-y)/cs
		if hov && (in.Pressed[0] || in.Pressed[1]) {
			e.push()
			e.cePaint = true
			e.cePen = 0
			if in.Pressed[0] {
				e.cePen = 1
				if mc {
					e.cePen = e.pen
				}
			}
		}
		if e.cePaint {
			if !in.Down[0] && !in.Down[1] {
				e.cePaint = false
			} else if hov {
				if in.Pressed[0] || in.Pressed[1] {
					e.ceLX, e.ceLY = px, py
				}
				forLine(e.ceLX, e.ceLY, px, py, func(qx, qy int) { p.SetPen(c, qx, qy, e.cePen) })
				e.ceLX, e.ceLY = px, py
			}
		}
		if hov {
			if mc {
				m.Frame(gfx.Rect{X: x + px&^1*cs, Y: y + py*cs, W: 2 * cs, H: cs}, 0xFFFFFF)
			} else {
				m.Frame(gfx.Rect{X: x + px*cs, Y: y + py*cs, W: cs, H: cs}, 0xFFFFFF)
			}
		}
	}
	// tools beside the editor
	bx := gr.Right() + 8
	bw := w - (bx - x)
	if bw >= 52 {
		b2 := (bw - 4) / 2
		row := func(i int) gfx.Rect { return gfx.Rect{X: bx, Y: y + i*26, W: b2, H: 22} }
		row2 := func(i int) gfx.Rect { return gfx.Rect{X: bx + b2 + 4, Y: y + i*26, W: b2, H: 22} }
		edit := func(f func(ch *[8]byte)) {
			e.push()
			f(&p.Chars[c])
		}
		if a.mapIconBtn("mp_cfx", row(0), "flipx", T("Mirror left ↔ right"), true) {
			edit(func(ch *[8]byte) { charmap.FlipH(ch, mc) })
		}
		if a.mapIconBtn("mp_cfy", row2(0), "flipy", T("Mirror top ↕ bottom"), true) {
			edit(charmap.FlipV)
		}
		if a.mapIconBtn("mp_crot", row(1), "rotate", T("Turn by 90° (hires characters only)"), !mc) {
			edit(charmap.Rotate)
		}
		if a.mapIconBtn("mp_cinv", row2(1), "invert", T("Invert (multicolour: pens 0 ↔ 3 and 1 ↔ 2)"), true) {
			edit(charmap.Invert)
		}
		shifts := []struct {
			id, label string
			dx, dy    int
			r         gfx.Rect
		}{{"mp_csl", "←", -1, 0, row(2)}, {"mp_csr", "→", 1, 0, row2(2)}, {"mp_csu", "↑", 0, -1, row(3)}, {"mp_csd", "↓", 0, 1, row2(3)}}
		for _, s := range shifts {
			if u.Button(s.id, s.r, s.label) {
				edit(func(ch *[8]byte) { charmap.Shift(ch, s.dx, s.dy, mc) })
			}
			u.Tip(s.id, s.r, "Shift the pixels (around the edge)")
		}
	}
	y += max(gr.H, 4*26) + 6
	b3 := (w - 8) / 3
	cr := func(i int) gfx.Rect { return gfx.Rect{X: x + i*(b3+4), Y: y, W: b3, H: 22} }
	if u.Button("mp_ccpy", cr(0), "Copy") {
		cp := p.Chars[c]
		e.charClip, e.charClipC = &cp, p.Colors[c]
	}
	u.Tip("mp_ccpy", cr(0), "Copy the pixels and the colour of the character")
	if u.ButtonEx("mp_cpst", cr(1), "Paste", false, e.charClip != nil) && e.charClip != nil {
		e.push()
		p.Chars[c], p.Colors[c] = *e.charClip, e.charClipC
	}
	if u.Button("mp_cclr", cr(2), "Clear") {
		e.push()
		p.Chars[c] = [8]byte{}
	}
	y += 28
	if c < charmap.FontChars {
		y = a.panelText(x, y, w, "A letter of the game font (HUD, dialogs, titles).", true) + 2
	}
	// colour
	setCol := func(v byte) {
		if p.Colors[c] != v {
			e.push()
			p.Colors[c] = v
		}
	}
	if e.mc {
		on := u.Checkbox("mp_cmc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Multicolour character", mc)
		u.Tip("mp_cmc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Colour 8–15 in the colour RAM: pairs of pixels in four colours. Off: a hires character in colour 0–7")
		if on != mc {
			setCol(p.Colors[c] ^ 8)
		}
		y += 24
		y = a.panelText(x, y, w, "Colour of this character (0–7, everywhere on the map):", true)
		y += a.mapSwatches("mp_ccol8", x, y, w, 8, int(p.Colors[c]&7), func(v int) { setCol(p.Colors[c]&8 | byte(v)) })
		if mc {
			y = a.panelText(x, y, w, "Pen for the left button (right button: background):", true)
			pens := []struct {
				label string
				col   byte
				tip   string
			}{{"BG", p.BG, "Background ($D021) – pixel pair 00"}, {"MC1", p.MC1, "Multicolour 1 ($D022) – pixel pair 01"},
				{"MC2", p.MC2, "Multicolour 2 ($D023) – pixel pair 10"}, {"Char", p.Colors[c] & 7, "Colour of the character (colour RAM) – pixel pair 11"}}
			pw := w / 4
			for i, pn := range pens {
				r := gfx.Rect{X: x + i*pw, Y: y, W: pw - 3, H: 34}
				m.Fill(gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: 18}, pal[pn.col&15])
				m.Frame(gfx.Rect{X: r.X, Y: r.Y, W: r.W, H: 18}, th.BtnBorder)
				m.TextC(font.UI, gfx.Rect{X: r.X, Y: r.Y + 18, W: r.W, H: 16}, pn.label, th.Text)
				if e.pen == i {
					m.Frame(r.Inset(-1), th.Accent)
					m.Frame(r.Inset(-2), th.Accent)
				}
				if cl, _ := u.press("mp_pen"+itoa(i), r, 0); cl {
					e.pen = i
				}
				u.Tip("mp_pen"+itoa(i), r, T(pn.tip))
			}
			y += 42
		}
	} else {
		y = a.panelText(x, y, w, "Colour of this character (everywhere on the map):", true)
		y += a.toolPalette("mp_ccol", x, y, w, int(p.Colors[c]&15), func(v int) { setCol(byte(v)) }) + 4
	}
	return a.mapAnimSection(x, y+4, w)
}

// mapAnimSection: the character can be animated – it shows the pixels of the next characters
// one after the other (the game does this too).
func (a *App) mapAnimSection(x, y, w int) int {
	e := a.mp
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	c := e.ch
	idx := -1
	for i, an := range p.Anims {
		if an.Base == c {
			idx = i
		}
	}
	if idx < 0 {
		if in := p.AnimOf(c); in != nil {
			return a.panelText(x, y, w, fmt.Sprintf(T("A frame of the animation of character $%02X."), in.Base), true) + 4
		}
	}
	frames, speed := 1, 8
	if idx >= 0 {
		frames, speed = p.Anims[idx].Count, p.Anims[idx].Speed
	}
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Animation", th.Text)
	nf := u.Spinner("mp_anf", gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, frames, 1, 8, 1, "")
	u.Tip("mp_anf", gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, "Frames: this character and the ones after it in the set (1 = no animation)")
	y += 26
	ns := speed
	if frames > 1 {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Frames per picture", th.Text)
		ns = u.Spinner("mp_ans", gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, speed, 1, 50, 1, "")
		u.Tip("mp_ans", gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}, "How long each frame shows (50 = one second)")
		y += 26
		// preview
		fr := p.AnimFrame(c, int(a.now/20))
		a.mapGlyph(x, y, 3, fr)
		m.Frame(gfx.Rect{X: x - 1, Y: y - 1, W: 26, H: 26}, th.Border)
		y = a.panelText(x+32, y, w-32, fmt.Sprintf(T("Frames $%02X–$%02X"), c, int(c)+frames-1), true)
		y = max(y, y+4)
		y += 8
	}
	if nf != frames || ns != speed {
		e.push()
		nf = min(nf, p.N()-int(c))
		switch {
		case idx >= 0 && nf <= 1:
			p.Anims = append(p.Anims[:idx], p.Anims[idx+1:]...)
		case idx >= 0:
			p.Anims[idx].Count, p.Anims[idx].Speed = nf, ns
		case nf > 1:
			p.Anims = append(p.Anims, charmap.Anim{Base: c, Count: nf, Speed: ns})
		}
	}
	return y + 4
}
