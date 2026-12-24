"""Gives the light hair and beard of a painted sheet another color, keeping every brush stroke.

Run: python3 cabelo.py sheet dark light   (colors as RRGGBB). The first version is kept as raw/<sheet>-antes.png.
"""
import os, sys, numpy as np
from PIL import Image
from scipy import ndimage as nd
Image.MAX_IMAGE_PIXELS = None
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
name, dark, light = sys.argv[1:4]
path, before = (os.path.join(ROOT, 'raw', name + x) for x in ('.png', '-antes.png'))
if not os.path.exists(before): os.rename(path, before)
a = np.asarray(Image.open(before).convert('RGBA')).astype(np.float32); rgb = a[..., :3]; H = a.shape[0]
hexa = lambda s: np.array([int(s[i:i + 2], 16) for i in (0, 2, 4)], np.float32)
top = np.where(a[..., 3].max(1) > 128)[0][0]; end = int(top + (H - top) * .24)  # only the head
red = nd.uniform_filter(rgb[..., 0] - rgb[..., 1], 9); light_, blue, gray = rgb.max(-1), nd.uniform_filter(rgb[..., 2] - rgb[..., 0], 9), rgb.max(-1) - rgb.min(-1)  # blue: this one's skin leans to it, the hair doesn't
seed = (light_ > 84) & (blue < 9) & (red < 7) & (gray < 30) & (a[..., 3] > 100); seed[end:] = False
seed = nd.binary_opening(seed, iterations=3); lab, n = nd.label(nd.binary_dilation(seed, iterations=5)); size = np.bincount(lab.ravel()); big = size > 1700; big[0] = False
mask = big[lab] & (blue < 10) & (red < 9) & (gray < 36) & (light_ > 52); mask = nd.gaussian_filter(nd.binary_closing(mask, iterations=4).astype(np.float32), 1.6)[..., None]
k = np.clip((light_ - 70) / 165, 0, 1)[..., None] ** 1.15; new = hexa(dark) * (1 - k) + hexa(light) * k
a[..., :3] = rgb * (1 - mask) + new * mask; Image.fromarray(a.clip(0, 255).astype(np.uint8)).save(path); print(name, 'hair', int(mask.sum()), 'dots')
