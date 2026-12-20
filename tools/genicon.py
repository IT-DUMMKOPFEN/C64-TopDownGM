#!/usr/bin/env python3
"""Draws the icon of C64 TopDown GM (own pixel design) and writes all its files:

    res/c64topdowngm.png, res/c64topdowngm.ico   (256 × 256 / 16 … 256)
    cmd/c64topdowngm/appicon.png                 (window icon on Linux)
    internal/app/logo16.png, logo64.png           (menu bar)
    cmd/c64topdowngm/rsrc_windows_amd64.syso      (Windows: icon + manifest, see gensyso.py)
"""
import io, os, struct, subprocess, sys
from PIL import Image

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..')
C = {'.': None, 'k': (0, 0, 0), 'w': (255, 255, 255), 'b': (0x35, 0x28, 0x79), 'B': (0x78, 0x69, 0xC4),
     'g': (0x58, 0x8D, 0x43), 'G': (0x9A, 0xD2, 0x84), 'y': (0xEE, 0xEE, 0x77), 'r': (0x88, 0x39, 0x32),
     'R': (0xB8, 0x69, 0x62), 'o': (0xDD, 0x88, 0x55), 'c': (0x67, 0xB6, 0xBD), 'p': (0x8B, 0x3F, 0x96),
     'd': (0x44, 0x44, 0x44), 'l': (0x95, 0x95, 0x95), 'n': (0x66, 0x44, 0x00)}

# 32 × 32: a room seen from above – trees, a path, the hero, a key and a heart; C64 rainbow below
ART = [
    "..BBBBBBBBBBBBBBBBBBBBBBBBBBBB..",
    ".BbbbbbbbbbbbbbbbbbbbbbbbbbbbbB.",
    "BbGgGGgGGgGGgGGgGGgGGgGGgGGgGGbB",
    "BbgGggGggGggGggGggGggGggGggGgGbB",
    "BbGkkkkkkkkkkkkkkkkkkkkkkkkkGgbB",
    "BbgkkkkkkkkkkkkkkkkkkkkkkkkkgGbB",
    "BbGkkRkRkkkkkkkkkkkkkkkkkkkkGgbB",
    "BbgkRRRRRkkkkkkkkkkkkkkkkkkkgGbB",
    "BbGkkRRRkkkkkkkkkkkkkkkkkkkkGgbB",
    "BbgkkkRkkkkkkkkwwwwkkkkkkkkkgGbB",
    "BbGkkkkkkkkkkkwlllwwkkkkkkkkGgbB",
    "BbgkkkkkkkkkkkwwwwwwkkkkkkkkgGbB",
    "BbGkkkkkkkkkkkwkwwkwkkkkkkkkGgbB",
    "BbgkkkkkkkkkkkwwwwwwkkkkkkkkgGbB",
    "BbGkkkkkkkkkkkkwkkwkkkkkkkkkGgbB",
    "BbgkkkkkkkkkkkwwwwwwkkkkkkkkgGbB",
    "BbGkkkkkkkkkkwkwwwwkwkkkkkkkGgbB",
    "BbgkkkkkkkkkkkkwkkwkkkkkkkkkgGbB",
    "BbGnnnnnnnnnnnnnnnnnnnnnnnnnnnbB",
    "BbgnononononononononononononnnbB",
    "BbGnnnnnnnnnnnnnnnnnnnnnnnnnnnbB",
    "BbgkkkkkkkkkkkkkkkkkkkkkkkkkgGbB",
    "BbGkkkkkkkkkkkkkkkkkkkkkkyyyGgbB",
    "BbgkkkkkkkkkkkkkkkkyyyyyyykyGgbB",
    "BbGkkkkkkkkkkkkkkkkykkykkyyyGgbB",
    "BbgGggGggGggGggGggGggGggGggGgGbB",
    "BbrrGgGGgGGgGGgGGgGGgGGgGGgGGgbB",
    "BbooorgGggGggGggGggGggGggGggGgbB",
    "ByyyooorbbbbbbbbbbbbbbbbbbbbbbbB",
    "BGGGyyyoorbbbbbbbbbbbbbbbbbbbbbB",
    ".ccGGGyyyorbbbbbbbbbbbbbbbbbbbB.",
    "..pccGGGyyorBBBBBBBBBBBBBBBBBB..",
]

def art(scale):
    im = Image.new('RGBA', (32, 32), (0, 0, 0, 0))
    for y, row in enumerate(ART):
        assert len(row) == 32, (y, len(row))
        for x, ch in enumerate(row):
            if C[ch]:
                im.putpixel((x, y), C[ch] + (255,))
    return im.resize((32 * scale, 32 * scale), Image.NEAREST)

base = art(2)  # 64 × 64
big = art(8)   # 256 × 256
big.save(os.path.join(ROOT, 'res', 'c64topdowngm.png'))
big.save(os.path.join(ROOT, 'cmd', 'c64topdowngm', 'appicon.png'))
base.save(os.path.join(ROOT, 'internal', 'app', 'logo64.png'))
art(1).resize((16, 16), Image.LANCZOS).save(os.path.join(ROOT, 'internal', 'app', 'logo16.png'))
imgs = [art(1).resize((16, 16), Image.LANCZOS), art(1), base, art(4), big]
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
