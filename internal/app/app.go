// Package app is the platform independent program of C64 TopDown GM: the game editor, the
// built-in sprite, character and PETSCII editors, the help, the tutorial and the game test.
package app

import (
	"fmt"
	"path/filepath"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/gfx"
)

// AppName is the name of the program.
var AppName = "C64 TopDown GM"

// AppVersion is the version of the program.
const AppVersion = "0.5"

// AppAuthor and AppLicense appear on the info page.
const AppAuthor = "IT-Dummköpfen"
const AppLicense = "Free for private use."

// Filter for file dialogs.
type Filter struct{ Name, Pattern string }

// Host is the connection to the operating system (window, file dialogs).
type Host interface {
	OpenFile(title string, filters []Filter, dir string) (string, bool)
	SaveFile(title string, filters []Filter, dir, name, defExt string) (string, bool)
	Ask(title, text string) int // 0 = yes, 1 = no, 2 = cancel
	Info(title, text string)
	Quit()
	SetTitle(string)
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte) error
}

// mouse pointer shapes
const (
	CursorArrow = iota
	CursorCross
	CursorHand
	CursorMove
	CursorSize
)

// App is the state of the program.
type App struct {
	host Host
	W, H int
	img  *gfx.Image
	in   Input
	ui   UI
	th   *Theme
	set  Settings

	pal    *c64.Palette
	palIdx int

	menuOpen      int
	menuHover     int
	modal         Modal
	modalOff      map[string][2]int
	modalDragging bool
	modalGrab     [2]int
	modalTitle    gfx.Rect
	flash         map[int]int64
	status        string
	statusTime    int64
	deferred      []func()
	now           int64
	lastAnim      int64
	needAnim      bool
	quitting      bool
	collapsed     map[string]bool // folded side panel sections

	// the full-window editors: their menus, title, help topic and close button,
	// the scroll position of their panels
	curMenus            []*Menu
	menuTitle           string
	menuHelp            string
	menuClose           string
	menuCloseFn         func()
	edScroll, edContent map[string]int
	edPanelR            gfx.Rect

	ge  *gameEditor // the game editor (always open)
	pet *petEditor  // the PETSCII editor (kept while the program runs)
	spr *sprEditor  // the sprite editor
	fnt *fntEditor  // the character editor
	tut *tutorial   // the interactive tutorial (nil when not running)
}

// New makes the program.
func New(host Host) *App {
	a := &App{host: host, menuOpen: -1, flash: map[int]int64{}}
	a.set = loadSettings()
	tr.setLanguage(a.set.Lang)
	a.applyTheme()
	a.palIdx = c64.FindPalette(a.set.Palette)
	a.pal = &c64.Palettes[a.palIdx]
	a.ui.in = &a.in
	a.openGameEditor()
	a.updateTitle()
	if !a.set.HelpSeen {
		a.set.HelpSeen = true
		a.saveSettings()
		a.later(func() { a.modal = &welcomeDialog{} })
	} else {
		a.later(func() {
			if a.modal == nil && a.tut == nil && a.ge.path == "" {
				a.modal = &newGameDialog{start: true}
			}
		})
	}
	a.setStatus(fmt.Sprintf(T("Welcome to C64 TopDown GM %s! Press F1 for help."), AppVersion))
	return a
}

func (a *App) applyTheme() {
	if a.set.Theme == "dark" {
		a.th = &themeDark
	} else {
		a.th = &themeLight
	}
	a.ui.th = a.th
}

// --- events from the window ------------------------------------------------------------------

func (a *App) Resize(w, h int) {
	w, h = max(w, 200), max(h, 150)
	if w == a.W && h == a.H && a.img != nil {
		return
	}
	a.W, a.H = w, h
	a.img = gfx.New(w, h)
	a.ui.img = a.img
}

func (a *App) MouseMove(x, y int) {
	a.in.MX, a.in.MY = x, y
	a.in.Moved = true
}

func (a *App) MouseDown(btn, x, y int, double bool) {
	a.in.MX, a.in.MY = x, y
	a.in.Down[btn] = true
	a.in.Pressed[btn] = true
	if double {
		a.in.Double = true
	}
}

func (a *App) MouseUp(btn, x, y int) {
	a.in.MX, a.in.MY = x, y
	a.in.Down[btn] = false
	a.in.Released[btn] = true
}

func (a *App) Wheel(delta, x, y int) {
	a.in.MX, a.in.MY = x, y
	a.in.Wheel += delta
}

func (a *App) KeyDown(key int, m Mods) {
	a.in.Mods = m
	if key == KeySpace {
		a.in.Space = true
	}
	if a.in.Held == nil {
		a.in.Held = map[int]bool{}
	}
	a.in.Held[key] = true
	a.in.Keys = append(a.in.Keys, KeyEvent{key, m})
}

func (a *App) KeyUp(key int, m Mods) {
	a.in.Mods = m
	if key == KeySpace {
		a.in.Space = false
	}
	delete(a.in.Held, key)
}

func (a *App) SetMods(m Mods) { a.in.Mods = m }

func (a *App) Char(r rune) {
	if r >= 32 {
		a.in.Chars = append(a.in.Chars, r)
	}
}

// Tick is called regularly (milliseconds). It returns true when the window should be drawn again.
func (a *App) Tick(now int64) bool {
	a.now = now
	a.ui.now = now
	redraw := false
	if a.ui.hoverID != "" && !a.ui.tipShown && now-a.ui.tipStart >= 550 {
		redraw = true
	}
	if a.needAnim && now-a.lastAnim >= 40 {
		a.lastAnim = now
		redraw = true
	}
	return redraw
}

// DropFiles opens files dropped on the window.
func (a *App) DropFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	p := paths[0]
	switch {
	case a.pet != nil && a.pet.open:
		a.later(func() { a.petOpenPath(p) })
	case a.spr != nil && a.spr.open:
		a.later(func() { a.sprOpenPath(p) })
	case a.fnt != nil && a.fnt.open:
		a.later(func() { a.fntOpenPath(p) })
	default:
		a.later(func() { a.gameDropped(p) })
	}
}

// CanClose asks about unsaved changes.
func (a *App) CanClose() bool {
	a.gameLinkSyncAll()
	if a.ge != nil && !a.gameAskSave() {
		return false
	}
	if a.pet != nil && a.pet.dirty {
		switch a.host.Ask(AppName, "The PETSCII picture has been changed.\n\nSave it first?") {
		case 0:
			a.petSave()
			if a.pet.dirty {
				return false
			}
		case 2:
			return false
		}
	}
	if a.spr != nil && a.spr.dirty {
		switch a.host.Ask(AppName, "The sprites have been changed.\n\nSave them first?") {
		case 0:
			a.sprSave()
			if a.spr.dirty {
				return false
			}
		case 2:
			return false
		}
	}
	if a.fnt != nil && a.fnt.dirty {
		switch a.host.Ask(AppName, "The character set has been changed.\n\nSave it first?") {
		case 0:
			a.fntSave()
			if a.fnt.dirty {
				return false
			}
		case 2:
			return false
		}
	}
	a.saveSettings()
	return true
}

func (a *App) cmdQuit() {
	if a.CanClose() {
		a.quitting = true
		a.host.Quit()
	}
}

// Cursor returns the mouse pointer shape.
func (a *App) Cursor() int {
	if a.modal != nil && (a.modalDragging || a.modalTitle.Contains(a.in.MX, a.in.MY)) {
		return CursorMove
	}
	if a.modal == nil && a.menuOpen < 0 && a.ge != nil && a.ge.open && !a.otherEditorOpen() {
		return a.gameCursor()
	}
	return CursorArrow
}

func (a *App) later(f func()) { a.deferred = append(a.deferred, f) }

// RunDeferred runs actions that open dialogs of the operating system.
// It returns true when something ran.
func (a *App) RunDeferred() bool {
	if len(a.deferred) == 0 {
		return false
	}
	for len(a.deferred) > 0 {
		f := a.deferred[0]
		a.deferred = a.deferred[1:]
		f()
	}
	// the mouse buttons count as released after a dialog
	a.in.Down = [3]bool{}
	a.ui.active = ""
	return true
}

func (a *App) HasDeferred() bool { return len(a.deferred) > 0 }

// --- status, title -----------------------------------------------------------------------------

func (a *App) setStatus(s string) {
	a.status = s
	a.statusTime = a.now
}

func (a *App) updateTitle() {
	name := "Untitled"
	if a.ge != nil && a.ge.path != "" {
		name = filepath.Base(a.ge.path)
	}
	mark := ""
	if a.ge != nil && a.ge.dirty {
		mark = "*"
	}
	mode := " (Hires)"
	if a.ge != nil && a.ge.p.Map.Multi {
		mode = " (Multicolor)"
	}
	a.host.SetTitle(mark + name + mode + " – " + AppName)
}

// --- the frame ---------------------------------------------------------------------------------

// Frame draws the window.
func (a *App) Frame() *gfx.Image {
	// Clicks, keys and the wheel change state while the frame is being drawn.
	// Draw a second time so the result is visible at once.
	hadInput := a.in.hasEvents()
	img := a.frameOnce()
	if hadInput {
		img = a.frameOnce()
	}
	return img
}

func (in *Input) hasEvents() bool {
	return in.Pressed != [3]bool{} || in.Released != [3]bool{} || in.Wheel != 0 ||
		len(in.Keys) > 0 || len(in.Chars) > 0 || in.Double
}

func (a *App) frameOnce() *gfx.Image {
	if a.img == nil {
		a.Resize(1280, 800)
	}
	a.ui.now = a.now
	a.ui.hoverID = ""
	a.ui.wheelUsed = false
	a.needAnim = false
	a.img.ResetClip()
	a.ui.marks = nil
	// the mouse over the tutorial window belongs to the tutorial, not to the editor below
	var saved Input
	blocked := a.tutBlocks()
	if blocked {
		saved = a.in
		a.in.Pressed, a.in.Released, a.in.Wheel, a.in.Double = [3]bool{}, [3]bool{}, 0, false
		a.in.MX, a.in.MY = -1000, -1000
	}
	switch {
	case a.pet != nil && a.pet.open:
		a.petFrame()
	case a.spr != nil && a.spr.open:
		a.sprFrame()
	case a.fnt != nil && a.fnt.open:
		a.fntFrame()
	default:
		if a.ge == nil {
			a.openGameEditor()
		}
		a.gameFrame()
	}
	a.gameLiveChars()
	a.img.ResetClip()
	if blocked {
		a.in.Pressed, a.in.Released, a.in.Wheel, a.in.Double = saved.Pressed, saved.Released, saved.Wheel, saved.Double
		a.in.MX, a.in.MY = saved.MX, saved.MY
	}
	a.tutorialFrame()
	a.img.ResetClip()
	a.ui.drawTooltip()
	if !a.in.Down[0] && !a.in.Down[1] && !a.in.Down[2] {
		a.ui.active = ""
	}
	a.in.endFrame()
	return a.img
}

// otherEditorOpen: the sprite, character or PETSCII editor covers the game editor.
func (a *App) otherEditorOpen() bool {
	return (a.pet != nil && a.pet.open) || (a.spr != nil && a.spr.open) || (a.fnt != nil && a.fnt.open)
}

// --- keys --------------------------------------------------------------------------------------

// handleKeys passes keys to an open dialog.
func (a *App) handleKeys() {
	if a.modal == nil {
		return
	}
	for _, k := range a.in.Keys {
		if k.Key == KeyEsc {
			a.closeModal(true)
			return
		}
		if h, ok := a.modal.(keyHandler); ok && a.modal != nil {
			h.Key(a, k)
		}
	}
	if h, ok := a.modal.(charHandler); ok {
		for _, c := range a.in.Chars {
			h.Char(a, c)
		}
	}
}

type keyHandler interface{ Key(a *App, k KeyEvent) }
type charHandler interface{ Char(a *App, r rune) }

// setPalette chooses the C64 palette of the display.
func (a *App) setPalette(i int) {
	a.palIdx = clampI(i, 0, len(c64.Palettes)-1)
	a.pal = &c64.Palettes[a.palIdx]
	a.set.Palette = a.pal.Name
	a.saveSettings()
}
