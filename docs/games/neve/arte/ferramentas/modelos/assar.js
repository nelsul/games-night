// Bakes the figures for the game, in the workshop's own page: everything the workshop works out when it dresses somebody
// (skirts hung from the hips, the poses of each way of fighting, where a weapon sits in the hand) is written down once, so the
// game only reads it. modelos.py opens this page and keeps what it sends.
//
// ?faz=pessoas:barda/festa,... | criaturas:lobo_de_cobre,... | armas
import * as THREE from 'three';
import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js';
import { GLTFExporter } from 'exporta/GLTFExporter.js';

const send = (name, body) => fetch('/_/' + name, { method: 'POST', body });
const fail = (e) => send('erro.txt', String(e?.stack ?? e));
window.onunhandledrejection = (e) => fail(e.reason);
window.onerror = (_m, _s, _l, _c, e) => fail(e);

const here = new URL('/pagina/', location.href).href;
const { pessoa, ARMAS, ESCUDOS, GENTE } = await import(here + 'bonecos.js');
const arsenal = await import(here + 'armas.js');
const chaves = await import(here + 'chaves.js');
const { crosta } = await import(here + 'gelo_e_fogo.js');

const V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z);
const BRUSHES = ['madeira', 'metal', 'couro', 'papel'];
/** What each brush of the workshop's paints with, told apart by the texture itself. */
const brushOf = new Map(BRUSHES.map((b) => [arsenal.pinta(new THREE.BoxGeometry(), '#888888', { feito: b }).material.map, b]));

// ---- things made of facets: weapons, shields, headgear ----

/** A line as a thin string that can be seen from anywhere. */
function cord(points, color) {
	const path = new THREE.CurvePath();
	for (let i = 1; i < points.length; i++) path.add(new THREE.LineCurve3(points[i - 1], points[i]));
	return arsenal.pinta(new THREE.TubeGeometry(path, points.length * 2, 0.0035, 4), color, { feito: 'couro' });
}

/** How many times over the brush repeats across what the short numbers of a packed file can say. The game knows it too. */
const REPEATS = 16;
/** The brush repeats, so each face can use the copy nearest to the corner. */
function fold(uv) {
	for (let i = 0; i < uv.count; i += 3) {
		const [x, y] = [0, 1].map((c) => Math.floor(Math.min(...[0, 1, 2].map((j) => uv.getComponent(i + j, c)))));
		for (let j = 0; j < 3; j++) uv.setXY(i + j, (uv.getX(i + j) - x) / REPEATS, (uv.getY(i + j) - y) / REPEATS);
	}
}

/** What the game calls a paint: which brush, its glow and how strong, how clear. */
function paintOf(m) {
	const glow = m.emissive?.getHex() ? `${m.emissive.getHexString()}|${m.emissiveIntensity}` : '000000|0';
	const brush = m.isMeshBasicMaterial ? 'liso' : (brushOf.get(m.map) ?? 'metal');
	return `${brush}|${glow}${m.transparent ? `|${m.opacity}` : ''}`;
}
/** A geometry with only what the game reads of it, its color in its corners. */
function bare(mesh) {
	const g = mesh.geometry.index ? mesh.geometry.toNonIndexed() : mesh.geometry.clone();
	for (const n of Object.keys(g.attributes)) if (!['position', 'color', 'uv'].includes(n)) g.deleteAttribute(n);
	const count = g.attributes.position.count;
	const { r, g: green, b } = mesh.material.color;
	const own = g.attributes.color;
	g.setAttribute('color', new THREE.BufferAttribute(new Float32Array(count * 3).map((_, i) => (own ? own.array[i] : 1) * [r, green, b][i % 3]), 3));
	if (!g.attributes.uv) g.setAttribute('uv', new THREE.BufferAttribute(new Float32Array(count * 2), 2));
	fold(g.attributes.uv);
	return g;
}

/** Everything under `o` in a few meshes, one for each paint, in o's own space. `skip` are left out, and so is
 *  what doesn't show when only `seen` counts. */
function merged(o, skip = [], seen = false) {
	o.updateMatrixWorld(true);
	const back = o.matrixWorld.clone().invert();
	const by = new Map();
	const walk = (x, name) => {
		if (skip.includes(x) || (seen && !x.visible)) return;
		const own = x.name === 'pedra' ? 'pedra' : name;
		let mesh = x.isMesh ? x : null;
		if (x.isLine) {
			const p = x.geometry.attributes.position;
			mesh = cord(Array.from({ length: p.count }, (_, i) => V().fromBufferAttribute(p, i)), `#${x.material.color.getHexString()}`);
			mesh.matrixWorld.copy(x.matrixWorld);
		}
		if (mesh) {
			const key = paintOf(mesh.material);
			const g = bare(mesh).applyMatrix4(back.clone().multiply(mesh.matrixWorld));
			const id = `${own}#${key}`;
			by.set(id, [...(by.get(id) ?? []), g]);
		}
		for (const c of x.children) walk(c, own);
	};
	walk(o, '');
	const out = new THREE.Group();
	for (const [id, list] of by) {
		const [own, key] = id.split('#');
		// The exporter only knows its own materials; the game paints them again by this name.
		const mesh = new THREE.Mesh(mergeGeometries(list), Object.assign(new THREE.MeshBasicMaterial({ vertexColors: true }), { name: key }));
		mesh.name = own || 'corpo';
		out.add(mesh);
	}
	return out;
}
/** Things tied to a bone, as one, in the bone's own space. */
function tied(bone, list) {
	const g = new THREE.Group();
	bone.add(g);
	for (const o of list) g.add(o);
	const out = merged(g);
	g.removeFromParent();
	return out;
}
const exporter = new GLTFExporter();
const keep = async (name, scene, animations = []) => send(name, await exporter.parseAsync(scene, { binary: true, animations, onlyVisible: false }));

// ---- ways of fighting ----

const chaveName = (c) => Object.entries(chaves).find(([, v]) => v === c)?.[0] ?? '?';
/** Bare hands, for whoever's weapon broke. */
ARMAS.punhos ??= { nome: 'Punhos', faz: () => new THREE.Group(), chaves: chaves.PUNHOS, alcance: 0.8 };
const reachOf = (id) => {
	const b = new THREE.Box3().setFromObject(ARMAS[id].faz());
	return b.isEmpty() ? 0 : Math.max(b.max.y, -b.min.y);
};
/** Weapons that are held and swung alike share their poses: those of the longest of them. */
const families = new Map();
for (const [id, w] of Object.entries(ARMAS)) {
	const sign = JSON.stringify([chaveName(w.chaves), w.muda, w.esquerda, w.livro, w.vira, w.corre, w.atras, w.pende]);
	const f = families.get(sign) ?? { ids: [], most: -1, rep: id };
	const far = reachOf(id);
	f.ids.push(id);
	if (far > f.most) (f.most = far), (f.rep = id);
	families.set(sign, f);
}
const FAMILIES = [...families.values()].sort((a, b) => a.rep.localeCompare(b.rep));
const POSES = ['pronto', 'arma', 'golpe', 'fim', 'defende', 'gesto', 'apanha', 'vence', 'cai'];

// ---- writing poses down ----

/** Reads how every joint is, pose after pose, and keeps those that ever move as one long track each. */
class Recorder {
	constructor(nodes) {
		this.nodes = nodes;
		this.rows = [];
	}
	rest() {
		this.still = this.nodes.map((o) => [o.position.clone(), o.quaternion.clone(), o.scale.clone()]);
	}
	take() {
		this.rows.push(this.nodes.map((o) => [o.position.toArray(), o.quaternion.toArray(), o.scale.toArray()]));
	}
	clip() {
		const times = this.rows.map((_, i) => i);
		const tracks = [];
		this.nodes.forEach((o, n) => {
			const [p0, q0, s0] = this.still[n];
			const [p, q, z] = [0, 1, 2].map((k) => this.rows.map((r) => r[n][k]));
			const size = Math.abs(o.parent?.getWorldScale(V()).x || 1);
			if (p.some((v) => p0.distanceTo(V(...v)) * size > 1e-4)) tracks.push(new THREE.VectorKeyframeTrack(`${o.uuid}.position`, times, p.flat()));
			if (q.some((v) => q0.angleTo(new THREE.Quaternion(...v)) > 2e-3)) tracks.push(new THREE.QuaternionKeyframeTrack(`${o.uuid}.quaternion`, times, q.flat()));
			if (z.some((v) => s0.distanceTo(V(...v)) > 1e-3 * s0.length())) tracks.push(new THREE.VectorKeyframeTrack(`${o.uuid}.scale`, times, z.flat()));
		});
		return new THREE.AnimationClip('poses', times.length - 1, tracks);
	}
}
/** Whatever moves a body: its bones, and what the whole of it hangs from. */
function jointsOf(root, skin) {
	const out = [];
	root.traverse((o) => (o.isBone || o.name.startsWith('no_')) && out.push(o));
	for (let o = skin?.parent; o && o !== root; o = o.parent) out.push(o);
	return out;
}
/** An empty place on a bone, where the game puts a thing. */
function anchor(bone, name, like) {
	const a = new THREE.Object3D();
	a.name = name;
	bone.add(a);
	if (like) a.position.copy(like.position), a.quaternion.copy(like.quaternion), a.scale.copy(like.scale);
	return a;
}
/** Names that survive the trip, and are nobody else's. */
function tidy(root) {
	const seen = new Set();
	root.traverse((o) => {
		const base = (o.name || 'n').replace(/[^\w]/g, '_');
		let n = base;
		for (let i = 2; seen.has(n); i++) n = `${base}_${i}`;
		seen.add(n);
		o.name = n;
	});
}
const plain = (skin) => {
	skin.material = Object.assign(new THREE.MeshBasicMaterial(), { name: 'pele' });
	for (const n of Object.keys(skin.geometry.attributes)) if (!['position', 'normal', 'uv', 'skinIndex', 'skinWeight'].includes(n)) skin.geometry.deleteAttribute(n);
};
/** How far a body goes to its front, its back and up, standing. */
function extent(skin) {
	const b = new THREE.Box3();
	const p = skin.geometry.attributes.position;
	const v = V();
	for (let i = 0; i < p.count; i += 3) b.expandByPoint(skin.localToWorld(skin.applyBoneTransform(i, v.fromBufferAttribute(p, i))));
	const r = (x) => Math.round(x * 1000) / 1000;
	return { x: [r(b.min.x), r(b.max.x)], y: [r(b.min.y), r(b.max.y)], z: [r(b.min.z), r(b.max.z)] };
}

// ---- people ----

const HEADS = ['elmo', 'gorro', 'chapeu', 'coroa', 'diadema'];
async function person(who, outfit) {
	const me = GENTE[who];
	const b = await pessoa(who, outfit);
	const { bones, root, skin } = b;
	// Where a thing sits when nothing turns it: the same for a shield, a second dagger, a light.
	b.arma('espada_longa_da_guarda', 'broquel_de_tabua');
	const right = anchor(bones.RightHand, 'no_direita', b.itens.arma);
	const left = anchor(bones.LeftHand, 'no_esquerda', b.itens.escudo);
	anchor(bones.LeftHand, 'no_escudo', b.itens.escudo);
	b.usa('luz', 'orbe');
	anchor(bones.RightHand, 'no_palma', b.itens.luz);
	b.usa('luz', null);
	// The shield on the back, for whoever has both hands on something else.
	b.corpo.rested();
	root.updateMatrixWorld(true);
	const t = b.corpo.tronco;
	const at = b.corpo.at.Spine2;
	const back = anchor(bones.Spine2, 'no_costas');
	const world = new THREE.Matrix4().compose(V(at.x + t.x - t.rx - 0.05, at.y - 0.02 * me.alto, 0), new THREE.Quaternion().setFromAxisAngle(V(0, 1, 0), Math.PI), V(1, 1, 1));
	bones.Spine2.matrixWorld.clone().invert().multiply(world).decompose(back.position, back.quaternion, back.scale);
	const rest = [right.position.clone(), right.quaternion.clone(), left.position.clone(), left.quaternion.clone()];
	const rec = new Recorder(jointsOf(root, skin));
	rec.rest();
	const flags = [];
	for (const f of FAMILIES) {
		b.arma(f.rep, null);
		const w = ARMAS[f.rep];
		for (const n of POSES) {
			const P = b.poses[n];
			b.poe(P);
			right.position.copy(rest[0]), right.quaternion.copy(rest[1]), left.position.copy(rest[2]), left.quaternion.copy(rest[3]);
			const held = b.itens.arma;
			const to = w.esquerda ? left : right;
			if (held && f.rep !== 'punhos') to.position.copy(held.position), to.quaternion.copy(held.quaternion);
			rec.take();
			flags.push((P.puxa > 0.5 ? 1 : 0) + (P.brilha ? 2 : 0));
		}
	}
	b.arma('espada_longa_da_guarda', null);
	b.poe(b.poses.pronto);
	const size = extent(skin);
	b.usa('arma', null);
	b.corpo.rested();
	root.children[0].rotation.set(0, 0, 0);
	root.children[0].position.set(0, 0, 0);
	root.children[0].name = 'chao';
	// For when they are one of the frozen: headgear molded on this very head, splinters and icicles,
	// each tied to its bone.
	const ice = new THREE.Group();
	{
		const head = HEADS.find((h) => me.elmos?.[h]);
		if (head) b.usa('elmo', head);
		crosta(b);
		b.corpo.rested();
		root.children[0].rotation.set(0, 0, 0);
		root.children[0].position.set(0, 0, 0);
		root.updateMatrixWorld(true);
		for (const [name, bone] of Object.entries(bones)) {
			const list = bone.children.filter((o) => !o.isBone && !o.name.startsWith('no_'));
			if (!list.length) continue;
			const g = tied(bone, list);
			g.name = `em_${name}`;
			ice.add(g);
		}
	}
	const clip = rec.clip();
	plain(skin);
	tidy(root);
	const id = me.trajes[outfit].arquivo;
	await keep(`${id}.glb`, root, [clip]);
	await keep(`gelo-${id}.glb`, ice);
	await send(`${id}.json`, JSON.stringify({ alto: me.alto, medida: size, sinais: flags }));
}

// ---- creatures ----

/** Poses the workshop doesn't have, for the still pictures of the story. */
const MORE = {
	// On her knees, beaten and herself again.
	alvorada: { ajoelha: { face: 1, hp: [-0.04, -0.4, 0], hr: [-40, 10, 0], c: [-4, 16, 0], k: [-40, 24, -4], rn: [0.2, 0.56, 0.34], rd: [0.5, -0.5, 0.3], ln: [0.26, 0.6, 0.06], ld: [0.7, -0.5, 0.2], lf: [0.3, -0.02, -20], rf: [-0.42, 0.08, -60], rh: 62 } }
};
async function creature(id) {
	const { criatura, CRIATURAS } = await import(here + 'criaturas.js');
	const about = CRIATURAS[id];
	const b = await criatura(id);
	const { root, skin } = b;
	for (const [n, P] of Object.entries(MORE[id] ?? {})) b.poses[n] = { ...b.poses.pronto, nome: n, ...P };
	const names = [...POSES, ...Object.keys(b.poses).filter((n) => !POSES.includes(n))].filter((n) => b.poses[n]);
	const things = [];
	const hung = b.pendurados ?? [];
	let bends;
	const shows = {};
	if (skin) {
		// What they hold and wear, made light, in the same place. What can be taken from them the game
		// brings by itself: only its place is kept.
		const taken = ARMAS[about.arma] && about.arma !== 'punhos' ? [b.itens.arma, b.itens.escudo].filter(Boolean) : [];
		const loose = [];
		root.traverse((o) => o.parent?.isBone && !o.isBone && loose.push(o));
		let extra = 0;
		// Fingers bend, a tongue comes out, a light shows: whatever isn't the same in every pose is made
		// once for each way it is, and the game shows the one of the pose.
		const ways = new Map();
		for (const n of names) {
			b.poe(b.poses[n]);
			for (const o of loose) {
				if (taken.includes(o)) continue;
				const skip = hung.filter((x) => x !== o);
				let sign = '';
				(function walk(x) {
					if (skip.includes(x)) return;
					if (!x.visible) return void (sign += 'x');
					if (x !== o) sign += [...x.position.toArray(), ...x.quaternion.toArray(), ...x.scale.toArray()].map((v) => Math.round(v * 500)).join();
					x.children.forEach(walk);
				})(o);
				const mine = ways.get(o) ?? new Map();
				if (!mine.has(sign)) mine.set(sign, { at: [], g: sign === 'x' ? null : merged(o, skip, true) });
				mine.get(sign).at.push(n);
				ways.set(o, mine);
			}
		}
		b.poe(b.poses.pronto);
		for (const [o, mine] of ways) {
			if (mine.size < 2) continue;
			for (const { at, g } of mine.values()) {
				if (!g?.children.length) continue;
				g.name = o === b.itens.luz ? 'no_luz' : `no_vez${Object.keys(shows).length + 1}`;
				// The light gathers in the hand before the blow, and leaves it with the blow.
				shows[g.name] = names.map((n) => ((o === b.itens.luz ? n === 'arma' : at.includes(n)) ? 1 : 0));
				o.parent.add(g);
				things.push([o, g]);
			}
		}
		for (const o of loose) {
			if (ways.get(o)?.size > 1) continue;
			const g = taken.includes(o) ? new THREE.Object3D() : merged(o, hung.filter((x) => x !== o), true);
			if (!taken.includes(o) && !g.children.length) {
				o.removeFromParent();
				continue;
			}
			g.name = o === b.itens.arma ? 'no_arma' : o === b.itens.escudo ? 'no_escudo' : `no_extra${++extra}`;
			o.parent.add(g);
			things.push([o, g]);
			// What hangs from the weapon keeps hanging.
			for (const x of hung) {
				if (x === o || !loose.includes(o)) continue;
				let up = x.parent;
				while (up && up !== o) up = up.parent;
				if (up !== o) continue;
				const h = merged(x);
				h.name = `no_extra${++extra}`;
				g.add(h);
				things.push([x, h]);
			}
		}
		if (b.corpo?.grip?.R?.meio) anchor(b.bones.RightHand, 'no_palma').position.copy(b.corpo.grip.R.meio);
	} else {
		// Made of facets, light and nothing else: each piece moves by itself, and the game paints it.
		root.traverse((o) => {
			if (!o.isMesh) return;
			const soft = !!o.userData.repouso;
			const glow = `${o.material.emissive?.getHexString() ?? '000000'}|${o.material.emissive ? o.material.emissiveIntensity : 0}`;
			const name = soft ? `chama|${glow}${o.material.transparent ? `|${o.material.opacity}` : ''}` : paintOf(o.material);
			if (soft) o.geometry.attributes.position.array.set(o.userData.repouso);
			if (o.material.emissive?.getHexString() === 'ff6f1f') o.name = 'pedra';
			o.geometry = bare(o);
			o.material = Object.assign(new THREE.MeshBasicMaterial({ vertexColors: true }), { name });
		});
		bends = b.poses.pronto.curva && names.map((n) => b.poses[n].curva);
	}
	let all = jointsOf(root, skin);
	if (!skin) root.traverse((o) => o !== root && all.push(o));
	all = [...new Set(all)];
	const rec = new Recorder(all);
	const follow = () => {
		for (const [o, g] of things) g.position.copy(o.position), g.quaternion.copy(o.quaternion), g.scale.copy(o.scale);
	};
	// The flame's own bending is the game's: here its corners stay as they are.
	const put = (n) => {
		const kept = [];
		if (bends) root.traverse((o) => o.isMesh && kept.push([o, o.geometry.attributes.position.array.slice()]));
		b.poe(b.poses[n]);
		for (const [o, p] of kept) o.geometry.attributes.position.array.set(p);
		follow();
	};
	put('pronto');
	rec.rest();
	const flags = [];
	for (const n of names) {
		put(n);
		rec.take();
		flags.push(b.poses[n].puxa > 0.5 ? 1 : 0);
	}
	put('pronto');
	const box = new THREE.Box3().setFromObject(root);
	const size = skin ? extent(skin) : { x: [box.min.x, box.max.x], y: [box.min.y, box.max.y], z: [box.min.z, box.max.z] };
	for (const [o] of things) o.removeFromParent();
	const clip = rec.clip();
	if (skin) plain(skin);
	root.traverse((o) => (o.userData = {}));
	tidy(root);
	await keep(`${id}.glb`, root, [clip]);
	await send(`${id}.json`, JSON.stringify({ alto: b.alto, medida: size, poses: names, vezes: Object.keys(shows).length ? shows : undefined, sinais: flags.some((x) => x) ? flags : undefined, curvas: bends, arma: ARMAS[about.arma] && about.arma !== 'punhos' ? about.arma : undefined, escudo: about.escudo, tinge: about.tinge, gelo: about.gelo }));
}

// ---- the armory ----

async function armory() {
	const about = {};
	const all = [...Object.entries(ARMAS).filter(([id]) => id !== 'punhos'), ...Object.entries(ESCUDOS), ['adaga', { faz: arsenal.adaga }], ['orbe', { faz: arsenal.orbe }]];
	for (const [id, w] of all) {
		const o = w.faz();
		const info = {};
		if (o.userData.corda) {
			// The bow: its string and the arrow on it follow the hand, so the game makes the one and moves the other.
			const line = o.children.find((c) => c.children.length === 2 && c.children.every((m) => m.isMesh && !m.frustumCulled));
			const rest = V(-0.13, 0, 0);
			const tips = line.children.map((m) => m.position.clone().multiplyScalar(2).sub(rest)); // each thread lies halfway
			const was = new Set(o.children.filter((c) => c.visible));
			o.userData.corda(V(-0.4, 0, 0));
			const arrow = o.children.find((c) => c.visible && !was.has(c));
			info.corda = [...tips, rest].map((p) => [p.x, p.y].map((x) => Math.round(x * 1000) / 1000));
			const g = merged(o, [line, arrow]);
			arrow.position.set(0, 0, 0);
			arrow.quaternion.identity();
			for (const m of merged(arrow).children.slice()) (m.name = 'flecha'), g.add(m);
			await keep(`armas-${id}.glb`, g);
		} else await keep(`armas-${id}.glb`, merged(o));
		const box = new THREE.Box3().setFromObject(o);
		info.ponta = Math.round(box.max.y * 1000) / 1000;
		if (w.chaves) {
			info.modo = FAMILIES.findIndex((f) => f.ids.includes(id));
			for (const k of ['duas', 'esquerda', 'tiro', 'alcance', 'par', 'livro', 'boa']) if (w[k] !== undefined) info[k] = w[k];
		}
		about[id] = info;
	}
	about.punhos = { modo: FAMILIES.findIndex((f) => f.ids.includes('punhos')), alcance: ARMAS.punhos.alcance };
	for (const b of BRUSHES) {
		const c = arsenal.pinta(new THREE.BoxGeometry(), '#888888', { feito: b }).material.map.image;
		await send(`pincel-${b}.png`, await new Promise((done) => c.toBlob(done, 'image/png')));
	}
	await send('armas.json', JSON.stringify({ modos: FAMILIES.map((f) => f.rep), poses: POSES, armas: about }));
}

const [what, list = ''] = (new URLSearchParams(location.search).get('faz') ?? '').split(':');
if (what === 'armas') await armory();
for (const id of what === 'pessoas' ? list.split(',') : []) await person(...id.split('/'));
for (const id of what === 'criaturas' ? list.split(',') : []) await creature(id);
await send('_fim', '');
