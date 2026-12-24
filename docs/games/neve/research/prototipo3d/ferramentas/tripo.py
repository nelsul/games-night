"""Calls the Tripo API for the 3D test, inside a budget. The key comes from the environment (TRIPO3D_API_KEY) and is
never printed. raw/tripo.json keeps every task: what it was asked, what it cost and where its file is.

Run: tripo.sh saldo | envia arquivo.png | faz <nome> <rota> '<json>' | espera <nome> [nome ...]
In the json, "@name" stands for the task called name, and "#file.png" for a picture sent before.
"""
import fcntl, json, mimetypes, os, sys, time, urllib.error, urllib.request, uuid
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); RAW = os.path.join(ROOT, 'raw'); BOOK = os.path.join(RAW, 'tripo.json')
BASE = 'https://openapi.tripo3d.ai/v3'; CAP = 7400  # credits (US$ 0.01 each): 225 for Bento, 610 for the parts and the wolf, and up to 215 (R$ 12.17) for two simple models (../prototipo-poligonos), of which 150 were used, and up to 450 (R$ 25.47) for four armors, a hunter and one second try (375 used); then US$ 36 that Nelson had there, for the whole cast
def price(route, q):
    if 'to-model' in route: return 110 if q['model'][:2] == 'P2' else 65
    return {'/animations/rig': 25, '/animations/rig-check': 0, '/animations/retarget': 10 * len(q.get('animations', [1])), '/mesh/segment': 40}[route]  # an unknown route stops here
key = os.environ.get('TRIPO3D_API_KEY') or sys.exit('TRIPO3D_API_KEY is not in the environment')
book = json.load(open(BOOK)) if os.path.exists(BOOK) else {'arquivos': {}, 'tarefas': {}}
def save(part, name):
    """Writes only what changed, over what the file says now: two of these may be running at once."""
    with open(BOOK + '.trava', 'w') as gate:
        fcntl.flock(gate, fcntl.LOCK_EX); now = json.load(open(BOOK)) if os.path.exists(BOOK) else {'arquivos': {}, 'tarefas': {}}
        now[part][name] = book[part][name]; json.dump(now, open(BOOK + '.novo', 'w'), indent=1); os.replace(BOOK + '.novo', BOOK)


def call(method, path, body=None, headers=None):
    h = {'Authorization': f'Bearer {key}', 'User-Agent': 'curl/8'}; h.update(headers or {})
    if isinstance(body, dict): body = json.dumps(body).encode(); h['Content-Type'] = 'application/json'
    try:
        return json.load(urllib.request.urlopen(urllib.request.Request(BASE + path, data=body, method=method, headers=h), timeout=120))
    except urllib.error.HTTPError as e:
        sys.exit(f'HTTP {e.code} ' + e.read().decode('utf-8', 'replace')[:500].replace(key, '***'))


def fill(x):
    if isinstance(x, dict): return {k: fill(v) for k, v in x.items()}
    if isinstance(x, list): return [fill(v) for v in x]
    if isinstance(x, str) and x[:1] == '@': return book['tarefas'][x[1:]]['id']
    if isinstance(x, str) and x[:1] == '#': return book['arquivos'][x[1:]]
    return x


cmd, args = sys.argv[1], sys.argv[2:]
if cmd == 'le': print(json.dumps(call('GET', args[0]))[:3000])
elif cmd == 'saldo': print({k: v for k, v in call('GET', '/account/balance')['data'].items()})
elif cmd == 'envia':
    for f in args:
        b = uuid.uuid4().hex; n = os.path.basename(f)
        body = f'--{b}\r\nContent-Disposition: form-data; name="file"; filename="{n}"\r\nContent-Type: {mimetypes.guess_type(n)[0]}\r\n\r\n'.encode() + open(f, 'rb').read() + f'\r\n--{b}--\r\n'.encode()
        book['arquivos'][n] = call('POST', '/files', body, {'Content-Type': f'multipart/form-data; boundary={b}'})['data']['file_token']; save('arquivos', n); print('sent', n)
elif cmd == 'faz':
    name, route, body = args; used = sum(t.get('creditos', t.get('previsto', 0)) for t in book['tarefas'].values())
    cost = price(route, json.loads(body))
    if used + cost > CAP: sys.exit(f'over budget: {used} + {cost} of {CAP} credits')
    if name in book['tarefas']: sys.exit(f'{name} exists')
    d = call('POST', route, fill(json.loads(body)))['data']; book['tarefas'][name] = {'id': d['task_id'], 'rota': route, 'pedido': json.loads(body), 'previsto': cost}; save('tarefas', name); print(name, d.get('status'))
elif cmd == 'espera':
    left = set(args); end = time.time() + 540
    while left and time.time() < end:
        for n in sorted(left):
            d = call('GET', '/tasks/' + book['tarefas'][n]['id'])['data']; st = d['status']
            if st in ('queued', 'running'): continue
            left.discard(n); t = book['tarefas'][n]; t['estado'] = st; t['creditos'] = d.get('credits_consumed') or 0
            if st == 'success':
                for k, u in (d.get('output') or {}).items():
                    if isinstance(u, str) and u.startswith('http'):
                        ext = os.path.splitext(u.split('?')[0])[1] or '.bin'; p = os.path.join(RAW, f'{n}{"" if k == "model_url" else "-" + k}{ext}')
                        open(p, 'wb').write(urllib.request.urlopen(urllib.request.Request(u, headers={'User-Agent': 'curl/8'}), timeout=300).read()); t.setdefault('saida', []).append(os.path.basename(p))
                    else: t.setdefault('dados', {})[k] = u
            else: t['erro'] = [d.get('error_code'), d.get('error_message')]
            save('tarefas', n); print(n, st, t['creditos'], 'credits', t.get('saida', ''), t.get('dados', ''), t.get('erro', ''), flush=True)
        if left: time.sleep(3)
    if left: print('still running:', *left)
    print('used', sum(t.get('creditos', 0) for t in book['tarefas'].values()), 'credits of', CAP)
