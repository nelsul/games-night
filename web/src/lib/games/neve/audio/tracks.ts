// The game's music, written as notes. A track is a loop of bars; each part is one voice with
// a line of steps per bar (an eighth note each). A note name starts a note, "." holds it one
// more step and "-" is silence. Drums: b is the palm, t the fingers, k a clap.
//
// One theme runs through all of it, the Theme of the Bell: seven notes, the 5th, 8th, 10th,
// 9th, 8th, 6th and 5th of the scale, three steps up like the road and back to where it
// began. The title has it whole; the regions have pieces of it, each in its own mode; the
// guardians and the mountain have it in minor; and it comes back in major, one voice more at
// a time, while the Invernia gives way. All of it was written for this game.
import type { Voice } from './voices';

export interface Part {
	voice: Voice;
	/** One line of steps per bar; shorter than the track, it repeats. */
	bars: string[];
	vol: number;
	/** Only from this intensity up (Music.build): the Invernia's second phase. */
	from?: number;
	/** The melody: after the First Snow a bell doubles it. */
	lead?: boolean;
}

export interface Track {
	id: string;
	/** Beats a minute, and the steps in a beat: 2 in simple time, 3 in compound. */
	bpm: number;
	beat: 2 | 3;
	steps: number;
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

const tema: Track = {
	id: 'tema',
	bpm: 84,
	beat: 2,
	steps: 6,
	level: 0.95,
	parts: [
		{
			voice: 'flauta',
			vol: 0.15,
			lead: true,
			bars: [
				'A4 . D5 . F#5 .',
				'E5 . . D5 B4 .',
				'A4 . . . . .',
				'- - - - F#4 G4',
				'A4 . D5 . A5 .',
				'G5 . . F#5 E5 .',
				'F#5 . . . D5 .',
				'E5 . . . - -',
				'F#5 . A5 . G5 .',
				'F#5 . . E5 D5 .',
				'B4 . D5 . E5 .',
				'F#5 . . . . .',
				'G5 . F#5 . D5 .',
				'E5 . . D5 B4 .',
				'A4 . D5 . . .',
				'- - - - - -'
			]
		},
		{ voice: 'harpa', vol: 0.12, bars: waltz('D G D A D Em Bm A D Bm G D G A D D') },
		{ voice: 'cordas', vol: 0.018, bars: hold('D G D A D Em Bm A D Bm G D G A D D', 1, 6) },
		{ voice: 'cordas', vol: 0.014, bars: hold('D G D A D Em Bm A D Bm G D G A D D', 3, 6) },
		{ voice: 'baixo', vol: 0.09, bars: bass('D G D A D Em Bm A D Bm G D G A D D', 6) }
	]
};

const trigal: Track = {
	id: 'trigal',
	bpm: 96,
	beat: 3,
	steps: 6,
	level: 0.8,
	parts: [
		{
			voice: 'flauta',
			vol: 0.13,
			lead: true,
			bars: [
				'A4 . D5 . . E5',
				'F#5 . E5 D5 . B4',
				'C5 . . B4 . G4',
				'A4 . . . . -',
				'A4 . D5 . . F#5',
				'G5 . F#5 E5 . D5',
				'E5 . C5 D5 . .',
				'D5 . . - - -',
				'- - - - - -',
				'- - - - - -',
				'A4 . D5 F#5 . A5',
				'G5 . E5 C5 . E5',
				'D5 . B4 G4 . B4',
				'A4 . . C5 . B4',
				'A4 . G4 E4 . G4',
				'D4 . . . . -'
			]
		},
		{
			voice: 'violino',
			vol: 0.03,
			bars: [
				'- - - - - -', '- - - - - -', '- - - - - -', '- - - E4 F#4 G4',
				'F#4 . . . . .', 'G4 . . . . .', 'G4 . . F#4 . .', 'F#4 . . - - -',
				'D5 . A4 F#4 . A4', 'B4 . G4 D4 . G4', 'F#4 . . . . .', 'E4 . . . . .',
				'D4 . . . . .', 'E4 . . . . .', 'E4 . . C4 . .', 'D4 . . . . -'
			]
		},
		{ voice: 'harpa', vol: 0.1, bars: harp6('D D C D D G C D D G D C G Am C D') },
		{ voice: 'baixo', vol: 0.1, bars: jig('D D C D D G C D D G D C G Am C D') },
		{ voice: 'tambor', vol: 0.09, bars: ['b - - t - -', 'b - - t - t'] }
	]
};

const bosque: Track = {
	id: 'bosque',
	bpm: 88,
	beat: 3,
	steps: 6,
	level: 0.82,
	parts: [
		{
			voice: 'violino',
			vol: 0.05,
			lead: true,
			bars: [
				'D4 . G4 . . Bb4',
				'A4 . . G4 . E4',
				'D4 . . . . .',
				'- - - - F4 G4',
				'A4 . . Bb4 . A4',
				'G4 . F4 D4 . .',
				'E4 . . F4 . E4',
				'D4 . . . - -',
				'D5 . . Bb4 . G4',
				'A4 . . F4 . .',
				'G4 . Bb4 D5 . C5',
				'Bb4 . A4 G4 . .',
				'- - - - - -',
				'D4 . G4 A4 . Bb4',
				'A4 . G4 F4 . E4',
				'G4 . . . . -'
			]
		},
		{ voice: 'harpa', vol: 0.11, bars: harp6('Gm C Gm Gm F Dm C Gm Bb F Gm Dm Gm C F Gm') },
		{ voice: 'cordas', vol: 0.02, bars: hold('Gm C Gm Gm F Dm C Gm Bb F Gm Dm Gm C F Gm', 1, 6) },
		{ voice: 'baixo', vol: 0.09, bars: bass('Gm C Gm Gm F Dm C Gm Bb F Gm Dm Gm C F Gm', 6) },
		{ voice: 'tambor', vol: 0.05, bars: ['b - - - - -', '- - - t - -'] }
	]
};

const charneca: Track = {
	id: 'charneca',
	bpm: 66,
	beat: 2,
	steps: 8,
	level: 0.95,
	parts: [
		{
			voice: 'flauta',
			vol: 0.1,
			lead: true,
			bars: [
				'- - - - - - - -',
				'B4 . . . E5 . . .',
				'G5 . . F#5 E5 . . .',
				'- - - - - - - -',
				'- - - - - - - -',
				'E5 . . . C5 . . .',
				'B4 . . . . . . .',
				'- - - - - - - -',
				'- - - - - - - -',
				'B4 . E5 . G5 . . .',
				'F#5 . . E5 C5 . . .',
				'B4 . . . . . - -'
			]
		},
		{
			voice: 'harpa',
			vol: 0.11,
			bars: [
				'E3 . B3 . . . G4 .', '- - - - - - - -', 'C3 . G3 . . . E4 .', '- - - - B4 . . .',
				'A2 . E4 . . . C4 .', '- - - - - - - -', 'E3 . B3 . . . . .', '- - - - G4 . F#4 .',
				'E3 . B3 . . . G4 .', '- - - - - - - -', 'C3 . G3 . . . E4 .', 'E3 . . . B3 . . .'
			]
		},
		{ voice: 'cordas', vol: 0.02, bars: hold('Em Em C C Am Am Em Em Em Em C Em', 0, 8) },
		{ voice: 'cordas', vol: 0.014, bars: hold('Em Em C C Am Am Em Em Em Em C Em', 1, 8) }
	]
};

const serra: Track = {
	id: 'serra',
	bpm: 72,
	beat: 2,
	steps: 6,
	level: 0.95,
	parts: [
		{
			voice: 'flauta',
			vol: 0.12,
			lead: true,
			bars: [
				'F#4 . B4 . D5 .',
				'C#5 . . B4 G4 .',
				'F#4 . . . . .',
				'- - - - - -',
				'F#4 . B4 . F#5 .',
				'E5 . . D5 C#5 .',
				'D5 . . . B4 .',
				'C#5 . . . - -',
				'- - - - - -',
				'D5 . C#5 . B4 .',
				'G4 . . . B4 .',
				'F#4 . . . . .',
				'E4 . F#4 . G4 .',
				'F#4 . . . C#5 .',
				'B4 . . . . .',
				'- - - - - -'
			]
		},
		{ voice: 'cordas', vol: 0.026, bars: hold('Bm G Bm Bm Bm A G F#m Bm Bm G D Em F# Bm Bm', 0, 6) },
		{ voice: 'cordas', vol: 0.02, bars: hold('Bm G Bm Bm Bm A G F#m Bm Bm G D Em F# Bm Bm', 2, 6) },
		{ voice: 'harpa', vol: 0.09, bars: waltz('Bm G Bm Bm Bm A G F#m Bm Bm G D Em F# Bm Bm') },
		{ voice: 'sino', vol: 0.05, bars: ['- - - - - -', '- - - - - -', '- - - - - -', 'B4 . . . . .', '- - - - - -', '- - - - - -', '- - - - - -', 'F#4 . . . . .'] }
	]
};

const vila: Track = {
	id: 'vila',
	bpm: 104,
	beat: 2,
	steps: 4,
	level: 0.72,
	parts: [
		{
			voice: 'flauta',
			vol: 0.11,
			lead: true,
			bars: [
				'D5 . G5 F#5', 'E5 D5 B4 D5', 'E5 . C5 E5', 'D5 . . -',
				'D5 . G5 A5', 'B5 A5 G5 E5', 'D5 F#5 A5 F#5', 'G5 . . -',
				'B5 . A5 G5', 'A5 G5 E5 .', 'G5 . E5 D5', 'E5 . . D5',
				'B4 D5 G5 F#5', 'E5 . C5 E5', 'D5 B4 A4 F#4', 'G4 . . -'
			]
		},
		{
			voice: 'alaude',
			vol: 0.09,
			bars: over('G G C G G Em D G G Am C D G C D G', ([a, b, c, d]) => `${a} ${c} ${b} ${d}`)
		},
		{ voice: 'baixo', vol: 0.12, bars: over('G G C G G Em D G G Am C D G C D G', ([a, b]) => `${down(a)} - ${down(b)} -`) },
		{ voice: 'tambor', vol: 0.09, bars: ['b - t t', 'b - t -', 'b - t t', 'b k - k'] }
	]
};

const fogueira: Track = {
	id: 'fogueira',
	bpm: 60,
	beat: 2,
	steps: 6,
	level: 1,
	parts: [
		{
			voice: 'caixa',
			vol: 0.12,
			lead: true,
			bars: ['A5 . D6 . F#6 .', 'E6 . . D6 B5 .', 'A5 . . . . .', '- - - - - -', 'A5 . D6 . F#6 .', 'E6 . D6 . B5 .', 'D6 . . . . .', '- - - - - -']
		},
		{ voice: 'harpa', vol: 0.09, bars: waltz('D G D A D A D D') },
		{ voice: 'cordas', vol: 0.012, bars: hold('D G D A D A D D', 1, 6) }
	]
};

const combate: Track = {
	id: 'combate',
	bpm: 132,
	beat: 3,
	steps: 6,
	level: 0.74,
	parts: [
		{
			voice: 'violino',
			vol: 0.06,
			lead: true,
			bars: [
				'D5 . A4 D5 E5 F5', 'E5 . C5 G4 . C5', 'D5 . A4 F4 G4 A4', 'B4 . G4 D4 . -',
				'D5 . A4 D5 E5 F5', 'G5 . E5 C5 . E5', 'F5 E5 D5 E5 C5 A4', 'D5 . . . - -',
				'A5 . F5 D5 . F5', 'G5 . E5 C5 . E5', 'F5 . D5 A4 . D5', 'E5 . C#5 A4 . -',
				'A5 . F5 D5 E5 F5', 'G5 F5 E5 C5 D5 E5', 'F5 E5 D5 C5 B4 C5', 'D5 . . . - -'
			]
		},
		{ voice: 'harpa', vol: 0.075, bars: over('Dm C Dm G Dm C Am Dm Dm C Dm A Dm C Am Dm', ([a, b, c]) => `${a} ${b} ${c} ${a} ${b} ${c}`) },
		{ voice: 'baixo', vol: 0.13, bars: over('Dm C Dm G Dm C Am Dm Dm C Dm A Dm C Am Dm', ([a, b]) => `${down(a)} - ${down(a)} ${down(b)} - ${down(a)}`) },
		{ voice: 'tambor', vol: 0.13, bars: ['b - t b t t', 'b - t b - t'] }
	]
};

const guardiao: Track = {
	id: 'guardiao',
	bpm: 138,
	beat: 3,
	steps: 6,
	level: 0.78,
	parts: [
		{
			voice: 'violino',
			vol: 0.062,
			lead: true,
			bars: [
				'E4 . A4 . . C5', 'B4 . . A4 . F#4', 'E4 . . . . .', '- - - G4 A4 B4',
				'C5 . . B4 . A4', 'G4 . . D5 . B4', 'A4 . B4 C5 . D5', 'E5 . . . . -',
				'E5 . A5 . . C6', 'B5 . . A5 . F#5', 'E5 . . . . .', '- - - D5 E5 D5',
				'C5 . D5 E5 . C5', 'D5 . B4 G4 . B4', 'A4 . . . . .', '- - - - - -'
			]
		},
		{ voice: 'cordas', vol: 0.03, bars: hold('Am D Am G F G Am Em Am D Am G F G Am Am', 0, 6) },
		{ voice: 'cordas', vol: 0.02, bars: hold('Am D Am G F G Am Em Am D Am G F G Am Am', 2, 6) },
		{ voice: 'harpa', vol: 0.06, bars: harp6('Am D Am G F G Am Em Am D Am G F G Am Am') },
		{ voice: 'baixo', vol: 0.15, bars: over('Am D Am G F G Am Em Am D Am G F G Am Am', ([a]) => `${down(a)} - ${down(a)} ${down(a)} - ${down(a)}`) },
		{ voice: 'tambor', vol: 0.16, bars: ['b - b t - t', 'b - b t t t', 'b - b t - t', 'b b b t b t'] }
	]
};

// The Invernia, first phase: five in a bar, cold and crooked.
const manto: Track = {
	id: 'manto',
	bpm: 120,
	beat: 2,
	steps: 10,
	level: 0.82,
	parts: [
		{
			voice: 'violino',
			vol: 0.055,
			lead: true,
			bars: [
				'F#5 . . D5 . . C#5 . B4 .', 'C#5 . . . . . - - - -', 'G5 . . F#5 . . D5 . C#5 .', 'B4 . . . . . - - A#4 .',
				'B4 . . D5 . . F#5 . E5 .', 'D5 . . C#5 . . G4 . B4 .', 'A#4 . . C#5 . . E5 . C#5 .', 'B4 . . . . . - - - -'
			]
		},
		{ voice: 'cordas', vol: 0.03, bars: hold('Bm F#m G Bm Bm G F# Bm', 0, 10) },
		{ voice: 'cordas', vol: 0.022, bars: hold('Bm F#m G Bm Bm G F# Bm', 2, 10) },
		{ voice: 'baixo', vol: 0.15, bars: over('Bm F#m G Bm Bm G F# Bm', ([a]) => `${down(a)} . - ${down(a)} . - ${down(a)} - ${down(a)} -`) },
		{ voice: 'sino', vol: 0.05, bars: ['B5 . . . . . . . . .', '- - - - - - - - - -', '- - - - - - F#5 . . .', '- - - - - - - - - -'] },
		{ voice: 'tambor', vol: 0.15, bars: ['b - - b - - t - t -', 'b - - b - - t - - -'] }
	]
};

// The second phase: the theme comes back in major, one voice more with each quarter of the
// life she loses.
const coracao: Track = {
	id: 'coracao',
	bpm: 120,
	beat: 3,
	steps: 6,
	level: 0.86,
	parts: [
		{ voice: 'tambor', vol: 0.15, bars: ['b - t b t t', 'b - t b - t'] },
		{ voice: 'baixo', vol: 0.14, bars: jig('D G D A D G Bm A D Bm G D G A D D') },
		{ voice: 'harpa', vol: 0.08, bars: harp6('D G D A D G Bm A D Bm G D G A D D') },
		{
			voice: 'violino',
			vol: 0.055,
			lead: true,
			from: 1,
			bars: [
				'A4 . D5 . . F#5', 'E5 . . D5 . B4', 'A4 . . . . .', '- - - F#4 G4 A4',
				'A4 . D5 . . A5', 'G5 . . F#5 . E5', 'F#5 . . D5 . F#5', 'E5 . . . . -',
				'F#5 . A5 . . G5', 'F#5 . . E5 . D5', 'B4 . D5 . . E5', 'F#5 . . . . .',
				'G5 . F#5 . . D5', 'E5 . . D5 . B4', 'A4 . D5 . . .', 'D5 . . - - -'
			]
		},
		{ voice: 'cordas', vol: 0.028, from: 2, bars: hold('D G D A D G Bm A D Bm G D G A D D', 1, 6) },
		{ voice: 'cordas', vol: 0.022, from: 2, bars: hold('D G D A D G Bm A D Bm G D G A D D', 3, 6) },
		{
			voice: 'flauta',
			vol: 0.12,
			from: 3,
			bars: [
				'F#5 . A5 . . .', 'G5 . . . . .', 'F#5 . . E5 . F#5', 'E5 . . . . .',
				'F#5 . A5 . . D6', 'B5 . . A5 . G5', 'A5 . . F#5 . A5', 'A5 . . . . -',
				'A5 . D6 . . B5', 'A5 . . G5 . F#5', 'G5 . B5 . . G5', 'A5 . . . . .',
				'B5 . A5 . . G5', 'G5 . . F#5 . E5', 'F#5 . A5 . . .', 'F#5 . . - - -'
			]
		},
		{ voice: 'sino', vol: 0.05, from: 3, bars: ['D5 . . . . .', '- - - - - -', 'A4 . . . . .', '- - - - - -'] }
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
		{ voice: 'harpa', vol: 0.11, bars: harp6('D G D D A D D D') },
		{ voice: 'cordas', vol: 0.022, bars: hold('D G D D A D D D', 1, 6) },
		{ voice: 'cordas', vol: 0.018, bars: hold('D G D D A D D D', 3, 6) },
		{ voice: 'baixo', vol: 0.1, bars: bass('D G D D A D D D', 6) }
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
		{
			voice: 'flauta',
			vol: 0.14,
			bars: ['F#4 . B4 . D5 .', '. . C#5 . B4 .', 'G4 . . . . .', 'F#4 . . . . .', '- - - - - -']
		}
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
