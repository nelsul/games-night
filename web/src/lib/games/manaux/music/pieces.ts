// Banco Manaux's music, all original. Each piece writes one bar at a time; some parts
// change a little every time a piece loops, so a long match doesn't hear one loop forever.
//   toada     the character pick: a boi-bumbá from Parintins
//   igarape   the match while the river is full (cheia)
//   bossa     the match while the river is low (vazante: the beach shows)
//   tigrinho  the Tigrinho sheet: a tecnobrega from Belém, all glitter
//   cofrinho  the Cofrinho CDB sheet: a music-box waltz, the bank's hold music
import { line, pick, rand, type Piece, type Writer } from './engine';

const strum = (n: Writer['n'], step: number, notes: number[], len: number, vel: number, ch: string, gap = 0.12) =>
	notes.forEach((x, k) => n('pluck', step + k * gap, x, len, vel * (1 - k * 0.06), ch));

// ---------- Toada do Encontro: boi-bumbá in D major ----------
const toadaChords = ['D', 'D', 'G', 'A', 'Bm', 'G', 'Em', 'A', 'G', 'A', 'F#m', 'Bm', 'G', 'A', 'D', 'D'];
const TV: Record<string, number[]> = { D: [62, 66, 69], G: [62, 67, 71], A: [61, 64, 69], Bm: [62, 66, 71], Em: [64, 67, 71], 'F#m': [61, 66, 69] };
const TR: Record<string, number> = { D: 38, G: 43, A: 45, Bm: 47, Em: 40, 'F#m': 42 };
const toadaLead = [
	'r:2 A4:2 D5:2 E5:2 F#5:6 E5:2',
	'F#5:2 E5:2 D5:4 A4:4 r:4',
	'r:2 B4:2 D5:2 E5:2 G5:6 F#5:2',
	'E5:4 C#5:4 A4:4 r:4',
	'r:2 D5:2 F#5:2 A5:2 B5:4 A5:2 F#5:2',
	'G5:4 F#5:2 E5:2 D5:4 B4:4',
	'E5:4 G5:4 F#5:2 E5:2 C#5:4',
	'E5:4 C#5:4 A4:8',
	'B5:4 A5:2 G5:2 A5:4 B5:4',
	'C#6:4 B5:2 A5:2 E5:8',
	'A5:4 G5:2 F#5:2 C#5:4 F#5:4',
	'D5:4 F#5:4 B5:4 A5:4',
	'B5:3 A5:1 G5:4 D5:4 G5:4',
	'A5:3 G5:1 F#5:4 E5:4 C#5:4',
	'D5:6 F#5:2 A5:8',
	'D6:4 r:4 A4:2 C#5:2 E5:2 G5:2'
].map((s) => line(s));
const toadaFlute: Record<number, ReturnType<typeof line>> = {
	1: line('r:12 A5:1 B5:1 A5:1 F#5:1'),
	3: line('r:12 E5:1 F#5:1 G5:1 A5:1'),
	5: line('r:12 D6:1 C#6:1 B5:1 A5:1'),
	7: line('r:10 C#6:2 D6:2 E6:2')
};
const PALMAS = [0.3, 0.14, 0.85, 0.2, 0.32, 0.14, 0.85, 0.22];
export const TOADA: Piece = {
	id: 'toada',
	bpm: 100,
	bars: 16,
	level: 0.82,
	echo: 0.75,
	feedback: 0.22,
	mix: {
		lead: [0.8, 0.3, 0.12, 0],
		flute: [0.55, 0.4, 0.25, 0.25],
		pad: [0.5, 0.5, 0, 0],
		guitar: [0.6, 0.2, 0, -0.3],
		bass: [0.85, 0.05, 0, 0],
		marcacao: [1, 0.15, 0, 0],
		palminha: [0.55, 0.25, 0, 0.35],
		shaker: [0.5, 0.2, 0, -0.35],
		rim: [0.5, 0.2, 0, 0.1],
		snare: [0.45, 0.25, 0, 0.1]
	},
	score({ n }, bar, loop) {
		const c = toadaChords[bar];
		const root = TR[c];
		// Marcação and palminhas, the heart of a toada.
		for (const half of [0, 8]) {
			n('marcacao', half, 0, 1, 1);
			n('marcacao', half + 3, 0, 1, 0.5);
			n('marcacao', half + 4, 0, 1, 0.85);
			n('marcacao', half + 7, 0, 1, 0.28);
		}
		for (let s = 0; s < 16; s++) n('palminha', s, 0, 1, PALMAS[s % 8] * rand(0.85, 1.05));
		for (let s = 0; s < 16; s++) n('shaker', s, 0, 1, s % 4 === 2 ? 0.7 : 0.35);
		n('rim', 4, 0, 1, 0.45);
		n('rim', 12, 0, 1, 0.45);
		if (bar % 8 === 7) for (let s = 8; s < 16; s++) n('snare', s, 0, 1, 0.25 + (s - 8) * 0.08);
		// Baião bass, 3 + 3 + 2.
		for (const [s, off, len] of [
			[0, 0, 3],
			[3, 7, 3],
			[6, 12, 2],
			[8, 0, 3],
			[11, 7, 3],
			[14, 12, 2]
		])
			n('bass', s, root + off, len, s % 8 === 0 ? 0.9 : 0.7);
		// Strings under it all; the guitar chops on the offbeats.
		for (const x of TV[c]) n('pad', 0, x, 16, 0.7);
		for (const s of [2, 6, 10, 14]) strum(n, s, TV[c].map((x) => x + 12), 1, 0.5, 'guitar', 0.08);
		// The melody; every other time, the chorus gets the flute an octave up.
		if (loop === 0 && bar < 2) return;
		for (const x of toadaLead[bar]) n('brass', x.step, x.midi, x.len, 0.85, 'lead');
		if (bar < 8 && toadaFlute[bar]) for (const x of toadaFlute[bar]) n('flute', x.step, x.midi, x.len, 0.8);
		if (bar >= 8 && loop % 2 === 1) for (const x of toadaLead[bar]) n('flute', x.step, x.midi + 12, x.len, 0.6);
	}
};

// ---------- Beira-Rio: bossa nova in F major ----------
const bossaChords: [number, string][][] = [
	[[0, 'Fmaj7']],
	[[0, 'Dm9']],
	[[0, 'Gm9']],
	[[0, 'C13']],
	[[0, 'Am7']],
	[[0, 'D7b9']],
	[[0, 'Gm9']],
	[
		[0, 'C7sus4'],
		[8, 'C7']
	],
	[[0, 'Bbmaj7']],
	[[0, 'Bbm6']],
	[[0, 'Am7']],
	[[0, 'D7']],
	[[0, 'Gm9']],
	[[0, 'C13']],
	[[0, 'Fmaj7']],
	[
		[0, 'Gm7'],
		[8, 'C7']
	]
];
const BV: Record<string, number[]> = {
	Fmaj7: [57, 60, 64, 67],
	Dm9: [53, 57, 60, 64],
	Gm9: [58, 62, 65, 69],
	C13: [58, 62, 64, 69],
	Am7: [55, 60, 64, 69],
	D7b9: [54, 57, 60, 63],
	C7sus4: [55, 58, 60, 65],
	C7: [55, 58, 60, 64],
	Bbmaj7: [57, 62, 65, 70],
	Bbm6: [55, 58, 61, 65],
	D7: [54, 57, 60, 62],
	Gm7: [53, 58, 62, 67]
};
const BR: Record<string, number> = { Fmaj7: 41, Dm9: 38, Gm9: 43, C13: 36, Am7: 45, D7b9: 38, C7sus4: 36, C7: 36, Bbmaj7: 46, Bbm6: 46, D7: 38, Gm7: 43 };
const bossaMel = [
	'r:4 C5:2 E5:6 D5:2 C5:2',
	'E5:8 r:2 A4:2 C5:2 D5:2',
	'F5:6 E5:2 D5:4 A4:4',
	'A4:10 r:6',
	'r:2 E5:2 G5:4 E5:2 C5:6',
	'Eb5:4 D5:2 C5:2 A4:8',
	'Bb4:4 A4:2 G4:2 F4:4 A4:4',
	'G4:12 r:4',
	'r:2 D5:2 F5:2 A5:10',
	'G5:4 F5:2 Db5:2 F5:8',
	'E5:6 C5:2 G5:4 E5:4',
	'F#5:4 E5:2 D5:2 C5:8',
	'Bb5:4 A5:2 G5:2 F5:4 D5:4',
	'E5:4 G5:2 A5:2 G5:8',
	'F5:4 E5:2 C5:2 A4:8',
	'r:8 G4:2 A4:2 Bb4:2 C5:2'
].map((s) => line(s));
export const BOSSA: Piece = {
	id: 'bossa',
	bpm: 126,
	bars: 16,
	level: 0.92,
	echo: 0.75,
	feedback: 0.25,
	room: 'small',
	mix: {
		keys: [0.75, 0.35, 0.18, 0.15],
		flute: [0.6, 0.45, 0.22, -0.15],
		guitar: [0.75, 0.25, 0, -0.25],
		bass: [0.9, 0.05, 0, 0],
		kick: [0.5, 0, 0, 0],
		rim: [0.35, 0.3, 0, 0.3],
		brush: [0.5, 0.3, 0, 0.2],
		shaker: [0.35, 0.2, 0, -0.3]
	},
	score({ n }, bar, loop) {
		const changes = bossaChords[bar];
		changes.forEach(([at, name], k) => {
			const end = changes[k + 1]?.[0] ?? 16;
			const root = BR[name];
			// Bass: root, a push, the fifth.
			const bassLine =
				end - at === 16
					? [
							[0, 0, 6],
							[6, 0, 2],
							[8, 7, 6],
							[14, 7, 2]
						]
					: [
							[0, 0, 6],
							[6, 7, 2]
						];
			for (const [s, off, len] of bassLine) n('bass', at + s, root + off, len, s === 0 ? 0.85 : 0.6);
			// The guitar's syncopated comping.
			const hits = (bar % 2 === 0 ? [0, 3, 6, 10, 13] : [2, 5, 8, 11]).filter((s) => s >= at && s < end);
			for (const s of hits) strum(n, s, BV[name], 2, 0.5 + (s % 4 === 0 ? 0.08 : 0), 'guitar', 0.06);
		});
		n('kick', 0, 0, 1, 0.5);
		n('kick', 8, 0, 1, 0.35);
		for (const s of [4, 12]) n('brush', s, 0, 1, 0.8);
		for (let s = 0; s < 16; s += 2) n('shaker', s, 0, 1, s % 4 === 0 ? 0.5 : 0.3);
		for (const s of bar % 2 === 0 ? [0, 3, 6, 10, 13] : [2, 6, 10]) n('rim', s, 0, 1, 0.35);
		// Melody: piano, then flute; every third time around, the band plays alone.
		if (loop % 3 === 2) return;
		const piano = bar < 8 === (loop % 3 === 0);
		for (const x of bossaMel[bar]) n(piano ? 'epiano' : 'flute', x.step, x.midi, x.len, 0.8, piano ? 'keys' : 'flute');
	}
};

// ---------- Igarapé: ambient in A minor pentatonic, different every time ----------
const IG = [
	{ pad: [57, 64, 67, 71], root: 45, tones: [69, 72, 74, 76, 79, 81, 84] },
	{ pad: [53, 57, 64, 71], root: 41, tones: [69, 72, 76, 77, 79, 81, 84] },
	{ pad: [48, 55, 62, 64], root: 48, tones: [67, 72, 74, 76, 79, 84, 86] },
	{ pad: [55, 59, 62, 64], root: 43, tones: [67, 71, 74, 76, 79, 81, 83] }
];
export const IGARAPE: Piece = {
	id: 'igarape',
	bpm: 72,
	bars: 8,
	level: 1.8,
	echo: 0.75,
	feedback: 0.42,
	mix: {
		pad: [0.6, 0.6, 0, 0],
		kalimba: [0.55, 0.45, 0.35, 0.2],
		marimba: [0.55, 0.35, 0.1, -0.2],
		drone: [0.4, 0.3, 0, 0],
		drop: [0.35, 0.7, 0.3, -0.4],
		bird: [0.3, 0.8, 0.2, 0.5],
		shaker: [0.25, 0.5, 0, 0.3]
	},
	score({ n }, bar) {
		const c = IG[Math.floor(bar / 2)];
		if (bar % 2 === 0) {
			for (const x of c.pad) n('pad', 0, x, 32, 0.9);
			n('bass', 0, c.root - 12, 30, 0.35, 'drone');
		}
		n('marimba', 0, c.root + 12, 4, 0.55);
		if (Math.random() < 0.5) n('marimba', 10, c.root + 19, 4, 0.35);
		// The kalimba wanders over the chord's notes; a short figure opens each chord.
		if (bar % 2 === 0) [0, 2, 4].forEach((s, k) => n('kalimba', s, c.tones[k + 1], 2, 0.6 - k * 0.08));
		let at = 2;
		for (let s = bar % 2 === 0 ? 6 : 0; s < 16; s += 2) {
			if (Math.random() < 0.42) continue;
			at = Math.max(0, Math.min(c.tones.length - 1, at + pick([-2, -1, 1, 1, 2])));
			n('kalimba', s + (Math.random() < 0.2 ? 1 : 0), c.tones[at], 2, rand(0.35, 0.6));
		}
		for (let k = Math.floor(rand(0, 2.6)); k > 0; k--) n('drop', Math.floor(rand(0, 16)), Math.floor(rand(74, 86)), 1, rand(0.5, 1));
		if (Math.random() < 0.22) n('bird', Math.floor(rand(0, 12)), 0, 1, rand(0.6, 1));
		for (let s = 0; s < 16; s += 2) n('shaker', s, 0, 1, rand(0.1, 0.3));
	}
};

// ---------- Tigrinho: tecnobrega in A minor ----------
const tigChords = ['Am', 'F', 'G', 'E', 'Am', 'F', 'Dm', 'E'];
const GV: Record<string, number[]> = { Am: [57, 60, 64], F: [57, 60, 65], G: [55, 59, 62], E: [56, 59, 64], Dm: [57, 62, 65] };
const GR: Record<string, number> = { Am: 45, F: 41, G: 43, E: 40, Dm: 38 };
const tigLead = [
	'A4:2 C5:2 E5:2 C5:2 A4:2 C5:2 E5:4',
	'F5:2 E5:2 C5:2 A4:2 F4:4 A4:4',
	'G4:2 B4:2 D5:2 B4:2 G5:4 F5:2 D5:2',
	'E5:4 D5:2 C5:2 B4:4 G#4:4',
	'A4:2 E5:2 A5:4 G#5:2 A5:2 B5:4',
	'C6:4 B5:2 A5:2 F5:8',
	'D5:2 F5:2 A5:2 F5:2 D6:4 C6:2 A5:2',
	'B5:2 G#5:2 E5:2 D5:2 E5:8'
].map((s) => line(s));
export const TIGRINHO: Piece = {
	id: 'tigrinho',
	bpm: 144,
	bars: 8,
	level: 0.8,
	echo: 0.75,
	feedback: 0.2,
	room: 'small',
	mix: {
		lead: [0.7, 0.2, 0.18, 0],
		arp: [0.45, 0.15, 0, 0.3],
		bass: [0.85, 0, 0, 0],
		kick: [0.9, 0, 0, 0],
		clap: [0.55, 0.25, 0, 0],
		hat: [0.5, 0.1, 0, -0.3],
		snare: [0.4, 0.2, 0, 0],
		coin: [0.45, 0.3, 0.2, 0.35]
	},
	score({ n }, bar, loop) {
		const c = tigChords[bar];
		const root = GR[c];
		// Four on the floor, claps on two and four, open hats in between.
		for (const s of [0, 4, 8, 12]) n('kick', s, 0, 1, s === 0 ? 1 : 0.85);
		if (bar % 2 === 1) n('kick', 14, 0, 1, 0.6);
		for (const s of [4, 12]) n('clap', s, 0, 1, 0.9);
		for (let s = 0; s < 16; s++) n('hat', s, 0, s % 4 === 2 ? 2 : 1, s % 4 === 2 ? 0.8 : 0.3);
		if (bar === 7) for (let s = 8; s < 16; s++) n('snare', s, 0, 1, 0.3 + (s - 8) * 0.08);
		// The bass jumps octaves on every eighth.
		for (let s = 0; s < 16; s += 2) n('synbass', s, root + (s % 4 === 2 ? 12 : 0), 2, s % 8 === 0 ? 1 : 0.8, 'bass');
		// Glittering arpeggios.
		for (let s = 0; s < 16; s++) n('thin', s, GV[c][s % 3] + 12 + (s % 6 >= 3 ? 12 : 0), 1, 0.8, 'arp');
		// Coins on the way to the chorus and at the end of the loop.
		if (bar === 3 || bar === 7) n('coin', 13, 'B6', 1, 0.9);
		if (loop === 0 && bar === 0) return;
		for (const x of tigLead[bar]) n('saw', x.step, x.midi, x.len, 0.9, 'lead');
	}
};

// ---------- Cofrinho CDB: a music-box waltz in C major ----------
const cofreChords = ['C', 'C', 'G7', 'G7', 'Dm', 'G7', 'C', 'C', 'F', 'C', 'G7', 'C', 'F', 'C', 'G7', 'C'];
const CV: Record<string, number[]> = { C: [60, 64, 67], G7: [59, 62, 65], Dm: [57, 62, 65], F: [57, 60, 65] };
const CR: Record<string, number> = { C: 48, G7: 43, Dm: 50, F: 41 };
const cofreMel = [
	'E5:4 G5:4 C6:4',
	'B5:4 C6:2 B5:2 A5:2 G5:2',
	'F5:4 A5:4 D6:4',
	'C6:4 B5:8',
	'A5:4 F5:4 D5:4',
	'G5:4 F5:2 E5:2 D5:4',
	'E5:4 G5:4 C6:4',
	'E6:8 r:4',
	'A5:4 C6:4 F6:4',
	'E6:4 D6:2 C6:2 G5:4',
	'F5:4 G5:2 A5:2 B5:4',
	'C6:8 r:4',
	'A5:2 G5:2 A5:2 C6:2 F6:4',
	'E6:4 C6:4 G5:4',
	'D6:4 B5:2 G5:2 F5:4',
	'C6:12'
].map((s) => line(s, 12));
export const COFRINHO: Piece = {
	id: 'cofrinho',
	bpm: 96,
	bars: 16,
	steps: 12,
	level: 1.1,
	echo: 1,
	feedback: 0.25,
	mix: {
		box: [0.75, 0.45, 0.2, 0.1],
		keys: [0.5, 0.35, 0.1, -0.2],
		bass: [0.75, 0.1, 0, 0],
		shaker: [0.3, 0.2, 0, 0.3],
		coin: [0.4, 0.35, 0.2, 0.25]
	},
	score({ n }, bar, loop) {
		const c = cofreChords[bar];
		// Oom-pah-pah.
		n('bass', 0, CR[c], 4, 0.85);
		for (const s of [4, 8]) {
			for (const x of CV[c]) n('epiano', s, x, 3, 0.4, 'keys');
			n('shaker', s, 0, 1, 0.5);
		}
		// A coin drops into the piggy bank: the money is working.
		if (bar === 7 || bar === 15) n('coin', 8, 'E6', 1, 0.9);
		// The tune on the music box; the second time the piano sings it and the box twinkles.
		if (loop % 2 === 0) for (const x of cofreMel[bar]) n('musicbox', x.step, x.midi, x.len, 0.9, 'box');
		else {
			for (const x of cofreMel[bar]) n('epiano', x.step, x.midi - 12, x.len, 0.75, 'keys');
			for (let s = 0; s < 12; s += 2) n('musicbox', s, CV[c][(s / 2) % 3] + 24, 2, 0.45, 'box');
		}
	}
};
