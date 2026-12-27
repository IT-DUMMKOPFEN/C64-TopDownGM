package game

// scrollAsm: the soft scrolling of the engine (HUD at the top or the bottom). It is put behind the
// engine when the game scrolls; the engine calls it from its !ifdef SCROLL places.
//
// The window: the current room and the 8 rooms around it lie unpacked in 9 slots (characters and
// cell flags, 800 bytes each). smap maps the 3 × 3 places (left to right, top to bottom) to the
// slots. Objects use window coordinates: x 0..959, y relative to abase (window row of y = 0, the
// +32 of the rooms included: window y = abase * 8 + oy).
//
// The screen: two screens ($c000, $c400) with the HUD on both. The field shows 20 rows from the
// window (cbx, cby) moved by the fine scroll; the next screen is built in the back screen over a
// few frames and shown at once. The colour RAM is moved in place right after the change.
// Between HUD and field a row is black (extended colour + multicolour: an invalid mode), the
// interrupt changes the registers there. With the HUD below, the HUD comes from a third screen
// ($f800, rows 19..23) when the field ends one row earlier (y-scroll 4..7).
const scrollAsm = `
; ===================================================================================
; soft scrolling
; ===================================================================================
c0      = $5c           ; zero page of the scrolling (not used by the interrupt)
c1      = $5d
c2      = $5e
c3      = $5f
q0      = $60
q1      = $62
q2      = $64
q3      = $66
zt0     = $68
zt1     = $69
zt2     = $6a
zt3     = $6b
bgs     = $6c           ; the unpacker in the background: source, destination, copy source
bgd     = $6e
bgm     = $70
bgn     = $72           ; bytes left of the current piece
bgt     = $73           ; 0 literal, 1 copy
zcnt    = $74
zr      = $75           ; rendering: row, base column, base row, slot row
zbx     = $76
zby     = $77
zly     = $78
zrl     = $79
zrh     = $7a
zdst    = $7b           ; 0 / 4: screen $c000 / $c400

smap    = $bf80         ; 9: slot of each place
sroom   = $bf89         ; 9: room of each slot ($ff: none)
sok     = $bf92         ; 9: 1 when the slot is unpacked
camx    = $bf9b         ; 2: camera (left edge of the view, window pixels)
camy    = $bf9d         ; 2: camera (top edge)
cbx     = $bf9f         ; window column and row of the screen shown (front)
cby     = $bfa0
abase   = $bfa1         ; window row of oy = 0 (signed)
tbx     = $bfa2         ; column and row the back screen is built for
tby     = $bfa3
bbrow   = $bfa4         ; rows of the back screen built
bbok    = $bfa5         ; 1: the back screen is ready
front   = $bfa6         ; 0: $c000 shown, 1: $c400
commit  = $bfa7         ; 1: the values of the next frame are ready
swlat   = $bfa8         ; 1: the next frame shows the other screen
swdone  = $bfa9         ; 1: the colours must follow now
shfx    = $bfaa         ; the last change of the screen (-1, 0, 1)
shfy    = $bfab
pfs     = $bfac         ; next frame: $d011, $d016, $d018 of the field, $d018 of the HUD
pfx     = $bfad
pd18    = $bfae
phd18   = $bfaf
afs     = $bfb0         ; this frame
afx     = $bfb1
ald18   = $bfb2
ahd18   = $bfb3
vblnext = $bfb4         ; 1: the next interrupt sets the field registers
bgqn    = $bfb5         ; slots to unpack: count and list
bgq     = $bfb6         ; 9
bgph    = $bfbf         ; 0 nothing started, 1 characters, 2 flags
bgslot  = $bfc0
wdx     = $bfc1         ; the change the back screen is for
wdy     = $bfc2
curfl   = $bfc3         ; 2: flags of the current room
curch   = $bfc5         ; 2: characters of the current room
sdx16   = $bfc7         ; 2: x on the screen = x + sdx16 (sprites)
sdy16   = $bfc9         ; 2: y of a sprite = oy + sdy16
boxl0   = $bfcb         ; the dialog box: first line, last line, $d018
boxl1   = $bfcc
boxd0   = $bfcd
musy    = $bfce         ; 1 while the music plays
ncamx   = $bfcf         ; 2: camera wanted
ncamy   = $bfd1
cxmin   = $bfd3         ; 2 each: limits of the camera
cxmax   = $bfd5
cymin   = $bfd7
cymax   = $bfd9
cxf     = $bfdb         ; the camera crosses a character: -1, 0, 1
cyf     = $bfdc
slx     = $bfdd         ; slot of slstate / slotload
cdone   = $bfde         ; 1: the colours were moved in this frame
sdx0    = $bfdf         ; the move of the window (recentre)
sdy0    = $bfe0
pxw     = $bfe1         ; 2: the player in window pixels (centre)
pyw     = $bfe3         ; 2
nbx     = $bfe5         ; character column / row the camera wants
nby     = $bfe6
yoff    = $bfe7         ; 2: (16 - abase) * 8: room y → oy
oldmode = $bfe9
nsmap   = $bfea         ; 9: the places after a move of the window
frl     = $7c00         ; 96: flag rows (see bldrows)
frh     = $7c60         ; 96
brfull  = $bff9
roff    = $bffa         ; the ring of the flag rows: place of row 0
brend   = $bff8         ; bldpart: the row after the last
bbcnt   = $bff3         ; rows of the back screen left in this frame
pcx     = $bff4         ; the cell of the player (scellp): column, row
pcy     = $bff5
spwait  = $bff6         ; 1: the enemies of the new room come in the next frame
hudnext = $bff7         ; 1: the next interrupt switches to the HUD (HUD below)
otagr   = $bb60         ; 16: enemies: room and action they came from
otaga   = $bb70

; ---- the window ----------------------------------------------------------------
; flags of the point (px16, py8) in the window: a ($80 outside or not unpacked)
; (frl / frh: the flag row of every row of oy and place column, see bldrows)
scellat lda py8
        lsr
        lsr
        lsr
        clc
        adc roff
        and #31
        tax
        lda px16+1
        cmp #4
        bcs scout2
        tay
        lda px16
        lsr
        lsr
        lsr
        ora hi32,y
        cmp #120
        bcs scout2
        tay
        lda wcdiv,y
        clc
        adc mul3,x
        tax
        lda frh,x
        beq scout2
        sta p1+1
        lda frl,x
        sta p1
        lda wcmod,y
        tay
        lda (p1),y
        rts
scout2  lda #$80
        rts
; the column of px16 once (c1 place column, c2 column in it; c1 = $ff outside)
sccol   lda px16+1
        cmp #4
        bcs sccno
        tay
        lda px16
        lsr
        lsr
        lsr
        ora hi32,y
        cmp #120
        bcs sccno
        tay
        lda wcdiv,y
        sta c1
        lda wcmod,y
        sta c2
        rts
sccno   lda #$ff
        sta c1
        rts
; flags of row a (oy) in the column of sccol
scrow   ldy c1
        bmi scrno
        lsr
        lsr
        lsr
        clc
        adc roff
        and #31
        tax
        tya
        clc
        adc mul3,x
        tax
        lda frh,x
        beq scrno
        sta p1+1
        lda frl,x
        sta p1
        ldy c2
        lda (p1),y
        rts
scrno   lda #$80
        rts
; the row of py8 once (c0 = row * 3)
scrowp  lda py8
        lsr
        lsr
        lsr
        clc
        adc roff
        and #31
        tax
        lda mul3,x
        sta c0
        rts
; flags of px16 in the row of scrowp
sccolr  lda px16+1
        cmp #4
        bcs scrno
        tay
        lda px16
        lsr
        lsr
        lsr
        ora hi32,y
        cmp #120
        bcs scrno
        tay
        lda wcdiv,y
        clc
        adc c0
        tax
        lda frh,x
        beq scrno
        sta p1+1
        lda frl,x
        sta p1
        lda wcmod,y
        tay
        lda (p1),y
        rts
hi32    !byte 0, 32, 64, 96
mul3    !byte 0, 3, 6, 9, 12, 15, 18, 21, 24, 27, 30, 33, 36, 39, 42, 45
        !byte 48, 51, 54, 57, 60, 63, 66, 69, 72, 75, 78, 81, 84, 87, 90, 93

; the flag rows: for each row of oy (0..31) and place column, the address of its flags (0: none)
bldrows lda #0
        sta zt3
        lda #32
        sta brend
; rows zt3 .. brend-1 (their places in the ring: (row + roff) & 31)
bldpart
--      lda zt3
        clc
        adc roff
        and #31
        tay
        lda mul3,y
        tax                     ; x: place of the row * 3
        lda zt3
        clc
        adc abase
        cmp #60
        bcc +
        lda #0                  ; outside the window
        sta frh,x
        sta frh+1,x
        sta frh+2,x
        jmp ++
+       tay
        lda wrdiv,y
        sta zt0
        asl
        adc zt0
        sta zt0                 ; place row * 3
        lda wrmod,y
        tay
        lda rowl,y
        sta zt1
        lda rowh,y
        sta zt2
        jsr brcol
        inx
        inc zt0
        jsr brcol
        inx
        inc zt0
        jsr brcol
++      inc zt3
        lda zt3
        cmp brend
        bne --
        rts
brcol   ldy zt0
        lda smap,y
        tay
        lda sok,y
        beq +
        lda zt1
        clc
        adc slotfl,y
        sta frl,x
        lda zt2
        adc slotfh,y
        sta frh,x
        rts
+       lda #0
        sta frh,x
        rts
; abase moved by zt3 rows (signed): the ring turns, the new rows are worked out
rowshift
        lda zt3
        beq rsx
        bmi rsneg
        cmp #32
        bcs rsall
        clc                     ; up: logical row r is the old r + d
        adc roff
        and #31
        sta roff
        lda #32
        sec
        sbc zt3
        sta zt3                 ; new rows: 32 - d .. 31
        lda #32
        sta brend
        jmp bldpart
rsneg   eor #$ff
        clc
        adc #1
        cmp #32
        bcs rsall
        sta brend               ; new rows: 0 .. d - 1
        lda roff
        clc
        adc zt3
        and #31
        sta roff
        lda #0
        sta zt3
        jmp bldpart
rsall   jmp bldrows
rsx     rts
; the window moved by sdx0 columns: the columns of the rows move, the new one is empty
rowsmove
        ldx #0
-       lda sdx0
        bmi +
        lda frl+1,x             ; right: new column c = old c + 1
        sta frl,x
        lda frh+1,x
        sta frh,x
        lda frl+2,x
        sta frl+1,x
        lda frh+2,x
        sta frh+1,x
        lda #0
        sta frh+2,x
        jmp ++
+       lda frl+1,x             ; left: new column c = old c - 1
        sta frl+2,x
        lda frh+1,x
        sta frh+2,x
        lda frl,x
        sta frl+1,x
        lda frh,x
        sta frh+1,x
        lda #0
        sta frh,x
++      inx
        inx
        inx
        cpx #96
        bne -
        rts

; the same with the cell of the current room in p0 ($ffxx in another room): the player
scellp
 lda px16+1
        bmi scout
        cmp #4
        bcs scout
        sta c0
        lda px16
        lsr c0
        ror
        lsr c0
        ror
        lsr c0
        ror
        cmp #120
        bcs scout
        tax
        lda wcdiv,x
        sta c1
        lda wcmod,x
        sta c2
        lda py8
        lsr
        lsr
        lsr
        clc
        adc abase
        cmp #60
        bcs scout
        tax
        lda wrdiv,x
        sta c0
        asl
        adc c0
        adc c1
        sta c3                  ; place
        ldy wrmod,x
        sty pcy
        lda c2
        sta pcx
        lda rowl,y
        clc
        adc c2
        sta p0
        lda rowh,y
        adc #0
        sta p0+1
        ldy c3
        lda smap,y
        tay
        lda sok,y
        beq scout
        lda p0
        clc
        adc slotfl,y
        sta p1
        lda p0+1
        adc slotfh,y
        sta p1+1
        lda c3
        cmp #4
        beq +
        lda #$ff
        sta p0+1
+       ldy #0
        lda (p1),y
        rts
scout   lda #$ff
        sta p0+1
        lda #$80
        rts

; character a with colour x at the cell p0 of the current room (and on the screen)
sdrawcell
        sta zt0
        stx zt1
        lda p0
        clc
        adc curch
        sta q0
        lda p0+1
        adc curch+1
        sta q0+1
        ldy #0
        lda zt0
        sta (q0),y
        lda #0                  ; the next screen again
        sta bbok
        sta bbrow
        lda p0                  ; row and column in the room
        sta zt2
        lda p0+1
        sta zt3
        ldx #0
-       lda zt3
        bne +
        lda zt2
        cmp #40
        bcc ++
+       lda zt2
        sec
        sbc #40
        sta zt2
        bcs +
        dec zt3
+       inx
        jmp -
++      lda zt2                 ; column on the screen: 40 + column - cbx
        clc
        adc #40
        sec
        sbc cbx
        cmp #40
        bcs sdcx
        sta zt2
        txa                     ; row: 20 + row - cby
        clc
        adc #20
        sec
        sbc cby
        cmp #20
        bcs sdcx
        clc
        adc #SROW0
        tax
        lda scrl,x
        clc
        adc zt2
        sta q0
        lda scrh,x
        adc #0
        sta q1+1
        ldy front
        beq +
        clc
        adc #4
+       sta q0+1
        ldy #0
        lda zt0
        sta (q0),y
        lda q1+1
        clc
        adc #$18                ; $c0.. → $d8..
        sta q0+1
        lda zt1
        sta (q0),y
sdcx    rts

; the window around room secn: places = slots, the rooms, nothing unpacked
slotsinit
        ldx #8
-       txa
        sta smap,x
        jsr placeroom
        sta sroom,x
        lda #0
        sta sok,x
        dex
        bpl -
        lda #0
        sta bgqn
        sta bgph
        rts

; room of place x around secx / secy (a, $ff: outside the map); x stays
placeroom
        lda plx,x
        clc
        adc secx
        bmi prno
        cmp #NSX
        bcs prno
        sta zt0
        lda ply,x
        clc
        adc secy
        bmi prno
        cmp #NSY
        bcs prno
        tay
        lda zt0
        clc
        adc roomrow,y
        rts
prno    lda #$ff
        rts
plx     !byte $ff, 0, 1, $ff, 0, 1, $ff, 0, 1
ply     !byte $ff, $ff, $ff, 0, 0, 0, 1, 1, 1

; unpack slot x now (characters, flags, then the state of its actions)
slotload
        stx slx
        lda sroom,x
        cmp #$ff
        beq +
        tay
        lda seclo,y
        sta lzsrc
        lda sechi,y
        sta lzsrc+1
        lda slotcl,x
        sta lzdst
        lda slotch,x
        sta lzdst+1
        jsr unpack
        ldx slx
        ldy sroom,x
        lda sflo,y
        sta lzsrc
        lda sfhi,y
        sta lzsrc+1
        lda slotfl,x
        sta lzdst
        lda slotfh,x
        sta lzdst+1
        jsr unpack
        jsr slstate
        ldx slx
        lda #1
        sta sok,x
+       rts

; the actions of slot slx change its characters and flags: doors, locks, gates, pickups
slstate ldx slx
        lda sroom,x
        cmp #$ff
        bne +
        rts
+       tay
        lda slotcl,x
        sta q0
        lda slotch,x
        sta q0+1
        lda slotfl,x
        sta q1
        lda slotfh,x
        sta q1+1
        lda salo,y
        sta q2
        lda sahi,y
        sta q2+1
        ldy #0
        lda (q2),y
        sta zt3
        inc q2
        bne ssl
        inc q2+1
ssl     lda zt3
        bne +
        rts
+       ldy #1
        lda (q2),y
        tax
        ldy #0
        lda (q2),y
        clc
        adc rowl,x
        sta zt1
        lda rowh,x
        adc #0
        sta zt2
        ldy #2
        lda (q2),y
        cmp #ACTDOOR
        beq ssdoor
        cmp #ACTLOCK
        beq sslock
        cmp #ACTGATE
        beq ssgate
        cmp #ACTENERGY
        beq sspick
        cmp #ACTLIFE
        beq sspick
        cmp #ACTKEY
        beq sspick
ssnext  dec zt3
        lda q2
        clc
        adc #7
        sta q2
        bcc ssl
        inc q2+1
        jmp ssl
ssdoor  ldy #3
        lda story
        cmp (q2),y
        bcc +
        iny                     ; closed again from the other story point on?
        lda (q2),y
        beq ssopen
        cmp story
        beq +
        bcs ssopen
+       lda #1
        jsr ssor
        jmp ssnext
ssopen  lda #DCHR
        jsr ssput
        lda q1                  ; no longer a wall
        clc
        adc zt1
        sta q3
        lda q1+1
        adc zt2
        sta q3+1
        ldy #0
        lda (q3),y
        and #$fa
        sta (q3),y
        jmp ssnext
sslock  ldy #3
        lda (q2),y
        jsr isconsumed
        bne ssopen
        lda #4
        jsr ssor
        jmp ssnext
ssgate  ldy #3
        lda (q2),y
        jsr swtest
        bne ssopen
        lda #1
        jsr ssor
        jmp ssnext
sspick  ldy #3
        lda (q2),y
        jsr isconsumed
        beq ssnext
        ldy #2
        lda (q2),y
        cmp #ACTLIFE
        beq +
        lda #ECHR
        jsr ssput
        jmp ssnext
+       lda #LCHR
        jsr ssput
        jmp ssnext
ssput   pha
        lda q0
        clc
        adc zt1
        sta q3
        lda q0+1
        adc zt2
        sta q3+1
        pla
        ldy #0
        sta (q3),y
        rts
ssor    pha
        lda q1
        clc
        adc zt1
        sta q3
        lda q1+1
        adc zt2
        sta q3+1
        pla
        ldy #0
        ora (q3),y
        sta (q3),y
        rts

; pointers to the current room (place 4)
curptr  ldx smap+4
        lda slotcl,x
        sta curch
        lda slotch,x
        sta curch+1
        lda slotfl,x
        sta curfl
        lda slotfh,x
        sta curfl+1
        rts

; the action of the cell (pcx, pcy) of the current room: a = index + 1, 0: none
; (collected pickups and opened locks have none)
findact ldx secn
        lda salo,x
        sta q2
        lda sahi,x
        sta q2+1
        ldy #0
        lda (q2),y
        sta zt3
        lda #0
        sta zt2                 ; index
        inc q2
        bne fal
        inc q2+1
fal     lda zt2
        cmp zt3
        bne +
        lda #0
        rts
+       ldy #0
        lda (q2),y
        cmp pcx
        bne fanext
        iny
        lda (q2),y
        cmp pcy
        bne fanext
        iny
        lda (q2),y
        cmp #ACTDOOR
        beq fanext
        cmp #ACTGATE
        beq fanext
        cmp #ACTENEMY
        beq fanext
        cmp #ACTENERGY
        beq fapick
        cmp #ACTLIFE
        beq fapick
        cmp #ACTKEY
        beq fapick
        cmp #ACTLOCK
        beq fapick
faok    lda zt2
        clc
        adc #1
        rts
fapick  ldy #3
        lda (q2),y
        jsr isconsumed
        beq faok
fanext  inc zt2
        lda q2
        clc
        adc #7
        sta q2
        bcc fal
        inc q2+1
        jmp fal

; ---- entering a room (start, goal, losing a life) ------------------------------
senter  lda mode
        sta oldmode
        lda #0                  ; no splits while the window is unpacked
        sta mode
        sta vblnext
        sta hudnext
        sta spwait
        sta $d015
        lda #$0b
        sta $d011
        lda #$c8
        sta $d016
        ldx secn
        lda secsong,x           ; the tune of the room (0: keep it)
        beq +
        sec
        sbc #1
        cmp cursong
        beq +
        sta cursong
        jsr musinit
+       ldx secn
        lda secxof,x
        sta secx
        lda secyof,x
        sta secy
        ldx #NOBJ-1             ; the others are gone
        lda #0
-       sta oact,x
        dex
        bne -
        lda #1
        sta oact
        lda #0
        sta otyp
        sta dlg
        sta scradd
        lda #DSTAND
        sta odir
        lda oxl                 ; window coordinates
        clc
        adc #<320
        sta oxl
        lda oxh
        adc #>320
        sta oxh
        lda #16
        sta abase
        jsr slotsinit
        ldx #0
-       stx zt0
        jsr slotload
        ldx zt0
        inx
        cpx #9
        bne -
        jsr curptr
        jsr bldrows
        jsr sspawn
        jsr pcell
        lda p0
        sta lastc
        lda p0+1
        sta lastc+1
        lda #0
        sta lastst
        sta front
        sta bbok
        sta bbrow
        sta wdx
        sta wdy
        sta swlat
        sta swdone
        jsr camcentre
        lda #0
        sta zr
-       lda zr
        jsr frow
        inc zr
        lda zr
        cmp #20
        bne -
        jsr setdisp
        jsr latch
        lda afs
        sta $d011
        lda afx
        sta $d016
        lda oldmode
        beq +
        sei
        lda #FEND
        sta $d012
        lda #0
        sta evbase
        sta evi
        sta ready
        lda #FEND
        sta evline
        lda #2
        sta evtype
        lda #1
        sta mode
        cli
+       rts

; the camera on the player (inside its limits), the screen at it
camcentre
        jsr pwin
        lda pxw
        sec
        sbc #<152
        sta camx
        lda pxw+1
        sbc #>152
        sta camx+1
        lda pyw
        sec
        sbc #74
        sta camy
        lda pyw+1
        sbc #0
        sta camy+1
        jsr camlim
        lda camx
        sta ncamx
        lda camx+1
        sta ncamx+1
        lda camy
        sta ncamy
        lda camy+1
        sta ncamy+1
        jsr clampc
        lda ncamx
        sta camx
        lda ncamx+1
        sta camx+1
        lda ncamy
        sta camy
        lda ncamy+1
        sta camy+1
        jsr cbase
        lda nbx
        sta cbx
        lda nby
        sta cby
        rts

; the centre of the player in window pixels → pxw, pyw
pwin    ldy #0
        lda oxl
        clc
        adc tcxo,y
        sta pxw
        lda oxh
        adc #0
        sta pxw+1
        lda abase               ; abase * 8 (signed) + oy + centre
        sta pyw
        lda #0
        ldx abase
        bpl +
        lda #$ff
+       sta pyw+1
        asl pyw
        rol pyw+1
        asl pyw
        rol pyw+1
        asl pyw
        rol pyw+1
        lda oy
        clc
        adc tcyo,y
        php
        clc
        adc pyw
        sta pyw
        lda pyw+1
        adc #0
        plp
        adc #0
        sta pyw+1
        rts

; character column / row of the camera wanted → nbx, nby
cbase   lda ncamx+1
        sta zt0
        lda ncamx
        lsr zt0
        ror
        lsr zt0
        ror
        lsr zt0
        ror
        sta nbx
        lda ncamy
        sec
        sbc #CYOFF
        sta zt1
        lda ncamy+1
        sbc #0
        sta zt0
        lda zt1
        lsr zt0
        ror
        lsr zt0
        ror
        lsr zt0
        ror
        sta nby
        rts

; limits of the camera: the map and the unpacked rooms
camlim  lda #0
        sta cxmin
        sta cxmin+1
        sta cymin
        sta cymin+1
        lda #<640
        sta cxmax
        lda #>640
        sta cxmax+1
        lda #<320
        sta cymax
        lda #>320
        sta cymax+1
        lda secx                ; left
        beq +
        ldx #0
        jsr colok
        bcs ++
+       lda #<320
        sta cxmin
        lda #>320
        sta cxmin+1
++      lda secx                ; right
        cmp #NSX-1
        beq +
        ldx #2
        jsr colok
        bcs ++
+       lda #<(640-VIEWW)
        sta cxmax
        lda #>(640-VIEWW)
        sta cxmax+1
++      lda secy                ; top
        beq +
        ldx #0
        jsr rowok
        bcs ++
+       lda #160
        sta cymin
++      lda secy                ; bottom
        cmp #NSY-1
        beq +
        ldx #6
        jsr rowok
        bcs ++
+       lda #<(320-VIEWH)
        sta cymax
        lda #>(320-VIEWH)
        sta cymax+1
++      rts
; column x (0 / 2) of places unpacked where the view can be (rows of camy .. camy + 160)? (c set)
colok   stx zt3
        jsr vrows               ; zt0 .. zt1: place rows of the view
-       lda zt0
        asl
        adc zt0
        adc zt3
        tay
        lda smap,y
        tay
        lda sok,y
        bne +
        lda sroom,y
        cmp #$ff
        bne okno
+       inc zt0
        lda zt0
        cmp zt1
        bcc -
        beq -
        sec
        rts
okno    clc
        rts
; row x (0 / 6) of places unpacked where the view can be (columns of camx .. camx + 320)?
rowok   stx zt3
        jsr vcols               ; zt0 .. zt1: place columns of the view
-       lda zt0
        clc
        adc zt3
        tay
        lda smap,y
        tay
        lda sok,y
        bne +
        lda sroom,y
        cmp #$ff
        bne okno
+       inc zt0
        lda zt0
        cmp zt1
        bcc -
        beq -
        sec
        rts
; place rows the view touches: zt0 = camy / 160, zt1 = (camy + 159) / 160 (each 0..2)
vrows   lda camy
        sta c0
        lda camy+1
        sta c1
        jsr div160
        sta zt0
        lda camy
        clc
        adc #159
        sta c0
        lda camy+1
        adc #0
        sta c1
        jsr div160
        sta zt1
        rts
div160  ldx #0                  ; (c0, c1) / 160, at most 2
-       lda c1
        bne +
        lda c0
        cmp #160
        bcc ++
+       lda c0
        sec
        sbc #160
        sta c0
        bcs +
        dec c1
+       inx
        cpx #2
        bcc -
++      txa
        rts
; place columns the view touches: zt0 = camx / 320, zt1 = (camx + 319) / 320
vcols   lda camx
        sta c0
        lda camx+1
        sta c1
        jsr div320
        sta zt0
        lda camx
        clc
        adc #<319
        sta c0
        lda camx+1
        adc #>319
        sta c1
        jsr div320
        sta zt1
        rts
div320  ldx #0
-       lda c1
        cmp #>320
        bcc ++
        bne +
        lda c0
        cmp #<320
        bcc ++
+       lda c0
        sec
        sbc #<320
        sta c0
        lda c1
        sbc #>320
        sta c1
        inx
        cpx #2
        bcc -
++      txa
        rts

; ncamx / ncamy inside the limits
clampc  lda ncamx               ; ncamx < cxmin?
        cmp cxmin
        lda ncamx+1
        sbc cxmin+1
        bvc +
        eor #$80
+       bpl +
        lda cxmin
        sta ncamx
        lda cxmin+1
        sta ncamx+1
+       lda cxmax               ; ncamx > cxmax?
        cmp ncamx
        lda cxmax+1
        sbc ncamx+1
        bvc +
        eor #$80
+       bpl +
        lda cxmax
        sta ncamx
        lda cxmax+1
        sta ncamx+1
+       lda ncamy
        cmp cymin
        lda ncamy+1
        sbc cymin+1
        bvc +
        eor #$80
+       bpl +
        lda cymin
        sta ncamy
        lda cymin+1
        sta ncamy+1
+       lda cymax
        cmp ncamy
        lda cymax+1
        sbc ncamy+1
        bvc +
        eor #$80
+       bpl +
        lda cymax
        sta ncamy
        lda cymax+1
        sta ncamy+1
+       rts

; ---- the camera, every frame ---------------------------------------------------
camera  lda spwait
        beq +
        lda #0
        sta spwait
        jsr sspawn
+       jsr pwin
        jsr camlim
        ; x: the player inside the middle zone of the view
        lda camx
        sta ncamx
        lda camx+1
        sta ncamx+1
        lda pxw                 ; t = px - DZL < camx?
        sec
        sbc #DZL
        sta zt0
        lda pxw+1
        sbc #0
        sta zt1
        lda zt0
        cmp camx
        lda zt1
        sbc camx+1
        bvc +
        eor #$80
+       bpl +
        lda zt0
        sta ncamx
        lda zt1
        sta ncamx+1
+       lda pxw                 ; t = px - DZR > camx?
        sec
        sbc #DZR
        sta zt0
        lda pxw+1
        sbc #0
        sta zt1
        lda camx
        cmp zt0
        lda camx+1
        sbc zt1
        bvc +
        eor #$80
+       bpl +
        lda zt0
        sta ncamx
        lda zt1
        sta ncamx+1
+       ; y
        lda camy
        sta ncamy
        lda camy+1
        sta ncamy+1
        lda pyw
        sec
        sbc #DZT
        sta zt0
        lda pyw+1
        sbc #0
        sta zt1
        lda zt0
        cmp camy
        lda zt1
        sbc camy+1
        bvc +
        eor #$80
+       bpl +
        lda zt0
        sta ncamy
        lda zt1
        sta ncamy+1
+       lda pyw
        sec
        sbc #DZB
        sta zt0
        lda pyw+1
        sbc #0
        sta zt1
        lda camy
        cmp zt0
        lda camy+1
        sbc zt1
        bvc +
        eor #$80
+       bpl +
        lda zt0
        sta ncamy
        lda zt1
        sta ncamy+1
+       jsr clampc              ; inside the limits, then at most CAMSTEP pixels a frame
        jsr stepc
        jsr cbase
        ; crossing a character?
        lda #0
        sta cxf
        sta cyf
        lda nbx
        cmp cbx
        beq +
        lda #1
        bcs ++
        lda #$ff
++      sta cxf
+       lda nby
        cmp cby
        beq +
        lda #1
        bcs ++
        lda #$ff
++      sta cyf
+       ; the change the back screen is built for: the crossings, and an axis about to cross
        lda cxf
        bne +
        jsr predx
+       sta wdx
        lda cyf
        bne +
        jsr predy
+       sta wdy
        lda wdx
        ora wdy
        bne +
        jmp camfine             ; only the fine scroll
+       lda cbx                 ; target of the back screen
        clc
        adc wdx
        cmp tbx
        bne +
        lda cby
        clc
        adc wdy
        cmp tby
        beq ++
+       lda cbx
        clc
        adc wdx
        sta tbx
        lda cby
        clc
        adc wdy
        sta tby
        lda #0
        sta bbok
        sta bbrow
++      lda cxf
        ora cyf
        bne +
        jmp camfine             ; nothing crosses yet
+       lda cxf
        cmp wdx
        bne camhold
        lda cyf
        cmp wdy
        bne camhold
        lda bbok
        beq camhold
        ; the other screen now
        lda front
        eor #1
        sta front
        lda tbx
        sta cbx
        lda tby
        sta cby
        lda wdx
        sta shfx
        lda wdy
        sta shfy
        lda #0
        sta bbok
        sta bbrow
        sta wdx
        sta wdy
        lda #1
        sta swlat
        jmp camfine
camhold lda cxf                 ; wait at the edge of the character
        beq +++
        lda cbx
        sta zt0
        lda #0
        sta zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        lda cxf
        bmi +
        lda zt0
        ora #7
        sta zt0
+       lda zt0
        sta ncamx
        lda zt1
        sta ncamx+1
+++     lda cyf
        beq +++
        lda cby
        sta zt0
        lda #0
        sta zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        lda cyf
        bmi +
        lda zt0
        ora #7
        sta zt0
+       lda zt0
        clc
        adc #CYOFF
        sta ncamy
        lda zt1
        adc #0
        sta ncamy+1
+++
camfine lda ncamx
        sta camx
        lda ncamx+1
        sta camx+1
        lda ncamy
        sta camy
        lda ncamy+1
        sta camy+1
        jsr setdisp
        jsr reanchor
        lda #1
        sta commit
        rts

; ncamx / ncamy at most CAMSTEP pixels from camx / camy
stepc   lda ncamx
        sec
        sbc camx
        sta zt0
        lda ncamx+1
        sbc camx+1
        bmi +
        bne scx1
        lda zt0
        cmp #CAMSTEP+1
        bcc scy0
scx1    lda camx
        clc
        adc #CAMSTEP
        sta ncamx
        lda camx+1
        adc #0
        sta ncamx+1
        jmp scy0
+       cmp #$ff
        bne scx2
        lda zt0
        cmp #256-CAMSTEP
        bcs scy0
scx2    lda camx
        sec
        sbc #CAMSTEP
        sta ncamx
        lda camx+1
        sbc #0
        sta ncamx+1
scy0    lda ncamy
        sec
        sbc camy
        sta zt0
        lda ncamy+1
        sbc camy+1
        bmi +
        bne scy1
        lda zt0
        cmp #CAMSTEP+1
        bcc scy3
scy1    lda camy
        clc
        adc #CAMSTEP
        sta ncamy
        lda camy+1
        adc #0
        sta ncamy+1
        rts
+       cmp #$ff
        bne scy2
        lda zt0
        cmp #256-CAMSTEP
        bcs scy3
scy2    lda camy
        sec
        sbc #CAMSTEP
        sta ncamy
        lda camy+1
        sbc #0
        sta ncamy+1
scy3    rts

; an axis about to cross: a = -1 / 0 / 1
predx   lda ncamx
        cmp camx
        bne +
        lda ncamx+1
        cmp camx+1
        beq prnone
+       lda ncamx+1             ; moving right: fine 5..7
        cmp camx+1
        bne +
        lda ncamx
        cmp camx
+       bcc +
        lda ncamx
        and #7
        cmp #5
        bcc prnone
        lda #1
        rts
+       lda ncamx
        and #7
        cmp #3
        bcs prnone
        lda #$ff
        rts
prnone  lda #0
        rts
predy   lda ncamy
        cmp camy
        bne +
        lda ncamy+1
        cmp camy+1
        beq prnone
+       lda ncamy+1
        cmp camy+1
        bne +
        lda ncamy
        cmp camy
+       bcc +
        lda ncamy
        sec
        sbc #CYOFF
        and #7
        cmp #5
        bcc prnone
        lda #1
        rts
+       lda ncamy
        sec
        sbc #CYOFF
        and #7
        cmp #3
        bcs prnone
        lda #$ff
        rts

; the registers and sprite offsets of the next frame from camx, camy, front
setdisp lda camx
        and #7
        eor #7                  ; x-scroll 7 - fine x, 38 columns
        ora #D16MC
        sta pfx
        lda camy
        sec
        sbc #CYOFF
        and #7
        sta zt0                 ; fine y
!ifdef HUDBOT
        eor #7                  ; y-scroll 7 - fine y
        sta zt1
!else
        lda #2                  ; y-scroll (2 - fine y) & 7
        sec
        sbc zt0
        and #7
        sta zt1
!endif
        ora #$10                ; 24 rows: the border hides the edge
        sta pfs
        lda front
        beq +
        lda #$10
+       sta zt2
        ora #D18MAP
        sta pd18
        lda zt2
        ora #D18SYS
        sta phd18
!ifdef HUDBOT
        lda zt1                 ; y-scroll 4..7: the field ends a row earlier, the HUD from $f800
        cmp #4
        bcc +
        lda #$e0|D18SYS
        sta phd18
+
!endif
        lda #<(31)              ; sprites: x on the screen = x + 31 - camx
        sec
        sbc camx
        sta sdx16
        lda #>(31)
        sbc camx+1
        sta sdx16+1
        lda abase               ; y = oy + abase * 8 - camy + FTOP - 1
        sta zt0
        lda #0
        ldx abase
        bpl +
        lda #$ff
+       sta zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        lda zt0
        sec
        sbc camy
        sta zt0
        lda zt1
        sbc camy+1
        sta zt1
        lda zt0
        clc
        adc #FTOP-1
        sta sdy16
        lda zt1
        adc #0
        sta sdy16+1
        rts

; keep the camera inside the range of oy: move abase in steps of 8 rows
reanchor
        lda abase               ; rel = camy - abase * 8
        sta zt0
        lda #0
        ldx abase
        bpl +
        lda #$ff
+       sta zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        asl zt0
        rol zt1
        lda camy
        sec
        sbc zt0
        sta zt0
        lda camy+1
        sbc zt1
        bmi ranew               ; negative
        bne ranew
        lda zt0
        cmp #8
        bcc ranew
        cmp #57
        bcs ranew
        rts
ranew   lda camy+1              ; new abase = camy / 8 - 4
        sta zt1
        lda camy
        lsr zt1
        ror
        lsr zt1
        ror
        lsr zt1
        ror
        sec
        sbc #4
        sta zt2
        sec
        sbc abase               ; rows to move (signed)
        sta zt3
        lda zt2
        sta abase
        lda zt3                 ; oy -= rows * 8 for every object, gone when outside
        asl
        asl
        asl
        sta zt0                 ; (rows within ±31)
        ldx #NOBJ-1
-       lda oact,x
        beq ++
        lda zt3
        bmi +
        lda oy,x                ; rows > 0: oy - rows*8 must stay >= 0
        sec
        sbc zt0
        sta oy,x
        bcs ++
        lda #0
        sta oact,x
        jmp ++
+       lda oy,x                ; rows < 0: oy + |rows|*8 must stay <= 255
        sec
        sbc zt0
        sta oy,x
        bcc ++
        lda #0
        sta oact,x
++      dex
        bpl -
        lda #1                  ; the player always stays (he is in the view)
        sta oact
        jsr rowshift
        lda #1
        sta spwait              ; enemies that fit now (next frame)
        rts

; yoff = (16 - abase) * 8: oy of a room y (+32)
yoffset lda #16
        sec
        sbc abase
        sta yoff
        lda #0
        sbc #0
        bvc +
        eor #$80
+       lda #0
        ldx yoff
        bpl +
        lda #$ff
+       sta yoff+1
        asl yoff
        rol yoff+1
        asl yoff
        rol yoff+1
        asl yoff
        rol yoff+1
        rts

; the values of the next frame (interrupt: after the HUD, before the field)
latch   lda commit
        beq +
        lda pfs
        sta afs
        lda pfx
        sta afx
        lda pd18
        sta ald18
        lda phd18
        sta ahd18
        lda #0
        sta commit
        lda swlat
        beq +
        lda #1
        sta swdone
        lda #0
        sta swlat
+       rts

; ---- the player in another room: the window moves ------------------------------
recentre
        ldy #0
        lda oxl
        clc
        adc tcxo,y
        sta zt0
        lda oxh
        adc #0
        lsr
        ror zt0
        lsr
        ror zt0
        lsr
        ror zt0
        ldx zt0
        cpx #120
        bcc +
        rts
+       lda wcdiv,x
        sta sdx0
        lda oy
        clc
        adc tcyo,y
        lsr
        lsr
        lsr
        clc
        adc abase
        cmp #60
        bcc +
        rts
+       tax
        lda wrdiv,x
        sta sdy0
        lda sdx0
        cmp #1
        bne +
        lda sdy0
        cmp #1
        bne +
        rts
+       dec sdx0                ; -1 / 0 / 1
        dec sdy0
        ; the room
        lda secx
        clc
        adc sdx0
        sta secx
        lda secy
        clc
        adc sdy0
        sta secy
        tay
        lda roomrow,y
        clc
        adc secx
        sta secn
        ; objects: x - dx * 320, gone outside the window
        ldx #NOBJ-1
--      lda oact,x
        beq +++
        lda sdx0
        beq +++
        bmi +
        lda oxl,x
        sec
        sbc #<320
        sta oxl,x
        lda oxh,x
        sbc #>320
        sta oxh,x
        bcs +++
        lda #0
        sta oact,x
        jmp +++
+       lda oxl,x
        clc
        adc #<320
        sta oxl,x
        lda oxh,x
        adc #>320
        sta oxh,x
        cmp #>960
        bcc +++
        bne ++
        lda oxl,x
        cmp #<960
        bcc +++
++      lda #0
        sta oact,x
+++     dex
        bpl --
        ; camera, screen and back screen: the same place in the new window
        lda sdx0
        beq ++
        bmi +
        lda camx
        sec
        sbc #<320
        sta camx
        lda camx+1
        sbc #>320
        sta camx+1
        lda cbx
        sec
        sbc #40
        sta cbx
        lda tbx
        sec
        sbc #40
        sta tbx
        jmp ++
+       lda camx
        clc
        adc #<320
        sta camx
        lda camx+1
        adc #>320
        sta camx+1
        lda cbx
        clc
        adc #40
        sta cbx
        lda tbx
        clc
        adc #40
        sta tbx
++      lda sdy0
        beq ++
        bmi +
        lda camy
        sec
        sbc #160
        sta camy
        lda camy+1
        sbc #0
        sta camy+1
        lda cby
        sec
        sbc #20
        sta cby
        lda tby
        sec
        sbc #20
        sta tby
        lda abase
        sec
        sbc #20
        sta abase
        jmp ++
+       lda camy
        clc
        adc #160
        sta camy
        lda camy+1
        adc #0
        sta camy+1
        lda cby
        clc
        adc #20
        sta cby
        lda tby
        clc
        adc #20
        sta tby
        lda abase
        clc
        adc #20
        sta abase
++      ; the places: new (x, y) = old (x + dx, y + dy); the others get the free slots
        ldx #8
-       lda #$ff
        sta nsmap,x
        dex
        bpl -
        ldx #8
--      lda plx,x               ; old place of new place x
        clc
        adc sdx0
        clc
        adc #1
        cmp #3
        bcs ++
        sta zt0
        lda ply,x
        clc
        adc sdy0
        clc
        adc #1
        cmp #3
        bcs ++
        sta zt1
        asl
        adc zt1
        adc zt0
        tay
        lda smap,y
        sta nsmap,x
        lda #$ff
        sta smap,y              ; (taken)
++      dex
        bpl --
        ldx #8                  ; free slots → places without one
--      lda nsmap,x
        cmp #$ff
        bne +++
        ldy #8
-       lda smap,y
        cmp #$ff
        bne +
        dey
        bpl -
+       sta nsmap,x
        sta zt2
        lda #$ff
        sta smap,y
        jsr placeroom           ; (x stays)
        ldy zt2
        sta sroom,y
        lda #0
        sta sok,y
+++     dex
        bpl --
        ldx #8
-       lda nsmap,x
        sta smap,x
        dex
        bpl -
        ; unpack again what is missing
        lda #0
        sta bgqn
        sta bgph
        ldx #0
-       ldy smap,x
        lda sok,y
        bne +
        lda sroom,y
        cmp #$ff
        beq +
        tya
        ldy bgqn
        sta bgq,y
        inc bgqn
+       inx
        cpx #9
        bne -
        lda #0
        sta brfull
        ldx smap+4              ; the current room must be there
        lda sok,x
        bne +
        jsr slotload
        jsr bgdrop
        inc brfull
+       jsr curptr
        lda sdx0                ; the flag rows: columns move with the window
        beq +
        jsr rowsmove
+       lda brfull
        beq +
        jsr bldrows
+       lda #1                  ; the enemies of the room in the next frame
        sta spwait
        jsr pcell
        lda p0
        sta lastc
        lda p0+1
        sta lastc+1
        ldx secn
        lda secsong,x
        beq +
        sec
        sbc #1
        cmp cursong
        beq +
        sta cursong
        jsr musinit
+       rts
; slot slx was unpacked now: out of the queue
bgdrop  ldy #0
-       cpy bgqn
        bne +
        rts
+       lda bgq,y
        cmp slx
        beq +
        iny
        jmp -
+
-       iny
        cpy bgqn
        beq +
        lda bgq,y
        sta bgq-1,y
        jmp -
+       dec bgqn
        lda #0
        sta bgph
        rts

; ---- enemies of the current room (not twice) -----------------------------------
sspawn  jsr yoffset
        ldx secn
        lda salo,x
        sta q2
        lda sahi,x
        sta q2+1
        ldy #0
        lda (q2),y
        sta zt3
        lda #0
        sta k
        inc q2
        bne spl2
        inc q2+1
spl2    lda k
        cmp zt3
        bne +
        rts
+       ldy #2
        lda (q2),y
        cmp #ACTENEMY
        beq +
        jmp spn3
+       ldx #6                  ; already there?
-       lda oact,x
        beq +
        lda otagr,x
        cmp secn
        bne +
        lda otaga,x
        cmp k
        bne +
        jmp spn3
+       dex
        bne -
        ldy #1                  ; y in the range of oy?
        lda (q2),y
        asl
        asl
        asl
        clc
        adc #32
        sta zt0
        lda #0
        adc #0
        sta zt1
        lda zt0
        clc
        adc yoff
        sta zt0
        lda zt1
        adc yoff+1
        beq +
        jmp spn3
+       ldx #1                  ; a free slot
-       lda oact,x
        beq +
        inx
        cpx #7
        bne -
        rts
+       lda zt0
        sta oy,x
        lda secn
        sta otagr,x
        lda k
        sta otaga,x
        lda #1
        sta oact,x
        ldy #5
        lda (q2),y
        clc
        adc #1
        sta otyp,x
        tay
        lda thits,y
        sta ohp,x
        ldy #6
        lda (q2),y
        pha
        and #7
        sta oai,x
        pla
        lsr
        lsr
        lsr
        bne +
        ldy otyp,x
        lda tspd,y
        asl
        asl
+       sta ospd,x
        lda #0
        sta oacc,x
        ldy #3
        lda (q2),y
        sta ostory,x
        ldy #0                  ; x = 320 + column * 8
        lda (q2),y
        sta oxl,x
        lda #0
        sta oxh,x
        asl oxl,x
        rol oxh,x
        asl oxl,x
        rol oxh,x
        asl oxl,x
        rol oxh,x
        lda oxl,x
        clc
        adc #<320
        sta oxl,x
        lda oxh,x
        adc #>320
        sta oxh,x
        lda #DSTAND
        sta odir,x
        lda #0
        sta otim,x
        sta ost,x
        sta oanim,x
        sta ophase,x
spn3    inc k
        lda q2
        clc
        adc #7
        sta q2
        bcc +
        inc q2+1
+       jmp spl2

; ---- a save point: room coordinates --------------------------------------------
saccheck
        lda oxl                 ; x in the room
        sec
        sbc #<320
        sta zt0
        lda oxh
        sbc #>320
        sta zt1
        lda abase               ; y (+32) in the room: oy + (abase - 16) * 8
        sec
        sbc #16
        asl
        asl
        asl
        clc
        adc oy
        sta zt2
        lda rcp
        beq +
        lda rsec
        cmp secn
        bne +
        lda rpy
        cmp zt2
        beq ++
+       lda #1
        sta rcp
        lda secn
        sta rsec
        lda zt0
        sta rpxl
        lda zt1
        sta rpxh
        lda zt2
        sta rpy
        lda #SNDSTORY
        jmp sound
++      rts

; ---- doors, gates: all unpacked rooms again, the screen again -------------------
sredraw ldx #0
-       stx zt0
        ldy smap,x
        lda sok,y
        beq +
        sty slx
        jsr slstate
+       ldx zt0
        inx
        cpx #9
        bne -
        lda #0
        sta bbok
        sta bbrow
        sta zr
-       lda zr
        jsr frow
        inc zr
        lda zr
        cmp #20
        bne -
        rts

; ---- the dialog box ------------------------------------------------------------
; on the screen shown; its lines for the character set (a, the story point, stays)
sboxset pha
        lda front
        asl
        asl
        sta scradd
        lda #0
        ldx front
        beq +
        lda #$10
+       ora #D18SYS
        sta boxd0
        lda afs
        and #7
!ifdef HUDBOT
        clc                     ; row BOXR0 starts at 48 + y-scroll + 8 * BOXR0
        adc #48+8*BOXR0-1
!else
        sec                     ; row 5 starts at 91 + ((y-scroll - 3) & 7)
        sbc #3
        and #7
        clc
        adc #91+8*(BOXR0-5)-1
!endif
        sta boxl0
        clc
        adc #8*7
        sta boxl1
        pla
        rts
; the box is gone: its rows again from the window
sboxgone
        lda #0
        sta scradd
        sta bbok
        sta bbrow
        lda #BOXR0-SROW0
        sta zr
-       lda zr
        jsr frow
        inc zr
        lda zr
        cmp #BOXR0-SROW0+7
        bne -
        rts

; ---- rendering -----------------------------------------------------------------
; row a of the field on the screen shown, with its colours
frow    sta zr
        lda cbx
        sta zbx
        lda cby
        sta zby
        lda front
        asl
        asl
        sta zdst
        jsr rrow
        ldx zr                  ; colours from the characters
        txa
        clc
        adc #SROW0
        tax
        lda scrl,x
        sta q0
        sta q1
        lda scrh,x
        clc
        adc zdst
        sta q0+1
        lda scrh,x
        clc
        adc #$18
        sta q1+1
        ldy #39
-       lda (q0),y
        tax
        lda colt,x
        sta (q1),y
        dey
        bpl -
        rts

; row zr of the field from the window at (zbx, zby) to screen zdst
rrow    lda zr
        clc
        adc #SROW0
        tax
        lda scrl,x
        sta q1
        lda scrh,x
        clc
        adc zdst
        sta q1+1
        lda zby
        clc
        adc zr
        cmp #60
        bcc +
        ldy #39                 ; outside the window: empty
        lda #EMPTY
-       sta (q1),y
        dey
        bpl -
        rts
+       tax
        lda wrdiv,x
        sta zly
        asl
        adc zly
        sta zly                 ; place row * 3
        ldy wrmod,x
        lda rowl,y
        sta zrl
        lda rowh,y
        sta zrh
        ldx zbx
        lda wcmod,x
        sta zt1                 ; first column in its slot
        lda wcdiv,x
        clc
        adc zly
        tay
        sty zt3
        lda smap,y
        tax
        lda slotcl,x            ; source: slot + row + column
        clc
        adc zrl
        sta q0
        lda slotch,x
        adc zrh
        sta q0+1
        lda q0
        clc
        adc zt1
        sta q0
        bcc +
        inc q0+1
+       lda #40                 ; 40 - column bytes
        sec
        sbc zt1
        sta zt2
        tay
        dey
-       lda (q0),y
        sta (q1),y
        dey
        bpl -
        lda zt1                 ; the rest from the next slot
        bne +
        rts
+       ldy zt3
        lda smap+1,y
        tax
        lda slotcl,x
        clc
        adc zrl
        sta q0
        lda slotch,x
        adc zrh
        sta q0+1
        lda q1
        clc
        adc zt2
        sta q1
        bcc +
        inc q1+1
+       ldy zt1
        dey
-       lda (q0),y
        sta (q1),y
        dey
        bpl -
        rts

; ---- every frame: the colours of a new screen ----------------------------------
; the colour RAM of the field moves by (sdx, sdy) in place; cell (r, c) takes (r + sdy, c + sdx):
; columns ascending when the source lies to the right, rows ascending when it lies below
scrtop  lda #0
        sta cdone
        lda swdone
        bne +
        rts
+       lda #0
        sta swdone
!ifdef ONECOL
        rts                     ; one colour for all characters: the colour RAM stays
!endif
        lda #1
        sta cdone

        lda shfx                 ; offset = sdy * 40 + sdx (signed)
        sta zt0
        lda #0
        ldx shfx
        bpl +
        lda #$ff
+       sta zt1
        lda shfy
        beq +++
        bmi +
        lda zt0
        clc
        adc #40
        sta zt0
        lda zt1
        adc #0
        sta zt1
        jmp +++
+       lda zt0
        sec
        sbc #40
        sta zt0
        lda zt1
        sbc #0
        sta zt1
+++     lda shfx                ; the body: columns ascending (source to the right) or descending
        cmp #1
        bne +
        jsr csbodyap
        lda #<csbodya
        ldx #>csbodya
        jmp ++
+       lda shfx                ; the last column of the descending loop: 0, or 1 when 0 is new
        cmp #$ff
        bne +
        lda #0
        beq ++++
+       lda #$ff
++++    sta csbodybend+1
        sta csbodydend+1
        lda shfy                ; descending: rows ascending or descending
        bmi +
        jsr csbodybp
        lda #<csbodyb
        ldx #>csbodyb
        jmp ++
+       jsr csbodydp
        lda #<csbodyd
        ldx #>csbodyd
++      sta csvec
        stx csvec+1
        ldx #38                 ; the move
        lda shfx
        cmp #1
        bne +
        ldx #0
+       jsr csb
        lda shfx                ; the new column: from the characters
        beq +++
        ldy #38
        cmp #1
        beq +
        ldy #0
+       lda front
        bne +
        jsr cedgec0
        jmp +++
+       jsr cedgec4
+++     lda shfy                ; the new row: from the characters
        beq +++
        ldx #19
        cmp #1
        beq +
        ldx #0
+       txa
        clc
        adc #SROW0
        tax
        lda scrl,x
        sta q0
        sta q1
        lda scrh,x
        clc
        adc #$18
        sta q1+1
        lda scrh,x
        ldy front
        beq +
        clc
        adc #4
+       sta q0+1
        ldy #0                  ; (from the left: the beam comes from there)
-       lda (q0),y
        tax
        lda colt,x
        sta (q1),y
        iny
        lda (q0),y
        tax
        lda colt,x
        sta (q1),y
        iny
        cpy #40
        bne -
+++     rts
csb     jmp (csvec)
csvec   !word csbodya
; colour of the cell (row x, column zt0) from the character on the screen shown
cedge   txa
        clc
        adc #SROW0
        tax
        lda scrl,x
        clc
        adc zt0
        sta q0
        sta q1
        lda scrh,x
        adc #0
        sta q1+1
        ldy front
        beq +
        clc
        adc #4
+       sta q0+1
        lda q1+1
        clc
        adc #$18
        sta q1+1
        ldy #0
        lda (q0),y
        tax
        lda colt,x
        sta (q1),y
        rts

; ---- every frame, when there is time: the next screen, rooms to unpack -----------
; the back screen in steps (bbrow): 0 patch + columns 38..26, 1: 25..13, 2: 12..0 and the new
; row and column from the window
bgwork  lda cdone               ; the colours took the time of this frame
        beq +
        rts
+       lda dlg                 ; (the box is on the screen)
        bne bgw2
        lda wdx
        ora wdy
        beq bgw2
        lda bbok
        bne bgw2
        lda bbrow
        bne +
        jsr chpatch
        lda #25
        ldx #38
        jmp bgch
+       cmp #1
        bne +
        lda #12
        ldx #25
        jmp bgch
+       lda #$ff                ; the last columns, then the new row and column
        sta chend+1
        ldx #12
        jsr chbody
        lda wdy                 ; the new row from the window
        beq ++
        ldx #19
        cmp #1
        beq +
        ldx #0
+       stx zr
        lda tbx
        sta zbx
        lda tby
        sta zby
        lda front
        eor #1
        asl
        asl
        sta zdst
        jsr rrow
++      lda wdx                 ; the new column from the window
        beq +
        jsr rcolw
+       lda #1
        sta bbok
        rts
bgch    sta chend+1
        jsr chbody
        inc bbrow
        rts                     ; (no unpacking in this frame)
bgw2    lda cdone               ; the colours took the time of this frame
        bne bgwx
        lda bgqn
        beq bgwx
        lda bgph
        bne +
        ldx bgq                 ; start the first slot of the queue
        stx bgslot
        ldy sroom,x
        lda seclo,y
        sta bgs
        lda sechi,y
        sta bgs+1
        lda slotcl,x
        sta bgd
        lda slotch,x
        sta bgd+1
        lda #0
        sta bgn
        lda #1
        sta bgph
+       jsr bglz
        bcc bgwx
        lda bgph
        cmp #1
        bne +
        ldx bgslot              ; the flags next
        ldy sroom,x
        lda sflo,y
        sta bgs
        lda sfhi,y
        sta bgs+1
        lda slotfl,x
        sta bgd
        lda slotfh,x
        sta bgd+1
        lda #0
        sta bgn
        lda #2
        sta bgph
        rts
+       ldx bgslot              ; done: its actions, ready
        stx slx
        jsr slstate
        ldx slx
        lda #1
        sta sok,x
        jsr bgdrop
        jmp bldrows
bgwx    rts

; the unpacker in pieces: BGBYTES bytes at most; c set when the data ends
bglz    lda #BGBYTES
        sta zcnt
bl1     lda bgn
        bne bl2
        ldy #0
        lda (bgs),y
        inc bgs
        bne +
        inc bgs+1
+       tax
        bne +
        sec
        rts
+       bmi +
        stx bgn
        lda #0
        sta bgt
        jmp bl2
+       txa
        and #$7f
        clc
        adc #3
        sta bgn
        ldy #0
        lda bgd                 ; copy from bgd - offset
        sec
        sbc (bgs),y
        sta bgm
        iny
        lda bgd+1
        sbc (bgs),y
        sta bgm+1
        lda bgs
        clc
        adc #2
        sta bgs
        bcc +
        inc bgs+1
+       lda #1
        sta bgt
bl2     ldy #0
        lda bgt
        bne +
        lda (bgs),y
        inc bgs
        bne ++
        inc bgs+1
        jmp ++
+       lda (bgm),y
        inc bgm
        bne ++
        inc bgm+1
++      sta (bgd),y
        inc bgd
        bne +
        inc bgd+1
+       dec bgn
        dec zcnt
        bne bl1
        clc
        rts

; ---- sprites: object x on the screen? (c set, a = y of the sprite) -------------
sprvis  lda oy,x
        clc
        adc sdy16
        sta zt0
        lda #0
        adc sdy16+1
        bne svno
        lda zt0
        cmp #SPYMIN
        bcc svno
        cmp #SPYMAX+1
        bcs svno
        lda oxl,x               ; x on the screen 0..343
        clc
        adc sdx16
        sta zt1
        lda oxh,x
        adc sdx16+1
        bmi svno
        beq +
        cmp #2
        bcs svno
        lda zt1
        cmp #88
        bcs svno
+       lda zt0
        sec
        rts
svno    clc
        rts

; the char move: row r of the back screen from row r + wdy, column + wdx of the front screen
chpatch lda #<($c000+SROW0*40)   ; source: row wdy (-1..1) of the front screen + wdx
        sta zt0
        lda #>($c000+SROW0*40)
        sta zt1
        lda wdy
        beq ++
        bmi +
        lda zt0
        clc
        adc #40
        sta zt0
        bcc ++
        inc zt1
        jmp ++
+       lda zt0
        sec
        sbc #40
        sta zt0
        bcs ++
        dec zt1
++      lda wdx
        beq ++
        bmi +
        inc zt0
        bne ++
        inc zt1
        jmp ++
+       lda zt0
        bne +
        dec zt1
+       dec zt0
++      lda front
        beq +
        lda zt1
        clc
        adc #4
        sta zt1
+
        lda front               ; destination: the other screen
        eor #1
        asl
        asl
        sta zt2
        jmp chpatch2

; the new column of the back screen (38 or 0) from the window at (tbx, tby)
rcolw   ldy #38
        lda wdx
        bpl +
        ldy #0
+       sty zt2                 ; column on the screen
        tya
        clc
        adc tbx
        tax
        lda wcdiv,x
        sta c1
        lda wcmod,x
        sta c2
        lda #0
        sta zr
-       lda zr
        clc
        adc #SROW0
        tax
        lda scrl,x
        clc
        adc zt2
        sta q1
        lda scrh,x
        adc #0
        ldy front
        bne +
        clc
        adc #4
+       sta q1+1
        lda tby
        clc
        adc zr
        cmp #60
        bcs ++
        tax
        lda wrdiv,x
        sta c0
        asl
        adc c0
        adc c1
        tay
        lda smap,y
        tay
        lda wrmod,x
        tax
        lda slotcl,y
        clc
        adc rowl,x
        sta q0
        lda slotch,y
        adc rowh,x
        sta q0+1
        ldy c2
        lda (q0),y
        ldy #0
        sta (q1),y
++      inc zr
        lda zr
        cmp #20
        bne -
        rts

; ---- the HUD on both screens ---------------------------------------------------
hudsync ldx #199
-       lda $c000+HUDOFF,x
        sta $c400+HUDOFF,x
!ifdef HUDBOT
        sta $f800+HUDOFF-40,x
!endif
        dex
        cpx #$ff
        bne -
        rts

; the game ends: normal registers
scroff  sei
        lda #0
        sta mode
        sta vblnext
        sta hudnext
        sta $d015
        lda #$1b
        sta $d011
        lda #$c8
        sta $d016
        lda #$14
        sta $d018
        cli
        rts

; the events of the scrolling in the next list: the music, the band (HUD above)
screv   lda #MUSL
        ldy #4
        jsr addevt
!ifdef HUDBOT
        rts
!else
        lda #BANDL
        ldy #3
        jsr addevt
        lda #BANDL+8
        ldy #5
        jmp addevt
!endif
; an event: line a, type y
addevt  pha
        lda nev
        clc
        adc wb
        tax
        pla
        sta evline,x
        tya
        sta evtype,x
        inc nev
        rts

; ---- interrupt -----------------------------------------------------------------
; the music: other interrupts may come in between
evmus   inc evi
        ldx evi
        lda $d012               ; the next event: now already? then on the next line
        clc
        adc #1
        cmp evline,x
        bcs +
        lda evline,x
+       sta $d012
        lda musy
        bne +
        inc musy
        cli
        jsr musplay
        jsr sfxplay
        sei
        dec musy
+       jmp irqx

!ifdef HUDBOT
; end of the field: black from line 203 (extended colour + bitmap: an invalid mode), the values
; of the next frame; the HUD comes from the next interrupt (line 210)
fsplit  ldx #$7b
        lda #202
-       cmp $d012
        bcs -
        stx $d011
        lda #D16MAP
        sta $d016
        lda ahd18
        sta $d018
        jsr latch
        lda #1
        sta hudnext
        lda #209                ; the HUD, then the registers of the field
        sta $d012
        rts
; line 210: the HUD from line 211
hudon   ldx #$1b
        lda #210
-       cmp $d012
        bcs -
        stx $d011
        lda #0
        sta hudnext
        lda #1                  ; then the registers of the field
        sta vblnext
        lda #252
        sta $d012
        rts
; line 252: the field of the next frame
fieldregs
        lda afs
        sta $d011
        lda afx
        sta $d016
        lda ald18
        sta $d018
        lda #0
        sta vblnext
        ldx evi
        lda evline,x
        sta $d012
        rts
band    rts
bandoff rts
!else
hudon   rts
; end of the frame: the values of the next frame, the HUD registers
fsplit  jsr latch
        lda #$1b
        sta $d011
        lda #D16MAP
        sta $d016
        lda ahd18
        sta $d018
        rts
; the band: black from line 91 (extended colour + bitmap), the field from line 99
band    lda afs
        and #7
        ora #$78
        tax
        lda #90
-       cmp $d012
        bcs -
        stx $d011
        lda afx
        sta $d016
        lda ald18
        sta $d018
        rts
; the end of the band: the field from line 99
bandoff ldx afs
        lda #98
-       cmp $d012
        bcs -
        stx $d011
        rts
fieldregs
        rts
!endif
`
