package game

// A small LZ packer for the C64 (byte oriented, fast to unpack):
//   $00            end
//   $01..$7F n     n literal bytes follow
//   $80..$FF       a copy of (b & $7F) + 3 bytes from offset (2 bytes, 1..65535) back

// Pack packs data.
func Pack(data []byte) []byte {
	var out []byte
	var lit []byte
	flush := func() {
		for len(lit) > 0 {
			n := min(len(lit), 127)
			out = append(out, byte(n))
			out = append(out, lit[:n]...)
			lit = lit[n:]
		}
	}
	head := map[uint32][]int{}
	key := func(i int) uint32 { return uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 }
	add := func(i int) {
		if i+2 < len(data) {
			k := key(i)
			l := head[k]
			if len(l) >= 32 {
				l = l[1:]
			}
			head[k] = append(l, i)
		}
	}
	i := 0
	for i < len(data) {
		bestLen, bestOff := 0, 0
		if i+2 < len(data) {
			cands := head[key(i)]
			for c := len(cands) - 1; c >= 0; c-- {
				j := cands[c]
				if i-j > 65535 {
					break
				}
				n := 0
				for i+n < len(data) && n < 130 && data[j+n] == data[i+n] {
					n++
				}
				if n > bestLen {
					bestLen, bestOff = n, i-j
				}
			}
		}
		if bestLen >= 4 {
			flush()
			out = append(out, byte(0x80|(bestLen-3)), byte(bestOff), byte(bestOff>>8))
			for k := 0; k < bestLen; k++ {
				add(i + k)
			}
			i += bestLen
			continue
		}
		lit = append(lit, data[i])
		add(i)
		i++
	}
	flush()
	return append(out, 0)
}

// Unpack is the reference unpacker (for tests).
func Unpack(p []byte) []byte {
	var out []byte
	for i := 0; i < len(p); {
		t := int(p[i])
		i++
		switch {
		case t == 0:
			return out
		case t < 0x80:
			out = append(out, p[i:i+t]...)
			i += t
		default:
			n := t&0x7F + 3
			off := int(p[i]) | int(p[i+1])<<8
			i += 2
			for k := 0; k < n; k++ {
				out = append(out, out[len(out)-off])
			}
		}
	}
	return out
}

// lzAsm: the unpacker; lzsrc / lzdst in the zero page, y = 0 on entry not needed.
const lzAsm = `
; unpack from (lzsrc) to (lzdst)
unpack  ldy #0
lzn     lda (lzsrc),y
        inc lzsrc
        bne +
        inc lzsrc+1
+       tax
        bne +
        rts
+       bmi lzm
-       lda (lzsrc),y           ; x literal bytes
        sta (lzdst),y
        inc lzsrc
        bne +
        inc lzsrc+1
+       inc lzdst
        bne +
        inc lzdst+1
+       dex
        bne -
        jmp lzn
lzm     txa                     ; copy (x & $7f) + 3 bytes
        and #$7f
        clc
        adc #3
        tax
        lda lzdst
        sec
        sbc (lzsrc),y
        sta lzcp
        inc lzsrc
        bne +
        inc lzsrc+1
+       lda lzdst+1
        sbc (lzsrc),y
        sta lzcp+1
        inc lzsrc
        bne +
        inc lzsrc+1
+
-       lda (lzcp),y
        sta (lzdst),y
        inc lzcp
        bne +
        inc lzcp+1
+       inc lzdst
        bne +
        inc lzdst+1
+       dex
        bne -
        jmp lzn
`
