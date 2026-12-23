package game

import (
	"fmt"
	"strings"
)

// scrollConsts: the constants of the scrolling; the first row of the dialog box.
func (g *gen) scrollConsts(w func(string, ...any)) int {
	p := g.p
	bot := p.HUD.Pos == HUDBottom
	srow0, ftop, cyoff, fend, hudoff := 5, 99, 1, 247, 0
	spymin, spymax, musl := 90, 246, 106
	if bot {
		srow0, ftop, cyoff, fend, hudoff = 0, 55, 0, 201, 800
		spymin, spymax, musl = 33, 180, 60
	}
	d16mc := 0
	if p.Map.Multi {
		d16mc = 0x10
	}
	for _, c := range []struct {
		n string
		v int
	}{{"SROW0", srow0}, {"FTOP", ftop}, {"CYOFF", cyoff}, {"FEND", fend}, {"SPLAST", fend - 2}, {"BANDL", 88},
		{"MUSL", musl}, {"SPYMIN", spymin}, {"SPYMAX", spymax}, {"HUDOFF", hudoff}, {"D16MC", d16mc},
		{"VIEWW", 304}, {"VIEWH", 148}, {"DZL", 120}, {"DZR", 184}, {"DZT", 58}, {"DZB", 90}, {"CAMSTEP", 4},
		{"BBROWS", 5}, {"BGBYTES", 64}, {"EMPTY", int(g.loc(p.Map.Empty))}} {
		w("%-8s = %d", c.n, c.v)
	}
	return srow0 + 7
}

// scrollCode: the tables of the window and the bodies of the colour move.
func (g *gen) scrollCode() string {
	p := g.p
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	put := func(name string, v []int) { w("%s", strings.TrimRight(byteList(name, v), "\n")) }
	srow0 := 5
	if p.HUD.Pos == HUDBottom {
		srow0 = 0
	}
	w("\n; ---- tables of the scrolling ----")
	var cl, ch, fl, fh []int
	for i := 0; i < 9; i++ {
		a := scrollSlots + i*1600
		cl, ch = append(cl, a&255), append(ch, a>>8)
		fl, fh = append(fl, (a+800)&255), append(fh, (a+800)>>8)
	}
	put("slotcl", cl)
	put("slotch", ch)
	put("slotfl", fl)
	put("slotfh", fh)
	var cd, cm, rd, rm []int
	for c := 0; c < 120; c++ {
		cd, cm = append(cd, c/40), append(cm, c%40)
	}
	for r := 0; r < 60; r++ {
		rd, rm = append(rd, r/20), append(rm, r%20)
	}
	put("wcdiv", cd)
	put("wcmod", cm)
	put("wrdiv", rd)
	put("wrmod", rm)
	var rr []int
	for y := 0; y < g.nsy; y++ {
		rr = append(rr, y*g.nsx)
	}
	put("roomrow", rr)
	var crl, crh []int
	for r := 0; r < 20; r++ {
		a := 0xd800 + (srow0+r)*40
		crl, crh = append(crl, a&255), append(crh, a>>8)
	}
	put("ccrl", crl)
	put("ccrh", crh)
	// the colour move: all columns of the loop, 20 rows each; the sources are patched.
	// a: columns ascending (0..37), b / d: columns descending (38..0 or ..1), rows ascending /
	// descending. Column 39 is never seen (38 columns).
	body := func(name string, rows []int, asc bool) {
		w("%s", name)
		for i, r := range rows {
			a := 0xd800 + (srow0+r)*40
			w("%s%-3d lda $%04x,x", name, i, a)
			w("        sta $%04x,x", a)
		}
		if asc {
			w("        inx")
			w("        cpx #38")
			w("        bne %s", name)
		} else {
			w("        dex")
			w("%send cpx #$ff", name)
			w("        bne %s", name)
		}
		w("        rts")
		// the sources of the rows: + (zt0, zt1)
		w("%sp", name)
		for i, r := range rows {
			a := 0xd800 + (srow0+r)*40
			w("        lda #<$%04x", a)
			w("        clc")
			w("        adc zt0")
			w("        sta %s%d+1", name, i)
			w("        lda #>$%04x", a)
			w("        adc zt1")
			w("        sta %s%d+2", name, i)
		}
		w("        rts")
	}
	asc, desc := make([]int, 20), make([]int, 20)
	for i := range asc {
		asc[i], desc[i] = i, 19-i
	}
	body("csbodya", asc, true)
	body("csbodyb", asc, false)
	body("csbodyd", desc, false)
	// the new column (y = 0 or 39) from the characters of screen A or B
	for _, scr := range []int{0xc000, 0xc400} {
		w("cedge%x", scr>>8&0xff)
		for r := 0; r < 20; r++ {
			w("        ldx $%04x,y", scr+(srow0+r)*40)
			w("        lda colt,x")
			w("        sta $%04x,y", 0xd800+(srow0+r)*40)
		}
		w("        rts")
	}
	sb.WriteString(g.charShiftCode())
	return sb.String()
}

// scrollEdges: closed edges of a room are walls in its border cells (scrolling).
func (g *gen) scrollEdges(s int, flags []byte) {
	p := g.p
	if !p.Scrolls() || s >= len(p.Edges) {
		return
	}
	e := p.Edges[s]
	for x := 0; x < g.fw; x++ {
		if e&1 != 0 {
			flags[x] |= 1
		}
		if e&4 != 0 {
			flags[(g.fh-1)*g.fw+x] |= 1
		}
	}
	for y := 0; y < g.fh; y++ {
		if e&8 != 0 {
			flags[y*g.fw] |= 1
		}
		if e&2 != 0 {
			flags[y*g.fw+g.fw-1] |= 1
		}
	}
}

func (g *gen) srow0() int {
	if g.p.HUD.Pos == HUDBottom {
		return 0
	}
	return 5
}

// charShiftCode: the back screen from the front one, moved by a character (see bgwork): columns
// x (descending, chunked by the end value), 20 rows; sources and destinations are patched.
func (g *gen) charShiftCode() string {
	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	w("chbody")
	for r := 0; r < 20; r++ {
		w("chs%-4d lda $c000,x", r)
		w("chd%-4d sta $c400,x", r)
	}
	w("        dex")
	w("chend   cpx #$ff")
	w("        bne chbody")
	w("        rts")
	var s, d []string
	for r := 0; r < 20; r++ {
		s = append(s, fmt.Sprintf("chs%d+1", r))
		d = append(d, fmt.Sprintf("chd%d+1", r))
	}
	_ = s
	_ = d
	// the patch: sources from (zt0, zt1) in steps of 40, destinations: the rows of the back screen
	// (zt2: 0 → $c000, 4 → $c400)
	w("chpatch2")
	for r := 0; r < 20; r++ {
		w("        lda zt0")
		w("        sta chs%d+1", r)
		w("        lda zt1")
		w("        sta chs%d+2", r)
		if r < 19 {
			w("        lda zt0")
			w("        clc")
			w("        adc #40")
			w("        sta zt0")
			w("        bcc +")
			w("        inc zt1")
			w("+")
		}
	}
	for r := 0; r < 20; r++ {
		w("        lda #>$%04x", 0xc000+(g.srow0()+r)*40)
		w("        clc")
		w("        adc zt2")
		w("        sta chd%d+2", r)
		w("        lda #<$%04x", 0xc000+(g.srow0()+r)*40)
		w("        sta chd%d+1", r)
	}
	w("        rts")
	return sb.String()
}
