package game

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"c64topdowngm/internal/asm6502"
	"c64topdowngm/internal/c64"
	"c64topdowngm/internal/charmap"
)

// Report: what the generator made.
type Report struct {
	Chars    int // characters of the map character set
	Sprites  int
	Sections int
	Bytes    int // size of the program
	End      int // end of the program in memory
	Notes    []string
	// memory use (bytes)
	Engine, Charsets, SpriteBytes, Rooms, RoomTables, Dialogs, Pictures, Music, Free int
	RoomSizes                                                                        []int // packed size of every room (section)
}

// MemoryLimit: the game (code and data) must end below this address.
const MemoryLimit = dataEnd

const (
	ptr0     = 0x60   // sprite pointer of $d800
	maxSpr   = 158    // $d800 .. $ff7f
	codeBase = 0x0810 // after the BASIC line
	dataEnd  = 0xb000 // buffers follow
	// scrolling: 9 slots of 1600 bytes from $8000, the actions of the current room at $b840
	scrollDataEnd   = 0x7c00
	scrollSlots     = 0x8000
	scrollMaxSprBot = 139 // the HUD screen at $f800 uses the sprites from $fac0
	maxActs         = 36  // actions per section (not counting walls and deadly cells)
)

// MaxSprites: the most sprites a game can hold (with the mirrored ones).
const MaxSprites = maxSpr

// PRG builds the game.
func (p *Project) PRG() ([]byte, *Report, error) {
	src, rep, err := p.Source()
	if err != nil {
		return nil, rep, err
	}
	r, err := asm6502.Assemble(src)
	if err != nil {
		return nil, rep, err
	}
	end := r.Labels["dataend"]
	rep.End = end
	rep.memory(r.Labels, p)
	if sid, err := ParseSID(p.SID); err == nil && len(p.SID) > 0 {
		lo, hi := sid.Load, sid.Load+len(sid.Data)
		if code := r.Labels["start"]; lo < end && hi > code {
			return nil, rep, fmt.Errorf("the music ($%04X–$%04X) overlaps the game ($%04X–$%04X)", lo, hi-1, code, end-1)
		}
	}
	if limit := p.dataLimit(); end > limit {
		return nil, rep, fmt.Errorf("the game is too big: it needs memory up to $%04X, there is room up to $%04X", end, limit-1)
	}
	prg := r.PRG()
	rep.Bytes = len(prg)
	return prg, rep, nil
}

// dataLimit: the end of the room for code and data (scrolling: the window lies above).
func (p *Project) dataLimit() int {
	if p.Scrolls() {
		return scrollDataEnd
	}
	return dataEnd
}

// MaxSpritesOf: the most sprites the game can hold (scrolling with the HUD below: the third
// screen takes the place of some).
func (p *Project) MaxSpritesOf() int {
	if p.Scrolls() && p.HUD.Pos == HUDBottom {
		return scrollMaxSprBot
	}
	return maxSpr
}

// preprocess keeps the lines between !ifdef NAME / !else / !endif that belong to the flags.
func preprocess(src string, flags map[string]bool) string {
	var out strings.Builder
	type level struct{ keep, parent bool }
	var st []level
	keep := true
	for _, ln := range strings.SplitAfter(src, "\n") {
		t := strings.TrimSpace(ln)
		switch {
		case strings.HasPrefix(t, "!ifdef "):
			name := strings.TrimSpace(strings.TrimPrefix(t, "!ifdef "))
			st = append(st, level{keep: keep && flags[name], parent: keep})
			keep = keep && flags[name]
			continue
		case t == "!else":
			l := &st[len(st)-1]
			l.keep = l.parent && !l.keep
			keep = l.keep
			continue
		case t == "!endif":
			l := st[len(st)-1]
			st = st[:len(st)-1]
			keep = l.parent
			continue
		}
		if keep {
			out.WriteString(ln)
		}
	}
	return out.String()
}

// gen holds what the generator works out.
type gen struct {
	p        *Project
	rep      *Report
	local    map[uint16]byte // map character → character of the set
	chars    []uint16
	glyph0   int         // side HUD: first of the HUD glyphs in the map set
	sprIdx   map[int]int // sprite of the project (mirrored: -1-n) → pointer
	sprList  []c64.Sprite
	fw, fh   int
	nsx, nsy int
	colOver  map[int]int      // local character → its colour (copies of replacements, scrolling)
	placed   []charmap.Placed // blocks with several pictures
	pairs    map[[2]int]byte  // scrolling: characters in the own colour of a cell (character, colour)
	dlgInv   byte             // $80: the text of the dialogs is inverse
	dlgChars []byte           // characters of the dialogs in the set of the map, from dlgFirst on
	dlgCode  map[byte]byte    // … and where each is (nil: the lines of the box show the C64 letters)
	dlgFirst int
	repl     [3]int // local characters of energy, life, door replacement (-1: the map's)
}

// Source makes the ACME source of the game.
func (p *Project) Source() (string, *Report, error) {
	g := &gen{p: p, rep: &Report{}, local: map[uint16]byte{}, sprIdx: map[int]int{}}
	g.fw, g.fh = FieldSize(p.HUD.Pos)
	g.nsx, g.nsy = p.Sections()
	if g.nsx*g.nsy > 255 {
		return "", g.rep, fmt.Errorf("the map has %d sections, at most 255 are possible", g.nsx*g.nsy)
	}
	if p.Scroll && !CanScroll(p.HUD.Pos) {
		return "", g.rep, errors.New("scrolling needs the HUD at the top or the bottom")
	}
	g.rep.Sections = g.nsx * g.nsy
	if err := g.charset(); err != nil {
		return "", g.rep, err
	}
	if err := g.sprites(); err != nil {
		return "", g.rep, err
	}
	starts, goals := map[int]*Action{}, map[int]*Action{}
	for i := range p.Actions {
		a := &p.Actions[i]
		switch a.Kind {
		case ActStart:
			if a.N < 1 || a.N > 32 {
				return "", g.rep, fmt.Errorf("start at %d,%d: the number must be 1..32", a.X, a.Y)
			}
			starts[a.N] = a
		case ActGoal:
			if a.N < 1 || a.N > 32 {
				return "", g.rep, fmt.Errorf("goal at %d,%d: the number must be 1..32", a.X, a.Y)
			}
			goals[a.N] = a
		}
	}
	if len(starts) == 0 {
		return "", g.rep, errors.New("the game needs a start: put a start (number 1) on the map")
	}
	start0 := 99
	for n := range starts {
		start0 = min(start0, n)
	}
	for _, a := range p.Actions {
		if a.Kind == ActGoal && a.Target != 0 && starts[a.Target] == nil {
			return "", g.rep, fmt.Errorf("goal %d leads to start %d, which is not on the map", a.N, a.Target)
		}
		if a.Kind == ActStart && a.Target != 0 && goals[a.Target] == nil {
			return "", g.rep, fmt.Errorf("start %d leads back to goal %d, which is not on the map", a.N, a.Target)
		}
	}
	var sid *SID
	if len(p.SID) > 0 {
		s, err := ParseSID(p.SID)
		if err != nil {
			return "", g.rep, fmt.Errorf("music: %v", err)
		}
		sid = s
	}
	code := codeBase
	if sid != nil && sid.Load < 0x6000 && sid.Load+len(sid.Data) > codeBase {
		code = sid.Load + len(sid.Data) // the engine after the music
	}
	if sid != nil && (sid.Load < 0x0801 || sid.Load+len(sid.Data) > p.dataLimit()) {
		return "", g.rep, fmt.Errorf("the music lies at $%04X–$%04X: the game needs it between $0801 and $%04X", sid.Load, sid.Load+len(sid.Data)-1, p.dataLimit()-1)
	}

	var sb strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&sb, f+"\n", a...) }
	w("; %s – made with C64 TopDown GM", strings.ToLower(p.Title))
	w("; acme --cpu 6510 -f cbm -o game.prg game.asm")
	sys := fmt.Sprintf("%d", code)
	for len(sys) < 5 {
		sys = " " + sys
	}
	for i := 0; i < 5; i++ {
		c := int(sys[i])
		if c == ' ' {
			c = 0x20
		}
		w("SYSD%d   = $%02x", i, c)
	}
	fox, foy := FieldOrigin(p.HUD.Pos)
	hw, hh := HUDSize(p.HUD.Pos)
	song0, hiscores := 0, 0
	if sid != nil {
		song0 = clamp(p.SIDSong, 1, max(1, sid.Songs)) - 1
		if p.SIDSong == 0 {
			song0 = max(0, sid.StartSong-1)
		}
	}
	if p.Highscores {
		hiscores = 1
	}
	d16map := 0x08
	if p.Map.Multi {
		d16map = 0x18
	}
	consts := []struct {
		n string
		v int
	}{{"CODE", code}, {"FW", g.fw}, {"FH", g.fh}, {"FOX", fox}, {"FOY", foy}, {"FWPX", g.fw * 8}, {"FHPX", g.fh * 8},
		{"NSX", g.nsx}, {"NSY", g.nsy}, {"SCR", 0xc000}, {"SPX0", 24 + fox*8}, {"SPYB", 50 + foy*8 - 32},
		{"D18MAP", 0x02}, {"D18SYS", 0x04}, {"D18FIELD", 0x02}, {"PTR0", ptr0},
		{"LIVES0", clamp(p.Lives, 1, 99)}, {"EMAX", clamp(p.Energy, 1, 255)}, {"ENAMT", clamp(p.EnergyAmount, 1, 255)},
		{"START0", start0}, {"DSTAND", DirStand}, {"FIRERATE", 12},
		{"ACTSTART", ActStart}, {"ACTGOAL", ActGoal}, {"ACTENEMY", ActEnemy}, {"ACTSTORY", ActStory}, {"ACTDOOR", ActDoor},
		{"ACTENERGY", ActEnergy}, {"ACTLIFE", ActLife}, {"ACTWALL", ActWall}, {"ACTDEATH", ActDeath},
		{"AICHASE", AIChase}, {"AIRANDOM", AIRandom}, {"AIWAIT", AIWait}, {"AIFLEE", AIFlee}, {"AISTORY", AIStory},
		{"AIPATROLH", AIPatrolH}, {"AIPATROLV", AIPatrolV},
		{"ACTKEY", ActKey}, {"ACTLOCK", ActLock}, {"ACTSWITCH", ActSwitch}, {"ACTGATE", ActGate}, {"ACTCHECK", ActCheck},
		{"SONG0", song0}, {"HISCORES", hiscores}, {"GOD", map[bool]int{false: 0, true: 1}[p.God]}, {"ANIMS", len(g.anims())}, {"BLKW", p.Map.TileW}, {"BLKH", p.Map.TileH},
		{"BORDER", int(p.Border & 15)}, {"BG", int(p.BG & 15)}, {"SPRMC1", int(p.SprMC1 & 15)}, {"SPRMC2", int(p.SprMC2 & 15)},
		{"D16MAP", d16map}, {"MC1", int(p.Map.MC1 & 15)}, {"MC2", int(p.Map.MC2 & 15)},
		{"BLANKSYS", 0x20}, {"HUDCELLS", hw * hh},
		{"ECHR", g.replLoc(0, p.EnergyChar)}, {"ECOL", int(p.EnergyColor & 15)},
		{"LCHR", g.replLoc(1, p.LifeChar)}, {"LCOL", int(p.LifeColor & 15)},
		{"DCHR", g.replLoc(2, p.DoorChar)}, {"DCOL", int(p.DoorColor & 15)},
	}
	for _, c := range consts {
		w("%-8s = %d", c.n, c.v)

	}
	top := 0x02
	if p.HUD.Pos == HUDTop {
		top = 0x04
	}
	w("D18TOP   = %d", top)
	if p.Scrolls() {
		g.scrollConsts(w)
	} else {
		w("SPLAST   = 250")
		w("FEND     = 251")
	}
	g.dialogConsts(w)
	// sounds
	var used []Sound
	sndIdx := map[int]int{}
	for e := 0; e < SndEvents; e++ {
		s := p.Sounds[e]
		snd, ok := p.SoundAt(s)
		if !ok {
			w("%-8s = $ff", sndConst[e])
			continue
		}
		if _, ok := sndIdx[s]; !ok {
			sndIdx[s] = len(used)
			used = append(used, snd)
		}
		w("%-8s = %d", sndConst[e], sndIdx[s])
	}
	w("WALKRATE = %d", walkRate(p, SndWalk))
	w("EWALKRATE = %d", walkRate(p, SndEnemyWalk))
	// HUD glyphs
	if p.HUD.Pos >= HUDRight {
		w("DIG0     = %d", g.glyph0)
		w("BAR0     = %d", g.glyph0+10)
		w("HEART    = %d", g.glyph0+19)
		w("HBLANK   = %d", g.glyph0+20)
		w("KEYCH    = %d", g.glyph0+21)
	} else {
		w("DIG0     = $30")
		w("BAR0     = $f0")
		w("HEART    = $f9")
		w("HBLANK   = $20")
		w("KEYCH    = $fa")
	}
	src := engineAsm
	if p.Scrolls() {
		src += scrollAsm + g.scrollCode()
	}
	flags := map[string]bool{"SCROLL": p.Scrolls(), "HUDBOT": p.Scrolls() && p.HUD.Pos == HUDBottom,
		"ONECOL": p.Scrolls() && g.oneColour(), "BLOCKS": len(g.placed) > 0, "DLGSPLIT": g.dlgCode == nil}
	for s := 0; s < g.nsx*g.nsy && !p.Scrolls(); s++ {
		if g.colorPlane(s%g.nsx, s/g.nsx) != nil {
			flags["CELLCOL"] = true
		}
	}
	src = preprocess(src+blockCode, flags)
	src = strings.Replace(src, "SPLITS\n", g.splits(), 1)
	sb.WriteString(src)
	sb.WriteString(lzAsm)
	sb.WriteString(sfxAsm)
	sb.WriteString(g.hudCode())
	if sid != nil {
		w("musinit lda cursong\n        php\n        sei\n        jsr $%04x\n        plp\n        rts\nmusplay jmp $%04x", sid.Init, sid.Play)
	} else {
		w("musinit rts\nmusplay rts")
	}
	sb.WriteString(sfxTables(used))
	g.tables(w, starts, goals)
	g.data(w)
	w("dataend")
	if sid != nil {
		w("        *= $%04x", sid.Load)
		hexBytes(&sb, sid.Data)
	}
	out := sb.String()
	if sid != nil && code != codeBase {
		// the music comes first in memory: put it in front of the code
		i := strings.LastIndex(out, "        *= $")
		musicPart := out[i:]
		out = out[:i]
		j := strings.Index(out, "        *= CODE")
		out = out[:j] + musicPart + out[j:]
	}
	return out, g.rep, nil
}

var sndConst = [SndEvents]string{"SNDSHOT", "SNDEHIT", "SNDEDEAD", "SNDPHIT", "SNDPDEAD", "SNDENERGY", "SNDLIFE", "SNDDOOR", "SNDSTORY", "SNDDIALOG", "SNDSECTION", "SNDGOAL", "SNDWALK", "SNDEWALK"}

// walkRate: frames between two walking sounds (a little longer than the sound).
func walkRate(p *Project, ev int) int {
	s, ok := p.SoundAt(p.Sounds[ev])
	if !ok {
		return 8
	}
	return clamp(s.Len+4, 6, 60)
}

// loc: the character of the set for a map character.
func (g *gen) loc(c uint16) byte { return g.local[c] }

// cellLoc: the character of the game for a cell of the map.
func (g *gen) cellLoc(x, y int) byte {
	c := g.p.Map.At(x, y)
	if n, ok := g.pairs[[2]int{int(c), int(g.p.Map.ColorAt(x, y))}]; ok && g.p.Map.CellColor(x, y) != charmap.NoColor {
		return n
	}
	return g.local[c]
}

// oneColour: all characters of the set have the same colour (scrolling: the colour RAM stays).
func (g *gen) oneColour() bool {
	p := g.p
	if p.ScrollOneColor {
		return true
	}
	c := -1
	for i, ch := range g.chars {
		v := int(p.Map.Colors[ch] & 15)
		if o, ok := g.colOver[i]; ok {
			v = o
		}
		if p.Map.Multi {
			v &= 15
		}
		if c >= 0 && v != c {
			return false
		}
		c = v
	}
	return true
}

// replLoc: the character of the set for replacement i (0 energy, 1 life, 2 door).
func (g *gen) replLoc(i int, c byte) int {
	if g.repl[i] >= 0 {
		return g.repl[i]
	}
	return int(g.loc(uint16(c)))
}

// charset: the characters the game uses (map, replacements, side HUD), at most 256.
func (g *gen) charset() error {
	p := g.p
	used := map[uint16]bool{}
	for _, c := range p.Map.Map {
		used[c] = true
	}
	used[p.Map.Empty] = true
	if !p.Scrolls() { // (scrolling: the blocks stand still)
		g.placed = p.Map.PlacedTiles()
	}
	seen := map[int]bool{}
	for _, b := range g.placed {
		for i := 0; i < p.Map.Phases(b.Tile) && !seen[b.Tile]; i++ {
			for _, c := range p.Map.Phase(b.Tile, i).Cells {
				used[c] = true
			}
		}
		seen[b.Tile] = true
	}
	for _, c := range []byte{p.EnergyChar, p.LifeChar, p.DoorChar} {
		used[uint16(c)] = true
	}
	if p.HUD.Pos >= HUDRight {
		for _, c := range p.HUD.Chars {
			used[uint16(c)] = true
		}
	}
	for c := range used {
		if int(c) < p.Map.N() {
			g.chars = append(g.chars, c)
		}
	}
	sort.Slice(g.chars, func(i, j int) bool { return g.chars[i] < g.chars[j] })
	limit := 256
	if p.HUD.Pos >= HUDRight {
		limit = 256 - 22
	}
	if len(g.chars) > limit {
		return fmt.Errorf("the map uses %d different characters; the game has room for %d", len(g.chars), limit)
	}
	for i, c := range g.chars {
		g.local[c] = byte(i)
	}
	// scrolling draws a cell in the colour of its character: replacements with another colour
	// get a copy of their character
	g.repl = [3]int{-1, -1, -1}
	g.colOver = map[int]int{}
	if p.Scrolls() {
		for i, rc := range [][2]byte{{p.EnergyChar, p.EnergyColor}, {p.LifeChar, p.LifeColor}, {p.DoorChar, p.DoorColor}} {
			c := uint16(rc[0])
			if int(c) >= p.Map.N() || p.Map.Colors[c]&15 == rc[1]&15 {
				continue
			}
			g.repl[i] = len(g.chars)
			g.colOver[len(g.chars)] = int(rc[1] & 15)
			g.chars = append(g.chars, c)
		}
		if len(g.chars) > limit {
			return fmt.Errorf("the map uses %d different characters; the game has room for %d", len(g.chars), limit)
		}
	}
	g.pairs = map[[2]int]byte{}
	if p.Scrolls() && !p.ScrollOneColor { // … and so do cells with a colour of their own, while there is room
		left := 0
		for i, c := range p.Map.Map {
			own := p.Map.CellColors
			if len(own) != len(p.Map.Map) || own[i] == charmap.NoColor {
				continue
			}
			k := [2]int{int(c), int(p.Map.ColorOf(c, own[i]))}
			if _, ok := g.pairs[k]; ok || k[1] == int(p.Map.Colors[c]&15) || p.Map.Chars[c] == [8]byte{} {
				continue
			}
			if len(g.chars) >= limit || p.Map.AnimOf(c) != nil {
				left++
				continue
			}
			g.pairs[k] = byte(len(g.chars))
			g.colOver[len(g.chars)] = k[1]
			g.chars = append(g.chars, c)
		}
		if left > 0 {
			g.rep.Notes = append(g.rep.Notes, fmt.Sprintf("soft scrolling: %d cells show the colour of their character (no room for more characters)", left))
		}
	}
	g.glyph0 = len(g.chars)
	g.rep.Chars = len(g.chars)
	if !p.Scrolls() {
		g.dialogSet()
	} else if p.box().Inverse() {
		g.dlgInv = 0x80
	}
	return nil
}

// SysCharset: the character set of the HUD and the dialogs: the letters of the game (characters
// 0..63 of the map), the C64 graphics,
// with bar pieces (0..8 pixels), a heart and blanks.
func (p *Project) SysCharset() []byte {
	cs := make([]byte, 2048)
	copy(cs, c64.CharsetUpper)
	for c := 0; c < charmap.FontChars && c < p.Map.N(); c++ { // the letters of the game, also inverse
		copy(cs[c*8:], p.Map.Chars[c][:])
		for y, b := range p.Map.Chars[c] {
			cs[(c+128)*8+y] = ^b
		}
	}
	for v := 0; v <= 8; v++ {
		var b byte
		for x := 0; x < v; x++ {
			b |= 0x80 >> uint(x)
		}
		for y := 0; y < 8; y++ {
			row := b
			if y == 0 || y == 7 {
				row = 0
			}
			cs[(0xf0+v)*8+y] = row
		}
	}
	copy(cs[0xf9*8:], heartGlyph[:])
	copy(cs[0xfa*8:], keyGlyph[:])
	return cs
}

var keyGlyph = [8]byte{0x30, 0x48, 0x48, 0x30, 0x10, 0x18, 0x10, 0x18}

var heartGlyph = [8]byte{0x00, 0x66, 0xff, 0xff, 0xff, 0x7e, 0x3c, 0x18}

// mapCharset: the characters of the map (+ HUD glyphs for the side HUD).
func (g *gen) mapCharset() []byte {
	cs := make([]byte, 2048)
	for i, c := range g.chars {
		copy(cs[i*8:], g.p.Map.Chars[c][:])
	}
	if g.p.HUD.Pos >= HUDRight {
		sys := g.p.SysCharset()
		for d := 0; d < 10; d++ {
			copy(cs[(g.glyph0+d)*8:], sys[(0x30+d)*8:(0x31+d)*8])
		}
		for v := 0; v <= 8; v++ {
			copy(cs[(g.glyph0+10+v)*8:], sys[(0xf0+v)*8:(0xf1+v)*8])
		}
		copy(cs[(g.glyph0+19)*8:], heartGlyph[:])
		copy(cs[(g.glyph0+21)*8:], keyGlyph[:])
	}
	if g.dlgCode != nil {
		sys := g.p.SysCharset()
		for i, c := range g.dlgChars {
			copy(cs[(g.dlgFirst+i)*8:], sys[int(c)*8:int(c)*8+8])
		}
	}
	return cs
}

func hexBytes(sb *strings.Builder, b []byte) {
	for i := 0; i < len(b); i += 16 {
		var parts []string
		for _, v := range b[i:min(i+16, len(b))] {
			parts = append(parts, fmt.Sprintf("$%02x", v))
		}
		sb.WriteString("        !byte " + strings.Join(parts, ",") + "\n")
	}
}

func clamp(v, lo, hi int) int { return max(lo, min(hi, v)) }

// memory works out the memory use from the labels of the assembled game.
func (rep *Report) memory(L map[string]int, p *Project) {
	code := L["start"]
	end := L["dataend"]
	n := rep.Sections
	rep.RoomSizes = make([]int, n)
	for i := 0; i < n; i++ {
		next := L["seclo"]
		if i+1 < n {
			next = L[fmt.Sprintf("sec%d", i+1)]
		}
		rep.RoomSizes[i] = next - L[fmt.Sprintf("sec%d", i)]
		rep.Rooms += rep.RoomSizes[i]
	}
	picStart := end
	for i := 0; i < 3; i++ {
		if a, ok := L[fmt.Sprintf("pkb%d", i)]; ok {
			picStart = min(picStart, a)
		}
	}
	rep.Pictures = end - picStart
	rep.RoomTables = picStart - L["seclo"]
	rep.Charsets = L["pkspr"] - L["pkmapcs"]
	rep.SpriteBytes = L["sec0"] - L["pkspr"]
	first := -1
	for k, v := range L {
		if strings.HasPrefix(k, "sty") && (first < 0 || v < first) {
			first = v
		}
	}
	if first >= 0 {
		rep.Dialogs = L["hudc"] - first
	}
	rep.Engine = L["pkmapcs"] - code - rep.Dialogs
	if sid, err := ParseSID(p.SID); err == nil && len(p.SID) > 0 {
		rep.Music = len(sid.Data)
	}
	rep.Free = p.dataLimit() - end
	if rep.Free < 0 {
		rep.Free = 0
	}
}
