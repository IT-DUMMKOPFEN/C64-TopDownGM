package fli

import (
	"fmt"
	"strings"
)

// Asm: a small 6502 assembler with labels (port of C64GfxLib Asm6502) that writes the machine code and, at the
// same time, an ACME source that assembles to exactly the same bytes.
type Asm struct {
	origin int
	out    []byte
	labels map[string]int
	fix    []fixup
	src    strings.Builder
	pend   string // comment for the next line
}

type fixKind int

const (
	fixAbs fixKind = iota
	fixRel
	fixLow
	fixHigh
)

type fixup struct {
	off   int
	label string
	kind  fixKind
}

// PC: current address.
func (a *Asm) PC() int { return a.origin + len(a.out) }

// Source: the ACME source text so far.
func (a *Asm) Source() string { return a.src.String() }

// Note: a comment for the next instruction line.
func (a *Asm) Note(s string) *Asm { a.pend = s; return a }

func (a *Asm) line(s string) {
	if a.pend != "" {
		s = fmt.Sprintf("%-32s; %s", s, a.pend)
		a.pend = ""
	}
	a.src.WriteString("        " + s + "\n")
}

// Label defines a label at the current address.
func (a *Asm) Label(name string) *Asm {
	if _, ok := a.labels[name]; ok {
		panic("duplicate label " + name)
	}
	a.labels[name] = a.PC()
	a.src.WriteString(name + "\n")
	return a
}

// AddressOf a label.
func (a *Asm) AddressOf(name string) int {
	v, ok := a.labels[name]
	if !ok {
		panic("unknown label " + name)
	}
	return v
}

// Bytes: data bytes (written as !byte lines, 16 per line).
func (a *Asm) Bytes(b ...byte) *Asm {
	for i := 0; i < len(b); i += 16 {
		e := min(i+16, len(b))
		parts := make([]string, 0, 16)
		for _, v := range b[i:e] {
			parts = append(parts, fmt.Sprintf("$%02x", v))
		}
		a.line("!byte " + strings.Join(parts, ","))
	}
	a.out = append(a.out, b...)
	return a
}

// Text: bytes written as a string in the source (PETSCII-safe digits and letters only).
func (a *Asm) Text(s string) *Asm {
	a.line(fmt.Sprintf("!text \"%s\"", s))
	a.out = append(a.out, []byte(s)...)
	return a
}

func hex16(v int) string { return fmt.Sprintf("$%04x", v&0xFFFF) }

func (a *Asm) emit(src string, bytes ...int) *Asm {
	a.line(src)
	for _, b := range bytes {
		a.out = append(a.out, byte(b))
	}
	return a
}

var absOps = map[string]int{"lda": 0xAD, "sta": 0x8D, "stx": 0x8E, "cmp": 0xCD, "bit": 0x2C, "jsr": 0x20, "jmp": 0x4C,
	"lda,x": 0xBD, "sta,x": 0x9D, "sta,y": 0x99}

// Abs: absolute addressing with a number; mode "" , "x" or "y".
func (a *Asm) Abs(mn string, addr int, mode string) *Asm {
	key, suf := mn, ""
	if mode != "" {
		key, suf = mn+","+mode, ","+mode
	}
	if addr < 0x100 {
		mn += "+2" // ACME would choose zero page
	}
	return a.emit(fmt.Sprintf("%s %s%s", mn, hex16(addr), suf), absOps[key], addr&0xFF, (addr>>8)&0xFF)
}

// Assemble resolves the labels and returns the machine code.
func (a *Asm) Assemble() []byte {
	b := append([]byte(nil), a.out...)
	for _, f := range a.fix {
		t := a.AddressOf(f.label)
		switch f.kind {
		case fixRel:
			rel := t - (a.origin + f.off + 1)
			if rel < -128 || rel > 127 {
				panic("branch out of range: " + f.label)
			}
			b[f.off] = byte(rel)
		case fixLow:
			b[f.off] = byte(t)
		case fixHigh:
			b[f.off] = byte(t >> 8)
		default:
			b[f.off], b[f.off+1] = byte(t), byte(t>>8)
		}
	}
	return b
}

// PRG: machine code with load address.
func (a *Asm) PRG() []byte {
	body := a.Assemble()
	return append([]byte{byte(a.origin), byte(a.origin >> 8)}, body...)
}

// ACME: the complete source for ACME (acme --cpu 6510 --format cbm --outfile name.prg name.asm).
func (a *Asm) ACME(title, prgName string) string {
	var sb strings.Builder
	for _, l := range strings.Split(title, "\n") {
		sb.WriteString("; " + l + "\n")
	}
	sb.WriteString(";\n; Assemble with: acme --cpu 6510 --format cbm --outfile " + prgName + " <this file>\n\n")
	sb.WriteString("        !cpu 6510\n")
	sb.WriteString(fmt.Sprintf("        * = $%04x\n\n", a.origin))
	sb.WriteString(a.src.String())
	return sb.String()
}
