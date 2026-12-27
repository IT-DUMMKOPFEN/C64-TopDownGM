package app

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/font"
	"c64topdowngm/internal/game"
	"c64topdowngm/internal/gfx"
)

// --- left panel: what is painted ------------------------------------------------------------------

func (a *App) gameLeft(x, y, w int) int {
	e := a.ge
	if e.view == 1 {
		return a.gameLeftHUD(x, y, w)
	}
	u := &a.ui
	m := a.img
	th := a.th
	var open bool
	if y, open = a.edSection("ge.Act", "Actions", y, 0); open {
		for k := 1; k < game.ActKinds; k++ {
			r := gfx.Rect{X: x, Y: y, W: w, H: 22}
			if u.ButtonEx("ge_k"+itoa(k), r, "", e.kind == k && e.tool == gePaint, true) {
				e.kind, e.tool = k, gePaint
				a.gameTplDefaults()
			}
			sw := gfx.Rect{X: r.X + 4, Y: r.Y + 4, W: 14, H: 14}
			m.Fill(sw, gameActColors[k])
			m.TextC(font.UI, sw, gameActLetters[k], 0)
			m.TextL(font.UI, gfx.Rect{X: r.X + 24, Y: r.Y, W: r.W - 26, H: r.H}, game.ActNames[k], th.Text)
			y += 24
		}
		y += 4
	}
	// settings of the action painted (or of the selected cell)
	target := &e.tpl
	kind := e.kind
	title := "New actions"
	if e.tool == geSelect && e.selX >= 0 {
		if ac := e.p.ActionAt(e.selX, e.selY); ac != nil {
			target, kind = ac, ac.Kind
			title = "Selected cell"
		}
	}
	if y, open = a.edSection("ge.Props", title, y, 0); open {
		y = a.panelText(x, y, w, game.ActNames[kind], false)
		changed := false
		num := func(label string, v *int, lo, hi int, tip string) {
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, label, th.Text)
			r := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
			if nv := u.Spinner("ge_p_"+label, r, *v, lo, hi, 1, ""); nv != *v {
				if target != &e.tpl && !changed {
					e.push()
				}
				*v = nv
				changed = true
			}
			u.Tip("ge_p_"+label, r, tip)
			y += 26
		}
		switch kind {
		case game.ActStart:
			num("Number", &target.N, 1, 32, "Start 1 is where the game begins")
			num("Back to goal", &target.Target, 0, 32, "Walking onto this start again leads back to this goal (0: nowhere)")
		case game.ActGoal:
			num("Number", &target.N, 1, 32, "Number of the goal")
			num("Leads to start", &target.Target, 0, 32, "The start the player goes to (0: the game is won)")
		case game.ActStory:
			num("Story point", &target.N, 1, 100, "Works only after the story point before it")
		case game.ActDoor:
			y = a.doorPanel(x, y, w, target, func() {
				if target != &e.tpl && !changed {
					e.push()
				}
				changed = true
			})
		case game.ActEnemy:
			en := target.Enemy + 1
			num("Enemy type", &en, 1, 5, "Which of the 5 enemy types (sprites, speed, hits)")
			target.Enemy = en - 1
			y = a.panelText(x, y, w, "Behaviour:", true)
			for ai := 0; ai < game.AIs; ai++ {
				if u.Radio("ge_ai"+itoa(ai), gfx.Rect{X: x, Y: y, W: w, H: 20}, game.AINames[ai], target.AI == ai) && target.AI != ai {
					if target != &e.tpl {
						e.push()
					}
					target.AI = ai
				}
				y += 22
			}
			if target.AI == game.AIStory {
				num("Story point", &target.N, 1, 100, "Touching the figure works like this story point (and shows its dialog)")
			} else {
				// own speed: 0 = the speed of the type, else 1/4 … 4 pixels per frame
				m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Speed", th.Text)
				r := gfx.Rect{X: x + 112, Y: y, W: w - 112, H: 22}
				show := func(v int) string {
					if v == 0 {
						return fmt.Sprintf(T("type (%d)"), e.p.Enemies[clampI(target.Enemy, 0, 4)].Speed)
					}
					return speedText(v)
				}
				if nv := u.SpinnerText("ge_p_speed", r, target.Speed, 0, game.MaxEnemySpeed, 1, show); nv != target.Speed {
					if target != &e.tpl && !changed {
						e.push()
					}
					target.Speed = nv
					changed = true
				}
				u.Tip("ge_p_speed", r, "Pixels per frame of this enemy (¼ steps); the lowest value takes the speed of its type")
				y += 26
			}
		case game.ActWall:
			y = a.panelText(x, y, w, "The player cannot walk over it. Drag to paint many cells.", true)
		case game.ActDeath:
			y = a.panelText(x, y, w, "Touching it costs a life.", true)
		case game.ActEnergy:
			y = a.panelText(x, y, w, "Gives energy and vanishes (the character that replaces it: right, “Pickups and doors”).", true)
		case game.ActLife:
			y = a.panelText(x, y, w, "Gives a life and vanishes.", true)
		case game.ActKey, game.ActLock:
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 110, H: 22}, "Colour", th.Text)
			for c := 1; c <= 3; c++ {
				r := gfx.Rect{X: x + 112 + (c-1)*((w-112)/3), Y: y, W: (w-112)/3 - 4, H: 22}
				if u.ButtonEx("ge_key"+itoa(c), r, game.KeyNames[c], target.N == c, true) && target.N != c {
					if target != &e.tpl {
						e.push()
					}
					target.N = c
				}
			}
			y += 28
			if kind == game.ActKey {
				y = a.panelText(x, y, w, "Picked up it opens one locked door of its colour (it is used up). It is replaced by the character of extra energy.", true)
			} else {
				y = a.panelText(x, y, w, "A door that pushes the player back – unless he has a key of its colour. Enemies and shots cannot pass it.", true)
			}
		case game.ActSwitch:
			num("Number", &target.N, 1, game.MaxSwitch, "Opens all gates with this number")
			y = a.panelText(x, y, w, "Walking onto it opens all gates with its number – also in other rooms.", true)
		case game.ActGate:
			old := target.N
			num("Switch", &target.N, 1, game.MaxSwitch, "The switch that opens it")
			a.doorSame(target, func(ac *game.Action) { ac.N = target.N }, target.N != old)
			y = a.doorBlockText(x, y, w, target)
			y = a.panelText(x, y, w, "A wall until its switch is touched; then the door character.", true)
		case game.ActCheck:
			y = a.panelText(x, y, w, "After losing a life the player starts at the last save point he walked over.", true)
		}
		if target != &e.tpl {
			if u.Button("ge_delsel", gfx.Rect{X: x, Y: y, W: w, H: 22}, "Remove the action") {
				e.push()
				e.p.SetAction(game.Action{X: e.selX, Y: e.selY})
			}
			y += 28
		}
	}
	// the map character of the selected cell: walls or deadly cells wherever it is used
	if e.tool == geSelect && e.selX >= 0 && e.selX < e.p.Map.W && e.selY < e.p.Map.H {
		c := e.p.Map.Map[e.selY*e.p.Map.W+e.selX]
		if y, open = a.edSection("ge.Char", fmt.Sprintf(T("Map character $%02X"), c), y, 0); open {
			n := e.p.CountChar(c)
			y = a.panelText(x, y, w, fmt.Sprintf(T("Used in %d cells of the map."), n), true)
			bw := (w - 4) / 2
			if u.Button("ge_cwall", gfx.Rect{X: x, Y: y, W: bw, H: 24}, "All walls") {
				a.gameFillChar(c, game.ActWall)
			}
			u.Tip("ge_cwall", gfx.Rect{X: x, Y: y, W: bw, H: 24}, "Every cell with this character becomes a wall")
			if u.Button("ge_cdeath", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "All deadly") {
				a.gameFillChar(c, game.ActDeath)
			}
			u.Tip("ge_cdeath", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "Every cell with this character costs a life")
			y += 28
			if u.Button("ge_cnone", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Remove walls and deadly cells there") {
				a.gameFillChar(c, game.ActNone)
			}
			y += 32
		}
	}
	return y
}

// gameFillChar puts a wall or deadly cell (or nothing) on every cell that shows character c;
// cells with other actions (start, enemy …) keep them.
func (a *App) gameFillChar(c uint16, kind int) {
	e := a.ge
	e.push()
	n := e.p.FillChar(c, kind)
	a.setStatus(fmt.Sprintf(T("%d cells changed"), n))
}

// gameTplDefaults: sensible numbers for a new start / goal (the next free one)
func (a *App) gameTplDefaults() {
	e := a.ge
	if e.kind == game.ActStart || e.kind == game.ActGoal {
		used := map[int]bool{}
		for _, ac := range e.p.Actions {
			if ac.Kind == e.kind {
				used[ac.N] = true
			}
		}
		n := 1
		for used[n] {
			n++
		}
		e.tpl.N, e.tpl.Target = n, 0 // (the number of a goal must not end up in a start)
	}
	if e.tpl.N < 1 {
		e.tpl.N = 1
	}
}

func (a *App) gameLeftHUD(x, y, w int) int {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	var open bool
	if y, open = a.edSection("ge.HUDPos", "HUD position", y, 0); open {
		names := []string{"Top (40 × 5)", "Bottom (40 × 5)", "Right (10 × 25)", "Left (10 × 25)"}
		m.TextL(font.UIB, gfx.Rect{X: x, Y: y, W: w, H: 20}, names[clampI(p.HUD.Pos, 0, 3)], th.Text)
		y += 22
		fw, fh := game.FieldSize(p.HUD.Pos)
		y = a.panelText(x, y, w, fmt.Sprintf(T("Chosen when the game was made; it stays fixed, because the rooms of the map (%d × %d characters) depend on it."), fw, fh), true)
		y = a.panelText(x, y, w, "Top / bottom: the C64 letters and graphics. Left / right: the characters of the map (digits, bar and heart are added).", true)
	}
	if y, open = a.edSection("ge.HUDChars", "Characters", y, 0); open {
		side := p.HUD.Pos >= game.HUDRight
		if !side {
			if u.Button("ge_peted2", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Paint in the PETSCII editor …") {
				a.later(a.gameEditHUD)
			}
			y += 30
		}
		n := 256
		if side {
			n = min(256, p.Map.N())
		}
		per := 8
		cell := w / per
		s := max(1, (cell-2)/8)
		for i := 0; i < n; i++ {
			cx, cy := x+(i%per)*cell, y+(i/per)*cell
			col := e.hudColor & 15
			mc := false
			if side && p.Map.Multi {
				mc = col >= 8
			} else if p.Map.Multi {
				col &= 7 // the C64 letters stay hires
			}
			a.drawGlyph(gfx.Rect{X: cx + 1, Y: cy + 1, W: 8 * s, H: 8 * s}, a.gameGlyph(byte(i), side), col, mc)
			cr := gfx.Rect{X: cx, Y: cy, W: cell, H: cell}
			if byte(i) == e.hudChar {
				m.Frame(cr, 0xFFFFFF)
				m.Frame(cr.Inset(-1), 0)
			}
			if u.hover(cr) {
				u.Tip("ge_hudc", cr, fmt.Sprintf("$%02X", i))
				if a.in.Pressed[0] {
					e.hudChar, e.tool = byte(i), geHUDChar
				}
			}
		}
		u.mark("ge_hudchars", gfx.Rect{X: x, Y: y, W: per * cell, H: ((n + per - 1) / per) * cell})
		y += ((n+per-1)/per)*cell + 6
		y = a.panelText(x, y, w, "Colour:", true)
		y += a.toolPalette("ge_hcol", x, y, w, int(e.hudColor), func(v int) { e.hudColor = byte(v) }) + 4
		_ = th
	}
	if y, open = a.edSection("ge.HUDFields", "Fields", y, 0); open {
		for k := 0; k < game.FieldKinds; k++ {
			if u.Radio("ge_fk"+itoa(k), gfx.Rect{X: x, Y: y, W: w, H: 20}, game.FieldNames[k], e.field == k) {
				e.field, e.tool = k, geHUDField
			}
			y += 22
		}
		if e.field == game.FieldEnergy || e.field == game.FieldHearts {
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 22}, "Length", th.Text)
			e.fieldLen = u.Spinner("ge_flen", gfx.Rect{X: x + 92, Y: y, W: w - 92, H: 22}, e.fieldLen, 1, 30, 1, "")
			y += 28
		}
		y = a.panelText(x, y, w, "Click on the HUD places the field, right click removes it. The game fills it.", true)
	}
	if y, open = a.edSection("ge.HUDSec", "Section shown", y, 0); open {
		nsx, nsy := p.Sections()
		e.section = u.Spinner("ge_sec", gfx.Rect{X: x, Y: y, W: w, H: 22}, e.section, 0, nsx*nsy-1, 1, "")
		y += 28
	}
	return y
}

// --- right panel: the game ------------------------------------------------------------------------

func (a *App) gameRight(x, y, w int) int {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	var open bool
	lab := func(s string) { m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 120, H: 22}, s, th.Text) }
	spin := func(id, label string, v int, lo, hi int) int {
		lab(label)
		nv := u.Spinner(id, gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 22}, v, lo, hi, 1, "")
		y += 26
		if nv != v {
			e.push()
		}
		return nv
	}
	if y, open = a.edSection("ge.Game", "Game", y, 0); open {
		if u.Button("ge_ctm", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Load map (CharPad .ctm) …") {
			a.later(a.gameLoadCTM)
		}
		y += 30
		hb := (w - 4) / 2
		if u.Button("ge_maped2", gfx.Rect{X: x, Y: y, W: hb, H: 24}, "Edit the map …") {
			a.later(a.gameEditMap)
		}
		if u.Button("ge_chred2", gfx.Rect{X: x + hb + 4, Y: y, W: hb, H: 24}, "Edit the characters …") {
			a.later(a.gameEditChars)
		}
		y += 30
		y = a.panelText(x, y, w, fmt.Sprintf(T("Map %d × %d, %d characters"), p.Map.W, p.Map.H, p.Map.N()), true)
		if p.Map.Multi {
			y = a.panelText(x, y, w, "Graphics mode: multicolor (characters with colour 8–15 show in four colours)", true)
		} else {
			y = a.panelText(x, y, w, "Graphics mode: hires", true)
		}
		if !e.titleTF.focus && e.titleTF.String() != p.Title {
			e.titleTF.Set(p.Title)
		}
		lab("Title")
		e.titleTF.Draw(a, "ge_title", gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 24})
		if s := e.titleTF.String(); s != p.Title {
			p.Title = s
			e.dirty = true
			e.gen++
		}
		y += 30
		p.Lives = spin("ge_lives", "Lives", p.Lives, 1, 99)
		p.Energy = spin("ge_energy", "Energy", p.Energy, 1, 255)
		p.EnergyAmount = spin("ge_eamt", "Extra energy", p.EnergyAmount, 1, 255)
		if v := u.Checkbox("ge_hisc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "High score list", p.Highscores); v != p.Highscores {
			e.push()
			p.Highscores = v
		}
		u.Tip("ge_hisc", gfx.Rect{X: x, Y: y, W: w, H: 20}, "List of the 5 best scores after a game")
		y += 24
		sr := gfx.Rect{X: x, Y: y, W: w, H: 20}
		if game.CanScroll(p.HUD.Pos) {
			if v := u.Checkbox("ge_scroll", sr, "Soft scrolling", p.Scroll); v != p.Scroll {
				e.push()
				p.Scroll = v
				e.gen++
			}
			u.Tip("ge_scroll", sr, "The map moves smoothly with the player instead of changing the screen at the edge of a room")
			y += 24
			if p.Scroll {
				or := gfx.Rect{X: x + 16, Y: y, W: w - 16, H: 20}
				if v := u.Checkbox("ge_onecol", or, "All characters in one colour (faster)", p.ScrollOneColor); v != p.ScrollOneColor {
					e.push()
					p.ScrollOneColor = v
					e.gen++
				}
				u.Tip("ge_onecol", or, "The colour RAM does not have to move with the map: more time for enemies and music")
				y += 24
				if p.ScrollOneColor {
					y += a.toolPalette("ge_scol", x+16, y, w-16, int(p.ScrollColor), func(v int) { e.push(); p.ScrollColor = byte(v); e.gen++ }) + 6
				}
			}
		} else {
			y = a.panelText(x, y, w, "Soft scrolling needs the HUD at the top or the bottom.", true)
		}
		y = a.panelText(x, y, w, "Border and background:", true)
		y += a.toolPalette("ge_border", x, y, w, int(p.Border), func(v int) { e.push(); p.Border = byte(v) }) + 2
		y += a.toolPalette("ge_bg", x, y, w, int(p.BG), func(v int) { e.push(); p.BG = byte(v) }) + 6
		if p.Map.Multi {
			y = a.panelText(x, y, w, "Multicolor 1 and 2 of the map ($D022, $D023):", true)
			y += a.toolPalette("ge_mc1", x, y, w, int(p.Map.MC1), func(v int) { e.push(); p.Map.MC1 = byte(v) }) + 2
			y += a.toolPalette("ge_mc2", x, y, w, int(p.Map.MC2), func(v int) { e.push(); p.Map.MC2 = byte(v) }) + 6
		}
	}
	if y, open = a.edSection("ge.Memory", "Memory", y, 0); open {
		y = a.gameMemory(x, y, w)
	}
	if y, open = a.edSection("ge.Sprites", "Sprites", y, 0); open {
		bw := (w - 4) / 2
		if u.Button("ge_sprl", gfx.Rect{X: x, Y: y, W: bw, H: 24}, "Load …") {
			a.later(func() { a.gameLoadSprites(false) })
		}
		if u.Button("ge_spra", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "Add …") {
			a.later(func() { a.gameLoadSprites(true) })
		}
		y += 30
		if u.Button("ge_spred2", gfx.Rect{X: x, Y: y, W: w, H: 24}, "Paint in the sprite editor …") {
			a.later(a.gameEditSprites)
		}
		y += 30
		y = a.gameSpriteStrip(x, y, w)
		y = a.panelText(x, y, w, "Click a sprite, then a place of a figure below.", true)
		y = a.panelText(x, y, w, "Multicolour 1 and 2:", true)
		y += a.toolPalette("ge_smc1", x, y, w, int(p.SprMC1), func(v int) { e.push(); p.SprMC1 = byte(v) }) + 2
		y += a.toolPalette("ge_smc2", x, y, w, int(p.SprMC2), func(v int) { e.push(); p.SprMC2 = byte(v) }) + 6
	}
	if y, open = a.edSection("ge.Figures", "Player, enemies, shots", y, 0); open {
		names := []string{"Player", "Enemy 1", "Enemy 2", "Enemy 3", "Enemy 4", "Enemy 5", "Shot", "Enemy shot"}
		cw := w / 4
		for i, n := range names {
			r := gfx.Rect{X: x + (i%4)*cw, Y: y + (i/4)*24, W: cw - 2, H: 22}
			label := n
			if i >= 1 && i <= 5 {
				label = "E" + itoa(i)
			} else if i == 6 {
				label = "Shot"
			} else if i == 7 {
				label = "E-shot"
			}
			if u.ButtonEx("ge_fig"+itoa(i), r, label, e.figure == i, true) {
				e.figure, e.slotPend = i, ""
			}
			u.Tip("ge_fig"+itoa(i), r, n)
		}
		y += 52
		y = a.panelText(x, y, w, "Click a sprite, then a place below (or a place first, then a sprite). Right click empties a place.", true)
		y = a.gameSpritePicker(x, y, w)
		y = a.gameFigure(x, y, w)
	}
	if y, open = a.edSection("ge.Story", "Story and dialogs", y, 0); open {
		e.storyN = spin("ge_storyn", "Story point", e.storyN+1, 1, 100) - 1
		if e.storyFor != e.storyN {
			e.storyTF.Set(p.Story[e.storyN])
			e.storyFor = e.storyN
		}
		e.storyTF.Draw(a, "ge_story", gfx.Rect{X: x, Y: y, W: w, H: 24})
		if s := e.storyTF.String(); s != p.Story[e.storyN] {
			p.Story[e.storyN] = s
			e.dirty = true
			e.gen++
		}
		y += 30
		y = a.panelText(x, y, w, "The dialog of this story point. Long texts are split into pages (fire shows the next one); “//” starts a new page.", true)
		used := 0
		for _, s := range p.Story {
			if strings.TrimSpace(s) != "" {
				used++
			}
		}
		y = a.panelText(x, y, w, fmt.Sprintf(T("%d story points have a dialog"), used), true)
	}
	if y, open = a.edSection("ge.Dialog", "Dialogs: place and frame", y, 0); open {
		y = a.dialogPanel(x, y, w)
		p = e.p
	}
	if y, open = a.edSection("ge.Pick", "Pickups and doors", y, 0); open {
		y = a.panelText(x, y, w, "After collecting (or opening) the cell shows this character in this colour:", true)
		for i, n := range []string{"Extra energy", "Extra life", "Open door"} {
			ch, col := &p.EnergyChar, &p.EnergyColor
			if i == 1 {
				ch, col = &p.LifeChar, &p.LifeColor
			} else if i == 2 {
				ch, col = &p.DoorChar, &p.DoorColor
			}
			lab(n)
			r := gfx.Rect{X: x + 122, Y: y, W: 26, H: 26}
			a.gameCharBox(r, uint16(*ch), *col)
			if u.ButtonEx("ge_pick"+itoa(i), gfx.Rect{X: x + 152, Y: y + 2, W: w - 152, H: 22}, fmt.Sprintf("$%02X", *ch), e.pickFor == i, true) {
				e.pickFor = i
			}
			y += 30
			_ = col
		}
		y = a.panelText(x, y, w, "Click a character below (it takes its colour from the map); change the colour underneath.", true)
		y = a.gameCharPicker(x, y, w)
		y = a.panelText(x, y, w, "Colour:", true)
		cp := []*byte{&p.EnergyColor, &p.LifeColor, &p.DoorColor}[e.pickFor]
		y += a.toolPalette("ge_pcol", x, y, w, int(*cp), func(v int) { e.push(); *cp = byte(v) }) + 4
	}
	if y, open = a.edSection("ge.Sounds", "Sounds", y, 0); open {
		y = a.gameSoundsPanel(x, y, w)
	}
	if y, open = a.edSection("ge.Media", "Pictures and music", y, 0); open {
		pics := []**game.Picture{&p.TitlePic, &p.GameOverPic, &p.WonPic}
		for i, n := range []string{"Title picture", "Game over", "Won"} {
			pp := pics[i]
			lab(n)
			bw := (w - 122 - 4) / 2
			label := "Load …"
			if *pp != nil {
				label = "Change …"
			}
			if u.Button("ge_pic"+itoa(i), gfx.Rect{X: x + 122, Y: y, W: bw, H: 22}, label) {
				idx := i
				a.later(func() { a.gameLoadPicture(idx) })
			}
			if u.ButtonEx("ge_picx"+itoa(i), gfx.Rect{X: x + 126 + bw, Y: y, W: bw, H: 22}, "Remove", false, *pp != nil) && *pp != nil {
				e.push()
				*pp = nil
			}
			y += 26
		}
		y = a.panelText(x, y, w, "Without a picture the game shows a text screen.", true)
		lab("Music (SID)")
		bw := (w - 122 - 4) / 2
		if u.Button("ge_sid", gfx.Rect{X: x + 122, Y: y, W: bw, H: 22}, "Load …") {
			a.later(a.gameLoadSID)
		}
		if u.ButtonEx("ge_sidx", gfx.Rect{X: x + 126 + bw, Y: y, W: bw, H: 22}, "Remove", false, len(p.SID) > 0) && len(p.SID) > 0 {
			e.push()
			p.SID = nil
		}
		y += 26
		if len(p.SID) > 0 {
			p.SIDSong = spin("ge_song", "Song", p.SIDSong, 0, 32)
			y = a.panelText(x, y, w, "Song 0: the start song of the tune.", true)
		}
	}
	if y, open = a.edSection("ge.Build", "Test and export", y, 0); open {
		if u.Button("ge_test", gfx.Rect{X: x, Y: y, W: w, H: 26}, "Test the game (F5)") {
			a.later(a.gameTest)
		}
		y += 32
		bw := (w - 4) / 2
		if u.Button("ge_xprg", gfx.Rect{X: x, Y: y, W: bw, H: 24}, "Export .prg …") {
			a.later(func() { a.gameExport("prg") })
		}
		if u.Button("ge_xasm", gfx.Rect{X: x + bw + 4, Y: y, W: bw, H: 24}, "Export .asm …") {
			a.later(func() { a.gameExport("asm") })
		}
		y += 30
		if e.report != "" {
			y = a.panelText(x, y, w, e.report, true)
		}
	}
	return y
}

// gameSpriteStrip: all sprites of the game; click chooses one
func (a *App) gameSpriteStrip(x, y, w int) int {
	e := a.ge
	u := &a.ui
	m := a.img
	p := e.p
	cw := 28
	per := max(1, w/cw)
	for i := range p.Sprites {
		r := gfx.Rect{X: x + (i%per)*cw, Y: y + (i/per)*28, W: 26, H: 26}
		m.Fill(r, a.pal.Colors[p.BG&15])
		a.gameDrawSprite(&p.Sprites[i], r.X+1, r.Y+2, 1)
		if e.sprSel == i {
			m.Frame(r.Inset(-1), 0xFFFFFF)
		}
		if u.hover(r) {
			u.Tip("ge_spr", gfx.Rect{X: x, Y: y, W: w, H: ((len(p.Sprites) + per - 1) / per) * 28}, fmt.Sprintf(T("Sprite %d"), i))
			if a.in.Pressed[0] && !u.blocked {
				e.sprSel = i
			}
		}
	}
	if len(p.Sprites) == 0 {
		return a.panelText(x, y, w, "No sprites yet: load them (SpritePad, .c64sprites, raw) or paint them (F6). Without sprites the game uses circles.", true)
	}
	return y + ((len(p.Sprites)+per-1)/per)*28 + 4
}

// gameDrawSprite draws a sprite (24 × 21) at pixel size z
func (a *App) gameDrawSprite(s *c64.Sprite, x, y, z int) {
	m := a.img
	p := a.ge.p
	pal := a.pal.Colors
	for yy := 0; yy < 21; yy++ {
		for xx := 0; xx < 24; xx++ {
			var c int
			if s.Multi {
				switch s.Get(xx/2, yy) {
				case 0:
					continue
				case 1:
					c = int(s.Color)
				case 2:
					c = int(p.SprMC1)
				default:
					c = int(p.SprMC2)
				}
			} else {
				if s.Get(xx, yy) == 0 {
					continue
				}
				c = int(s.Color)
			}
			m.Fill(gfx.Rect{X: x + xx*z, Y: y + yy*z, W: z, H: z}, pal[c&15])
		}
	}
}

// gameFigure: the sprites of the chosen figure per direction (3 frames) and its settings
func (a *App) gameFigure(x, y, w int) int {
	e := a.ge
	u := &a.ui
	m := a.img
	th := a.th
	p := e.p
	if e.figure >= 6 {
		sh := &p.Shot
		if e.figure == 7 {
			sh = &p.EShot
		}
		y = a.panelText(x, y, w, "Up to 4 sprites, played in a loop:", true)
		for k := 0; k < 4; k++ {
			r := gfx.Rect{X: x + k*54, Y: y, W: 52, H: 46}
			a.gameSlot(r, &sh.Frames[k], "ge_shf"+itoa(k))
		}
		y += 52
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 120, H: 22}, "Speed", th.Text)
		if v := u.Spinner("ge_shs", gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 22}, sh.Speed, 1, 7, 1, ""); v != sh.Speed {
			e.push()
			sh.Speed = v
		}
		return y + 28
	}
	ac := &p.Player
	if e.figure > 0 {
		ac = &p.Enemies[e.figure-1]
		if e.nameFor != e.figure {
			e.nameTF.Set(ac.Name)
			e.nameFor = e.figure
		}
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 60, H: 24}, "Name", th.Text)
		e.nameTF.Draw(a, "ge_ename", gfx.Rect{X: x + 62, Y: y, W: w - 62, H: 24})
		if s := e.nameTF.String(); s != ac.Name {
			ac.Name = s
			e.dirty = true
		}
		y += 30
	}
	y = a.panelText(x, y, w, "Sprites per direction (3 frames: 1 2 3 2). Empty: taken from another direction.", true)
	for d := 0; d < game.Dirs; d++ {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 90, H: 46}, game.DirNames[d], th.Text)
		lx := x + max(70, w-3*54)
		for k := 0; k < 3; k++ {
			r := gfx.Rect{X: lx + k*54, Y: y, W: 52, H: 46}
			a.gameSlot(r, &ac.Frames[d][k], fmt.Sprintf("ge_sl%d_%d", d, k))
		}
		y += 50
	}
	if v := u.Checkbox("ge_mirror", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Left directions: mirror the right ones", ac.Mirror); v != ac.Mirror {
		e.push()
		ac.Mirror = v
	}
	y += 24
	num := func(id, label string, v *int, lo, hi int) {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 120, H: 22}, label, th.Text)
		if nv := u.Spinner(id, gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 22}, *v, lo, hi, 1, ""); nv != *v {
			e.push()
			*v = nv
		}
		y += 26
	}
	num("ge_fspd", "Speed", &ac.Speed, 1, 3)
	if e.figure > 0 {
		num("ge_fhits", "Hits needed", &ac.Hits, 1, 50)
		num("ge_fdmg", "Damage", &ac.Damage, 0, 255)
		num("ge_fpts", "Points", &ac.Points, 0, 9999)
		if v := u.Checkbox("ge_fshoot", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Shoots at the player", ac.Shoots); v != ac.Shoots {
			e.push()
			ac.Shoots = v
		}
		y += 24
		if ac.Shoots {
			m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: 120, H: 22}, "Shots", th.Text)
			r := gfx.Rect{X: x + 122, Y: y, W: w - 122, H: 22}
			if u.Button("ge_fpat", r, game.ShotNames[clampI(ac.Shots, 0, game.ShotKinds-1)]) {
				e.push()
				ac.Shots = (ac.Shots + 1) % game.ShotKinds
			}
			u.Tip("ge_fpat", r, "Click for the next pattern: at the player, a spread of three, a cross + or a cross ×")
			y += 26
		}
		if v := u.Checkbox("ge_fboss", gfx.Rect{X: x, Y: y, W: w, H: 20}, "Boss: with half its hits left twice as fast and shoots more", ac.Boss); v != ac.Boss {
			e.push()
			ac.Boss = v
		}
		y += 24
	}
	return y
}

// gameSlot: a place for a sprite (shown at 2×); click puts the chosen sprite, right click empties it.
// Without a chosen sprite the place waits for the next click on a sprite.
func (a *App) gameSlot(r gfx.Rect, v *int, id string) {
	e := a.ge
	u := &a.ui
	m := a.img
	u.mark(id, r)
	m.Fill(r, a.pal.Colors[e.p.BG&15])
	m.Frame(r, a.th.BtnBorder)
	if *v >= 0 && *v < len(e.p.Sprites) {
		a.gameDrawSprite(&e.p.Sprites[*v], r.X+2, r.Y+2, 2)
	}
	if e.slotPend == id {
		// a sprite was clicked for this place
		if e.sprSel >= 0 && e.sprSel < len(e.p.Sprites) && e.slotPick {
			e.push()
			*v = e.sprSel
			e.slotPend, e.slotPick = "", false
		} else {
			m.Frame(r.Inset(-1), a.th.Accent)
			m.Frame(r.Inset(-2), a.th.Accent)
		}
	}
	if u.hover(r) {
		m.Frame(r, 0xFFFFFF)
		if a.in.Pressed[0] {
			if e.sprSel >= 0 && e.sprSel < len(e.p.Sprites) {
				e.push()
				*v = e.sprSel
				e.slotPend = ""
			} else {
				e.slotPend, e.slotPick = id, false
				a.setStatus(T("Now click a sprite above for this place"))
			}
		}
		if a.in.Pressed[1] {
			e.push()
			*v = -1
		}
		u.Tip(id, r, "Click: the chosen sprite · right click: empty")
	}
}

// gameSpritePicker: the sprites of the game to choose from (2× when there are not too many).
func (a *App) gameSpritePicker(x, y, w int) int {
	e := a.ge
	u := &a.ui
	m := a.img
	p := e.p
	if len(p.Sprites) == 0 {
		return a.panelText(x, y, w, "No sprites yet: load them under “Sprites” or paint them (F6).", true)
	}
	z, cw, ch := 2, 54, 48
	if len(p.Sprites) > 30 {
		z, cw, ch = 1, 30, 26
	}
	per := max(1, w/cw)
	for i := range p.Sprites {
		r := gfx.Rect{X: x + (i%per)*cw, Y: y + (i/per)*ch, W: cw - 2, H: ch - 2}
		m.Fill(r, a.pal.Colors[p.BG&15])
		a.gameDrawSprite(&p.Sprites[i], r.X+(r.W-24*z)/2, r.Y+(r.H-21*z)/2, z)
		if e.sprSel == i {
			m.Frame(r.Inset(-1), 0xFFFFFF)
			m.Frame(r, a.th.Accent)
		}
		if u.hover(r) {
			m.Frame(r, 0xFFFFFF)
			u.Tip("ge_spk", r, fmt.Sprintf(T("Sprite %d"), i))
			if a.in.Pressed[0] {
				e.sprSel = i
				if e.slotPend != "" {
					e.slotPick = true // the waiting place takes it when it is drawn
				}
			}
		}
	}
	rows := (len(p.Sprites) + per - 1) / per
	u.mark("ge_sprpick", gfx.Rect{X: x, Y: y, W: per * cw, H: rows * ch})
	return y + rows*ch + 6
}

// gameCharBox: a character of the map in its colour
func (a *App) gameCharBox(r gfx.Rect, c uint16, col byte) {
	m := a.img
	p := a.ge.p
	m.Fill(r, a.pal.Colors[p.BG&15])
	if int(c) < p.Map.N() {
		s := max(1, (r.W-2)/8)
		a.drawGlyph(gfx.Rect{X: r.X + (r.W-8*s)/2, Y: r.Y + (r.H-8*s)/2, W: 8 * s, H: 8 * s}, p.Map.Chars[c], col&15, p.Map.Multi && col&15 >= 8)
	}
	m.Frame(r, a.th.BtnBorder)
}

// drawGlyph draws 8 × 8 character bits into r (a multiple of 8) on the background of the game:
// hires in colour col, or multicolour (background, MC1, MC2, col & 7).
func (a *App) drawGlyph(r gfx.Rect, g [8]byte, col byte, mc bool) {
	m := a.img
	p := a.ge.p
	pal := a.pal.Colors
	s := max(1, r.W/8)
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			c := p.BG & 15
			if mc {
				switch g[y] >> (6 - uint(x&6)) & 3 {
				case 1:
					c = p.Map.MC1 & 15
				case 2:
					c = p.Map.MC2 & 15
				case 3:
					c = col & 7
				}
			} else if g[y]&(0x80>>uint(x)) != 0 {
				c = col & 15
			}
			m.Fill(gfx.Rect{X: r.X + x*s, Y: r.Y + y*s, W: s, H: s}, pal[c])
		}
	}
}

// gameCharPicker: the characters of the map for the replacement chosen
func (a *App) gameCharPicker(x, y, w int) int {
	e := a.ge
	u := &a.ui
	p := e.p
	n := min(256, p.Map.N())
	per := 10
	cell := w / per
	cur := int([]byte{p.EnergyChar, p.LifeChar, p.DoorChar}[clampI(e.pickFor, 0, 2)])
	for i := 0; i < n; i++ {
		r := gfx.Rect{X: x + (i%per)*cell, Y: y + (i/per)*cell, W: cell - 2, H: cell - 2}
		a.gameCharBox(r, uint16(i), p.Map.Colors[i])
		if i == cur {
			a.img.Frame(r.Inset(-1), 0xFFFFFF)
		}
		if u.hover(r) {
			u.Tip("ge_pickc", r, fmt.Sprintf("$%02X", i))
			if a.in.Pressed[0] {
				e.push()
				col := p.Map.Colors[i] & 15 // the colour the character has on the map
				switch e.pickFor {
				case 0:
					p.EnergyChar, p.EnergyColor = byte(i), col
				case 1:
					p.LifeChar, p.LifeColor = byte(i), col
				default:
					p.DoorChar, p.DoorColor = byte(i), col
				}
			}
		}
	}
	u.mark("ge_pickchars", gfx.Rect{X: x, Y: y, W: per * cell, H: ((n + per - 1) / per) * cell})
	return y + ((n+per-1)/per)*cell + 4
}

func (a *App) gameLoadPicture(i int) {
	p, ok := a.host.OpenFile("Load picture", []Filter{{Name: "C64 pictures (Koala, Art Studio …)", Pattern: "*.koa;*.kla;*.art;*.ocp;*.dd;*.ddl;*.prg;*.*"}}, a.gameDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	pic, err := game.PictureFromFile(filepath.Base(p), data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(p)+": "+T(err.Error()))
		return
	}
	e := a.ge
	e.push()
	switch i {
	case 0:
		e.p.TitlePic = pic
	case 1:
		e.p.GameOverPic = pic
	default:
		e.p.WonPic = pic
	}
	a.setStatus(T("Picture loaded: ") + filepath.Base(p))
}

func (a *App) gameLoadSID() {
	p, ok := a.host.OpenFile("Load music", []Filter{{Name: "SID music (*.sid)", Pattern: "*.sid"}}, a.gameDir())
	if !ok {
		return
	}
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	e := a.ge
	e.push()
	old := e.p.SID
	e.p.SID = data
	if _, _, err := e.p.Source(); err != nil && strings.HasPrefix(err.Error(), "music") {
		e.p.SID = old
		a.host.Info(AppName, filepath.Base(p)+": "+T(err.Error()))
		return
	}
	a.setStatus(T("Music loaded: ") + filepath.Base(p))
}

// gameMemory: how the memory of the program is used, and the biggest rooms
func (a *App) gameMemory(x, y, w int) int {
	e := a.ge
	m := a.img
	th := a.th
	r := e.memRep
	if r == nil || r.Sections == 0 {
		if e.memErr != "" {
			return a.panelText(x, y, w, e.memErr, true)
		}
		return a.panelText(x, y, w, "…", true)
	}
	total := game.MemoryLimit - 0x0810
	parts := []struct {
		label string
		v     int
		col   uint32
	}{{"Engine", r.Engine, 0x9090A0}, {"Character sets", r.Charsets, 0x5080FF}, {"Sprites", r.SpriteBytes, 0xC060FF},
		{"Rooms", r.Rooms + r.RoomTables, 0x40C040}, {"Dialogs", r.Dialogs, 0x40D0D0}, {"Pictures", r.Pictures, 0xFF9030}}
	bar := gfx.Rect{X: x, Y: y, W: w, H: 16}
	m.Fill(bar, 0x303030)
	px := x
	used := 0
	for _, pt := range parts {
		used += pt.v
		pw := pt.v * w / total
		if pt.v > 0 && pw < 1 {
			pw = 1
		}
		m.Fill(gfx.Rect{X: px, Y: y, W: pw, H: 16}, pt.col)
		px += pw
	}
	m.Frame(bar, th.BtnBorder)
	y += 22
	for _, pt := range parts {
		sw := gfx.Rect{X: x, Y: y + 4, W: 10, H: 10}
		m.Fill(sw, pt.col)
		m.TextL(font.UI, gfx.Rect{X: x + 16, Y: y, W: w - 90, H: 18}, pt.label, th.Text)
		m.TextR(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, fmt.Sprintf("%d B", pt.v), th.Text)
		y += 18
	}
	if r.Music > 0 {
		m.TextL(font.UI, gfx.Rect{X: x + 16, Y: y, W: w - 90, H: 18}, "Music (SID)", th.Text)
		m.TextR(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, fmt.Sprintf("%d B", r.Music), th.Text)
		y += 18
	}
	free := total - used
	col := th.Text
	if e.memErr != "" || free < 2048 {
		col = 0xE03030
	}
	y += 4
	if e.memErr != "" {
		y = a.panelText(x, y, w, e.memErr, false)
	} else {
		m.TextL(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, fmt.Sprintf(T("Free: %d bytes (%d %%)"), free, free*100/total), col)
		y += 22
	}
	// the biggest rooms
	nsx, _ := e.p.Sections()
	idx := make([]int, len(r.RoomSizes))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(i, j int) bool { return r.RoomSizes[idx[i]] > r.RoomSizes[idx[j]] })
	avg := 0
	if len(r.RoomSizes) > 0 {
		avg = r.Rooms / len(r.RoomSizes)
	}
	y = a.panelText(x, y, w, fmt.Sprintf(T("%d rooms, on average %d bytes. The biggest:"), len(r.RoomSizes), avg), true)
	for k := 0; k < min(5, len(idx)); k++ {
		i := idx[k]
		m.TextL(font.UI, gfx.Rect{X: x + 8, Y: y, W: w, H: 18}, fmt.Sprintf(T("Room %d,%d"), i%nsx, i/nsx), th.TextDim)
		m.TextR(font.UI, gfx.Rect{X: x, Y: y, W: w, H: 18}, fmt.Sprintf("%d B", r.RoomSizes[i]), th.TextDim)
		y += 18
	}
	if avg > 0 && free > 0 {
		more := min(free/avg, 255-len(r.RoomSizes))
		y = a.panelText(x, y+4, w, fmt.Sprintf(T("Room for about %d more rooms of this size."), more), true)
	}
	return y + 4
}
