// Sound effects, all synthesized: a die rattling and landing, steel, thumps, chimes.
// Each one is a few oscillators and bursts of filtered noise with a sharp envelope.
// They follow the hub's sound setting (feel.sound).
import { feel } from '$lib/feel.svelte';
import { ac, noise, running, sfxOut } from './core';

interface Tone {
	f: number;
	/** Glides to this frequency over the note. */
	to?: number;
	dur: number;
	type?: OscillatorType;
	vol?: number;
	attack?: number;
	/** Tremolo, in Hz: a growl or a buzz. */
	wobble?: number;
}
interface Hiss {
	dur: number;
	vol?: number;
	kind?: BiquadFilterType;
	f: number;
	to?: number;
	q?: number;
	attack?: number;
}

function ready(): AudioContext | null {
	if (!feel.sound) return null;
	const a = ac();
	return a && running() ? a : null;
}

function tone(a: AudioContext, at: number, o: Tone) {
	const t = a.currentTime + at;
	const osc = a.createOscillator();
	const g = a.createGain();
	osc.type = o.type ?? 'sine';
	osc.frequency.setValueAtTime(o.f, t);
	if (o.to) osc.frequency.exponentialRampToValueAtTime(Math.max(o.to, 20), t + o.dur);
	const vol = o.vol ?? 0.1;
	g.gain.setValueAtTime(0.0001, t);
	g.gain.exponentialRampToValueAtTime(vol, t + (o.attack ?? 0.004));
	g.gain.exponentialRampToValueAtTime(0.0001, t + o.dur);
	let out: AudioNode = g;
	if (o.wobble) {
		const trem = a.createGain();
		const lfo = a.createOscillator();
		const depth = a.createGain();
		lfo.frequency.value = o.wobble;
		depth.gain.value = 0.5;
		trem.gain.value = 0.5;
		lfo.connect(depth).connect(trem.gain);
		lfo.start(t);
		lfo.stop(t + o.dur + 0.05);
		g.connect(trem);
		out = trem;
	}
	osc.connect(g);
	out.connect(sfxOut());
	osc.start(t);
	osc.stop(t + o.dur + 0.05);
}

function hiss(a: AudioContext, at: number, o: Hiss) {
	const t = a.currentTime + at;
	const src = a.createBufferSource();
	src.buffer = noise(a);
	const filter = a.createBiquadFilter();
	filter.type = o.kind ?? 'bandpass';
	filter.frequency.setValueAtTime(o.f, t);
	if (o.to) filter.frequency.exponentialRampToValueAtTime(o.to, t + o.dur);
	filter.Q.value = o.q ?? 1;
	const g = a.createGain();
	const vol = o.vol ?? 0.1;
	g.gain.setValueAtTime(0.0001, t);
	g.gain.exponentialRampToValueAtTime(vol, t + (o.attack ?? 0.003));
	g.gain.exponentialRampToValueAtTime(0.0001, t + o.dur);
	src.connect(filter).connect(g).connect(sfxOut());
	src.start(t, Math.random());
	src.stop(t + o.dur + 0.05);
}

const rand = (lo: number, hi: number) => lo + Math.random() * (hi - lo);

/** When the die of roll() hits the table, in seconds from the start: Die.svelte's tumble lands then. */
export const ROLL_LANDS = 0.64;

export const sfx = {
	/** A die shaken out of the hand, tumbling, landing with a thud and one small bounce. */
	roll() {
		const a = ready();
		if (!a) return;
		[0, 0.06, 0.13, 0.21, 0.31, 0.43, 0.54].forEach((at, i) => {
			hiss(a, at, { f: rand(2200, 4400), q: 7, dur: 0.035, vol: 0.2 - i * 0.02 });
			tone(a, at, { f: rand(700, 1100), to: 500, dur: 0.02, type: 'square', vol: 0.03 });
		});
		tone(a, ROLL_LANDS, { f: 210, to: 70, dur: 0.14, vol: 0.5 });
		hiss(a, ROLL_LANDS, { kind: 'lowpass', f: 1600, dur: 0.06, vol: 0.3 });
		tone(a, ROLL_LANDS + 0.11, { f: 260, to: 130, dur: 0.06, vol: 0.18 });
		hiss(a, ROLL_LANDS + 0.11, { f: 2600, q: 5, dur: 0.03, vol: 0.1 });
	},
	/** The hero's blow: a slash, then the weight of it. Bigger hits get a second, lower thump. */
	hit(amount: number) {
		const a = ready();
		if (!a) return;
		hiss(a, 0, { f: 4500, to: 900, q: 1.2, dur: 0.13, vol: 0.3 });
		tone(a, 0.06, { f: 160, to: 45, dur: 0.22, vol: 0.5 });
		tone(a, 0.06, { f: 240, to: 110, dur: 0.09, type: 'square', vol: 0.08 });
		if (amount >= 12) {
			hiss(a, 0.07, { kind: 'lowpass', f: 700, dur: 0.28, vol: 0.3 });
			tone(a, 0.1, { f: 90, to: 35, dur: 0.35, vol: 0.45 });
		}
	},
	/** A blow that did nothing against a shell. */
	clink() {
		const a = ready();
		if (!a) return;
		tone(a, 0, { f: 1500, dur: 0.06, type: 'triangle', vol: 0.12 });
		tone(a, 0.01, { f: 2250, dur: 0.05, vol: 0.06 });
	},
	/** Shield going up. */
	shield() {
		const a = ready();
		if (!a) return;
		tone(a, 0, { f: 520, to: 780, dur: 0.1, type: 'triangle', vol: 0.16 });
		tone(a, 0.06, { f: 1040, dur: 0.14, vol: 0.07 });
	},
	/** An enemy's blow stopped on the shield: steel ringing. */
	block() {
		const a = ready();
		if (!a) return;
		hiss(a, 0, { kind: 'highpass', f: 5000, dur: 0.04, vol: 0.22 });
		[587, 880, 1320, 1975].forEach((f, i) => tone(a, 0, { f, dur: 0.4 - i * 0.06, type: i % 2 ? 'sine' : 'triangle', vol: 0.1 }));
	},
	/** An enemy winding up and lunging. */
	whoosh() {
		const a = ready();
		if (!a) return;
		hiss(a, 0, { f: 500, to: 2600, q: 2, dur: 0.22, vol: 0.2, attack: 0.12 });
	},
	/** The hero taking damage. */
	hurt() {
		const a = ready();
		if (!a) return;
		hiss(a, 0, { kind: 'lowpass', f: 900, dur: 0.14, vol: 0.35 });
		tone(a, 0, { f: 190, to: 70, dur: 0.24, type: 'sawtooth', vol: 0.2 });
		tone(a, 0.02, { f: 95, dur: 0.12, type: 'square', vol: 0.12 });
	},
	/** The turn busts: a crack, and everything falling away. */
	bust() {
		const a = ready();
		if (!a) return;
		hiss(a, 0, { kind: 'highpass', f: 3000, dur: 0.07, vol: 0.4 });
		tone(a, 0, { f: 440, to: 60, dur: 0.5, type: 'square', vol: 0.16, wobble: 28 });
		tone(a, 0.03, { f: 220, to: 40, dur: 0.55, type: 'sawtooth', vol: 0.12 });
		[0.16, 0.27, 0.36].forEach((at, i) => hiss(a, at, { f: 1800 - i * 400, q: 5, dur: 0.04, vol: 0.16 }));
	},
	heal() {
		const a = ready();
		if (!a) return;
		[659, 784, 988, 1319].forEach((f, i) => {
			tone(a, i * 0.07, { f, dur: 0.16, type: 'triangle', vol: 0.12 });
			tone(a, i * 0.07, { f: f * 2, dur: 0.1, vol: 0.03 });
		});
	},
	/** An enemy falls: a tumble down, then a bright two-note prize. */
	kill() {
		const a = ready();
		if (!a) return;
		tone(a, 0, { f: 520, to: 80, dur: 0.38, type: 'square', vol: 0.12 });
		hiss(a, 0.05, { kind: 'lowpass', f: 600, dur: 0.3, vol: 0.2 });
		tone(a, 0.42, { f: 988, dur: 0.09, vol: 0.16 });
		tone(a, 0.5, { f: 1319, dur: 0.35, vol: 0.16 });
		tone(a, 0.5, { f: 1976, dur: 0.25, vol: 0.05 });
	},
	/** Taking a reward. */
	pick() {
		const a = ready();
		if (!a) return;
		[784, 988, 1175, 1568].forEach((f, i) => tone(a, i * 0.06, { f, dur: 0.14, vol: 0.11 }));
	},
	/** Putting a piece of armor on: buckles and cloth. */
	equip() {
		const a = ready();
		if (!a) return;
		hiss(a, 0, { kind: 'highpass', f: 4000, dur: 0.04, vol: 0.2 });
		tone(a, 0, { f: 1568, dur: 0.12, type: 'triangle', vol: 0.1 });
		tone(a, 0.05, { f: 2093, dur: 0.14, type: 'triangle', vol: 0.08 });
		hiss(a, 0.08, { kind: 'lowpass', f: 900, dur: 0.18, vol: 0.12 });
		tone(a, 0.2, { f: 1175, dur: 0.1, type: 'triangle', vol: 0.07 });
	},
	/** Going down a floor: four steps, each a little lower. */
	stairs() {
		const a = ready();
		if (!a) return;
		[0, 0.16, 0.32, 0.48].forEach((at, i) => {
			tone(a, at, { f: 130 - i * 14, to: 55, dur: 0.09, vol: 0.3 });
			hiss(a, at, { kind: 'lowpass', f: 500, dur: 0.07, vol: 0.18 });
		});
	},
	/** An enemy growing angrier. */
	growl() {
		const a = ready();
		if (!a) return;
		tone(a, 0, { f: 85, to: 60, dur: 0.55, type: 'sawtooth', vol: 0.2, wobble: 19, attack: 0.05 });
		hiss(a, 0, { kind: 'lowpass', f: 350, dur: 0.5, vol: 0.2, attack: 0.08 });
	},
	/** Stones dropped on the table. */
	stones() {
		const a = ready();
		if (!a) return;
		[0, 0.13].forEach((at) => {
			hiss(a, at, { f: 900, q: 3, dur: 0.06, vol: 0.4 });
			tone(a, at, { f: 320, to: 180, dur: 0.07, type: 'triangle', vol: 0.2 });
		});
	},
	/** Junk thrown in the bag. */
	junk() {
		const a = ready();
		if (!a) return;
		[0, 0.07, 0.12, 0.2].forEach((at) => hiss(a, at, { f: rand(1300, 2600), q: 4, dur: 0.05, vol: 0.2 }));
		tone(a, 0.2, { f: 150, to: 90, dur: 0.1, vol: 0.2 });
	},
	/** A piece of armor saving the roll: a little magic. */
	charm() {
		const a = ready();
		if (!a) return;
		tone(a, 0, { f: 880, to: 1760, dur: 0.26, vol: 0.12 });
		tone(a, 0.2, { f: 2637, dur: 0.3, vol: 0.07 });
		tone(a, 0.26, { f: 3520, dur: 0.25, vol: 0.04 });
	},
	/** An enemy recovering. */
	mend() {
		const a = ready();
		if (!a) return;
		tone(a, 0, { f: 196, to: 330, dur: 0.28, type: 'triangle', vol: 0.16 });
		tone(a, 0.12, { f: 392, to: 494, dur: 0.2, vol: 0.06 });
	},
	/** The dragon is down. */
	win() {
		const a = ready();
		if (!a) return;
		[523, 659, 784].forEach((f, i) => tone(a, i * 0.13, { f, dur: 0.18, type: 'square', vol: 0.1 }));
		[523, 659, 784, 1047].forEach((f) => tone(a, 0.4, { f, dur: 1.2, type: 'triangle', vol: 0.11, attack: 0.02 }));
		[1319, 1568, 2093].forEach((f, i) => tone(a, 0.55 + i * 0.13, { f, dur: 0.6, vol: 0.06 }));
	},
	/** The hero falls. */
	lose() {
		const a = ready();
		if (!a) return;
		[392, 349, 311, 262].forEach((f, i) => tone(a, i * 0.22, { f, dur: 0.4, type: 'triangle', vol: 0.14, attack: 0.02 }));
		tone(a, 0.88, { f: 131, to: 98, dur: 0.9, type: 'sawtooth', vol: 0.1, attack: 0.05 });
	},
	/** A small tick for a button that opens something. */
	tap() {
		const a = ready();
		if (!a) return;
		tone(a, 0, { f: 720, dur: 0.035, type: 'triangle', vol: 0.06 });
	}
};
