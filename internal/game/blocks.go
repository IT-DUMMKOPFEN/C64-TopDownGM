package game

import (
	"fmt"
	"strings"

	"c64topdowngm/internal/charmap"
)

// MaxRoomBlocks: so many blocks of a room can change their picture.
const MaxRoomBlocks = 16

// blockAt: a block with several pictures on the map and what opens it when it is a door.
type blockAt struct {
	charmap.Placed
	ctl, a, b int // 0 by itself, 1 story (open from a, closed again from b), 2 gate a, 3 locked door a
}

// LivingBlocks: the blocks with several pictures in room (sx, sy).
func (p *Project) LivingBlocks(sx, sy int) []blockAt {
	return p.livingBlocks(p.Map.PlacedTiles(), sx, sy, nil)
}

func (p *Project) livingBlocks(placed []charmap.Placed, sx, sy int, pick map[[2]int]int) []blockAt {
	fw, fh := FieldSize(p.HUD.Pos)
	var out []blockAt
	for _, b := range placed {
		if b.X < sx*fw || b.Y < sy*fh || b.X+p.Map.TileW > (sx+1)*fw || b.Y+p.Map.TileH > (sy+1)*fh {
			continue
		}
		o := blockAt{Placed: b}
		if a := p.doorAction(b); a != nil {
			switch a.Kind {
			case ActDoor:
				o.ctl, o.a, o.b = 1, a.N, a.Until
			case ActGate:
				o.ctl, o.a = 2, clamp(a.N, 1, MaxSwitch)
			case ActLock:
				o.ctl, o.a = 3, pick[[2]int{a.X, a.Y}]
			}
		}
		out = append(out, o)
	}
	return out
}

// doorAction: the door, gate or locked door on a cell of a placed block (nil: none).
func (p *Project) doorAction(b charmap.Placed) *Action {
	for i := range p.Actions {
		a := &p.Actions[i]
		if (a.Kind == ActDoor || a.Kind == ActGate || a.Kind == ActLock) &&
			a.X >= b.X && a.Y >= b.Y && a.X < b.X+p.Map.TileW && a.Y < b.Y+p.Map.TileH {
			return a
		}
	}
	return nil
}

// DoorBlockAt: the placed door block over the cell (nil: none).
func (p *Project) DoorBlockAt(x, y int) *charmap.Placed {
	for _, b := range p.Map.PlacedTiles() {
		if p.Map.Info(b.Tile).Door && x >= b.X && y >= b.Y && x < b.X+p.Map.TileW && y < b.Y+p.Map.TileH {
			return &b
		}
	}
	return nil
}

// phaseFlags: the cell flags of the pictures of block k; 128: the same in all of them (the flags
// of the room stay).
func (p *Project) phaseFlags(k int) [][]byte {
	n := p.Map.Phases(k)
	door := p.Map.Info(k).Door
	out := make([][]byte, n)
	for i := range out {
		out[i] = make([]byte, p.Map.TileW*p.Map.TileH) // (walls are actions of the cells: only doors change them)
	}
	if door { // solid until it is open
		first := p.Map.Phase(k, 0).Cells
		for i := range out {
			for j := range out[i] {
				switch {
				case first[j] == p.Map.Empty:
				case i < n-1:
					out[i][j] = 1
				default:
					out[i][j] &^= 1
				}
			}
		}
	}
	for j := range out[0] {
		same := true
		for i := range out {
			same = same && out[i][j] == out[0][j]
		}
		if same {
			for i := range out {
				out[i][j] = 128
			}
		}
	}
	return out
}

// blockData: the blocks with several pictures that are on the map.
func (g *gen) blockData(w func(string, ...any), pick map[[2]int]int) {
	if len(g.placed) == 0 {
		return
	}
	p := g.p
	num := map[int]int{}
	var kinds []int
	for _, b := range g.placed {
		if _, ok := num[b.Tile]; !ok {
			num[b.Tile] = len(kinds)
			kinds = append(kinds, b.Tile)
		}
	}
	var lo, hi []string
	for s := 0; s < g.nsx*g.nsy; s++ {
		l := p.livingBlocks(g.placed, s%g.nsx, s/g.nsx, pick)
		if len(l) > MaxRoomBlocks {
			l = l[:MaxRoomBlocks]
		}
		d := []int{len(l)}
		for _, b := range l {
			d = append(d, b.X-s%g.nsx*g.fw, b.Y-s/g.nsx*g.fh, num[b.Tile], b.ctl, b.a, b.b)
		}
		w("bls%d", s)
		w("%s", strings.TrimRight(byteList("", d), "\n"))
		lo, hi = append(lo, fmt.Sprintf("<bls%d", s)), append(hi, fmt.Sprintf(">bls%d", s))
	}
	g.labelList(w, "bllo", lo)
	g.labelList(w, "blhi", hi)
	var n, door, sol []int
	lo, hi = nil, nil
	for i, k := range kinds {
		fl := p.phaseFlags(k)
		n = append(n, p.Map.Phases(k))
		door = append(door, map[bool]int{true: 1}[p.Map.Info(k).Door])
		solid := 0
		w("bdp%d", i)
		for f := range fl {
			w("        !word %d, bdd%d_%d", p.Map.Phase(k, f).Time, i, f)
		}
		for f := range fl {
			ph := p.Map.Phase(k, f)
			var d []int
			for j, c := range ph.Cells {
				d = append(d, int(g.loc(c)), int(p.Map.ColorOf(c, ph.Colors[j])), int(fl[f][j]))
				if fl[f][j]&5 != 0 && fl[f][j] != 128 {
					solid = 1
				}
			}
			w("bdd%d_%d", i, f)
			w("%s", strings.TrimRight(byteList("", d), "\n"))
		}
		sol = append(sol, solid)
		lo, hi = append(lo, fmt.Sprintf("<bdp%d", i)), append(hi, fmt.Sprintf(">bdp%d", i))
	}
	g.labelList(w, "bdpl", lo)
	g.labelList(w, "bdph", hi)
	w("%s", strings.TrimRight(byteList("bdn", n)+byteList("bddoor", door)+byteList("bdsol", sol), "\n"))
}

func (g *gen) labelList(w func(string, ...any), name string, v []string) {
	for i := 0; i < len(v); i += 16 {
		lbl := ""
		if i == 0 {
			lbl = name
		}
		w("%-8s!byte %s", lbl, strings.Join(v[i:min(i+16, len(v))], ","))
	}
}

// colorPlane: the colours of a room when cells have colours of their own (nil: none has one):
// runs, colour * 16 + length - 1, from right to left, row by row (the order of drawsec).
func (g *gen) colorPlane(sx, sy int) []byte {
	m := g.p.Map
	own := false
	for y := sy * g.fh; y < (sy+1)*g.fh; y++ {
		for x := sx * g.fw; x < (sx+1)*g.fw; x++ {
			c := m.CellColor(x, y)
			own = own || c != charmap.NoColor && m.ColorAt(x, y) != m.ColorOf(m.At(x, y), charmap.NoColor)
		}
	}
	if !own {
		return nil
	}
	var out []byte
	col, n := -1, 0
	flush := func() {
		if n > 0 {
			out = append(out, byte(max(col, 0)<<4|(n-1)))
		}
		n = 0
	}
	for y := sy * g.fh; y < (sy+1)*g.fh; y++ {
		for x := (sx+1)*g.fw - 1; x >= sx*g.fw; x-- {
			c := m.At(x, y)
			want := int(m.ColorAt(x, y))
			if int(c) < m.N() && m.Chars[c] == [8]byte{} {
				want = -1 // nothing to see: any colour
			}
			if n == 16 || n > 0 && want >= 0 && col >= 0 && want != col {
				flush()
				col = -1
			}
			if want >= 0 {
				col = want
			}
			n++
		}
	}
	flush()
	return out
}

// blockCode: blocks with several pictures (doors, steam …): bls: x, y, block, control, a, b.
const blockCode = `
!ifdef BLOCKS
; ---- blocks with several pictures ------------------------------------------------
blph    = $b320         ; picture shown; frames left (2 bytes); 1 / 255: a door opens / closes (16 each)
bltl    = $b330
blth    = $b340
bldir   = $b350
blcnt   = $b360         ; blocks of the room
blx     = $b361
blbud   = $b362         ; pictures that may still be drawn in this frame
blc     = $b363         ; the block being drawn: column, row, width and height left
blr     = $b364
blw     = $b365
blh     = $b366
blpt    = lzdst         ; its entry in the list of the room
bldat   = lzsrc         ; its picture

blroom  ldx secn
        lda bllo,x
        sta blpt
        lda blhi,x
        sta blpt+1
        ldy #0
        lda (blpt),y
        sta blcnt
        inc blpt
        bne +
        inc blpt+1
+       ldx #0
        stx blx
        rts
blnext  lda blpt
        clc
        adc #6
        sta blpt
        bcc +
        inc blpt+1
+       inc blx
        ldx blx
        cpx blcnt
        rts

; what a door wants to show: a = 0 (closed) or its last picture; c clear: it moves by itself
bltarget
        ldy #3
        lda (blpt),y
        bne +
        clc
        rts
+       cmp #2
        beq blgate
        bcs bllock
        iny                     ; story: open from a, closed again from b
        lda story
        cmp (blpt),y
        bcc blclosed
        iny
        lda (blpt),y
        beq blopen
        cmp story
        beq blclosed
        bcs blopen
blclosed
        lda #0
        sec
        rts
blgate  iny
        lda (blpt),y
        jsr swtest
        bne blopen
        beq blclosed
bllock  iny
        lda (blpt),y
        jsr isconsumed
        beq blclosed
blopen  ldy #2
        lda (blpt),y
        tay
        lda bdn,y
        sec
        sbc #1
        sec
        rts

; a new room: every block with its first picture, doors as they are now
blinit  jsr blroom
        cpx blcnt
        beq blx1
-       jsr bltarget
        bcs +
        lda #0
+       ldx blx
        sta blph,x
        lda #1
        sta bldir,x
        jsr bltime
        jsr blnext
        bne -
blx1    rts

; the picture of block blx: its entry (p0 + y), its time
blphase ldy #2
        lda (blpt),y
        tay
        lda bdpl,y
        sta p0
        lda bdph,y
        sta p0+1
        ldx blx
        lda blph,x
        asl
        asl
        tay
        rts
bltime  jsr blphase
        lda (p0),y
        sta bltl,x
        iny
        lda (p0),y
        sta blth,x
        rts

; all blocks of the room as they are now
blall   jsr blroom
        cpx blcnt
        beq +
-       jsr bldraw
        jsr blnext
        bne -
+       rts

; draw block blx: characters, colours and flags
bldraw  jsr blphase
        iny
        iny
        lda (p0),y
        sta bldat
        iny
        lda (p0),y
        sta bldat+1
        ldy #0
        lda (blpt),y
        sta blc
        iny
        lda (blpt),y
        sta blr
        lda #BLKH
        sta blh
bldrow  ldx blr
        lda scrl+FOY,x
        clc
        adc #FOX
        adc blc
        sta p1
        sta p2
        lda scrh+FOY,x
        adc #0
        sta p1+1
        clc
        adc #>($d800-SCR)
        sta p2+1
        lda rowl,x
        clc
        adc blc
        sta p0
        lda rowh,x
        adc #>cfl
        sta p0+1
        ldx #0                  ; column
-       ldy #0
        lda (bldat),y
        pha
        iny
        lda (bldat),y
        pha
        iny
        lda (bldat),y
        sta t0
        txa
        tay
        pla
        sta (p2),y
        pla
        sta (p1),y
        lda t0
        bmi +
        lda (p0),y              ; (a locked door waits for its key)
        and #4
        beq ++
        lda t0
        bne +
++      lda t0
        sta (p0),y
+       lda bldat
        clc
        adc #3
        sta bldat
        bcc +
        inc bldat+1
+       inx
        cpx #BLKW
        bne -
        inc blr
        dec blh
        bne bldrow
        rts

; every frame
blocks  lda blcnt
        bne +
-       rts
+       lda #2
        sta blbud
        jsr blroom
        lda blcnt
        beq -
blstep  lda bltl,x
        bne +
        dec blth,x
+       dec bltl,x
        bne blgoj
        lda blth,x
        beq +
blgoj   jmp blgo
+       lda blbud               ; enough for this frame
        bne +
        inc bltl,x
        jmp blgo
+       lda blph,x
        sta t3
        jsr bltarget
        ldx blx
        bcc blfree
        cmp blph,x              ; a door that waits for something
        bne +
        lda #4
        bne blsoon
+       bcc +
        lda #1
        bne ++
+       lda #255
++      sta t2
        lda blph,x              ; it starts to move
        beq blsnd
        ldy #2
        lda (blpt),y
        tay
        lda blph,x
        clc
        adc #1
        cmp bdn,y
        bne blnosnd
blsnd   lda t2
        pha
        lda #SNDDOOR
        jsr sound
        pla
        sta t2
blnosnd ldx blx
        lda t2
        jmp blmove
blfree  ldy #2
        lda (blpt),y
        tay
        lda bddoor,y
        bne +
        lda blph,x              ; round and round
        clc
        adc #1
        cmp bdn,y
        bcc blset
        lda #0
        beq blset
+       lda blph,x              ; a door by itself: open, back again
        beq +
        clc
        adc #1
        cmp bdn,y
        bcc ++
        lda #255
        bne +++
+       lda #1
+++     sta bldir,x
++      lda bldir,x
blmove  clc
        adc blph,x
blset   sta t3
        ldy #2                  ; no wall into the player
        lda (blpt),y
        tay
        lda bdsol,y
        beq +
        jsr blover
        ldx blx
        bcc +
        lda #6
blsoon  sta bltl,x
        lda #0
        sta blth,x
        jmp blgo
+       lda t3
        sta blph,x
        jsr bltime
        jsr bldraw
        dec blbud
blgo    jsr blnext
        beq +
        jmp blstep
+       rts

; c set: the player stands in block blx (keeps t3)
blover  ldy #0
        lda oxl                 ; his right column
        clc
        adc tbx1
        tax
        lda oxh
        adc #0
        lsr
        txa
        ror
        lsr
        lsr
        cmp (blpt),y
        bcc blno
        lda (blpt),y
        clc
        adc #BLKW-1
        sta t0
        lda oxl                 ; his left column
        clc
        adc tbx0
        tax
        lda oxh
        adc #0
        lsr
        txa
        ror
        lsr
        lsr
        cmp t0
        beq +
        bcs blno
+       iny
        lda oy                  ; his lowest row
        clc
        adc tey+3
        sec
        sbc #32
        lsr
        lsr
        lsr
        cmp (blpt),y
        bcc blno
        lda (blpt),y
        clc
        adc #BLKH-1
        sta t0
        lda oy                  ; his highest row
        clc
        adc tey
        sec
        sbc #32
        lsr
        lsr
        lsr
        cmp t0
        beq +
        bcs blno
+       sec
        rts
blno    clc
        rts
!endif
`
