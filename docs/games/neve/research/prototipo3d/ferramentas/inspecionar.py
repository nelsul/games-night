"""Examines the 3D characters and says what is wrong with them, with photographs. Nothing to open: it runs by itself.

It serves pagina/ on this computer, opens inspecao.html in Chromes of its own (no window, an empty profile), one for each
thing to examine and all at once, waits for the reports, prints them, and ends with 1 when some error was found.
Photographs and numbers go to relatorio/<name>/.
Run: python3 inspecionar.py [name ...] [so=movement,movement]     names: tunica cavaleiro lobo (all of them when none is given)
"""
import functools, http.server, json, os, re, shutil, subprocess, sys, tempfile, threading, time
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); OUT = os.path.join(ROOT, 'relatorio')
CHROME = '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
WHO = {'tunica': 'roupa=tunica&cabelo=curto&cor=palha', 'cavaleiro': 'roupa=cavaleiro&cabelo=rabo&cor=castanho', 'lobo': 'quem=lobo'}
names = [a for a in sys.argv[1:] if a in WHO] or list(WHO); more = [a for a in sys.argv[1:] if '=' in a]; wrong = [a for a in sys.argv[1:] if a not in WHO and '=' not in a]
if wrong: sys.exit('não conheço: ' + ', '.join(wrong))
done = {n: threading.Event() for n in names}; failed = {}


class Server(http.server.SimpleHTTPRequestHandler):
    def do_POST(self):
        who, name = self.path.split('/')[-2:]; body = self.rfile.read(int(self.headers.get('Content-Length') or 0)); self.send_response(204); self.end_headers()
        if who not in done: return
        if name == 'erro.txt': failed[who] = body.decode('utf-8', 'replace'); done[who].set()
        elif name == '_fim': done[who].set()
        else: open(os.path.join(OUT, who, os.path.basename(name)), 'wb').write(body)

    def end_headers(self): self.send_header('Cache-Control', 'no-store'); super().end_headers()
    def log_message(self, *a): pass


# A comment put in the middle of a long line turns off everything after it, and nothing complains. It happened three times.
swallowed = [f'{os.path.basename(p)}:{i}' for d, e, c in (('pagina', '.js', r'(?<![:"\'`/])//\s'), ('ferramentas', '.py', r'\s#\s')) for p in sorted(os.path.join(ROOT, d, x) for x in os.listdir(os.path.join(ROOT, d)) if x.endswith(e)) for i, l in enumerate(open(p, encoding='utf-8'), 1) if l.strip()[:1] not in '/#*' and (m := re.search(c, l)) and re.search(r';\s*([\w.\[\]]+\s*[+*-]?=[^=]|(if|for|const|let|return)\b|[\w.]+\()', l[m.end():])]
if swallowed: print('comentário que pode ter engolido código:', ', '.join(swallowed))
for n in names: shutil.rmtree(os.path.join(OUT, n), ignore_errors=True); os.makedirs(os.path.join(OUT, n))
http.server.ThreadingHTTPServer.request_queue_size = 128      # three browsers ask for everything at once
start = time.time(); srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(Server, directory=os.path.join(ROOT, 'pagina'))); threading.Thread(target=srv.serve_forever, daemon=True).start()


def run(n):
    prof = tempfile.mkdtemp()
    url = f'http://127.0.0.1:{srv.server_port}/inspecao.html?pasta={n}&' + '&'.join([WHO[n]] + more)
    p = subprocess.Popen([CHROME, '--headless=new', f'--user-data-dir={prof}', '--no-first-run', '--disable-extensions', '--window-size=800,600', url], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    if not done[n].wait(170): failed[n] = 'não terminou em 170 s'
    p.terminate(); p.wait(10); time.sleep(.3)
    shutil.rmtree(prof, ignore_errors=True)


ts = [threading.Thread(target=run, args=(n,)) for n in names]; [t.start() for t in ts]; [t.join() for t in ts]; total = 0
for n in names:
    if n in failed: print(f'\n=== {n}: O inspetor parou: {failed[n]}'); total += 1; continue
    r = json.load(open(os.path.join(OUT, n, 'relatorio.json'))); errors = 0; print(f"\n=== {n}: {r['triangulos']:.0f} triângulos, {r['vertices']} vértices, {len(r['medidas'])} medidas")
    for group in ('modelo', 'pose', 'animação'):
        for k, m in r['medidas'].items():
            if m['grupo'] != group: continue
            w = m['pior']; mark = 'ok    ' if m['passou'] else ('ERRO  ' if m['peso'] == 'erro' else 'aviso '); errors += mark == 'ERRO  '
            print(f"  {mark} {m['o_que']}: {w['valor']}{m['unidade']} (limite {'mínimo ' if m['menor_e_pior'] else ''}{m['limite']}{m['unidade']})" + ('' if m['passou'] else ' · ' + ', '.join(f"{a} {b['valor']}{m['unidade']} em {b['t']}s ({b['quadros']} quadros)" for a, b in m['falhas'].items())))
    print(f"  {errors} erros · tempos {json.dumps(r['tempos'], ensure_ascii=False)[:400]}"); total += errors
print(f'\n{total} erros no total, em {time.time() - start:.0f} s. Fotos em relatorio/<nome>/.'); sys.exit(1 if total else 0)
