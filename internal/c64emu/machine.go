// Package c64emu is a small PAL C64 for running and previewing generated intros: a cycle-exact 6510,
// RAM with the I/O area, the VIC raster (63 cycles × 312 lines, raster IRQ, badlines that stop the CPU)
// and a character-mode display that is drawn line by line. No ROMs are included; programs that switch the
// ROMs off ($01 = $35) and use their own interrupt vectors run as on a real C64. Sprites are drawn inside the
// display window (no collisions); hires and multicolour bitmaps are shown; sound goes to the SID set in Machine.SID.
package c64emu

import (
	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/m6502"
)

const (
	CyclesPerLine = 63
	Lines         = 312

	// Display picture: 384 × 272 pixels (32 pixels of border left and right, lines 16..287)
	ScreenW   = 384
	ScreenH   = 272
	firstLine = 16
)

// Write is one write to an I/O register, for timing checks.
type Write struct {
	Cycle uint64
	Addr  uint16
	Val   byte
}

// Machine is the C64.
type Machine struct {
	RAM      [65536]byte
	Color    [1024]byte
	VIC      [64]byte
	CPU      *m6502.CPU
	cyc      uint64
	irqLatch byte   // $D019 bits
	irqSince uint64 // cycle the IRQ line went low (valid while asserted)
	irqLow   bool
	cia1ICR  byte
	ciaPA    byte
	DD00     byte
	Space    bool   // space key held
	Fire     bool   // fire button of the joystick in port 2 held
	Joy      byte   // directions of the joystick in port 2 held: bit 0 up, 1 down, 2 left, 3 right
	Pixels   []byte // ScreenW × ScreenH colour indexes of the last drawn lines
	Frame    uint64
	// LogIO records all writes to $D000-$DFFF while set
	LogIO bool
	IOLog []Write
	// SID gets the writes to the sound chip ($D400-$D7FF) when set
	SID interface{ Write(reg, val byte) }
	// Stop is set when the program jumps to the reset routine ($FCE2) or the CPU jams
	Stopped bool
	// HideSprites leaves the sprites out of the picture (tests)
	HideSprites bool
	// the video logic of the VIC: row counter, video counter and its base, display or idle state
	vc, vcbase int
	rc         int
	display    bool
	vborder    bool
}

// New machine with a PRG loaded and the CPU at start.
func New(prg []byte, start uint16) *Machine {
	m := &Machine{Pixels: make([]byte, ScreenW*ScreenH), DD00: 3, ciaPA: 0xFF}
	m.RAM[1] = 0x37
	m.VIC[0x11] = 0x1B
	m.VIC[0x16] = 0xC8
	m.VIC[0x18] = 0x15
	m.VIC[0x20] = 14
	m.VIC[0x21] = 6
	if len(prg) > 2 {
		load := int(prg[0]) | int(prg[1])<<8
		copy(m.RAM[load:], prg[2:])
	}
	m.CPU = m6502.New(m)
	m.CPU.PC = start
	return m
}

// Line and cycle in the line of the current cycle.
func (m *Machine) Line() int      { return int(m.cyc/CyclesPerLine) % Lines }
func (m *Machine) LineCycle() int { return int(m.cyc % CyclesPerLine) }
func (m *Machine) Cycle() uint64  { return m.cyc }

func (m *Machine) badline(line int) bool {
	return line >= 0x30 && line <= 0xF7 && line&7 == int(m.VIC[0x11]&7) && m.VIC[0x11]&0x10 != 0
}

// tick advances one cycle: raster compare and drawing.
func (m *Machine) tick() {
	m.cyc++
	lc := m.LineCycle()
	line := m.Line()
	if (lc == 0 && line != 0) || (lc == 1 && line == 0) {
		cmp := int(m.VIC[0x12]) | int(m.VIC[0x11]&0x80)<<1
		if line == cmp {
			m.irqLatch |= 1
			m.updateIRQ()
		}
		if line == 0 {
			m.Frame++
			m.vcbase = 0
		}
	}
	switch lc {
	case 14:
		m.vc = m.vcbase
		if m.badline(line) {
			m.rc = 0
			m.display = true
		}
		m.border(line)
		m.drawLine(line)
		if m.display {
			m.vc += 40
		}
	case 58:
		if m.rc == 7 {
			m.vcbase = m.vc
			if !m.badline(line) {
				m.display = false
			}
		}
		if m.display {
			m.rc = (m.rc + 1) & 7
		}
	}
}

// border: the vertical border flip-flop (25 rows: off at 51, on at 251; 24 rows: 55, 247).
func (m *Machine) border(line int) {
	rsel, den := m.VIC[0x11]&8 != 0, m.VIC[0x11]&0x10 != 0
	switch {
	case line == 51 && rsel && den, line == 55 && !rsel && den:
		m.vborder = false
	case line == 251 && rsel, line == 247 && !rsel:
		m.vborder = true
	}
}

func (m *Machine) updateIRQ() {
	low := m.irqLatch&m.VIC[0x1A]&0x0F != 0
	if low && !m.irqLow {
		m.irqSince = m.cyc
	}
	m.irqLow = low
}

// IRQAt: the CPU asks whether the IRQ line was low at a cycle.
func (m *Machine) IRQAt(c uint64) bool { return m.irqLow && m.irqSince <= c }

// stall: before a read in cycles 12..54 of a badline the CPU waits until cycle 55.
func (m *Machine) stall(write bool) {
	if !m.badline(m.Line()) {
		return
	}
	lc := m.LineCycle()
	if (!write && lc >= 12 && lc <= 54) || (write && lc >= 15 && lc <= 54) {
		for m.LineCycle() != 55 {
			m.tick()
		}
	}
}

func (m *Machine) io() bool { return m.RAM[1]&3 != 0 && m.RAM[1]&4 != 0 }

// Read is one CPU read cycle.
func (m *Machine) Read(a uint16) byte {
	m.stall(false)
	v := m.peek(a)
	m.tick()
	return v
}

// Write is one CPU write cycle.
func (m *Machine) Write(a uint16, v byte) {
	m.stall(true)
	m.poke(a, v)
	m.tick()
}

func (m *Machine) peek(a uint16) byte {
	if a >= 0xD000 && a < 0xE000 && m.io() {
		switch {
		case a < 0xD400:
			r := a & 0x3F
			switch r {
			case 0x11:
				return m.VIC[0x11]&0x7F | byte(m.Line()>>1)&0x80
			case 0x12:
				return byte(m.Line())
			case 0x19:
				v := m.irqLatch | 0x70
				if m.irqLow {
					v |= 0x80
				}
				return v
			}
			if r >= 0x20 && r <= 0x2E {
				return m.VIC[r] | 0xF0
			}
			return m.VIC[r]
		case a < 0xD800:
			return 0
		case a < 0xDC00:
			return m.Color[a&0x3FF] | 0xF0
		case a < 0xDD00:
			switch a & 0x0F {
			case 0x00: // port A: keyboard columns out, joystick 2 in (bit 4 = fire, low active)
				v := m.ciaPA &^ (m.Joy & 0x0F)
				if m.Fire {
					v &^= 0x10
				}
				return v
			case 0x01:
				if m.Space && m.ciaPA&0x80 == 0 {
					return 0xEF
				}
				return 0xFF
			case 0x0D:
				v := m.cia1ICR
				m.cia1ICR = 0
				return v
			}
			return 0xFF
		default:
			if a&0x0F == 0 {
				return m.DD00
			}
			return 0
		}
	}
	if a == 0xFCE2 && m.RAM[1]&2 != 0 {
		m.Stopped = true
	}
	if a >= 0xA000 && a < 0xC000 && m.RAM[1]&3 == 3 {
		return 0x60 // BASIC ROM (not emulated): RTS bytes instead of the RAM below
	}
	return m.RAM[a]
}

func (m *Machine) poke(a uint16, v byte) {
	if a >= 0xD000 && a < 0xE000 && m.io() {
		if m.LogIO {
			m.IOLog = append(m.IOLog, Write{m.cyc, a, v})
		}
		switch {
		case a < 0xD400:
			r := a & 0x3F
			switch r {
			case 0x19:
				m.irqLatch &^= v & 0x0F
				m.updateIRQ()
				return
			case 0x1A:
				m.VIC[r] = v & 0x0F
				m.updateIRQ()
				return
			}
			m.VIC[r] = v
		case a < 0xD800:
			if m.SID != nil {
				m.SID.Write(byte(a&0x1F), v)
			}
		case a < 0xDC00:
			m.Color[a&0x3FF] = v & 0x0F
		case a < 0xDD00:
			if a&0x0F == 0 {
				m.ciaPA = v
			}
		default:
			if a&0x0F == 0 {
				m.DD00 = v | 0xFC
			}
		}
		return
	}
	m.RAM[a] = v
}

// Run executes until n frames have passed (or the program stopped).
func (m *Machine) Run(frames int) {
	end := m.Frame + uint64(frames)
	for m.Frame < end && !m.Stopped {
		m.CPU.Step()
		if m.CPU.Jammed {
			m.Stopped = true
		}
	}
}

// --- display -------------------------------------------------------------------------------------

func (m *Machine) vicRead(a uint16) byte {
	bank := uint16(3-(m.DD00&3)) * 0x4000
	a &= 0x3FFF
	if (bank == 0 || bank == 0x8000) && a >= 0x1000 && a < 0x2000 {
		return c64.CharsetUpper[a&0x7FF]
	}
	return m.RAM[bank|a]
}

// drawLine draws one raster line with the registers as they are now (cycle 14 of the line).
func (m *Machine) drawLine(line int) {
	y := line - firstLine
	if y < 0 || y >= ScreenH {
		return
	}
	row := m.Pixels[y*ScreenW : (y+1)*ScreenW]
	border := m.VIC[0x20] & 15
	d11, d16 := m.VIC[0x11], m.VIC[0x16]
	if m.vborder || d11&0x10 == 0 {
		for i := range row {
			row[i] = border
		}
		return
	}
	left, right := 32, 352
	if d16&8 == 0 {
		left, right = 39, 343
	}
	bg := m.VIC[0x21] & 15
	ry := m.rc
	ecm := d11&0x40 != 0
	invalid := ecm && (d16&0x10 != 0 || d11&0x20 != 0) // ECM with multicolour or bitmap: black
	scr := uint16(m.VIC[0x18]>>4) * 0x400
	chs := uint16((m.VIC[0x18]>>1)&7) * 0x800
	mc := d16&0x10 != 0
	xs := int(d16 & 7)
	for x := 0; x < ScreenW; x++ {
		if x < left || x >= right {
			row[x] = border
			continue
		}
		px := x - 32 - xs
		if px < 0 {
			row[x] = bg
			continue
		}
		if invalid {
			row[x] = 0
			continue
		}
		if !m.display { // idle: the last byte of the bank, black on the background
			a := uint16(0x3fff)
			if ecm {
				a = 0x39ff
			}
			if m.vicRead(a)&(0x80>>(px&7)) != 0 {
				row[x] = 0
			} else {
				row[x] = bg
			}
			continue
		}
		col := px / 8
		cell := uint16(m.vc+col) & 0x3ff
		ch := m.vicRead(scr + cell)
		cc := m.Color[cell] & 15
		if d11&0x20 != 0 { // bitmap
			bm := uint16(m.VIC[0x18]&8) << 10
			bits := m.vicRead(bm + (uint16(m.vc+col)&0x3ff)*8 + uint16(ry&7))
			if mc {
				switch bits >> (6 - (px & 6)) & 3 {
				case 0:
					row[x] = bg
				case 1:
					row[x] = ch >> 4
				case 2:
					row[x] = ch & 15
				default:
					row[x] = cc
				}
			} else if bits&(0x80>>(px&7)) != 0 {
				row[x] = ch >> 4
			} else {
				row[x] = ch & 15
			}
			continue
		}
		if ecm { // extended background colour: 64 characters, the background from bits 6-7
			bits := m.vicRead(chs + uint16(ch&63)*8 + uint16(ry&7))
			if bits&(0x80>>(px&7)) != 0 {
				row[x] = cc
			} else {
				row[x] = m.VIC[0x21+int(ch>>6)] & 15
			}
			continue
		}
		bits := m.vicRead(chs + uint16(ch)*8 + uint16(ry&7))
		if mc && cc&8 != 0 {
			v := bits >> (6 - (px & 6)) & 3
			switch v {
			case 0:
				row[x] = bg
			case 1:
				row[x] = m.VIC[0x22] & 15
			case 2:
				row[x] = m.VIC[0x23] & 15
			default:
				row[x] = cc & 7
			}
			continue
		}
		if mc {
			cc &= 7
		}
		if bits&(0x80>>(px&7)) != 0 {
			row[x] = cc
		} else {
			row[x] = bg
		}
	}
	m.drawSprites(line, row[left:right], left, scr)
}

// drawSprites puts the sprites of a raster line over the display window (sprite 0 in front).
func (m *Machine) drawSprites(line int, win []byte, left int, scr uint16) {
	en := m.VIC[0x15]
	if en == 0 || m.HideSprites {
		return
	}
	for n := 7; n >= 0; n-- {
		bit := byte(1) << n
		if en&bit == 0 {
			continue
		}
		ey, ex := 1, 1
		if m.VIC[0x17]&bit != 0 {
			ey = 2
		}
		if m.VIC[0x1D]&bit != 0 {
			ex = 2
		}
		r := line - (int(m.VIC[1+2*n]) + 1)
		if r < 0 || r >= 21*ey {
			continue
		}
		r /= ey
		ptr := uint16(m.vicRead(scr+0x3F8+uint16(n))) * 64
		var d [3]byte
		for i := range d {
			d[i] = m.vicRead(ptr + uint16(r*3+i))
		}
		sx := int(m.VIC[2*n]) | int(m.VIC[0x10]&bit)<<(8-n)
		col := m.VIC[0x27+n] & 15
		mc := m.VIC[0x1C]&bit != 0
		for p := 0; p < 24; p++ {
			var c byte
			if mc {
				switch (d[p/8] >> (6 - uint(p&6))) & 3 {
				case 0:
					continue
				case 1:
					c = m.VIC[0x25] & 15
				case 2:
					c = col
				default:
					c = m.VIC[0x26] & 15
				}
			} else {
				if d[p/8]&(0x80>>uint(p&7)) == 0 {
					continue
				}
				c = col
			}
			for e := 0; e < ex; e++ {
				x := sx + 8 + p*ex + e - left
				if x >= 0 && x < len(win) {
					win[x] = c
				}
			}
		}
	}
}
