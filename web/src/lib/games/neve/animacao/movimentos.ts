// The moves of a fight: what a body does from the moment one starts. A track is a list of
// marks, [milliseconds, value, how it gets there]. Lengths are in heights of the figure, and
// forward is where it faces, so the same move serves a hero and a creature.

import type { Quadro } from '../figuras/quem';

type Jeito = 'out' | 'in' | 'io' | 'back' | 'line';
type Marca = [number, number, Jeito?];
export type Trilha = Marca[];

export interface Movimento {
	ms: number;
	/** Which pose shows from when. They change at once, never fade: the squash hides the cut. */
	pose?: [number, Quadro][];
	/** How much of the way to the target. */
	go?: Trilha;
	/** Forward (or back) from its place. */
	x?: Trilha;
	up?: Trilha;
	/** Squash and stretch: how tall. The width makes up for it. */
	sy?: Trilha;
	lean?: Trilha;
	flash?: Trilha;
	alpha?: Trilha;
	wind?: Trilha;
	/** A shiver of effort or of pain. */
	shake?: Trilha;
	/** It stays as it ended, until something else happens to it. */
	stay?: boolean;
}

const EASE: Record<Jeito, (k: number) => number> = {
	out: (k) => 1 - (1 - k) ** 3,
	in: (k) => k ** 3,
	io: (k) => k * k * (3 - 2 * k),
	back: (k) => 1 + 2.7 * (k - 1) ** 3 + 1.7 * (k - 1) ** 2,
	line: (k) => k
};

/** A track's value at a moment. */
export function valor(track: Trilha | undefined, t: number, rest = 0): number {
	if (!track?.length) return rest;
	if (t <= track[0][0]) return track[0][1];
	for (let i = 1; i < track.length; i++) {
		const [end, to, how = 'out'] = track[i];
		if (t < end) {
			const [start, from] = track[i - 1];
			return from + (to - from) * EASE[how]((t - start) / (end - start));
		}
	}
	return track[track.length - 1][1];
}

/** From the start of a blow to the moment it lands. */
export const CHEGA = { golpe: 250, tiro: 340, bote: 150, desfere: 170, solta: 175 };
/** How long an arrow, a stone or a light is in the air. */
export const VOO = 160;

/** Gathers strength, throws itself at the target, and hops back. `lead` is when it lands; `wound`,
 *  whether it was already gathered. */
const investida = (lead: number, wound: boolean): Movimento => {
	const leap = lead - 110;
	return {
		ms: lead + 620,
		pose: [[0, wound ? 'mira' : 'arma'], [lead - 45, 'golpe'], [lead + 170, 'fim'], [lead + 300, 'pronto']],
		go: [[0, 0], [wound ? 0 : leap, 0], [lead, 1, 'in'], [lead + 230, 1], [lead + 500, 0, 'io']],
		x: wound ? [[0, -0.05], [lead, 0]] : [[0, 0], [leap, -0.07], [lead, 0, 'in']],
		up: [[0, 0], [lead + 230, 0], [lead + 365, 0.09], [lead + 500, 0, 'in']],
		sy: [[0, wound ? 0.93 : 1], [Math.max(1, leap), 0.94, 'io'], [lead - 20, 1.05], [lead + 20, 0.94], [lead + 200, 1, 'back'], [lead + 500, 1], [lead + 515, 0.96], [lead + 620, 1, 'back']],
		lean: [[0, wound ? -0.07 : 0], [Math.max(1, leap), -0.09], [lead, 0.2, 'in'], [lead + 230, 0.05], [lead + 300, -0.06], [lead + 500, 0]],
		wind: [[0, 1], [lead, 5], [lead + 500, 1]]
	};
};

export const MOVIMENTOS = {
	/** A hero's blow, up close. */
	golpe: investida(CHEGA.golpe, false),
	/** A creature's, already wound up by `prepara`. */
	bote: investida(CHEGA.bote, true),
	/** The same, from the wound up pose the roll left them in. */
	desfere: investida(CHEGA.desfere, true),
	/** The bow half drawn, the arm back: while a roll begins. */
	empunha: { ms: 9e5, stay: true, pose: [[0, 'arma']], sy: [[0, 0.96], [150, 1.01], [260, 1]], lean: [[0, 0.02], [200, -0.015]] },
	/** At full stretch, and held: while the slots settle. */
	tensiona: { ms: 9e5, stay: true, pose: [[0, 'mira']], sy: [[0, 0.97], [120, 1.012], [240, 1]], lean: [[0, -0.01], [1400, -0.045, 'line']], shake: [[0, 0], [300, 0], [1500, 0.8]] },
	/** Lets go of what was held. */
	solta: {
		ms: 640,
		pose: [[0, 'golpe'], [330, 'fim'], [500, 'pronto']],
		sy: [[0, 0.97], [30, 1.03], [180, 1, 'back'], [320, 1], [335, 0.98], [500, 0.985], [620, 1, 'back']],
		lean: [[0, -0.03], [35, 0.06], [260, 0, 'back']],
		x: [[0, 0], [30, 0.02], [300, 0, 'io']],
		wind: [[0, 5], [600, 1]]
	},
	/** From where it stands: a bow, a staff, a bell. */
	tiro: {
		ms: 700,
		pose: [[0, 'arma'], [80, 'mira'], [180, 'golpe'], [470, 'fim'], [600, 'pronto']],
		x: [[0, 0], [160, -0.03], [185, 0.02], [420, 0, 'io']],
		sy: [[0, 1], [60, 0.97], [165, 1.025], [185, 0.98], [400, 1, 'back']],
		lean: [[0, 0], [165, -0.08], [190, 0.07], [420, 0, 'back']],
		wind: [[0, 1], [180, 1], [190, 5], [600, 1]]
	},
	/** Something out of the bag, thrown. */
	arremessa: { ms: 620, pose: [[0, 'gesto'], [420, 'pronto']], x: [[0, 0], [160, -0.03], [185, 0.03], [420, 0, 'io']], sy: [[0, 1], [160, 1.03], [185, 0.97], [400, 1, 'back']], lean: [[0, 0], [165, -0.09], [190, 0.1], [420, 0, 'back']] },
	prepara: { ms: 6000, pose: [[0, 'arma']], sy: [[0, 1], [160, 0.94], [240, 0.95]], x: [[0, 0], [200, -0.045]], lean: [[0, 0], [200, -0.06]], shake: [[0, 0], [250, 0], [900, 0.6]] },
	dano: { ms: 520, pose: [[0, 'apanha'], [360, 'pronto']], x: [[0, 0], [70, -0.07], [260, -0.045], [500, 0, 'io']], sy: [[0, 1], [25, 0.94], [220, 1, 'back']], lean: [[0, 0], [25, -0.14], [330, -0.02, 'io'], [500, 0]], flash: [[0, 0.5], [110, 0]], wind: [[0, 5], [500, 1]] },
	/** The same, from a blow with every slot. */
	perfeito: { ms: 720, pose: [[0, 'apanha'], [540, 'pronto']], x: [[0, 0], [80, -0.15], [400, -0.1], [700, 0, 'io']], sy: [[0, 1], [25, 0.88], [260, 1.02, 'back'], [420, 1]], lean: [[0, 0], [25, -0.26], [450, -0.04, 'io'], [700, 0]], flash: [[0, 0.62], [150, 0]], shake: [[0, 1], [300, 0]], wind: [[0, 7], [700, 1]] },
	/** Nothing got through. */
	segura: { ms: 320, pose: [[0, 'defende'], [260, 'pronto']], x: [[0, 0], [50, -0.03], [300, 0, 'io']], sy: [[0, 1], [40, 0.96], [300, 1, 'back']], lean: [[0, 0], [50, 0.03], [300, 0]] },
	erra: { ms: 700, pose: [[0, 'arma'], [190, 'golpe'], [400, 'fim'], [560, 'pronto']], go: [[0, 0], [110, 0], [230, 0.3, 'in'], [420, 0.34], [660, 0, 'io']], sy: [[0, 1], [100, 0.95], [220, 1.03], [300, 0.96], [460, 1, 'back']], lean: [[0, 0], [100, -0.06], [230, 0.2, 'in'], [420, 0.14], [660, 0, 'io']] },
	desiste: { ms: 460, sy: [[0, 1], [160, 0.96, 'io'], [440, 1, 'io']], lean: [[0, 0], [160, 0.03, 'io'], [440, 0, 'io']] },
	guarda: { ms: 700, pose: [[0, 'defende']], sy: [[0, 1], [110, 0.93], [420, 0.955], [680, 1, 'io']], x: [[0, 0], [110, 0.03], [680, 0, 'io']] },
	/** A skill, an item, a creature's howl. */
	gesto: { ms: 760, pose: [[0, 'pronto'], [110, 'gesto'], [640, 'pronto']], up: [[0, 0], [120, 0], [260, 0.05], [400, 0, 'in']], sy: [[0, 1], [110, 0.95], [240, 1.06], [400, 0.97], [560, 1, 'back']], wind: [[0, 1], [240, 4], [600, 1]] },
	/** A blow on everybody, from where it stands: spores, a gust, the ground stamped. */
	espalha: { ms: 760, pose: [[0, 'arma'], [80, 'gesto'], [560, 'pronto']], up: [[0, 0], [90, 0.05], [150, 0, 'in']], sy: [[0, 0.95], [90, 1.07], [155, 0.9], [420, 1, 'back']], lean: [[0, -0.05], [150, 0.05, 'in'], [560, 0, 'io']], wind: [[0, 2], [150, 6], [700, 1]] },
	cura: { ms: 700, sy: [[0, 1], [260, 1.03, 'io'], [660, 1, 'io']], flash: [[0, 0], [160, 0.22], [600, 0]], wind: [[0, 1], [250, 3], [680, 1]] },
	tonto: { ms: 900, lean: [[0, 0], [200, 0.07, 'io'], [450, -0.06, 'io'], [700, 0.04, 'io'], [880, 0, 'io']], sy: [[0, 1], [200, 0.97], [880, 1]] },
	/** Falls: the picture changes to the fallen one, which lands. */
	cai: { ms: 460, up: [[0, 0.12], [150, 0, 'in']], sy: [[0, 1.08], [150, 1.04], [180, 0.86], [420, 1, 'back']], flash: [[0, 0.5], [140, 0]] },
	levanta: { ms: 560, sy: [[0, 0.8], [240, 1.06], [520, 1, 'io']], flash: [[0, 0.6], [320, 0]] },
	/** A creature is beaten and is gone. */
	some: { ms: 820, stay: true, pose: [[0, 'apanha'], [110, 'cai']], x: [[0, -0.05], [300, -0.12]], up: [[0, 0.04], [150, 0, 'in']], sy: [[0, 1], [110, 1.03], [150, 0.88], [360, 1, 'back']], flash: [[0, 0.3], [110, 0], [420, 0], [820, 0.7]], alpha: [[0, 1], [430, 1], [820, 0, 'io']], wind: [[0, 4], [500, 0]] },
	foge: { ms: 460, stay: true, x: [[0, 0], [90, 0.04], [460, -1.3, 'in']], up: [[0, 0], [150, 0.05], [260, 0, 'in'], [360, 0.05], [460, 0, 'in']], lean: [[0, 0], [150, -0.16]], alpha: [[0, 1], [250, 1], [460, 0]] },
	surge: { ms: 520, up: [[0, 0.2], [240, 0, 'in']], alpha: [[0, 0], [160, 1]], sy: [[0, 1.1], [240, 1.05], [270, 0.86], [500, 1, 'back']] },
	vence: { ms: 900, stay: true, pose: [[0, 'pronto'], [90, 'vence']], up: [[0, 0], [90, 0], [230, 0.11], [370, 0, 'in'], [460, 0], [580, 0.07], [700, 0, 'in']], sy: [[0, 1], [80, 0.92], [200, 1.06], [370, 1], [395, 0.93], [470, 0.96], [560, 1.03], [700, 1], [720, 0.95], [880, 1, 'back']] }
} satisfies Record<string, Movimento>;

export type Nome = keyof typeof MOVIMENTOS;
