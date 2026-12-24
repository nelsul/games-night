// A character that is always the same person: painted whole in each outfit, with what covers the head, gloves, boots and
// weapon on top. Gives a sheet of eight poses like the ones the game already has.
import type { Folha } from '../../jogo-antes/codigo/art/poses';

export type Quem = 'feiticeira' | 'cavaleiro';
export type Visual = { quem: Quem; traje: 'a' | 'b'; elmo: boolean; luvas: boolean; botas: boolean; armas: string[] };
export const FIXOS: Record<Quem, { nome: string; trajes: Record<'a' | 'b', string>; elmo: string; armas: Record<string, string>; altura: number }> = {
	feiticeira: { nome: 'Feiticeira', trajes: { a: 'Casaco de viagem', b: 'Manto do Bosque' }, elmo: 'Chapéu', armas: { cajado: 'Cajado' }, altura: 0.97 },
	cavaleiro: { nome: 'Cavaleiro', trajes: { a: 'Malha e tabardo', b: 'Armadura de placas' }, elmo: 'Elmo', armas: { espada: 'Espada', escudo: 'Escudo' }, altura: 0.95 }
};
const LADO = ['luvas', 'botas', 'elmo'] as const; // the order of the masks' channels

const folhas = new Map<Quem, Promise<Folha>>();
const imagens = new Map<string, Promise<Uint8ClampedArray>>();
const mapa = (q: Quem) => {
	if (!folhas.has(q)) folhas.set(q, fetch(`fixos/${q}/folha.json`).then((r) => r.json()));
	return folhas.get(q)!;
};
const pixels = (q: Quem, n: string, f: Folha) => {
	const src = `fixos/${q}/${n}.webp`;
	if (!imagens.has(src))
		imagens.set(src, (async () => {
			const i = Object.assign(new Image(), { src });
			await i.decode();
			const c = Object.assign(document.createElement('canvas'), { width: f.w, height: f.h });
			const g = c.getContext('2d', { willReadFrequently: true })!;
			g.drawImage(i, 0, 0);
			return g.getImageData(0, 0, f.w, f.h).data;
		})());
	return imagens.get(src)!;
};

export async function montaFixo(v: Visual): Promise<{ folha: Folha; canvas: HTMLCanvasElement; ms: number }> {
	const f = await mapa(v.quem);
	const usa = LADO.filter((k) => v[k]);
	const armas = Object.keys(FIXOS[v.quem].armas).filter((a) => v.armas.includes(a));
	const [base, tira, cobre, remendo, longe, mao, pecas, objetos] = await Promise.all([
		pixels(v.quem, v.traje, f), pixels(v.quem, `${v.traje}-tira`, f), pixels(v.quem, `${v.traje}-cobre`, f), pixels(v.quem, `${v.traje}-remendo`, f), pixels(v.quem, 'longe', f), pixels(v.quem, 'mao', f),
		Promise.all(['botas', 'elmo', 'luvas'].filter((k) => v[k as 'botas']).map((k) => pixels(v.quem, k, f))), Promise.all(armas.map((a) => pixels(v.quem, a, f)))
	]);
	const canais = usa.map((k) => LADO.indexOf(k));
	const ordem = ['botas', 'elmo', 'luvas'].filter((k) => v[k as 'botas']).map((k) => LADO.indexOf(k as 'botas'));
	/** Which channel of how far things are belongs to each weapon. */
	const fundo = armas.map((a) => (a === 'espada' ? 2 : 1));
	const from = performance.now();
	const canvas = Object.assign(document.createElement('canvas'), { width: f.w, height: f.h });
	const g = canvas.getContext('2d')!;
	const out = g.createImageData(f.w, f.h);
	const o = out.data;
	const punho = v.traje === 'b' ? 1 : 0;
	for (const [bx, by, bw, bh] of Object.values(f.poses))
		for (let y = by; y < by + bh; y++)
			for (let i = (y * f.w + bx) * 4, end = i + bw * 4; i < end; i += 4) {
				// The person, without what a piece hides, and the pieces over it.
				// 255 in the mask: there it is taken away. 128: it takes the color of the clothes around it.
				let fora = 0;
				for (const c of canais) if (tira[i + c] > fora) fora = tira[i + c];
				const de = fora === 128 ? remendo : base;
				let a = fora > 128 ? 0 : de[i + 3] / 255;
				let [r, gr, b] = [de[i] * a, de[i + 1] * a, de[i + 2] * a];
				for (let k = 0; k < pecas.length; k++) {
					const p = pecas[k];
					if (!p[i + 3]) continue;
					const A = (p[i + 3] / 255) * (1 - cobre[i + ordem[k]] / 255);
					r = p[i] * A + r * (1 - A);
					gr = p[i + 1] * A + gr * (1 - A);
					b = p[i + 2] * A + b * (1 - A);
					a = A + a * (1 - A);
				}
				// What is held: in front or behind by how far it is, and always inside the fist.
				let tem = false;
				for (const p of objetos) if (p[i + 3]) tem = true;
				if (tem) {
					const fecha = mao[i + (v.luvas ? 2 : punho)] > 127;
					const z = objetos.map((_, k) => (fecha && a > 0.3 ? longe[i] - 1 : v.quem === 'feiticeira' ? 256 : longe[i + fundo[k]]));
					const fila = objetos.map((_, k) => k).sort((p, q) => z[p] - z[q]);
					let [R, G, B, T] = [0, 0, 0, 0];
					const poe = (cr: number, cg: number, cb: number, A: number) => ((R = cr + R * (1 - A)), (G = cg + G * (1 - A)), (B = cb + B * (1 - A)), (T = A + T * (1 - A)));
					let corpo = false;
					for (const k of fila) {
						if (!corpo && z[k] >= longe[i]) poe(r, gr, b, a), (corpo = true);
						const A = objetos[k][i + 3] / 255;
						if (A) poe(objetos[k][i] * A, objetos[k][i + 1] * A, objetos[k][i + 2] * A, A);
					}
					if (!corpo) poe(r, gr, b, a);
					[r, gr, b, a] = [R, G, B, T];
				}
				if (!a) continue;
				o[i] = r / a;
				o[i + 1] = gr / a;
				o[i + 2] = b / a;
				o[i + 3] = a * 255;
			}
	g.putImageData(out, 0, 0);
	return { folha: f, canvas, ms: performance.now() - from };
}
