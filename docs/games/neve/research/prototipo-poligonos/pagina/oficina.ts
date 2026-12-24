// The dressing room of the new look, and its fight: simple 3D people in key poses, in front of a painted scene. In the fight,
// what happens and when is the game's own code.
import * as THREE from 'three';
import { Animador, utensilios, type Tiro } from '../../jogo-antes/codigo/animacao/animador';
import { Malha } from '../../jogo-antes/codigo/animacao/malha';
import { CHEGA, type Nome } from '../../jogo-antes/codigo/animacao/movimentos';
import { pessoa, ARMAS, ESCUDOS, GENTE, GRUPOS, NOMES } from './bonecos.js';
import { lobo } from './lobo.js';
import { luzes, revela } from './luz.js';
import { FOLHA, MINIS } from './minis.js';

type Heroi = Exclude<keyof typeof GENTE, 'lobo'>;
type Key = Heroi | 'lobo';
interface Arma { nome: string; novo?: boolean; faz: () => THREE.Object3D; duas?: boolean; alcance?: number; tiro?: Tiro }
type Modo = 'provador' | 'lado' | 'luta';
type Pose = Record<string, unknown>;
interface Boneco {
	quem: Key; traje?: string; alto: number;
	root: THREE.Group; bones: Record<string, THREE.Object3D>; skin: THREE.SkinnedMesh; itens: Record<string, THREE.Object3D>;
	poses: Record<string, Pose>;
	mix(a: Pose, b: Pose, t: number): Pose; poe(p: Pose): void; usa(slot: string, nome: string | null): void; arma(nome: string, escudo?: string | null): void; larga(): void;
}
interface Estado { de: Pose; agora: Pose; para: string; desde: number; poses: Record<string, Pose>; sombra: THREE.Mesh; pes: [THREE.Object3D, THREE.Mesh][] }
const $ = (id: string) => document.getElementById(id)!;
const [palco, fundo, cena, efeitos] = [$('palco'), $('fundo') as HTMLImageElement, $('cena') as HTMLCanvasElement, $('efeitos') as HTMLCanvasElement];
const quieto = matchMedia('(prefers-reduced-motion: reduce)').matches;
const busca = new URLSearchParams(location.search);

// ---- the stage: the painting was made for a camera, and the 3D one stands in the same place ----
const PINTURA = { w: 2048, h: 1152, horizonte: 0.6, foco: 0.66 }; // where the eye's height is in it, and what stays in view when it is cut
const OLHO = 1, FOV = 30, LONGE = 1 / (2 * Math.tan((FOV * Math.PI) / 360)); // LONGE: pixels of a meter, a meter away, in heights of the picture
const renderer = new THREE.WebGLRenderer({ canvas: cena, antialias: true, alpha: true, preserveDrawingBuffer: true, powerPreference: 'low-power' });
revela(renderer);
renderer.autoClear = false;
const scene = new THREE.Scene();
const sombras = new THREE.Scene(); // drawn first, so that a shadow never covers a foot
const camera = new THREE.PerspectiveCamera(FOV, 1, 0.1, 60);
luzes(scene, { tarde: true });
const malha = new Malha(efeitos);
const kit = utensilios(malha);
const anim = new Animador();
anim.on = true;
let quadro = { W: 0, H: 0, fw: 0, fh: 0, ox: 0, oy: 0 };
function mede() {
	const [W, H] = [palco.clientWidth, palco.clientHeight];
	const k = Math.max(W / PINTURA.w, H / PINTURA.h);
	const [fw, fh] = [PINTURA.w * k, PINTURA.h * k];
	quadro = { W, H, fw, fh, ox: (fw - W) * PINTURA.foco, oy: (fh - H) * 0.8 };
	Object.assign(fundo.style, { width: `${fw}px`, height: `${fh}px`, left: `${-quadro.ox}px`, top: `${-quadro.oy}px` });
	renderer.setPixelRatio(Math.min(W < 600 ? 3 : 2, devicePixelRatio)); // on a phone they are small: every dot counts
	renderer.setSize(W, H, false);
}
new ResizeObserver(mede).observe(palco);
/** Pixels of a meter at a distance, and where the ground is there. */
const escala = (d: number) => (quadro.fh * LONGE) / d;
const chao = (d: number) => quadro.fh * PINTURA.horizonte - quadro.oy + OLHO * escala(d);
const estreito = () => quadro.W < 1.1 * quadro.H;
/** How much further away everybody stands so that this many meters fit across. */
const recuo = (metros: number) => Math.min(1.9, Math.max(1, (metros * escala(6.3)) / quadro.W));

// ---- who is on it ----
const HEROIS = Object.keys(GENTE) as Heroi[];
const arma = (k: Heroi) => (ARMAS as Record<string, Arma>)[escolha[k].arma];
const escolha = Object.fromEntries(HEROIS.map((k) => [k, { traje: Object.keys(GENTE[k].trajes)[0], arma: GENTE[k].arma, escudo: GENTE[k].escudo ?? null, elmo: null as string | null }])) as Record<Heroi, { traje: string; arma: string; escudo: string | null; elmo: string | null }>;
let eu: Heroi = HEROIS.find((k) => k === busca.get('quem')) ?? 'feiticeira';
const mancha = (() => {
	const c = Object.assign(document.createElement('canvas'), { width: 64, height: 64 });
	const g = c.getContext('2d')!;
	const d = g.createRadialGradient(32, 32, 6, 32, 32, 31);
	for (const [k, a] of [[0, 0.85], [0.55, 0.6], [1, 0]]) d.addColorStop(k, `rgba(38,26,20,${a})`);
	g.fillStyle = d;
	g.fillRect(0, 0, 64, 64);
	return Object.assign(new THREE.CanvasTexture(c), { colorSpace: THREE.SRGBColorSpace });
})();
const estado = new Map<Boneco, Estado>();
const onde = new THREE.Vector3();
function entra(b: Boneco) {
	const nova = () => new THREE.Mesh(new THREE.PlaneGeometry(1, 1).rotateX(-Math.PI / 2), new THREE.MeshBasicMaterial({ map: mancha, transparent: true, depthWrite: false, toneMapped: false }));
	const sombra = nova();
	const pes = (b.quem === 'lobo' ? ['FrenteE3', 'FrenteD3', 'TrasE3', 'TrasD3'] : ['LeftToeBase', 'RightToeBase']).map((n) => [b.bones[n], nova()] as [THREE.Object3D, THREE.Mesh]);
	scene.add(b.root);
	sombras.add(sombra, ...pes.map(([, m]) => m));
	estado.set(b, { de: b.poses.pronto, agora: b.poses.pronto, para: 'pronto', desde: -1e9, poses: b.poses, sombra, pes });
	return b;
}
/** Each outfit is a whole model, made the first time it is worn. */
const vestidos = new Map<string, Promise<Boneco>>();
const prontos = new Map<string, Boneco>();
function veste(quem: Heroi, traje: string) {
	const k = `${quem}/${traje}`;
	if (!vestidos.has(k)) vestidos.set(k, (pessoa(quem, traje) as unknown as Promise<Boneco>).then(async (b) => {
		equipa(b);
		// Everything the graphics card needs is sent before they appear, or the picture would stop for an instant.
		renderer.initTexture((b.skin.material as THREE.MeshLambertMaterial).map!);
		await renderer.compileAsync(b.root, camera, scene);
		prontos.set(k, b);
		return entra(b);
	}));
	return vestidos.get(k)!;
}
/** Puts on somebody what is chosen for them. */
function equipa(b: Boneco) {
	const e = escolha[b.quem as Heroi];
	b.arma(e.arma, e.escudo);
	b.usa('elmo', e.elmo);
	const s = estado.get(b);
	if (s) Object.assign(s, { poses: b.poses, de: b.poses[s.para], agora: b.poses[s.para], desde: -1e9 });
}
const heroi = (k: Heroi) => prontos.get(`${k}/${escolha[k].traje}`);
const fera = entra((await lobo()) as unknown as Boneco);

// ---- the fight ----
type Posto = 'frente' | 'fundo' | 'meio';
const LUGAR: Record<Posto | 'lobo', [number, number]> = { fundo: [6.8, -0.41], meio: [7.5, -0.245], frente: [6.2, -0.03], lobo: [6, 0.23] }; // how far, and where across the picture
/** Where each class stands: before the others, or behind, by what they shoot. */
const POSTO: Record<string, Posto> = { Cavaleiro: 'frente', Tanque: 'frente', 'Caçador': 'fundo', Bardo: 'fundo', Mago: 'meio', Curandeiro: 'meio' };
const posto = (k: Heroi) => POSTO[GENTE[k].classe];
/** Who goes to the fight: the one chosen takes the place of one of these. */
const TRIO: Record<Posto, Heroi> = { frente: 'cavaleiro', fundo: 'cacador', meio: 'feiticeira' };
/** The wolf's place is its neck, so that what hits it lands there; its body is this far behind, in meters. */
const ATRAS = 0.42;
const trio = (): Record<Posto, Heroi> => ({ ...TRIO, [posto(eu)]: eu });
/** On a narrow screen only the one chosen fights, larger. */
const turma = (): Heroi[] => (estreito() ? [eu] : Object.values(trio()));
const lugar = (k: Key): [number, number] => (estreito() ? [(k === 'lobo' ? 6 : 6.2) * recuo(2.9), k === 'lobo' ? 0.1 : -0.24] : [LUGAR[k === 'lobo' ? k : posto(k)][0] * recuo(5.7), LUGAR[k === 'lobo' ? k : posto(k)][1]]);
/** How they go from one pose to the next: at once, through two drawn-out frames, or without stopping. */
let jeito: 'chave' | 'passagem' | 'continuo' = 'passagem';
let fila: [number, () => void][] = [];
let relogio = 0;
let passo = 1;
const depois = (ms: number, f: () => void) => fila.push([relogio + ms, f]);
const bate = (a: Key, b: Key, at: number, nome: Nome, como: Nome, forte = false) => {
	depois(at, () => anim.play(a, nome, b));
	depois(at + CHEGA[nome as keyof typeof CHEGA], () => (anim.play(b, como), anim.land(b, forte ? 1 : 0.5, forte, como === 'segura' ? '' : 'corte')));
};
function ataca(a: Heroi, at: number, como: Nome = 'dano', forte = false) {
	const tiro = arma(a).tiro;
	if (!tiro) return bate(a, 'lobo', at, 'golpe', como, forte);
	depois(at, () => (anim.play(a, 'tiro', 'lobo'), anim.shoot(tiro, a, 'lobo', 190, CHEGA.tiro - 190)));
	depois(at + CHEGA.tiro, () => (anim.play('lobo', como), anim.land('lobo', forte ? 1 : 0.5, forte, tiro)));
}
const CENAS: Record<string, [string, () => void]> = {
	atacar: ['Atacar', () => ataca(eu, 0)],
	defender: ['Defender', () => { anim.play('lobo', 'prepara'); depois(250, () => anim.play(eu, 'guarda')); bate('lobo', eu, 750, 'bote', 'segura'); }],
	apanhar: ['Apanhar', () => { anim.play('lobo', 'prepara'); bate('lobo', eu, 700, 'bote', 'perfeito', true); }],
	chamar: ['Chamar', () => anim.play(eu, 'gesto')],
	vencer: ['Vencer', () => { for (const q of turma()) anim.play(q, 'vence'); depois(2600, () => { for (const q of turma()) anim.play(q, 'desiste'); }); }]
};
function zera() {
	fila = [];
	anim.clear();
}
const faz = (k: string) => { zera(); CENAS[k][1](); };
/** Whoever is there: one strikes, one holds the wolf off, one is hit, and the one chosen ends it. */
function luta() {
	zera();
	const t = turma();
	const { frente, fundo: a, meio: b } = t.length > 1 ? trio() : { frente: eu, fundo: eu, meio: eu };
	ataca(frente, 200);
	depois(1500, () => anim.play('lobo', 'prepara'));
	depois(1900, () => anim.play(frente, 'guarda'));
	bate('lobo', frente, 2350, 'bote', 'segura');
	ataca(a, 3600);
	depois(4900, () => anim.play('lobo', 'prepara'));
	bate('lobo', b, 5800, 'bote', 'perfeito', true);
	ataca(b, 7200);
	depois(8300, () => anim.play(frente, 'gesto'));
	ataca(eu, 9400, 'some', true);
	depois(10700, () => { for (const q of t) anim.play(q, 'vence'); });
	depois(13400, () => { for (const q of t) anim.play(q, 'desiste'); anim.play('lobo', 'surge'); });
}

// ---- close, to be turned around ----
let modo: Modo = (busca.get('modo') as Modo) ?? 'provador';
let pose = busca.get('pose') ?? 'pronto';
let giro = Number(busca.get('giro') ?? -0.2);
let puxa: number | null = null;
let sabe = false; // that it can be turned: the hint goes away with the first turn, or by itself
const aprende = () => { sabe = true; $('dica').hidden = true; };
palco.addEventListener('pointerdown', (e) => { if (modo !== 'luta' && e.target === cena) (puxa = e.clientX), cena.setPointerCapture(e.pointerId); });
palco.addEventListener('pointermove', (e) => { if (puxa !== null) (giro += (e.clientX - puxa) * 0.011), (puxa = e.clientX), aprende(); });
for (const n of ['pointerup', 'pointercancel']) palco.addEventListener(n, () => (puxa = null));
cena.addEventListener('keydown', (e) => { if (e.key === 'ArrowLeft' || e.key === 'ArrowRight') (giro += e.key === 'ArrowLeft' ? -0.2 : 0.2), e.preventDefault(); });

// ---- each frame ----
let ultimo = 0;
let tranco: { at: number; k: number } | null = null;
const OITO = 1000 / 24;
/** How much of the way to the new pose, some time after it was asked for. */
function caminho(ms: number) {
	if (jeito === 'chave') return 1;
	if (jeito === 'continuo') { const k = Math.min(1, ms / 170); return 1 - (1 - k) ** 3; }
	const n = Math.floor(ms / OITO); // two frames of a cartoon: most of the way, a little too far, there
	return n === 0 ? 0.58 : n === 1 ? 1.07 : 1;
}
/** A darker shadow right under each foot, gone when the foot is up. */
function pisa(pes: Estado['pes'], alpha: number, largo: number) {
	for (const [osso, m] of pes) {
		osso.getWorldPosition(onde);
		const alto = Math.max(0, onde.y - 0.06);
		m.position.set(onde.x, 0.006, onde.z);
		m.scale.set(largo, 1, largo * 0.8);
		(m.material as THREE.MeshBasicMaterial).opacity = alpha * Math.max(0, 1 - alto / 0.22);
	}
}
/** Takes somebody a step further into a pose. */
function posa(b: Boneco, want: string) {
	const e = estado.get(b)!;
	if (!b.poses[want]) want = 'pronto';
	if (want !== e.para) (e.de = e.agora), (e.para = want), (e.desde = relogio);
	const c = caminho(relogio - e.desde);
	e.agora = c === 1 ? b.poses[want] : b.mix(e.de, b.poses[want], c);
	b.root.scale.setScalar(1);
	b.root.rotation.set(0, 0, 0);
	b.root.position.set(0, 0, 0);
	b.poe(e.agora);
	return e;
}
const brilha = (b: Boneco) => {
	const pedra = b.itens.arma?.getObjectByName('pedra') as THREE.Mesh | undefined;
	if (pedra) (pedra.material as THREE.MeshLambertMaterial).emissiveIntensity = ['arma', 'golpe', 'gesto'].includes(estado.get(b)!.para) ? 1.5 : 0.5;
};
function pinta(agora: number) {
	const dt = Math.min(agora - ultimo, 50) * passo;
	ultimo = agora;
	relogio += dt;
	const vez = fila.filter(([at]) => at <= relogio);
	fila = fila.filter(([at]) => at > relogio);
	for (const [, f] of vez) f();
	anim.tick(dt);
	const { W, H, fw, fh, ox, oy } = quadro;
	if (!W) return;
	for (const [b, e] of estado) {
		b.root.visible = e.sombra.visible = false;
		for (const [, m] of e.pes) m.visible = false;
	}
	const aparece = (b: Boneco) => {
		const e = estado.get(b)!;
		b.root.visible = e.sombra.visible = true;
		for (const [, m] of e.pes) m.visible = true;
		(e.sombra.material as THREE.MeshBasicMaterial).opacity = 1;
		brilha(b);
	};
	if (modo === 'luta') briga(agora);
	else {
		// One in the middle, or every outfit of theirs in a row.
		const trajes = modo === 'lado' ? Object.keys(GENTE[eu].trajes) : [escolha[eu].traje];
		const vao = 1.18;
		trajes.forEach((t, i) => {
			const b = prontos.get(`${eu}/${t}`);
			if (!b) return;
			const e = posa(b, pose);
			b.root.rotation.y = giro;
			b.root.position.x = (i - (trajes.length - 1) / 2) * vao;
			b.root.updateMatrixWorld(true);
			e.sombra.position.set(b.root.position.x, 0.004, 0);
			e.sombra.scale.set(1.1, 1, 0.8);
			pisa(e.pes, 1, 0.36);
			aparece(b);
		});
		camera.clearViewOffset();
		camera.aspect = W / H;
		const alto = GENTE[eu].alto;
		const cabe = Math.max(alto * 1.62, ((modo === 'lado' ? vao * trajes.length + 0.6 : 1.9) * H) / W); // meters up and down that must be seen
		const r = cabe / (2 * Math.tan((FOV * Math.PI) / 360));
		camera.position.set(0, alto * 0.7, r);
		camera.lookAt(0, alto * 0.56, 0);
	}
	camera.updateProjectionMatrix();
	renderer.clear();
	renderer.render(sombras, camera);
	renderer.clearDepth();
	renderer.render(scene, camera);
	// What flies from the back passes behind everybody, and only shows in front once it is there.
	const voo = anim as unknown as { clock: number; flying: { at: number; ms: number }[] };
	efeitos.style.zIndex = voo.flying.some((f) => voo.clock < f.at + f.ms * 0.8) ? '0' : '2';
	malha.begin(W, H);
	if (modo === 'luta') anim.drawRest(malha, kit);
	const j = anim.jolted();
	if (j) tranco = { at: agora, k: j.shake };
	const q = tranco ? (agora - tranco.at) / 380 : 1;
	palco.style.translate = q < 1 && !quieto ? `${Math.sin(q * 34) * tranco!.k * (1 - q) ** 2}px ${Math.cos(q * 27) * tranco!.k * 0.6 * (1 - q) ** 2}px` : '';

	function briga(agora: number) {
		const t = quieto ? 0 : agora / 1000;
		const todos: [Key, Boneco | undefined][] = [...turma().map((k) => [k, heroi(k)] as [Key, Boneco | undefined]), ['lobo', fera]];
		anim.places.clear();
		// Everybody's place on the screen, for the game's own movements: they are told in pixels.
		for (const [k, b] of todos) {
			if (!b) continue;
			const [d, x] = lugar(k);
			const s = escala(d);
			const h = b.alto * s;
			anim.places.set(k, { x: W / 2 + x * Math.min(W, s * 7), y: chao(d), w: h * (k === 'lobo' ? 1.3 : 0.62), h, dir: k === 'lobo' ? -1 : 1, reach: k === 'lobo' ? h * 0.97 : ((arma(k).alcance ?? 1.1) * s) / 0.88, colors: k === 'lobo' ? [[0.93, 0.89, 0.82], [0.7, 0.68, 0.72]] : [[0.75, 0.3, 0.25], [0.62, 0.64, 0.66]] } as never);
		}
		for (const [k, b] of todos) {
			if (!b) continue;
			const [at, p] = [anim.places.get(k)!, anim.pose(k)];
			// Who jumps at somebody past a friend goes by in front, and not through, the friend.
			const perto = lugar(k)[0];
			const d = perto - Math.max(0.75, perto - lugar('lobo')[0] + 0.3) * (k === 'lobo' ? THREE.MathUtils.smoothstep(Math.abs(p.dx) / escala(perto), 0.5, 1.1) : THREE.MathUtils.smoothstep(Math.abs(p.dx) / escala(perto), 0.1, 0.5));
			const s = escala(d);
			const quer = (p.quadro as string | undefined) ?? 'pronto';
			const e = posa(b, quer === 'mira' ? 'arma' : quer);
			aparece(b);
			const respira = Math.sin((t * 2 * Math.PI) / (k === 'lobo' ? 2.8 : 3.6) + k.length) * 0.008;
			const alto = p.sy + (jeito === 'chave' ? 0 : respira);
			b.root.scale.set(2 - alto, alto, 2 - alto);
			b.root.rotation.set(0, at.dir < 0 ? Math.PI : 0, -p.lean * 0.8);
			const mx = (at.x - W / 2 + p.dx + Math.sin(agora * 0.095) * p.shake * 1.6 + (ox + W / 2 - fw / 2)) / s + (k === 'lobo' ? ATRAS : 0);
			b.root.position.set(mx, Math.max(0, p.up - p.dy) / s, -d);
			e.sombra.position.set(mx + 0.03, 0.004, -d);
			e.sombra.scale.set((k === 'lobo' ? 1.75 : 1.1) * Math.max(0.55, 1 - p.up / (at.h * 0.5)), 1, k === 'lobo' ? 1 : 0.95);
			(e.sombra.material as THREE.MeshBasicMaterial).opacity = p.alpha;
			b.root.updateMatrixWorld(true);
			pisa(e.pes, p.alpha, k === 'lobo' ? 0.3 : 0.4);
			const m = b.skin.material as THREE.MeshLambertMaterial;
			m.emissive.setRGB(1, 0.96, 0.9).multiplyScalar(p.flash * 0.012);
			if (m.transparent !== p.alpha < 1) (m.transparent = p.alpha < 1), (m.needsUpdate = true); // the shader has to be made again for it
			m.opacity = p.alpha;
		}
		camera.aspect = fw / fh;
		camera.position.set(0, OLHO, 0);
		camera.rotation.set(0, 0, 0);
		camera.setViewOffset(fw, fh, ox, oy - (PINTURA.horizonte - 0.5) * fh, W, H);
	}
}
function roda(agora: number) {
	requestAnimationFrame(roda);
	pinta(agora);
}

// ---- the choices ----
const MODOS: [Modo, string][] = [['provador', 'Provador'], ['lado', 'Lado a lado'], ['luta', 'Luta']];
const POSES: Record<string, string> = { pronto: 'Em guarda', arma: 'Preparar', golpe: 'Golpe', fim: 'Depois do golpe', defende: 'Defesa', gesto: 'Chamado', apanha: 'Apanhar', vence: 'Vitória' };
const botao = (t: string, id: string, f: () => void, on?: boolean, c = '') => {
	const e = Object.assign(document.createElement('button'), { textContent: t, onclick: f, className: c, id });
	if (on !== undefined) e.ariaPressed = String(on);
	return e;
};
const mini = (t: string, id: string, foto: string, f: () => void, on: boolean, c = '') => {
	const e = botao(t, id, f, on, `mini ${c}`);
	const [x, y, w, h] = (MINIS as Record<string, number[]>)[foto];
	const k = (h > w ? 84 : 64) / h;
	const quadro = Object.assign(document.createElement('span'), { className: 'foto' });
	Object.assign(quadro.style, { width: `${w * k}px`, height: `${h * k}px`, backgroundSize: `${FOLHA[0] * k}px auto`, backgroundPosition: `${-x * k}px ${-y * k}px` });
	e.prepend(quadro);
	return e;
};
const grupo = (titulo: string, ...x: HTMLElement[]) => {
	const nome = titulo.split(':')[0]; // what comes after changes with the choices
	const f = document.createElement('fieldset');
	const d = Object.assign(document.createElement('div'), { className: 'fila' });
	d.dataset.fila = nome;
	d.append(...x);
	if (titulo) f.append(Object.assign(document.createElement('legend'), { textContent: titulo }));
	else (f.ariaLabel = prateleira), (d.dataset.fila = prateleira);
	f.append(d);
	return f;
};
/** Which weapons are on show. */
const estante = (k: string) => Object.entries(GRUPOS).find(([, l]) => (l as string[]).includes(k))![0];
let prateleira = '';
/** Outfits worn before stay ready, up to this many: each one takes some twenty megabytes of the graphics card. */
const GUARDA = 9;
function arruma(precisa: [Heroi, string][]) {
	for (const [q, t] of precisa) { // the ones of now go to the end of the line
		const k = `${q}/${t}`;
		const b = prontos.get(k);
		if (b) prontos.delete(k), prontos.set(k, b);
	}
	for (const [k, b] of prontos) {
		if (prontos.size <= Math.max(GUARDA, precisa.length)) break;
		const e = estado.get(b)!;
		sombras.remove(e.sombra, ...e.pes.map(([, m]) => m));
		estado.delete(b);
		prontos.delete(k);
		vestidos.delete(k);
		b.larga();
	}
}
const TIPO: Record<string, string> = { partida: 'a que já vem com a pessoa', leve: 'leve', media: 'média', pesada: 'pesada', reliquia: 'relíquia' };
let pedido = 0;
/** Something was chosen: what is needed is fetched, put on, and shown. */
async function muda(f?: () => void) {
	f?.();
	const vez = ++pedido;
	const precisa: [Heroi, string][] = modo === 'luta' ? Object.values(trio()).map((k) => [k, escolha[k].traje]) : modo === 'lado' ? Object.keys(GENTE[eu].trajes).map((t) => [eu, t]) : [[eu, escolha[eu].traje]];
	if (precisa.some(([q, t]) => !prontos.has(`${q}/${t}`))) $('aviso').hidden = false;
	barra();
	const veio = await Promise.allSettled(precisa.map(([q, t]) => veste(q, t)));
	veio.forEach((v, i) => (v.status === 'fulfilled' ? equipa(v.value) : vestidos.delete(precisa[i].join('/')))); // asked for again the next time
	if (vez !== pedido) return;
	arruma(precisa);
	const falhou = veio.some((v) => v.status === 'rejected');
	$('aviso').textContent = falhou ? 'Não deu para carregar. Toque de novo para tentar.' : 'Vestindo';
	$('aviso').hidden = !falhou;
	$('dica').hidden = sabe || modo !== 'provador' || falhou;
}
/** On a narrow screen a row goes to what is chosen in it, when the page opens and when the person changes. */
let mostra = true;
function barra() {
	const foco = document.activeElement?.id;
	const rolado = new Map([...document.querySelectorAll<HTMLElement>('[data-fila], #acoes, #painel')].map((e) => [e.dataset.fila ?? e.id, [e.scrollLeft, e.scrollTop]]));
	const e = escolha[eu];
	const g = GENTE[eu];
	const duas = !!arma(eu).duas;
	$('modos').replaceChildren(...MODOS.map(([k, n]) => botao(n, `modo-${k}`, () => muda(() => { modo = k; zera(); }), modo === k)));
	$('painel').replaceChildren(
		grupo(`Personagem: ${g.classe}, do povo dos ${g.povo}`, ...HEROIS.map((k) => mini(GENTE[k].nome, `quem-${k}`, `rosto-${k}`, () => muda(() => { eu = k; prateleira = estante(escolha[k].arma); mostra = true; zera(); }), eu === k))),
		grupo(`Armadura: ${TIPO[g.trajes[e.traje].tipo]}`, ...Object.entries(g.trajes as Record<string, { nome: string; arquivo: string }>).map(([k, t]) => mini(t.nome, `traje-${k}`, `traje-${t.arquivo}`, () => muda(() => (e.traje = k)), e.traje === k, 'alto'))),
		grupo(`Arma: ${arma(eu).nome}${arma(eu).novo ? ', ideia nova para o jogo' : ''}`, ...Object.keys(GRUPOS).map((n) => botao(n, `grupo-${n}`, () => { prateleira = n; barra(); }, prateleira === n, 'aba'))),
		grupo('', ...GRUPOS[prateleira as keyof typeof GRUPOS].map((k) => mini(ARMAS[k as keyof typeof ARMAS].nome, `arma-${k}`, `arma-${k}`, () => muda(() => (e.arma = k)), e.arma === k))),
		grupo(duas ? 'Escudo (só com arma de uma mão)' : 'Escudo', botao('Nenhum', 'escudo-nada', () => muda(() => (e.escudo = null)), duas || !e.escudo, 'mini nada'), ...Object.entries(ESCUDOS).map(([k, x]) => Object.assign(mini(x.nome, `escudo-${k}`, `arma-${k}`, () => muda(() => (e.escudo = k)), !duas && e.escudo === k), { disabled: duas }))),
		grupo('Cabeça', botao('Nada', 'elmo-nada', () => muda(() => (e.elmo = null)), !e.elmo, 'mini nada'), ...Object.entries(g.elmos).map(([k, n]) => mini(n as string, `elmo-${k}`, `elmo-${eu}-${k}`, () => muda(() => (e.elmo = k)), e.elmo === k))),
		...(modo === 'luta' ? [grupo('Movimento', ...([['chave', 'Só as poses'], ['passagem', 'Com passagem'], ['continuo', 'Contínuo']] as const).map(([k, n]) => botao(n, `jeito-${k}`, () => { jeito = k; barra(); }, jeito === k)))] : [])
	);
	$('acoes').replaceChildren(...(modo === 'luta'
		? [botao('Luta inteira', 'luta-toda', luta, undefined, 'forte'), ...Object.entries(CENAS).map(([k, [n]]) => botao(n, `cena-${k}`, () => faz(k))), Object.assign(botao(passo === 1 ? '1×' : passo === 0.5 ? '½×' : '⅕×', 'ritmo', () => { passo = passo === 1 ? 0.5 : passo === 0.5 ? 0.2 : 1; barra(); }), { ariaLabel: 'Velocidade', title: 'Velocidade' })]
		: NOMES.map((k) => botao(POSES[k], `pose-${k}`, () => { pose = k; barra(); }, pose === k))));
	$('dica').hidden = sabe || modo !== 'provador' || !$('aviso').hidden;
	fundo.style.filter = modo === 'luta' ? '' : 'blur(5px) brightness(0.8)';
	for (const e of document.querySelectorAll<HTMLElement>('[data-fila], #acoes, #painel')) [e.scrollLeft, e.scrollTop] = rolado.get(e.dataset.fila ?? e.id) ?? [0, 0];
	if (mostra) for (const f of document.querySelectorAll<HTMLElement>('[data-fila]')) {
		const b = f.querySelector<HTMLElement>('[aria-pressed=true]');
		if (b) f.scrollLeft = b.offsetLeft + b.offsetWidth / 2 - f.clientWidth / 2;
	}
	mostra = false;
	if (foco) document.getElementById(foco)?.focus({ preventScroll: true });
}

/** A sheet of moments of a scene, one every so often, for an examination: it runs the page's clock by itself. */
function folha(qual: string, de: number, cada: number, n: number, colunas: number, largura: number) {
	const { W, H, fw, fh, ox, oy } = quadro;
	const alto = (largura * H) / W;
	const c = Object.assign(document.createElement('canvas'), { width: colunas * largura, height: Math.ceil(n / colunas) * alto, id: 'folha' });
	const g = c.getContext('2d')!;
	let t = performance.now();
	const anda = (ms: number) => { for (let x = 0; x < ms; x += 1000 / 60) pinta((t += 1000 / 60)); };
	if (qual === 'luta') luta(); else if (CENAS[qual]) faz(qual);
	anda(de + 17);
	for (let i = 0; i < n; i++) {
		g.save();
		g.translate((i % colunas) * largura, Math.floor(i / colunas) * alto);
		g.beginPath(); g.rect(0, 0, largura, alto); g.clip();
		g.scale(largura / W, largura / W);
		g.filter = fundo.style.filter || 'none';
		g.drawImage(fundo, -ox, -oy, fw, fh);
		g.filter = 'none';
		for (const c of efeitos.style.zIndex === '0' ? [efeitos, cena] : [cena, efeitos]) g.drawImage(c, 0, 0, W, H);
		if (n > 1) (g.fillStyle = '#fff'), (g.font = '600 24px system-ui'), g.fillText(`${Math.round(de + i * cada)} ms`, 14, 32);
		g.restore();
		anda(cada);
	}
	document.getElementById('folha')?.remove();
	c.style.cssText = 'position:fixed;inset:0;width:100vw;height:auto;z-index:9;background:#000';
	document.body.append(c);
	return c;
}

for (const k of HEROIS) for (const [slot, lista] of [['traje', GENTE[k].trajes], ['arma', ARMAS], ['escudo', ESCUDOS], ['elmo', GENTE[k].elmos]] as [keyof (typeof escolha)[Heroi], object][]) {
	const v = busca.get(k === eu ? slot : `${k}-${slot}`); // ?quem=cavaleiro&traje=placas&arma=malho&feiticeira-traje=casca, for tools and links
	if (v && v in lista) escolha[k][slot] = v as never;
}
prateleira = estante(escolha[eu].arma);
if (busca.has('jeito')) jeito = busca.get('jeito') as typeof jeito;
mede();
await muda();
Object.assign(window, { oficina: { folha, anim, faz, luta, pinta, estado, escolha, muda, triangulos: () => renderer.info.render.triangles } });
const lista = busca.get('folha')?.split(','); // ?folha=luta,400,0,1,1,1280&nome=x.jpg for tools
if (lista) {
	await fundo.decode();
	const c = folha(lista[0], ...(lista.slice(1).map(Number) as [number, number, number, number, number]));
	if (busca.has('nome')) c.toBlob(async (b) => { await fetch(`/${busca.get('nome')}`, { method: 'POST', body: b }); await fetch('/_fim', { method: 'POST' }); }, 'image/jpeg', 0.92);
}
document.documentElement.dataset.pronto = '1';
setTimeout(aprende, 4000);
requestAnimationFrame(roda);
