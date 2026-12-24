// Puts a character together: painted pieces, one over another, into a sheet of eight poses like the ones the game already has.
import type { Folha, Quadro } from '../../jogo-antes/codigo/art/poses';

export type Traje = { corpo: 'm' | 'f'; roupa: 'tunica' | 'cavaleiro' | 'manto'; rosto: 'cabeca' | 'moca' | 'velho'; pele: keyof typeof PELES; cabelo: 'curto' | 'rabo' | 'cacheado' | 'solto' | 'careca'; cor: keyof typeof CORES; espada: boolean; escudo: boolean };
export const CORES = { palha: '#d9ba78', castanho: '#704634', preto: '#3b3843', ruivo: '#bd5c33', grisalho: '#b3ada6' };
export const PELES = { clara: '#fed8b3', dourada: '#eabb95', morena: '#cf9468', escura: '#93624a', brumeira: '#b6bdc2' };
/** Painted in one of the colors there are to choose from: chosen, the painting stays as it is. */
const NATURAL: Partial<Record<string, keyof typeof CORES>> = { curto: 'palha', rabo: 'castanho' };
/** Each outfit was painted over the clay of its own body; hairs painted straight on the bald head are as far as the head is. */
const LONGE: Record<string, string> = { cavaleiro: 'tunica', manto: 'tunica', 'cavaleiro-f': 'tunica-f', 'manto-f': 'tunica-f', moca: 'cabeca', velho: 'cabeca', cacheado: 'cabeca', solto: 'cabeca' };

type Camada = { cor: Uint8ClampedArray; longe: Uint8ClampedArray };
const cache = new Map<string, Promise<Camada>>();
type Mapa = Folha & { tons: Record<string, [number, number, number]> };
let folha: Promise<Mapa> | undefined;
const marcas = new Map<string, Promise<Uint8ClampedArray>>();
const mapa = () => (folha ??= fetch('pecas/folha.json').then((r) => r.json()));

async function pixels(src: string, w: number, h: number) {
	const i = new Image();
	i.src = src;
	await i.decode();
	const c = document.createElement('canvas');
	[c.width, c.height] = [w, h];
	const g = c.getContext('2d', { willReadFrequently: true })!;
	g.imageSmoothingQuality = 'high';
	g.drawImage(i, 0, 0, w, h);
	return g.getImageData(0, 0, w, h).data;
}
/** A piece, and how far each of its points is. */
const camada = (n: string, f: Folha) => {
	if (!cache.has(n)) cache.set(n, Promise.all([pixels(`pecas/${n}.webp`, f.w, f.h), pixels(`pecas/${LONGE[n] ?? n}-longe.webp`, f.w, f.h)]).then(([cor, longe]) => ({ cor, longe })));
	return cache.get(n)!;
};
/** Where a piece has brows, or skin. */
const marca = (n: string, f: Folha) => {
	if (!marcas.has(n)) marcas.set(n, pixels(`pecas/${n}.webp`, f.w, f.h));
	return marcas.get(n)!;
};
const rgb = (hex: string) => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));

/** One sheet with everything he has on. Point by point, whoever is nearer goes on top. */
export async function monta(t: Traje): Promise<{ folha: Folha; canvas: HTMLCanvasElement; ms: number }> {
	const f = await mapa();
	/** Hair painted straight on the head falls over the shoulders. */
	const falls = LONGE[t.cabelo] === 'cabeca';
	const roupa = t.corpo === 'f' ? `${t.roupa}-f` : t.roupa;
	const nomes = [roupa, t.rosto, ...(t.cabelo === 'careca' ? [] : [t.cabelo]), ...(t.escudo ? ['escudo'] : []), ...(t.espada ? ['espada'] : [])];
	const [all, brows, mao, ...skins] = await Promise.all([Promise.all(nomes.map((n) => camada(n, f))), marca(`${t.rosto}-sobrancelha`, f), marca(`${roupa}-mao`, f), marca(`${roupa}-pele`, f), marca(`${t.rosto}-pele`, f)]);
	/** From the color each skin was painted in to the one chosen. */
	const tom = [roupa, t.rosto].map((n) => rgb(PELES[t.pele]).map((v, i) => v / f.tons[n][i]));
	const apaga = falls ? await marca(`${t.cabelo}-apaga`, f) : null;
	const from = performance.now();
	const canvas = document.createElement('canvas');
	[canvas.width, canvas.height] = [f.w, f.h];
	const g = canvas.getContext('2d')!;
	const out = g.createImageData(f.w, f.h);
	const o = out.data;
	const n = all.length;
	const hair = nomes.indexOf(t.cabelo);
	const held = n - Number(t.escudo) - Number(t.espada);
	const [hr, hg, hb] = f.tons[t.cabelo] ?? [255, 255, 255];
	const light = (hr * 0.3 + hg * 0.6 + hb * 0.1) / 255;
	const dye = NATURAL[t.cabelo] !== t.cor;
	const tinge = rgb(CORES[t.cor]);
	const near = new Float32Array(n);
	const who = new Int8Array(n);
	for (const [bx, by, bw, bh] of Object.values(f.poses))
		for (let y = by; y < by + bh; y++)
			for (let i = (y * f.w + bx) * 4, end = i + bw * 4; i < end; i += 4) {
				let c = 0;
				let head = 0;
				for (let k = 0; k < n; k++) {
					if (!all[k].cor[i + 3] || (k === 1 && apaga && apaga[i] > 127)) continue;
					// Clothes and hair were painted around the head: wherever there is some, it is in front of it.
					let z = all[k].longe[i];
					if (k === hair) z = Math.max(z + 6, head + 1, falls && all[0].cor[i + 3] ? all[0].longe[i] + 1 : 0);
					else if (k === 1 && all[0].cor[i + 3] > 40) z = Math.min(z, all[0].longe[i] - 1);
					if (k === 1) head = z;
					// The fists close over what they hold.
					if (k >= held && mao[i] > 127) z = Math.min(z, all[0].longe[i] - 1);
					let j = c++;
					for (; j && near[j - 1] > z; j--) (near[j] = near[j - 1]), (who[j] = who[j - 1]);
					near[j] = z;
					who[j] = k;
				}
				if (!c) continue;
				let [r, gr, b, a] = [0, 0, 0, 0];
				for (let j = 0; j < c; j++) {
					const k = who[j];
					const p = all[k].cor;
					let [R, G, B] = [p[i], p[i + 1], p[i + 2]];
					const A = p[i + 3] / 255;
					if (k === hair && dye) {
						const l = (R * 0.3 + G * 0.6 + B * 0.1) / 255 / light;
						const shine = Math.max(0, l - 1.12) * 90;
						[R, G, B] = tinge.map((v) => Math.min(255, v * Math.min(l, 1.35) + shine));
					} else if (k === 1 && brows[i]) {
						const l = Math.min(1.3, (R * 0.3 + G * 0.6 + B * 0.1) / 255 / 0.57) * 0.78;
						const w = brows[i] / 255;
						[R, G, B] = [R, G, B].map((v, q) => v + (Math.min(255, tinge[q] * l) - v) * w);
					}
					if (k < 2 && skins[k][i]) {
						const w = skins[k][i] / 255;
						const q = tom[k];
						R *= 1 + (q[0] - 1) * w;
						G *= 1 + (q[1] - 1) * w;
						B *= 1 + (q[2] - 1) * w;
					}
					r = R * A + r * (1 - A);
					gr = G * A + gr * (1 - A);
					b = B * A + b * (1 - A);
					a = A + a * (1 - A);
				}
				o[i] = r / a;
				o[i + 1] = gr / a;
				o[i + 2] = b / a;
				o[i + 3] = a * 255;
			}
	g.putImageData(out, 0, 0);
	return { folha: f, canvas, ms: performance.now() - from };
}
export const QUADROS: [Quadro, string][] = [['pronto', 'Em guarda'], ['arma', 'Arma o golpe'], ['golpe', 'Golpe'], ['fim', 'Fim do golpe'], ['defende', 'Defesa'], ['gesto', 'Chamado'], ['apanha', 'Apanha'], ['vence', 'Vitória']];
