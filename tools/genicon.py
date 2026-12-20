#!/usr/bin/env python3
"""Draws the icon of C64 TopDown GM (own pixel design in the style of the other C64 tools: rounded C64
frame, C64 rainbow, a clear object in front) and writes all its files:

    res/c64topdowngm.png, res/c64topdowngm.ico   (256 × 256 / 16 … 256)
    cmd/c64topdowngm/appicon.png                 (window icon on Linux)
    internal/app/logo16.png, logo64.png           (menu bar)
    cmd/c64topdowngm/rsrc_windows_amd64.syso      (Windows: icon + manifest, see gensyso.py)
"""
import io, os, struct, subprocess, sys
from PIL import Image, ImageDraw

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..')
N = 64  # design grid (pixel art, like the icons of the other C64 tools: C64 DPainter …)
OUT = (0x10, 0x10, 0x18, 255)


def art(scale):
    """The icon at 64 × 64 × scale/2: the rounded C64 frame, the C64 rainbow rising to the right,
    a room of a top-down game (grass, trees, a path, the hero) and in front a C64 joystick."""
    im = Image.new('RGBA', (N, N), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.rounded_rectangle((0, 0, N - 1, N - 1), radius=10, fill=(0x78, 0x69, 0xC4, 255))
    d.rounded_rectangle((3, 3, N - 4, N - 4), radius=7, fill=(0x35, 0x28, 0x79, 255))
    # the room seen from above (upper part)
    d.rectangle((7, 7, 56, 36), fill=OUT)
    d.rectangle((8, 8, 55, 35), fill=(0x58, 0x8D, 0x43, 255))
    for x in range(8, 56, 4):           # grass tufts
        for y in range(9 + (x // 4) % 2 * 2, 35, 5):
            d.point((x + 1, y), fill=(0x9A, 0xD2, 0x84, 255))
    d.rectangle((8, 24, 55, 28), fill=(0x88, 0x60, 0x30, 255))   # the path
    for x in range(9, 55, 3):
        d.point((x, 26), fill=(0xC8, 0x98, 0x58, 255))
    for cx, cy in ((13, 13), (21, 12), (49, 14), (42, 11)):      # trees
        d.ellipse((cx - 4, cy - 4, cx + 4, cy + 4), fill=OUT)
        d.ellipse((cx - 3, cy - 3, cx + 3, cy + 3), fill=(0x2E, 0x6B, 0x2A, 255))
        d.point((cx - 1, cy - 1), fill=(0x9A, 0xD2, 0x84, 255))
    # the hero (white, with a black outline)
    hero = ["..kkkk..", ".kwwwwk.", ".kwkwkw.", ".kwwwwk.", "kkkwwkkk", "kwwwwwwk", ".kwkkwk.", ".kk..kk."]
    for y, row in enumerate(hero):
        for x, ch in enumerate(row):
            if ch != '.':
                d.point((31 + x, 15 + y), fill=OUT if ch == 'k' else (0xF4, 0xF4, 0xF4, 255))
    # a heart (extra energy)
    for x, y in ((47, 29), (49, 29), (46, 30), (47, 30), (48, 30), (49, 30), (50, 30), (47, 31), (48, 31), (49, 31), (48, 32)):
        d.point((x - 34, y - 10), fill=(0xD0, 0x40, 0x40, 255))
    # C64 rainbow rising to the right (wide pixels), behind the joystick
    cols = [(0xC4, 0x6C, 0x71), (0xE8, 0x8E, 0x2E), (0xED, 0xF1, 0x71), (0x56, 0xAC, 0x4D), (0x70, 0x6D, 0xEB)]
    for i, c in enumerate(cols):
        for x in range(4, 60, 2):
            y = int(round(58 - (x - 4) * 0.30 + i * 3 - 12))
            if y + 2 >= 38 and y < 60:
                d.rectangle((x, max(y, 38), x + 1, min(y + 2, 59)), fill=c + (255,))
    # the joystick: base with fire button, stick tilted to the upper right, red ball
    d.rounded_rectangle((14, 44, 46, 58), radius=4, fill=OUT)
    d.rounded_rectangle((15, 45, 45, 57), radius=3, fill=(0x30, 0x30, 0x34, 255))
    d.rectangle((17, 46, 43, 48), fill=(0x58, 0x58, 0x60, 255))           # top face
    d.ellipse((17, 48, 23, 53), fill=OUT)                                 # fire button
    d.ellipse((18, 49, 22, 52), fill=(0xE0, 0x30, 0x30, 255))
    d.point((19, 49), fill=(0xFF, 0xA0, 0xA0, 255))
    d.ellipse((28, 47, 36, 51), fill=OUT)                                 # stick socket
    d.line((32, 49, 40, 31), fill=OUT, width=5)                           # the stick
    d.line((32, 49, 40, 31), fill=(0x22, 0x22, 0x26, 255), width=3)
    d.line((33, 47, 39, 33), fill=(0x70, 0x70, 0x78, 255), width=1)
    d.ellipse((35, 24, 46, 35), fill=OUT)                                 # the ball
    d.ellipse((36, 25, 45, 34), fill=(0xD8, 0x30, 0x30, 255))
    d.ellipse((38, 26, 41, 29), fill=(0xFF, 0x9C, 0x9C, 255))
    return im.resize((N * scale // 2, N * scale // 2), Image.NEAREST)


base = art(2)  # 64 × 64
big = art(8)   # 256 × 256
big.save(os.path.join(ROOT, 'res', 'c64topdowngm.png'))
big.save(os.path.join(ROOT, 'cmd', 'c64topdowngm', 'appicon.png'))
base.save(os.path.join(ROOT, 'internal', 'app', 'logo64.png'))
art(2).resize((16, 16), Image.LANCZOS).save(os.path.join(ROOT, 'internal', 'app', 'logo16.png'))
imgs = [art(2).resize((16, 16), Image.LANCZOS), art(2).resize((32, 32), Image.LANCZOS), base, art(4), big]
entries, datas = [], []
for im in imgs:
    b = io.BytesIO(); im.save(b, 'PNG'); datas.append(b.getvalue())
off = 6 + 16 * len(imgs)
hdr = struct.pack('<HHH', 0, 1, len(imgs))
for im, data in zip(imgs, datas):
    w = im.width if im.width < 256 else 0
    hdr += struct.pack('<BBBBHHII', w, w, 0, 0, 1, 32, len(data), off)
    off += len(data)
ico = os.path.join(ROOT, 'res', 'c64topdowngm.ico')
open(ico, 'wb').write(hdr + b''.join(datas))
subprocess.check_call([sys.executable, os.path.join(ROOT, 'tools', 'gensyso.py'), ico,
                       os.path.join(ROOT, 'res', 'c64topdowngm.exe.manifest'),
                       os.path.join(ROOT, 'cmd', 'c64topdowngm', 'rsrc_windows_amd64.syso')])
print('ok')
