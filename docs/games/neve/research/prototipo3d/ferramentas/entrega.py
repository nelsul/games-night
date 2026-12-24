"""The textures the page loads, at the size it needs them. Run: python3 entrega.py"""
import os, cv2, numpy as np
from PIL import Image
os.chdir(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))); Image.MAX_IMAGE_PIXELS = None
for src, out, size, q in [('cav_pintado', 'cavaleiro', 2048, 88), ('cabelo-curto', 'cabelo-curto', 1024, 90), ('cabelo-rabo', 'cabelo-rabo', 1024, 90), ('lobo-limpo', 'lobo', 2048, 88), ('lobo-limpo-dor', 'lobo-dor', 2048, 88), ('cabeca', 'rosto-calmo', 1024, 92)] + [(f'cabeca-{n}', f'rosto-{n}', 1024, 92) for n in ('decidido', 'grito', 'dor', 'sorriso')]:
    i = Image.open(f'raw/{src}.png').resize((size, size), Image.LANCZOS)
    if out[:5] == 'rosto':      # from the game's distance thin lines vanish: lashes, brows and mouth get thicker and darker
        d = np.asarray(i).astype(np.float32); bold = d.copy(); bold[..., :3] = cv2.erode(d[..., :3], np.ones((3, 3))); lum = cv2.GaussianBlur(bold[..., :3] @ np.array([.3, .6, .1], np.float32), (0, 0), .7); k = np.clip((150 - lum) / 45, 0, 1)[..., None]; d[..., :3] = d[..., :3] * (1 - k) + bold[..., :3] * k * .86 + d[..., :3] * k * 0; i = Image.fromarray(d.clip(0, 255).astype(np.uint8))
    i.save(f'pagina/pecas/{out}.webp', quality=q, method=6, exact=True)
    print(out, os.path.getsize(f'pagina/pecas/{out}.webp') // 1024, 'KB', i.mode)
