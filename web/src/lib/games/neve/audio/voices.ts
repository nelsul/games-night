// The instruments: each one plays a note at a time from a frequency, a length and a
// loudness. A small folk group: flute, harp, fiddle, lute, hand drum, strings behind them,
// and the bells the journey is about.
import { noise } from './core';

export type Voice = 'flauta' | 'harpa' | 'violino' | 'cordas' | 'alaude' | 'tambor' | 'sino' | 'caixa' | 'baixo';

/** Where a voice goes: straight out, and some of it into the room. */
export interface Out {
	dry: AudioNode;
	wet: AudioNode;
}

/** How much of each voice goes to the room. */
const send: Record<Voice, number> = { flauta: 0.5, harpa: 0.45, violino: 0.4, cordas: 0.55, alaude: 0.3, tambor: 0.18, sino: 0.7, caixa: 0.6, baixo: 0.1 };

function route(a: AudioContext, g: AudioNode, out: Out, voice: Voice) {
	g.connect(out.dry);
	const s = a.createGain();
	s.gain.value = send[voice];
	g.connect(s).connect(out.wet);
}

const waves = new Map<string, PeriodicWave>();
function pulse(a: AudioContext, duty: number): PeriodicWave {
	const id = `p${duty}`;
	let w = waves.get(id);
	if (!w) {
		const n = 24;
		const real = new Float32Array(n);
		const imag = new Float32Array(n);
		for (let i = 1; i < n; i++) real[i] = (2 / (i * Math.PI)) * Math.sin(i * Math.PI * duty);
		w = a.createPeriodicWave(real, imag);
		waves.set(id, w);
	}
	return w;
}

function vibrato(a: AudioContext, osc: OscillatorNode, t: number, dur: number, cents: number, hz: number, after: number) {
	if (dur < after + 0.12) return;
	const lfo = a.createOscillator();
	const depth = a.createGain();
	lfo.frequency.value = hz;
	depth.gain.setValueAtTime(0, t);
	depth.gain.setValueAtTime(0, t + after);
	depth.gain.linearRampToValueAtTime(cents, t + after + 0.18);
	lfo.connect(depth).connect(osc.detune);
	lfo.start(t);
	lfo.stop(t + dur + 0.1);
}

/** A plucked or struck sound: all attack, then it rings out. */
function pluck(a: AudioContext, out: Out, voice: Voice, f: number, t: number, ring: number, vol: number, type: OscillatorType | PeriodicWave, cut: number) {
	const osc = a.createOscillator();
	if (!(type instanceof PeriodicWave)) osc.type = type;
	else osc.setPeriodicWave(type);
	osc.frequency.value = f;
	const lp = a.createBiquadFilter();
	lp.type = 'lowpass';
	lp.frequency.setValueAtTime(Math.min(cut, 12000), t);
	lp.frequency.exponentialRampToValueAtTime(Math.max(f * 1.2, 300), t + ring * 0.6);
	const g = a.createGain();
	g.gain.setValueAtTime(0.0001, t);
	g.gain.exponentialRampToValueAtTime(vol, t + 0.006);
	g.gain.exponentialRampToValueAtTime(0.0001, t + ring);
	osc.connect(lp).connect(g);
	route(a, g, out, voice);
	osc.start(t);
	osc.stop(t + ring + 0.05);
}

/** A sound that is held: in over `attack`, out over `release`. */
function held(a: AudioContext, t: number, dur: number, vol: number, attack: number, release: number): GainNode {
	const g = a.createGain();
	const end = t + Math.max(dur, attack + 0.02);
	g.gain.setValueAtTime(0.0001, t);
	g.gain.linearRampToValueAtTime(vol, t + attack);
	g.gain.setValueAtTime(vol, end - 0.01);
	g.gain.linearRampToValueAtTime(0.0001, end + release);
	return g;
}

// A bell's partials don't line up: that is what makes it a bell.
const PARTIALS: [number, number, number][] = [
	[1, 1, 1],
	[2.76, 0.42, 0.62],
	[5.4, 0.2, 0.36],
	[8.9, 0.09, 0.2]
];

export function bell(a: AudioContext, out: Out, f: number, t: number, ring: number, vol: number, voice: Voice = 'sino') {
	const g = a.createGain();
	g.gain.value = 1;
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

export function play(a: AudioContext, out: Out, voice: Voice, f: number, t: number, dur: number, vol: number) {
	switch (voice) {
		case 'flauta': {
			const g = held(a, t, dur * 0.94, vol, Math.min(0.06, dur * 0.3), 0.09);
			const osc = a.createOscillator();
			osc.type = 'sine';
			osc.frequency.value = f;
			vibrato(a, osc, t, dur, 14, 5.2, 0.22);
			const second = a.createOscillator();
			const sg = a.createGain();
			second.type = 'triangle';
			second.frequency.value = f * 2;
			sg.gain.value = 0.12;
			osc.connect(g);
			second.connect(sg).connect(g);
			// The breath in it.
			const air = a.createBufferSource();
			air.buffer = noise(a);
			air.loop = true;
			const bp = a.createBiquadFilter();
			bp.type = 'bandpass';
			bp.frequency.value = f * 2;
			bp.Q.value = 2.5;
			const ag = a.createGain();
			ag.gain.setValueAtTime(0.3, t);
			ag.gain.exponentialRampToValueAtTime(0.06, t + 0.12);
			air.connect(bp).connect(ag).connect(g);
			route(a, g, out, voice);
			for (const s of [osc, second]) {
				s.start(t);
				s.stop(t + dur + 0.2);
			}
			air.start(t, Math.random());
			air.stop(t + dur + 0.2);
			return;
		}
		case 'violino': {
			const g = held(a, t, dur * 0.92, vol, Math.min(0.07, dur * 0.35), 0.08);
			const osc = a.createOscillator();
			osc.type = 'sawtooth';
			osc.frequency.value = f;
			vibrato(a, osc, t, dur, 18, 5.8, 0.14);
			const lp = a.createBiquadFilter();
			lp.type = 'lowpass';
			lp.frequency.value = Math.min(f * 4, 3600);
			lp.Q.value = 0.8;
			osc.connect(lp).connect(g);
			route(a, g, out, voice);
			osc.start(t);
			osc.stop(t + dur + 0.2);
			return;
		}
		case 'cordas': {
			const g = held(a, t, dur, vol, Math.min(0.4, dur * 0.4), 0.5);
			const lp = a.createBiquadFilter();
			lp.type = 'lowpass';
			lp.frequency.value = Math.min(f * 3, 1500);
			lp.connect(g);
			for (const cents of [-6, 6]) {
				const osc = a.createOscillator();
				osc.type = 'sawtooth';
				osc.frequency.value = f;
				osc.detune.value = cents;
				osc.connect(lp);
				osc.start(t);
				osc.stop(t + dur + 0.7);
			}
			route(a, g, out, voice);
			return;
		}
		case 'harpa':
			pluck(a, out, voice, f, t, Math.max(1.5, dur * 1.5), vol, 'triangle', f * 7);
			return;
		case 'alaude':
			pluck(a, out, voice, f, t, 0.5, vol * 0.75, pulse(a, 0.2), f * 6);
			return;
		case 'caixa': {
			pluck(a, out, voice, f, t, 1.3, vol, 'sine', 9000);
			pluck(a, out, voice, f * 4.02, t, 0.5, vol * 0.2, 'sine', 12000);
			return;
		}
		case 'sino':
			bell(a, out, f, t, 3.2, vol);
			return;
		case 'baixo': {
			const g = held(a, t, dur * 0.86, vol, 0.02, 0.08);
			const osc = a.createOscillator();
			osc.type = 'triangle';
			osc.frequency.value = f;
			osc.connect(g);
			route(a, g, out, voice);
			osc.start(t);
			osc.stop(t + dur + 0.15);
			return;
		}
	}
}

/** The hand drum: b is the palm in the middle, t the fingers at the rim, k a clap. */
export function drum(a: AudioContext, out: Out, hit: string, t: number, vol: number) {
	const src = a.createBufferSource();
	src.buffer = noise(a);
	const f = a.createBiquadFilter();
	const g = a.createGain();
	const low = hit === 'b';
	f.type = low ? 'lowpass' : 'bandpass';
	f.frequency.value = low ? 420 : hit === 'k' ? 1500 : 900;
	f.Q.value = low ? 0.5 : 1.2;
	const dur = low ? 0.09 : 0.06;
	g.gain.setValueAtTime(vol * (low ? 0.7 : 0.5), t);
	g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
	src.connect(f).connect(g);
	route(a, g, out, 'tambor');
	src.start(t, Math.random());
	src.stop(t + dur + 0.02);
	if (hit === 'k') return;
	const osc = a.createOscillator();
	const og = a.createGain();
	osc.frequency.setValueAtTime(low ? 118 : 210, t);
	osc.frequency.exponentialRampToValueAtTime(low ? 62 : 150, t + 0.12);
	og.gain.setValueAtTime(vol * (low ? 1 : 0.35), t);
	og.gain.exponentialRampToValueAtTime(0.0001, t + (low ? 0.24 : 0.1));
	osc.connect(og);
	route(a, og, out, 'tambor');
	osc.start(t);
	osc.stop(t + 0.26);
}
