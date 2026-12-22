// The game's music, written as notes. A track is a loop of bars; each part is one voice with
// a line of steps per bar (an eighth note each). A note name starts a note, "." holds it one
// more step and "-" is silence. Drums: b is the palm, t the fingers, k a clap.
//
// One theme runs through all of it, the Theme of the Bell: seven notes, the 5th, 8th, 10th,
// 9th, 8th, 6th and 5th of the scale, three steps up like the road and back to where it
// began. The title has it whole; the regions have pieces of it, each in its own mode; the
// guardians and the mountain have it in minor; and it comes back in major, one voice more at
// a time, while the Invernia gives way.
//
// Nobody should notice a loop on a road that lasts an hour, so a track goes through its bars a
// few times (passes) before it repeats: the tune, the tune with a second voice under it, a
// middle part with chords of its own, and a time with fewer players. All of it was written for this game.
import type { Voice } from './voices';

export interface Part {
	voice: Voice;
	/** One line of steps per bar; shorter than the track, it repeats. */
	bars: string[];
	vol: number;
	/** Only from this intensity up (Music.build): the Invernia's second phase. */
	from?: number;
	/** The times through it plays in, from 0; every one if left out. */
	on?: number[];
	/** The melody: after the First Snow a bell doubles it. */
	lead?: boolean;
}

export interface Track {
	id: string;
	/** Beats a minute, and the steps in a beat: 2 in simple time, 3 in compound. */
	bpm: number;
	beat: 2 | 3;
	steps: number;
	/** How many times through before it all comes round again, each with its own players. */
	passes?: number;
	parts: Part[];
	/** How loud it sits next to the others. */
	level: number;
	/** Plays once. */
	once?: boolean;
}

// Chords by name: a low root, and three notes above it.
const chords: Record<string, [string, string, string, string]> = {
	D: ['D3', 'A3', 'D4', 'F#4'],
	Dm: ['D3', 'A3', 'D4', 'F4'],
	Em: ['E3', 'B3', 'E4', 'G4'],
	Edim: ['E3', 'Bb3', 'E4', 'G4'],
	E: ['E3', 'B3', 'E4', 'G#4'],
	F: ['F3', 'A3', 'C4', 'F4'],
	'F#m': ['F#3', 'A3', 'C#4', 'F#4'],
	'F#': ['F#3', 'A#3', 'C#4', 'F#4'],
	G: ['G2', 'B3', 'D4', 'G4'],
	Gm: ['G2', 'Bb3', 'D4', 'G4'],
	A: ['A2', 'A3', 'C#4', 'E4'],
	Am: ['A2', 'A3', 'C4', 'E4'],
	Bb: ['Bb2', 'Bb3', 'D4', 'F4'],
	Bm: ['B2', 'B3', 'D4', 'F#4'],
	C: ['C3', 'G3', 'C4', 'E4']
};
const down = (n: string) => n.replace(/\d/, (d) => String(Math.max(1, Number(d) - 1)));
const over = (names: string, f: (c: [string, string, string, string]) => string) => names.split(/\s+/).map((n) => f(chords[n]));

/** The harp in six steps: up and back. */
const harp6 = (names: string) => over(names, ([a, b, c, d]) => `${a} ${b} ${c} ${d} ${c} ${b}`);
/** The harp in 3/4, leaving air on the last beat. */
const waltz = (names: string) => over(names, ([a, b, c, d]) => `${a} . ${b} ${c} ${d} .`);
const harp8 = (names: string) => over(names, ([a, b, c, d]) => `${a} ${b} ${c} ${d} ${c} ${d} ${c} ${b}`);
const slow8 = (names: string) => over(names, ([a, b, c, d]) => `${a} . ${b} . ${c} . ${d} .`);
/** Whole-bar notes: a chord's note, held. */
const hold = (names: string, n: 0 | 1 | 2 | 3, steps: number) => over(names, (c) => [c[n], ...Array(steps - 1).fill('.')].join(' '));
const bass = (names: string, steps: number) => over(names, (c) => [down(c[0]), ...Array(steps - 1).fill('.')].join(' '));
/** Root and fifth in compound time. */
const jig = (names: string) => over(names, ([a, b]) => `${down(a)} . - ${down(b)} . -`);

/** An accompaniment that changes chords in the middle part: `a` in the other passes, `b` in those of `mid`. */
const both = (passes: number, mid: number[], a: string, b: string, part: (names: string) => Part): Part[] => [
	{ ...part(a), on: [...Array(passes).keys()].filter((p) => !mid.includes(p)) },
	{ ...part(b), on: mid }
];
/** The harp in the open: two notes and their echo, a bar apart. */
const sparse = (names: string) => over(names, ([a, b, , d]) => `${a} . ${b} . . . ${d} .`).map((l, i) => (i % 2 ? '- - - - - - - -' : l));

const TEMA = 'D G D A D Em Bm A D Bm G D G A D D';
const TEMA_B = 'G D Em Bm G D A A Bm F#m G D G A D D';
const tema: Track = {
	id: 'tema',
	bpm: 84,
	beat: 2,
	steps: 6,
	passes: 3,
	level: 0.95,
	parts: [
		{
			voice: 'flauta',
			vol: 0.15,
			lead: true,
			on: [0, 1],
			bars: [
				'A4 . D5 . F#5 .', 'E5 . . D5 B4 .', 'A4 . . . . .', '- - - - F#4 G4',
				'A4 . D5 . A5 .', 'G5 . . F#5 E5 .', 'F#5 . . . D5 .', 'E5 . . . - -',
				'F#5 . A5 . G5 .', 'F#5 . . E5 D5 .', 'B4 . D5 . E5 .', 'F#5 . . . . .',
				'G5 . F#5 . D5 .', 'E5 . . D5 B4 .', 'A4 . D5 . . .', '- - - - - -'
			]
		},
		{
			voice: 'violino',
			vol: 0.034,
			on: [1],
			bars: [
				'F#4 . . . . .', 'G4 . . . . .', 'F#4 . . E4 D4 .', 'E4 . . . C#4 .',
				'F#4 . . . . .', 'B4 . . . G4 .', 'F#4 . . . . .', 'A4 . . . C#5 .',
				'D5 . . . . .', 'D5 . . . B4 .', 'G4 . . . . .', 'A4 . . . . .',
				'B4 . . . . .', 'A4 . . . G4 .', 'F#4 . . . . .', 'F#4 . E4 . D4 .'
			]
		},
		{
			voice: 'violino',
			vol: 0.052,
			lead: true,
			on: [2],
			bars: [
				'B4 . . D5 G5 .', 'F#5 . . E5 D5 .', 'E5 . G5 . F#5 E5', 'D5 . . . B4 .',
				'B4 . . D5 G5 .', 'A5 . . F#5 D5 .', 'E5 . F#5 . E5 .', 'C#5 . . . A4 .',
				'D5 . F#5 . B5 .', 'A5 . . G5 F#5 .', 'G5 . B5 . A5 .', 'F#5 . . E5 D5 .',
				'B4 . D5 . G5 .', 'E5 . . F#5 G5 .', 'F#5 . . E5 D5 .', 'D5 . . . . -'
			]
		},
		{
			voice: 'flauta',
			vol: 0.08,
			on: [2],
			bars: [
				'- - - - - -', '- - - - - -', '- - - - - -', '- - - - D5 F#5',
				'G5 . . . . .', 'F#5 . . . . .', 'A5 . . . . .', 'A5 . . . G5 .',
				'F#5 . . . . .', 'C#5 . . . . .', 'D5 . . . . .', 'A4 . . . . .',
				'G4 . . . . .', 'C#5 . . . . .', 'A4 . . . . .', '- - - - F#4 G4'
			]
		},
		...both(3, [2], TEMA, TEMA_B, (c) => ({ voice: 'harpa', vol: 0.13, bars: waltz(c) })),
		...both(3, [2], TEMA, TEMA_B, (c) => ({ voice: 'cordas', vol: 0.018, bars: hold(c, 1, 6) })),
		...both(3, [2], TEMA, TEMA_B, (c) => ({ voice: 'cordas', vol: 0.014, bars: hold(c, 3, 6) })),
		...both(3, [2], TEMA, TEMA_B, (c) => ({ voice: 'baixo', vol: 0.12, bars: bass(c, 6) }))
	]
};

const TRIGAL = 'D D C D D G C D D G D C G Am C D';
const TRIGAL_B = 'G D C G Am Em C D G D C G C Am D D';
const TRIGAL_TUNE = [
	'A4 . D5 . . E5', 'F#5 . E5 D5 . B4', 'C5 . . B4 . G4', 'A4 . . . . -',
	'A4 . D5 . . F#5', 'G5 . F#5 E5 . D5', 'E5 . C5 D5 . .', 'D5 . . - - -',
	'- - - - - -', '- - - - - -', 'A4 . D5 F#5 . A5', 'G5 . E5 C5 . E5',
	'D5 . B4 G4 . B4', 'A4 . . C5 . B4', 'A4 . G4 E4 . G4', 'D4 . . . . -'
];
const TRIGAL_UNDER = [
	'- - - - - -', '- - - - - -', '- - - - - -', '- - - E4 F#4 G4',
	'F#4 . . . . .', 'G4 . . . . .', 'G4 . . . . .', 'F#4 . . - - -',
	'D5 . A4 F#4 . A4', 'B4 . G4 D4 . G4', 'F#4 . . . . .', 'E4 . . . . .',
	'D4 . . . . .', 'E4 . . . . .', 'E4 . . C4 . .', 'D4 . . . . -'
];
const trigal: Track = {
	id: 'trigal',
	bpm: 96,
	beat: 3,
	steps: 6,
	passes: 4,
	level: 0.8,
	parts: [
		{ voice: 'flauta', vol: 0.13, lead: true, on: [0, 1], bars: TRIGAL_TUNE },
		{ voice: 'violino', vol: 0.034, on: [1, 3], bars: TRIGAL_UNDER },
		// The first time, only the answer in the ninth bar.
		{ voice: 'violino', vol: 0.03, on: [0], bars: TRIGAL_UNDER.map((l, i) => (i === 8 || i === 9 ? l : '- - - - - -')) },
		{
			voice: 'violino',
			vol: 0.05,
			lead: true,
			on: [2],
			bars: [
				'B4 . D5 G5 . F#5', 'A5 . F#5 D5 . -', 'E5 . G5 C5 . E5', 'D5 . . B4 . -',
				'C5 . E5 A5 . G5', 'G5 . E5 B4 . D5', 'C5 . D5 E5 . G5', 'F#5 . . D5 . -',
				'B4 . D5 G5 . A5', 'A5 . B5 A5 . F#5', 'G5 . E5 C5 . E5', 'D5 . B4 G4 . B4',
				'C5 . E5 G5 . E5', 'A4 . C5 E5 . C5', 'D5 . E5 F#5 . A5', 'A4 . . . . -'
			]
		},
		{
			voice: 'flauta',
			vol: 0.09,
			on: [2],
			bars: [
				'- - - - - -', '- - - - A5 F#5', 'G5 . . . . -', '- - - G5 A5 B5',
				'A5 . . . . .', 'G5 . . . . .', 'E5 . . . . -', '- - - A5 G5 F#5',
				'G5 . . . . .', 'F#5 . . . . .', 'E5 . . . . .', 'D5 . . . . -',
				'- - - - - -', '- - - - - -', '- - - - - -', '- - - D5 E5 F#5'
			]
		},
		{ voice: 'alaude', vol: 0.15, lead: true, on: [3], bars: TRIGAL_TUNE },
		...both(4, [2], TRIGAL, TRIGAL_B, (c) => ({ voice: 'harpa', vol: 0.1, bars: harp6(c) })),
		...both(4, [2], TRIGAL, TRIGAL_B, (c) => ({ voice: 'baixo', vol: 0.13, bars: jig(c) })),
		{ voice: 'cordas', vol: 0.016, on: [2], bars: hold(TRIGAL_B, 1, 6) },
		{ voice: 'tambor', vol: 0.09, bars: ['b - - t - -', 'b - - t - t', 'b - - t - -', 'b - t t - t'] }
	]
};

const BOSQUE = 'Gm C Gm Gm F Dm C Gm Bb F Gm Gm Gm C F Gm';
const BOSQUE_B = 'Bb F Gm Dm Bb C Gm Gm F Bb C Dm Gm F Gm Gm';
const BOSQUE_TUNE = [
	'D4 . G4 . . Bb4', 'A4 . . G4 . E4', 'D4 . . . . .', '- - - - F4 G4',
	'A4 . . Bb4 . A4', 'G4 . F4 D4 . .', 'E4 . . F4 . E4', 'D4 . . . - -',
	'D5 . . Bb4 . G4', 'A4 . . F4 . .', 'G4 . Bb4 D5 . C5', 'Bb4 . A4 G4 . .',
	'- - - - - -', 'D4 . G4 A4 . Bb4', 'A4 . G4 F4 . E4', 'G4 . . . . -'
];
const bosque: Track = {
	id: 'bosque',
	bpm: 88,
	beat: 3,
	steps: 6,
	passes: 4,
	level: 0.82,
	parts: [
		{ voice: 'violino', vol: 0.055, lead: true, on: [0, 1], bars: BOSQUE_TUNE },
		{
			voice: 'flauta',
			vol: 0.075,
			on: [1],
			bars: [
				'- - - - - -', '- - - - - -', '- - - D5 . .', 'Bb4 . C5 D5 . -',
				'F5 . . . . .', 'D5 . . . . -', '- - - - - -', '- - - D5 F5 G5',
				'F5 . . . . .', 'C5 . . . . .', 'D5 . . . . .', 'D5 . . . . -',
				'G5 . F5 D5 . Bb4', 'C5 . . . . .', 'C5 . . . . .', 'D5 . . . . -'
			]
		},
		{
			voice: 'flauta',
			vol: 0.12,
			lead: true,
			on: [2],
			bars: [
				'D5 . F5 . . Bb5', 'A5 . . G5 . F5', 'G5 . D5 Bb4 . D5', 'F5 . . . . -',
				'D5 . F5 . . Bb5', 'G5 . . E5 . G5', 'D5 . Bb4 G4 . Bb4', 'D5 . . . . -',
				'C5 . F5 A5 . G5', 'F5 . . D5 . -', 'E5 . G5 C5 . E5', 'D5 . A4 F4 . A4',
				'Bb4 . D5 G5 . F5', 'C5 . A4 F4 . A4', 'G4 . . . . .', '- - - - - -'
			]
		},
		{ voice: 'alaude', vol: 0.16, lead: true, on: [3], bars: BOSQUE_TUNE },
		...both(4, [2], BOSQUE, BOSQUE_B, (c) => ({ voice: 'harpa', vol: 0.11, bars: harp6(c) })),
		...both(4, [2], BOSQUE, BOSQUE_B, (c) => ({ voice: 'cordas', vol: 0.021, bars: hold(c, 1, 6) })),
		{ voice: 'cordas', vol: 0.015, on: [1, 3], bars: hold(BOSQUE, 3, 6) },
		...both(4, [2], BOSQUE, BOSQUE_B, (c) => ({ voice: 'baixo', vol: 0.12, bars: bass(c, 6) })),
		{ voice: 'tambor', vol: 0.06, on: [0, 1, 2], bars: ['b - - - - -', '- - - t - -'] }
	]
};

const CHARNECA = 'Em Em C C Am Am Em Em Em Em C Em';
const CHARNECA_B = 'Am Am Em Em C G D D Am C Em Em';
const CHARNECA_HARP = [
	'E3 . B3 . . . G4 .', '- - - - - - - -', 'C3 . G3 . . . E4 .', '- - - - B4 . . .',
	'A2 . E4 . . . C4 .', '- - - - - - - -', 'E3 . B3 . . . . .', '- - - - G4 . F#4 .',
	'E3 . B3 . . . G4 .', '- - - - - - - -', 'C3 . G3 . . . E4 .', 'E3 . . . B3 . . .'
];
const charneca: Track = {
	id: 'charneca',
	bpm: 66,
	beat: 2,
	steps: 8,
	passes: 3,
	level: 0.95,
	parts: [
		{
			voice: 'flauta',
			vol: 0.12,
			lead: true,
			on: [0, 1],
			bars: [
				'- - - - - - - -', 'B4 . . . E5 . . .', 'G5 . . F#5 E5 . . .', '- - - - - - - -',
				'- - - - - - - -', 'E5 . . . C5 . . .', 'B4 . . . . . . .', '- - - - - - - -',
				'- - - - - - - -', 'B4 . E5 . G5 . . .', 'F#5 . . E5 C5 . . .', 'B4 . . . . . - -'
			]
		},
		{
			voice: 'violino',
			vol: 0.032,
			on: [1],
			bars: [
				'E4 . . . . . . .', 'G4 . . . . . . .', 'E4 . . . . . . .', '- - - - G4 . E4 .',
				'C4 . . . E4 . . .', 'A4 . . . . . . .', 'G4 . . . . . . .', '- - - - B4 . A4 .',
				'G4 . . . . . . .', 'E4 . . . . . . .', 'E4 . . . . . . .', 'E4 . . . . . - -'
			]
		},
		{
			voice: 'violino',
			vol: 0.05,
			lead: true,
			on: [2],
			bars: [
				'A4 . . . C5 . E5 .', 'D5 . . C5 A4 . . .', 'B4 . . . . . . .', '- - - - - - - -',
				'G4 . . . C5 . E5 .', 'D5 . . . B4 . . .', 'A4 . . . F#4 . A4 .', 'A4 . . . . . - -',
				'C5 . . B4 A4 . . .', 'G4 . . . E4 . . .', 'G4 . F#4 . E4 . . .', 'E4 . . . . . - -'
			]
		},
		{ voice: 'harpa', vol: 0.13, on: [0, 1], bars: CHARNECA_HARP },
		{ voice: 'harpa', vol: 0.13, on: [2], bars: sparse(CHARNECA_B) },
		...both(3, [2], CHARNECA, CHARNECA_B, (c) => ({ voice: 'cordas', vol: 0.024, bars: hold(c, 0, 8) })),
		...both(3, [2], CHARNECA, CHARNECA_B, (c) => ({ voice: 'cordas', vol: 0.017, bars: hold(c, 1, 8) })),
		// A bell somewhere past the fog.
		{ voice: 'sino', vol: 0.03, on: [1, 2], bars: ['- - - - - - - -', '- - - - - - - -', '- - - - - - - -', '- - - - E5 . . .'] }
	]
};

const SERRA = 'Bm G Bm Bm Bm A G F#m Bm Bm G D Em F# Bm Bm';
const SERRA_B = 'Em Bm G D Em Bm F# F# G D Em Bm G F# Bm Bm';
const serra: Track = {
	id: 'serra',
	bpm: 72,
	beat: 2,
	steps: 6,
	passes: 3,
	level: 0.95,
	parts: [
		{
			voice: 'flauta',
			vol: 0.13,
			lead: true,
			on: [0, 1],
			bars: [
				'F#4 . B4 . D5 .', 'C#5 . . B4 G4 .', 'F#4 . . . . .', '- - - - - -',
				'F#4 . B4 . F#5 .', 'E5 . . D5 C#5 .', 'D5 . . . B4 .', 'C#5 . . . - -',
				'- - - - - -', 'D5 . C#5 . B4 .', 'G4 . . . B4 .', 'F#4 . . . . .',
				'E4 . F#4 . G4 .', 'F#4 . . . C#5 .', 'B4 . . . . .', '- - - - - -'
			]
		},
		{
			voice: 'violino',
			vol: 0.036,
			on: [1],
			bars: [
				'D4 . . . . .', 'B3 . . . . .', 'D4 . . . C#4 .', 'F#4 . . E4 D4 .',
				'D4 . . . . .', 'E4 . . . . .', 'G4 . . . . .', 'F#4 . . E4 C#4 .',
				'D4 . F#4 . B4 .', 'F#4 . . . . .', 'D4 . . . . .', 'D4 . . . . .',
				'B3 . . . . .', 'C#4 . . . . .', 'D4 . . . . .', 'D4 . C#4 . B3 .'
			]
		},
		{
			voice: 'violino',
			vol: 0.054,
			lead: true,
			on: [2],
			bars: [
				'G4 . B4 . E5 .', 'D5 . . C#5 B4 .', 'B4 . D5 . G5 .', 'F#5 . . E5 D5 .',
				'E5 . G5 . F#5 E5', 'F#5 . . D5 B4 .', 'A#4 . C#5 . F#5 .', 'E5 . . . C#5 .',
				'D5 . G5 . B5 .', 'A5 . . F#5 D5 .', 'G5 . F#5 . E5 .', 'D5 . . C#5 B4 .',
				'D5 . B4 . G4 .', 'A#4 . . C#5 F#4 .', 'B4 . . . . .', '- - - - - -'
			]
		},
		...both(3, [2], SERRA, SERRA_B, (c) => ({ voice: 'cordas', vol: 0.026, bars: hold(c, 0, 6) })),
		...both(3, [2], SERRA, SERRA_B, (c) => ({ voice: 'cordas', vol: 0.02, bars: hold(c, 2, 6) })),
		...both(3, [2], SERRA, SERRA_B, (c) => ({ voice: 'harpa', vol: 0.11, bars: waltz(c) })),
		{ voice: 'baixo', vol: 0.1, on: [2], bars: bass(SERRA_B, 6) },
		{ voice: 'sino', vol: 0.045, on: [0, 1], bars: ['- - - - - -', '- - - - - -', '- - - - - -', 'B4 . . . . .', '- - - - - -', '- - - - - -', '- - - - - -', 'F#4 . . . . .'] }
	]
};

const VILA = 'G G C G G Em D G G Am C D G C D G';
const VILA_B = 'Em Em Am D G C D D Em Em Am D C D G G';
const VILA_TUNE = [
	'D5 . G5 F#5', 'E5 D5 B4 D5', 'E5 . C5 E5', 'D5 . . -',
	'D5 . G5 A5', 'B5 A5 G5 E5', 'D5 F#5 A5 F#5', 'G5 . . -',
	'B5 . A5 G5', 'A5 G5 E5 .', 'G5 . E5 D5', 'E5 . . D5',
	'B4 D5 G5 F#5', 'E5 . C5 E5', 'D5 B4 A4 F#4', 'G4 . . -'
];
const vila: Track = {
	id: 'vila',
	bpm: 104,
	beat: 2,
	steps: 4,
	passes: 4,
	level: 0.72,
	parts: [
		{ voice: 'flauta', vol: 0.12, lead: true, on: [0, 1], bars: VILA_TUNE },
		{
			voice: 'violino',
			vol: 0.036,
			on: [1, 3],
			bars: [
				'B4 . . .', 'G4 . . .', 'G4 . . .', 'B4 . A4 G4',
				'B4 . . .', 'G4 . . .', 'F#4 . A4 .', 'B4 A4 G4 -',
				'D5 . . .', 'C5 . . .', 'G4 . . .', 'F#4 . A4 .',
				'G4 . . .', 'G4 . . .', 'F#4 . . .', 'D4 . G4 -'
			]
		},
		{
			voice: 'violino',
			vol: 0.05,
			lead: true,
			on: [2],
			bars: [
				'E5 . G5 F#5', 'E5 B4 . -', 'C5 . E5 A5', 'F#5 . D5 .',
				'G5 . B5 A5', 'G5 E5 C5 E5', 'D5 F#5 A5 F#5', 'D5 . . -',
				'E5 . G5 B5', 'B5 A5 G5 .', 'A5 . E5 C5', 'D5 F#5 A5 .',
				'G5 E5 C5 E5', 'D5 . F#5 A5', 'G5 . . D5', 'G4 . . -'
			]
		},
		{ voice: 'alaude', vol: 0.18, lead: true, on: [3], bars: VILA_TUNE },
		...both(4, [2], VILA, VILA_B, (c) => ({ voice: 'alaude', vol: 0.1, bars: over(c, ([a, b, x, d]) => `${a} ${x} ${b} ${d}`) })),
		...both(4, [2], VILA, VILA_B, (c) => ({ voice: 'baixo', vol: 0.15, bars: over(c, ([a, b]) => `${down(a)} - ${down(b)} -`) })),
		{ voice: 'harpa', vol: 0.07, on: [1], bars: ['- - - -', '- - - -', '- - - -', '- - - -', '- - - -', '- - - -', '- - - -', 'D5 B4 G4 D4'] },
		{ voice: 'tambor', vol: 0.09, on: [0, 1, 2], bars: ['b - t t', 'b - t -', 'b - t t', 'b k - k'] },
		{ voice: 'tambor', vol: 0.08, on: [3], bars: ['k - k -', 'k - k k'] }
	]
};

const FOGUEIRA = 'D G D A D A D D';
const FOGUEIRA_B = 'G D Em A G D A D';
const FOGUEIRA_TUNE = ['A5 . D6 . F#6 .', 'E6 . . D6 B5 .', 'A5 . . . . .', '- - - - - -', 'A5 . D6 . F#6 .', 'E6 . D6 . B5 .', 'D6 . . . . .', '- - - - - -'];
const fogueira: Track = {
	id: 'fogueira',
	bpm: 60,
	beat: 2,
	steps: 6,
	passes: 4,
	level: 1,
	parts: [
		{ voice: 'caixa', vol: 0.12, lead: true, on: [0, 2], bars: FOGUEIRA_TUNE },
		{ voice: 'flauta', vol: 0.1, on: [1], bars: ['F#4 . . . A4 .', 'B4 . . . G4 .', 'F#4 . . . . .', 'E4 . . . A4 .', 'D5 . . . A4 .', 'C#5 . . . . .', 'A4 . . . . .', '- - - - - -'] },
		{ voice: 'violino', vol: 0.036, on: [2], bars: ['F#4 . . . . .', 'G4 . . . . .', 'F#4 . . . D4 .', 'E4 . . . . .', 'F#4 . . . . .', 'E4 . . . . .', 'F#4 . . E4 D4 .', 'D4 . . . . -'] },
		{ voice: 'flauta', vol: 0.12, lead: true, on: [3], bars: ['B4 . . A4 G4 .', 'F#4 . . . A4 .', 'G4 . B4 . E5 .', 'C#5 . . . . .', 'D5 . . B4 G4 .', 'A4 . . F#4 D4 .', 'E4 . F#4 . G4 .', 'F#4 . . . . .'] },
		...both(4, [3], FOGUEIRA, FOGUEIRA_B, (c) => ({ voice: 'harpa', vol: 0.12, bars: waltz(c) })),
		...both(4, [3], FOGUEIRA, FOGUEIRA_B, (c) => ({ voice: 'cordas', vol: 0.017, bars: hold(c, 1, 6) })),
		...both(4, [3], FOGUEIRA, FOGUEIRA_B, (c) => ({ voice: 'cordas', vol: 0.012, bars: hold(c, 3, 6) }))
	]
};

const COMBATE = 'Dm C Dm G Dm C Am Dm Dm C Dm A Dm C Am Dm';
const COMBATE_B = 'Gm Gm Dm Dm Bb C Am A Gm Gm Dm Dm Bb C Dm Dm';
const COMBATE_TUNE = [
	'D5 . A4 D5 E5 F5', 'E5 . C5 G4 . C5', 'D5 . A4 F4 G4 A4', 'B4 . G4 D4 . -',
	'D5 . A4 D5 E5 F5', 'G5 . E5 C5 . E5', 'F5 E5 D5 E5 C5 A4', 'D5 . . . - -',
	'A5 . F5 D5 . F5', 'G5 . E5 C5 . E5', 'F5 . D5 A4 . D5', 'E5 . C#5 A4 . -',
	'A5 . F5 D5 E5 F5', 'G5 F5 E5 C5 D5 E5', 'F5 E5 D5 C5 B4 C5', 'D5 . . . - -'
];
const combate: Track = {
	id: 'combate',
	bpm: 132,
	beat: 3,
	steps: 6,
	passes: 4,
	level: 0.74,
	parts: [
		{ voice: 'violino', vol: 0.062, lead: true, on: [0, 1], bars: COMBATE_TUNE },
		{
			voice: 'flauta',
			vol: 0.075,
			on: [1],
			bars: [
				'A5 . . F5 . .', 'G5 . . E5 . .', 'A5 . . . . .', 'B5 . . G5 . .',
				'A5 . . F5 . .', 'E5 . . G5 . .', 'A5 . . C6 . .', 'A5 . . . - -',
				'D5 . . . . .', 'C5 . . E5 . .', 'D5 . . F5 . .', 'E5 . . C#5 . .',
				'D5 . . . . .', 'E5 . . . . .', 'C5 . . E5 . .', 'D5 . . A5 . -'
			]
		},
		{
			voice: 'violino',
			vol: 0.062,
			lead: true,
			on: [2],
			bars: [
				'G5 . D5 Bb4 . D5', 'G5 . A5 Bb5 . A5', 'F5 . A5 D5 . F5', 'A5 . . . . -',
				'F5 . D5 Bb4 . D5', 'G5 . E5 C5 . E5', 'C5 . E5 A5 . G5', 'E5 . . C#5 . -',
				'D5 . G5 Bb5 . G5', 'A5 G5 F5 G5 . D5', 'F5 . D5 A4 . D5', 'F5 . . A5 . -',
				'Bb5 . A5 F5 . D5', 'G5 . E5 C5 D5 E5', 'D5 . A4 D5 . E5', 'D5 . . . - -'
			]
		},
		{ voice: 'cordas', vol: 0.03, on: [2], bars: hold(COMBATE_B, 1, 6) },
		{ voice: 'cordas', vol: 0.024, on: [2], bars: hold(COMBATE_B, 3, 6) },
		// The last time it drops to the drum and the lute, and the fiddle comes back halfway.
		{ voice: 'alaude', vol: 0.12, on: [3], bars: over(COMBATE, ([a, b, c, d]) => `${c} ${b} ${d} ${c} ${b} ${a}`) },
		{ voice: 'violino', vol: 0.062, lead: true, on: [3], bars: COMBATE_TUNE.map((l, i) => (i < 8 ? '- - - - - -' : l)) },
		...both(4, [2], COMBATE, COMBATE_B, (c) => ({ voice: 'harpa', vol: 0.065, bars: over(c, ([a, b, x]) => `${a} ${b} ${x} ${a} ${b} ${x}`) })),
		...both(4, [2], COMBATE, COMBATE_B, (c) => ({ voice: 'baixo', vol: 0.17, bars: over(c, ([a, b]) => `${down(a)} - ${down(a)} ${down(b)} - ${down(a)}`) })),
		{ voice: 'tambor', vol: 0.13, on: [0, 1, 2], bars: ['b - t b t t', 'b - t b - t', 'b - t b t t', 'b t t b k k'] },
		{ voice: 'tambor', vol: 0.14, on: [3], bars: ['b - - b - t', 'b - t b - -', 'b - - b - t', 'b - t b t t'] }
	]
};

const GUARDIAO = 'Am D Am G F G Am Em Am D Am G F G Am Am';
const GUARDIAO_B = 'F G Am Am F G C E F G Am Dm Dm E Am Am';
const guardiao: Track = {
	id: 'guardiao',
	bpm: 138,
	beat: 3,
	steps: 6,
	passes: 3,
	level: 0.78,
	parts: [
		{
			voice: 'violino',
			vol: 0.064,
			lead: true,
			on: [0, 1],
			bars: [
				'E4 . A4 . . C5', 'B4 . . A4 . F#4', 'E4 . . . . .', '- - - G4 A4 B4',
				'C5 . . B4 . A4', 'G4 . . D5 . B4', 'A4 . B4 C5 . D5', 'E5 . . . . -',
				'E5 . A5 . . C6', 'B5 . . A5 . F#5', 'E5 . . . . .', '- - - D5 E5 D5',
				'C5 . D5 E5 . C5', 'D5 . B4 G4 . B4', 'A4 . . . . .', '- - - - - -'
			]
		},
		{
			voice: 'flauta',
			vol: 0.08,
			on: [1],
			bars: [
				'- - - - - -', '- - - - - -', '- - - C5 E5 A5', 'G5 . . D5 . -',
				'- - - - - -', '- - - - - -', '- - - - - -', '- - - G5 A5 B5',
				'A5 . . . . .', 'F#5 . . . . .', 'A5 . G5 E5 . C5', 'B4 . . . . -',
				'A5 . . . . .', 'B5 . . G5 . .', 'A5 . E5 C5 . E5', 'A4 . . . . -'
			]
		},
		{
			voice: 'violino',
			vol: 0.064,
			lead: true,
			on: [2],
			bars: [
				'A4 . C5 F5 . E5', 'D5 . . B4 . D5', 'C5 . E5 A5 . .', 'A5 . . G5 . E5',
				'F5 . E5 C5 . A4', 'B4 . D5 G5 . F5', 'E5 . . G5 . E5', 'E5 . . B4 . G#4',
				'A4 . C5 F5 . A5', 'G5 . . D5 . G5', 'A5 . E5 C5 . E5', 'F5 . D5 A4 . D5',
				'D5 . F5 A5 . F5', 'E5 . G#5 B5 . G#5', 'A5 . . . . .', '- - - - - -'
			]
		},
		...both(3, [2], GUARDIAO, GUARDIAO_B, (c) => ({ voice: 'cordas', vol: 0.03, bars: hold(c, 0, 6) })),
		...both(3, [2], GUARDIAO, GUARDIAO_B, (c) => ({ voice: 'cordas', vol: 0.02, bars: hold(c, 2, 6) })),
		...both(3, [2], GUARDIAO, GUARDIAO_B, (c) => ({ voice: 'harpa', vol: 0.07, bars: harp6(c) })),
		...both(3, [2], GUARDIAO, GUARDIAO_B, (c) => ({ voice: 'baixo', vol: 0.18, bars: over(c, ([a]) => `${down(a)} - ${down(a)} ${down(a)} - ${down(a)}`) })),
		{ voice: 'tambor', vol: 0.16, bars: ['b - b t - t', 'b - b t t t', 'b - b t - t', 'b b b t b t'] }
	]
};

// The Invernia, first phase: five in a bar, cold and crooked.
const MANTO = 'Bm F#m G Bm Bm G F# Bm';
const MANTO_B = 'Em Bm C G Em Bm F# F#';
const manto: Track = {
	id: 'manto',
	bpm: 120,
	beat: 2,
	steps: 10,
	passes: 3,
	level: 0.82,
	parts: [
		{
			voice: 'violino',
			vol: 0.058,
			lead: true,
			on: [0, 1],
			bars: [
				'F#5 . . D5 . . C#5 . B4 .', 'C#5 . . . . . - - - -', 'G5 . . F#5 . . D5 . C#5 .', 'B4 . . . . . - - A#4 .',
				'B4 . . D5 . . F#5 . E5 .', 'D5 . . C#5 . . G4 . B4 .', 'A#4 . . C#5 . . E5 . C#5 .', 'B4 . . . . . - - - -'
			]
		},
		{
			voice: 'flauta',
			vol: 0.07,
			on: [1],
			bars: [
				'B5 . . . . . . . . .', 'A5 . . . . . F#5 . . .', 'B5 . . . . . . . . .', 'F#5 . . . . . - - - -',
				'F#5 . . . . . . . . .', 'G5 . . . . . D5 . . .', 'C#5 . . . . . . . . .', 'B4 . . . . . - - - -'
			]
		},
		{
			voice: 'violino',
			vol: 0.058,
			lead: true,
			on: [2],
			bars: [
				'G5 . . E5 . . B4 . E5 .', 'F#5 . . D5 . . B4 . . .', 'E5 . . G5 . . E5 . C5 .', 'D5 . . B4 . . G4 . . .',
				'G4 . . B4 . . E5 . G5 .', 'F#5 . . B5 . . A5 . F#5 .', 'C#5 . . E5 . . A#4 . C#5 .', 'F#4 . . . . . - - - -'
			]
		},
		...both(3, [2], MANTO, MANTO_B, (c) => ({ voice: 'cordas', vol: 0.03, bars: hold(c, 0, 10) })),
		...both(3, [2], MANTO, MANTO_B, (c) => ({ voice: 'cordas', vol: 0.022, bars: hold(c, 2, 10) })),
		...both(3, [2], MANTO, MANTO_B, (c) => ({ voice: 'baixo', vol: 0.18, bars: over(c, ([a]) => `${down(a)} . - ${down(a)} . - ${down(a)} - ${down(a)} -`) })),
		{ voice: 'sino', vol: 0.045, on: [0, 1], bars: ['B5 . . . . . . . . .', '- - - - - - - - - -', '- - - - - - F#5 . . .', '- - - - - - - - - -'] },
		{ voice: 'tambor', vol: 0.15, bars: ['b - - b - - t - t -', 'b - - b - - t - - -'] }
	]
};

// The second phase: the theme comes back in major, one voice more with each quarter of the
// life she loses.
const CORACAO = 'D G D A D G Bm A D Bm G D G A D D';
const coracao: Track = {
	id: 'coracao',
	bpm: 120,
	beat: 3,
	steps: 6,
	passes: 2,
	level: 0.86,
	parts: [
		{ voice: 'tambor', vol: 0.15, bars: ['b - t b t t', 'b - t b - t'] },
		...both(2, [1], CORACAO, TEMA_B, (c) => ({ voice: 'baixo', vol: 0.17, bars: jig(c) })),
		...both(2, [1], CORACAO, TEMA_B, (c) => ({ voice: 'harpa', vol: 0.09, bars: harp6(c) })),
		{
			voice: 'violino',
			vol: 0.058,
			lead: true,
			from: 1,
			on: [0],
			bars: [
				'A4 . D5 . . F#5', 'E5 . . D5 . B4', 'A4 . . . . .', '- - - F#4 G4 A4',
				'A4 . D5 . . A5', 'G5 . . F#5 . E5', 'F#5 . . D5 . F#5', 'E5 . . . . -',
				'F#5 . A5 . . G5', 'F#5 . . E5 . D5', 'B4 . D5 . . E5', 'F#5 . . . . .',
				'G5 . F#5 . . D5', 'E5 . . D5 . B4', 'A4 . D5 . . .', 'D5 . . - - -'
			]
		},
		{
			voice: 'violino',
			vol: 0.058,
			lead: true,
			from: 1,
			on: [1],
			bars: [
				'B4 . D5 G5 . .', 'F#5 . E5 D5 . .', 'E5 . F#5 G5 . E5', 'D5 . . B4 . .',
				'B4 . D5 G5 . .', 'A5 . F#5 D5 . F#5', 'E5 . F#5 E5 . C#5', 'A4 . . C#5 . -',
				'D5 . F#5 B5 . .', 'A5 . . F#5 . C#5', 'G5 . A5 B5 . G5', 'F#5 . E5 D5 . .',
				'B4 . D5 G5 . A5', 'E5 . . A5 . G5', 'F#5 . E5 D5 . .', 'D5 . . . - -'
			]
		},
		...both(2, [1], CORACAO, TEMA_B, (c) => ({ voice: 'cordas', vol: 0.028, from: 2, bars: hold(c, 1, 6) })),
		...both(2, [1], CORACAO, TEMA_B, (c) => ({ voice: 'cordas', vol: 0.022, from: 2, bars: hold(c, 3, 6) })),
		{
			voice: 'flauta',
			vol: 0.12,
			from: 3,
			on: [0],
			bars: [
				'F#5 . A5 . . .', 'G5 . . . . .', 'F#5 . . E5 . F#5', 'E5 . . . . .',
				'F#5 . A5 . . D6', 'B5 . . A5 . G5', 'A5 . . F#5 . A5', 'A5 . . . . -',
				'A5 . D6 . . B5', 'A5 . . G5 . F#5', 'G5 . B5 . . G5', 'A5 . . . . .',
				'B5 . A5 . . G5', 'G5 . . F#5 . E5', 'F#5 . A5 . . .', 'F#5 . . - - -'
			]
		},
		{
			voice: 'flauta',
			vol: 0.11,
			from: 3,
			on: [1],
			bars: [
				'D5 . . . . .', 'A5 . . . . .', 'B5 . . . . .', 'F#5 . . . . .',
				'D6 . . B5 . .', 'A5 . . . . .', 'C#6 . . . . .', 'A5 . . . . .',
				'F#5 . . . . .', 'C#6 . . A5 . .', 'D6 . . . . .', 'A5 . . . . .',
				'B5 . . . . .', 'A5 . . C#6 . .', 'D6 . . A5 . .', 'F#5 . . . . -'
			]
		},
		{ voice: 'sino', vol: 0.045, from: 3, bars: ['D5 . . . . .', '- - - - - -', '- - - - - -', '- - - - - -'] }
	]
};

const vitoria: Track = {
	id: 'vitoria',
	bpm: 84,
	beat: 2,
	steps: 6,
	level: 1.05,
	once: true,
	parts: [
		{
			voice: 'sino',
			vol: 0.1,
			bars: ['A5 . D6 . F#6 .', 'E6 . D6 . B5 .', 'A5 . . . . .', 'A5 . D6 . F#6 .', 'E6 . D6 . B5 .', 'D6 . . . . .', '- - - - - -', 'D6 . . . . .']
		},
		{
			voice: 'flauta',
			vol: 0.14,
			bars: ['- - - - - -', '- - - - - -', '- - - - F#4 G4', 'A4 . D5 . F#5 .', 'E5 . . D5 B4 .', 'A4 . D5 . . .', 'D5 . . . . .', '- - - - - -']
		},
		{ voice: 'harpa', vol: 0.13, bars: [...harp6('D G D D G D D'), 'D3 A3 D4 F#4 A4 D5'] },
		{ voice: 'cordas', vol: 0.024, bars: hold('D G D D G D D D', 1, 6) },
		{ voice: 'cordas', vol: 0.02, bars: hold('D G D D G D D D', 3, 6) },
		{ voice: 'baixo', vol: 0.13, bars: bass('D G D D G D D D', 6) }
	]
};

const derrota: Track = {
	id: 'derrota',
	bpm: 58,
	beat: 2,
	steps: 6,
	level: 0.95,
	once: true,
	parts: [
		{ voice: 'flauta', vol: 0.14, bars: ['F#4 . B4 . D5 .', 'D5 . C#5 . B4 .', 'G4 . . . . .', 'F#4 . . . . .', '- - - - - -'] },
		{ voice: 'cordas', vol: 0.02, bars: hold('Bm Bm G Bm Bm', 0, 6) },
		{ voice: 'cordas', vol: 0.015, bars: hold('Bm Bm G Bm Bm', 2, 6) },
		{ voice: 'harpa', vol: 0.1, bars: ['- - - - - -', '- - - - - -', '- - - - - -', '- - - - - -', 'B2 F#3 B3 D4 F#4 B4'] }
	]
};

export const tracks: Record<string, Track> = Object.fromEntries(
	[tema, trigal, bosque, charneca, serra, vila, fogueira, combate, guardiao, manto, coracao, vitoria, derrota].map((t) => [t.id, t])
);

export interface Note {
	step: number;
	note: string;
	len: number;
}

/** A bar's line as notes. */
export function read(line: string, steps: number): Note[] {
	const out: Note[] = [];
	line.trim()
		.split(/\s+/)
		.slice(0, steps)
		.forEach((tok, step) => {
			if (tok === '.') {
				const last = out[out.length - 1];
				if (last && last.step + last.len === step) last.len++;
			} else if (tok !== '-') out.push({ step, note: tok, len: 1 });
		});
	return out;
}
