// The still pictures of the figures, taken from the game's own models with the game's own code: whole, for who sees the
// fight without 3D, for meetings and for sheets; and the head alone, for the round portraits.
//
// Run: node retratos.mjs [id ...]   with the site running (npm run dev in web/, or SITE=http://...). Needs Chrome and cwebp or
// the Python with Pillow in PY. It writes web/static/games/neve/{figuras,elenco,rostos}/ and the entries in art/figuras.json.
import { spawn, execFileSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const REPO = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..', '..', '..', '..');
const NEVE = join(REPO, 'web', 'src', 'lib', 'games', 'neve');
const OUT = join(REPO, 'web', 'static', 'games', 'neve');
const SITE = process.env.SITE ?? 'http://localhost:5175';
const PY = process.env.PY ?? 'python3';
const models = JSON.parse(readFileSync(join(NEVE, 'figuras', 'modelos.json'), 'utf8'));
const heroes = Object.keys(models.trajes);
const t = (item, dur = 9) => ({ uid: 1, item, dur, max: 9 });

/** The frozen, in clothes dark enough to be told from the snow. */
const FROZEN = {
	congelado_espada: { look: 'cavaleiro', weapon: t('espada_longa_da_guarda'), shield: t('broquel_de_tabua'), outfit: t('placas_amassadas') },
	congelado_lanca: { look: 'cavaleira', weapon: t('lanca_de_caca'), outfit: t('cota_de_malha') },
	congelado_arco: { look: 'cacador', weapon: t('arco_de_teixo'), outfit: t('couro_fervido') },
	congelado_mago: { look: 'mago', weapon: t('cajado_de_gelo'), outfit: t('cota_de_malha') },
	congelado_malho: { look: 'tanque', weapon: t('malho_de_ferrador'), shield: t('broquel_de_tabua'), outfit: t('cota_de_malha') }
};
/** What a hero starts with, for the picture of them fallen. */
const START = Object.fromEntries(JSON.parse(readFileSync(join(NEVE, 'catalogo.json'), 'utf8')).heroes.map((h) => [h.id, { id: h.id, weapon: t(h.weapon), shield: h.shield ? t(h.shield) : null, outfit: t(h.outfit) }]));
const beasts = Object.keys(models.modelos).filter((id) => !Object.values(models.trajes).flat().some(([m]) => m === id));
/** file, key in figuras.json, who, pose. */
const jobs = [
	...beasts.map((id) => ({ id, key: `inimigo/${id}`, file: `figuras/${id}`, face: `rostos/inimigo-${id}`, foe: { def: id }, pose: 'pronto' })),
	...Object.entries(FROZEN).map(([id, f]) => ({ id, key: `inimigo/${id}`, file: `figuras/${id}`, face: `rostos/inimigo-${id}`, foe: { def: id, ...f }, pose: 'pronto' })),
	{ id: 'alvorada-caido', key: 'inimigo/alvorada/caido', file: 'figuras/alvorada-caido', foe: { def: 'alvorada' }, pose: 'ajoelha' },
	...heroes.map((id) => ({ id: `${id}-caido`, key: `heroi/${id}/caido`, file: `elenco/${id}-caido`, hero: START[id], pose: 'cai' }))
];
const want = process.argv.slice(2);
const todo = want.length ? jobs.filter((j) => want.includes(j.id)) : jobs;

/** Runs in the page: one figure on nothing, as the stage shows it, and its head. */
async function take(job) {
	const at = '/src/lib/games/neve/figuras/';
	const [THREE, { Boneco }, { Luzes, climaDe }, { vesteHeroi, vesteInimigo }] = await Promise.all([import('/node_modules/.vite/deps/three.js').catch(() => import('/@id/three')), import(at + 'boneco.ts'), import(at + 'luz.ts'), import(at + 'quem.ts')]);
	const S = 1100;
	const canvas = Object.assign(document.createElement('canvas'), { width: S, height: S });
	const r = new THREE.WebGLRenderer({ canvas, alpha: true, antialias: true, preserveDrawingBuffer: true });
	r.setSize(S, S, false);
	r.toneMapping = THREE.CustomToneMapping;
	const scene = new THREE.Scene();
	const v = job.foe ? vesteInimigo(job.foe) : vesteHeroi(job.hero);
	const lights = new Luzes(scene);
	lights.veste({ ...climaDe('0'), rim: '#ffd9a8', edge: 1.6 });
	const b = await Boneco.faz(v);
	b.poe(job.pose, 0, true);
	const turn = new THREE.Group();
	turn.add(b.root);
	if (job.foe) turn.rotation.y = Math.PI - 0.12;
	else turn.rotation.y = 0.12;
	if (v.gelo) b.root.scale.z = -1;
	scene.add(turn);
	turn.updateMatrixWorld(true);
	const box = new THREE.Box3();
	const p = new THREE.Vector3();
	b.root.traverse((o) => {
		if (!o.isMesh || !o.visible) return;
		const g = o.geometry.attributes.position;
		for (let i = 0; i < g.count; i += 4) {
			p.fromBufferAttribute(g, i);
			if (o.isSkinnedMesh) o.applyBoneTransform(i, p);
			box.expandByPoint(p.applyMatrix4(o.matrixWorld));
		}
	});
	const size = box.getSize(new THREE.Vector3());
	const mid = box.getCenter(new THREE.Vector3());
	const half = Math.max(size.x, size.y) * 0.53;
	const cam = new THREE.PerspectiveCamera(12, 1, 0.1, 200);
	const look = (to, w) => {
		const d = w / Math.tan((6 * Math.PI) / 180);
		cam.position.set(to.x, to.y + d * 0.1, to.z + d);
		cam.lookAt(to);
		cam.updateMatrixWorld();
	};
	look(mid, half);
	await r.compileAsync(scene, cam);
	r.render(scene, cam);
	const whole = canvas.toDataURL('image/png');
	let face = null;
	if (job.face) {
		const names = ['mixamorigHead', 'Head', 'Cabeca1', 'Cabeca', 'Cabeca0', 'Centro'];
		let bone = null;
		for (const n of names) b.root.traverse((o) => (bone ??= o.name === n || o.name === `${n}_2` ? o : null));
		const c = bone ? bone.getWorldPosition(new THREE.Vector3()) : mid.clone();
		const tall = b.alto;
		const people = !!bone && /Head/.test(bone.name);
		if (people) c.y += tall * 0.1;
		const [dx, dy, w] = job.crop ?? [0, 0, people ? 0.2 : 0.3];
		c.x += dx * tall;
		c.y += dy * tall;
		// What has no head is shown whole.
		if (bone?.name === 'Centro') look(mid, half);
		else look(c, w * tall);
		r.render(scene, cam);
		face = canvas.toDataURL('image/png');
	}
	b.larga();
	r.dispose();
	r.forceContextLoss();
	return { whole, face };
}
/** Heads that aren't where a head usually is: aside and up, in heights, and how much around it. */
const CROPS = {
	cogumelo_andante: [0.1, 0.2, 0.42],
	tecela_de_folhas: [0.12, 0.3, 0.62],
	sapo_boi: [0.12, 0, 0.42],
	grande_sapo: [-0.06, -0.02, 0.36],
	rola_neve: [0.02, 0.02, 0.3],
	urso_sonolento: [-0.06, 0.02, 0.34],
	javali_ruivo: [-0.02, -0.04, 0.42],
	espantalho_torto: [0, 0, 0.24],
	gargula_de_gelo: [0, 0, 0.2],
	velha_galhada: [0, 0.03, 0.22],
	uivante: [0.02, 0, 0.34]
};

const sleep = (n) => new Promise((done) => setTimeout(done, n));
const tmp = mkdtempSync(join(tmpdir(), 'retratos-'));
const port = 9900 + Math.floor(Math.random() * 90);
const chrome = spawn('/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', ['--headless=new', `--remote-debugging-port=${port}`, `--user-data-dir=${tmp}/p`, '--no-first-run', 'about:blank'], { stdio: 'ignore' });
let ws;
for (let i = 0; i < 80 && !ws; i++) {
	await sleep(150);
	const list = await fetch(`http://127.0.0.1:${port}/json`).then((x) => x.json(), () => []);
	const page = list.find((x) => x.type === 'page');
	if (page) ws = new WebSocket(page.webSocketDebuggerUrl);
}
await new Promise((done) => (ws.onopen = done));
let n = 0;
const waiting = new Map();
ws.onmessage = (m) => {
	const d = JSON.parse(m.data);
	waiting.get(d.id)?.(d.result);
};
const call = (method, params = {}) => new Promise((done) => (waiting.set(++n, done), ws.send(JSON.stringify({ id: n, method, params }))));
await call('Page.enable');
await call('Page.navigate', { url: `${SITE}/` });
await sleep(2500);
mkdirSync(join(tmp, 'png'));
const got = [];
for (const job of todo) {
	const said = await call('Runtime.evaluate', { expression: `(${take})(${JSON.stringify({ ...job, crop: CROPS[job.id] })})`, awaitPromise: true, returnByValue: true });
	const out = said.result?.value;
	if (!out) {
		console.log('FAILED', job.id, said.exceptionDetails?.exception?.description?.slice(0, 300));
		continue;
	}
	for (const [k, url] of Object.entries(out)) if (url) writeFileSync(join(tmp, 'png', `${job.id}.${k}.png`), Buffer.from(url.split(',')[1], 'base64'));
	got.push(job);
}
ws.close();
chrome.kill();
writeFileSync(join(tmp, 'jobs.json'), JSON.stringify({ got, png: join(tmp, 'png'), out: OUT, list: join(NEVE, 'art', 'figuras.json') }));
execFileSync(PY, ['-I', '-c', `
import json, os, sys
from PIL import Image
j = json.load(open(sys.argv[1])); done = {}
for g in j['got']:
    im = Image.open(os.path.join(j['png'], g['id'] + '.whole.png')).convert('RGBA')
    im = im.crop(im.getchannel('A').point(lambda a: 255 if a > 20 else 0).getbbox())
    k = min(1, 720 / max(im.size)); im = im.resize((round(im.width * k), round(im.height * k)), Image.LANCZOS)
    im.save(os.path.join(j['out'], g['file'] + '.webp'), quality=86, method=6)
    e = {'src': '/games/neve/' + g['file'] + '.webp', 'w': im.width, 'h': im.height}
    f = os.path.join(j['png'], g['id'] + '.face.png')
    if os.path.exists(f):
        Image.open(f).convert('RGBA').resize((176, 176), Image.LANCZOS).save(os.path.join(j['out'], g['face'] + '.webp'), quality=86, method=6)
        e['retrato'] = '/games/neve/' + g['face'] + '.webp'
    done[g['key']] = e
text = open(j['list'], encoding='utf-8').read(); tab = '\\t' if '\\n\\t' in text else 2
all_ = json.loads(text); all_.update(done)
open(j['list'], 'w', encoding='utf-8').write(json.dumps(all_, ensure_ascii=False, indent=tab) + '\\n')
print(len(done), 'pictures')
`, join(tmp, 'jobs.json')], { stdio: 'inherit' });
rmSync(tmp, { recursive: true, force: true });
