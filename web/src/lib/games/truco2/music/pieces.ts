// Truco 2's music, all original: what a roda plays at the back of a boteco while the
// cards go down. Each piece writes one bar at a time; some parts change every time a
// piece comes round, so a long match doesn't hear one loop forever.
//   samba     the match: a samba de mesa in G, the tune on the bandolim and the flute
//   saideira  the end of the match: the last one before closing, slow, violão and flute
//
// A bar here is 16 steps, a 16th each: two bars of a samba's 2/4.
import { line, rand, type Note, type Piece, type Writer } from './engine';

// Chords as a cavaquinho holds them (D G B D, from the fourth string up), and the note
// the seven-string plays under each.
const CHORD: Record<string, number[]> = {
	G6: [62, 67, 71, 76],
	Gmaj7: [62, 67, 71, 78],
	G7: [62, 67, 71, 77],
	'G/D': [62, 67, 71, 76],
	E7: [62, 68, 71, 76],
	Am7: [67, 69, 72, 76],
	A7: [64, 67, 69, 73],
	D7: [66, 69, 72, 74],
	C6: [67, 69, 72, 76],
	Cmaj7: [64, 67, 71, 76],
	Cm6: [63, 67, 69, 72],
	'C#dim': [64, 67, 70, 73],
	Bm7: [62, 66, 69, 71]
};
const ROOT: Record<string, number> = {
	G6: 43,
	Gmaj7: 43,
	G7: 43,
	'G/D': 38,
	E7: 40,
	Am7: 45,
	A7: 45,
	D7: 38,
	C6: 36,
	Cmaj7: 36,
	Cm6: 36,
	'C#dim': 37,
	Bm7: 47
};
// The second note the bass leans on: the fifth, or what the chord has in its place.
const FIFTH: Record<string, number> = { 'C#dim': 6, 'G/D': 5 };
const fifth = (chord: string) => ROOT[chord] + (FIFTH[chord] ?? 7);
// Hands, not a machine: a stroke lands a few milliseconds off the grid.
const near = (step: number) => step + rand(-0.035, 0.035);
/** A bar's chords: each from its step on. */
type Bar = [number, string][];
const chordAt = (bar: Bar, step: number) => bar.reduce((c, [s, name]) => (s <= step ? name : c), bar[0][1]);

// The cavaquinho's strokes: down the strings, or back up across the three thin ones.
function stroke(n: Writer, step: number, chord: string, vel: number, up: boolean) {
	const notes = up ? CHORD[chord].slice(1).reverse() : CHORD[chord];
	const at = near(step);
	notes.forEach((x, k) => n('cavaco', at + k * 0.07, x, 1, vel * (1 - k * 0.07)));
}
// The violão's fingers on the three middle strings, all but together.
function pinch(n: Writer, step: number, chord: string, len: number, vel: number) {
	CHORD[chord].slice(0, 3).forEach((x, k) => n('violao', step + k * 0.04, x - 12, len, vel));
}
// The tune on the bandolim: a long note is held the only way a bandolim can, by picking
// it again and again.
function picked(n: Writer, notes: Note[], vel: number, up = 0) {
	for (const x of notes) {
		n('bandolim', x.step, x.midi + up, Math.min(x.len, 2), vel);
		if (x.len >= 4) for (let k = 0.5; k < x.len - 0.5; k += 0.5) n('bandolim', x.step + k, x.midi + up, 1, vel * rand(0.4, 0.5));
	}
}

// ---------- Samba da Mesa: samba in G major, A A B A ----------
const A: Bar[] = [[[0, 'G6']], [[0, 'E7']], [[0, 'Am7']], [[0, 'D7']], [[0, 'G6']], [[0, 'E7']], [[0, 'Am7'], [8, 'D7']], [[0, 'G6'], [12, 'D7']]];
const B: Bar[] = [[[0, 'C6']], [[0, 'C#dim']], [[0, 'G/D']], [[0, 'E7']], [[0, 'A7']], [[0, 'D7']], [[0, 'G6']], [[0, 'D7']]];
const sambaBars: Bar[] = [...A, ...A, ...B, ...A];
const tuneA = [
	'r:2 D5:1 G5:1 B5:3 A5:1 G5:2 E5:2 D5:4',
	'r:2 E5:1 G#5:1 B5:3 A5:1 G#5:2 F5:2 E5:4',
	'r:1 A4:1 C5:1 E5:1 A5:3 G5:1 E5:2 C5:2 E5:4',
	'D5:3 F#5:1 A5:2 C6:2 B5:1 A5:1 F#5:2 D5:2 r:2',
	'r:2 B4:1 D5:1 G5:3 F#5:1 G5:2 B5:2 D6:4',
	'D6:3 B5:1 G#5:2 E5:2 F5:1 E5:1 D5:2 B4:2 r:2',
	'C5:2 E5:1 A5:3 G5:2 F#5:2 A5:1 C6:3 A5:2',
	'B5:3 G5:1 D5:2 B4:2 G4:4 r:4'
].map((s) => line(s));
const tuneB = [
	'E5:4 G5:2 A5:2 C6:6 A5:2',
	'A#5:4 G5:2 E5:2 C#5:6 E5:2',
	'D5:2 G5:1 B5:3 D6:2 B5:2 G5:1 B5:3 G5:2',
	'G#5:3 B5:1 E6:4 D6:2 B5:2 G#5:2 E5:2',
	'C#5:2 E5:1 G5:3 E5:2 C#5:2 E5:1 A5:3 G5:2',
	'F#5:2 A5:1 C6:3 A5:2 F#5:1 E5:1 D5:2 E5:2 F#5:2',
	'G5:3 B5:1 D6:4 B5:2 G5:2 E5:2 D5:2',
	'D5:2 E5:1 F#5:1 A5:2 C6:2 B5:2 A5:2 F#5:2 A5:2'
].map((s) => line(s));
// The cavaquinho's levada, and the tamborim's teleco-teco: one bar of 16 steps each.
const LEVADA = [0.9, 0, 0.5, 0.7, 0, 0.6, 0.8, 0, 0.9, 0, 0.5, 0.7, 0, 0.6, 0.8, 0];
const TELECO = [1, 0, 0.7, 0.8, 0, 0.9, 0, 0.7, 0, 0.9, 0, 0.7, 0.8, 0, 0.9, 0];

export const SAMBA: Piece = {
	id: 'samba',
	name: 'Samba da Mesa',
	bpm: 98,
	bars: 32,
	score(n, bar, loop) {
		const chords = sambaBars[bar];
		const part = bar >> 3; // 0 and 1 the A, 2 the B, 3 the A again
		const k = bar & 7;
		// The roda takes a moment to form: the first time, the batucada comes in by ear.
		const opening = loop === 0 && part === 0;

		// Surdo: a muffled first beat and the open answer on the second.
		for (const beat of [0, 8]) {
			n('surdo', beat, 0, 1, 0.55);
			n('surdo', beat + 4, 1, 1, 0.95);
		}
		if (k === 7) n('surdo', 15, 0, 1, 0.4);
		// Pandeiro: thumb, fingertips, heel, fingertips, with a slap closing each bar of 2/4.
		for (let s = 0; s < 16; s++) {
			const at = s % 4;
			const slap = s === 6 || s === 14;
			n('pandeiro', at === 0 ? s : near(s), at === 0 ? 0 : slap ? 2 : 1, 1, (at === 0 ? 0.85 : slap ? 0.75 : at === 3 ? 0.6 : at === 2 ? 0.5 : 0.32) * rand(0.9, 1.08));
		}
		// Ganzá all the way; the tamborim sits out the start of the B.
		if (!(opening && k < 2)) for (let s = 0; s < 16; s++) n('ganza', near(s), 0, 1, (s % 4 === 0 ? 0.6 : s % 4 === 3 ? 0.5 : 0.3) * rand(0.9, 1.1));
		if (!(opening && k < 4) && !(part === 2 && k < 4)) for (let s = 0; s < 16; s++) if (TELECO[s]) n('tamborim', near(s), 0, 1, TELECO[s] * rand(0.75, 0.95));
		// The last A: the table claps along.
		if (part === 3 && loop > 0)
			for (const s of [4, 12]) {
				n('palmas', s, 0, 1, 0.8);
				n('palmas', s + rand(0.05, 0.12), 0, 1, 0.5);
			}

		// Cavaquinho: the levada, down on the beat and up off it.
		for (let s = 0; s < 16; s++) if (LEVADA[s]) stroke(n, s, chordAt(chords, s), LEVADA[s] * (part === 2 ? 0.8 : 1) * rand(0.88, 1.05), s % 2 === 1);
		// Violão: the chord between the beats, and the seven-string's bass under it, walking
		// up to the next chord's root.
		for (const s of part === 2 ? [3, 6, 11, 14] : [2, 5, 10, 13]) pinch(n, s, chordAt(chords, s), 2, 0.5);
		const next = sambaBars[(bar + 1) % 32][0][1];
		n('baixo', 0, ROOT[chordAt(chords, 0)], 3, 0.9);
		n('baixo', 6, fifth(chordAt(chords, 6)), 2, 0.6);
		n('baixo', 8, ROOT[chordAt(chords, 8)], 3, 0.8);
		n('baixo', 12, fifth(chordAt(chords, 12)), 2, 0.55);
		n('baixo', 14, ROOT[next] - 1, 2, 0.7);

		// The tune. First time round the roda plays the first A alone; after that the
		// bandolim and the flute take turns, and play the last A together.
		if (opening) return;
		if (part === 2) {
			for (const x of tuneB[k]) n('flauta', x.step, x.midi, x.len, 0.85);
			return;
		}
		const flute = part === 1 && loop % 2 === 1;
		if (flute) for (const x of tuneA[k]) n('flauta', x.step, x.midi, x.len, 0.85);
		else picked(n, tuneA[k], 0.9);
		if (part === 3) for (const x of tuneA[k]) n('flauta', x.step, x.midi + 12, x.len, 0.45);
	}
};

// ---------- Saideira: the last one, slow, in G major ----------
const saideiraBars: Bar[] = [
	[[0, 'Gmaj7']],
	[
		[0, 'Bm7'],
		[8, 'E7']
	],
	[[0, 'Am7']],
	[[0, 'D7']],
	[[0, 'Gmaj7']],
	[[0, 'G7']],
	[
		[0, 'Cmaj7'],
		[8, 'Cm6']
	],
	[
		[0, 'G/D'],
		[8, 'D7']
	]
];
const saideiraTune = [
	'B4:6 D5:2 F#5:8',
	'F#5:4 D5:4 G#5:6 B5:2',
	'A5:6 G5:2 E5:8',
	'F#5:4 E5:2 D5:2 C5:4 A4:4',
	'B4:6 D5:2 G5:8',
	'F5:4 D5:4 B4:6 D5:2',
	'E5:6 G5:2 D#5:6 C5:2',
	'D5:8 C5:2 A4:2 F#4:4'
].map((s) => line(s));

export const SAIDEIRA: Piece = {
	id: 'saideira',
	name: 'Saideira',
	bpm: 76,
	bars: 8,
	level: 0.9,
	score(n, bar, loop) {
		const chords = saideiraBars[bar];
		// A violão alone: the thumb on the bass, the fingers answering off the beat.
		for (const beat of [0, 8]) {
			const chord = chordAt(chords, beat);
			n('baixo', beat, ROOT[chord], 5, 0.75);
			n('baixo', beat + 6, fifth(chord), 2, 0.45);
		}
		for (const s of [0, 3, 6, 10, 13]) pinch(n, s, chordAt(chords, s), 3, s === 0 ? 0.5 : 0.42);
		// Barely any batucada left: the ganzá, and a thumb on the pandeiro.
		for (let s = 0; s < 16; s++) n('ganza', s, 0, 1, (s % 4 === 2 ? 0.4 : 0.2) * rand(0.9, 1.1));
		n('pandeiro', 4, 0, 1, 0.4);
		n('pandeiro', 12, 0, 1, 0.4);
		// The flute sings it; the second time, the bandolim answers under the long notes.
		for (const x of saideiraTune[bar]) n('flauta', x.step, x.midi, x.len, 0.8);
		if (loop % 2 === 1) for (const s of [8, 10, 12, 14]) n('bandolim', s, CHORD[chordAt(chords, s)][(s / 2) % 4] + 12, 2, 0.4);
	}
};
