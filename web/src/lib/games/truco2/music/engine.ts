// Truco 2's music, made live with Web Audio: a small roda de samba at the back of a
// boteco, with no audio files. A piece writes one bar at a time (pieces.ts); the band
// builds each note's nodes just before it plays, so a busy bar doesn't stall the table.
//
// Two layers: Band turns a piece into sound on any audio context (a live one, or an
// offline one to measure a mix), and Music is the live player a match holds: it starts
// on the first tap, pauses in the background, and fades from one piece to the next.

export const mtof = (m: number) => 440 * Math.pow(2, (m - 69) / 12);
const PC: Record<string, number> = { C: 0, D: 2, E: 4, F: 5, G: 7, A: 9, B: 11 };
/** "F#5" → its MIDI number. */
export function nn(name: string): number {
	const m = /^([A-G])([#b]?)(-?\d)$/.exec(name);
	if (!m) throw new Error(`note ${name}`);
	return PC[m[1]] + (m[2] === '#' ? 1 : m[2] === 'b' ? -1 : 0) + (Number(m[3]) + 1) * 12;
}
export interface Note {
	step: number;
	midi: number;
	len: number;
}
/** "r:2 A4:2 D5:12" → the notes of a bar, in steps (a 16th each). */
export function line(str: string, steps = 16): Note[] {
	let step = 0;
	const out: Note[] = [];
	for (const tok of str.trim().split(/\s+/)) {
		const [n, d] = tok.split(':');
		const len = Number(d);
		if (n !== 'r') out.push({ step, midi: nn(n), len });
		step += len;
	}
	if (step !== steps) throw new Error(`a bar of ${step} steps, not ${steps}: ${str}`);
	return out;
}
export const rand = (a: number, b: number) => a + Math.random() * (b - a);

/** Plays a voice at a step of the bar (fractions are fine), for len steps. */
export type Writer = (voice: Voice, step: number, note: number, len: number, vel: number) => void;
export interface Piece {
	id: string;
	/** Its name, as people read it. */
	name: string;
	/** Quarter notes a minute; a bar is 16 steps, a 16th each (two bars of a samba's 2/4). */
	bpm: number;
	bars: number;
	/** How loud the piece sits, so all pieces sound alike. */
	level?: number;
	score(n: Writer, bar: number, loop: number): void;
}

/** How long after its sound is over a note's nodes are let go. */
const TAIL = 0.25;

interface Pending {
	t: number;
	voice: Voice;
	midi: number;
	dur: number;
	vel: number;
}

/** The players: a piece's notes, built on an audio context and sent to `to`. */
export class Band {
	/** Everything the band plays; the live player fades it. */
	readonly out: GainNode;
	private ch = {} as Record<Voice, AudioNode>;
	private noise: AudioBuffer;
	private queue: Pending[] = [];
	// Notes still connected, and when to let go of them: a note's nodes stay in the audio
	// graph (and cost time on every block) until they are disconnected, even long silent.
	private live: { node: AudioNode; until: number }[] = [];
	private piece: Piece | null = null;
	private bar = 0;
	private next = 0;
	private s16 = 0;

	readonly ac: BaseAudioContext;

	constructor(ac: BaseAudioContext, to: AudioNode) {
		this.ac = ac;
		this.out = ac.createGain();
		this.out.connect(to);
		this.noise = noiseBuffer(ac, 2);
		// The room: a small bar, not a hall. One mono reverb for the whole band.
		const room = ac.createConvolver();
		room.channelCount = 1;
		room.channelCountMode = 'explicit';
		room.buffer = impulse(ac, 0.9, 3);
		room.connect(this.out);
		for (const [voice, [dry, wet, pan]] of Object.entries(MIX) as [Voice, [number, number, number]][]) {
			const g = ac.createGain();
			let head: AudioNode = g;
			if (pan && ac.createStereoPanner) {
				const p = ac.createStereoPanner();
				p.pan.value = pan;
				g.connect(p);
				head = p;
			}
			const d = ac.createGain();
			d.gain.value = dry;
			head.connect(d).connect(this.out);
			if (wet) {
				const w = ac.createGain();
				w.gain.value = wet;
				head.connect(w).connect(room);
			}
			this.ch[voice] = g;
		}
	}

	/** Starts a piece from its first bar at time `at`; null stops writing new bars. */
	start(piece: Piece | null, at = 0) {
		this.piece = piece;
		this.queue = [];
		this.bar = 0;
		this.next = at;
		this.s16 = piece ? 60 / piece.bpm / 4 : 0;
	}

	/** Writes the bars that start within `ahead` seconds, then builds the notes about to play. */
	pump(now: number, ahead = 0.5, build = 0.25) {
		const piece = this.piece;
		while (piece && this.next < now + ahead) {
			const t0 = this.next;
			const level = piece.level ?? 1;
			piece.score(
				(voice, step, note, len, vel) => this.queue.push({ t: t0 + step * this.s16, voice, midi: note, dur: len * this.s16, vel: vel * level }),
				this.bar % piece.bars,
				Math.floor(this.bar / piece.bars)
			);
			this.queue.sort((a, b) => a.t - b.t);
			this.next += 16 * this.s16;
			this.bar++;
		}
		while (this.queue.length && this.queue[0].t < now + build) {
			const p = this.queue.shift() as Pending;
			if (p.t < now - 0.02) continue;
			const node = this.gain(1);
			node.connect(this.ch[p.voice]);
			const end = VOICES[p.voice](this, p.t, p.midi, p.dur, p.vel, node);
			this.live.push({ node, until: Math.max(end, p.t + p.dur) + TAIL });
		}
		this.release(now);
	}

	/** Disconnects the notes that are over (all of them, with no time given). */
	release(now = Infinity) {
		if (!this.live.some((n) => n.until < now)) return;
		this.live = this.live.filter((n) => {
			if (n.until >= now) return true;
			n.node.disconnect();
			return false;
		});
	}

	// ---- building blocks for the voices ----
	osc(type: OscillatorType, f: number, t: number, end: number) {
		const o = this.ac.createOscillator();
		o.type = type;
		// A plain value, not an automation event: an oscillator whose frequency has events
		// is computed sample by sample (the drums that sweep add their own events).
		o.frequency.value = f;
		o.start(t);
		o.stop(end);
		return o;
	}
	noiseSrc(t: number, end: number) {
		const n = this.ac.createBufferSource();
		n.buffer = this.noise;
		n.loop = true;
		n.start(t, Math.random());
		n.stop(end);
		return n;
	}
	gain(v = 0) {
		const g = this.ac.createGain();
		g.gain.value = v;
		return g;
	}
	filter(type: BiquadFilterType, f: number, q = 0.7) {
		const b = this.ac.createBiquadFilter();
		b.type = type;
		b.frequency.value = f;
		b.Q.value = q;
		return b;
	}
}

function impulse(ac: BaseAudioContext, seconds: number, decay: number) {
	const len = Math.floor(ac.sampleRate * seconds);
	const buf = ac.createBuffer(1, len, ac.sampleRate);
	const d = buf.getChannelData(0);
	for (let i = 0; i < len; i++) d[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / len, decay);
	return buf;
}
function noiseBuffer(ac: BaseAudioContext, seconds: number) {
	const len = Math.floor(ac.sampleRate * seconds);
	const buf = ac.createBuffer(1, len, ac.sampleRate);
	const d = buf.getChannelData(0);
	for (let i = 0; i < len; i++) d[i] = Math.random() * 2 - 1;
	return buf;
}

// An envelope on a gain: attack to peak, fall toward peak × sus, release at t + d.
// Returns when the sound is over.
function env(g: GainNode, t: number, d: number, peak: number, a = 0.005, tau = 0.3, sus = 0, rel = 0.08) {
	g.gain.setValueAtTime(0, t);
	g.gain.linearRampToValueAtTime(peak, t + a);
	g.gain.setTargetAtTime(peak * sus, t + a, tau);
	g.gain.setTargetAtTime(0, Math.max(t + a, t + d), rel);
	// A last fixed value: a target curve never ends, and the browser would keep computing it.
	const end = t + Math.max(a, d) + rel * 7;
	g.gain.setValueAtTime(0, end);
	return end;
}
// A burst of filtered noise that dies away: the skin, the jingles, the seeds.
function burst(b: Band, t: number, ch: AudioNode, type: BiquadFilterType, f: number, q: number, peak: number, attack: number, tau: number) {
	const filter = b.filter(type, f, q);
	const g = b.gain();
	g.gain.setValueAtTime(0, t);
	g.gain.linearRampToValueAtTime(peak, t + attack);
	g.gain.setTargetAtTime(0, t + attack, tau);
	const end = t + attack + tau * 7;
	g.gain.setValueAtTime(0, end);
	b.noiseSrc(t, end).connect(filter).connect(g).connect(ch);
	return end;
}

/** A voice plays one note and returns when its sound is over. */
type Play = (b: Band, t: number, midi: number, d: number, v: number, ch: AudioNode) => number;

// ---------- the roda ----------
const VOICES = {
	// Cavaquinho: four steel strings, bright and short. It keeps the centro.
	cavaco(b, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = b.gain();
		const end = env(a, t, d, 0.26 * v, 0.002, 0.1, 0, 0.05);
		const lp = b.filter('lowpass', 1600 + 4400 * v, 1.2);
		lp.frequency.setTargetAtTime(1000, t + 0.004, 0.06);
		// One oscillator a string: the cavaquinho plays more notes than the rest of the roda.
		b.osc('sawtooth', f, t, end).connect(lp);
		lp.connect(a).connect(ch);
		return end;
	},
	// Violão: nylon strings, round.
	violao(b, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = b.gain();
		const end = env(a, t, d, 0.26 * v, 0.003, 0.3, 0, 0.12);
		const lp = b.filter('lowpass', 650 + 3000 * v, 0.8);
		lp.frequency.setTargetAtTime(430, t + 0.01, 0.14);
		b.osc('triangle', f, t, end).connect(lp);
		const g2 = b.gain(0.3);
		b.osc('sawtooth', f * 1.002, t, end).connect(g2).connect(lp);
		lp.connect(a).connect(ch);
		return end;
	},
	// The low strings of a seven-string violão: the baixaria that walks between chords.
	baixo(b, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = b.gain();
		const end = env(a, t, d * 0.9, 0.22 * v, 0.005, 0.3, 0.25, 0.07);
		const lp = b.filter('lowpass', 700 + 1100 * v, 0.9);
		lp.frequency.setTargetAtTime(520, t + 0.01, 0.12);
		b.osc('sine', f, t, end).connect(lp);
		const g2 = b.gain(0.6);
		b.osc('triangle', f, t, end).connect(g2).connect(lp);
		// A phone's speaker has no low octave: this is what it plays of the bass.
		const g3 = b.gain(0.3);
		b.osc('sawtooth', f * 2, t, end).connect(g3).connect(lp);
		lp.connect(a).connect(ch);
		return end;
	},
	// Bandolim: pairs of strings a hair apart, picked hard. It carries the tune.
	bandolim(b, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = b.gain();
		const end = env(a, t, d, 0.22 * v, 0.002, 0.16, 0.05, 0.06);
		const lp = b.filter('lowpass', 2200 + 3600 * v, 1);
		lp.frequency.setTargetAtTime(1500, t + 0.005, 0.09);
		for (const cents of [-6, 6]) b.osc('sawtooth', f * Math.pow(2, cents / 1200), t, end).connect(lp);
		lp.connect(a).connect(ch);
		return end;
	},
	// Flauta: breath first, then a pure tone with a late vibrato.
	flauta(b, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = b.gain();
		const end = env(a, t, d * 0.95, 0.22 * v, 0.05, 0.2, 0.8, 0.08);
		const o = b.osc('sine', f, t, end);
		const vib = b.gain(0);
		vib.gain.setValueAtTime(0, t);
		vib.gain.linearRampToValueAtTime(f * 0.007, t + Math.min(0.35, d));
		b.osc('sine', 5.2, t, end).connect(vib).connect(o.frequency);
		const h = b.gain(0.09);
		b.osc('triangle', f * 2, t, end).connect(h).connect(a);
		o.connect(a);
		a.connect(ch);
		burst(b, t, ch, 'bandpass', f * 2.2, 1.2, 0.06 * v, 0.02, 0.05);
		return end;
	},

	// ---- the batucada ---- (for these the note picks the stroke)
	// Surdo: 0 a muffled stroke, 1 the open one that answers it.
	surdo(b, t, stroke, _d, v, ch) {
		const open = stroke > 0;
		const from = open ? 84 : 98;
		const a = b.gain();
		const end = env(a, t, 0.01, (open ? 0.45 : 0.28) * v, 0.003, open ? 0.2 : 0.055, 0, open ? 0.09 : 0.03);
		const o = b.osc('sine', from, t, end);
		o.frequency.setValueAtTime(from, t);
		o.frequency.exponentialRampToValueAtTime(from * 0.7, t + 0.22);
		o.connect(a).connect(ch);
		burst(b, t, ch, 'lowpass', 420, 0.6, 0.3 * v, 0.002, 0.02);
		return end;
	},
	// Pandeiro: 0 the thumb on the skin, 1 the fingertips (only the jingles), 2 a slap.
	pandeiro(b, t, stroke, _d, v, ch) {
		let end = burst(b, t, ch, 'bandpass', 8300, 1.6, (stroke === 2 ? 0.24 : 0.16) * v, 0.002, stroke === 2 ? 0.05 : 0.028);
		if (stroke === 0) {
			const a = b.gain();
			end = Math.max(end, env(a, t, 0.01, 0.42 * v, 0.002, 0.06, 0, 0.03));
			const o = b.osc('sine', 150, t, end);
			o.frequency.setValueAtTime(150, t);
			o.frequency.exponentialRampToValueAtTime(96, t + 0.07);
			o.connect(a).connect(ch);
		}
		if (stroke === 2) end = Math.max(end, burst(b, t, ch, 'bandpass', 1500, 1, 0.3 * v, 0.001, 0.024));
		return end;
	},
	// Tamborim: a small, tight skin hit with a stick.
	tamborim(b, t, _n, _d, v, ch) {
		const a = b.gain();
		const end = env(a, t, 0.004, 0.26 * v, 0.001, 0.025, 0, 0.015);
		const o = b.osc('triangle', 920, t, end);
		o.frequency.setValueAtTime(920, t);
		o.frequency.exponentialRampToValueAtTime(720, t + 0.03);
		o.connect(a).connect(ch);
		return Math.max(end, burst(b, t, ch, 'bandpass', 3100, 3, 0.6 * v, 0.001, 0.018));
	},
	// Ganzá: seeds in a tube, back and forth.
	ganza(b, t, _n, _d, v, ch) {
		return burst(b, t, ch, 'bandpass', 6800, 0.8, 0.32 * v, 0.012, 0.028);
	},
	// Palmas: the table joins in.
	palmas(b, t, _n, _d, v, ch) {
		const bp = b.filter('bandpass', rand(1150, 1350), 1.2);
		const g = b.gain();
		g.gain.setValueAtTime(0, t);
		for (const k of [0, 0.012, 0.024]) {
			g.gain.setValueAtTime(0.6 * v, t + k);
			g.gain.setTargetAtTime(0.05 * v, t + k + 0.001, 0.004);
		}
		g.gain.setValueAtTime(0.55 * v, t + 0.036);
		g.gain.setTargetAtTime(0, t + 0.037, 0.05);
		g.gain.setValueAtTime(0, t + 0.4);
		b.noiseSrc(t, t + 0.4).connect(bp).connect(g).connect(ch);
		return t + 0.4;
	}
} satisfies Record<string, Play>;

export type Voice = keyof typeof VOICES;

/** [dry, reverb, pan] for each voice: where it sits in the room. */
const MIX: Record<Voice, [number, number, number]> = {
	cavaco: [0.62, 0.1, 0.3],
	violao: [0.75, 0.1, -0.3],
	baixo: [0.85, 0.03, -0.1],
	bandolim: [0.9, 0.18, 0.12],
	flauta: [0.75, 0.25, -0.12],
	surdo: [0.85, 0.08, 0],
	pandeiro: [0.6, 0.1, 0.22],
	tamborim: [0.42, 0.12, -0.35],
	ganza: [0.42, 0.08, 0.4],
	palmas: [0.4, 0.22, 0]
};

/** The live player: one piece at a time, on the phone's own speaker. */
export class Music {
	private ac: AudioContext | null = null;
	private master: GainNode | null = null;
	private band: Band | null = null;
	private timer: ReturnType<typeof setInterval> | undefined;
	private volume = 0.5;
	private wanted: Piece | null = null;

	// Phones only let sound start from a tap: the first one anywhere starts it.
	private unlock = () => {
		if (!this.wanted) return;
		this.loud(true);
		if (this.ac?.state === 'suspended' && !document.hidden) this.ac.resume().catch(() => {});
	};
	// iPhones mute web sound with the silent switch unless the page says it plays media.
	// While music plays, the page says so (the audio session, Safari 16.4 and later); with
	// the music off it goes back to normal, and the switch silences the game's sounds again.
	private loud(on: boolean) {
		const session = (navigator as unknown as { audioSession?: { type: string } }).audioSession;
		if (!session) return;
		try {
			session.type = on ? 'playback' : 'auto';
		} catch {
			// an older or stricter browser: the switch keeps muting
		}
	}
	// In the background the music pauses and the page stops saying it plays media, so a
	// locked phone doesn't show a paused "Now Playing" card for the site.
	private visibility = () => {
		if (!this.ac) return;
		if (document.hidden) {
			this.ac.suspend().catch(() => {});
			this.loud(false);
		} else if (this.wanted) {
			this.loud(true);
			this.ac.resume().catch(() => {});
		}
	};

	private init(): boolean {
		if (this.ac) return true;
		const AC = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
		if (!AC) return false;
		this.loud(true);
		const ac = (this.ac = new AC());
		this.master = ac.createGain();
		this.master.gain.value = this.volume;
		const comp = ac.createDynamicsCompressor();
		comp.threshold.value = -18;
		comp.knee.value = 12;
		comp.ratio.value = 3;
		comp.attack.value = 0.008;
		comp.release.value = 0.25;
		comp.connect(this.master).connect(ac.destination);
		this.band = new Band(ac, comp);
		this.band.out.gain.value = 0;
		document.addEventListener('pointerdown', this.unlock, true);
		document.addEventListener('keydown', this.unlock, true);
		document.addEventListener('visibilitychange', this.visibility);
		return true;
	}

	/** Volume from 0 to 1. */
	setVolume(v: number) {
		this.volume = v;
		if (this.master && this.ac) this.master.gain.setTargetAtTime(v, this.ac.currentTime, 0.08);
	}

	/** Plays this piece (the one playing fades out first), or fades to silence. */
	play(piece: Piece | null, fade = 0.8) {
		if (piece === this.wanted) return;
		const was = this.wanted;
		this.wanted = piece;
		if (!piece) {
			this.loud(false);
			this.fadeTo(0, fade);
			this.band?.start(null);
			clearInterval(this.timer);
			this.timer = undefined;
			// Once it has faded, stop the audio altogether: a running context keeps the
			// phone's audio hardware awake even when it plays only silence.
			setTimeout(() => {
				if (!this.wanted) this.ac?.suspend().catch(() => {});
			}, (fade + 0.5) * 1000);
			return;
		}
		if (!this.init() || !this.ac || !this.band) return;
		this.unlock();
		const now = this.ac.currentTime;
		// The piece playing fades out, and the new one comes in on its first bar.
		const gap = was ? fade : 0;
		const g = this.band.out.gain;
		g.cancelScheduledValues(now);
		g.setValueAtTime(g.value, now);
		if (was) g.linearRampToValueAtTime(0, now + gap);
		g.linearRampToValueAtTime(1, now + gap + fade);
		this.band.start(piece, now + gap + 0.12);
		if (!this.timer) this.timer = setInterval(() => this.tick(), 50);
		this.tick();
	}

	private fadeTo(level: number, seconds: number) {
		if (!this.ac || !this.band) return;
		const g = this.band.out.gain;
		const now = this.ac.currentTime;
		g.cancelScheduledValues(now);
		g.setValueAtTime(g.value, now);
		g.linearRampToValueAtTime(level, now + Math.max(0.02, seconds));
	}

	private tick() {
		if (this.ac && this.band && this.ac.state === 'running') this.band.pump(this.ac.currentTime);
	}

	destroy() {
		clearInterval(this.timer);
		this.timer = undefined;
		document.removeEventListener('pointerdown', this.unlock, true);
		document.removeEventListener('keydown', this.unlock, true);
		document.removeEventListener('visibilitychange', this.visibility);
		this.loud(false);
		this.band?.release();
		this.ac?.close().catch(() => {});
		this.ac = null;
		this.band = null;
		this.master = null;
		this.wanted = null;
	}
}
