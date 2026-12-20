package app

import (
	"os"

	"c64topdowngm/internal/font"
	"c64topdowngm/internal/gfx"
)

// --- Working folder and quick save (F2) ----------------------------------------------
//
// The working folder is where pictures and data are saved. It is asked for
// at the start and with File → New; the save and open dialogs start there,
// and F2 saves a numbered PNG into it without asking.

// FolderChooser is implemented by front ends that can show a folder dialog.
type FolderChooser interface {
	ChooseFolder(title, dir string) (string, bool)
}

// workDir returns the working folder (or a sensible fallback).
func (a *App) workDir() string {
	for _, d := range []string{a.set.WorkDir, a.set.LastDir} {
		if d == "" {
			continue
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return d
		}
	}
	home, _ := os.UserHomeDir()
	return home
}

func (a *App) setWorkDir(d string) {
	a.set.WorkDir = d
	a.set.LastDir = d
	a.saveSettings()
	a.setStatus("Working folder: " + d)
}

type workDirDialog struct {
	dir  string
	then func()
}

func (d *workDirDialog) Title() string          { return "Working folder" }
func (d *workDirDialog) Size(a *App) (int, int) { return 560, 196 }
func (d *workDirDialog) Key(a *App, k KeyEvent) {
	if k.Key == KeyEnter {
		d.ok(a)
	}
}
func (d *workDirDialog) Cancel(a *App) { d.finish(a) }

func (d *workDirDialog) ok(a *App) {
	a.setWorkDir(d.dir)
	a.closeModal(false)
	d.finish(a)
}

func (d *workDirDialog) finish(a *App) {
	if d.then != nil {
		f := d.then
		d.then = nil
		a.later(f)
	}
}

func (d *workDirDialog) Draw(a *App, r gfx.Rect) {
	u := &a.ui
	m := a.img
	th := a.th
	y := r.Y
	for _, ln := range wrapText(font.UI, "Pictures and data are saved in this folder. The save and open dialogs start here, and F2 saves a numbered PNG picture into it.", r.W) {
		m.Text(font.UI, r.X, y, ln, th.TextDim)
		y += font.UI.Height + 2
	}
	y += 10
	pr := gfx.Rect{X: r.X, Y: y, W: r.W - 130, H: 28}
	m.Fill(pr, th.Popup)
	m.Frame(pr, th.Border)
	m.TextL(font.UI, gfx.Rect{X: pr.X + 8, Y: pr.Y, W: pr.W - 16, H: pr.H}, gfx.Elide(font.UI, d.dir, pr.W-16), th.Text)
	if u.Button("wd_choose", gfx.Rect{X: r.Right() - 120, Y: y, W: 120, H: 28}, "Choose …") {
		a.later(func() {
			if fc, ok := a.host.(FolderChooser); ok {
				if p, ok := fc.ChooseFolder("Choose the working folder", d.dir); ok && p != "" {
					d.dir = p
				}
			}
		})
	}
	by := r.Bottom() - 28
	if u.ButtonEx("wd_ok", gfx.Rect{X: r.Right() - 120, Y: by, W: 120, H: 28}, "OK", true, true) {
		d.ok(a)
	}
}
