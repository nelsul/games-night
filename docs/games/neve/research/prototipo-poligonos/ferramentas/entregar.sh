#!/bin/sh
# Puts a finished model on the page: entregar.sh short-name name-on-the-page [light] [color] (for example: pfg feiticeira-geada,
# or ph cacador .8 1.2: darker, and richer in color, for a pale one).
# Dots of the texture that no ray reached are black: they take the color of the nearest painted one.
cd "$(dirname "$0")/.." && cp "raw/$1.glb" "pagina/pecas/$2.glb" && ${PY:-python3} -c "
import numpy as np
from PIL import Image
from scipy import ndimage as nd
a = np.asarray(Image.open('raw/$1.png').convert('RGB')); hole = nd.binary_dilation(a.max(-1) < 14, iterations=2)
at = nd.distance_transform_edt(hole, return_distances=False, return_indices=True)
a = a[tuple(at)].astype(float) * ${3:-1}; g = a.mean(-1, keepdims=True); a = g + (a - g) * ${4:-1}
Image.fromarray(a.clip(0, 255).astype(np.uint8)).save('pagina/pecas/$2.webp', quality=90, method=5); print('$2', round(hole.mean() * 100, 1), '% filled')"
