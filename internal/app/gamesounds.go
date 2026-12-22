package app

import (
	"fmt"
	"math/rand"
	"time"

	"c64topdowngm/internal/audio"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- Sounds: one sound per event, the sound generator and the own sounds -------------------------------

// soundName: the name of sound i of the project ("none" for -1).
func (a *App) soundName(i int) string {
	s, ok := a.ge.p.SoundAt(i)
	if !ok {
		return T("none")
	}
	if i < len(game.SoundLibrary) {
		return T(s.Name)
	}
	return "★ " + s.Name
}

// playSound plays a sound as the C64 game does.
func (a *App) playSound(s game.Sound) {
	if !audio.Available() {
		a.setStatus(T("No sound output found: ") + audio.Error().Error())
		return
	}
	audio.Play(game.SoundPCM(s))
}

// soundText: a short line about the settings of a sound.
func soundText(s game.Sound) string {
	w := map[byte]string{0x10: "Triangle", 0x20: "Saw", 0x40: "Pulse", 0x80: "Noise"}[s.Wave&0xF0]
	return fmt.Sprintf("%s · %d %s · ADSR %X%X%X%X", T(w), s.Len, T("frames"), s.AD>>4, s.AD&15, s.SR>>4, s.SR&15)
}

func (a *App) gameSoundsPanel(x, y, w int) int {
	e := a.ge
	p := e.p
	m := a.img
	th := a.th
	u := &a.ui
	n := p.NumSounds()
	// one sound per event: click for the next one, ▶ listens
	for ev := 0; ev < game.SndEvents; ev++ {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 120, H: 22}, game.SoundEventNames[ev], th.Text)
		r := gfx.Rect{X: x + 122, Y: y, W: w - 122 - 26, H: 22}
		if u.Button("ge_snd"+itoa(ev), r, a.soundName(p.Sounds[ev])) {
			e.push()
			p.Sounds[ev]++
			if p.Sounds[ev] >= n {
				p.Sounds[ev] = -1
			}
		}
		u.Tip("ge_snd"+itoa(ev), r, "Click for the next sound (the library, then your own sounds ★)")
		pr := gfx.Rect{X: r.Right() + 4, Y: y, W: 22, H: 22}
		if s, ok := p.SoundAt(p.Sounds[ev]); u.ButtonEx("ge_sndp"+itoa(ev), pr, "▶", false, ok) {
			a.playSound(s)
		}
		u.Tip("ge_sndp"+itoa(ev), pr, "Listen")
		y += 26
	}
	y += 6
	// the generator
	m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, T("Sound generator"), th.Text)
	y += 22
	gr := gfx.Rect{X: x, Y: y, W: w, H: 0}
	bw := (w - 8) / 3
	for k := 0; k < game.GenKinds; k++ {
		br := gfx.Rect{X: x + (k%3)*(bw+4), Y: y + (k/3)*26, W: bw, H: 22}
		if u.ButtonEx("ge_sgk"+itoa(k), br, game.GenKindNames[k], e.sgKind == k, true) {
			e.sgKind, e.sgEvent = k, game.GenKindEvent[k]
		}
	}
	y += 54
	if e.sgRand == nil {
		e.sgRand = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	hw := (w - 4 - 26) / 2
	rr := gfx.Rect{X: x, Y: y, W: hw, H: 24}
	if u.ButtonEx("ge_sgen", rr, "Random", true, true) {
		e.sgSound = game.RandomSound(e.sgKind, e.sgRand)
		e.sgSound.Name = p.GenName(T(game.GenKindNames[e.sgKind]))
		if !e.sgHave {
			e.sgEvent = game.GenKindEvent[e.sgKind]
		}
		e.sgHave = true
		a.playSound(e.sgSound)
	}
	u.Tip("ge_sgen", rr, "Makes a new sound of the chosen kind by chance and plays it")
	pr := gfx.Rect{X: rr.Right() + 4, Y: y, W: 22, H: 24}
	if u.ButtonEx("ge_sgplay", pr, "▶", false, e.sgHave) {
		a.playSound(e.sgSound)
	}
	u.Tip("ge_sgplay", pr, "Listen")
	ur := gfx.Rect{X: pr.Right() + 4, Y: y, W: x + w - pr.Right() - 4, H: 24}
	if u.ButtonEx("ge_sguse", ur, "Use", false, e.sgHave) {
		e.push()
		p.Sounds[e.sgEvent] = p.AddSound(e.sgSound)
		a.setStatus(fmt.Sprintf(T("%s is now the sound of: %s"), e.sgSound.Name, T(game.SoundEventNames[e.sgEvent])))
		e.sgSound.Name = p.GenName(T(game.GenKindNames[e.sgKind]))
	}
	u.Tip("ge_sguse", ur, "Keeps the sound in the game and gives it to the event below")
	y += 28
	m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 120, H: 22}, "for:", th.TextDim)
	er := gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 22}
	if u.Button("ge_sgev", er, game.SoundEventNames[e.sgEvent]) {
		e.sgEvent = (e.sgEvent + 1) % game.SndEvents
	}
	u.Tip("ge_sgev", er, "Click for the next event")
	y += 26
	if e.sgHave {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 20}, e.sgSound.Name+": "+soundText(e.sgSound), th.TextDim)
		y += 22
	}
	gr.H = y - gr.Y
	u.mark("ge_sgbox", gr)
	// the own sounds
	if len(p.CustomSounds) > 0 {
		y += 4
		m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, T("Own sounds"), th.Text)
		y += 22
		del := -1
		for k, s := range p.CustomSounds {
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w - 56, H: 22}, "★ "+s.Name, th.Text)
			u.Tip("ge_cs"+itoa(k), gfx.Rect{X: x, Y: y, W: w - 56, H: 22}, soundText(s))
			if u.Button("ge_csp"+itoa(k), gfx.Rect{X: x + w - 50, Y: y, W: 22, H: 22}, "▶") {
				a.playSound(s)
			}
			if u.Button("ge_csd"+itoa(k), gfx.Rect{X: x + w - 24, Y: y, W: 22, H: 22}, "✕") {
				del = k
			}
			u.Tip("ge_csd"+itoa(k), gfx.Rect{X: x + w - 24, Y: y, W: 22, H: 22}, "Delete this sound (events with it get none)")
			y += 26
		}
		if del >= 0 {
			e.push()
			p.RemoveSound(del)
		}
	}
	return y
}

// tutWalkSound: the tutorial makes a walking sound for the hero.
func (a *App) tutWalkSound() {
	e := a.ge
	e.push()
	s := game.RandomSound(game.GenWalk, rand.New(rand.NewSource(64)))
	s.Name = e.p.GenName(T(game.GenKindNames[game.GenWalk]))
	e.p.Sounds[game.SndWalk] = e.p.AddSound(s)
	e.sgKind, e.sgSound, e.sgHave, e.sgEvent = game.GenWalk, s, true, game.SndWalk
}

// soundCheck (Help → Test the sound): plays three effects one after the other and says which
// sound output is used.
func (a *App) soundCheck() {
	if !audio.Available() {
		a.host.Info(AppName, T("No sound output found:")+"\n\n"+audio.Error().Error())
		return
	}
	var pcm []int16
	for _, i := range []int{0, 2, 6} {
		pcm = append(pcm, game.SoundPCM(game.SoundLibrary[i])...)
		pcm = append(pcm, make([]int16, 4000)...)
	}
	audio.Play(pcm)
	a.setStatus(fmt.Sprintf(T("Sound test: three effects through %s – do you hear them?"), audio.Backend()))
}
