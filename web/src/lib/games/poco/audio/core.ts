// The game's own sound, made live with Web Audio: no audio files. This file owns the
// one AudioContext and the two buses (effects and music); sfx.ts and music.ts build on it.
//
// Browsers only let sound start from a tap, so nothing plays until unlock() has run inside
// one (the match screen calls it on every pointer down).

let ctx: AudioContext | null = null;
let sfxBus: GainNode | null = null;
let musicBus: GainNode | null = null;
let noiseBuffer: AudioBuffer | null = null;

/** The context, made on first use; null where there is no Web Audio. */
export function ac(): AudioContext | null {
	if (ctx) return ctx;
	const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
	if (!AC) return null;
	ctx = new AC();
	// A gentle limiter, so a pile of effects over the music never clips.
	const limiter = ctx.createDynamicsCompressor();
	limiter.threshold.value = -10;
	limiter.knee.value = 12;
	limiter.ratio.value = 8;
	limiter.attack.value = 0.003;
	limiter.release.value = 0.2;
	limiter.connect(ctx.destination);
	sfxBus = ctx.createGain();
	sfxBus.gain.value = 0.9;
	sfxBus.connect(limiter);
	musicBus = ctx.createGain();
	musicBus.gain.value = 0.6;
	musicBus.connect(limiter);
	return ctx;
}

/** Call inside a tap: wakes the context up. True once sound can play. */
export function unlock(): boolean {
	const a = ac();
	if (!a) return false;
	if (a.state === 'suspended') a.resume().catch(() => {});
	return a.state === 'running';
}

export const running = () => ctx?.state === 'running';
export const sfxOut = () => sfxBus!;
export const musicOut = () => musicBus!;

/** Two seconds of white noise, shared by every hiss, click and drum. */
export function noise(a: AudioContext): AudioBuffer {
	if (!noiseBuffer) {
		noiseBuffer = a.createBuffer(1, a.sampleRate * 2, a.sampleRate);
		const data = noiseBuffer.getChannelData(0);
		for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
	}
	return noiseBuffer;
}

/** Sound stops while the page is hidden (a locked phone, another tab) and comes back with it. */
export function hush(hidden: boolean) {
	if (!ctx) return;
	if (hidden) ctx.suspend().catch(() => {});
	else ctx.resume().catch(() => {});
}
