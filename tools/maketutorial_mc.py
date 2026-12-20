#!/usr/bin/env python3
"""Makes the data of the multicolour tutorial game "PIXEL QUEST" (internal/app/tutdata/*_mc*).

The same six rooms as tools/maketutorial.py (the map layout, the cells of walls, deaths, pickups
and the actions are the same), but every tile is redrawn as 2 × 2 multicolour characters
(4 × 8 double-wide pixels in background, multicolour 1, multicolour 2 and the character colour)
and the figures become multicolour sprites. The pictures are multicolour bitmaps.  Usage:

    python3 tools/maketutorial_mc.py
"""
import contextlib, io, json, os, sys
from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
with contextlib.redirect_stdout(io.StringIO()):
    import maketutorial as base  # the rooms, the tile set and the cells (writes the hires data again)
from tutorial_art import TILES, FIGURES

OUT = base.OUT
BG, MC1, MC2 = 0, 13, 9         # black; light green (grass); brown (earth, wood, trunks)
SPR_MC1, SPR_MC2 = 11, 1        # dark grey (shade); white (eyes, holes)

# C64 colours (the program's default palette, for the preview and the pictures)
PAL = [0x000000, 0xFFFFFF, 0x9F4E44, 0x6ABFC6, 0xA057A3, 0x5CAB5E, 0x50459B, 0xC9D487,
       0xA1683C, 0x6D5412, 0xCB7E75, 0x626262, 0x898989, 0x9AE29B, 0x887ECB, 0xADADAD]


def flood_outside(px):
    """The empty pixels reachable from the edge of a 16 × 16 tile (the rest of the empty ones are inside)."""
    out = set()
    todo = [(x, y) for x in range(16) for y in (0, 15)] + [(x, y) for y in range(16) for x in (0, 15)]
    while todo:
        x, y = todo.pop()
        if not (0 <= x < 16 and 0 <= y < 16) or (x, y) in out or px[y][x]:
            continue
        out.add((x, y))
        todo += [(x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)]
    return out


def classify(px):
    """8 × 16 roles of a hires tile: 's' set, 'b' set at the border of the shape, 'i' inside, 'o' outside."""
    out = flood_outside(px)
    roles = []
    for y in range(16):
        row = []
        for x in range(8):
            a, b = px[y][2 * x], px[y][2 * x + 1]
            if a or b:
                edge = False
                for dx, dy in ((-1, 0), (1, 0), (0, -1), (0, 1)):
                    for xx in (2 * x, 2 * x + 1):
                        X, Y = xx + dx, y + dy
                        if not (0 <= X < 16 and 0 <= Y < 16) or (X, Y) in out:
                            if px[y][xx]:
                                edge = True
                row.append('b' if edge else 's')
            elif (2 * x, y) in out and (2 * x + 1, y) in out:
                row.append('o')
            else:
                row.append('i')
        roles.append(row)
    return roles


# tile: (character colour 0..7, {role: pen}, special) – pens: 0 background, 1 MC1, 2 MC2, 3 character colour
# roles: s set, b set at the edge of the shape, i enclosed, o outside
G = {'o': 1, 'i': 1}
SPEC = {
    'grass':   (5, dict(G, s=0, b=0)),
    'grass2':  (7, dict(G, s=0, b=3)),
    'path':    (7, {'o': 2, 'i': 2, 's': 0, 'b': 0}),
    'dfloor':  (6, {'o': 0, 'i': 0, 's': 2, 'b': 2}),
    'water':   (6, {'o': 3, 'i': 3, 's': 0, 'b': 0}),
    'water2':  (3, {'o': 3, 'i': 3, 's': 0, 'b': 0}),
    'portal':  (4, {'o': 0, 'i': 0, 's': 3, 'b': 3}),
    'flower':  (7, dict(G, s=3, b=3)),
    'flower2': (2, dict(G, s=3, b=3)),
    'tree':    (5, dict(G, s=3, b=0, i=0)),
    'palm':    (5, dict(G, s=3, b=0, i=0)),
    'bush':    (5, dict(G, s=3, b=0, i=2)),
    'bridge':  (7, {'o': 0, 'i': 0, 's': 2, 'b': 2}),
    'wall':    (2, {'o': 3, 'i': 3, 's': 0, 'b': 0}),
    'dwall':   (6, {'o': 3, 'i': 3, 's': 0, 'b': 0}),
    'grave':   (1, {'o': 0, 'i': 3, 's': 2, 'b': 2}),
    'cross':   (1, {'o': 0, 'i': 3, 's': 3, 'b': 2}),
    'spikes':  (1, {'o': 0, 'i': 2, 's': 3, 'b': 3}),
    'gate':    (7, {'o': 0, 'i': 0, 's': 2, 'b': 2}),
    'chest':   (7, {'o': 0, 'i': 2, 's': 3, 'b': 3}),
    'sign':    (0, dict(G, s=2, b=0, i=2)),
    'fence':   (7, dict(G, s=2, b=2)),
    'mush':    (2, {'o': 0, 'i': 3, 's': 1, 'b': 0}),
}
TRUNK_FROM = {'tree': 11, 'palm': 7}   # rows from here on: the shape is brown wood


def mc_tile(name):
    col, pens = SPEC[name]
    roles = classify(TILES[name])
    out = []
    for y, row in enumerate(roles):
        r = []
        for x, ro in enumerate(row):
            p = pens[ro]
            if name in TRUNK_FROM and y >= TRUNK_FROM[name] and ro in 'sb':
                p = 2
            r.append(p)
        out.append(r)
    return col, out


# --- characters ---------------------------------------------------------------------------------
chars, colors, index = [], [], {}


def add_char(rows, col):
    """rows: 8 lists of 4 pens; col: character colour 0..7 (stored as 8..15 = multicolour)."""
    bits = []
    for r in rows:
        b = 0
        for p in r:
            b = b << 2 | p
        bits.append(b)
    key = (tuple(bits), col)
    if key not in index:
        index[key] = len(chars)
        chars.append(bits)
        colors.append(col | 8)
    return index[key]


EMPTY = add_char([[0] * 4] * 8, 0)


def small(rows, col):
    return add_char([[int(c) for c in r] for r in rows], col)


HEART = small(["1111", "3113", "3333", "3333", "1331", "1331", "1111", "1111"], 2)
DIAMOND = small(["1111", "1331", "3303", "3333", "1331", "1131", "1111", "1111"], 3)

tilechars, tilepens = {}, {}
for name in base.TILESET:
    col, pens = mc_tile(name)
    tilepens[name] = (col, pens)
    q = []
    for ty in range(2):
        for tx in range(2):
            q.append(add_char([pens[ty * 8 + y][tx * 4:tx * 4 + 4] for y in range(8)], col))
    tilechars[name] = q

W, H = base.W, base.H
mp = [EMPTY] * (W * H)
for (sx, sy), rows in base.ROOMS.items():
    for ty, row in enumerate(rows):
        for tx, c in enumerate(row):
            name = base.LEGEND[c]
            if name is None:
                continue
            x0, y0 = sx * 40 + tx * 2, sy * 20 + ty * 2
            for k in range(4):
                mp[(y0 + k // 2) * W + x0 + k % 2] = tilechars[name][k]
for (x, y) in base.energy_cells:
    mp[y * W + x] = DIAMOND
for (x, y) in base.life_cells:
    mp[y * W + x] = HEART
assert len(chars) <= 230, len(chars)

# --- multicolour sprites: 12 × 21 double-wide pixels; 01 sprite MC1, 10 sprite colour, 11 sprite MC2 ---


def mc_sprite(px, w, h):
    """px: h rows of w (hires) 0/1 → 63 bytes, centred. Pairs of pixels: both set → sprite colour,
    one set → MC1 (shade), enclosed empty → MC2 (eyes); the pairing (even or odd start) that keeps
    the most pairs whole is used."""
    def pairs(off):
        cw = (w + off + 1) // 2
        g = []
        for y in range(h):
            row = []
            for x in range(cw):
                a = px[y][2 * x - off] if 0 <= 2 * x - off < w else 0
                b = px[y][2 * x + 1 - off] if 0 <= 2 * x + 1 - off < w else 0
                row.append(a + b)
            g.append(row)
        return g
    best = max((pairs(0), pairs(1)), key=lambda g: sum(v != 1 for r in g for v in r))
    cw = len(best[0])
    out = set()
    todo = [(x, y) for x in range(cw) for y in (0, h - 1)] + [(x, y) for y in range(h) for x in (0, cw - 1)]
    while todo:
        x, y = todo.pop()
        if not (0 <= x < cw and 0 <= y < h) or (x, y) in out or best[y][x]:
            continue
        out.add((x, y))
        todo += [(x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)]
    data = bytearray(63)
    ox, oy = (12 - cw) // 2, (21 - h) // 2
    for y in range(h):
        for x in range(cw):
            v = best[y][x]
            if v == 2:
                pen = 2
            elif v == 1:
                pen = 1
            elif (x, y) not in out:
                pen = 3
            else:
                continue
            X, Y = ox + x, oy + y
            data[Y * 3 + X // 4] |= pen << (6 - 2 * (X % 4))
    return data


def grid_rows(rows):
    return [[1 if c == '#' else 0 for c in r] for r in rows]


COLOURS = [('Hero', 7), ('Slime', 5), ('Ghost', 14), ('Skeleton', 15), ('Mouse', 8), ('Sage', 4)]
sprites, figures = [], []
for name, col in COLOURS:
    figures.append({'name': name, 'first': len(sprites)})
    for g in FIGURES[name]:
        sprites.append({'data': mc_sprite(g, 16, 16).hex(), 'color': col})
shot_first = len(sprites)
star = [["..#..", "..#..", "#####", "..#..", "..#.."], ["#...#", ".#.#.", "..#..", ".#.#.", "#...#"]]
for s in star:
    sprites.append({'data': mc_sprite(grid_rows([r.replace('#', '##').replace('.', '..') for r in s]), 10, 5).hex(), 'color': 7})
eshot_first = len(sprites)
ball = [[".##.", "####", "####", ".##."], ["..#..", ".###.", "..#.."]]
for s, c in zip(ball, (10, 2)):
    g = grid_rows([r.replace('#', '##').replace('.', '..') for r in s])
    sprites.append({'data': mc_sprite(g, len(g[0]), len(g)).hex(), 'color': c})

# --- pictures: 320 × 200 with double-wide pixels (multicolour bitmap, 3 colours + background per cell)


def put(px, x, y, c):
    """A double-wide pixel at (x, y) in 160 × 200."""
    if 0 <= x < 160 and 0 <= y < 200:
        px[y * 320 + 2 * x] = px[y * 320 + 2 * x + 1] = c


def tile_into(px, name, x0, y0):
    """A multicolour tile (8 × 16 double pixels) at (x0, y0) in 160 × 200."""
    col, pens = tilepens[name]
    cols = [BG, MC1, MC2, col]
    for y in range(16):
        for x in range(8):
            put(px, x0 + x, y0 + y, cols[pens[y][x]])


def sprite_into(px, data, col, x0, y0, scale):
    cols = [None, SPR_MC1, col, SPR_MC2]
    for y in range(21):
        for x in range(12):
            p = data[y * 3 + x // 4] >> (6 - 2 * (x % 4)) & 3
            if p:
                for yy in range(scale):
                    for xx in range(scale):
                        put(px, x0 + x * scale + xx, y0 + y * scale + yy, cols[p])


def text(px, s, cx, cy, col, shade):
    """C64 letters, 2 × 2 hires pixels each (8 double pixels wide), with a shadow."""
    for i, ch in enumerate(s.upper()):
        code = ord(ch)
        if 64 <= code <= 95:
            code -= 64
        for y in range(8):
            b = base.ROM[code * 8 + y]
            for x in range(8):
                if b & (0x80 >> x):
                    for k, (dx, dy, c) in enumerate(((1, 1, shade), (0, 0, col))):
                        for yy in range(2):
                            put(px, cx + i * 8 + x + dx, cy + y * 2 + yy + dy, c)


def centre(px, s, y, col, shade):
    text(px, s, (160 - len(s) * 8) // 2 // 4 * 4, y, col, shade)


def frame(px, name):
    for x in range(0, 160, 8):
        tile_into(px, name, x, 0)
        tile_into(px, name, x, 184)
    for y in range(16, 184, 16):
        tile_into(px, name, 0, y)
        tile_into(px, name, 152, y)


def ground(px, name, y0, y1):
    for y in range(y0, y1, 16):
        for x in range(8, 152, 8):
            tile_into(px, name, x, y)


def fig(name, k=0):
    f = next(f for f in figures if f['name'] == name)
    s = sprites[f['first'] + k]
    return bytes.fromhex(s['data']), s['color']


def save(px, name):
    im = Image.new('P', (320, 200))
    im.putpalette(sum(([i * 16, i * 16, i * 16] for i in range(16)), []))
    im.putdata(px)
    im.save(os.path.join(OUT, name))


title = [BG] * 64000
frame(title, 'tree')
ground(title, 'grass', 112, 176)
centre(title, 'PIXEL QUEST', 28, 7, 8)
centre(title, 'THE LOST KEY', 54, 3, 6)
d, c = fig('Hero')
sprite_into(title, d, c, 68, 96, 2)
for x in (24, 128):
    tile_into(title, 'flower', x, 144)
tile_into(title, 'flower2', 40, 128)
tile_into(title, 'bush', 112, 128)
centre(title, 'PRESS FIRE', 164, 1, 11)
save(title, 'title_mc.png')

over = [BG] * 64000
frame(over, 'dwall')
centre(over, 'GAME OVER', 36, 2, 9)
d, c = fig('Ghost')
sprite_into(over, d, c, 68, 70, 2)
for x in (28, 120):
    tile_into(over, 'grave', x, 100)
centre(over, 'THE GHOSTS WON', 156, 15, 11)
save(over, 'gameover_mc.png')

won = [BG] * 64000
frame(won, 'flower')
ground(won, 'grass', 112, 176)
centre(won, 'WELL DONE!', 28, 7, 8)
d, c = fig('Hero')
sprite_into(won, d, c, 48, 84, 2)
d, c = fig('Sage')
sprite_into(won, d, c, 88, 84, 2)
tile_into(won, 'chest', 76, 144)
centre(won, 'YOU FOUND THE KEY', 160, 1, 11)
save(won, 'won_mc.png')

data = {
    'note': 'Made by tools/maketutorial_mc.py from tools/tutorial_art.py (own artwork).',
    'w': W, 'h': H, 'bg': BG, 'border': 0, 'empty': EMPTY,
    'multi': True, 'mc1': MC1, 'mc2': MC2, 'sprMulti': True, 'sprMC1': SPR_MC1, 'sprMC2': SPR_MC2,
    'chars': [bytes(c).hex() for c in chars], 'colors': colors, 'map': mp,
    'walls': sorted(['%d,%d' % k for k, v in base.kinds.items() if v == 'wall']),
    'deaths': sorted(['%d,%d' % k for k, v in base.kinds.items() if v == 'death']),
    'floorChar': tilechars['grass'][0], 'doorChar': tilechars['dfloor'][0],
    'energyCells': base.energy_cells, 'lifeCells': base.life_cells,
    'gate': tilechars['gate'],
    'sprites': sprites, 'figures': figures, 'shot': shot_first, 'enemyShot': eshot_first,
}
with open(os.path.join(OUT, 'tutorial_mc.json'), 'w') as f:
    json.dump(data, f, separators=(',', ':'))

# preview of the tiles and the sprites (not part of the program)
if '--preview' in sys.argv:
    pv = [BG] * 64000
    for i, name in enumerate(base.TILESET):
        tile_into(pv, name, 4 + (i % 14) * 11, 4 + (i // 14) * 20)
    for i, s in enumerate(sprites):
        sprite_into(pv, bytes.fromhex(s['data']), s['color'], 4 + (i % 10) * 15, 50 + (i // 10) * 24, 1)
    im = Image.new('RGB', (320, 200))
    im.putdata([(PAL[c] >> 16, PAL[c] >> 8 & 255, PAL[c] & 255) for c in pv])
    im.resize((960, 600), Image.NEAREST).save('/tmp/mc_preview.png')
    # the six rooms (map 120 × 40 characters)
    cmap = {}
    for i, b in enumerate(chars):
        cmap[i] = (b, colors[i])
    im = Image.new('RGB', (W * 8, H * 8))
    pix = im.load()
    for cy in range(H):
        for cx in range(W):
            b, col = cmap[mp[cy * W + cx]]
            cols = [BG, MC1, MC2, col & 7]
            for y in range(8):
                for x in range(4):
                    c = PAL[cols[b[y] >> (6 - 2 * x) & 3]]
                    for xx in range(2):
                        pix[cx * 8 + 2 * x + xx, cy * 8 + y] = (c >> 16, c >> 8 & 255, c & 255)
    im.resize((W * 16, H * 16), Image.NEAREST).save('/tmp/mc_map.png')
print('characters', len(chars), 'sprites', len(sprites))
