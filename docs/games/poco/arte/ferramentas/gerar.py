"""Generates the sources of Fundo do Poço's sprites with Cloudflare Workers AI (FLUX.2 klein 4B), inside a neuron budget.

Reads catalogo.json; writes raw/<id>.jpg; skips files that already exist, so it can be run again (delete a file to redo it).
Credentials come from games-night/.env (CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_AI_TOKEN) and are never printed.
The ledger (raw/ledger.json) counts an estimate per call, failed ones included, and stops before the cap. The free
allocation is 10,000 neurons per UTC day for the whole account, which other tools and the hub's game master share.

Run: python3 -I gerar.py [cap] [id ...]     (cap defaults to 5000 neurons; with ids, only those pictures)
"""
import base64, datetime, json, math, os, sys, threading, time, urllib.request, uuid
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RAW = os.path.join(ROOT, 'raw')
ENV = '/Users/nelsul/dev/games-night/.env'
MODEL = '@cf/black-forest-labs/flux-2-klein-4b'
args = sys.argv[1:]
CAP = float(args.pop(0)) if args and args[0].replace('.', '').isdigit() else 5000
ONLY = set(args)

env = {}
for line in open(ENV):
    if '=' in line and not line.lstrip().startswith('#'):
        k, v = line.strip().split('=', 1); env[k] = v.strip().strip('"').strip("'")
URL = f"https://api.cloudflare.com/client/v4/accounts/{env['CLOUDFLARE_ACCOUNT_ID']}/ai/run/{MODEL}"
TOKEN = env['CLOUDFLARE_AI_TOKEN']

cat = json.load(open(os.path.join(ROOT, 'catalogo.json')))
lock = threading.Lock()
LEDGER = os.path.join(RAW, 'ledger.json')
LOG = os.path.join(RAW, 'gerar.log')
today = datetime.datetime.now(datetime.timezone.utc).date().isoformat()

def ledger():
    try:
        d = json.load(open(LEDGER))
    except Exception:
        d = {}
    if d.get('dia') != today: d = {'dia': today, 'gasto': 0.0}
    return d

def log(msg):
    with lock:
        with open(LOG, 'a') as f: f.write(f"{datetime.datetime.now():%H:%M:%S} {msg}\n")

# The price table gives ~26 neurons per 512 tile; real use measured 1.6x to 2.2x that, so estimates are scaled up.
FACTOR = 2.2
def cost(ref): return (26.05 + (5.37 if ref else 0)) * FACTOR   # every picture here is one 512x512 tile

stop = threading.Event()   # set when Cloudflare says the daily allocation is used up

def reserve(c):
    with lock:
        d = ledger()
        if d['gasto'] + c > CAP: return False
        d['gasto'] = round(d['gasto'] + c, 2)
        json.dump(d, open(LEDGER, 'w'))
        return True

def call(prompt, ref=None):
    b = uuid.uuid4().hex
    parts = []
    for k, v in (('prompt', prompt), ('width', '512'), ('height', '512')):
        parts.append(f'--{b}\r\nContent-Disposition: form-data; name="{k}"\r\n\r\n{v}\r\n'.encode())
    if ref:
        parts.append(f'--{b}\r\nContent-Disposition: form-data; name="input_image_0"; filename="ref.jpg"\r\nContent-Type: image/jpeg\r\n\r\n'.encode()
                     + open(ref, 'rb').read() + b'\r\n')
    parts.append(f'--{b}--\r\n'.encode())
    req = urllib.request.Request(URL, data=b''.join(parts), method='POST',
                                 headers={'Authorization': f'Bearer {TOKEN}', 'Content-Type': f'multipart/form-data; boundary={b}'})
    try:
        with urllib.request.urlopen(req, timeout=120) as r: d = json.load(r)
    except urllib.error.HTTPError as e:
        try: d = json.load(e)
        except Exception: d = {'success': False, 'errors': [{'message': f'HTTP {e.code}'}]}
    except Exception as e:
        d = {'success': False, 'errors': [{'message': str(e)[:200]}]}
    img = (d.get('result') or {}).get('image')
    if d.get('success') and img: return base64.b64decode(img), None
    return None, '; '.join(str(x.get('message', x)) for x in d.get('errors') or [d])[:300]

def job(out, prompts, ref=None):
    """Tries each prompt in turn (the later ones are rewordings for the content filter)."""
    if os.path.exists(out): return 'existe'
    for i, p in enumerate(prompts):
        if stop.is_set(): return 'cota esgotada'
        if not reserve(cost(ref)):
            log(f'ORÇAMENTO {os.path.basename(out)}'); return 'orçamento'
        raw, err = call(p, ref)
        if raw:
            open(out, 'wb').write(raw); log(f'ok {os.path.basename(out)} (tentativa {i + 1})'); return 'ok'
        log(f'falhou {os.path.basename(out)} (tentativa {i + 1}): {err}')
        if 'daily free allocation' in (err or ''):
            stop.set(); return 'cota esgotada'
        if 'flagged' not in (err or '') and i >= 1: break
        time.sleep(1)
    return 'falhou'

STYLE = ('Crisp large square pixels on a coarse grid, limited 24-color palette with hue-shifted shading, dark 1-pixel outlines, '
         'clean pixel clusters, no blur, no text, no ground, no cast shadow. Plain flat solid {bg} background.')

def sprite_prompts(p, side):
    """A hero looks right, at the enemy; an enemy looks left, at the hero."""
    head = (f'Pixel-art battle sprite from a 16-bit fantasy RPG: one single figure, full body, seen from the side and facing {side}, '
            'centered, the whole figure inside the picture with a margin around it. An original character: ')
    sfx = '. ' + STYLE.format(bg=p['fundo'])
    return [head + p['desc'] + sfx,
            head + p['desc'] + ', stylized cartoon game character, wholesome' + sfx,
            head + p.get('alt', p['desc']) + ', cute stylized video game monster' + sfx]

def item_prompts(p):
    head = 'Pixel-art inventory icon from a 16-bit fantasy RPG: one single object, centered, with a margin around it: '
    sfx = '. ' + STYLE.format(bg=p['fundo'])
    return [head + p['desc'] + sfx, head + p['desc'] + ', simple stylized game item' + sfx]

def edit_prompts(p):
    base = ('Edit this pixel-art sprite: keep the exact same character, face, pose, size, position, pixel style, palette and flat '
            f"background. Change ONLY {p['muda']}.")
    return [base, base + ' Keep it wholesome and stylized.']

def main():
    os.makedirs(RAW, exist_ok=True)
    log(f'--- início, gasto estimado do dia: {ledger()["gasto"]}, teto {CAP}')
    want = lambda p: not ONLY or p['id'] in ONLY
    path = lambda i: os.path.join(RAW, f'{i}.jpg')
    first = [(path(p['id']), sprite_prompts(p, 'right')) for p in cat['herois'] if 'de' not in p and want(p)]
    first += [(path(p['id']), sprite_prompts(p, 'left')) for p in cat['inimigos'] if want(p)]
    first += [(path(p['id']), item_prompts(p)) for p in cat['itens'] + cat['dados'] if want(p)]
    with ThreadPoolExecutor(3) as ex:
        res = list(ex.map(lambda a: job(*a), first))
    # The edits need their base picture, so they come second.
    second = [(path(p['id']), edit_prompts(p), path(p['de'])) for p in cat['herois'] if 'de' in p and want(p) and os.path.exists(path(p['de']))]
    with ThreadPoolExecutor(3) as ex:
        res += list(ex.map(lambda a: job(*a), second))
    summary = {s: res.count(s) for s in set(res)}
    log(f'--- fim {summary}, gasto estimado do dia: {ledger()["gasto"]}')
    print('RESUMO', summary, 'gasto estimado do dia:', ledger()['gasto'])

if __name__ == '__main__':
    main()
