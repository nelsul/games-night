"""Asks Cloudflare Workers AI (FLUX.2 klein 4B) for the painted pictures of Antes da Neve, inside a neuron budget.

Reads catalogo.json and goes through its waves ("ondas") in order, the most important pictures first, so a day that
runs out of quota still leaves the game better than it was. Writes raw/<group>/<id>.jpg and skips what is already
there, so it can be run again and again.

Credentials come from the repo's .env (CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_AI_TOKEN) and are never printed.
The ledger (raw/ledger.json) counts an estimate per call, failed ones included, and stops before the cap. The free
allocation is 10,000 neurons per UTC day for the whole account, which other tools and the hub's game master share.

Run: python3 -I gerar.py [--lista] [--onda 1,2] [--refazer] [cap] [group/id ...]
    --lista     what would be asked and what it would cost, without asking (needs no credentials)
    --onda      only these waves (numbers from 1)
    --refazer   with ids: moves their current pictures to raw/recusadas/ and asks again
    cap         the most neurons to spend today, by the ledger's estimate (default 5000)
"""
import base64, datetime, json, math, os, sys, threading, time, urllib.error, urllib.request, uuid
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RAW = os.path.join(ROOT, 'raw')
ENV = os.path.join(ROOT, '..', '..', '..', '..', '.env')
MODEL = '@cf/black-forest-labs/flux-2-klein-4b'
TILE = 26.05   # neurons per 512x512 tile of output, from the price table
FACTOR = 2.2   # real use came out at 1.6 to 2.2 times the table on this account: plan for the worst

args = sys.argv[1:]
LIST = '--lista' in args
REDO = '--refazer' in args
WAVES = set()
if '--onda' in args:
    i = args.index('--onda')
    WAVES = {int(n) for n in args[i + 1].split(',')}
    del args[i:i + 2]
args = [a for a in args if not a.startswith('--')]
CAP = float(args.pop(0)) if args and args[0].replace('.', '').isdigit() else 5000
ONLY = set(args)

with open(os.path.join(ROOT, 'catalogo.json'), encoding='utf-8') as f:
    cat = json.load(f)
STYLE = cat['estilo']
lock = threading.Lock()
stop = threading.Event()  # set when the service says the day's allocation is used up, or nothing is working
failed_in_a_row = 0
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


def cost(w, h):
    """What a call is counted as: the price table's tiles, times the margin."""
    return math.ceil(w / 512) * math.ceil(h / 512) * TILE * FACTOR


def reserve(w, h):
    """Counts a call before making it."""
    c = cost(w, h)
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
            d = {}
        d.setdefault('errors', []).append({'message': f'HTTP {e.code}'})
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
        size = (768, 1024) if p.get('alto') else (1024, 1024) if p.get('quadrado') else (1024, 576)
        yield f"cena/{p['id']}", [p['desc'] + f'. {STYLE}. Wide open sky, small details, a lot of calm empty space, no letters.'] * 2, size


def waves():
    """The pictures in the order to ask for them: [(wave number, wave name, [picture, ...]), ...]."""
    by_key = {p[0]: p for p in pictures()}
    out, seen = [], set()
    for n, w in enumerate(cat['ondas'], 1):
        for key in w['imagens']:
            if key not in by_key or key in seen:
                sys.exit(f'catalogo.json: "{key}" in wave {n} is unknown or listed twice')
            seen.add(key)
        out.append((n, w['nome'], [by_key[k] for k in w['imagens']]))
    if seen != set(by_key):
        sys.exit('catalogo.json: no wave lists ' + ', '.join(sorted(set(by_key) - seen)))
    return out


def path(key):
    return os.path.join(RAW, *key.split('/')) + '.jpg'


def job(key, prompts, size, url, token):
    global failed_in_a_row
    out = path(key)
    if os.path.exists(out):
        return 'já existe'
    os.makedirs(os.path.dirname(out), exist_ok=True)
    for p in prompts:
        if stop.is_set():
            return 'não pedida'
        if not reserve(*size):
            return 'fora do orçamento de hoje'
        img, err = call(url, token, p, *size)
        if img:
            with open(out, 'wb') as f:
                f.write(img)
            failed_in_a_row = 0
            print('ok     ', key, flush=True)
            return 'ok'
        print('falhou ', key, '-', err, flush=True)
        low = err.lower()
        if any(s in low for s in ('daily free allocation', 'allocation', 'quota', 'http 429')):
            stop.set()
            print('A cota do dia acabou: volta às 00:00 UTC.', flush=True)
            return 'cota esgotada'
        if any(s in low for s in ('http 401', 'http 403', 'authentication')):
            stop.set()
            print('A conta recusou o pedido: confira CLOUDFLARE_ACCOUNT_ID e CLOUDFLARE_AI_TOKEN no .env.', flush=True)
            return 'falhou'
        time.sleep(1)
    with lock:
        failed_in_a_row += 1
        if failed_in_a_row >= 4:
            stop.set()
            print('Quatro imagens seguidas falharam: parando para não gastar à toa.', flush=True)
    return 'falhou'


def main():
    chosen = [(n, name, [p for p in ps if not ONLY or p[0] in ONLY]) for n, name, ps in waves() if not WAVES or n in WAVES]
    chosen = [w for w in chosen if w[2]]
    if ONLY - {p[0] for _, _, ps in chosen for p in ps}:
        sys.exit('unknown: ' + ', '.join(sorted(ONLY - {p[0] for _, _, ps in chosen for p in ps})))
    if LIST:
        total = 0
        for n, name, ps in chosen:
            missing = [p for p in ps if not os.path.exists(path(p[0]))]
            est = sum(cost(*p[2]) for p in missing)
            total += est
            print(f'\n== Onda {n}: {name} ==\n   {len(ps) - len(missing)} de {len(ps)} prontas; faltam ~{est:.0f} neurônios (estimativa com margem)')
            for key, prompts, size in ps:
                print(f"\n[{'pronta' if os.path.exists(path(key)) else 'falta '}] {key}  {size[0]}x{size[1]}\n  {prompts[0]}")
        print(f"\nFalta ao todo: ~{total:.0f} neurônios. Hoje o livro marca {spent()['gasto']:.0f} gastos; o teto pedido é {CAP:.0f}.")
        return
    os.makedirs(RAW, exist_ok=True)
    if REDO:
        if not ONLY:
            sys.exit('--refazer needs the pictures to redo: python3 -I gerar.py --refazer heroi/bento')
        for key in sorted(ONLY):
            if os.path.exists(path(key)):
                old = os.path.join(RAW, 'recusadas', key.replace('/', '-') + time.strftime('-%Y%m%d-%H%M%S.jpg'))
                os.makedirs(os.path.dirname(old), exist_ok=True)
                os.rename(path(key), old)
    url, token = keys()
    want = [p for _, _, ps in chosen for p in ps]
    with ThreadPoolExecutor(3) as ex:
        res = list(ex.map(lambda p: job(*p, url, token), want))
    print()
    named = False  # the names of what is missing, only for the first wave that isn't whole
    for n, name, ps in chosen:
        missing = [p[0] for p in ps if not os.path.exists(path(p[0]))]
        print(f"Onda {n} ({name}): {len(ps) - len(missing)} de {len(ps)}" + (f"; faltam {', '.join(missing)}" if missing and not named else ''))
        named = named or bool(missing)
    print({s: res.count(s) for s in sorted(set(res))}, '| gasto estimado de hoje:', spent()['gasto'], 'de', CAP)


if __name__ == '__main__':
    main()
