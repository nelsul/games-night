// The painted pictures there are (figuras.json, written by docs/games/neve/arte/ferramentas/preparar.py).
// Whatever isn't listed keeps its drawing in code, so any mix of the two works.
import figuras from './figuras.json';

export interface Pintada {
	src: string;
	w: number;
	h: number;
	/** A figure's head: center x, center y and side, as parts of the picture's width. */
	face?: [number, number, number];
	/** The head again, as a small square picture of its own. */
	retrato?: string;
	/** Where the Bell hangs in the last scene: x and y of its beam and its width, as parts of the picture. */
	sino?: [number, number, number];
}

const all = figuras as unknown as Record<string, Pintada>;

/** The painted picture with this key ("heroi/bento", "item/mel_de_urze", "mapa/vila"), if there is one. */
export const pintada = (key: string): Pintada | undefined => all[key];
