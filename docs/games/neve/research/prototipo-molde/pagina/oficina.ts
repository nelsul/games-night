// The workshop: a hero put together from painted pieces, moved by the very code that moves the fights of the game today.
import { Animador, utensilios } from '../../jogo-antes/codigo/animacao/animador';
import { corpo } from '../../jogo-antes/codigo/animacao/corpos';
import { Malha, read, RETO, type Pintura, type Recorte } from '../../jogo-antes/codigo/animacao/malha';
import { CHEGA, type Nome } from '../../jogo-antes/codigo/animacao/movimentos';
import type { Folha, Quadro } from '../../jogo-antes/codigo/art/poses';
import { FIXOS, montaFixo, type Quem, type Visual } from './fixo';
import { CORES, monta, PELES, QUADROS, type Traje } from './monta';

const $ = (id: string) => document.getElementById(id)!;
const usa: Traje = { corpo: 'f', roupa: 'manto', rosto: 'moca', pele: 'clara', cabelo: 'rabo', cor: 'ruivo', espada: true, escudo: true };
let altura = 1;
const palco = $('palco');
// Asked for first, so that the last frame stays on the canvas while the page sleeps.
($('luta') as HTMLCanvasElement).getContext('webgl2', { premultipliedAlpha: true, antialias: true, powerPreference: 'low-power', preserveDrawingBuffer: true });
const m = new Malha($('luta') as HTMLCanvasElement);
const kit = utensilios(m);
const anim = new Animador();
anim.on = true;
const quieto = matchMedia('(prefers-reduced-motion: reduce)').matches;

/** On stage: the two who are always the same, or the one put together from pieces; and the wolf. */
type Key = Quem | 'heroi' | 'lobo';
interface Boneco { key: Key; id: string; folha: Folha; tex: Pintura; sombra: HTMLElement; tempo?: string }
const sombra = () => palco.insertBefore(Object.assign(document.createElement('div'), { className: 'sombra' }), $('luta'));
const antigas = (await (await fetch('cena/poses.json')).json()) as Record<'bento' | 'lobo', Folha>;
const [bento, lobo] = await Promise.all([m.load('cena/heroi-bento.webp'), m.load('cena/inimigo-lobo_claro.webp')]);
const quem: Partial<Record<Key, Boneco>> = { lobo: { key: 'lobo', id: 'lobo_claro', folha: antigas.lobo, tex: lobo, sombra: sombra() } };
type Pronto = { folha: Folha; tex: Pintura; canvas: HTMLCanvasElement };
const novo: Partial<Record<Key, Pronto>> = {};
let modo: 'fixos' | 'criador' = 'fixos';
/** Whose clothes the panel changes, and who acts. */
let eu: Quem = 'feiticeira';
const vestem: Record<Quem, Visual> = {
	feiticeira: { quem: 'feiticeira', traje: 'b', elmo: true, luvas: true, botas: true, armas: ['cajado'] },
	cavaleiro: { quem: 'cavaleiro', traje: 'a', elmo: false, luvas: true, botas: true, armas: ['espada', 'escudo'] }
};
const atua = (): Key => (modo === 'fixos' ? eu : 'heroi');
let hoje = false;
let poses = false;

// ---- dressing ----
const gl = m as unknown as { texture(c: TexImageSource): WebGLTexture; gl: WebGL2RenderingContext };
const vez: Partial<Record<Key, number>> = {};
let feitos = 0;
async function pinta(key: Key, faz: () => Promise<{ folha: Folha; canvas: HTMLCanvasElement; ms: number }>) {
	const minha = (vez[key] = (vez[key] ?? 0) + 1);
	const { folha, canvas, ms } = await faz();
	if (minha !== vez[key]) return;
	// Straight from the canvas to the graphics chip: no picture is written and read again on the way.
	const velha = novo[key]?.tex;
	novo[key] = { folha, canvas, tex: { tex: gl.texture(canvas), ...read(canvas as unknown as HTMLImageElement) } };
	poe();
	if (velha) gl.gl.deleteTexture(velha.tex);
	mostra();
	Object.assign(window, { oficina: { usa, vestem, veste, visual, troca, faz: faz_, luta, novo, ms, anim, congela, solta: () => (preso = null) } });
	document.documentElement.dataset.pronto = String(++feitos);
}
async function veste(o: Partial<Traje> = {}) {
	Object.assign(usa, o);
	barra();
	await pinta('heroi', () => monta(usa));
}
async function visual(q: Quem, o: Partial<Visual> = {}) {
	Object.assign(vestem[q], o);
	barra();
	await pinta(q, () => montaFixo(vestem[q]));
}
/** Between the two who are always the same and the one put together from pieces. */
async function troca(para: typeof modo) {
	modo = para;
	fila = [];
	anim.clear();
	hoje = false;
	poe();
	barra();
	$('aviso').hidden = modo === 'fixos' ? !!novo.feiticeira && !!novo.cavaleiro : !!novo.heroi;
	if (modo === 'criador' && !novo.heroi) await veste();
	if (modo === 'fixos') await Promise.all((['cavaleiro', 'feiticeira'] as const).filter((q) => !novo[q]).map((q) => visual(q)));
	$('aviso').hidden = true;
	mostra();
}
function poe() {
	for (const key of ['feiticeira', 'cavaleiro', 'heroi'] as const) {
		const n = novo[key];
		if (!n || (key === 'heroi') !== (modo === 'criador')) {
			quem[key]?.sombra.remove();
			delete quem[key];
			continue;
		}
		const s = quem[key]?.sombra ?? sombra();
		quem[key] = hoje && key === atua() ? { key, id: 'bento', folha: antigas.bento, tex: bento, sombra: s, tempo: 'hoje' } : { key, id: 'bento', folha: n.folha, tex: n.tex, sombra: s };
	}
}

// ---- the fight ----
let fila: [number, () => void][] = [];
let relogio = 0;
let passo = 1;
const depois = (ms: number, f: () => void) => fila.push([relogio + ms, f]);
const bate = (a: Key, b: Key, at: number, nome: Nome, como: Nome, forte = false) => {
	depois(at, () => anim.play(a, nome, b));
	depois(at + CHEGA[nome as keyof typeof CHEGA], () => (anim.play(b, como), anim.land(b, forte ? 1 : 0.5, forte, como === 'segura' ? '' : 'corte')));
};
/** Light out of the staff, from where she stands. */
const lanca = (a: Key, at: number, como: Nome = 'dano', forte = false) => {
	depois(at, () => (anim.play(a, 'tiro', 'lobo'), anim.shoot('arcano', a, 'lobo', 190, CHEGA.tiro - 190)));
	depois(at + CHEGA.tiro, () => (anim.play('lobo', como), anim.land('lobo', forte ? 1 : 0.5, forte, 'arcano')));
};
const ataca = (a: Key, at: number, como: Nome = 'dano', forte = false) => (a === 'feiticeira' && !hoje ? lanca(a, at, como, forte) : bate(a, 'lobo', at, 'golpe', como, forte));
const CENAS: Record<string, [string, () => void]> = {
	atacar: ['Atacar', () => ataca(atua(), 0)],
	defender: ['Defender', () => { anim.play('lobo', 'prepara'); depois(250, () => anim.play(atua(), 'guarda')); bate('lobo', atua(), 750, 'bote', 'segura'); }],
	apanhar: ['Apanhar', () => { anim.play('lobo', 'prepara'); bate('lobo', atua(), 700, 'bote', 'perfeito', true); }],
	chamar: ['Chamar', () => anim.play(atua(), 'gesto')],
	vencer: ['Vencer', () => { const todos = modo === 'fixos' ? (['cavaleiro', 'feiticeira'] as Key[]) : [atua()]; for (const q of todos) anim.play(q, 'vence'); depois(2600, () => { for (const q of todos) anim.play(q, 'desiste'); }); }]
};
const faz_ = (k: string) => { fila = []; anim.clear(); CENAS[k][1](); };
function luta() {
	fila = [];
	anim.clear();
	const [a, b]: [Key, Key] = modo === 'fixos' ? ['cavaleiro', 'feiticeira'] : ['heroi', 'heroi'];
	ataca(a, 200);
	depois(1500, () => anim.play('lobo', 'prepara'));
	depois(1900, () => anim.play(a, 'guarda'));
	bate('lobo', a, 2350, 'bote', 'segura');
	ataca(b, 3700);
	depois(5000, () => anim.play('lobo', 'prepara'));
	bate('lobo', b, 5900, 'bote', 'perfeito', true);
	depois(7300, () => anim.play(a, 'gesto'));
	ataca(b, 8400, 'some', true);
	depois(9700, () => { for (const q of new Set([a, b])) anim.play(q, 'vence'); });
	depois(12400, () => { for (const q of new Set([a, b])) anim.play(q, 'desiste'); anim.play('lobo', 'surge'); });
}

// ---- the stage ----
const onda = (t: number, pace: number, phase = 0) => Math.sin((t * 2 * Math.PI) / pace + phase);
let ultimo = 0;
let tranco: { at: number; k: number } | null = null;
let preso: { quadro?: Quadro; quadros?: Partial<Record<Key, Quadro>>; lobo?: Quadro } | null = null;
/** Holds a pose, for photographs. */
const congela = (q: Quadro | Partial<Record<Key, Quadro>>, l?: Quadro) => { fila = []; anim.clear(); preso = typeof q === 'string' ? { quadro: q, lobo: l } : { quadros: q, lobo: l }; };
function desenha(agora: number) {
	requestAnimationFrame(desenha);
	const dt = Math.min(agora - ultimo, 50) * passo;
	ultimo = agora;
	relogio += dt;
	const prontos = fila.filter(([at]) => at <= relogio);
	fila = fila.filter(([at]) => at > relogio);
	for (const [, f] of prontos) f();
	anim.tick(dt);
	if (poses) return;
	const [W, H, t] = [palco.clientWidth, palco.clientHeight, quieto || preso ? 0 : agora / 1000];
	m.begin(W, H);
	const dois = modo === 'fixos';
	const tall = Math.min(H * 0.63, W * (dois ? 0.385 : 0.45));
	const y = H * 0.5 + tall * 0.62;
	/** Where each one stands, in heights from the middle: across, and nearer to us. */
	const LUGAR: Record<Key, [number, number]> = { lobo: [dois ? 0.93 : 0.68, 0.02], heroi: [-0.66, 0], cavaleiro: [0.03, 0.05], feiticeira: [-0.84, -0.05] };
	const gente = [quem.lobo, quem.feiticeira, quem.cavaleiro, quem.heroi].filter((b): b is Boneco => !!b);
	for (const b of gente) {
		const fera = b.key === 'lobo';
		const h = fera ? tall * 0.72 : b.tempo ? tall : b.key === 'heroi' ? tall * altura : tall * FIXOS[b.key as Quem].altura;
		const q = b.folha.poses.golpe!;
		const [x, z] = LUGAR[b.key];
		anim.places.set(b.key, { x: W / 2 + x * tall, y: y + z * tall, w: h * (fera ? 1.2 : 0.62), h, dir: fera ? -1 : 1, reach: ((fera ? q[4] : q[2] - q[4]) * h) / b.folha.tall + tall * (fera ? 0.1 : 0.24), colors: b.tex.colors });
	}
	const linha: { z: number; f: () => void }[] = [];
	for (const b of gente) {
		const at = anim.places.get(b.key)!;
		const p = anim.pose(b.key);
		const c = corpo(b.key === 'lobo' ? 'inimigo' : 'heroi', b.id);
		const fase = b.key === 'lobo' ? 2.1 : 0;
		const breath = onda(t, c.pace, fase);
		const slow = onda(t, c.pace * 2.3, fase);
		let want: Quadro = (b.key === 'lobo' ? preso?.lobo : preso && 'quadros' in preso ? preso.quadros![b.key] : preso?.quadro) ?? p.quadro ?? 'pronto';
		if (!b.folha.poses[want] && want === 'mira') want = 'arma';
		const [px, py, pw, ph, ax, above] = b.folha.poses[want] ?? b.folha.poses.pronto!;
		const k = at.h / b.folha.tall;
		const base = (ph + above) / ph;
		const piece: Recorte = { uv: [px / b.folha.w, py / b.folha.h, pw / b.folha.w, ph / b.folha.h], base, top: base - b.folha.tall / ph, mid: ax / pw };
		const dobra = { ...RETO, dir: at.dir, sx: 2 - p.sy, sy: p.sy, lean: p.lean + slow * 0.007 * (c.sway ?? 0) * (p.away ? 0.3 : 1), breath: breath * (c.breath ?? 0), wind: (c.wind ?? 0.4) * p.wind, tail: c.tail ?? 0, nod: slow * (c.nod ?? 0), flash: p.flash, alpha: p.alpha };
		const [x, yy] = [at.x - ax * k + p.dx + Math.sin(t * 95) * p.shake * 1.6, at.y - (ph + above) * k + p.dy - p.up];
		linha.push({ z: p.away ? 9 : at.y / 1e4, f: () => m.draw(b.tex, x, yy, pw * k, ph * k, dobra, t, piece) });
		const larga = at.h * (b.key === 'lobo' ? 0.98 : 0.62);
		Object.assign(b.sombra.style, { width: `${larga}px`, height: `${larga * 0.16}px`, translate: `${at.x + p.dx - larga / 2}px ${at.y + p.dy - larga * 0.075}px`, scale: `${Math.max(0.5, 1 - p.up / (at.h * 0.5))}`, opacity: `${p.alpha}` });
	}
	for (const l of linha.sort((a, b) => a.z - b.z)) l.f();
	anim.drawRest(m, kit);
	const j = anim.jolted();
	if (j) tranco = { at: agora, k: j.shake };
	const s = tranco ? (agora - tranco.at) / 380 : 1;
	palco.style.translate = s < 1 && !quieto ? `${Math.sin(s * 34) * tranco!.k * (1 - s) ** 2}px ${Math.cos(s * 27) * tranco!.k * 0.6 * (1 - s) ** 2}px` : '';
}

// ---- the eight poses, over those of today ----
const fotos: [string, () => [CanvasImageSource, Folha] | undefined][] = [];
const img = (src: string) => Object.assign(new Image(), { src });
const bentoImg = img('cena/heroi-bento.webp');
await bentoImg.decode();
fotos.push(['Feiticeira', () => modo === 'fixos' ? novo.feiticeira && [novo.feiticeira.canvas, novo.feiticeira.folha] : undefined], ['Cavaleiro', () => modo === 'fixos' ? novo.cavaleiro && [novo.cavaleiro.canvas, novo.cavaleiro.folha] : undefined], ['Montado por peças', () => modo === 'criador' ? novo.heroi && [novo.heroi.canvas, novo.heroi.folha] : undefined], ['Bento pintado inteiro, como é no jogo hoje', () => [bentoImg, antigas.bento]]);
function mostra() {
	$('folha').hidden = !poses;
	$('luta').style.visibility = poses ? 'hidden' : '';
	if (!poses) return;
	const parts: Node[] = [];
	for (const [titulo, f] of fotos) {
		const got = f();
		if (!got) continue;
		parts.push(Object.assign(document.createElement('h2'), { textContent: titulo }));
		for (const [q, nome] of QUADROS) {
			const [pic, folha] = got;
			const [x, y, w, h, ax, above] = folha.poses[q]!;
			const c = Object.assign(document.createElement('canvas'), { width: 500, height: 560 });
			const k = 370 / folha.tall;
			const g = c.getContext('2d')!;
			g.imageSmoothingQuality = 'high';
			g.drawImage(pic, x, y, w, h, 236 - ((ax + w / 2) / 2) * k, 526 - (h + above) * k, w * k, h * k);
			const fig = document.createElement('figure');
			fig.append(c, Object.assign(document.createElement('figcaption'), { textContent: nome }));
			parts.push(fig);
		}
	}
	$('folha').replaceChildren(...parts);
}

// ---- the choices ----
const OPCOES = {
	corpo: ['Corpo', { m: 'Homem', f: 'Mulher' }],
	rosto: ['Rosto', { cabeca: 'Rapaz', moca: 'Moça', velho: 'Veterano' }],
	pele: ['Pele', PELES],
	cabelo: ['Cabelo', { curto: 'Curto', cacheado: 'Cacheado', solto: 'Solto', rabo: 'Rabo de cavalo', careca: 'Careca' }],
	cor: ['Cor do cabelo', CORES],
	roupa: ['Roupa', { tunica: 'Túnica', cavaleiro: 'Armadura', manto: 'Casaco de mago' }]
} as const;
const NOMES: Record<string, string> = { brumeira: 'dos Brumeiros' };
function sorteia() {
	const o: Record<string, string> = {};
	for (const [k, [, lista]] of Object.entries(OPCOES)) {
		const todos = Object.keys(lista);
		o[k] = todos[Math.floor(Math.random() * todos.length)];
	}
	altura = 0.93 + Math.random() * 0.13;
	veste(o as Partial<Traje>);
}
const botao = (t: string | Node, f: () => void, on?: boolean, c = '', label = '') => {
	const e = document.createElement('button');
	e.append(t);
	e.onclick = f;
	e.className = c;
	if (on !== undefined) e.ariaPressed = String(on);
	if (label) e.ariaLabel = e.title = label;
	return e;
};
function barra() {
	const trava = (e: HTMLButtonElement, off: boolean) => ((e.disabled = off), e);
	const linha = (titulo: string, ...x: Node[]) => {
		const f = document.createElement('fieldset');
		f.disabled = hoje;
		if (titulo) f.append(Object.assign(document.createElement('legend'), { textContent: titulo }));
		f.append(...x);
		return f;
	};
	const [foco, rolado, descido] = [document.activeElement?.id, $('acoes').scrollLeft, $('painel').scrollTop];
	const aba = linha('', ...([['fixos', 'Prontos'], ['criador', 'Por peças']] as const).map(([k, nome]) => Object.assign(botao(nome, () => troca(k), modo === k), { id: `modo-${k}` })));
	aba.disabled = false;
	aba.className = 'abas';
	const outros = modo === 'fixos' ? prontos() : pecas();
	$('painel').replaceChildren(aba, ...outros);
	/** The two who are always the same: whose turn it is, the outfit, and each piece on or off. */
	function prontos() {
		const [F, v] = [FIXOS[eu], vestem[eu]];
		const com = (id: string, e: HTMLButtonElement) => Object.assign(e, { id });
		const peca = (k: 'elmo' | 'luvas' | 'botas', nome: string) => com(k, botao(nome, () => visual(eu, { [k]: !v[k] }), v[k]));
		const quemE = linha('Personagem', ...(Object.keys(FIXOS) as Quem[]).map((q) => com(`quem-${q}`, botao(FIXOS[q].nome, () => ((eu = q), poe(), barra()), eu === q))));
		quemE.disabled = false;
		return [
			quemE,
			linha('Traje', ...(['a', 'b'] as const).map((k) => com(`traje-${k}`, botao(F.trajes[k], () => visual(eu, { traje: k }), v.traje === k)))),
			linha('Peças', peca('elmo', F.elmo), peca('luvas', eu === 'cavaleiro' ? 'Manoplas' : 'Luvas'), peca('botas', eu === 'cavaleiro' ? 'Grevas' : 'Botas')),
			linha('Na mão', ...Object.entries(F.armas).map(([k, nome]) => com(`arma-${k}`, botao(nome, () => visual(eu, { armas: v.armas.includes(k) ? v.armas.filter((a) => a !== k) : [...v.armas, k] }), v.armas.includes(k)))))
		];
	}
	function pecas() {
		const campos = Object.entries(OPCOES).map(([k, [titulo, lista]]) =>
			linha(titulo, ...Object.entries(lista).map(([v, nome]) => {
				const cor = nome.startsWith('#') && document.createElement('i');
				if (cor) cor.style.background = nome;
				const e = botao(cor || nome, () => veste({ [k]: v }), usa[k as keyof Traje] === v, cor ? 'cor' : '', cor ? `${titulo}: ${NOMES[v] ?? v}` : '');
				e.id = `${k}-${v}`;
				return e;
			}))
		);
		const regua = Object.assign(document.createElement('input'), { type: 'range', id: 'altura', min: '0.9', max: '1.08', step: '0.01', value: String(altura), ariaLabel: 'Altura' });
		regua.oninput = () => (altura = Number(regua.value));
		return [trava(Object.assign(botao('Sortear', sorteia, undefined, 'forte'), { id: 'sortear' }), hoje), ...campos, linha('Na mão', botao('Espada', () => veste({ espada: !usa.espada }), usa.espada), botao('Escudo', () => veste({ escudo: !usa.escudo }), usa.escudo)), linha('Altura', regua)];
	}
	$('acoes').replaceChildren(
		trava(botao('Luta', luta, undefined, 'forte'), poses), ...Object.entries(CENAS).map(([k, [n]]) => trava(botao(n, () => faz_(k)), poses)),
		trava(botao('Bento de hoje', () => { hoje = !hoje; poe(); barra(); }, hoje), poses), botao('As 8 poses', () => { poses = !poses; hoje = false; poe(); mostra(); barra(); }, poses),
		botao(passo === 1 ? '1×' : passo === 0.5 ? '½×' : '⅕×', () => { passo = passo === 1 ? 0.5 : passo === 0.5 ? 0.2 : 1; barra(); }, undefined, '', 'Velocidade'));
	$('acoes').scrollLeft = rolado;
	$('painel').scrollTop = descido;
	if (foco) document.getElementById(foco)?.focus();
}
await troca('fixos');
requestAnimationFrame(desenha);
