"""Takes many approved sheets to finished models at once: cut, sent, modeled, rigged, made light and put on the page.

Run: python3 leva.py [so-modelo] id [id ...]     (with the Python that has numpy, Pillow and scipy)
so-modelo stops at the dense model: the skeletons of the creatures without a human body are made afterwards (ossos.py).
It can be stopped and run again: what is done is not asked for, or paid for, twice. Look at every sheet before.
"""
import json, os, subprocess, sys, threading, time
from concurrent.futures import ThreadPoolExecutor
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); T3 = os.path.join(HERE, '..', 'prototipo3d'); RAW3 = os.path.join(T3, 'raw')
BLENDER = '/Applications/Blender.app/Contents/MacOS/Blender'; forge = threading.Semaphore(3); desk = threading.Lock(); start = time.time(); ONLY = 'so-modelo' in sys.argv; TONE = {'cacador': ('.92', '1.2'), 'espantalho_torto': ('1', '1.3'), 'monge_oco': ('.74', '.8'), 'urso_sonolento': ('.93', '.8'), 'lince_das_neves': ('1', '.55'), 'coruja_palida': ('.92', '1.35'), 'uivante': ('.92', '1.35'),
        'gelido': ('.93', '1.25'), 'gargula_de_gelo': ('.82', '1.25'), 'rola_neve': ('.95', '1.2'), 'ceifeira_de_geada': ('.94', '1.2'), 'dama_do_silencio': ('.94', '1.3'), 'nuno': ('.95', '1.15'), 'invernia': ('.88', '1.45'), 'alvorada': ('.93', '1.2')}


def say(i, *what): print(f'{time.time() - start:5.0f}s {i}:', *what, flush=True)
def run(*cmd, env=None): return subprocess.run(cmd, cwd=HERE, capture_output=True, text=True, env={**os.environ, **(env or {})})
def tripo(*args): return run('sh', os.path.join(T3, 'ferramentas', 'tripo.sh'), *args)
def book(): return json.load(open(os.path.join(RAW3, 'tripo.json')))


def task(i, name, route, body):
    """Asks for something once, and waits for it however long the queue is."""
    for go in range(6):
        t = book()['tarefas'].get(name)
        if t and t.get('estado') == 'success' and os.path.exists(os.path.join(RAW3, name + '.glb')): return True
        if not t:
            with desk: r = tripo('faz', name, route, json.dumps(body))
            if 'over budget' in r.stderr + r.stdout: say(i, 'OVER BUDGET'); return False
            if name not in book()['tarefas']: say(i, 'not taken yet:', (r.stderr or r.stdout).strip()[-120:]); time.sleep(20 + go * 15); continue
        for _ in range(8):
            tripo('espera', name); t = book()['tarefas'][name]
            if t.get('estado'): break
        if t.get('estado') == 'success': say(i, name.rsplit('_', 1)[1], 'done'); return True
        say(i, 'FAILED', name, t.get('estado'), t.get('erro')); return False
    return False


def job(i):
    try:
        if os.path.exists(os.path.join(HERE, 'pagina', 'pecas', i + '.glb')): return say(i, 'on the page already')
        if not os.path.exists(os.path.join(HERE, 'raw', i + '-direita.png')):
            r = run(sys.executable, 'ferramentas/cortar.py', i)
            if r.returncode: return say(i, 'CUT FAILED', r.stderr.strip()[-160:])
        views = ['frente', 'esquerda', 'costas', 'direita']; files = [f'{i}-{v}.png' for v in views]
        with desk:
            if not all(f in book()['arquivos'] for f in files): r = tripo('envia', *[os.path.join('raw', f) for f in files])
        if not all(f in book()['arquivos'] for f in files): return say(i, 'SEND FAILED', r.stderr[-160:])
        body = {'inputs': [{k: '#' + f} for k, f in zip(('front', 'left', 'back', 'right'), files)], 'model': 'v3.5-20261108', 'texture': True, 'pbr': False, 'texture_quality': 'detailed', 'delight': True}
        if not task(i, i + '_v35', '/generation/multiview-to-model', body): return
        if ONLY: return say(i, 'model ready')
        if not task(i, i + '_rig', '/animations/rig', {'input': f'@{i}_v35', 'model': 'v3.0-20260909', 'rig_type': 'biped', 'spec': 'mixamo', 'out_format': 'glb'}): return
        with forge:
            r = run(BLENDER, '-b', '--factory-startup', '-P', 'ferramentas/reduzir.py', '--', os.path.join(RAW3, i + '_rig.glb'), f'raw/leve/{i}.glb', '16000', '2048', 'sombra.75')  # not beside the sheets: its texture would take the name of the painting
        r = run('sh', 'ferramentas/entregar.sh', f'leve/{i}', i, *TONE.get(i.split('-')[0], ()), env={'PY': sys.executable}); say(i, 'READY' if r.returncode == 0 else 'DELIVERY FAILED ' + r.stderr[-200:])
    except Exception as e: say(i, 'ERROR', repr(e)[:200])


with ThreadPoolExecutor(12) as ex: list(ex.map(job, [a for a in sys.argv[1:] if a != 'so-modelo']))
used = sum(t.get('creditos', 0) for t in book()['tarefas'].values()); say('all', 'credits used', used)
