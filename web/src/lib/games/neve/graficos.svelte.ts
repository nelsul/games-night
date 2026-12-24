// How this person wants the game drawn, on this device: the fight and the map apart, each with
// an automatic choice that follows the profile's graphics setting and what the device can do.
import { feel, reducedMotion, richGraphics } from '$lib/feel.svelte';

/** Figures in 3D with everything · the same without shadows and with fewer dots · still pictures. */
export type Luta = 'auto' | 'completa' | 'leve' | 'parada';
/** The drawn board · a model of the land, seen from the south. */
export type Mapa = 'auto' | 'classico' | 'relevo';

const KEY = 'gn-neve-graficos';
const LUTAS: Luta[] = ['auto', 'completa', 'leve', 'parada'];
const MAPAS: Mapa[] = ['auto', 'classico', 'relevo'];

export const graficos = $state({
	luta: 'auto' as Luta,
	mapa: 'auto' as Mapa,
	/** The camera of the fight's scene goes along with the blows. */
	camera: true,
	/** The automatic choice was too much for this device: once, and it stays with the light one; twice,
	 *  with still pictures. Until the person asks for it again. */
	lutaLenta: 0,
	mapaLento: false
});

try {
	const kept = JSON.parse(localStorage.getItem(KEY) ?? '{}');
	if (LUTAS.includes(kept.luta)) graficos.luta = kept.luta;
	if (MAPAS.includes(kept.mapa)) graficos.mapa = kept.mapa;
	graficos.camera = kept.camera !== false;
	graficos.lutaLenta = [0, 1, 2].includes(kept.lutaLenta) ? kept.lutaLenta : 0;
	graficos.mapaLento = kept.mapaLento === true;
} catch {
	/* private mode or bad JSON: keep the defaults */
}

export function guarda(change: Partial<typeof graficos>) {
	Object.assign(graficos, change);
	try {
		localStorage.setItem(KEY, JSON.stringify(graficos));
	} catch {
		/* not saved; fine */
	}
}

/** Counts the person's own choices, so that a stage that gave up on 3D tries it again. */
export const pedido = $state({ luta: 0, mapa: 0 });
export function escolhe(change: { luta: Luta } | { mapa: Mapa }) {
	if ('luta' in change) {
		guarda({ ...change, lutaLenta: 0 });
		pedido.luta++;
	} else {
		guarda({ ...change, mapaLento: false });
		pedido.mapa++;
	}
}

let gl2: boolean | undefined;
/** Whether this device draws in 3D at all. */
export function tem3d(): boolean {
	if (gl2 === undefined) {
		try {
			const gl = document.createElement('canvas').getContext('webgl2');
			gl2 = !!gl;
			gl?.getExtension('WEBGL_lose_context')?.loseContext(); // only asked, not kept
		} catch {
			gl2 = false;
		}
	}
	return gl2;
}

type Drawn = Exclude<Luta, 'auto'>;
/** What the automatic choice gives, whatever is chosen now. */
export const lutaAuto = (): Drawn => (feel.graphics === 'leve' || graficos.lutaLenta > 1 || !tem3d() ? 'parada' : !graficos.lutaLenta && richGraphics() ? 'completa' : 'leve');
export const mapaAuto = (): Exclude<Mapa, 'auto'> => (!graficos.mapaLento && richGraphics() ? 'relevo' : 'classico');

/** The fight as it is drawn now. Whoever asked for less motion gets still pictures. */
export const luta = (): Drawn => (reducedMotion || !tem3d() ? 'parada' : graficos.luta === 'auto' ? lutaAuto() : graficos.luta);
/** The map as it is drawn now. */
export const mapa = (): Exclude<Mapa, 'auto'> => (graficos.mapa === 'auto' ? mapaAuto() : graficos.mapa);

/** Is told how long each frame took, of those that should come one after the other, and says
 *  once if they come too slowly. */
export function vigia(slow: () => void) {
	let n = 0;
	let sum = 0;
	return (ms: number) => {
		// A pause (another tab, a locked phone) isn't slowness.
		if (ms > 1000 || document.hidden) return void (n = sum = 0);
		n++;
		sum += ms;
		if (sum < 4000 || n < 10) return;
		if (sum / n > 40) slow();
		n = sum = 0;
	};
}
