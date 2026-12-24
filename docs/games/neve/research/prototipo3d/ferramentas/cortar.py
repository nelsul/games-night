"""Cuts a turnaround sheet into its four views, all at one scale, for Tripo. Run: python3 cortar.py sheet name [height]"""
import os, sys, numpy as np
from PIL import Image
from scipy import ndimage as nd
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); sheet, name = sys.argv[1:3]; H = int(sys.argv[3]) if len(sys.argv) > 3 else 1400
im = Image.open(os.path.join(ROOT, 'raw', sheet + '.png')).convert('RGBA'); a = np.asarray(im)[::8, ::8, 3]; lab, n = nd.label(nd.binary_dilation(a > 100, iterations=2))
bx = sorted([s for i, s in enumerate(nd.find_objects(lab)) if (lab[s] == i + 1).sum() > 4000], key=lambda s: s[1].start); assert len(bx) == 4, len(bx)
top, bot = min(s[0].start for s in bx) * 8, max(s[0].stop for s in bx) * 8; side = max([bot - top] + [(s[1].stop - s[1].start) * 8 for s in bx]) + 60
for s, v in zip(bx, ('frente', 'esquerda', 'costas', 'direita')):
    cx = (s[1].start + s[1].stop) * 4; w = (s[1].stop - s[1].start) * 8 + 8; o = Image.new('RGBA', (side, side)); q = im.crop((cx - w // 2, top, cx + w // 2, bot)); o.paste(q, ((side - w) // 2, (side - (bot - top)) // 2)); o.resize((H, H), Image.LANCZOS).save(os.path.join(ROOT, 'raw', f'{name}-{v}.png'))
print(name, side)
