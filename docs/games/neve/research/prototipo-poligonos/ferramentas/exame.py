"""Examines every outfit with every weapon in every pose, one person at a time and three at once, and says what it found.

Run: python3 exame.py [person ...] [poses=golpe.pronto]     (the sheets land in relatorio/exame-<person>-<pose>.jpg)
     python3 exame.py criaturas [id ...]                    every creature and five frozen warriors, in every pose they have (pagina/feras.html)
"""
import collections, json, os, re, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); REL = os.path.join(HERE, 'relatorio')
who = [a for a in sys.argv[1:] if '=' not in a] or re.findall(r'^\t(\w+): \{$', open(os.path.join(HERE, 'pagina', 'elenco.js'), encoding='utf-8').read(), re.M); more = [a for a in sys.argv[1:] if '=' in a]

if who[:1] == ['criaturas']:
    f = os.path.join(REL, 'feras-exame.json')
    if os.path.exists(f): os.remove(f)
    r = subprocess.run([sys.executable, os.path.join(HERE, 'ferramentas', 'fotografar.py'), 'pagina=feras', 'modo=exame', *(['so=' + '.'.join(who[1:])] if who[1:] else ['gelo=1'])], capture_output=True, text=True)
    if not os.path.exists(f): sys.exit('FAILED ' + (r.stdout + r.stderr)[-400:])
    d = json.load(open(f)); t = sorted(d['tempo']); print(len(d['feitos']), 'creatures,', d['quantas'], 'poses,', len(d['ruins']), 'faults; making one: median', t[len(t) // 2][0], 'ms, worst', t[-1])
    for x in d['ruins']: print(' ', *x[:3], '-', x[3], 'cm')
    sys.exit()


def one(q):
    f = os.path.join(REL, f'exame-{q}.json')
    if os.path.exists(f): os.remove(f)
    r = subprocess.run([sys.executable, os.path.join(HERE, 'ferramentas', 'fotografar.py'), 'pagina=exame', 'so=' + q, *more], capture_output=True, text=True)
    if not os.path.exists(f): print(q, 'FAILED', (r.stdout + r.stderr)[-300:]); return None
    return json.load(open(f))


with ThreadPoolExecutor(3) as ex: all_ = [d for d in ex.map(one, who) if d]
bad = [b for d in all_ for b in d['ruins']]; slow = sorted(t for d in all_ for t in d['tempo'])
print(sum(len(d['feitos']) for d in all_), 'outfits,', sum(d['combinacoes'] for d in all_), 'combinations,', len(bad), 'faults')
print('making the eight poses of a weapon: median', slow[len(slow) // 2][0], 'ms, worst', slow[-1])
seen = collections.defaultdict(list)
for what, person, outfit, weapon, pose, cm in bad: seen[what, weapon, pose].append((cm, f'{person}:{outfit}'))
for k, v in sorted(seen.items()): print(' ', *k, '-', max(v)[0], 'cm,', len(v), 'outfits, worst', max(v)[1])
