// Game feel: haptics, sound effects, motion and graphics settings, shared by the hub and games.
//
// Haptics: in the app (see $lib/native) the phone's own haptic engine plays them, for any
// event. In browsers, Android has navigator.vibrate. iPhone Safari doesn't, but since
// iOS 18 toggling a <input type="checkbox" switch> gives a light haptic tick, and only
// inside a tap; events that arrive on their own (a websocket message) can't vibrate there.
// Sounds are synthesized with Web Audio, so there are no files to download.

import { isApp, nativeHaptic, type HapticKind } from './native';

const KEY = 'gn-feel';

/** How rich games may draw: 'auto' lets the device decide (see richGraphics). */
export type Graphics = 'auto' | 'leve' | 'caprichado';
const graphicsChoices: Graphics[] = ['auto', 'leve', 'caprichado'];

export const feel = $state({ sound: true, haptics: true, graphics: 'auto' as Graphics });

try {
	Object.assign(feel, JSON.parse(localStorage.getItem(KEY) ?? '{}'));
} catch {
	/* private mode or bad JSON: keep the defaults */
}
if (!graphicsChoices.includes(feel.graphics)) feel.graphics = 'auto';

export function saveFeel() {
	try {
		localStorage.setItem(KEY, JSON.stringify(feel));
	} catch {
		/* not saved; fine */
	}
}

/** True when the person asked their system for less motion. */
export const reducedMotion =
	typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;

/** A transition duration that respects reduced motion. */
export const ms = (n: number) => (reducedMotion ? 0 : n);

// ---- Haptics ----

// thud: something heavy lands (a piece, a big loss); coin: money changes hands.
type Haptic = HapticKind;
const patterns: Record<Haptic, number | number[]> = {
	tap: 8,
	select: 14,
	success: [12, 60, 18],
	warning: [30, 50, 30, 50, 40],
	thud: 40,
	coin: [6, 40, 10]
};

let iosSwitch: HTMLLabelElement | null = null;

/** Fields that bring the keyboard up. */
const TEXT = 'textarea, [contenteditable="true"], input:not([type="checkbox"], [type="radio"], [type="range"], [type="button"], [type="submit"])';

function iosTick() {
	// The click takes the focus: for someone typing, the keyboard would close, or flicker and move
	// the page if the focus came back. What they feel there is the keyboard's own.
	if (document.activeElement?.matches(TEXT)) return;
	if (!iosSwitch) {
		iosSwitch = document.createElement('label');
		iosSwitch.setAttribute('aria-hidden', 'true');
		iosSwitch.style.cssText = 'position:fixed;left:-100px;top:0;width:1px;height:1px;overflow:hidden;opacity:0';
		const input = document.createElement('input');
		input.type = 'checkbox';
		input.setAttribute('switch', '');
		input.tabIndex = -1;
		iosSwitch.appendChild(input);
		document.body.appendChild(iosSwitch);
	}
	iosSwitch.click();
}

/**
 * Whether anything here can vibrate: the app, or a touch screen (Android browsers vibrate, an
 * iPhone ticks). A computer can't, though its browser may say it has navigator.vibrate.
 */
export function canVibrate(): boolean {
	return isApp() || (typeof matchMedia === 'function' && matchMedia('(pointer: coarse)').matches);
}

export function haptic(kind: Haptic = 'tap') {
	if (!feel.haptics) return;
	if (nativeHaptic(kind)) return;
	if (typeof navigator.vibrate === 'function') {
		navigator.vibrate(patterns[kind]);
	} else {
		iosTick();
		if (kind === 'success' || kind === 'warning' || kind === 'coin') setTimeout(iosTick, 90);
	}
}

// ---- Graphics ----

let webgl2: boolean | undefined;

function hasWebGL2(): boolean {
	if (webgl2 === undefined) {
		try {
			const gl = document.createElement('canvas').getContext('webgl2');
			webgl2 = !!gl;
			gl?.getExtension('WEBGL_lose_context')?.loseContext(); // only asked, not kept
		} catch {
			webgl2 = false;
		}
	}
	return webgl2;
}

/** A computer with a mouse or trackpad (as opposed to a phone or tablet in a browser). */
function desktop(): boolean {
	return typeof matchMedia === 'function' && matchMedia('(hover: hover) and (pointer: fine)').matches;
}

/**
 * Whether games should draw their richer look (3D, WebGL) instead of the light one. Chosen on
 * the profile page; 'auto' means rich in the app and on computers, where WebGL2 is there, and
 * light in phone browsers, which pay for it in battery and heat.
 */
export function richGraphics(): boolean {
	if (feel.graphics === 'caprichado') return true;
	if (feel.graphics === 'leve') return false;
	return (isApp() || desktop()) && hasWebGL2();
}

// ---- Sounds ----

let ctx: AudioContext | null = null;

function audio(): AudioContext | null {
	if (!feel.sound) return null;
	if (!ctx) {
		const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
		if (!AC) return null;
		ctx = new AC();
	}
	if (ctx.state === 'suspended') ctx.resume().catch(() => {});
	return ctx;
}

/** One short note: frequency (Hz), start offset and length (s), wave and volume. */
function note(ac: AudioContext, freq: number, at: number, len: number, type: OscillatorType = 'sine', vol = 0.12, slideTo?: number) {
	const t = ac.currentTime + at;
	const osc = ac.createOscillator();
	const gain = ac.createGain();
	osc.type = type;
	osc.frequency.setValueAtTime(freq, t);
	if (slideTo) osc.frequency.exponentialRampToValueAtTime(slideTo, t + len);
	gain.gain.setValueAtTime(0.0001, t);
	gain.gain.exponentialRampToValueAtTime(vol, t + 0.01);
	gain.gain.exponentialRampToValueAtTime(0.0001, t + len);
	osc.connect(gain).connect(ac.destination);
	osc.start(t);
	osc.stop(t + len + 0.02);
}

export type Sound =
	| 'tap'
	| 'select'
	| 'vote'
	| 'push'
	| 'deploy'
	| 'rollback'
	| 'turn'
	| 'chat'
	| 'join'
	| 'win'
	| 'lose'
	| 'reveal'
	| 'tick'
	| 'drumroll'
	| 'fanfare';

export function sound(name: Sound) {
	const ac = audio();
	if (!ac) return;
	switch (name) {
		case 'tap':
			note(ac, 520, 0, 0.05, 'triangle', 0.04);
			break;
		case 'select':
			note(ac, 660, 0, 0.07, 'triangle', 0.06);
			break;
		case 'vote':
			note(ac, 440, 0, 0.08, 'square', 0.04);
			note(ac, 660, 0.07, 0.1, 'square', 0.04);
			break;
		case 'push':
			note(ac, 300, 0, 0.18, 'sawtooth', 0.05, 900);
			break;
		case 'deploy':
			[523, 659, 784, 1047].forEach((f, i) => note(ac, f, i * 0.09, 0.22, 'triangle', 0.1));
			break;
		case 'rollback':
			note(ac, 440, 0, 0.35, 'sawtooth', 0.08, 110);
			note(ac, 220, 0.18, 0.4, 'square', 0.05, 80);
			break;
		case 'turn':
			note(ac, 880, 0, 0.12, 'sine', 0.1);
			note(ac, 1175, 0.12, 0.18, 'sine', 0.1);
			break;
		case 'chat':
			note(ac, 1046, 0, 0.06, 'sine', 0.06);
			note(ac, 1318, 0.06, 0.08, 'sine', 0.05);
			break;
		case 'join':
			note(ac, 587, 0, 0.1, 'triangle', 0.07);
			note(ac, 880, 0.08, 0.14, 'triangle', 0.07);
			break;
		case 'reveal':
			note(ac, 220, 0, 0.25, 'sine', 0.08, 440);
			break;
		case 'win':
			[523, 659, 784, 659, 784, 1047].forEach((f, i) => note(ac, f, i * 0.11, 0.25, 'triangle', 0.1));
			break;
		case 'lose':
			[392, 370, 349, 262].forEach((f, i) => note(ac, f, i * 0.2, 0.35, 'sawtooth', 0.06));
			break;
		case 'tick':
			// One click of a wheel going round.
			note(ac, 1400, 0, 0.03, 'square', 0.03);
			break;
		case 'drumroll':
			// A snare-ish roll that swells for about three seconds, then one hit.
			for (let i = 0; i < 64; i++) note(ac, i % 2 ? 150 : 170, i * 0.05, 0.05, 'triangle', 0.02 + (i / 64) * 0.07);
			note(ac, 90, 3.2, 0.5, 'triangle', 0.16, 45);
			break;
		case 'fanfare':
			// Ta-da: three rising notes into a held chord.
			[523, 659, 784].forEach((f, i) => note(ac, f, i * 0.12, 0.16, 'sawtooth', 0.07));
			[523, 784, 1047, 1319].forEach((f) => note(ac, f, 0.36, 0.9, 'triangle', 0.08));
			[1568, 2093].forEach((f, i) => note(ac, f, 0.5 + i * 0.12, 0.5, 'sine', 0.05));
			break;
	}
}

/** Feedback for a tap on any button: a tick you feel and, softly, hear. */
export function tapFeedback() {
	haptic('tap');
	sound('tap');
}
