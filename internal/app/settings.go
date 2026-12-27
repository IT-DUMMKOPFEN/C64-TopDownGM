package app

import (
	"encoding/json"

	"os"
	"path/filepath"

	"c64topdowngm/internal/c64"
)

// Settings are kept in <user config folder>/C64TopDownGM/settings.json.
type Settings struct {
	Theme         string              `json:"theme"`
	Palette       string              `json:"palette"`
	SystemDialogs bool                `json:"systemDialogs,omitempty"` // Linux: file dialogs of the desktop (zenity/kdialog) instead of the built-in ones
	UIScale       int                 `json:"uiScale"`                 // 1, 2 or 3 (0 = not chosen yet)
	LastDir       string              `json:"lastDir"`
	HelpSeen      bool                `json:"helpSeen"`
	WorkDir       string              `json:"workDir"`
	Petscii       c64.PetsciiOptions  `json:"petscii"`
	Import        *c64.ConvertOptions `json:"import,omitempty"`
	Window        WindowState         `json:"window"`
	Lang          string              `json:"lang"` // "" English, "de"
	TutorialStep  int                 `json:"tutorialStep"`
	TutorialMC    bool                `json:"tutorialMC"`
	Mute          bool                `json:"mute"`                 // no sound in the game test
	Recent        []string            `json:"recent,omitempty"`     // recently opened games
	AutosaveOf    string              `json:"autosaveOf,omitempty"` // the file of the automatic backup
	TestGod       bool                `json:"testGod"`              // game test without damage
	TestWalls     bool                `json:"testWalls"`            // game test: walls and deadly cells shown
}

// WindowState is the window position and size of the last session (in the
// units of the front end). Scale is the interface size it belongs to.
type WindowState struct {
	X, Y, W, H int
	Max        bool
	Scale      int
}

// SavedWindow returns the window of the last session when it was stored
// with the current interface size.
func (a *App) SavedWindow() (WindowState, bool) {
	w := a.set.Window
	return w, w.W > 0 && w.H > 0 && w.Scale == a.UIScale()
}

// RememberWindow stores the window position and size for the next start.
func (a *App) RememberWindow(w WindowState) {
	w.Scale = a.UIScale()
	a.set.Window = w
	a.saveSettings()
}

func defaultSettings() Settings {
	return Settings{
		Theme:   "light",
		Palette: "PIXCEN_Colodore",
		Petscii: c64.PetsciiOptions{BG: -1},
	}
}

// SettingsPath can be changed by the tests.
var SettingsPath = func() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "C64TopDownGM", "settings.json")
}

func loadSettings() Settings {
	s := defaultSettings()
	p := SettingsPath()
	if p == "" {
		return s
	}
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &s)
	}
	return s
}

func (a *App) saveSettings() {
	if a.ghost {
		return
	}
	p := SettingsPath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(a.set, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

// UIScale returns the interface size factor (1, 2 or 3).
func (a *App) UIScale() int { return clampI(a.set.UIScale, 1, 3) }

// InitScale is called by the front end at start. On the very first start
// (or for old settings with "automatic") the suggested factor is stored.
func (a *App) InitScale(suggested int) {
	if a.set.UIScale < 1 || a.set.UIScale > 3 {
		a.set.UIScale = clampI(suggested, 1, 3)
		for a.set.UIScale > 1 && !a.scaleFits(a.set.UIScale) {
			a.set.UIScale--
		}
		a.saveSettings()
	}
}

// ScaleHost is implemented by front ends that can resize their window when
// the interface size changes.
type ScaleHost interface {
	// ScreenSize is the usable screen area in the units the scale applies to.
	ScreenSize() (w, h int)
	// ApplyScale resizes the window for the new interface size.
	ApplyScale(scale int)
}

// Logical size the interface needs at least, and the preferred size.
const (
	MinLogicalW  = 960
	MinLogicalH  = 600
	PrefLogicalW = 1360
	PrefLogicalH = 860
)

// scaleFits reports whether the screen is large enough for an interface size.
func (a *App) scaleFits(s int) bool {
	if s <= 1 {
		return true
	}
	h, ok := a.host.(ScaleHost)
	if !ok {
		return true
	}
	w, ht := h.ScreenSize()
	if w <= 0 || ht <= 0 {
		return true
	}
	return w >= MinLogicalW*s && ht >= MinLogicalH*s
}
