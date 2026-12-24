// Brings ahead of time what a fight will need, while the company walks: its three figures, what
// they hold, and whoever they are about to meet. A fight then opens at once.
import { luta } from '../graficos.svelte';
import type { FoeCard, Hero } from '../types';
import { congelado, modelo, vesteHeroi } from './quem';

let last = '';
const idle = (f: () => void) => ('requestIdleCallback' in window ? requestIdleCallback(f, { timeout: 4000 }) : setTimeout(f, 700));

export function espera(heroes: Hero[], foes: FoeCard[] = []) {
	if (luta() === 'parada' || document.hidden) return;
	const dressed = heroes.map(vesteHeroi);
	const beasts = foes.map((f) => f.def).filter((d) => !congelado(d) && modelo(d));
	const key = JSON.stringify([dressed, beasts]);
	if (key === last) return;
	last = key;
	idle(() => {
		// The stage itself first: it is what takes the longest to read.
		Promise.all([import('./carrega'), import('./cena'), import('./boneco'), import('./luz')]).then(
			([c]) => {
				for (const v of dressed) c.antes(v);
				for (const id of beasts) c.molde(id).catch(() => {});
			},
			() => (last = '')
		);
	});
}

/** A creature's model, before it steps in; or its picture, for who sees still ones. */
export async function chega(modelId: string, picture?: string): Promise<void> {
	if (luta() !== 'parada' && modelo(modelId)) {
		const c = await import('./carrega');
		await c.molde(modelId).catch(() => {});
		return;
	}
	if (!picture) return;
	const i = new Image();
	i.src = picture;
	await i.decode().catch(() => {});
}
