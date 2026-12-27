package app

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"c64topdowngm/internal/gfx"
)

// All short guides: every film runs without an error, in both languages, and leaves the game as the
// step says. So a changed button or section is noticed here and not by a reader.
func TestHowtos(t *testing.T) {
	a := newTestApp(t)
	defer tr.setLanguage(tr.lang)
	ids := map[string]bool{}
	for _, l := range []string{"en", "de"} {
		tr.setLanguage(l)
		for i := range howtos() {
			h := &howtos()[i]
			if ids[h.id+l] {
				t.Errorf("guide %q twice", h.id)
			}
			ids[h.id+l] = true
			if findTopic(h.help).id != h.help {
				t.Errorf("%s: no help topic %q", h.id, h.help)
			}
			p := h.base(l == "de")
			for k := range h.steps {
				s := &h.steps[k]
				if s.text[0] == "" || s.text[1] == "" {
					t.Errorf("%s %d: text missing", h.id, k+1)
				}
				f := a.stepFilm(h, k, p)
				f.run()
				if f.err != "" {
					t.Errorf("%s %s, step %d: %s", l, h.id, k+1, f.err)
				}
				if f.g.modal != nil {
					t.Errorf("%s %s, step %d: a dialog is left open: %s", l, h.id, k+1, f.g.modal.Title())
				}
				p = f.result()
				if s.check != nil && !s.check(p) {
					t.Errorf("%s %s, step %d: the result is not what the text says", l, h.id, k+1)
				}
				// the games of the films can be built
				for _, o := range s.ops {
					if o.kind == fPlay {
						f.startGame()
						if f.err != "" {
							t.Errorf("%s step %d: %s", h.id, k+1, f.err)
						}
						f.emu = nil
						break
					}
				}
			}
		}
	}
	// every section named exists in the list of the films
	for k := range howSection {
		if !strings.Contains(strings.Join(filmSections, " "), k) {
			t.Errorf("unknown section %s", k)
		}
	}
}

// Pictures of the films, to look at: SHOTS=folder [HOW=id].
func TestHowtoShots(t *testing.T) {
	dir := os.Getenv("SHOTS")
	if dir == "" {
		t.Skip("SHOTS not set")
	}
	a := newTestApp(t)
	defer tr.setLanguage(tr.lang)
	tr.setLanguage("de")
	for i := range howtos() {
		h := &howtos()[i]
		if w := os.Getenv("HOW"); w != "" && !strings.Contains(w, h.id) {
			continue
		}
		p := h.base(true)
		for k := range h.steps {
			f := a.stepFilm(h, k, p)
			var shots []*gfx.Image
			n := 0
			for ; !f.done && n < 3000; n++ {
				f.step(40)
				f.camera(40, filmViewW, filmViewH)
				if n%30 == 29 {
					m := gfx.New(filmViewW, filmViewH)
					f.draw(m, gfx.Rect{X: 0, Y: 0, W: m.W, H: m.H}, a.th)
					shots = append(shots, m)
				}
			}
			fmt.Printf("%s %d: %.1f s\n", h.id, k+1, float64(n)*0.04)
			cols := 5
			sheet := gfx.New(cols*(filmViewW/2+4), (len(shots)+cols-1)/cols*(filmViewH/2+4))
			for j, m := range shots {
				ox, oy := j%cols*(filmViewW/2+4), j/cols*(filmViewH/2+4)
				for y := 0; y < filmViewH/2; y++ {
					for x := 0; x < filmViewW/2; x++ {
						sheet.Pix[(oy+y)*sheet.W+ox+x] = m.Pix[y*2*m.W+x*2]
					}
				}
			}
			shotApp(&App{img: sheet}, fmt.Sprintf("%s/how_%s_%d.png", dir, h.id, k+1))
			p = f.result()
		}
	}
}

// The window: search, keys, steps, "Show me where", opening an example.
func TestHowtoWindow(t *testing.T) {
	a := newTestApp(t)
	now := int64(1000)
	run := func(n int) {
		for i := 0; i < n; i++ {
			now += 40
			a.Tick(now)
			a.Frame()
			if a.RunDeferred() {
				a.Frame()
			}
		}
	}
	run(2)
	a.KeyDown(KeyF12, Mods{})
	run(2)
	if a.how == nil {
		t.Fatal("F12 opens nothing")
	}
	a.how.search.focus = true
	tool := a.ge.tool
	for _, c := range "door" {
		a.Char(c)
	}
	a.KeyDown('3', Mods{})
	a.in.MX, a.in.MY = a.how.rect.X+40, a.how.rect.Bottom()-60
	run(2)
	if a.how.search.String() != "door" || a.ge.tool != tool {
		t.Errorf("search %q, tool %d → %d", a.how.search.String(), tool, a.ge.tool)
	}
	if _, ok := a.ui.marks["how_i_door"]; !ok {
		t.Error("the door is not found")
	}
	r := a.ui.marks["how_i_door"].r
	click(a, r.X+20, r.Y+10)
	run(3)
	if a.how.id != "door" {
		t.Fatalf("guide %q", a.how.id)
	}
	r = a.ui.marks["how_next"].r
	click(a, r.X+20, r.Y+10)
	run(200) // the film comes to its end and begins again
	if a.how.step != 1 || a.how.film == nil || a.how.film.err != "" {
		t.Errorf("step %d", a.how.step)
	}
	for i := range howtos() {
		h := &howtos()[i]
		for k := range h.steps {
			a.howShow(h.id, k)
			a.howWhere(&h.steps[k])
			run(3)
			if a.modal != nil {
				t.Fatalf("%s: dialog", h.id)
			}
		}
	}
	a.howShow("key", 0)
	a.howOpen(howtoByID("key"))
	run(3)
	if a.ge.p.ActionAt(12, 9) == nil || a.ge.dirty {
		t.Error("the example is not open")
	}
	if _, _, err := a.ge.p.PRG(); err != nil {
		t.Error(err)
	}
}
