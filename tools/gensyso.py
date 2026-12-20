#!/usr/bin/env python3
"""Writes a Windows resource object (.syso, COFF for AMD64) with an icon group and a manifest,
which the Go linker puts into the .exe.  Usage: gensyso.py <icon.ico> <app.manifest> <out.syso>"""
import struct, sys

ico, manifest, out = sys.argv[1:4]
d = open(ico, 'rb').read()
_, _, n = struct.unpack_from('<HHH', d, 0)
icons = []  # (width, height, colours, planes, bits, data)
for i in range(n):
    w, h, cc, _, planes, bits, size, off = struct.unpack_from('<BBBBHHII', d, 6 + 16 * i)
    icons.append((w, h, cc, planes, bits, d[off:off + size]))
group = struct.pack('<HHH', 0, 1, len(icons))
for k, (w, h, cc, planes, bits, data) in enumerate(icons):
    group += struct.pack('<BBBBHHIH', w, h, cc, 0, planes, bits, len(data), k + 1)
man = open(manifest, 'rb').read()

RT_ICON, RT_GROUP_ICON, RT_MANIFEST = 3, 14, 24
LANG = 0x0409
tree = [(RT_ICON, [(k + 1, ic[5]) for k, ic in enumerate(icons)]),
        (RT_GROUP_ICON, [(1, group)]),
        (RT_MANIFEST, [(1, man)])]

# layout: root dir, type dirs, name dirs (one language each), data entries, data
def dirsize(n): return 16 + 8 * n
off = dirsize(len(tree))
type_off = []
for t, items in tree:
    type_off.append(off)
    off += dirsize(len(items))
name_off = []
for t, items in tree:
    name_off.append([])
    for _ in items:
        name_off[-1].append(off)
        off += dirsize(1)
entry_off = []
for t, items in tree:
    entry_off.append([])
    for _ in items:
        entry_off[-1].append(off)
        off += 16
data_off = []
for t, items in tree:
    data_off.append([])
    for _, data in items:
        off = (off + 7) & ~7
        data_off[-1].append(off)
        off += len(data)
total = (off + 7) & ~7

sec = bytearray(total)
relocs = []
def dirhdr(at, nid):
    struct.pack_into('<IIHHHH', sec, at, 0, 0, 0, 0, 0, nid)
dirhdr(0, len(tree))
for i, (t, items) in enumerate(tree):
    struct.pack_into('<II', sec, 16 + 8 * i, t, 0x80000000 | type_off[i])
    dirhdr(type_off[i], len(items))
    for j, (rid, data) in enumerate(items):
        struct.pack_into('<II', sec, type_off[i] + 16 + 8 * j, rid, 0x80000000 | name_off[i][j])
        dirhdr(name_off[i][j], 1)
        struct.pack_into('<II', sec, name_off[i][j] + 16, LANG, entry_off[i][j])
        struct.pack_into('<IIII', sec, entry_off[i][j], data_off[i][j], len(data), 0, 0)
        relocs.append(entry_off[i][j])  # the RVA of the data: relocated by the linker
        sec[data_off[i][j]:data_off[i][j] + len(data)] = data

HDR, SECHDR = 20, 40
raw = HDR + SECHDR
rel = raw + len(sec)
sym = rel + 10 * len(relocs)
f = bytearray()
f += struct.pack('<HHIIIHH', 0x8664, 1, 0, sym, 1, 0, 0)
f += struct.pack('<8sIIIIIIHHI', b'.rsrc', 0, 0, len(sec), raw, rel, 0, len(relocs), 0, 0x40000040)
f += sec
for r in relocs:
    f += struct.pack('<IIH', r, 0, 3)  # IMAGE_REL_AMD64_ADDR32NB against symbol 0
f += struct.pack('<8sIhHBB', b'.rsrc', 0, 1, 0, 3, 0)
f += struct.pack('<I', 4)
open(out, 'wb').write(f)
print(out, len(f), 'bytes')
