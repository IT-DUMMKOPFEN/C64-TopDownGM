package app

import (
	"regexp"
	"strings"
)

// MacOS is set by the macOS front end. It changes key names (Ctrl → Cmd,
// Alt → Option) and paths shown to the user.
var MacOS bool

// Linux is set by the Linux front end (only changes the settings path shown).
var Linux bool

// UseSystemDialogs: on Linux the file dialogs of the desktop (zenity or kdialog)
// are used only when chosen in Options; the built-in dialogs always open in the
// program window.
func (a *App) UseSystemDialogs() bool { return a.set.SystemDialogs }

var (
	reCtrl = regexp.MustCompile(`\b(Ctrl|Strg)\b`)
	reAlt  = regexp.MustCompile(`\bAlt\b`)
)

// L adapts a user-visible text to the platform.
func L(s string) string {
	if Linux {
		s = strings.ReplaceAll(s, "{MACNOTE}", "")
		return strings.ReplaceAll(s, "{SETTINGS}", "~/.config/C64TopDownGM/settings.json")
	}
	if !MacOS {
		s = strings.ReplaceAll(s, "{MACNOTE}", "")
		return strings.ReplaceAll(s, "{SETTINGS}", `%APPDATA%\C64TopDownGM\settings.json`)
	}
	note := "> **On the Mac:** shortcuts use the Command key (shown as Cmd) and the Option key. The right mouse button is a two-finger click on the trackpad. Two fingers move the map, pinching zooms."
	if tr.lang == "de" {
		note = "> **Auf dem Mac:** Tastenkürzel nutzen die Befehlstaste (Cmd) und die Wahltaste (Option). Die rechte Maustaste ist ein Zwei-Finger-Klick auf dem Trackpad. Zwei Finger verschieben die Karte, Zusammenziehen zoomt."
	}
	s = strings.ReplaceAll(s, "{MACNOTE}", note)
	s = strings.ReplaceAll(s, "{SETTINGS}", "~/Library/Application Support/C64TopDownGM/settings.json")
	s = reCtrl.ReplaceAllString(s, "Cmd")
	s = reAlt.ReplaceAllString(s, "Option")
	return s
}

// OpenAbout shows the info page (used by the macOS menu).
func (a *App) OpenAbout() { a.openHelp("info") }

// OpenHelp opens a help topic (used by the macOS menu).
func (a *App) OpenHelp(topic string) { a.openHelp(topic) }

// IsCanvasAt reports whether (x,y) is on the map of the game editor with nothing in front of it.
func (a *App) IsCanvasAt(x, y int) bool {
	return a.modal == nil && a.menuOpen < 0 && !a.otherEditorOpen() && a.ge != nil && a.ge.view == 0 && a.ge.canvas.Contains(x, y)
}

// PanBy moves the map view (used for trackpad scrolling).
func (a *App) PanBy(dx, dy int) {
	e := a.ge
	e.sx -= dx / max(1, e.zoom)
	e.sy -= dy / max(1, e.zoom)
}

// ZoomAt zooms the map in (dir > 0) or out (used for trackpad pinch).
func (a *App) ZoomAt(dir, x, y int) {
	if dir > 0 {
		a.ge.zoom = min(8, a.ge.zoom+1)
	} else {
		a.ge.zoom = max(1, a.ge.zoom-1)
	}
}

// Quitting reports whether the user already confirmed quitting.
func (a *App) Quitting() bool { return a.quitting }

// RefreshTitle sets the window title again (after the window exists).
func (a *App) RefreshTitle() { a.updateTitle() }
