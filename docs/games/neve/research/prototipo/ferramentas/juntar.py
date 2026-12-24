"""Puts the whole page in one file, pagina/oficina.html, to publish or to send. Run: python3 juntar.py"""
import base64, glob, json, os, re
os.chdir(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'pagina'))
read = lambda f: open(f, encoding='utf-8').read()
data = lambda f: 'data:image/webp;base64,' + base64.b64encode(open(f, 'rb').read()).decode()


def module(f, name):
    s = re.sub(r'^import .*$', '', read(f), flags=re.M)
    names = re.findall(r'^export (?:async )?(?:const|function|class) (\w+)', s, flags=re.M)
    return f"const {name} = (() => {{\n{re.sub(r'^export ', '', s, flags=re.M)}\nreturn {{ {', '.join(names)} }};\n}})();\n"


page = read('index.html')
for f in glob.glob('ui/*.webp'): page = page.replace(f'url({f})', f'url({data(f)})')
main = read('pagina.js')
main = re.sub(r"^import (\{.*?\}) from './motor.js';", r'const \1 = MOTOR;', main, flags=re.M)
main = re.sub(r"^import (\{.*?\}) from './animacoes.js';", r'const \1 = ANIMA;', main, flags=re.M)
files = {f: data(f) for f in sorted(glob.glob('pecas/*.webp') + glob.glob('cena/*.webp'))}
script = '<script>globalThis.LISTA = ' + read('pecas/lista.json') + ';\nglobalThis.EMBUTIDO = ' + json.dumps(files, indent=0) + ';</script>\n<script type="module">\n' + module('motor.js', 'MOTOR') + module('animacoes.js', 'ANIMA') + main + '\n</script>'
page = page.replace('<script type="module" src="pagina.js"></script>', script)
open('oficina.html', 'w', encoding='utf-8').write(page)
print(round(len(page) / 1e6, 2), 'MB')
