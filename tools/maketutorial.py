#!/usr/bin/env python3
"""Makes the data of the tutorial game "PIXEL QUEST" (internal/app/tutdata).

All graphics are drawn in tools/tutorial_art.py (own artwork for C64 TopDown GM): 16 × 16 tiles
become 2 × 2 hires C64 characters, the figures hires sprites; the title, game over and won
pictures are put together from them and the C64 character ROM.  Usage:

    python3 tools/maketutorial.py
"""
import json, os, sys
from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from tutorial_art import TILES, FIGURES

OUT = os.path.join(HERE, '..', 'internal', 'app', 'tutdata')
ROM = open(os.path.join(HERE, '..', 'internal', 'c64', 'charset', 'upper.bin'), 'rb').read()


def tile_px(name):
    return TILES[name]


# name: (colour, kind) – kind: floor, wall, death
TILESET = {
    'grass': (5, 'floor'),
    'grass2': (5, 'floor'),
    'path': (9, 'floor'),
    'flower': (7, 'floor'),
    'flower2': (10, 'floor'),
    'tree': (13, 'wall'),
    'palm': (5, 'wall'),
    'bush': (5, 'wall'),
    'water': (6, 'death'),
    'water2': (14, 'death'),
    'bridge': (8, 'floor'),
    'wall': (12, 'wall'),
    'dwall': (11, 'wall'),
    'grave': (15, 'wall'),
    'cross': (15, 'wall'),
    'spikes': (2, 'death'),
    'gate': (8, 'floor'),
    'chest': (7, 'wall'),
    'sign': (9, 'floor'),
    'portal': (4, 'floor'),
    'dfloor': (11, 'floor'),
    'fence': (9, 'wall'),
    'mush': (10, 'wall'),
}
LEGEND = {'.': None, ',': 'grass', ';': 'grass2', ':': 'path', 'f': 'flower', 'F': 'flower2', 'T': 'tree',
          'P': 'palm', 'b': 'bush', '~': 'water', 'w': 'water2', '=': 'bridge', '#': 'wall', '%': 'dwall',
          '+': 'grave', 'x': 'cross', '^': 'spikes', 'D': 'gate', 'C': 'chest', 's': 'sign', 'O': 'portal',
          'g': 'dfloor', '|': 'fence', 'm': 'mush',
          }

# the six rooms: 20 × 10 tiles of 16 × 16 pixels = 40 × 20 characters (a section with the HUD on top)
ROOMS = {
 (0, 0): [  # A: the village – start
  "TTTTTTTTTTTTTTTTTTTT",
  "T,,;,,,,,,f,,,,,;,,T",
  "T,,,,,,bb,,,,,,,,,,T",
  "T,,,,,,bb,,,,F,,,,,T",
  "T,,,,,,,,,::::::::::",
  "T,,,f,,,,,::::::::::",
  "T,,,,,,,,,,,,,,P,,,T",
  "T,,bb,,,,,,,,,,,,f,T",
  "T,,bb,,,,,,F,,,,,,,T",
  "TTTTTTTTTTTTTTTTTTTT"],
 (1, 0): [  # B: the forest
  "TTTTTTTTTTTTTTTTTTTT",
  "T,,,,T,,,,,,T,,,,,,T",
  "T,,,,T,,bb,,T,,,f,,T",
  "T,,,,,,,bb,,,,,T,,,T",
  "::::,,,,,,,,,,,,::::",
  "::::,,,,,,,,,,,,::::",
  "T,,,,,,T,,,,,,,T,,,T",
  "T,,,T,,T,,,s,,,,,,,T",
  "T,F,T,,,,,,,,,,T,,,T",
  "TTTTTTTTTTTTTTTTTTTT"],
 (2, 0): [  # C: the lake
  "TTTTTTTTTTTTTTTTTTTT",
  "T,,,~~~~~~~~~~,,,,,T",
  "T,,~~~w~~~~w~~~,,,,T",
  "T,,~~~~~~~~~~~~,,,,T",
  ":::=============:::T",
  ":::=============:::T",
  "T,,~~~~~~,,~~~~,,,,T",
  "T,,,~~w~~,,~~~,,f,,T",
  "T,,,,,,,,,::,,,,,,,T",
  "TTTTTTTTT::TTTTTTTTT"],
 (2, 1): [  # D: the ruins – the door opens with story point 3
  "#########::#########",
  "#.,.+....::.....+.,#",
  "#........::..x.....#",
  "#..+.....::........#",
  "D........::........#",
  "D...+....::...+....#",
  "#........::::::....#",
  "#..x.........+..,..#",
  "#.,......^^......,.#",
  "####################"],
 (1, 1): [  # E: the dungeon – the portal leads to the hall
  "%%%%%%%%%%%%%%%%%%%%",
  "%gggggggg%ggggggggg%",
  "%gOggggg^%gg^^^gggg%",
  "%gggggggg%ggggggggg%",
  "ggggg%%%%%gggggggggg",
  "ggggg%gggggggg%%gggg",
  "%ggggg%ggggggg%gggg%",
  "%ggg^^%gggggggggggg%",
  "%gggggggggg^^gggggg%",
  "%%%%%%%%%%%%%%%%%%%%"],
 (0, 1): [  # F: the hall of the key – reached by the portal; the final portal wins the game
  "%%%%%%%%%%%%%%%%%%%%",
  "%ggggggg%gggg%ggggg%",
  "%gOggggg%gCgg%ggggg%",
  "%ggggggg%gggg%ggggg%",
  "%%%DD%%%%gggg%gggggg",
  "%gggggggggggg%gggggg",
  "%ggggg%%gggg%%ggggg%",
  "%ggggggggggggggggg%%",
  "%gg^^gggggggg^^ggg%%",
  "%%%%%%%%%%%%%%%%%%%%"],
}

# --- characters --------------------------------------------------------------------------------
chars, colors, index = [], [], {}
def add_char(bits, col):
    key = (tuple(bits), col)
    if key not in index:
        index[key] = len(chars)
        chars.append(list(bits))
        colors.append(col)
    return index[key]
EMPTY = add_char([0] * 8, 0)
def rom_char(code, col):
    return add_char(list(ROM[code * 8:code * 8 + 8]), col)
HEART = rom_char(0x53, 2)     # extra life
DIAMOND = rom_char(0x5A, 13)  # extra energy

tilechars = {}
for name, (col, kind) in TILESET.items():
    px = tile_px(name)
    q = []
    for ty in range(2):
        for tx in range(2):
            bits = []
            for y in range(8):
                b = 0
                for x in range(8):
                    b = b << 1 | px[ty * 8 + y][tx * 8 + x]
                bits.append(b)
            q.append(add_char(bits, col))
    tilechars[name] = q

W, H = 120, 40
mp = [EMPTY] * (W * H)
kinds = {}  # char cell → floor/wall/death (from the tile)
for (sx, sy), rows in ROOMS.items():
    assert len(rows) == 10, (sx, sy)
    for ty, row in enumerate(rows):
        assert len(row) == 20, (sx, sy, ty, row)
        for tx, c in enumerate(row):
            x0, y0 = sx * 40 + tx * 2, sy * 20 + ty * 2
            name = LEGEND[c]
            if name is None:
                continue
            q = tilechars[name]
            kind = TILESET[name][1]
            for k in range(4):
                x, y = x0 + k % 2, y0 + k // 2
                mp[y * W + x] = q[k]
                kinds[(x, y)] = kind

# pickups: single characters on the floor (they vanish when taken)
energy_cells = [(12, 14), (48, 4), (92, 36), (24, 34)]
life_cells = [(110, 6), (70, 33)]
for (x, y) in energy_cells + life_cells:
    assert kinds.get((x, y), 'floor') == 'floor', (x, y)
for (x, y) in energy_cells:
    mp[y * W + x] = DIAMOND
for (x, y) in life_cells:
    mp[y * W + x] = HEART

assert len(chars) <= 230, len(chars)

# --- sprites -----------------------------------------------------------------------------------
def sprite_from_grid(g, color):
    data = bytearray(63)
    for y in range(16):
        for x in range(16):
            if g[y][x]:
                X, Y = x + 4, y + 2
                data[Y * 3 + X // 8] |= 0x80 >> (X % 8)
    return {'data': data.hex(), 'color': color}

def sprite_from_bits(rows, color):
    data = bytearray(63)
    for y, row in enumerate(rows):
        for x, ch in enumerate(row):
            if ch == '#':
                X, Y = x + (24 - len(row)) // 2, y + (21 - len(rows)) // 2
                data[Y * 3 + X // 8] |= 0x80 >> (X % 8)
    return {'data': data.hex(), 'color': color}

COLOURS = [('Hero', 1), ('Slime', 13), ('Ghost', 14), ('Skeleton', 15), ('Mouse', 8), ('Sage', 7)]
sprites, figures = [], []
for name, col in COLOURS:
    fa, fb = FIGURES[name]
    figures.append({'name': name, 'first': len(sprites)})
    sprites.append(sprite_from_grid(fa, col))
    sprites.append(sprite_from_grid(fb, col))
shot_first = len(sprites)
star = [
    ["...#...", "...#...", "..###..", "#######", "..###..", "...#...", "...#..."],
    ["#.....#", ".#...#.", "..###..", "..###..", "..###..", ".#...#.", "#.....#"],
]
sprites.append(sprite_from_bits(star[0], 7))
sprites.append(sprite_from_bits(star[1], 7))
eshot_first = len(sprites)
ball = [[".##.", "####", "####", ".##."], [".#.", "###", ".#."]]
sprites.append(sprite_from_bits(ball[0], 10))
sprites.append(sprite_from_bits(ball[1], 2))

# --- pictures (title, game over, won): 320 × 200, C64 colours, hires (2 colours per 8 × 8 cell) --
def text(px, s, cx, cy, col, scale):
    for i, ch in enumerate(s.upper()):
        code = ord(ch)
        if 64 <= code <= 95:
            code -= 64
        for y in range(8):
            b = ROM[code * 8 + y]
            for x in range(8):
                if b & (0x80 >> x):
                    for yy in range(scale):
                        for xx in range(scale):
                            X, Y = cx + (i * 8 + x) * scale + xx, cy + y * scale + yy
                            if 0 <= X < 320 and 0 <= Y < 200:
                                px[Y * 320 + X] = col

def centre(px, s, y, col, scale):
    text(px, s, (320 - len(s) * 8 * scale) // 2 // 8 * 8, y, col, scale)

def tile_into(px, name, x0, y0, col=None):
    c = TILESET[name][0]
    t = tile_px(name)
    for y in range(16):
        for x in range(16):
            if t[y][x]:
                px[(y0 + y) * 320 + x0 + x] = col if col is not None else c

def figure_into(px, name, x0, y0, col, scale):
    g = FIGURES[name][0]
    for y in range(16):
        for x in range(16):
            if g[y][x]:
                for yy in range(scale):
                    for xx in range(scale):
                        px[(y0 + y * scale + yy) * 320 + x0 + x * scale + xx] = col

def frame_trees(px, name):
    for x in range(0, 320, 16):
        tile_into(px, name, x, 0)
        tile_into(px, name, x, 184)
    for y in range(16, 184, 16):
        tile_into(px, name, 0, y)
        tile_into(px, name, 304, y)

def save(px, name):
    im = Image.new('P', (320, 200))
    im.putpalette(sum(([i * 16, i * 16, i * 16] for i in range(16)), []))
    im.putdata(px)
    im.save(os.path.join(OUT, name))

os.makedirs(OUT, exist_ok=True)
title = [0] * 64000
frame_trees(title, 'tree')
centre(title, 'PIXEL QUEST', 32, 7, 2)
centre(title, 'THE LOST KEY', 56, 15, 1)
figure_into(title, 'Hero', 128, 80, 1, 4)
centre(title, 'PRESS FIRE', 160, 13, 1)
save(title, 'title.png')

over = [0] * 64000
frame_trees(over, 'grave')
centre(over, 'GAME OVER', 48, 2, 2)
figure_into(over, 'Ghost', 128, 80, 14, 4)
centre(over, 'THE GHOSTS WON', 160, 15, 1)
save(over, 'gameover.png')

won = [0] * 64000
frame_trees(won, 'flower')
centre(won, 'WELL DONE!', 32, 7, 2)
figure_into(won, 'Hero', 96, 72, 1, 4)
figure_into(won, 'Sage', 160, 72, 7, 4)
centre(won, 'YOU FOUND THE KEY', 160, 13, 1)
save(won, 'won.png')

data = {
    'note': 'Made by tools/maketutorial.py from tools/tutorial_art.py (own artwork).',
    'w': W, 'h': H, 'bg': 0, 'border': 0, 'empty': EMPTY,
    'chars': [bytes(c).hex() for c in chars], 'colors': colors, 'map': mp,
    'walls': sorted(['%d,%d' % k for k, v in kinds.items() if v == 'wall']),
    'deaths': sorted(['%d,%d' % k for k, v in kinds.items() if v == 'death']),
    'floorChar': tilechars['grass'][0], 'doorChar': tilechars['dfloor'][0],
    'energyCells': energy_cells, 'lifeCells': life_cells,
    'gate': tilechars['gate'],
    'sprites': sprites, 'figures': figures, 'shot': shot_first, 'enemyShot': eshot_first,
}
with open(os.path.join(OUT, 'tutorial.json'), 'w') as f:
    json.dump(data, f, separators=(',', ':'))
print('characters', len(chars), 'sprites', len(sprites))
