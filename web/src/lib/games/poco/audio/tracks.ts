// The game's music, written as notes. Every track is a loop of bars, each bar a line of
// steps (an eighth note each) for four voices: the melody, an arpeggio under it, the bass
// and the drums. A note name starts a note, "." holds it one more step and "-" is silence.
// Drums: k is the kick, s the snare, h a hat. Original tunes, in a 16-bit RPG's manner.

export interface Track {
	id: string;
	/** Quarter notes a minute; a quarter is two steps. */
	bpm: number;
	/** Steps in a bar: 8 for 4/4, 6 for 3/4. */
	steps: number;
	lead: string[];
	arp: string[];
	bass: string[];
	drums: string[];
	/** How loud the track sits next to the others. */
	level: number;
}

/** A chord's arpeggio and bass figures, so a progression reads as chord names. */
const rise = (a: string, b: string, c: string, steps = 8) => (steps === 8 ? `${a} ${b} ${c} ${b} ${a} ${b} ${c} ${b}` : `${a} ${b} ${c} ${b} ${a} ${b}`);
const half = (a: string, b: string, c: string) => `${a} ${b} ${c} ${b}`;
const drive = (root: string, fifth: string) => `${root} ${root} ${fifth} ${root} ${root} ${root} ${fifth} ${root}`;
const pump = (low: string, high: string) => `${low} ${high} ${low} ${high} ${low} ${high} ${low} ${high}`;

// The hero at rest: choosing who goes down, and between two fights. A slow dance in
// three, D dorian, a lute under a flute.
const CAMP: Track = {
	id: 'camp',
	bpm: 100,
	steps: 6,
	level: 0.8,
	lead: [
		'D5 . F5 E5 . D5',
		'E5 . C5 G4 . C5',
		'D5 . A4 D5 . F5',
		'E5 . . C5 . A4',
		'F5 . A5 G5 . F5',
		'E5 . G5 E5 . C5',
		'D5 . F5 E5 D5 C5',
		'D5 . . . - -'
	],
	arp: [
		'D3 A3 D4 F4 D4 A3',
		'C3 G3 C4 E4 C4 G3',
		'D3 A3 D4 F4 D4 A3',
		'A2 E3 A3 C4 A3 E3',
		'F2 C3 F3 A3 F3 C3',
		'C3 G3 C4 E4 C4 G3',
		'D3 A3 D4 F4 D4 A3',
		'D3 A3 D4 A3 D3 -'
	],
	bass: ['D2 . . . . .', 'C2 . . . . .', 'D2 . . . . .', 'A1 . . . . .', 'F1 . . . . .', 'C2 . . . . .', 'D2 . . . . .', 'D2 . . . . .'],
	drums: ['- - h - h -', '- - h - h -', '- - h - h -', '- - h - h -', '- - h - h -', '- - h - h -', '- - h - h -', '- - - - - -']
};

// A fight on an ordinary floor: A minor, driving, with a brighter second half.
const BATTLE: Track = {
	id: 'battle',
	bpm: 140,
	steps: 8,
	level: 1,
	lead: [
		'A4 . C5 E5 . D5 C5 B4',
		'A4 . E4 A4 . B4 C5 .',
		'C5 . A4 F4 . A4 C5 D5',
		'D5 . B4 G4 . B4 D5 E5',
		'E5 . A5 G5 . E5 D5 C5',
		'E5 . C5 A4 . C5 E5 .',
		'F5 . C5 A4 G5 . D5 B4',
		'E5 . G#4 B4 E5 . - -',
		'E5 . G5 C6 . B5 A5 G5',
		'D5 . G5 B5 . A5 G5 D5',
		'C5 . E5 A5 . G5 E5 C5',
		'B4 . E5 G#5 . E5 B4 G#4',
		'A4 . C5 F5 . E5 C5 A4',
		'G4 . C5 E5 . D5 C5 G4',
		'F5 . D5 A4 E5 . B4 G#4',
		'A4 . . . E5 A5 . -'
	],
	arp: [
		rise('A3', 'C4', 'E4'),
		rise('A3', 'C4', 'E4'),
		rise('F3', 'A3', 'C4'),
		rise('G3', 'B3', 'D4'),
		rise('A3', 'C4', 'E4'),
		rise('A3', 'C4', 'E4'),
		`${half('F3', 'A3', 'C4')} ${half('G3', 'B3', 'D4')}`,
		rise('E3', 'G#3', 'B3'),
		rise('C4', 'E4', 'G4'),
		rise('G3', 'B3', 'D4'),
		rise('A3', 'C4', 'E4'),
		rise('E3', 'G#3', 'B3'),
		rise('F3', 'A3', 'C4'),
		rise('C4', 'E4', 'G4'),
		`${half('D4', 'F4', 'A4')} ${half('E3', 'G#3', 'B3')}`,
		rise('A3', 'C4', 'E4')
	],
	bass: [
		drive('A2', 'E3'),
		drive('A2', 'E3'),
		drive('F2', 'C3'),
		drive('G2', 'D3'),
		drive('A2', 'E3'),
		drive('A2', 'E3'),
		'F2 F2 C3 F2 G2 G2 D3 G2',
		'E2 E2 B2 E2 E2 E2 G#2 B2',
		drive('C2', 'G2'),
		drive('G2', 'D3'),
		drive('A2', 'E3'),
		drive('E2', 'B2'),
		drive('F2', 'C3'),
		drive('C2', 'G2'),
		'D2 D2 A2 D2 E2 E2 B2 E2',
		drive('A2', 'E3')
	],
	drums: Array.from({ length: 16 }, (_, i) => (i % 8 === 7 ? 'k h s h k s s s' : 'k h s h k h s h'))
};

// A guardian: D minor, faster, the bass jumping octaves and two kicks to the bar.
const GUARDIAN: Track = {
	id: 'guardian',
	bpm: 152,
	steps: 8,
	level: 1,
	lead: [
		'D5 . F5 A5 . G5 F5 E5',
		'D5 A4 D5 F5 E5 D5 C#5 E5',
		'D5 . Bb4 F5 . D5 Bb4 D5',
		'E5 . C5 G5 . E5 C5 E5',
		'F5 . A5 D6 . C6 A5 F5',
		'G5 F5 D5 Bb4 D5 F5 G5 A5',
		'G5 . Bb5 G5 A5 . C#5 E5',
		'A5 . E5 C#5 A4 C#5 E5 A5',
		'A5 . F5 C5 . F5 A5 C6',
		'G5 . E5 C5 . E5 G5 C6',
		'A5 F5 D5 F5 A5 F5 D5 A4',
		'C#5 E5 A5 E5 C#5 E5 A5 .',
		'D5 . F5 Bb5 . A5 F5 D5',
		'C5 . F5 A5 . G5 F5 C5',
		'Bb4 D5 G5 . A4 C#5 E5 .',
		'D5 . . A4 D5 F5 A5 D6'
	],
	arp: [
		rise('D4', 'F4', 'A4'),
		rise('D4', 'F4', 'A4'),
		rise('Bb3', 'D4', 'F4'),
		rise('C4', 'E4', 'G4'),
		rise('D4', 'F4', 'A4'),
		rise('Bb3', 'D4', 'F4'),
		`${half('G3', 'Bb3', 'D4')} ${half('A3', 'C#4', 'E4')}`,
		rise('A3', 'C#4', 'E4'),
		rise('F3', 'A3', 'C4'),
		rise('C4', 'E4', 'G4'),
		rise('D4', 'F4', 'A4'),
		rise('A3', 'C#4', 'E4'),
		rise('Bb3', 'D4', 'F4'),
		rise('F3', 'A3', 'C4'),
		`${half('G3', 'Bb3', 'D4')} ${half('A3', 'C#4', 'E4')}`,
		rise('D4', 'F4', 'A4')
	],
	bass: [
		pump('D2', 'D3'),
		pump('D2', 'D3'),
		pump('Bb1', 'Bb2'),
		pump('C2', 'C3'),
		pump('D2', 'D3'),
		pump('Bb1', 'Bb2'),
		'G1 G2 G1 G2 A1 A2 A1 A2',
		pump('A1', 'A2'),
		pump('F1', 'F2'),
		pump('C2', 'C3'),
		pump('D2', 'D3'),
		pump('A1', 'A2'),
		pump('Bb1', 'Bb2'),
		pump('F1', 'F2'),
		'G1 G2 G1 G2 A1 A2 A1 A2',
		pump('D2', 'D3')
	],
	drums: Array.from({ length: 16 }, (_, i) => (i % 4 === 3 ? 'k h s h k k s s' : 'k h s h k k s h'))
};

// The dragon: E phrygian, the flat second (F) hanging over everything, heavy drums, and a
// second half that opens up to C and D before falling back on B.
const DRAGON: Track = {
	id: 'dragon',
	bpm: 166,
	steps: 8,
	level: 1,
	lead: [
		'E5 . . G5 F5 E5 . B4',
		'E5 . G5 B5 . A5 G5 F5',
		'F5 . A5 C6 . A5 F5 A5',
		'G5 F5 E5 . B4 . E5 .',
		'A5 . C6 E6 . D6 C6 A5',
		'B5 . G5 E5 . G5 B5 .',
		'C6 A5 F5 A5 C6 A5 F5 C5',
		'B4 D#5 F#5 B5 . F#5 D#5 B4',
		'G5 . E5 C5 . E5 G5 C6',
		'A5 . F#5 D5 . F#5 A5 D6',
		'B5 . G5 E5 . G5 B5 E6',
		'E6 D6 B5 G5 . E5 . .',
		'C6 . G5 E5 . G5 C6 E6',
		'D6 . A5 F#5 . A5 D6 F#6',
		'F#6 D#6 B5 F#5 B5 D#6 F#6 B5',
		'B5 . . . F#5 D#5 B4 .'
	],
	arp: [
		rise('E3', 'G3', 'B3'),
		rise('E3', 'G3', 'B3'),
		rise('F3', 'A3', 'C4'),
		rise('E3', 'G3', 'B3'),
		rise('A3', 'C4', 'E4'),
		rise('E3', 'G3', 'B3'),
		rise('F3', 'A3', 'C4'),
		rise('B3', 'D#4', 'F#4'),
		rise('C4', 'E4', 'G4'),
		rise('D4', 'F#4', 'A4'),
		rise('E4', 'G4', 'B4'),
		rise('E4', 'G4', 'B4'),
		rise('C4', 'E4', 'G4'),
		rise('D4', 'F#4', 'A4'),
		rise('B3', 'D#4', 'F#4'),
		rise('B3', 'D#4', 'F#4')
	],
	bass: [
		'E2 E2 E2 E3 E2 E2 E3 E2',
		'E2 E2 E2 E3 E2 E2 E3 E2',
		'F2 F2 F2 F3 F2 F2 F3 F2',
		'E2 E2 E2 E3 E2 E2 E3 E2',
		'A1 A1 A1 A2 A1 A1 A2 A1',
		'E2 E2 E2 E3 E2 E2 E3 E2',
		'F2 F2 F2 F3 F2 F2 F3 F2',
		'B1 B1 B1 B2 B1 B1 B2 B1',
		'C2 C2 C2 C3 C2 C2 C3 C2',
		'D2 D2 D2 D3 D2 D2 D3 D2',
		'E2 E2 E2 E3 E2 E2 E3 E2',
		'E2 E2 E2 E3 E2 E2 E3 E2',
		'C2 C2 C2 C3 C2 C2 C3 C2',
		'D2 D2 D2 D3 D2 D2 D3 D2',
		'B1 B1 B1 B2 B1 B1 B2 B1',
		'B1 B1 B1 B2 B1 B1 B2 B1'
	],
	drums: Array.from({ length: 16 }, (_, i) => (i % 4 === 3 ? 'k k s k k s s s' : 'k k s h k k s h'))
};

export const TRACKS: Record<string, Track> = { camp: CAMP, battle: BATTLE, guardian: GUARDIAN, dragon: DRAGON };

export interface NoteOn {
	step: number;
	midi: number;
	/** Length in steps. */
	len: number;
}

const PITCH: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };

/** "F#5" → its MIDI number. */
export function midi(name: string): number {
	const m = /^([A-G])([#b]?)(\d)$/.exec(name);
	if (!m) throw new Error(`not a note: ${name}`);
	return PITCH[m[1]] + (m[2] === '#' ? 1 : m[2] === 'b' ? -1 : 0) + (Number(m[3]) + 1) * 12;
}

/** One bar of a melodic voice as notes with their lengths. */
export function bar(line: string, steps: number): NoteOn[] {
	const toks = line.trim().split(/\s+/);
	if (toks.length !== steps) throw new Error(`a bar of ${toks.length} steps, not ${steps}: ${line}`);
	const out: NoteOn[] = [];
	toks.forEach((tok, step) => {
		if (tok === '.') {
			if (out.length) out[out.length - 1].len++;
		} else if (tok !== '-') {
			out.push({ step, midi: midi(tok), len: 1 });
		}
	});
	return out;
}

/** Throws if a track has a bar of the wrong length or voices of different lengths. */
export function check(t: Track) {
	const bars = t.lead.length;
	for (const voice of [t.lead, t.arp, t.bass]) {
		if (voice.length !== bars) throw new Error(`${t.id}: a voice has ${voice.length} bars, not ${bars}`);
		voice.forEach((line) => bar(line, t.steps));
	}
	if (t.drums.length !== bars) throw new Error(`${t.id}: drums have ${t.drums.length} bars, not ${bars}`);
	t.drums.forEach((line) => {
		const toks = line.trim().split(/\s+/);
		if (toks.length !== t.steps || toks.some((d) => !'ksh-'.includes(d))) throw new Error(`${t.id}: bad drum bar: ${line}`);
	});
}
