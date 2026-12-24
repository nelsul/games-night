"""Takes the figures from the workshop to the game: poses worked out once, light meshes, small pictures.

Run: python3 modelos.py <workshop> [all | armas | pessoas | criaturas | id ...] [lado=1024] [so=assar|comprimir|imagens] [tmp=folder]
  <workshop>  the folder with pagina/ (bonecos.js, criaturas.js, armas.js, pecas/)
It writes web/static/games/neve/modelos/ and web/src/lib/games/neve/figuras/{modelos,armas}.json. Needs Chrome, node and a
Python with Pillow. The workshop is only read. What it bakes first stays in a temporary folder that it says.
"""
import http.server, json, os, re, shutil, subprocess, sys, tempfile, threading, time
from concurrent.futures import ThreadPoolExecutor

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.abspath(os.path.join(HERE, *['..'] * 6))
WEB = os.path.join(REPO, 'web')
OUT = os.path.join(WEB, 'static', 'games', 'neve', 'modelos')
SRC = os.path.join(WEB, 'src', 'lib', 'games', 'neve', 'figuras')
CHROME = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
args = [a for a in sys.argv[1:] if '=' not in a]
opts = dict(a.split('=', 1) for a in sys.argv[1:] if '=' in a)
SHOP = os.path.abspath(args[0])
TMP = opts.get('tmp') or os.path.join(tempfile.gettempdir(), 'neve-modelos')
RAW = os.path.join(TMP, 'cru')
SIDE = int(opts.get('lado', 1024))
for d in (RAW, OUT, SRC, os.path.join(OUT, 'armas')):
    os.makedirs(d, exist_ok=True)


class Server(http.server.SimpleHTTPRequestHandler):
    """The workshop's pagina/, with this folder's page in it, and three's own exporter."""

    def translate_path(self, path):
        path = path.split('?')[0]
        if path in ('/pagina/_assar.html', '/_assar.js'):
            return os.path.join(HERE, path.rsplit('_', 1)[1])
        if path.startswith('/three/'):
            return os.path.join(WEB, 'node_modules', path[1:])
        return os.path.join(SHOP, path[1:])

    def do_POST(self):
        name = os.path.basename(self.path)
        body = self.rfile.read(int(self.headers.get('Content-Length') or 0))
        self.send_response(204)
        self.end_headers()
        job = self.server.job
        if name == 'erro.txt':
            job['wrong'] = body.decode('utf-8', 'replace')
            job['done'].set()
        elif name == '_fim':
            job['done'].set()
        else:
            open(os.path.join(RAW, name), 'wb').write(body)
            job['got'].append(name)

    def end_headers(self):
        self.send_header('Cache-Control', 'no-store')
        super().end_headers()

    def log_message(self, *a):
        pass


def bake(what):
    """Opens the page for one lot; again, when the browser gives up."""
    for go in range(3):
        srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), Server)
        srv.job = job = {'done': threading.Event(), 'wrong': '', 'got': []}
        threading.Thread(target=srv.serve_forever, daemon=True).start()
        prof = tempfile.mkdtemp()
        p = subprocess.Popen([CHROME, '--headless=new', f'--user-data-dir={prof}', '--no-first-run', '--disable-extensions', f'http://127.0.0.1:{srv.server_port}/pagina/_assar.html?faz={what}'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        ok = job['done'].wait(400)
        p.terminate()
        p.wait(10)
        srv.shutdown()
        time.sleep(.2)
        shutil.rmtree(prof, ignore_errors=True)
        if ok and not job['wrong']:
            print('baked', what[:70], len(job['got']), 'files', flush=True)
            return True
        print('AGAIN' if go < 2 else 'FAILED', what[:70], job['wrong'][:400] or 'no end', flush=True)


def everybody():
    """The outfits, from elenco.js, and the creatures of criaturas.js."""
    text = open(os.path.join(SHOP, 'pagina', 'elenco.js'), encoding='utf-8').read()
    people, who = {}, ''
    for line in text.splitlines():
        if m := re.match(r'\t(\w+): \{$', line):
            who = m[1]
        elif m := re.match(r"\t\t(\w+): \{ nome: '([^']+)', arquivo: '([^']+)', tipo: '(\w+)'", line):
            people[m[3]] = (who, m[1], m[2], m[4])
    path = os.path.join(SHOP, 'pagina', 'criaturas.js')
    text = open(path, encoding='utf-8').read() if os.path.exists(path) else ''
    beasts = re.findall(r'^\t(\w+): \{', text.partition('export const CRIATURAS = {')[2].partition('\n};')[0], re.M)
    return people, beasts


people, beasts = everybody()
want = args[1:] or ['all']


def some(kind, ids):
    return ids if 'all' in want or kind in want else [i for i in ids if i in want]


folk, zoo = some('pessoas', list(people)), some('criaturas', beasts)
guns = 'all' in want or 'armas' in want
only = opts.get('so', '')
start = time.time()
if only in ('', 'assar'):
    # Several in one page: opening the browser is the slow part.
    lots = ['armas'] if guns else []
    for kind, ids in (('pessoas', [f'{people[i][0]}/{people[i][1]}' for i in folk]), ('criaturas', zoo)):
        lots += [f'{kind}:' + ','.join(ids[i:i + 5]) for i in range(0, len(ids), 5)]
    with ThreadPoolExecutor(4) as ex:
        if not all(ex.map(bake, lots)):
            sys.exit('some were not baked: nothing else was done')
if only in ('', 'comprimir'):
    libs, small = os.path.join(TMP, 'node'), os.path.join(TMP, 'leve')
    os.makedirs(libs, exist_ok=True)
    os.makedirs(small, exist_ok=True)
    if not os.path.isdir(os.path.join(libs, 'node_modules', 'meshoptimizer')):
        subprocess.run(['npm', 'install', '--silent', '--prefix', libs, '@gltf-transform/core@4', '@gltf-transform/extensions@4', '@gltf-transform/functions@4', 'meshoptimizer'], check=True)
    mine = set(folk + zoo)
    files = [f for f in sorted(os.listdir(RAW)) if f.endswith('.glb') and (guns and f.startswith('armas-') or f[:-4].removeprefix('gelo-') in mine)]

    def squeeze(fs):
        if fs:
            subprocess.run(['node', os.path.join(HERE, 'comprimir.mjs'), libs, small, *[os.path.join(RAW, f) for f in fs]], check=True, stdout=subprocess.DEVNULL)
    with ThreadPoolExecutor(4) as ex:
        list(ex.map(squeeze, [files[i::4] for i in range(4)]))
    for f in files:
        shutil.copy(os.path.join(small, f), os.path.join(OUT, os.path.join('armas', f[6:]) if f.startswith('armas-') else f))
if only in ('', 'imagens'):
    from PIL import Image

    def picture(i):
        there = os.path.join(SHOP, 'pagina', 'pecas')
        Image.open(os.path.join(there, i + '.webp')).convert('RGB').resize((SIDE, SIDE), Image.LANCZOS).save(os.path.join(OUT, i + '.webp'), quality=int(opts.get('q', 84)), method=6)
        face = os.path.join(there, f'rosto-{i}.webp')
        if os.path.exists(face):
            Image.open(face).convert('RGBA').resize((1024, 256), Image.LANCZOS).save(os.path.join(OUT, f'rosto-{i}.webp'), quality=82, method=6)
    with ThreadPoolExecutor(6) as ex:
        list(ex.map(picture, [i for i in folk + zoo if os.path.exists(os.path.join(SHOP, 'pagina', 'pecas', i + '.webp'))]))
    if guns:
        for f in os.listdir(RAW):
            if f.startswith('pincel-'):
                Image.open(os.path.join(RAW, f)).convert('RGB').resize((256, 256), Image.LANCZOS).save(os.path.join(OUT, 'armas', f[:-4] + '.webp'), quality=80, method=6)

# What the game has to know about each one, without opening it.
# Whoever wasn't baked this time stays as the list has them.
there = os.path.join(SRC, 'modelos.json')
before = json.load(open(there, encoding='utf-8')) if os.path.exists(there) else {}
about, signs = {}, before.get('sinais', [])
for i in [*people, *beasts]:
    f = os.path.join(RAW, i + '.json')
    if not os.path.exists(os.path.join(OUT, i + '.glb')):
        continue
    if not os.path.exists(f):
        if i in before.get('modelos', {}):
            about[i] = before['modelos'][i]
        continue
    d = json.load(open(f))
    if i in people:
        signs = d.pop('sinais')
        d['rosto'] = os.path.exists(os.path.join(OUT, f'rosto-{i}.webp'))
    d['liso'] = not os.path.exists(os.path.join(OUT, i + '.webp'))  # all in its corners' colors
    about[i] = {k: v for k, v in d.items() if v not in (None, False)}
KINDS = ['partida', 'leve', 'media', 'pesada', 'reliquia']
looks = {}
for i, (who, outfit, name, kind) in people.items():
    looks.setdefault(who, []).append((KINDS.index(kind), i, name))


def write(name, data):
    # A line for each: long enough to compare, short enough to read.
    rows = []
    for k, v in data.items():
        if isinstance(v, dict):
            rows.append(f'\t{json.dumps(k)}: {{\n' + ',\n'.join(f'\t\t{json.dumps(a)}: {json.dumps(b, ensure_ascii=False)}' for a, b in v.items()) + '\n\t}')
        else:
            rows.append(f'\t{json.dumps(k)}: {json.dumps(v, ensure_ascii=False)}')
    open(os.path.join(SRC, name), 'w', encoding='utf-8').write('{\n' + ',\n'.join(rows) + '\n}\n')


write('modelos.json', {'sinais': signs, 'trajes': {w: [[i, n] for _, i, n in sorted(l)] for w, l in looks.items()}, 'modelos': about})
if guns and os.path.exists(os.path.join(RAW, 'armas.json')):
    write('armas.json', json.load(open(os.path.join(RAW, 'armas.json'))))


def weight(ok):
    return sum(os.path.getsize(os.path.join(r, f)) for r, _, l in os.walk(OUT) for f in l if ok(f)) / 1e6


print(f'{time.time() - start:.0f} s, {len(about)} figures, {weight(lambda f: True):.1f} MB in all ({weight(lambda f: f.endswith(".glb")):.1f} of shapes); kept in', TMP)
