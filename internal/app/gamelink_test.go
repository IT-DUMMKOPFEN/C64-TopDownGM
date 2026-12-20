package app

import (
	"os"
	"testing"

	"c64dpainter/internal/c64"
	"c64dpainter/internal/game"
)

// The sprite, character and PETSCII editors opened for the game: data in, data back, undo.
func TestGameLinkedEditors(t *testing.T) {
	a := newTestApp(t)
	a.openGameEditor()
	e := a.ge
	e.p = game.Example()
	a.Frame()
	shotApp(a, os.Getenv("GL_SHOT0"))

	// sprites
	for i := 0; i < 4; i++ {
		var sp c64.Sprite
		sp.Color = byte(i + 1)
		for y := 4; y < 16; y++ {
			for x := 6; x < 18; x++ {
				if (x-12)*(x-12)+(y-10)*(y-10) < 30-i*5 {
					sp.Set(x, y, 1)
				}
			}
		}
		e.p.Sprites = append(e.p.Sprites, sp)
	}
	e.p.Player.Frames[game.DirStand] = game.Frames{0, 3, -1}
	n := len(e.p.Sprites)
	a.gameEditSprites()
	a.Frame()
	if !a.spr.open || !a.gameLinked(linkSprites) || len(a.spr.bank.Sprites) != n {
		t.Fatalf("sprite editor not linked: open %v, %d sprites", a.spr.open, len(a.spr.bank.Sprites))
	}
	shotApp(a, os.Getenv("GL_SHOT1"))
	a.spr.bank.Sprites[0].Data[0] ^= 0xFF
	a.spr.bank.Sprites = a.spr.bank.Sprites[:n-1] // delete the last sprite
	undo := len(e.undo)
	a.closeSprites()
	a.Frame()
	if a.spr.open || !e.open || a.gameLinked(linkSprites) {
		t.Fatal("not back in the game editor")
	}
	if len(e.p.Sprites) != n-1 || len(e.undo) != undo+1 {
		t.Fatalf("sprites not taken back: %d sprites, %d undo steps", len(e.p.Sprites), len(e.undo)-undo)
	}
	chk := func(v int) {
		if v >= len(e.p.Sprites) {
			t.Fatalf("figure uses missing sprite %d", v)
		}
	}
	for _, f := range e.p.Player.Frames {
		for _, v := range f {
			chk(v)
		}
	}
	e.doUndo()
	if len(e.p.Sprites) != n {
		t.Fatal("undo did not bring the sprites back")
	}
	// closing without a change: no undo step
	a.gameEditSprites()
	undo = len(e.undo)
	a.closeSprites()
	if len(e.undo) != undo {
		t.Fatal("unchanged sprites made an undo step")
	}

	// characters
	old := e.p.Map.Chars[5]
	a.gameEditChars()
	a.Frame()
	if !a.fnt.open || !a.gameLinked(linkChars) {
		t.Fatal("character editor not linked")
	}
	shotApp(a, os.Getenv("GL_SHOT2"))
	a.fnt.f.Data[5*8] ^= 0x81
	a.closeFontEditor()
	if e.p.Map.Chars[5][0] != old[0]^0x81 {
		t.Fatal("character not taken back")
	}
	e.doUndo()
	if e.p.Map.Chars[5] != old {
		t.Fatal("undo did not bring the character back")
	}

	// HUD (bottom or top)
	e.p.SetHUDPos(game.HUDBottom)
	a.gameEditHUD()
	a.Frame()
	if !a.pet.open || !a.gameLinked(linkHUD) {
		t.Fatal("PETSCII editor not linked")
	}
	a.pet.scr.Chars[21*40+3] = 1 // "A" in HUD row 2
	a.pet.scr.Colors[21*40+3] = 7
	a.pet.scr.Chars[2*40+3] = 2 // outside the HUD: not taken
	a.Frame()
	shotApp(a, os.Getenv("GL_SHOT3"))
	a.closePetscii()
	a.Frame()
	if e.p.HUD.Chars[1*40+3] != 1 || e.p.HUD.Colors[1*40+3] != 7 {
		t.Fatal("HUD not taken back")
	}
	shotApp(a, os.Getenv("GL_SHOT4"))

	// quitting with a linked editor open gives the data to the game
	a.gameEditChars()
	a.fnt.f.Data[9*8] = 0xAA
	a.fnt.dirty = true
	a.gameLinkSyncAll()
	if e.p.Map.Chars[9][0] != 0xAA || a.fnt.dirty {
		t.Fatal("sync before quitting failed")
	}
}

// Started as C64 TopDown GM: straight into the game editor, no paint-mode dialog.
func TestTopDownStart(t *testing.T) {
	old, oldName := StartTool, AppName
	StartTool = "game"
	defer func() { StartTool, AppName = old, oldName }()
	dir := t.TempDir()
	SettingsPath = func() string { return dir + "/s.json" }
	a := New(nullHost{})
	a.Resize(1360, 860)
	a.Frame()
	a.Frame()
	if a.ge == nil || !a.ge.open {
		t.Fatal("game editor not open")
	}
	if _, ok := a.modal.(*helpDialog); a.modal != nil && !ok {
		t.Fatalf("unexpected dialog at the start: %T", a.modal)
	}
	a.gameEditSprites()
	a.Frame()
	if a.edCloseLabel("x") != "Back to the game editor" || a.edTitle("Font editor", linkChars) != "Character editor" {
		t.Fatal("labels in the game editor")
	}
}
