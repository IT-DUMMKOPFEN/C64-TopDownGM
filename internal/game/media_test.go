package game

import (
	"encoding/binary"
	"os"
	"testing"

	"c64topdowngm/internal/asm6502"
	"c64topdowngm/internal/c64emu"
)

func fakeSID(load int) ([]byte, int) {
	src := "*= $" + hex4(load) + `
init    lda #0
        sta calls
        sta calls+1
        rts
play    inc calls
        bne +
        inc calls+1
+       ldx #40
-       dex
        bne -
        rts
calls   !word 0
`
	r, err := asm6502.Assemble(src)
	if err != nil {
		panic(err)
	}
	h := make([]byte, 0x7C)
	copy(h, "PSID")
	be := binary.BigEndian
	be.PutUint16(h[4:], 2)
	be.PutUint16(h[6:], 0x7C)
	be.PutUint16(h[10:], uint16(r.Labels["init"]))
	be.PutUint16(h[12:], uint16(r.Labels["play"]))
	be.PutUint16(h[14:], 1)
	be.PutUint16(h[16:], 1)
	return append(h, r.PRG()...), r.Labels["calls"]
}

func hex4(v int) string {
	const d = "0123456789abcdef"
	return string([]byte{d[v>>12&15], d[v>>8&15], d[v>>4&15], d[v&15]})
}

func TestPictureAndMusic(t *testing.T) {
	data, err := os.ReadFile("/home/claude/ricardoquesada/vchar64/tests/athena-tob.koa")
	if err != nil {
		t.Skip(err)
	}
	p := testGame()
	pic, err := PictureFromFile("athena-tob.koa", data)
	if err != nil {
		t.Fatal(err)
	}
	p.TitlePic = pic
	sid, calls := fakeSID(0x1000)
	p.SID = sid
	prg, rep, err := p.PRG()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d bytes up to $%04x", rep.Bytes, rep.End)
	m := c64emu.New(prg, 0x0810)
	r, _ := asm6502.Assemble(func() string { s, _, _ := p.Source(); return s }())
	start := r.Labels["start"]
	m = c64emu.New(prg, uint16(start))
	m.Run(60)
	px := pic.Pixels()
	bad := 0
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			if int(m.Pixels[(51+y-16)*c64emu.ScreenW+32+x]&15) != px[y*320+x] {
				bad++
			}
		}
	}
	if bad > 0 {
		t.Fatalf("title picture: %d pixels differ", bad)
	}
	c0 := int(m.RAM[calls]) | int(m.RAM[calls+1])<<8
	press(m)
	m.Run(60)
	c1 := int(m.RAM[calls]) | int(m.RAM[calls+1])<<8
	if m.RAM[0x15] != 1 || c1-c0 < 50 {
		t.Fatalf("game with music: mode %d, play called %d times", m.RAM[0x15], c1-c0)
	}
	if os.Getenv("GAME_SHOT5") != "" {
		savePNG(t, m, os.Getenv("GAME_SHOT5"))
	}
}
