"""Generates the campaign's pixel-art sources with Cloudflare Workers AI (FLUX.2 klein 4B), inside a hard neuron budget.

Reads catalogo.json; writes raw/<kind>/<id>[_<estado>].jpg; skips files that already exist, so it can be run again.
Credentials come from games-night/.env (CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_AI_TOKEN) and are never printed.
The budget ledger (raw/ledger.json) counts an estimate per call, failed ones included, and stops before the cap.

Run: python3 -I gerar.py [cap]      (cap defaults to 9000 neurons per UTC day)
"""
import base64, datetime, json, math, os, sys, threading, time, urllib.request, uuid
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RAW = os.path.join(ROOT, 'raw')
ENV = '/Users/nelsul/dev/games-night/.env'
MODEL = '@cf/black-forest-labs/flux-2-klein-4b'
CAP = float(sys.argv[1]) if len(sys.argv) > 1 else 9500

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

# The price table gives ~26 neurons per 512 tile, but the real daily cut-off came at ~1.6x our estimate on
# 2026-12-06 and at ~2.2x on 2026-12-11, a day of mostly expression edits (the reference image costs more than
# listed), so every estimate is scaled up to stay under the free 10,000.
FACTOR = 2.2
def cost(w, h, ref):
    c = math.ceil(w / 512) * math.ceil(h / 512) * 26.05
    if ref: c += 5.37  # every reference here is 512x512
    return c * FACTOR

stop = threading.Event()   # set when Cloudflare says the daily allocation is used up

def reserve(c):
    with lock:
        d = ledger()
        if d['gasto'] + c > CAP: return False
        d['gasto'] = round(d['gasto'] + c, 2)
        json.dump(d, open(LEDGER, 'w'))
        return True

def call(prompt, w, h, ref=None):
    b = uuid.uuid4().hex
    parts = []
    for k, v in (('prompt', prompt), ('width', str(w)), ('height', str(h))):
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

def job(out, prompts, w, h, ref=None):
    """Tries each prompt in turn (the later ones are rewordings for the content filter)."""
    if os.path.exists(out): return 'existe'
    for i, p in enumerate(prompts):
        if stop.is_set(): return 'cota esgotada'
        c = cost(w, h, ref)
        if not reserve(c):
            log(f'ORÇAMENTO {os.path.basename(out)}'); return 'orçamento'
        raw, err = call(p, w, h, ref)
        if raw:
            open(out, 'wb').write(raw); log(f'ok {os.path.basename(out)} (tentativa {i + 1})'); return 'ok'
        log(f'falhou {os.path.basename(out)} (tentativa {i + 1}): {err}')
        if 'daily free allocation' in (err or ''):
            stop.set()
            with lock:
                d = ledger(); d['gasto'] = max(d['gasto'], 10000.0); json.dump(d, open(LEDGER, 'w'))
            return 'cota esgotada'
        if 'flagged' not in (err or '') and i >= 1: break
        time.sleep(1)
    return 'falhou'

PFX = 'Pixel-art character portrait (dialogue mugshot) from a 32-bit handheld tactical fantasy RPG: head and shoulders, three-quarter view facing left, centered. An original character: '
def portrait_prompts(p):
    bg = 'light-gray' if 'green' in p['desc'] else 'green'
    sfx = f'. Crisp large square pixels on a coarse grid, limited 24-color palette with hue-shifted shading, dark 1-pixel outlines, clean pixel clusters, no blur. Plain flat solid {bg} background.'
    alt = p.get('alt', p['desc'])
    return [PFX + p['desc'] + sfx,
            PFX + alt + ', fully clothed, wholesome, stylized anime proportions' + sfx,
            PFX + alt + ', stylized cartoon game character' + sfx.replace(bg, 'light-gray')]

def edit_prompts(expr, manter=''):
    """manter: a sentence naming details the edit tends to lose (an eye patch, eye color), from the catalog."""
    base = 'Edit this pixel-art portrait: keep the exact same character, face, hair, clothes, pixel style, palette, pose, framing and flat background. Change ONLY the facial expression to '
    tail = f' {manter}' if manter else ''
    return [base + expr + '.' + tail, base + expr + '. Keep it wholesome and stylized.' + tail]

def expression(p, e):
    """A portrait's own wording for a state (estados_desc) wins over the shared one, e.g. a beast's calm face."""
    return edit_prompts(p.get('estados_desc', {}).get(e) or cat['estados'][e], p.get('manter', ''))

def scene_prompts(desc, kind):
    head = 'Pixel-art cutscene illustration' if kind == 'cenas' else 'Pixel-art background'
    sfx = ' from a 32-bit handheld tactical fantasy RPG. Crisp large square pixels on a coarse grid, limited 32-color palette with hue-shifted shading, clean pixel clusters, no blur.'
    tail = ' No text.' if kind == 'cenas' else ' No characters, no text.'
    return [f'{head}: {desc}.{sfx}{tail}', f'{head}: {desc}, stylized and wholesome.{sfx}{tail}']

def main():
    for k in ('retratos', 'cenarios', 'cenas'): os.makedirs(os.path.join(RAW, k), exist_ok=True)
    log(f'--- início, gasto estimado do dia: {ledger()["gasto"]}, teto {CAP}')
    first = []
    for p in cat['retratos']:
        first.append((os.path.join(RAW, 'retratos', f"{p['id']}.jpg"), portrait_prompts(p), 512, 512))
    for kind in ('cenarios', 'cenas'):
        for s in cat[kind]:
            first.append((os.path.join(RAW, kind, f"{s['id']}.jpg"), scene_prompts(s['desc'], kind), 768, 512))
    with ThreadPoolExecutor(3) as ex:
        r1 = list(ex.map(lambda a: job(*a), first))
    second = []
    for p in cat['retratos']:
        base = os.path.join(RAW, 'retratos', f"{p['id']}.jpg")
        if not os.path.exists(base): continue
        for e in p['estados']:
            second.append((os.path.join(RAW, 'retratos', f"{p['id']}_{e}.jpg"), expression(p, e), 512, 512, base))
    with ThreadPoolExecutor(3) as ex:
        r2 = list(ex.map(lambda a: job(*a), second))
    allr = r1 + r2
    summary = {s: allr.count(s) for s in set(allr)}
    log(f'--- fim {summary}, gasto estimado do dia: {ledger()["gasto"]}')
    print('RESUMO', summary, 'gasto estimado do dia:', ledger()['gasto'])

if __name__ == '__main__':
    main()
