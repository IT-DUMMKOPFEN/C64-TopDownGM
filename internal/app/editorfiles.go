package app

import (
	"path/filepath"
	"strings"

	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/game"
)

// --- files dropped on an open editor -------------------------------------------------------------

func (a *App) readDropped(p string) ([]byte, bool) {
	data, err := a.host.ReadFile(p)
	if err != nil {
		a.host.Info(AppName, "Cannot open the file:\n"+err.Error())
		return nil, false
	}
	a.rememberDir(p)
	return data, true
}

func (a *App) petOpenPath(p string) {
	if data, ok := a.readDropped(p); ok {
		a.petLoad(p, data)
	}
}

func (a *App) fntOpenPath(p string) {
	if data, ok := a.readDropped(p); ok {
		a.fntLoad(p, data)
	}
}

// sprOpenPath reads .c64sprites, SpritePad (.spd/.spr) or raw sprites (.bin, .raw, .prg).
func (a *App) sprOpenPath(p string) {
	data, ok := a.readDropped(p)
	if !ok {
		return
	}
	if strings.EqualFold(filepath.Ext(p), ".c64sprites") {
		a.sprLoad(p, data)
		return
	}
	sp, mc1, mc2, err := game.LoadSprites(p, data)
	if err != nil {
		a.host.Info(AppName, filepath.Base(p)+": "+T(err.Error()))
		return
	}
	if len(sp) > sprMax {
		sp = sp[:sprMax]
	}
	e := a.spr
	e.push()
	b := c64.NewSpriteBank()
	b.Sprites = sp
	b.MC1, b.MC2, b.BG = mc1, mc2, e.bank.BG
	e.bank, e.cur, e.path, e.dirty = b, 0, "", true
	a.setStatus(filepath.Base(p))
}
