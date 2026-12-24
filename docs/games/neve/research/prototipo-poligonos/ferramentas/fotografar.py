"""Opens pagina/fotos.html in a Chrome of its own, without a window, and keeps the pictures in relatorio/.

Run: python3 fotografar.py [quem=feiticeira] [elmo=1] [nu=1] [giro=40] [descanso=1] [nome=-x]
Or a sheet of the fight: python3 fotografar.py folha=luta,150,140,20,5,512 nome=x.jpg [janela=1280x800] [jeito=chave] [nitidez=3: a phone's] (scene, first moment, step, how many, columns, width)
Or every weapon by itself: python3 fotografar.py pagina=armas
"""
import functools, http.server, os, shutil, subprocess, sys, tempfile, threading, time
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); more = [a for a in sys.argv[1:] if '=' in a]
PAGE = next((a[7:] for a in more if a.startswith('pagina=')), 'index' if any(a.startswith('folha=') for a in more) else 'fotos'); SIZE = next((a[7:] for a in more if a.startswith('janela=')), '1280x800').replace('x', ','); OUT = os.path.join(ROOT, 'relatorio'); os.makedirs(OUT, exist_ok=True)
done = threading.Event(); got, wrong = [], []


class Server(http.server.SimpleHTTPRequestHandler):
    def do_POST(self):
        name = os.path.basename(self.path); body = self.rfile.read(int(self.headers.get('Content-Length') or 0)); self.send_response(204); self.end_headers()
        if name == 'erro.txt': wrong.append(body.decode('utf-8', 'replace')); done.set()
        elif name == '_fim': done.set()
        else: open(os.path.join(OUT, name), 'wb').write(body); got.append(name)

    def translate_path(self, path):  # /cenas/ are the game's own painted places
        if path.startswith('/cenas/'): return os.path.join(ROOT, '..', '..', '..', '..', '..', 'web', 'static', 'games', 'neve', 'cenas', os.path.basename(path.split('?')[0]))
        return super().translate_path(path)

    def end_headers(self): self.send_header('Cache-Control', 'no-store'); super().end_headers()
    def log_message(self, *a): pass


http.server.ThreadingHTTPServer.request_queue_size = 128
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(Server, directory=os.path.join(ROOT, 'pagina'))); threading.Thread(target=srv.serve_forever, daemon=True).start()
start = time.time()
for go in range(3):  # a picture that comes out black (the browser lost the graphics card) is taken again
    done.clear(); got.clear(); wrong.clear(); prof = tempfile.mkdtemp()
    p = subprocess.Popen(['/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', '--headless=new', f'--user-data-dir={prof}', '--no-first-run', '--hide-scrollbars', *[f'--force-device-scale-factor={a[8:]}' for a in more if a.startswith('nitidez=')], f'--window-size={SIZE}', '--disable-extensions', f'http://127.0.0.1:{srv.server_port}/{PAGE}.html?' + '&'.join(more)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    if not done.wait(150): wrong.append('não terminou em 150 s')
    p.terminate(); p.wait(10); time.sleep(.2); shutil.rmtree(prof, ignore_errors=True)
    if not any('saiu preta' in w for w in wrong): break
print(len(got), 'imagens em', os.path.relpath(OUT), f'em {time.time() - start:.0f} s', *wrong); sys.exit(bool(wrong))
