// Sound effects for CardVerse, made on the spot with the Web Audio API (no files):
// blows, lasers, gunshots, explosions and a few magic sounds. They follow the same on/off
// switch as the rest of the site's sounds.
import { feel } from '$lib/feel.svelte';

export type Sfx =
	| 'whoosh'
	| 'hit'
	| 'bighit'
	| 'laser'
	| 'boom'
	| 'heal'
	| 'magic'
	| 'lightning'
	| 'shot'
	| 'shots'
	| 'shatter'
	| 'whip'
	| 'sizzle'
	| 'sad'
	| 'spooky'
	| 'stampede'
	| 'ufo'
	| 'coin'
	| 'shield'
	| 'hole';

/** Which card makes which sound when it works. */
export const cardSfx: Record<string, Sfx> = {
	raio_laser: 'laser',
	abducao: 'ufo',
	meteoros: 'boom',
	buraco_negro: 'hole',
	troca_coleira: 'magic',
	reativar: 'heal',
	campo_forca: 'shield',
	torre: 'ufo',
	biscoita: 'heal',
	meowpatine: 'lightning',
	engenheiro: 'magic',
	patrulheiro: 'shield',
	chihuahua: 'shots',
	billy: 'shots',
	duelo: 'shot',
	procurado: 'coin',
	poodle: 'coin',
	boiada: 'stampede',
	laco: 'whip',
	sopa: 'sizzle',
	fingir: 'sad',
	tocaia: 'shots',
	do_fundo: 'spooky',
	pitbull: 'bighit',
	galgo: 'whoosh'
};

let ctx: AudioContext | null = null;
let noise: AudioBuffer | null = null;

function audio(): AudioContext | null {
	if (typeof window === 'undefined' || !feel.sound) return null;
	if (!ctx) {
		const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
		if (!AC) return null;
		ctx = new AC();
	}
	if (ctx.state === 'suspended') void ctx.resume();
	return ctx;
}

function noiseBuffer(ac: AudioContext): AudioBuffer {
	if (!noise) {
		noise = ac.createBuffer(1, ac.sampleRate, ac.sampleRate);
		const d = noise.getChannelData(0);
		for (let i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1;
	}
	return noise;
}

/** A burst of noise through a filter, like a thump, a whoosh or a crash. */
function burst(ac: AudioContext, at: number, len: number, vol: number, type: BiquadFilterType, from: number, to = from) {
	const src = ac.createBufferSource();
	src.buffer = noiseBuffer(ac);
	const filter = ac.createBiquadFilter();
	filter.type = type;
	filter.frequency.setValueAtTime(from, at);
	filter.frequency.exponentialRampToValueAtTime(Math.max(to, 20), at + len);
	const gain = ac.createGain();
	gain.gain.setValueAtTime(vol, at);
	gain.gain.exponentialRampToValueAtTime(0.0001, at + len);
	src.connect(filter).connect(gain).connect(ac.destination);
	src.start(at);
	src.stop(at + len + 0.02);
}

/** A tone that can slide from one pitch to another. */
function tone(ac: AudioContext, at: number, len: number, type: OscillatorType, from: number, to: number, vol: number) {
	const osc = ac.createOscillator();
	osc.type = type;
	osc.frequency.setValueAtTime(from, at);
	osc.frequency.exponentialRampToValueAtTime(Math.max(to, 20), at + len);
	const gain = ac.createGain();
	gain.gain.setValueAtTime(vol, at);
	gain.gain.exponentialRampToValueAtTime(0.0001, at + len);
	osc.connect(gain).connect(ac.destination);
	osc.start(at);
	osc.stop(at + len + 0.02);
}

export function sfx(kind: Sfx) {
	const ac = audio();
	if (!ac) return;
	const t = ac.currentTime;
	switch (kind) {
		case 'whoosh':
			burst(ac, t, 0.22, 0.12, 'bandpass', 500, 2600);
			break;
		case 'hit':
			burst(ac, t, 0.1, 0.22, 'lowpass', 1800, 300);
			tone(ac, t, 0.12, 'sine', 160, 60, 0.3);
			break;
		case 'bighit':
			burst(ac, t, 0.22, 0.32, 'lowpass', 2400, 200);
			tone(ac, t, 0.28, 'sine', 120, 38, 0.45);
			burst(ac, t + 0.02, 0.06, 0.18, 'highpass', 2000, 6000);
			break;
		case 'laser':
			tone(ac, t, 0.28, 'sawtooth', 1800, 160, 0.08);
			tone(ac, t, 0.28, 'square', 1200, 120, 0.04);
			break;
		case 'boom':
			burst(ac, t, 0.9, 0.4, 'lowpass', 900, 60);
			tone(ac, t, 0.7, 'sine', 90, 30, 0.5);
			break;
		case 'hole':
			tone(ac, t, 0.9, 'sawtooth', 600, 40, 0.1);
			burst(ac, t, 0.9, 0.2, 'lowpass', 1200, 50);
			break;
		case 'heal':
			[523, 659, 784, 1047].forEach((f, i) => tone(ac, t + i * 0.07, 0.25, 'sine', f, f * 1.01, 0.1));
			break;
		case 'magic':
			[880, 1175, 1568, 1760].forEach((f, i) => tone(ac, t + i * 0.05, 0.18, 'triangle', f, f * 1.2, 0.08));
			burst(ac, t, 0.3, 0.05, 'highpass', 4000, 8000);
			break;
		case 'lightning':
			for (let i = 0; i < 6; i++) tone(ac, t + i * 0.045, 0.06, 'sawtooth', 300 + Math.random() * 1500, 100, 0.09);
			burst(ac, t, 0.7, 0.3, 'bandpass', 3000, 400);
			tone(ac, t + 0.05, 0.6, 'sine', 80, 35, 0.35);
			break;
		case 'shot':
			burst(ac, t, 0.12, 0.45, 'highpass', 1500, 700);
			tone(ac, t, 0.1, 'sine', 220, 50, 0.3);
			break;
		case 'shots':
			for (let i = 0; i < 4; i++) {
				burst(ac, t + i * 0.11, 0.1, 0.4, 'highpass', 1500, 700);
				tone(ac, t + i * 0.11, 0.09, 'sine', 220, 50, 0.25);
			}
			break;
		case 'shatter':
			burst(ac, t, 0.4, 0.25, 'highpass', 3000, 9000);
			tone(ac, t, 0.3, 'square', 440, 80, 0.08);
			break;
		case 'whip':
			burst(ac, t, 0.12, 0.35, 'highpass', 2500, 8000);
			tone(ac, t, 0.1, 'sawtooth', 2200, 600, 0.06);
			break;
		case 'sizzle':
			burst(ac, t, 0.7, 0.14, 'highpass', 5000, 7000);
			break;
		case 'sad':
			[392, 370, 349, 311].forEach((f, i) => tone(ac, t + i * 0.22, 0.3, 'sawtooth', f, f * 0.97, 0.07));
			break;
		case 'spooky':
			tone(ac, t, 0.8, 'sine', 140, 420, 0.12);
			tone(ac, t + 0.05, 0.8, 'triangle', 145, 436, 0.06);
			break;
		case 'stampede':
			for (let i = 0; i < 9; i++) tone(ac, t + i * 0.09, 0.09, 'sine', 90 + (i % 3) * 12, 50, 0.3);
			burst(ac, t, 0.9, 0.18, 'lowpass', 600, 150);
			break;
		case 'ufo':
			tone(ac, t, 0.7, 'sine', 300, 900, 0.1);
			tone(ac, t, 0.7, 'sine', 310, 960, 0.06);
			break;
		case 'coin':
			tone(ac, t, 0.08, 'square', 988, 988, 0.06);
			tone(ac, t + 0.08, 0.25, 'square', 1319, 1319, 0.06);
			break;
		case 'shield':
			tone(ac, t, 0.35, 'triangle', 300, 900, 0.1);
			burst(ac, t, 0.25, 0.1, 'bandpass', 2500, 2500);
			break;
	}
}
