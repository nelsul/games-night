// The instruments: each one plays a note at a time from a frequency, a length and a
// loudness. A small folk group: flute, harp, fiddle, lute, hand drum, strings behind them,
// and the bells the journey is about.
//
// The strings that are plucked (harp, lute, bass) are modeled: a shape runs along a string
// and loses its edge at every pass, which is what a real one does (Karplus and Strong).
import { noise } from './core';

export type Voice = 'flauta' | 'harpa' | 'violino' | 'cordas' | 'alaude' | 'tambor' | 'sino' | 'caixa' | 'baixo';

/** Where a voice goes: straight out, and some of it into the room. */
export interface Out {
	dry: AudioNode;
	/** Left out when what comes next does the sending (seat). */
	wet?: AudioNode;
}

/** How much of each voice goes to the room. */
const send: Record<Voice, number> = { flauta: 0.5, harpa: 0.42, violino: 0.42, cordas: 0.6, alaude: 0.3, tambor: 0.16, sino: 0.7, caixa: 0.6, baixo: 0.1 };

/** Where each one sits, from the left (-1) to the right (1). */
const place: Record<Voice, number> = { flauta: -0.16, harpa: 0.34, violino: 0.2, cordas: 0, alaude: -0.38, tambor: -0.06, sino: 0.28, caixa: 0.1, baixo: 0 };

/** How loud each one is in the group, so that the same `vol` weighs the same whoever plays it. */
const trim: Record<Voice, number> = { flauta: 0.74, harpa: 0.78, violino: 2.6, cordas: 2.2, alaude: 1.7, tambor: 1.7, sino: 1.2, caixa: 1.3, baixo: 0.68 };

/** A player's seat in the group: the instrument's body, its place and its share of the room. */
export function seat(a: BaseAudioContext, voice: Voice, dry: AudioNode, wet: AudioNode): Out {
	const input = a.createGain();
	input.gain.value = trim[voice];
	let last: AudioNode = input;
	const eq = (type: BiquadFilterType, hz: number, q: number, db: number) => {
		const f = a.createBiquadFilter();
		f.type = type;
		f.frequency.value = hz;
		f.Q.value = q;
		f.gain.value = db;
		last.connect(f);
		last = f;
	};
	if (voice === 'violino') {
		// The wood of the box: the air in it, the plates, the bridge.
		eq('highpass', 190, 0.7, 0);
		eq('peaking', 290, 2.2, 4);
		eq('peaking', 520, 2, 3.5);
		eq('peaking', 1150, 1.4, -5);
		eq('peaking', 2500, 1.3, 4);
		eq('lowpass', 5200, 0.6, 0);
	} else if (voice === 'cordas') {
		eq('highpass', 120, 0.7, 0);
		eq('peaking', 420, 1, 2);
	} else if (voice === 'harpa') {
		eq('peaking', 230, 1.1, 3);
	} else if (voice === 'alaude') {
		eq('highpass', 110, 0.7, 0);
		eq('peaking', 700, 1.2, 3);
	} else if (voice === 'baixo') {
		// Small speakers don't reach the root: the notes above it have to say it.
		eq('peaking', 260, 0.8, 4);
	}
	let end: AudioNode = last;
	if (a.createStereoPanner) {
		const pan = a.createStereoPanner();
		pan.pan.value = place[voice];
		end = last.connect(pan);
	}
	end.connect(dry);
	const s = a.createGain();
	s.gain.value = send[voice];
	end.connect(s).connect(wet);
	return { dry: input };
}

function route(a: BaseAudioContext, g: AudioNode, out: Out, voice: Voice) {
	g.connect(out.dry);
	if (!out.wet) return;
	const s = a.createGain();
	s.gain.value = send[voice];
	g.connect(s).connect(out.wet);
}

const RATE = 44100;
interface Gut {
	/** How long it rings at 220 Hz, in seconds; higher notes die sooner. */
	ring: number;
	/** Where it is plucked, as a share of its length. */
	at: number;
	/** How soft the finger is: how much of the edge the first shape loses. */
	soft: number;
	/** How much brightness each pass along the string costs (0 to 0.5). */
	dull: number;
	/** The nail or the quill: noise at the start. */
	nail: number;
}
const guts: Record<'harpa' | 'alaude' | 'baixo', Gut> = {
	harpa: { ring: 3.4, at: 0.4, soft: 3, dull: 0.13, nail: 0.05 },
	alaude: { ring: 1.5, at: 0.16, soft: 2, dull: 0.3, nail: 0.16 },
	baixo: { ring: 2.4, at: 0.3, soft: 7, dull: 0.4, nail: 0.02 }
};
const strings = new Map<string, AudioBuffer>();

/** One plucked string, sounded once and kept. */
function string(a: BaseAudioContext, kind: keyof typeof guts, f: number): AudioBuffer {
	const id = `${kind}${f.toFixed(2)}`;
	const kept = strings.get(id);
	if (kept) return kept;
	const gut = guts[kind];
	const ring = Math.min(3.2, Math.max(0.5, gut.ring * Math.pow(220 / f, 0.55)));
	const n = Math.floor(RATE * ring);
	const buf = a.createBuffer(1, n, RATE);
	const out = buf.getChannelData(0);
	const period = RATE / f;
	// The filter in the loop delays by `dull` of a sample; an all-pass tunes what is left.
	const size = Math.floor(period - gut.dull - 0.2);
	const frac = period - gut.dull - size;
	const c = (1 - frac) / (1 + frac);
	const line = new Float32Array(size);
	for (let i = 0; i < size; i++) {
		const x = i / size;
		line[i] = (x < gut.at ? x / gut.at : (1 - x) / (1 - gut.at)) * 2 - 1 + gut.nail * (Math.random() * 2 - 1) * 2;
	}
	for (let k = 0; k < gut.soft; k++) for (let i = 0; i < size; i++) line[i] = (line[i] + line[(i + 1) % size]) / 2;
	const mean = line.reduce((s, v) => s + v, 0) / size;
	const keep = Math.pow(0.001, period / RATE / ring);
	let before = 0;
	let apIn = 0;
	let apOut = 0;
	let top = 0.001;
	for (let i = 0, p = 0; i < n; i++, p = p + 1 === size ? 0 : p + 1) {
		const v = i < size ? line[p] - mean : line[p];
		out[i] = v;
		const lp = keep * ((1 - gut.dull) * v + gut.dull * before);
		before = v;
		const ap = c * lp + apIn - c * apOut;
		apIn = lp;
		apOut = ap;
		line[p] = ap;
		top = Math.max(top, Math.abs(v));
	}
	// It starts from rest and ends at rest: no clicks.
	const rise = Math.floor(RATE * 0.0015);
	const fall = Math.floor(n * 0.25);
	for (let i = 0; i < n; i++) out[i] *= (Math.min(1, i / rise) * Math.min(1, (n - i) / fall)) / top;
	strings.set(id, buf);
	return buf;
}

function pluck(a: BaseAudioContext, out: Out, voice: 'harpa' | 'alaude' | 'baixo', f: number, t: number, stop: number, vol: number, cents = 0) {
	const src = a.createBufferSource();
	src.buffer = string(a, voice, f);
	src.detune.value = cents;
	const g = a.createGain();
	g.gain.setValueAtTime(vol, t);
	// The hand comes back to the string.
	g.gain.setTargetAtTime(0.0001, t + stop, 0.12);
	src.connect(g);
	route(a, g, out, voice);
	src.start(t);
	src.stop(t + stop + 0.8);
}

/** A struck sound: all attack, then it rings out. */
function struck(a: BaseAudioContext, out: Out, voice: Voice, f: number, t: number, ring: number, vol: number) {
	const osc = a.createOscillator();
	osc.frequency.value = f;
	const g = a.createGain();
	g.gain.setValueAtTime(0.0001, t);
	g.gain.exponentialRampToValueAtTime(vol, t + 0.004);
	g.gain.exponentialRampToValueAtTime(0.0001, t + ring);
	osc.connect(g);
	route(a, g, out, voice);
	osc.start(t);
	osc.stop(t + ring + 0.05);
}

/** The slow wave of a hand or a breath, on all of `to`, growing in after a moment. */
function sway(a: BaseAudioContext, to: AudioParam[], t: number, dur: number, depth: number, hz: number, after: number) {
	if (dur < after + 0.12) return;
	const lfo = a.createOscillator();
	const g = a.createGain();
	lfo.frequency.value = hz * (0.96 + Math.random() * 0.08);
	g.gain.value = 0;
	g.gain.setValueAtTime(0, t + after);
	g.gain.linearRampToValueAtTime(depth, t + after + 0.35);
	lfo.connect(g);
	for (const p of to) g.connect(p);
	lfo.start(t);
	lfo.stop(t + dur + 0.2);
}

/** A held note's loudness: it comes in, leans into its middle and lets go. */
function held(a: BaseAudioContext, t: number, dur: number, vol: number, attack: number, release: number): GainNode {
	const g = a.createGain();
	const end = t + Math.max(dur, attack + 0.03);
	const mid = t + attack + (end - t - attack) * 0.4;
	g.gain.setValueAtTime(0.0001, t);
	g.gain.linearRampToValueAtTime(vol * 0.82, t + attack);
	g.gain.linearRampToValueAtTime(vol, mid);
	g.gain.linearRampToValueAtTime(vol * 0.72, end);
	g.gain.setTargetAtTime(0.0001, end, release / 3);
	return g;
}

const waves = new WeakMap<BaseAudioContext, PeriodicWave>();
/** The flute's own tone: almost pure, with a little of the second and third. */
function pipe(a: BaseAudioContext): PeriodicWave {
	let w = waves.get(a);
	if (!w) {
		const imag = new Float32Array([0, 1, 0.3, 0.16, 0.05, 0.03, 0.012]);
		w = a.createPeriodicWave(new Float32Array(imag.length), imag);
		waves.set(a, w);
	}
	return w;
}

// A bell's partials don't line up: that is what makes it a bell.
const PARTIALS: [number, number, number][] = [
	[0.5, 0.16, 1.1],
	[1, 1, 1],
	[1.004, 0.35, 0.95],
	[2.76, 0.36, 0.55],
	[5.4, 0.15, 0.3],
	[8.9, 0.06, 0.16]
];

export function bell(a: BaseAudioContext, out: Out, f: number, t: number, ring: number, vol: number, voice: Voice = 'sino') {
	const g = a.createGain();
	g.gain.value = 0.85;
	for (const [ratio, amp, life] of PARTIALS) {
		if (f * ratio > 12000) continue;
		const osc = a.createOscillator();
		const p = a.createGain();
		osc.frequency.value = f * ratio;
		p.gain.setValueAtTime(0.0001, t);
		p.gain.exponentialRampToValueAtTime(vol * amp, t + 0.005);
		p.gain.exponentialRampToValueAtTime(0.0001, t + ring * life);
		osc.connect(p).connect(g);
		osc.start(t);
		osc.stop(t + ring * life + 0.05);
	}
	route(a, g, out, voice);
}

export function play(a: BaseAudioContext, out: Out, voice: Voice, f: number, t: number, dur: number, vol: number) {
	switch (voice) {
		case 'flauta': {
			const g = held(a, t, dur * 0.97, vol, Math.min(0.055, dur * 0.3), 0.12);
			const osc = a.createOscillator();
			osc.setPeriodicWave(pipe(a));
			// The breath finds the note.
			osc.frequency.setValueAtTime(f * 0.991, t);
			osc.frequency.exponentialRampToValueAtTime(f, t + 0.05);
			sway(a, [osc.detune], t, dur, 9, 4.9, 0.28);
			sway(a, [g.gain], t, dur, vol * 0.1, 4.9, 0.28);
			osc.connect(g);
			const air = a.createBufferSource();
			air.buffer = noise(a);
			air.loop = true;
			const bp = a.createBiquadFilter();
			bp.type = 'bandpass';
			bp.frequency.value = Math.min(f * 2.5, 3600);
			bp.Q.value = 0.9;
			const ag = a.createGain();
			ag.gain.setValueAtTime(0.16, t);
			ag.gain.exponentialRampToValueAtTime(0.035, t + 0.09);
			air.connect(bp).connect(ag).connect(g);
			route(a, g, out, voice);
			osc.start(t);
			osc.stop(t + dur + 0.4);
			air.start(t, Math.random());
			air.stop(t + dur + 0.4);
			return;
		}
		case 'violino': {
			const g = held(a, t, dur, vol, Math.min(0.075, dur * 0.35), 0.13);
			const lp = a.createBiquadFilter();
			lp.type = 'lowpass';
			lp.Q.value = 0.4;
			// The bow bites and then lets the string sing.
			lp.frequency.setValueAtTime(Math.min(f * 3, 2600), t);
			lp.frequency.linearRampToValueAtTime(Math.min(f * 6.5, 5200), t + Math.min(0.16, dur * 0.5));
			lp.frequency.linearRampToValueAtTime(Math.min(f * 4, 3600), t + dur);
			const hand: AudioParam[] = [];
			for (const cents of [-2.5, 2.5]) {
				const osc = a.createOscillator();
				const half = a.createGain();
				half.gain.value = 0.5;
				osc.type = 'sawtooth';
				osc.frequency.setValueAtTime(f * 0.99, t);
				osc.frequency.exponentialRampToValueAtTime(f, t + 0.06);
				osc.detune.value = cents;
				hand.push(osc.detune);
				osc.connect(half).connect(lp);
				osc.start(t);
				osc.stop(t + dur + 0.45);
			}
			sway(a, hand, t, dur, 13, 5.5, 0.2);
			const hair = a.createBufferSource();
			hair.buffer = noise(a);
			hair.loop = true;
			const hg = a.createGain();
			hg.gain.setValueAtTime(0.07, t);
			hg.gain.exponentialRampToValueAtTime(0.012, t + 0.1);
			hair.connect(hg).connect(lp);
			hair.start(t, Math.random());
			hair.stop(t + dur + 0.45);
			lp.connect(g);
			route(a, g, out, voice);
			return;
		}
		case 'cordas': {
			// Four players who never quite agree.
			const g = held(a, t, dur * 1.02, vol, Math.min(0.55, dur * 0.4), 0.8);
			const lp = a.createBiquadFilter();
			lp.type = 'lowpass';
			lp.Q.value = 0.3;
			lp.frequency.setValueAtTime(Math.min(f * 2, 900), t);
			lp.frequency.linearRampToValueAtTime(Math.min(f * 4.5, 1900), t + dur * 0.5);
			lp.frequency.linearRampToValueAtTime(Math.min(f * 2.5, 1100), t + dur);
			lp.connect(g);
			for (const cents of [-9, -3, 4, 8]) {
				const osc = a.createOscillator();
				const part = a.createGain();
				part.gain.value = 0.5;
				osc.type = 'sawtooth';
				osc.frequency.value = f;
				osc.detune.value = cents;
				osc.connect(part).connect(lp);
				osc.start(t);
				osc.stop(t + dur + 1.6);
			}
			route(a, g, out, voice);
			return;
		}
		case 'harpa':
			pluck(a, out, voice, f, t, Math.max(1.6, dur * 2), vol);
			return;
		case 'alaude':
			// A course is two strings, a hair apart.
			pluck(a, out, voice, f, t, Math.max(0.5, dur * 1.2), vol * 0.62, -3);
			pluck(a, out, voice, f, t + 0.007, Math.max(0.5, dur * 1.2), vol * 0.5, 4);
			return;
		case 'baixo':
			pluck(a, out, voice, f, t, dur * 0.92, vol);
			return;
		case 'caixa':
			struck(a, out, voice, f, t, 1.9, vol);
			struck(a, out, voice, f * 3.01, t, 0.7, vol * 0.16);
			struck(a, out, voice, f * 6.2, t, 0.22, vol * 0.08);
			return;
		case 'sino':
			bell(a, out, f, t, 3.4, vol);
			return;
	}
}

/** The hand drum: b is the palm in the middle, t the fingers at the rim, k a clap. */
export function drum(a: BaseAudioContext, out: Out, hit: string, t: number, vol: number) {
	const src = a.createBufferSource();
	src.buffer = noise(a);
	const f = a.createBiquadFilter();
	const g = a.createGain();
	const low = hit === 'b';
	f.type = low ? 'lowpass' : 'bandpass';
	f.frequency.value = low ? 380 : hit === 'k' ? 1500 : 1100;
	f.Q.value = low ? 0.5 : 1.1;
	const dur = low ? 0.08 : hit === 'k' ? 0.09 : 0.05;
	g.gain.setValueAtTime(0.0001, t);
	g.gain.exponentialRampToValueAtTime(vol * (low ? 0.6 : hit === 'k' ? 1.7 : 0.5), t + 0.002);
	g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
	src.connect(f).connect(g);
	route(a, g, out, 'tambor');
	src.start(t, Math.random());
	src.stop(t + dur + 0.02);
	if (hit === 'k') return;
	// The skin: its note bends down as it settles, and one a little above it dies first.
	for (const [ratio, amp, life] of low ? [[1, 1, 0.34], [1.59, 0.35, 0.16]] : [[2.1, 0.32, 0.12]]) {
		const osc = a.createOscillator();
		const og = a.createGain();
		osc.frequency.setValueAtTime(112 * ratio, t);
		osc.frequency.exponentialRampToValueAtTime(78 * ratio, t + 0.09);
		og.gain.setValueAtTime(0.0001, t);
		og.gain.exponentialRampToValueAtTime(vol * amp, t + 0.004);
		og.gain.exponentialRampToValueAtTime(0.0001, t + life);
		osc.connect(og);
		route(a, og, out, 'tambor');
		osc.start(t);
		osc.stop(t + life + 0.03);
	}
}
