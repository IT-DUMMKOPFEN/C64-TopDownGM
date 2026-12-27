package game

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The exported source is accepted by the real ACME with the command from the help and gives the
// same program (where ACME is installed).
func TestACME(t *testing.T) {
	acme, err := exec.LookPath("acme")
	if err != nil {
		t.Skip("no acme")
	}
	for _, scroll := range []bool{false, true} {
		p := Example()
		p.Scroll = scroll
		prg, _, err := p.PRG()
		if err != nil {
			t.Fatal(err)
		}
		src, _, _ := p.Source()
		dir := t.TempDir()
		asm, out := filepath.Join(dir, "g.asm"), filepath.Join(dir, "g.prg")
		os.WriteFile(asm, []byte(src), 0o644)
		if msg, err := exec.Command(acme, "--cpu", "6510", "-f", "cbm", "-o", out, asm).CombinedOutput(); err != nil {
			t.Fatalf("scroll %v: %v\n%.600s", scroll, err, msg)
		}
		if got, _ := os.ReadFile(out); !bytes.Equal(got, prg) {
			t.Errorf("scroll %v: ACME makes another program", scroll)
		}
	}
}
