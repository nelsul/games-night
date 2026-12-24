"""Opens molde/molde.html in a Chrome of its own, without a window, and keeps in raw/molde/ what it photographs.

Run: python3 fotografar.py [rascunho=1] [so=pose,pose] [ppm=700]
     python3 fotografar.py exame          the finished sheets instead, in relatorio/ (examinar.py does it)
"""
import functools, http.server, os, shutil, subprocess, sys, tempfile, threading, time
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); more = [a for a in sys.argv[1:] if '=' in a]
PAGE = next((a for a in sys.argv if a in ('exame', 'exame-fixos')), 'molde'); OUT = os.path.join(ROOT, 'relatorio') if PAGE == 'exame' else os.path.join(ROOT, 'relatorio', 'fixos') if PAGE == 'exame-fixos' else os.path.join(ROOT, 'raw', 'rascunho' if any(a.startswith('rascunho') for a in more) else 'molde'); os.makedirs(OUT, exist_ok=True)
done = threading.Event(); got, wrong = [], []


class Server(http.server.SimpleHTTPRequestHandler):
    def do_POST(self):
        name = os.path.basename(self.path); body = self.rfile.read(int(self.headers.get('Content-Length') or 0)); self.send_response(204); self.end_headers()
        if name == 'erro.txt': wrong.append(body.decode('utf-8', 'replace')); done.set()
        elif name == '_fim': done.set()
        else: open(os.path.join(OUT, name), 'wb').write(body); got.append(name)

    def end_headers(self): self.send_header('Cache-Control', 'no-store'); super().end_headers()
    def log_message(self, *a): pass


http.server.ThreadingHTTPServer.request_queue_size = 128
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(Server, directory=os.path.dirname(ROOT))); threading.Thread(target=srv.serve_forever, daemon=True).start()
start = time.time(); prof = tempfile.mkdtemp()
p = subprocess.Popen(['/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', '--headless=new', f'--user-data-dir={prof}', '--no-first-run', '--disable-extensions', f'http://127.0.0.1:{srv.server_port}/prototipo-molde/molde/{PAGE}.html?' + '&'.join(more)], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
if not done.wait(150): wrong.append('não terminou em 150 s')
p.terminate(); p.wait(10); time.sleep(.2); shutil.rmtree(prof, ignore_errors=True)
print(len(got), 'imagens em', os.path.relpath(OUT), f'em {time.time() - start:.0f} s', *wrong); sys.exit(bool(wrong))
