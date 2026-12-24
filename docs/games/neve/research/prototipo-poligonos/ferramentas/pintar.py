"""Paints what the simple 3D models are made from with Nano Banana 3, inside a budget of its own.

Reads pecas.json. A picture that is already in raw/ is skipped. The key comes from the environment
(GEMINI_API_KEY) and is never printed. raw/livro.json counts every call, failed ones included.

Run: python3 -I pintar.py [--refazer] id [id ...]
"""
import base64, fcntl, json, os, sys, threading, time, urllib.error, urllib.request
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RAW = os.path.join(ROOT, 'raw')
BOOK = os.path.join(RAW, 'livro.json')
PRICE = {'1K': 0.0336, '2K': 0.0504, '4K': 0.113}
PRICE_IN = 0.002
BRL = 5.66
CAP = 110.0  # reais: 43.06 spent up to the whole cast; then Nelson put more in for everything the game still lacks
URL = 'https://generativelanguage.googleapis.com/v1beta/interactions'
lock = threading.Lock()
cat = json.load(open(os.path.join(ROOT, 'pecas.json'), encoding='utf-8'))
args = sys.argv[1:]
redo = '--refazer' in args
ids = [a for a in args if not a.startswith('--')]
key = os.environ.get('GEMINI_API_KEY') or sys.exit('GEMINI_API_KEY is not in the environment')


def book():
    try:
        return json.load(open(BOOK))
    except (OSError, ValueError):
        return {'reais': 0.0, 'pedidos': []}


def reserve(p):
    c = (PRICE[p['size']] + PRICE_IN * len(p.get('refs', []))) * BRL
    with lock, open(BOOK + '.trava', 'w') as gate:  # another run may be painting too
        fcntl.flock(gate, fcntl.LOCK_EX)
        b = book()
        if b['reais'] + c > CAP:
            return False
        b['reais'] = round(b['reais'] + c, 4)
        b['pedidos'].append([p['id'], round(c, 3)])
        with open(BOOK + '.novo', 'w') as f:
            json.dump(b, f, indent=0)
        os.replace(BOOK + '.novo', BOOK)
        return True


def path(i):
    return i if os.path.isabs(i) else os.path.join(RAW, i + '.png')


def ask(p):
    words = p['text']
    for k, v in cat['frases'].items():
        words = words.replace('{' + k + '}', v)
    said = [{'type': 'text', 'text': words}]
    for r in p.get('refs', []):
        said.append({'type': 'image', 'mime_type': 'image/png', 'data': base64.b64encode(open(path(r), 'rb').read()).decode()})
    want = {'type': 'image', 'aspect_ratio': p['ratio'], 'image_size': p['size'], 'background': 'transparent', 'mime_type': 'image/png'}
    if p.get('cheio'):  # a place, painted edge to edge
        del want['background']
    req = urllib.request.Request(URL, data=json.dumps({'model': 'gemini-nano-banana-3', 'input': said, 'response_format': want}).encode(), method='POST',
                                 headers={'x-goog-api-key': key, 'Content-Type': 'application/json', 'Api-Revision': '2026-05-20'})
    try:
        d = json.load(urllib.request.urlopen(req, timeout=240))
    except urllib.error.HTTPError as e:
        return None, f'HTTP {e.code} ' + e.read().decode('utf-8', 'replace')[:300]
    except OSError as e:
        return None, str(e)[:200]
    for step in d.get('steps') or []:
        for part in step.get('content') or []:
            if step.get('type') == 'model_output' and part.get('type') == 'image' and part.get('data'):
                return base64.b64decode(part['data']), None
    return None, json.dumps(d)[:300]


def job(i):
    p = by[i]
    out = path(i)
    if os.path.exists(out):
        if not redo:
            return print('exists', i)
        os.makedirs(os.path.join(RAW, 'recusadas'), exist_ok=True)
        os.rename(out, os.path.join(RAW, 'recusadas', f'{i}-{int(time.time())}.png'))
    if not reserve(p):
        return print('over budget:', i)
    img, err = ask(p)
    if err:
        return print('FAILED', i, err.replace(key, '***'))
    open(out, 'wb').write(img)
    print('ok', i, len(img) // 1024, 'KB')


by = {p['id']: p for p in cat['pecas']}
missing = [i for i in ids if i not in by]
if missing:
    sys.exit('unknown: ' + ', '.join(missing))
with ThreadPoolExecutor(10) as ex:
    list(ex.map(job, ids))
print(f"spent R$ {book()['reais']:.2f} of R$ {CAP:.2f}")
