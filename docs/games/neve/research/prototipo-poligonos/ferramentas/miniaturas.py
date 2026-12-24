"""Puts the small pictures of the page together in one: relatorio/mini-*.webp, made by fotografar.py pagina=minis, go to
pagina/mini.webp, and where each one is in it to pagina/minis.js. Run it with the Python that has Pillow."""
import glob, json, os
from PIL import Image
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); W, H, C = 168, 220, 12
names = sorted(n for n in (os.path.basename(f)[5:-5] for f in glob.glob(os.path.join(HERE, 'relatorio', 'mini-*.webp'))) if not n.startswith('elmo-') or n.count('-') == 2)
sheet = Image.new('RGBA', (W * C, H * -(-len(names) // C))); at = {}
for i, n in enumerate(names):
    im = Image.open(os.path.join(HERE, 'relatorio', f'mini-{n}.webp')).convert('RGBA'); x, y = i % C * W, i // C * H; sheet.paste(im, (x, y)); at[n] = [x, y, *im.size]
sheet.save(os.path.join(HERE, 'pagina', 'mini.webp'), quality=88, method=6)
open(os.path.join(HERE, 'pagina', 'minis.js'), 'w', encoding='utf-8').write(f'// Written by ferramentas/miniaturas.py: where each small picture is in mini.webp, as [x, y, width, height].\nexport const FOLHA = {json.dumps(list(sheet.size))};\nexport const MINIS = {json.dumps(at)};\n')
print(len(names), 'pictures,', os.path.getsize(os.path.join(HERE, 'pagina', 'mini.webp')) // 1024, 'KB')
