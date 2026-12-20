// The game's sounds, made on the spot with Web Audio: thumb-piano notes, paper and wind.
// Every number is a note of one scale, so a run played to the sky climbs it and a flock
// rings as a chord. They follow the site's sound switch.
import { feel } from '$lib/feel.svelte';
import type { Face, TileSuit } from './types';

let ctx: AudioContext | null = null;
let noise: AudioBuffer | null = null;
let out: GainNode | null = null;

function audio(): AudioContext | null {
	if (typeof window === 'undefined' || !feel.sound) return null;
	if (!ctx) {
		const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
		if (!AC) return null;
		ctx = new AC();
		out = ctx.createGain();
		out.gain.value = 0.8;
		out.connect(ctx.destination);
	}
	if (ctx.state === 'suspended') void ctx.resume().catch(() => {});
	return ctx;
}

// A major pentatonic scale over two octaves and a bit, from the C below the middle.
const scale = [0, 2, 4, 7, 9, 12, 14, 16, 19, 21, 24, 26];
const pitch = (n: number) => 261.63 * 2 ** (scale[Math.min(11, Math.max(0, n - 1))] / 12);

/** A plucked metal tongue: a round note, a brighter one an octave and a half up, a click. */
function pluck(ac: AudioContext, freq: number, wait = 0, vol = 0.12, len = 0.9) {
	const t = ac.currentTime + wait;
	for (const [k, v, l] of [
		[1, 1, len],
		[2.98, 0.22, len * 0.35],
		[5.8, 0.07, len * 0.12]
	]) {
		const osc = ac.createOscillator();
		const gain = ac.createGain();
		osc.type = k === 1 ? 'triangle' : 'sine';
		osc.frequency.value = freq * k;
		gain.gain.setValueAtTime(0.0001, t);
		gain.gain.exponentialRampToValueAtTime(vol * v, t + 0.006);
		gain.gain.exponentialRampToValueAtTime(0.0001, t + l);
		osc.connect(gain).connect(out!);
		osc.start(t);
		osc.stop(t + l + 0.02);
	}
}

/** Noise through a filter that moves: wind when slow, paper when quick. */
function air(ac: AudioContext, wait: number, len: number, vol: number, from: number, to: number, q = 0.8, type: BiquadFilterType = 'bandpass') {
	if (!noise) {
		noise = ac.createBuffer(1, ac.sampleRate * 2, ac.sampleRate);
		const d = noise.getChannelData(0);
		for (let i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1;
	}
	const t = ac.currentTime + wait;
	const src = ac.createBufferSource();
	src.buffer = noise;
	src.loop = true;
	const filter = ac.createBiquadFilter();
	filter.type = type;
	filter.Q.value = q;
	filter.frequency.setValueAtTime(from, t);
	filter.frequency.exponentialRampToValueAtTime(to, t + len * 0.55);
	filter.frequency.exponentialRampToValueAtTime(from * 0.8, t + len);
	const gain = ac.createGain();
	gain.gain.setValueAtTime(0.0001, t);
	gain.gain.exponentialRampToValueAtTime(vol, t + len * 0.4);
	gain.gain.exponentialRampToValueAtTime(0.0001, t + len);
	src.connect(filter).connect(gain).connect(out!);
	src.start(t, Math.random());
	src.stop(t + len + 0.02);
}

/** A kite gets where it was going. */
export function land(s: TileSuit, n: number, wait = 0) {
	const ac = audio();
	if (!ac) return;
	if (s === 'wind') {
		pluck(ac, pitch(8), wait, 0.06);
		pluck(ac, pitch(11), wait + 0.05, 0.06);
	} else pluck(ac, pitch(n), wait, 0.1);
}

/** A whole set: its notes one after the other, or together. */
export function line(faces: Face[]) {
	const ac = audio();
	if (!ac) return;
	const flock = faces.length > 1 && faces[0].n === faces[1].n;
	faces.forEach((f, i) => (flock ? pluck(ac, pitch(f.n) * [1, 1.25, 1.5, 2][i], i * 0.035, 0.07) : pluck(ac, pitch(f.n), i * 0.07, 0.08)));
}

export function paper() {
	const ac = audio();
	if (ac) air(ac, 0, 0.12, 0.05, 2600, 5200, 0.7, 'highpass');
}

export function gust(power = 1) {
	const ac = audio();
	if (ac) air(ac, 0, 0.9 + power * 0.5, 0.05 + 0.05 * power, 260, 900 + 500 * power, 1.1);
}

/** Your turn: two notes up. */
export function turn() {
	const ac = audio();
	if (!ac) return;
	pluck(ac, pitch(6), 0, 0.13);
	pluck(ac, pitch(9), 0.12, 0.13, 1.2);
}

export function no() {
	const ac = audio();
	if (!ac) return;
	pluck(ac, 130, 0, 0.1, 0.25);
	pluck(ac, 116, 0.08, 0.1, 0.3);
}

export function tick() {
	const ac = audio();
	if (ac) pluck(ac, pitch(10), 0, 0.035, 0.12);
}

export function takeoff() {
	const ac = audio();
	if (!ac) return;
	gust(1.3);
	[1, 3, 4, 6, 8].forEach((n, i) => pluck(ac, pitch(n), 0.1 + i * 0.07, 0.09));
}

/** A run wins the sky: the whole scale, climbing over a long gust. */
export function fly() {
	const ac = audio();
	if (!ac) return;
	air(ac, 0, 2.4, 0.12, 240, 1700, 1);
	for (let i = 0; i < 12; i++) pluck(ac, pitch(i + 1), 0.25 + i * 0.085, 0.05 + i * 0.004, 1.1);
	[8, 10, 12].forEach((n) => pluck(ac, pitch(n), 1.5, 0.06, 1.8));
}

export function win() {
	const ac = audio();
	if (!ac) return;
	// A short country-fair phrase, in two voices.
	[6, 8, 9, 8, 6, 9, 11, 11].forEach((n, i) => {
		const at = [0, 0.16, 0.32, 0.48, 0.64, 0.8, 1.04, 1.36][i];
		pluck(ac, pitch(n), at, 0.11, 0.8);
		pluck(ac, pitch(Math.max(1, n - 2)), at, 0.06, 0.8);
	});
	[1, 3, 6].forEach((n) => pluck(ac, pitch(n), 1.36, 0.08, 2));
	gust(1);
}
