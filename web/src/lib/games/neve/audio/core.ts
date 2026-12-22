// The game's own sound, made live with Web Audio: no audio files. This file owns the one
// AudioContext, the two buses (effects and music) and the room they sound in; sfx.ts and
// music.ts build on it.
//
// Browsers only let sound start from a tap, so nothing plays until unlock() has run inside
// one (the match screen calls it on every pointer down).

let ctx: AudioContext | null = null;
let sfxBus: GainNode | null = null;
let musicBus: GainNode | null = null;
let room: ConvolverNode | null = null;
let noiseBuffer: AudioBuffer | null = null;

/** The context, made on first use; null where there is no Web Audio. */
export function ac(): AudioContext | null {
	if (ctx) return ctx;
	if (typeof window === 'undefined') return null;
	const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
	if (!AC) return null;
	ctx = new AC();
	const d = desk(ctx);
	sfxBus = d.sfx;
	musicBus = d.music;
	room = d.room;
	return ctx;
}

/** The mixing desk: the effects, the music and the room, through one limiter. */
export function desk(ctx: BaseAudioContext): { sfx: GainNode; music: GainNode; room: ConvolverNode } {
	// A gentle limiter, so a pile of effects over the music never clips.
	const limiter = ctx.createDynamicsCompressor();
	limiter.threshold.value = -10;
	limiter.knee.value = 14;
	limiter.ratio.value = 7;
	limiter.attack.value = 0.004;
	limiter.release.value = 0.25;
	limiter.connect(ctx.destination);
	const sfx = ctx.createGain();
	sfx.gain.value = 0.95;
	sfx.connect(limiter);
	// The music sits well under the effects.
	const music = ctx.createGain();
	music.gain.value = 0.62;
	music.connect(limiter);
	// A small stone room: noise that dies away. Everything sends a little to it.
	const room = ctx.createConvolver();
	room.buffer = decay(ctx, 1.9);
	const wet = ctx.createGain();
	wet.gain.value = 0.55;
	room.connect(wet).connect(music);
	return { sfx, music, room };
}

function decay(a: BaseAudioContext, seconds: number): AudioBuffer {
	const n = Math.floor(a.sampleRate * seconds);
	// The walls answer a moment later than the instrument, which keeps the notes clear.
	const gap = Math.floor(a.sampleRate * 0.016);
	const buf = a.createBuffer(2, n, a.sampleRate);
	for (let c = 0; c < 2; c++) {
		const d = buf.getChannelData(c);
		let low = 0;
		for (let i = gap; i < n; i++) {
			const t = i / n;
			// Darker as it dies, like a room with wood and cloth in it.
			const k = 0.5 - 0.42 * t;
			low += k * (Math.random() * 2 - 1 - low);
			d[i] = low * Math.pow(1 - t, 3.2);
		}
	}
	return buf;
}

/** Call inside a tap: wakes the context up. True once sound can play. */
export function unlock(): boolean {
	const a = ac();
	if (!a) return false;
	// Not only 'suspended': a call or Siri leaves it 'interrupted' on an iPhone.
	if (a.state !== 'running') a.resume().catch(() => {});
	return a.state === 'running';
}

export const running = () => ctx?.state === 'running';
export const sfxOut = () => sfxBus!;
export const musicOut = () => musicBus!;
export const roomIn = () => room!;

/** Two seconds of white noise, shared by every breath, click and drum. */
export function noise(a: BaseAudioContext): AudioBuffer {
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

let resting: ReturnType<typeof setTimeout> | undefined;
/** The match is over with: once the last notes die away, the audio stops using the battery. */
export function rest() {
	resting = setTimeout(() => hush(true), 2500);
}
export const stay = () => clearTimeout(resting);

const SEMI: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };

/** The frequency of a note name: "F#4", "Bb3". */
export function freq(note: string): number {
	const m = /^([A-G])([#b]?)(\d)$/.exec(note);
	if (!m) return 0;
	const n = SEMI[m[1]] + (m[2] === '#' ? 1 : m[2] === 'b' ? -1 : 0) + (Number(m[3]) + 1) * 12;
	return 440 * Math.pow(2, (n - 69) / 12);
}
