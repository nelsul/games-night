"""Asks Cloudflare Workers AI (FLUX.2 klein 4B) for the painted pictures of Antes da Neve, inside a neuron budget.

Reads catalogo.json; writes raw/<group>/<id>.jpg; skips files that already exist, so it can be run again.
Credentials come from the repo's .env (CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_AI_TOKEN) and are never printed.
The ledger (raw/ledger.json) counts an estimate per call, failed ones included, and stops before the cap. The free
allocation is 10,000 neurons per UTC day for the whole account, which other tools and the hub's game master share.

Run: python3 -I gerar.py [--lista] [cap] [group/id ...]     (cap defaults to 5000; with ids, only those pictures)
"""
import base64, datetime, json, math, os, sys, threading, time, urllib.error, urllib.request, uuid
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RAW = os.path.join(ROOT, 'raw')
ENV = os.path.join(ROOT, '..', '..', '..', '..', '.env')
MODEL = '@cf/black-forest-labs/flux-2-klein-4b'
args = sys.argv[1:]
LIST = '--lista' in args
args = [a for a in args if a != '--lista']
CAP = float(args.pop(0)) if args and args[0].replace('.', '').isdigit() else 5000
ONLY = set(args)

with open(os.path.join(ROOT, 'catalogo.json'), encoding='utf-8') as f:
    cat = json.load(f)
STYLE = cat['estilo']
lock = threading.Lock()
stop = threading.Event()  # set when the service says the day's allocation is used up
LEDGER = os.path.join(RAW, 'ledger.json')
today = datetime.datetime.now(datetime.timezone.utc).date().isoformat()


def keys():
    env = {}
    with open(ENV, encoding='utf-8') as f:
        for line in f:
            if '=' in line and not line.lstrip().startswith('#'):
                k, v = line.strip().split('=', 1)
                env[k] = v.strip().strip('"').strip("'")
    url = f"https://api.cloudflare.com/client/v4/accounts/{env['CLOUDFLARE_ACCOUNT_ID']}/ai/run/{MODEL}"
    return url, env['CLOUDFLARE_AI_TOKEN']


def spent():
    try:
        with open(LEDGER) as f:
            d = json.load(f)
        if d.get('dia') == today:
            return d
    except (OSError, ValueError):
        pass
    return {'dia': today, 'gasto': 0.0}


def reserve(w, h):
    """Counts a call before making it. About 26 neurons per 512 tile in the price table; real use measured up to 2.2x."""
    c = math.ceil(w / 512) * math.ceil(h / 512) * 26.05 * 2.2
    with lock:
        d = spent()
        if d['gasto'] + c > CAP:
            return False
        d['gasto'] = round(d['gasto'] + c, 2)
        with open(LEDGER, 'w') as f:
            json.dump(d, f)
        return True


def call(url, token, prompt, w, h):
    b = uuid.uuid4().hex
    body = b''.join(f'--{b}\r\nContent-Disposition: form-data; name="{k}"\r\n\r\n{v}\r\n'.encode()
                    for k, v in (('prompt', prompt), ('width', w), ('height', h))) + f'--{b}--\r\n'.encode()
    req = urllib.request.Request(url, data=body, method='POST', headers={
        'Authorization': f'Bearer {token}', 'Content-Type': f'multipart/form-data; boundary={b}'})
    try:
        with urllib.request.urlopen(req, timeout=120) as r:
            d = json.load(r)
    except urllib.error.HTTPError as e:
        try:
            d = json.load(e)
        except ValueError:
            d = {'errors': [{'message': f'HTTP {e.code}'}]}
    except OSError as e:
        d = {'errors': [{'message': str(e)[:200]}]}
    img = (d.get('result') or {}).get('image')
    if img:
        return base64.b64decode(img), None
    return None, '; '.join(str(x.get('message', x)) for x in d.get('errors') or ['no image'])[:300]


def pictures():
    """Every picture to ask for: its key, its words (then a gentler wording, for the content filter) and its size."""
    for p in cat['figuras']:
        size = (768, 1024) if p['tipo'] == 'heroi' or p.get('alto') else (1024, 1024)
        head = 'One single figure, full body, seen from the front and turned slightly to one side, centered, whole inside the picture with a margin around it. An original character: '
        tail = f". {STYLE}. Plain flat solid {p.get('fundo', 'green')} background, no ground, no shadow."
        yield f"{p['tipo']}/{p['id']}", [head + p['desc'] + tail, head + p['desc'] + ', storybook character, gentle and wholesome' + tail], size
    for p in cat['cenas']:
        size = (768, 1024) if p.get('alto') else (1024, 576)
        yield f"cena/{p['id']}", [p['desc'] + f'. {STYLE}. Wide open sky, small details, a lot of calm empty space, no letters.'] * 2, size


def job(key, prompts, size, url, token):
    out = os.path.join(RAW, *key.split('/')) + '.jpg'
    if os.path.exists(out):
        return 'já existe'
    os.makedirs(os.path.dirname(out), exist_ok=True)
    for p in prompts:
        if stop.is_set():
            return 'cota esgotada'
        if not reserve(*size):
            return 'orçamento'
        img, err = call(url, token, p, *size)
        if img:
            with open(out, 'wb') as f:
                f.write(img)
            print('ok', key)
            return 'ok'
        print('falhou', key, err)
        if 'daily free allocation' in err:
            stop.set()
            return 'cota esgotada'
        time.sleep(1)
    return 'falhou'


def main():
    want = [p for p in pictures() if not ONLY or p[0] in ONLY]
    if LIST:
        for key, prompts, size in want:
            print(f'{key}  {size[0]}x{size[1]}\n  {prompts[0]}')
        print(len(want), 'imagens')
        return
    os.makedirs(RAW, exist_ok=True)
    url, token = keys()
    with ThreadPoolExecutor(3) as ex:
        res = list(ex.map(lambda p: job(*p, url, token), want))
    print({s: res.count(s) for s in set(res)}, 'gasto estimado do dia:', spent()['gasto'])


if __name__ == '__main__':
    main()
