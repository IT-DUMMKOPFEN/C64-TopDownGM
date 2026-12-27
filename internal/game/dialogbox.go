package game

import (
	"fmt"
	"strings"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/charmap"
)

// Where the box of the dialogs is in the play field.
const (
	DlgCentre = iota
	DlgTop
	DlgBottom
	DlgTopLeft
	DlgTopRight
	DlgBottomLeft
	DlgBottomRight
	DlgFree // at X, Y
	DlgPlaces
)

var DlgPlaceNames = [DlgPlaces]string{"In the middle", "Top, centred", "Bottom, centred", "Top left", "Top right", "Bottom left", "Bottom right", "Free position"}

// The ready-made frames.
const (
	FrameThin = iota
	FrameRound
	FrameThick
	FrameBlock
	FramePattern
	FrameStars
	FrameFilled
	FrameNone
	FrameKinds
	FrameOwn = -1 // painted
)

var FrameNames = [FrameKinds]string{"Thin line", "Round corners", "Thick line", "Blocks", "Pattern", "Stars", "Filled box", "No frame"}

// corner, top, corner, left, inside, right, corner, bottom, corner (screen codes)
var frameChars = [FrameKinds][9]byte{
	{0x70, 0x40, 0x6e, 0x5d, 32, 0x5d, 0x6d, 0x40, 0x7d},
	{0x55, 0x40, 0x49, 0x5d, 32, 0x5d, 0x4a, 0x40, 0x4b},
	{0x6c, 0x62, 0x7b, 0xe1, 32, 0x61, 0x7c, 0xe2, 0x7e},
	{0xa0, 0xa0, 0xa0, 0xa0, 32, 0xa0, 0xa0, 0xa0, 0xa0},
	{0x66, 0x66, 0x66, 0x66, 32, 0x66, 0x66, 0x66, 0x66},
	{0x2a, 0x2a, 0x2a, 0x2a, 32, 0x2a, 0x2a, 0x2a, 0x2a},
	{0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0, 0xa0},
	{32, 32, 32, 32, 32, 32, 32, 32, 32},
}

// Smallest and highest box.
const (
	DlgMinW, DlgMinH = 14, 4
	DlgMaxH          = 16
)

// DialogBox: the box of the dialogs: its frame is painted like the HUD, with C64 letters and graphics.
type DialogBox struct {
	Pos    int    `json:"pos"`
	X      int    `json:"x"` // (DlgFree) in the play field
	Y      int    `json:"y"`
	W      int    `json:"w"`
	H      int    `json:"h"`
	Centre bool   `json:"centre,omitempty"` // the lines of the text are centred
	Frame  int    `json:"frame"`            // the ready-made frame, FrameOwn: painted
	Chars  []byte `json:"chars"`            // w × h
	Colors []byte `json:"colors"`
}

// SetFrame draws a ready-made frame; the text takes the colour of the inside.
func (d *DialogBox) SetFrame(kind int, frame, text byte) {
	d.Frame = clamp(kind, 0, FrameKinds-1)
	d.Chars, d.Colors = make([]byte, d.W*d.H), make([]byte, d.W*d.H)
	third := func(i, n int) int {
		switch i {
		case 0:
			return 0
		case n - 1:
			return 2
		}
		return 1
	}
	for y := 0; y < d.H; y++ {
		for x := 0; x < d.W; x++ {
			k := third(y, d.H)*3 + third(x, d.W)
			d.Chars[y*d.W+x], d.Colors[y*d.W+x] = frameChars[d.Frame][k], frame&15
			if k == 4 {
				d.Colors[y*d.W+x] = text & 15
			}
		}
	}
}

// FrameColors: the colours of the frame and of the text (of the first cells).
func (d *DialogBox) FrameColors() (frame, text byte) {
	if len(d.Colors) != d.W*d.H || d.W < DlgMinW || d.H < DlgMinH {
		return 1, 1
	}
	return d.Colors[0] & 15, d.Colors[d.W+2] & 15
}

// Resize changes the size: a ready-made frame is drawn again, a painted one keeps its edges and
// grows or shrinks in the middle.
func (d *DialogBox) Resize(w, h int) {
	if w == d.W && h == d.H {
		return
	}
	f, t := d.FrameColors()
	old := *d
	d.W, d.H = w, h
	if old.Frame != FrameOwn {
		d.SetFrame(old.Frame, f, t)
		return
	}
	d.Chars, d.Colors = make([]byte, w*h), make([]byte, w*h)
	from := func(i, n, o int) int {
		if i < n/2 {
			return min(i, (o-1)/2)
		}
		return max(o-(n-i), o/2)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := from(y, h, old.H)*old.W + from(x, w, old.W)
			d.Chars[y*w+x], d.Colors[y*w+x] = old.Chars[i], old.Colors[i]
		}
	}
}

// fixDialog makes the box fit the play field (old games get the thin frame).
func (p *Project) fixDialog() {
	fw, fh := FieldSize(p.HUD.Pos)
	d := &p.Dialog
	if d.W == 0 || len(d.Chars) != d.W*d.H || len(d.Colors) != d.W*d.H {
		*d = DialogBox{Pos: d.Pos, W: min(38, fw-2), H: 7}
		d.SetFrame(FrameThin, 1, 1)
	}
	d.Pos = clamp(d.Pos, 0, DlgPlaces-1)
	d.Resize(clamp(d.W, DlgMinW, fw), clamp(d.H, DlgMinH, min(DlgMaxH, fh)))
	d.X, d.Y = clamp(d.X, 0, fw-d.W), clamp(d.Y, 0, fh-d.H)
}

// DialogAt: the top left cell of the box in the play field.
func (p *Project) DialogAt() (int, int) {
	if p.Scrolls() {
		return 1, 7
	}
	fw, fh := FieldSize(p.HUD.Pos)
	d := &p.Dialog
	x, y := (fw-d.W)/2, (fh-d.H)/2
	const edge = 1
	left, right := min(edge, fw-d.W), max(fw-d.W-edge, 0)
	top, bottom := min(edge, fh-d.H), max(fh-d.H-edge, 0)
	switch d.Pos {
	case DlgTop:
		y = top
	case DlgBottom:
		y = bottom
	case DlgTopLeft:
		x, y = left, top
	case DlgTopRight:
		x, y = right, top
	case DlgBottomLeft:
		x, y = left, bottom
	case DlgBottomRight:
		x, y = right, bottom
	case DlgFree:
		x, y = d.X, d.Y
	}
	return x, y
}

// box: the box as the game shows it: with soft scrolling it is always 37 × 7, in the middle.
func (p *Project) box() *DialogBox {
	d := p.Dialog
	if p.Scrolls() {
		d.Resize(37, 7)
	}
	return &d
}

// Box: the same for the editor.
func (p *Project) Box() DialogBox { return *p.box() }

// TextSize: the characters of a line and the lines of a page.
func (d *DialogBox) TextSize() (int, int) { return d.W - 4, d.H - 2 }

// Inverse: the inside of the box is filled: the text is dark on the colour.
func (d *DialogBox) Inverse() bool {
	n := 0
	for y := 1; y < d.H-1; y++ {
		for x := 2; x < d.W-2; x++ {
			if d.Chars[y*d.W+x] == 0xa0 {
				n++
			}
		}
	}
	return n*2 > (d.W-4)*(d.H-2)
}

// DialogPage: the first page of a text as the box shows it (w × h screen codes).
func (p *Project) DialogPage(text string) []byte {
	d := p.box()
	out := append([]byte(nil), d.Chars...)
	b := d.dialogBytes(text)
	inv := byte(0)
	if d.Inverse() {
		inv = 0x80
	}
	for y := 1; len(b) > 0 && b[0] < 0xfe; y++ {
		n := int(b[0])
		for i, c := range b[1 : 1+n] {
			out[y*d.W+2+i] = c | inv
		}
		b = b[1+n:]
	}
	if _, q := splitQuestion(text); q && len(b) > 0 && b[0] == 0xfe { // on the last page
		a, w := d.answers()
		for i, c := range a {
			out[(d.H-2)*d.W+(d.W-w)/2+i] = c | inv
		}
		out[(d.H-2)*d.W+(d.W-w)/2] = 0x3e | inv
	}
	return out
}

// answers: the line of the answers of a question ("  YES   NO": the marker goes in front) and its width.
func (d *DialogBox) answers() ([]byte, int) {
	w := min(20, d.W-4)
	b := []byte(strings.Repeat(" ", w))
	copy(b[2:], screenCodes("YES"))
	copy(b[w-3:], screenCodes(" NO"))
	copy(b[w-2:], screenCodes("NO"))
	return b, w
}

// letter: a character of the C64 (upper case and graphics).
func letter(c int) (g [8]byte) {
	copy(g[:], c64.CharsetUpper[c*8:c*8+8])
	return g
}

// ReserveFont makes the characters 0..63 of a map the letters of the game (see charmap).
func ReserveFont(m *charmap.Project) map[uint16]uint16 { return m.ReserveFont(letter) }

// ResetFont gives the letters the pixels of the C64 font again.
func ResetFont(m *charmap.Project) {
	for c := 0; c < charmap.FontChars && c < m.N(); c++ {
		m.Chars[c] = letter(c)
	}
}

// reserveFont does it for a game: everything that names a character follows.
func (p *Project) reserveFont() {
	var also []uint16
	for _, c := range []byte{p.EnergyChar, p.LifeChar, p.DoorChar} {
		also = append(also, uint16(c))
	}
	if p.HUD.Pos >= HUDRight {
		for _, c := range p.HUD.Chars {
			also = append(also, uint16(c))
		}
	}
	moved := p.Map.ReserveFont(letter, also...)
	to := func(c *byte) {
		if n, ok := moved[uint16(*c)]; ok && n < 256 {
			*c = byte(n)
		}
	}
	to(&p.EnergyChar)
	to(&p.LifeChar)
	to(&p.DoorChar)
	if p.HUD.Pos >= HUDRight {
		for i := range p.HUD.Chars {
			to(&p.HUD.Chars[i])
		}
	}
}

// --- in the game ---------------------------------------------------------------------------------

// dialogSet finds the characters the dialogs need. When the set of the map has room for them the box
// lies over the room and the room shows beside it; else its lines switch to the C64 letters and the
// cells beside the box are empty.
func (g *gen) dialogSet() {
	p := g.p
	d := p.box()
	need := map[byte]bool{0x3e: true, 32: true}
	if d.Inverse() {
		g.dlgInv = 0x80
	}
	for _, t := range p.Story {
		for b := d.dialogBytes(t); len(b) > 0; {
			if b[0] >= 0xfe {
				b = b[1:]
				continue
			}
			for _, c := range b[1 : 1+int(b[0])] {
				need[c] = true
			}
			b = b[1+int(b[0]):]
		}
	}
	a, _ := d.answers()
	for _, c := range a {
		need[c] = true
	}
	all := map[byte]bool{}
	for c := range need {
		all[c|g.dlgInv] = true
	}
	for _, c := range d.Chars {
		all[c] = true
	}
	first := len(g.chars)
	if p.HUD.Pos >= HUDRight {
		first += 22
	}
	if first+len(all) > 256 {
		return
	}
	g.dlgCode = map[byte]byte{}
	for c := 0; c < 256; c++ {
		if all[byte(c)] {
			g.dlgCode[byte(c)] = byte(first + len(g.dlgChars))
			g.dlgChars = append(g.dlgChars, byte(c))
		}
	}
	g.dlgFirst = first
}

// dlgChar: the character of the game for a character of a dialog.
func (g *gen) dlgChar(c byte) int {
	if g.dlgCode != nil {
		return int(g.dlgCode[c])
	}
	return int(c)
}

// dlgText: the bytes of a dialog with the characters of the game.
func (g *gen) dlgText(t string) []int {
	b := g.p.box().dialogBytes(t)
	out := make([]int, 0, len(b))
	for i := 0; i < len(b); {
		out = append(out, int(b[i]))
		if b[i] >= 0xfe {
			i++
			continue
		}
		n := int(b[i])
		for _, c := range b[i+1 : i+1+n] {
			out = append(out, g.dlgChar(c|g.dlgInv))
		}
		i += 1 + n
	}
	return out
}

// dialogConsts: the constants of the box.
func (g *gen) dialogConsts(w func(string, ...any)) {
	d := g.p.box()
	fox, foy := FieldOrigin(g.p.HUD.Pos)
	x, y := g.p.DialogAt()
	_, aw := d.answers()
	w("BOXR0    = %d", foy+y)
	w("BOXX     = %d", fox+x)
	w("BOXW     = %d", d.W)
	w("BOXH     = %d", d.H)
	w("BOXLINE0 = %d", 50+8*(foy+y))
	w("BOXLINE1 = %d", 50+8*(foy+y+d.H))
	w("ANSX     = %d", fox+x+(d.W-aw)/2)
	w("ANSW     = %d", aw)
	w("ANSNO    = %d", aw-4)
	w("ANSMARK  = %d", g.dlgChar(0x3e|g.dlgInv))
	if g.dlgCode == nil {
		if g.p.HUD.Pos == HUDBottom && y+d.H == g.fh { // the HUD follows
			w("D18DEND  = D18SYS")
		} else {
			w("D18DEND  = D18FIELD")
		}
	}
}

// dialogData: the frame as runs (count, character, colour) row by row, and the line of the answers.
func (g *gen) dialogData(w func(string, ...any)) {
	d := g.p.box()
	var runs []int
	for y := 0; y < d.H; y++ {
		for x := 0; x < d.W; {
			i := y*d.W + x
			n := 1
			for x+n < d.W && d.Chars[i+n] == d.Chars[i] && d.Colors[i+n] == d.Colors[i] {
				n++
			}
			col := int(d.Colors[i] & 15)
			if g.p.Map.Multi { // (from 8 on a character is multicolour)
				col &= 7
			}
			runs = append(runs, n, g.dlgChar(d.Chars[i]), col)
			x += n
		}
	}
	w("%s", strings.TrimRight(byteList("dlgfr", runs), "\n"))
	a, _ := d.answers()
	var l []string
	for _, c := range a {
		l = append(l, fmt.Sprint(g.dlgChar(c|g.dlgInv)))
	}
	w("dlgans  !byte %s", strings.Join(l, ","))
}
