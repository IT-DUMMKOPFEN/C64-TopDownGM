package app

import (
	"os"
	"path/filepath"
	"time"

	"c64topdowngm/internal/game"
)

// --- recently opened games, the backup of the last version, the automatic backup -----------------

const maxRecent = 8

// addRecent puts a game file at the top of the list of recently opened games.
func (a *App) addRecent(path string) {
	if path == "" {
		return
	}
	list := []string{path}
	for _, p := range a.set.Recent {
		if p != path && len(list) < maxRecent {
			list = append(list, p)
		}
	}
	a.set.Recent = list
	a.saveSettings()
}

// recentItems: the File menu entries of the recently opened games.
func (a *App) recentItems() []MenuItem {
	var out []MenuItem
	for _, p := range a.set.Recent {
		p := p
		if _, err := os.Stat(p); err != nil {
			continue
		}
		if len(out) == 0 {
			out = append(out, head("Recently opened"))
		}
		out = append(out, item(filepath.Base(p), "", func() {
			a.later(func() {
				if a.gameAskSave() {
					a.gameOpenPath(p)
				}
			})
		}))
	}
	if len(out) > 0 {
		out = append(out, sep())
	}
	return out
}

// autosavePath: the automatic backup (next to the settings).
func autosavePath() string {
	p := SettingsPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "autosave.c64game")
}

// gameAutosave writes the game every 2 minutes while it has unsaved changes.
func (a *App) gameAutosave() {
	if a.ghost {
		return
	}
	e := a.ge
	if !e.dirty {
		e.autosaved = time.Now()
		return
	}
	if time.Since(e.autosaved) < 2*time.Minute {
		return
	}
	e.autosaved = time.Now()
	path := autosavePath()
	if path == "" {
		return
	}
	data, err := e.p.Marshal()
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if os.WriteFile(path, data, 0o644) == nil {
		a.set.AutosaveOf = e.path
		a.saveSettings()
		a.setStatus(T("Automatic backup written (File → Open the automatic backup)"))
	}
}

// hasAutosave: an automatic backup exists.
func hasAutosave() bool {
	p := autosavePath()
	if p == "" {
		return false
	}
	_, err := os.Stat(p)
	return err == nil
}

// gameOpenAutosave opens the automatic backup as an unsaved game.
func (a *App) gameOpenAutosave() {
	if !a.gameAskSave() {
		return
	}
	data, err := os.ReadFile(autosavePath())
	if err != nil {
		a.host.Info(AppName, err.Error())
		return
	}
	g, err := game.Load(data)
	if err != nil {
		a.host.Info(AppName, T(err.Error()))
		return
	}
	e := a.ge
	e.push()
	e.p, e.path, e.dirty, e.selX = g, a.set.AutosaveOf, true, -1
	e.storyFor, e.nameFor = -1, -1
	a.setStatus(T("The automatic backup is open – save it to keep it"))
}

// keepBackup copies the file that will be overwritten to name.bak (the version before).
func keepBackup(path string) {
	if b, err := os.ReadFile(path); err == nil {
		_ = os.WriteFile(path+".bak", b, 0o644)
	}
}
