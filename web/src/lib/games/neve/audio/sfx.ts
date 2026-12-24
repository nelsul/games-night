// Sound effects, all synthesized. The roll is the game's signature, being what people hear
// the most: each success is a harp note one step higher up a chord, each failure a dry knock
// on wood, and a Perfeito closes the chord with a small bell.
// They follow the hub's sound setting (feel.sound).
import { feel } from '$lib/feel.svelte';
import { ac, freq, noise, roomIn, running, sfxOut } from './core';
import { bell, drum, play, type Out } from './voices';

function ready(): { a: AudioContext; out: Out; t: number } | null {
	if (!feel.sound) return null;
	const a = ac();
	return a && running() ? { a, out: { dry: sfxOut(), wet: roomIn() }, t: a.currentTime } : null;
}

interface Hiss {
	dur: number;
	vol: number;
	f: number;
	to?: number;
	kind?: BiquadFilterType;
	q?: number;
	attack?: number;
}
function hiss(a: AudioContext, t: number, o: Hiss) {
	const src = a.createBufferSource();
	src.buffer = noise(a);
	src.loop = true;
	const f = a.createBiquadFilter();
	f.type = o.kind ?? 'bandpass';
	f.Q.value = o.q ?? 0.8;
	f.frequency.setValueAtTime(o.f, t);
	if (o.to) f.frequency.exponentialRampToValueAtTime(o.to, t + o.dur);
	const g = a.createGain();
	g.gain.setValueAtTime(0.0001, t);
	g.gain.exponentialRampToValueAtTime(o.vol, t + (o.attack ?? 0.005));
	g.gain.exponentialRampToValueAtTime(0.0001, t + o.dur);
	src.connect(f).connect(g).connect(sfxOut());
	src.start(t, Math.random());
	src.stop(t + o.dur + 0.02);
}
function tone(a: AudioContext, t: number, f: number, to: number, dur: number, vol: number, type: OscillatorType = 'sine', attack = 0.004) {
	const osc = a.createOscillator();
	const g = a.createGain();
	osc.type = type;
	osc.frequency.setValueAtTime(f, t);
	osc.frequency.exponentialRampToValueAtTime(to, t + dur);
	g.gain.setValueAtTime(0.0001, t);
	g.gain.exponentialRampToValueAtTime(vol, t + attack);
	g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
	osc.connect(g).connect(sfxOut());
	osc.start(t);
	osc.stop(t + dur + 0.03);
}
type Ready = NonNullable<ReturnType<typeof ready>>;
const fx =
	<A extends unknown[]>(f: (r: Ready, ...args: A) => void) =>
	(...args: A) => {
		const r = ready();
		if (r) f(r, ...args);
	};

const LADDER = ['D4', 'F#4', 'A4', 'D5', 'F#5'];
let foot = false;

export const sfx = {
	/** The nth success of a roll, from 0. */
	slot: fx(({ a, out, t }, n: number) => play(a, out, 'harpa', freq(LADDER[Math.min(n, 4)]), t, 0.5, 0.26)),
	miss: fx(({ a, t }) => {
		tone(a, t, 240, 150, 0.07, 0.2, 'triangle');
		hiss(a, t, { dur: 0.05, vol: 0.13, f: 900, q: 1.5 });
	}),
	perfect: fx(({ a, out, t }) => {
		['D4', 'F#4', 'A4', 'D5'].forEach((n, i) => play(a, out, 'harpa', freq(n), t + i * 0.03, 0.8, 0.18));
		bell(a, out, freq('A5'), t + 0.16, 1.8, 0.13);
	}),
	nothing: fx(({ a, t }) => hiss(a, t, { dur: 0.35, vol: 0.07, f: 700, to: 260, attack: 0.08 })),
	reignite: fx(({ a, out, t }) => {
		hiss(a, t, { dur: 0.09, vol: 0.24, f: 2600, kind: 'highpass' });
		hiss(a, t + 0.05, { dur: 0.4, vol: 0.09, f: 500, to: 1500, attack: 0.12 });
		play(a, out, 'harpa', freq('A4'), t + 0.12, 0.6, 0.24);
	}),
	spark: fx(({ a, t }) => tone(a, t, 2400, 3200, 0.06, 0.07, 'sine')),
	brasa: fx(({ a, t }) => {
		for (let i = 0; i < 3; i++) tone(a, t + i * 0.07, 2000 + i * 400, 2700 + i * 400, 0.06, 0.07);
		hiss(a, t + 0.2, { dur: 0.5, vol: 0.12, f: 400, to: 1300, attack: 0.15 });
	}),
	hit: fx(({ a, t }, n: number) => {
		const v = Math.min(0.42, 0.2 + n / 80);
		tone(a, t, 170, 52, 0.16, v, 'sine');
		hiss(a, t, { dur: 0.1, vol: v * 0.6, f: 1100, to: 300 });
	}),
	/** A firework goes off: a crack, a thud and what falls after it. */
	burst: fx(({ a, t }) => {
		tone(a, t, 150, 40, 0.3, 0.4, 'sine');
		hiss(a, t, { dur: 0.22, vol: 0.32, f: 1800, to: 240 });
		for (let i = 0; i < 4; i++) hiss(a, t + 0.12 + i * 0.07, { dur: 0.05, vol: 0.1, f: 3400 + i * 500, kind: 'highpass' });
	}),
	/** A blade through the air, and where it lands. */
	swing: fx(({ a, t }) => hiss(a, t, { dur: 0.16, vol: 0.12, f: 900, to: 3200, attack: 0.07, q: 0.7 })),
	blade: fx(({ a, t }, n: number) => {
		const v = Math.min(0.34, 0.16 + n / 90);
		hiss(a, t, { dur: 0.09, vol: v, f: 4200, to: 1300, kind: 'highpass' });
		tone(a, t, 1480, 1120, 0.14, v * 0.24, 'triangle');
		tone(a, t, 150, 58, 0.14, v, 'sine');
	}),
	/** A bowstring let go. */
	string: fx(({ a, t }) => {
		tone(a, t, 210, 128, 0.2, 0.2, 'triangle', 0.002);
		hiss(a, t + 0.01, { dur: 0.15, vol: 0.09, f: 2600, to: 900 });
	}),
	/** A relic is raised: each one has a voice of its own, that ends as the blow lands. */
	relic: fx(({ a, out, t }, kind: string) => {
		switch (kind) {
			case 'fogo':
				hiss(a, t, { dur: 0.62, vol: 0.2, f: 300, to: 1700, attack: 0.3 });
				for (let i = 0; i < 5; i++) hiss(a, t + 0.12 + i * 0.08, { dur: 0.04, vol: 0.1, f: 2600 + i * 420, kind: 'highpass' });
				return tone(a, t, 70, 150, 0.6, 0.2, 'sawtooth', 0.3);
			case 'corda':
				tone(a, t, 96, 190, 0.42, 0.13, 'triangle', 0.2);
				return ['A4', 'D5', 'A5'].forEach((n, i) => play(a, out, 'harpa', freq(n), t + 0.12 + i * 0.1, 1, 0.16));
			case 'aurora':
				['D4', 'A4', 'D5', 'F#5', 'A5'].forEach((n, i) => play(a, out, 'cordas', freq(n), t + i * 0.08, 1.1, 0.05));
				return bell(a, out, freq('D6'), t + 0.4, 2.2, 0.1);
			case 'sino':
				bell(a, out, freq('D5'), t + 0.12, 3.4, 0.26);
				return bell(a, out, freq('A5'), t + 0.3, 2.6, 0.1);
			case 'lenha':
				hiss(a, t, { dur: 0.36, vol: 0.1, f: 500, to: 1900, attack: 0.28 });
				tone(a, t + 0.38, 120, 40, 0.32, 0.42, 'sine');
				return [0, 0.05, 0.11].forEach((d, i) => hiss(a, t + 0.4 + d, { dur: 0.12, vol: 0.18 - i * 0.04, f: 3600 - i * 700, to: 900, kind: 'highpass' }));
			case 'tocha':
				for (let i = 0; i < 6; i++) {
					hiss(a, t + i * 0.07, { dur: 0.16, vol: 0.09, f: 500 + i * 130, to: 1100 + i * 160, attack: 0.04 });
					play(a, out, 'harpa', freq(['D4', 'E4', 'F#4', 'A4', 'B4', 'D5'][i]), t + i * 0.07, 0.8, 0.13);
				}
				return;
			case 'estrada':
				tone(a, t, 58, 92, 0.44, 0.22, 'sawtooth', 0.3);
				hiss(a, t, { dur: 0.42, vol: 0.09, f: 240, to: 900, attack: 0.3 });
				tone(a, t + 0.46, 96, 28, 0.6, 0.6, 'sine');
				drum(a, out, 'b', t + 0.46, 0.5);
				return [0, 0.06, 0.13, 0.22, 0.31].forEach((d, i) => hiss(a, t + 0.48 + d, { dur: 0.1, vol: 0.2 - i * 0.03, f: 1500 - i * 190, to: 320, q: 0.8 }));
			case 'manivela':
				for (let i = 0; i < 5; i++) hiss(a, t + i * 0.075, { dur: 0.03, vol: 0.16, f: 1500 + i * 170, q: 3 });
				return tone(a, t + 0.42, 330, 70, 0.3, 0.32, 'triangle', 0.002);
		}
	}),
	/** The shield with the sun takes a blow. */
	sun: fx(({ a, out, t }) => {
		drum(a, out, 't', t, 0.32);
		bell(a, out, freq('F#5'), t, 1.6, 0.16);
		bell(a, out, freq('A5'), t + 0.07, 1.5, 0.1);
	}),
	/** Something breaks in somebody's hands. */
	snap: fx(({ a, t }) => {
		hiss(a, t, { dur: 0.05, vol: 0.34, f: 2300, q: 0.6 });
		tone(a, t, 900, 210, 0.12, 0.16, 'square', 0.002);
		[0.07, 0.13, 0.21].forEach((d, i) => hiss(a, t + d, { dur: 0.05, vol: 0.12 - i * 0.03, f: 3000 + i * 900, kind: 'highpass' }));
	}),
	/** A crossbow is wound up. */
	crank: fx(({ a, t }) => {
		for (let i = 0; i < 6; i++) hiss(a, t + i * 0.07, { dur: 0.028, vol: 0.13, f: 1300 + i * 140, q: 3 });
		tone(a, t + 0.46, 260, 180, 0.07, 0.16, 'triangle', 0.002);
	}),
	/** The world goes white, and somebody else is there. */
	turn: fx(({ a, out, t }) => {
		hiss(a, t, { dur: 1.5, vol: 0.2, f: 300, to: 4200, attack: 0.9 });
		bell(a, out, freq('D4'), t + 0.7, 4, 0.2);
		bell(a, out, freq('C5'), t + 0.76, 3.4, 0.08);
	}),
	/** Teeth and claws. */
	bite: fx(({ a, t }) => {
		hiss(a, t, { dur: 0.07, vol: 0.2, f: 1700, to: 700, q: 1.4 });
		hiss(a, t + 0.06, { dur: 0.08, vol: 0.17, f: 1200, to: 400, q: 1.2 });
		tone(a, t + 0.03, 140, 50, 0.2, 0.32, 'sine');
	}),
	/** A fight begins: two drums and a low string. */
	battle: fx(({ a, out, t }) => {
		drum(a, out, 'b', t, 0.4);
		drum(a, out, 'b', t + 0.2, 0.32);
		drum(a, out, 't', t + 0.4, 0.3);
		play(a, out, 'cordas', freq('D3'), t + 0.4, 0.9, 0.09);
		play(a, out, 'cordas', freq('A3'), t + 0.4, 0.9, 0.06);
	}),
	/** The First Snow: the wind drops, and far away a bell that isn't the Bell. */
	/** The ice coming one step down the valley: a creak, and something thin that closes. */
	frost: fx(({ a, out, t }) => {
		hiss(a, t, { dur: 0.5, vol: 0.07, f: 3200, to: 900, attack: 0.1 });
		[0, 0.09, 0.15].forEach((d, i) => tone(a, t + d, 1900 - i * 420, 1400 - i * 380, 0.05, 0.035, 'triangle'));
		play(a, out, 'harpa', freq('D3'), t + 0.12, 1.2, 0.14);
	}),
	/** Something walking in the night. */
	prowl: fx(({ a, t }) => {
		hiss(a, t, { dur: 0.09, vol: 0.06, f: 420, q: 1.4 });
		hiss(a, t + 0.16, { dur: 0.09, vol: 0.05, f: 360, q: 1.4 });
	}),
	/** A scene of the story opens. */
	page: fx(({ a, out, t }) => {
		hiss(a, t, { dur: 0.28, vol: 0.06, f: 1700, to: 600, attack: 0.07 });
		['D3', 'A3', 'F4'].forEach((n, i) => play(a, out, 'harpa', freq(n), t + 0.1 + i * 0.16, 1.6, 0.16));
	}),
	snow: fx(({ a, out, t }) => {
		hiss(a, t, { dur: 2.6, vol: 0.08, f: 700, to: 260, attack: 0.9 });
		bell(a, out, freq('A4'), t + 0.9, 3.2, 0.09);
		bell(a, out, freq('D5'), t + 2, 3.4, 0.07);
	}),
	magic: fx(({ a, out, t }) => {
		['A5', 'F#5', 'D5', 'B4', 'A4'].forEach((n, i) => play(a, out, 'caixa', freq(n), t + i * 0.045, 0.3, 0.13));
		hiss(a, t, { dur: 0.45, vol: 0.06, f: 5000, to: 1200 });
	}),
	hurt: fx(({ a, t }) => {
		tone(a, t, 130, 45, 0.22, 0.36, 'sine');
		hiss(a, t, { dur: 0.13, vol: 0.17, f: 700, to: 200 });
	}),
	heal: fx(({ a, out, t }) => {
		bell(a, out, freq('F#5'), t, 1.1, 0.11);
		bell(a, out, freq('A5'), t + 0.13, 1.3, 0.11);
	}),
	guard: fx(({ a, out, t }) => {
		drum(a, out, 't', t, 0.3);
		tone(a, t, 420, 380, 0.18, 0.07, 'triangle');
	}),
	down: fx(({ a, t }) => tone(a, t, 110, 62, 1.1, 0.28, 'sawtooth', 0.05)),
	gone: fx(({ a, t }) => hiss(a, t, { dur: 0.6, vol: 0.13, f: 1500, to: 200, attack: 0.04 })),
	status: fx(({ a, t }) => tone(a, t, 520, 360, 0.2, 0.08, 'triangle')),
	candle: fx(({ a, t }) => {
		hiss(a, t, { dur: 0.4, vol: 0.13, f: 800, to: 350, attack: 0.1 });
		hiss(a, t + 0.42, { dur: 0.12, vol: 0.1, f: 3200, kind: 'highpass' });
	}),
	step: fx(({ a, out, t }) => {
		foot = !foot;
		drum(a, out, foot ? 'b' : 't', t, 0.13);
	}),
	day: fx(({ a, out, t }) => ['D3', 'A3', 'D4', 'F#4', 'A4'].forEach((n, i) => play(a, out, 'harpa', freq(n), t + i * 0.06, 1, 0.16))),
	omen: fx(({ a, out, t }) => bell(a, out, freq('D3'), t, 5, 0.34)),
	mark: fx(({ a, out, t }) => ['A5', 'D6', 'F#6'].forEach((n, i) => play(a, out, 'caixa', freq(n), t + i * 0.22, 0.6, 0.13))),
	gold: fx(({ a, t }) => {
		tone(a, t, 2100, 2080, 0.13, 0.09, 'triangle');
		tone(a, t + 0.08, 2800, 2780, 0.2, 0.09, 'triangle');
	}),
	item: fx(({ a, out, t }) => {
		play(a, out, 'harpa', freq('A4'), t, 0.4, 0.16);
		play(a, out, 'harpa', freq('D5'), t + 0.08, 0.5, 0.16);
	}),
	level: fx(({ a, out, t }) => ['D4', 'A4', 'D5', 'F#5', 'A5'].forEach((n, i) => play(a, out, 'harpa', freq(n), t + i * 0.08, 0.7, 0.2))),
	win: fx(({ a, out, t }) => ['A4', 'D5', 'F#5', 'E5', 'D5'].forEach((n, i) => play(a, out, 'harpa', freq(n), t + i * 0.13, 0.7, 0.2))),
	lost: fx(({ a, out, t }) => ['D4', 'C4', 'A3'].forEach((n, i) => play(a, out, 'cordas', freq(n), t + i * 0.3, 0.5, 0.06))),
	/** The great Bell, each stroke fuller than the last. */
	ring: fx(({ a, out, t }) => {
		for (let i = 0; i < 3; i++) {
			bell(a, out, freq('D3'), t + i * 1.5, 5.5, 0.2 + i * 0.09);
			if (i) bell(a, out, freq('A3'), t + i * 1.5 + 0.02, 5, 0.07 * i);
			if (i > 1) bell(a, out, freq('D4'), t + i * 1.5 + 0.04, 4.5, 0.09);
		}
	}),
	tap: fx(({ a, t }) => tone(a, t, 620, 480, 0.05, 0.06, 'triangle'))
};

/** The wind under everything after the First Snow. */
export class Wind {
	private src: AudioBufferSourceNode | null = null;
	private gain: GainNode | null = null;
	private lfo: OscillatorNode | null = null;

	set(on: boolean) {
		if (!on || !feel.sound) return this.stop();
		const a = running() ? ac() : null;
		if (!a || this.src) return;
		const src = a.createBufferSource();
		src.buffer = noise(a);
		src.loop = true;
		const f = a.createBiquadFilter();
		f.type = 'bandpass';
		f.frequency.value = 420;
		f.Q.value = 0.9;
		const lfo = a.createOscillator();
		const depth = a.createGain();
		lfo.frequency.value = 0.09;
		depth.gain.value = 190;
		lfo.connect(depth).connect(f.frequency);
		const g = a.createGain();
		g.gain.setValueAtTime(0.0001, a.currentTime);
		g.gain.linearRampToValueAtTime(0.03, a.currentTime + 4);
		src.connect(f).connect(g).connect(sfxOut());
		src.start();
		lfo.start();
		this.src = src;
		this.gain = g;
		this.lfo = lfo;
	}

	stop() {
		if (!this.src || !this.gain) return;
		const a = this.src.context;
		this.gain.gain.cancelScheduledValues(a.currentTime);
		this.gain.gain.setValueAtTime(this.gain.gain.value, a.currentTime);
		this.gain.gain.linearRampToValueAtTime(0.0001, a.currentTime + 1);
		this.src.stop(a.currentTime + 1.1);
		this.lfo?.stop(a.currentTime + 1.1);
		this.src = this.gain = this.lfo = null;
	}
}
