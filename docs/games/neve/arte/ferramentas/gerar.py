"""Asks an image service for the painted pictures of Antes da Neve, inside a budget.

Two services: Cloudflare Workers AI (FLUX.2 klein 4B), counted in neurons, and the Gemini API (Nano Banana 3),
counted in dollars. catalogo.json says which one paints the game ("servico"); --servico asks the other, which is
how the two are compared. Each service keeps its own pictures (raw/<service>/<group>/<id>.jpg or .png) and its
own ledger, and what is already there is skipped, so this can be run again and again.

The pictures are asked for in the order of the catalogue's waves ("ondas"), the most important first, so a day
that runs out of quota or money still leaves the game better than it was.

Credentials come from the environment or the repo's .env and are never printed: CLOUDFLARE_ACCOUNT_ID and
CLOUDFLARE_AI_TOKEN, or GEMINI_API_KEY. The ledger (raw/<service>/ledger.json) counts an estimate per call, failed ones included, and
stops before the cap. Cloudflare's free allocation is 10,000 neurons per UTC day for the whole account, which
other tools and the hub's game master share. Gemini has no free pictures: every call is paid.

Run: python3 -I gerar.py [--servico cloudflare|gemini] [--lista] [--onda 1,2] [--comparacao] [--refazer]
                         [--teto N] [group/id ...]
    --lista        what would be asked and what it would cost, without asking (needs no credentials)
    --onda         only these waves (numbers from 1)
    --comparacao   only the pictures both services paint to be compared ("comparacao" in the catalogue)
    --refazer      with ids: moves their current pictures to raw/<service>/recusadas/ and asks again
    --teto         the most to spend today by the ledger: neurons (default 5000) or dollars (default 5)
"""
import base64, datetime, json, math, os, subprocess, sys, tempfile, threading, time, urllib.error, urllib.request, uuid
from concurrent.futures import ThreadPoolExecutor

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ENV = os.path.join(ROOT, '..', '..', '..', '..', '.env')
with open(os.path.join(ROOT, 'catalogo.json'), encoding='utf-8') as f:
    cat = json.load(f)

FLUX = '@cf/black-forest-labs/flux-2-klein-4b'
BANANA = 'gemini-nano-banana-3'
# What each service is asked for, by the picture's shape. Cloudflare takes pixels (and charges by 512x512 tile);
# Gemini takes a proportion and a size.
SHAPES = {
    'retrato': ((768, 1024), ('3:4', '2K')),
    'quadrado': ((1024, 1024), ('1:1', '2K')),
    'largo': ((1024, 576), ('16:9', '2K')),
    'cartaz': ((1024, 1024), ('5:4', '2K')),
    'pequeno': ((512, 512), ('1:1', '1K')),
    'folha': ((1024, 576), ('16:9', '4K')),  # several poses of somebody in one picture
}
TILE, TILE_IN = 26.05, 5.37  # neurons per 512x512 tile of output and of a reference picture, from the price table
FACTOR = 2.2                 # real use came out at 1.6 to 2.2 times the table on this account: plan for the worst
DOLLARS = {'1K': 0.0336, '2K': 0.0504, '4K': 0.113}  # per picture, from Gemini's price table (2026-12-22)
DOLLARS_IN = 0.002           # a reference picture: well under a cent
SERVICES = {'cloudflare': 5000.0, 'gemini': 5.0}  # the default cap of a day: neurons, dollars


def option(name, default=None):
    if name in args:
        i = args.index(name)
        value = args[i + 1]
        del args[i:i + 2]
        return value
    return default


args = sys.argv[1:]
SERVICE = option('--servico', cat.get('servico', 'cloudflare'))
if SERVICE not in SERVICES:
    sys.exit('--servico: cloudflare or gemini')
CAP = float(option('--teto', SERVICES[SERVICE]))
WAVES = {int(n) for n in option('--onda', '').split(',') if n}
LIST, REDO, COMPARE = '--lista' in args, '--refazer' in args, '--comparacao' in args
ONLY = {a for a in args if not a.startswith('--')}
GEMINI = SERVICE == 'gemini'
RAW = os.path.join(ROOT, 'raw', SERVICE)
LEDGER = os.path.join(RAW, 'ledger.json')
STYLE, SCENE, OBJECT = cat['estilo'], cat['estilo_cena'], cat['estilo_objeto']
lock = threading.Lock()
stop = threading.Event()  # set when the service says there is no more for today, or nothing is working
failed_in_a_row = 0
today = datetime.datetime.now(datetime.timezone.utc).date().isoformat()


def keys():
    env = {}
    if os.path.exists(ENV):
        with open(ENV, encoding='utf-8') as f:
            for line in f:
                if '=' in line and not line.lstrip().startswith('#'):
                    k, v = line.strip().split('=', 1)
                    env[k] = v.strip().strip('"').strip("'")
    names = ('GEMINI_API_KEY',) if GEMINI else ('CLOUDFLARE_ACCOUNT_ID', 'CLOUDFLARE_AI_TOKEN')
    env.update({n: os.environ[n] for n in names if os.environ.get(n)})
    if not all(env.get(n) for n in names):
        sys.exit('missing in the environment and in .env: ' + ', '.join(n for n in names if not env.get(n)))
    if GEMINI:
        return 'https://generativelanguage.googleapis.com/v1beta/interactions', env['GEMINI_API_KEY']
    return f"https://api.cloudflare.com/client/v4/accounts/{env['CLOUDFLARE_ACCOUNT_ID']}/ai/run/{FLUX}", env['CLOUDFLARE_AI_TOKEN']


def spent():
    try:
        with open(LEDGER) as f:
            d = json.load(f)
        if d.get('dia') == today:
            return d
    except (OSError, ValueError):
        pass
    return {'dia': today, 'gasto': 0.0}


def tiles(shape):
    w, h = SHAPES[shape][0]
    return math.ceil(w / 512) * math.ceil(h / 512)


def cost(p):
    """What a call is counted as: the price table, with a margin where real use has come out above it."""
    if GEMINI:
        return DOLLARS[SHAPES[p['shape']][1][1]] + DOLLARS_IN * len(p['refs'])
    return (tiles(p['shape']) * TILE + len(p['refs']) * TILE_IN) * FACTOR


def money(n):
    return f'US$ {n:.2f}' if GEMINI else f'{n:.0f} neurônios'


def reserve(p):
    """Counts a call before making it."""
    c = cost(p)
    with lock:
        d = spent()
        if d['gasto'] + c > CAP:
            return False
        d['gasto'] = round(d['gasto'] + c, 4)
        with open(LEDGER, 'w') as f:
            json.dump(d, f)
        return True


def post(req):
    try:
        with urllib.request.urlopen(req, timeout=180) as r:
            return json.load(r)
    except urllib.error.HTTPError as e:
        try:
            d = json.load(e)
        except ValueError:
            d = {}
        d = d if isinstance(d, dict) else {}
        d['http'] = f'HTTP {e.code}'
        return d
    except OSError as e:
        return {'http': str(e)[:200]}


def reference(key):
    """A painted picture as FLUX takes it: a JPEG smaller than 512x512 (resized with the Mac's sips)."""
    with tempfile.TemporaryDirectory() as d:
        out = os.path.join(d, 'ref.jpg')
        subprocess.run(['sips', '-Z', '504', '-s', 'format', 'jpeg', find(key), '--out', out], check=True, capture_output=True)
        with open(out, 'rb') as f:
            return f.read()


def flux(url, token, prompt, p):
    w, h = SHAPES[p['shape']][0]
    b = uuid.uuid4().hex
    parts = [f'--{b}\r\nContent-Disposition: form-data; name="{k}"\r\n\r\n{v}\r\n'.encode() for k, v in (('prompt', prompt), ('width', w), ('height', h))]
    for i, ref in enumerate(p['refs']):
        parts.append(f'--{b}\r\nContent-Disposition: form-data; name="input_image_{i}"; filename="ref.jpg"\r\nContent-Type: image/jpeg\r\n\r\n'.encode() + reference(ref) + b'\r\n')
    d = post(urllib.request.Request(url, data=b''.join(parts) + f'--{b}--\r\n'.encode(), method='POST', headers={
        'Authorization': f'Bearer {token}', 'Content-Type': f'multipart/form-data; boundary={b}'}))
    img = (d.get('result') or {}).get('image')
    if img:
        return base64.b64decode(img), None
    return None, '; '.join([str(x.get('message', x)) for x in d.get('errors') or []] + [d.get('http', '')]).strip('; ')[:300] or 'no image'


def banana(url, key, prompt, p):
    ratio, size = SHAPES[p['shape']][1]
    want = {'type': 'image', 'aspect_ratio': ratio, 'image_size': size}
    if p['cut']:
        want.update(background='transparent', mime_type='image/png')  # it paints the figure with nothing behind it
    said = [{'type': 'text', 'text': prompt}]
    for ref in p['refs']:
        with open(find(ref), 'rb') as f:
            said.append({'type': 'image', 'mime_type': 'image/png' if find(ref).endswith('.png') else 'image/jpeg', 'data': base64.b64encode(f.read()).decode()})
    d = post(urllib.request.Request(url, data=json.dumps({'model': BANANA, 'input': said, 'response_format': want}).encode(), method='POST', headers={
        'x-goog-api-key': key, 'Content-Type': 'application/json', 'Api-Revision': '2026-05-20'}))
    words = []
    for step in d.get('steps') or []:
        for part in step.get('content') or []:
            if step.get('type') == 'model_output' and part.get('type') == 'image' and part.get('data'):  # not a draft it thought with
                return base64.b64decode(part['data']), None
            if part.get('type') == 'text':
                words.append(str(part.get('text', ''))[:120])
    err = d.get('error') or {}
    why = [str(err.get('status', '')), str(err.get('message', '')), d.get('http', ''), str(d.get('status', '')), ' '.join(words)]
    return None, '; '.join(w for w in why if w)[:300] or 'no image'


def pictures():
    """Every picture to ask for: its key, its words (then a gentler wording, for the content filter), its shape,
    whether it is cut out of its background, and the pictures already painted that go along as a reference."""
    figures = {f"{p['tipo']}/{p['id']}": p for p in cat['figuras']}

    def behind(p, default='green'):
        if GEMINI:
            return 'Fully transparent background, nothing around it, no ground, no shadow.'
        return f"Plain flat solid {p.get('fundo', default)} background, no ground, no shadow."

    for key, p in figures.items():
        who, refs = p.get('desc'), []
        head = 'One single figure, full body, seen from the front and turned slightly to one side, centered, whole inside the picture with a margin around it. An original character: '
        style = STYLE if p['tipo'] == 'heroi' else cat['estilo_inimigo']
        if p.get('animal'):
            head = 'One single wild animal with the natural body of its kind, standing or moving the way that animal does, wearing no clothes, whole body seen, facing the left side of the picture, centered, whole inside the picture with a margin around it. An original design: '
        elif p['tipo'] == 'inimigo':
            head = head.replace('An original character: ', 'An original design: ').replace('turned slightly to one side', 'turned slightly to the left side of the picture')
        if 'de' in p:  # somebody already painted, in another pose
            refs = [p['de']]
            head = 'One single figure, full body, centered, whole inside the picture with a margin around it. The same person as in the reference picture, with the same face, hair, clothes and way of painting, in a new pose. An original character: '
            who = f"{figures[p['de']]['desc']}. Pose: {p['pose']}"
        tail = f'. {style}. {behind(p)}'
        shape = 'retrato' if not p.get('quadrado') and (p['tipo'] == 'heroi' or p.get('alto')) else 'quadrado'
        yield {'key': key, 'prompts': [head + who + tail, head + who + ', storybook art, gentle and wholesome' + tail], 'shape': shape, 'cut': True, 'refs': refs}
    # Every pose of a fight in one picture: asked for one by one, the face, the clothes and the size change.
    for p in cat['poses']:
        n, last = len(p['poses']), p['tipo'] == 'heroi'
        words = (f"An animation key pose sheet of one single character: the very same {p['que']} as in the reference picture, with the same face, colors, {p['mesmo']} and way of painting, painted {n} times on an invisible grid of two horizontal rows of {n // 2} equal cells. "
                 f"Every drawing has exactly the same scale and proportions, is centered in its own cell and stays well inside it, with wide empty gaps all around, so that nothing touches or overlaps a neighbor; whole bodies, and all the feet of a row stand on the same invisible horizontal line. "
                 f"In every drawing the whole body is turned to the {'right' if last else 'left'} side of the picture, in three-quarter view, facing an opponent who is not in the picture. The drawings, from left to right, first the upper row and then the lower row: "
                 + '; '.join(f'{i}) {d}' for i, (_, d) in enumerate(p['poses'], 1))
                 + f". {STYLE if last else cat['estilo_inimigo']}. {behind(p)} No light effects, no lines of motion, no numbers, no letters, no frames.")
        yield {'key': f"poses/{p['tipo']}/{p['id']}", 'prompts': [words, words + ' Storybook art, gentle and wholesome.'], 'shape': 'folha', 'cut': True, 'refs': [f"{p['tipo']}/{p['id'].split('/')[0]}"]}
    for p in cat['cenas']:
        shape = 'retrato' if p.get('alto') else 'cartaz' if p.get('cartaz') else 'quadrado' if p.get('quadrado') else 'largo'
        room = 'Soft light' if p.get('sem_ceu') else 'Wide open sky'
        if 'muda' in p:  # the same place in winter: painted over its own picture, so nothing in it moves
            words = f"The very same picture as the reference, with the same place, framing, angle, composition and every building and tree in the same position, only now in early winter under snow: {p['muda']}. {SCENE}. Soft pale winter light, calm, the open ground stays open and empty, no falling snow, no letters."
            yield {'key': f"cena/{p['id']}", 'prompts': [words] * 2, 'shape': shape, 'cut': False, 'refs': [p['ref']]}
            continue
        yield {'key': f"cena/{p['id']}", 'prompts': [p['desc'] + f'. {SCENE}. {room}, small details, a lot of calm empty space, no letters.'] * 2, 'shape': shape, 'cut': False, 'refs': [p['ref']] if 'ref' in p else []}
    for p in cat['pecas']:  # a thing that moves over a scene, alone
        words = f"One single object, whole, centered, with a small margin around it: {p['desc']}. Clean smooth digital gouache of a quiet modern Japanese fantasy anime, soft edges, muted colors, gentle dawn light from the left, no text. {behind(p)}"
        yield {'key': f"peca/{p['id']}", 'prompts': [words] * 2, 'shape': 'quadrado', 'cut': True, 'refs': []}
    for p in cat['itens']:
        words = 'One single object, centered, large in the picture with a small margin around it, a simple bold shape that still reads when very small: ' + p['desc'] + f'. {OBJECT}. {behind(p)}'
        yield {'key': f"item/{p['id']}", 'prompts': [words] * 2, 'shape': 'pequeno', 'cut': True, 'refs': []}
    for p in cat['mapa']:
        # One angle for the whole board; what changes with the season, or opens, starts from its own picture.
        angle = 'seen from the front and only a little from above, not isometric, standing upright on level ground'
        head = f'One tiny piece of a hand-painted board-game map, {angle}, centered, alone, large in the picture with a small margin around it, a simple bold shape that still reads when very small: '
        if 'de' in p:
            head = 'The very same thing as in the reference picture, with the same shape, size, position, angle and outline, only changed like this: '
        words = head + p['desc'] + f". {OBJECT}. {behind(p, 'magenta')}"
        yield {'key': f"mapa/{p['id']}", 'prompts': [words] * 2, 'shape': 'pequeno', 'cut': True, 'refs': [p['de']] if 'de' in p else []}


by_key = {p['key']: p for p in pictures()}


def waves():
    """The pictures in the order to ask for them: [(wave number, wave name, [picture, ...]), ...]."""
    out, seen = [], set()
    for n, w in enumerate(cat['ondas'], 1):
        for key in w['imagens']:
            if key not in by_key or key in seen:
                sys.exit(f'catalogo.json: "{key}" in wave {n} is unknown or listed twice')
            seen.add(key)
        out.append((n, w['nome'], [by_key[k] for k in w['imagens']]))
    if seen != set(by_key):
        sys.exit('catalogo.json: no wave lists ' + ', '.join(sorted(set(by_key) - seen)))
    if set(cat['comparacao']) - seen:
        sys.exit('catalogo.json: "comparacao" names unknown pictures: ' + ', '.join(sorted(set(cat['comparacao']) - seen)))
    if COMPARE:
        return [(0, 'A comparação entre os dois serviços', [by_key[k] for k in cat['comparacao']])]
    return out


def find(key):
    """The picture's file in raw/, if it has been painted: .jpg, or .png when it came with a transparent background."""
    for ext in ('.jpg', '.png'):
        path = os.path.join(RAW, *key.split('/')) + ext
        if os.path.exists(path):
            return path
    return None


def job(p, url, token):
    global failed_in_a_row
    key = p['key']
    if find(key):
        return 'já existe'
    if not all(find(r) for r in p['refs']):
        print('espera ', key, '- falta pintar antes:', ', '.join(r for r in p['refs'] if not find(r)), flush=True)
        return 'espera outra imagem'
    for words in p['prompts']:
        if stop.is_set():
            return 'não pedida'
        if not reserve(p):
            return 'fora do orçamento de hoje'
        img, err = (banana if GEMINI else flux)(url, token, words, p)
        if img:
            out = os.path.join(RAW, *key.split('/')) + ('.png' if img[:4] == b'\x89PNG' else '.jpg')
            os.makedirs(os.path.dirname(out), exist_ok=True)
            with open(out, 'wb') as f:
                f.write(img)
            failed_in_a_row = 0
            print('ok     ', key, flush=True)
            return 'ok'
        print('falhou ', key, '-', err, flush=True)
        low = err.lower()
        if any(s in low for s in ('daily free allocation', 'allocation', 'quota', 'http 429', 'resource_exhausted')):
            stop.set()
            print('O serviço disse que por agora acabou: a cota do dia (volta às 00:00 UTC) ou o limite de gasto.', flush=True)
            return 'cota esgotada'
        if any(s in low for s in ('http 401', 'http 403', 'authentication', 'api key', 'permission_denied', 'unauthenticated')):
            stop.set()
            print('A conta recusou o pedido: confira ' + ('GEMINI_API_KEY' if GEMINI else 'CLOUDFLARE_ACCOUNT_ID e CLOUDFLARE_AI_TOKEN') + ' no .env.', flush=True)
            return 'falhou'
        time.sleep(1)
    with lock:
        failed_in_a_row += 1
        if failed_in_a_row >= 4:
            stop.set()
            print('Quatro imagens seguidas falharam: parando para não gastar à toa.', flush=True)
    return 'falhou'


def main():
    chosen = [(n, name, [p for p in ps if not ONLY or p['key'] in ONLY]) for n, name, ps in waves() if not WAVES or n in WAVES]
    chosen = [w for w in chosen if w[2]]
    unknown = ONLY - {p['key'] for _, _, ps in chosen for p in ps}
    if unknown:
        sys.exit('unknown: ' + ', '.join(sorted(unknown)))
    title = lambda n, name: f'Onda {n}: {name}' if n else name
    if LIST:
        total = 0
        print(f'Serviço: {SERVICE}')
        for n, name, ps in chosen:
            missing = [p for p in ps if not find(p['key'])]
            est = sum(cost(p) for p in missing)
            total += est
            print(f'\n== {title(n, name)} ==\n   {len(ps) - len(missing)} de {len(ps)} prontas; faltam ~{money(est)}' + ('' if GEMINI else ' (estimativa com margem)'))
            for p in ps:
                size = ' '.join(SHAPES[p['shape']][1]) if GEMINI else '{}x{}'.format(*SHAPES[p['shape']][0])
                print(f"\n[{'pronta' if find(p['key']) else 'falta '}] {p['key']}  {size}" + (f"  com {', '.join(p['refs'])}" if p['refs'] else '') + f"\n  {p['prompts'][0]}")
        print(f"\nFalta ao todo: ~{money(total)}, se cada imagem sair de primeira. Hoje o livro marca {money(spent()['gasto'])}; o teto pedido é {money(CAP)}.")
        return
    os.makedirs(RAW, exist_ok=True)
    if REDO:
        if not ONLY:
            sys.exit('--refazer needs the pictures to redo: python3 -I gerar.py --refazer heroi/bento')
        for key in sorted(ONLY):
            now = find(key)
            if now:
                old = os.path.join(RAW, 'recusadas', key.replace('/', '-') + time.strftime('-%Y%m%d-%H%M%S') + now[-4:])
                os.makedirs(os.path.dirname(old), exist_ok=True)
                os.rename(now, old)
    url, token = keys()
    want = [p for _, _, ps in chosen for p in ps]
    with ThreadPoolExecutor(6 if GEMINI else 3) as ex:
        res = list(ex.map(lambda p: job(p, url, token), want))
    print()
    named = False  # the names of what is missing, only for the first wave that isn't whole
    for n, name, ps in chosen:
        missing = [p['key'] for p in ps if not find(p['key'])]
        print(f'{title(n, name)}: {len(ps) - len(missing)} de {len(ps)}' + (f"; faltam {', '.join(missing)}" if missing and not named else ''))
        named = named or bool(missing)
    print({s: res.count(s) for s in sorted(set(res))}, f"| {SERVICE}: gasto estimado de hoje {money(spent()['gasto'])} de {money(CAP)}")


if __name__ == '__main__':
    main()
