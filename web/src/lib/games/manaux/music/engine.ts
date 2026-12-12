// A small synthesizer for Banco Manaux's music, made live with Web Audio: no audio files.
// A piece writes one bar at a time (pieces.ts); the engine builds each note's nodes just
// before it plays, so a busy bar doesn't stall the board. One piece plays at a time, and
// changing piece crossfades.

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
export const pick = <T>(xs: T[]) => xs[Math.floor(Math.random() * xs.length)];

/** [dry, reverb, echo, pan] for one channel of a piece. */
export type Mix = [number, number, number, number?];
export interface Writer {
	/** Plays an instrument at a step of the bar (fractions are fine), for len steps. */
	n(inst: InstName, step: number, note: number | string, len: number, vel: number, ch?: string): void;
}
export interface Piece {
	id: string;
	bpm: number;
	bars: number;
	/** Steps (16ths) in a bar: 16 for 4/4, 12 for a waltz. */
	steps?: number;
	/** How loud the piece sits, so all pieces sound alike. */
	level?: number;
	/** The echo's time in beats, and how much of it comes back. */
	echo?: number;
	feedback?: number;
	room?: 'small' | 'hall';
	mix: Record<string, Mix>;
	score(w: Writer, bar: number, loop: number): void;
}

/** The longest a note sounds past its length (a pad's release, a kalimba ringing out). */
const TAIL = 4;

interface Pending {
	t: number;
	inst: InstName;
	midi: number;
	dur: number;
	vel: number;
	ch: AudioNode;
}

class Session {
	out: GainNode;
	wet: GainNode;
	ch: Record<string, AudioNode> = {};
	queue: Pending[] = [];
	// Notes still connected, and when to let go of them: a note's nodes stay in the audio
	// graph (and cost time on every block) until they are disconnected, even long silent.
	live: { out: GainNode; until: number }[] = [];
	bar = 0;
	next: number;
	s16: number;

	readonly m: Music;
	readonly piece: Piece;

	constructor(m: Music, piece: Piece, fadeIn: number) {
		this.m = m;
		this.piece = piece;
		const ac = m.ac!;
		this.out = ac.createGain();
		const level = piece.level ?? 1;
		this.out.gain.setValueAtTime(0, ac.currentTime);
		this.out.gain.linearRampToValueAtTime(level, ac.currentTime + Math.max(0.01, fadeIn));
		this.out.connect(m.bus!);
		// The reverb is shared by every piece (one convolver costs as much as the rest of
		// the music); this piece's sends go through wet, which fades with it.
		this.wet = ac.createGain();
		this.wet.gain.setValueAtTime(0, ac.currentTime);
		this.wet.gain.linearRampToValueAtTime(level, ac.currentTime + Math.max(0.01, fadeIn));
		this.wet.connect(m.reverb(piece.room ?? 'hall'));
		const rev = this.wet;
		const dly = ac.createDelay(2);
		dly.delayTime.value = (60 / piece.bpm) * (piece.echo ?? 0.75);
		const fb = ac.createGain();
		fb.gain.value = piece.feedback ?? 0.3;
		const tone = ac.createBiquadFilter();
		tone.type = 'lowpass';
		tone.frequency.value = 2400;
		dly.connect(tone);
		tone.connect(fb);
		fb.connect(dly);
		tone.connect(this.out);
		for (const [name, [dry, wet, echo, pan]] of Object.entries(piece.mix)) {
			const g = ac.createGain();
			let head: AudioNode = g;
			if (ac.createStereoPanner && pan) {
				const p = ac.createStereoPanner();
				p.pan.value = pan;
				g.connect(p);
				head = p;
			}
			const d = ac.createGain();
			d.gain.value = dry;
			head.connect(d).connect(this.out);
			if (wet) {
				const r = ac.createGain();
				r.gain.value = wet;
				head.connect(r).connect(rev);
			}
			if (echo) {
				const e = ac.createGain();
				e.gain.value = echo;
				head.connect(e).connect(dly);
			}
			this.ch[name] = g;
		}
		this.s16 = 60 / piece.bpm / 4;
		this.next = ac.currentTime + 0.12;
	}

	// Writes the bars that start soon, then builds the notes about to play.
	pump(now: number) {
		const steps = this.piece.steps ?? 16;
		while (this.next < now + 0.5) {
			const t0 = this.next;
			const writer: Writer = {
				n: (inst, step, note, len, vel, ch) => {
					const channel = this.ch[ch ?? inst];
					if (!channel) return;
					this.queue.push({ t: t0 + step * this.s16, inst, midi: typeof note === 'string' ? nn(note) : note, dur: len * this.s16, vel, ch: channel });
				}
			};
			this.piece.score(writer, this.bar % this.piece.bars, Math.floor(this.bar / this.piece.bars));
			this.queue.sort((a, b) => a.t - b.t);
			this.next += steps * this.s16;
			this.bar++;
		}
		while (this.queue.length && this.queue[0].t < now + 0.25) {
			const p = this.queue.shift()!;
			if (p.t < now - 0.02) continue;
			const out = this.m.gain(1);
			out.connect(p.ch);
			INST[p.inst](this.m, p.t, p.midi, p.dur, p.vel, out);
			this.live.push({ out, until: p.t + p.dur + TAIL });
		}
		this.release(now);
	}

	// Disconnects the notes that are over (all of them when it is the end).
	release(now = Infinity) {
		if (!this.live.some((n) => n.until < now)) return;
		this.live = this.live.filter((n) => {
			if (n.until >= now) return true;
			n.out.disconnect();
			return false;
		});
	}

	fadeOut(seconds: number) {
		const ac = this.m.ac!;
		this.queue = [];
		for (const g of [this.out, this.wet]) {
			g.gain.cancelScheduledValues(ac.currentTime);
			g.gain.setValueAtTime(g.gain.value, ac.currentTime);
			g.gain.linearRampToValueAtTime(0, ac.currentTime + Math.max(0.02, seconds));
		}
		setTimeout(() => {
			this.release();
			this.out.disconnect();
			this.wet.disconnect();
		}, (seconds + 3) * 1000);
	}
}

export class Music {
	ac: AudioContext | null = null;
	bus: AudioNode | null = null;
	master: GainNode | null = null;
	noise: AudioBuffer | null = null;
	private reverbs: Partial<Record<'hall' | 'small', ConvolverNode>> = {};
	pulse25: PeriodicWave | null = null;
	pulse12: PeriodicWave | null = null;
	private session: Session | null = null;
	private timer: ReturnType<typeof setInterval> | undefined;
	private volume = 0.5;
	private wanted: Piece | null = null;
	private keepAwake: HTMLAudioElement | null = null;
	private unlock = () => {
		if (!this.wanted) return;
		this.loud(true);
		if (this.ac?.state === 'suspended' && !document.hidden) this.ac.resume().catch(() => {});
	};
	// iPhones mute web sound with the silent switch unless the page says it plays media.
	// While music plays, the page says so: the audio session (Safari 16.4 and later), or
	// on older iPhones a silent <audio> loop, which does the same. With the music off it
	// goes back to normal, and the switch silences the game's sounds again.
	private loud(on: boolean) {
		const session = (navigator as unknown as { audioSession?: { type: string } }).audioSession;
		if (session) {
			try {
				session.type = on ? 'playback' : 'auto';
			} catch {
				// an older or stricter browser: the switch keeps muting
			}
			return;
		}
		if (!on) {
			this.keepAwake?.pause();
			return;
		}
		this.keepAwake ??= silentLoop();
		this.keepAwake.play().catch(() => {});
	}
	// In the background the music pauses and the page stops saying it plays media, so a locked
	// phone doesn't show a paused "Now Playing" card for the site.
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
		this.bus = comp;
		comp.connect(this.master).connect(ac.destination);
		this.noise = noiseBuffer(ac, 2);
		this.pulse25 = pulseWave(ac, 0.25);
		this.pulse12 = pulseWave(ac, 0.125);
		// Phones only let sound start from a tap: the first one anywhere starts it.
		document.addEventListener('pointerdown', this.unlock, true);
		document.addEventListener('keydown', this.unlock, true);
		document.addEventListener('visibilitychange', this.visibility);
		return true;
	}

	/** The shared reverb of a room, made on first use. Mono: a phone speaker can't tell,
	 * and it costs half of a stereo one. */
	reverb(room: 'hall' | 'small') {
		let r = this.reverbs[room];
		if (!r) {
			const ac = this.ac!;
			r = ac.createConvolver();
			r.channelCount = 1;
			r.channelCountMode = 'explicit';
			r.buffer = room === 'small' ? impulse(ac, 1, 3) : impulse(ac, 1.6, 2.4);
			r.connect(this.bus!);
			this.reverbs[room] = r;
		}
		return r;
	}

	/** Volume from 0 to 1. */
	setVolume(v: number) {
		this.volume = v;
		if (this.master && this.ac) this.master.gain.setTargetAtTime(v, this.ac.currentTime, 0.08);
	}

	/** Plays this piece (crossfading from the one playing), or fades to silence. */
	play(piece: Piece | null, fade = 1.2) {
		if (piece === this.wanted) return;
		this.wanted = piece;
		if (!piece) {
			this.loud(false);
			this.session?.fadeOut(fade);
			this.session = null;
			clearInterval(this.timer);
			this.timer = undefined;
			// Once it has faded, stop the audio altogether: a running context keeps the
			// phone's audio hardware awake even when it plays only silence.
			setTimeout(() => {
				if (!this.wanted) this.ac?.suspend().catch(() => {});
			}, (fade + 0.5) * 1000);
			return;
		}
		if (!this.init()) return;
		this.unlock();
		this.session?.fadeOut(fade);
		this.session = new Session(this, piece, fade);
		if (!this.timer) this.timer = setInterval(() => this.tick(), 50);
		this.tick();
	}

	private tick() {
		if (this.ac && this.session && this.ac.state === 'running') this.session.pump(this.ac.currentTime);
	}

	destroy() {
		clearInterval(this.timer);
		document.removeEventListener('pointerdown', this.unlock, true);
		document.removeEventListener('keydown', this.unlock, true);
		document.removeEventListener('visibilitychange', this.visibility);
		this.loud(false);
		this.keepAwake = null;
		this.ac?.close().catch(() => {});
		this.ac = null;
		this.reverbs = {};
		this.session = null;
		this.wanted = null;
	}

	// ---- building blocks for the instruments ----
	osc(type: OscillatorType | 'p25' | 'p12', f: number, t: number, end: number) {
		const o = this.ac!.createOscillator();
		if (type === 'p25') o.setPeriodicWave(this.pulse25!);
		else if (type === 'p12') o.setPeriodicWave(this.pulse12!);
		else o.type = type;
		// A plain value, not an automation event: an oscillator whose frequency has events
		// is computed sample by sample (instruments that sweep add their own events).
		o.frequency.value = f;
		o.start(t);
		o.stop(end);
		return o;
	}
	noiseSrc(t: number, end: number) {
		const n = this.ac!.createBufferSource();
		n.buffer = this.noise;
		n.loop = true;
		n.start(t, Math.random());
		n.stop(end);
		return n;
	}
	gain(v = 0) {
		const g = this.ac!.createGain();
		g.gain.value = v;
		return g;
	}
	filter(type: BiquadFilterType, f: number, q = 0.7) {
		const b = this.ac!.createBiquadFilter();
		b.type = type;
		b.frequency.value = f;
		b.Q.value = q;
		return b;
	}
}

// Half a second of silence as a WAV, looped by an <audio> element.
function silentLoop() {
	const n = 4000;
	const wav = new DataView(new ArrayBuffer(44 + n));
	const text = (at: number, str: string) => [...str].forEach((c, k) => wav.setUint8(at + k, c.charCodeAt(0)));
	text(0, 'RIFF');
	wav.setUint32(4, 36 + n, true);
	text(8, 'WAVEfmt ');
	wav.setUint32(16, 16, true);
	wav.setUint16(20, 1, true); // PCM
	wav.setUint16(22, 1, true); // mono
	wav.setUint32(24, 8000, true); // samples per second
	wav.setUint32(28, 8000, true); // bytes per second
	wav.setUint16(32, 1, true);
	wav.setUint16(34, 8, true); // 8 bits: 128 is silence
	text(36, 'data');
	wav.setUint32(40, n, true);
	for (let i = 0; i < n; i++) wav.setUint8(44 + i, 128);
	const a = new Audio(URL.createObjectURL(new Blob([wav], { type: 'audio/wav' })));
	a.loop = true;
	a.setAttribute('playsinline', '');
	return a;
}

function impulse(ac: AudioContext, seconds: number, decay: number) {
	const len = Math.floor(ac.sampleRate * seconds);
	const buf = ac.createBuffer(1, len, ac.sampleRate);
	const d = buf.getChannelData(0);
	for (let i = 0; i < len; i++) d[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / len, decay);
	return buf;
}
function noiseBuffer(ac: AudioContext, seconds: number) {
	const len = Math.floor(ac.sampleRate * seconds);
	const buf = ac.createBuffer(1, len, ac.sampleRate);
	const d = buf.getChannelData(0);
	for (let i = 0; i < len; i++) d[i] = Math.random() * 2 - 1;
	return buf;
}
function pulseWave(ac: AudioContext, duty: number) {
	const n = 48;
	const real = new Float32Array(n);
	const imag = new Float32Array(n);
	for (let k = 1; k < n; k++) {
		real[k] = Math.sin(2 * Math.PI * k * duty) / (k * Math.PI);
		imag[k] = (1 - Math.cos(2 * Math.PI * k * duty)) / (k * Math.PI);
	}
	return ac.createPeriodicWave(real, imag);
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

type Inst = (m: Music, t: number, midi: number, d: number, v: number, ch: AudioNode) => void;

// ---------- the instruments ----------
const INST = {
	// Electric piano: a round tone with a bell-like attack, from a few partials (FM would
	// cost a sample-by-sample oscillator).
	epiano(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d, 0.2 * v, 0.004, 0.9, 0.35, 0.25);
		m.osc('sine', f, t, end).connect(a);
		for (const [mul, level, tau] of [
			[2, 0.5, 0.25],
			[3, 0.18, 0.12],
			[14, 0.12, 0.02]
		]) {
			const g = m.gain();
			g.gain.setValueAtTime(level * v, t);
			g.gain.setTargetAtTime(0, t, tau);
			g.gain.setValueAtTime(0, t + tau * 8);
			m.osc('sine', f * mul, t, t + tau * 8).connect(g).connect(a);
		}
		a.connect(ch);
	},
	// Nylon string.
	pluck(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d, 0.2 * v, 0.003, 0.32, 0, 0.12);
		const lp = m.filter('lowpass', 700 + 3800 * v, 0.8);
		lp.frequency.setTargetAtTime(450, t + 0.01, 0.15);
		m.osc('triangle', f, t, end).connect(lp);
		const g2 = m.gain(0.35);
		m.osc('sawtooth', f * 1.002, t, end).connect(g2).connect(lp);
		lp.connect(a).connect(ch);
	},
	// Round bass.
	bass(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d * 0.92, 0.5 * v, 0.006, 0.28, 0.35, 0.06);
		const lp = m.filter('lowpass', 520 + 700 * v, 0.9);
		m.osc('sine', f, t, end).connect(lp);
		const g2 = m.gain(0.55);
		m.osc('triangle', f, t, end).connect(g2).connect(lp);
		lp.connect(a).connect(ch);
	},
	// Synth bass for the brega: a saw that snaps.
	synbass(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d * 0.8, 0.32 * v, 0.003, 0.12, 0.5, 0.03);
		const lp = m.filter('lowpass', 300, 3);
		lp.frequency.setValueAtTime(2200 * v, t);
		lp.frequency.setTargetAtTime(380, t + 0.005, 0.06);
		m.osc('sawtooth', f, t, end).connect(lp);
		const sub = m.gain(0.6);
		m.osc('sine', f, t, end).connect(sub).connect(a);
		lp.connect(a).connect(ch);
	},
	// Warm pad: detuned saws, slow attack.
	pad(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		a.gain.setValueAtTime(0, t);
		a.gain.linearRampToValueAtTime(0.068 * v, t + Math.min(0.7, d * 0.4));
		a.gain.setTargetAtTime(0, t + d, 0.45);
		const end = t + d + 3;
		a.gain.setValueAtTime(0, end);
		const lp = m.filter('lowpass', 900, 0.4);
		for (const c of [-7, 7]) m.osc('sawtooth', f * Math.pow(2, c / 1200), t, end).connect(lp);
		lp.connect(a).connect(ch);
	},
	// Kalimba: a bright tick and a pure, fading tone.
	kalimba(m, t, midi, _d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, 0.02, 0.24 * v, 0.002, 0.5, 0, 0.6);
		m.osc('sine', f, t, end).connect(a);
		const tick = m.gain();
		tick.gain.setValueAtTime(0.5 * v, t);
		tick.gain.setTargetAtTime(0, t, 0.012);
		tick.gain.setValueAtTime(0, t + 0.1);
		m.osc('sine', f * 5.4, t, t + 0.1).connect(tick).connect(a);
		a.connect(ch);
	},
	// Music box: a thin metal comb, bright and short.
	musicbox(m, t, midi, _d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, 0.01, 0.2 * v, 0.001, 0.38, 0, 0.5);
		m.osc('sine', f, t, end).connect(a);
		const h = m.gain();
		h.gain.setValueAtTime(0.35 * v, t);
		h.gain.setTargetAtTime(0, t, 0.06);
		m.osc('sine', f * 3.01, t, t + 0.5).connect(h).connect(a);
		const h2 = m.gain();
		h2.gain.setValueAtTime(0.18 * v, t);
		h2.gain.setTargetAtTime(0, t, 0.02);
		m.osc('sine', f * 6.3, t, t + 0.2).connect(h2).connect(a);
		a.connect(ch);
	},
	// Marimba: wooden attack, short tone.
	marimba(m, t, midi, _d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, 0.02, 0.3 * v, 0.002, 0.22, 0, 0.2);
		m.osc('sine', f, t, end).connect(a);
		const h = m.gain();
		h.gain.setValueAtTime(0.25 * v, t);
		h.gain.setTargetAtTime(0, t, 0.03);
		m.osc('sine', f * 4, t, t + 0.3).connect(h).connect(a);
		a.connect(ch);
	},
	// Wooden flute with breath and a late vibrato.
	flute(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d * 0.95, 0.16 * v, 0.06, 0.2, 0.8, 0.08);
		const o = m.osc('sine', f, t, end);
		const vg = m.gain(0);
		vg.gain.setValueAtTime(0, t);
		vg.gain.linearRampToValueAtTime(f * 0.007, t + Math.min(0.35, d));
		m.osc('sine', 5.3, t, end).connect(vg).connect(o.frequency);
		const hg = m.gain(0.08);
		m.osc('triangle', f * 2, t, end).connect(hg).connect(a);
		o.connect(a);
		const bp = m.filter('bandpass', f * 2.2, 1.2);
		const ng = m.gain();
		ng.gain.setValueAtTime(0.05 * v, t);
		ng.gain.setTargetAtTime(0, t + 0.03, 0.05);
		m.noiseSrc(t, t + 0.25).connect(bp).connect(ng).connect(ch);
		a.connect(ch);
	},
	// Keyboard brass, the sound of a toada stage.
	brass(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d * 0.94, 0.11 * v, 0.035, 0.25, 0.78, 0.09);
		const lp = m.filter('lowpass', 500, 1.4);
		lp.frequency.setValueAtTime(500, t);
		lp.frequency.linearRampToValueAtTime(1400 + 2200 * v, t + 0.06);
		lp.frequency.setTargetAtTime(1500, t + 0.07, 0.2);
		const vg = m.gain(0);
		vg.gain.setValueAtTime(0, t);
		vg.gain.linearRampToValueAtTime(f * 0.005, t + Math.min(0.4, d));
		m.osc('sine', 5.6, t, end).connect(vg);
		for (const c of [-6, 6]) {
			const o = m.osc('sawtooth', f * Math.pow(2, c / 1200), t, end);
			vg.connect(o.frequency);
			o.connect(lp);
		}
		lp.connect(a).connect(ch);
	},
	// Bright stacked saws with a glide in: the lead of a tecnobrega.
	saw(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d * 0.9, 0.075 * v, 0.006, 0.3, 0.75, 0.05);
		const lp = m.filter('lowpass', 4200, 0.8);
		for (const c of [-12, 0, 12]) {
			const o = m.osc('sawtooth', f * 0.985 * Math.pow(2, c / 1200), t, end);
			o.frequency.setTargetAtTime(f * Math.pow(2, c / 1200), t, 0.02);
			o.connect(lp);
		}
		const sq = m.gain(0.5);
		m.osc('p25', f * 2, t, end).connect(sq).connect(lp);
		lp.connect(a).connect(ch);
	},
	// Chip pulse lead.
	pulse(m, t, midi, d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, d * 0.9, 0.07 * v, 0.002, 0.25, 0.7, 0.02);
		const o = m.osc('p25', f, t, end);
		const vg = m.gain(0);
		vg.gain.setValueAtTime(0, t + 0.12);
		vg.gain.linearRampToValueAtTime(f * 0.008, t + 0.3);
		m.osc('sine', 6, t, end).connect(vg).connect(o.frequency);
		o.connect(a).connect(ch);
	},
	// Thin pulse for fast arpeggios.
	thin(m, t, midi, d, v, ch) {
		const a = m.gain();
		const end = env(a, t, d * 0.8, 0.04 * v, 0.001, 0.08, 0.3, 0.02);
		m.osc('p12', mtof(midi), t, end).connect(a).connect(ch);
	},
	// A coin dropping into the till.
	coin(m, t, midi, _d, v, ch) {
		const f = mtof(midi);
		for (const [k, mul] of [
			[0, 1],
			[0.07, 4 / 3]
		]) {
			const a = m.gain();
			const end = env(a, t + k, 0.05, 0.09 * v, 0.001, 0.12, 0, 0.12);
			m.osc('square', f * mul, t + k, end).connect(a).connect(ch);
		}
	},

	// ---- drums ----
	kick(m, t, _n, _d, v, ch) {
		const a = m.gain();
		const end = env(a, t, 0.01, 0.8 * v, 0.002, 0.12, 0, 0.05);
		const o = m.osc('sine', 120, t, end);
		o.frequency.setValueAtTime(120, t);
		o.frequency.exponentialRampToValueAtTime(45, t + 0.12);
		o.connect(a).connect(ch);
	},
	// The marcação of a boi-bumbá: a big, deep drum.
	marcacao(m, t, _n, _d, v, ch) {
		const a = m.gain();
		const end = env(a, t, 0.01, 0.95 * v, 0.003, 0.26, 0, 0.1);
		const o = m.osc('sine', 92, t, end);
		o.frequency.setValueAtTime(92, t);
		o.frequency.exponentialRampToValueAtTime(50, t + 0.28);
		o.connect(a).connect(ch);
		const lp = m.filter('lowpass', 320, 0.6);
		const g = m.gain();
		g.gain.setValueAtTime(0.5 * v, t);
		g.gain.setTargetAtTime(0, t, 0.03);
		m.noiseSrc(t, t + 0.2).connect(lp).connect(g).connect(ch);
	},
	snare(m, t, _n, _d, v, ch) {
		const hp = m.filter('highpass', 1400, 0.6);
		const g = m.gain();
		env(g, t, 0.005, 0.32 * v, 0.001, 0.06, 0, 0.04);
		m.noiseSrc(t, t + 0.4).connect(hp).connect(g).connect(ch);
		const a = m.gain();
		const end = env(a, t, 0.005, 0.25 * v, 0.001, 0.05, 0, 0.03);
		m.osc('triangle', 190, t, end).connect(a).connect(ch);
	},
	clap(m, t, _n, _d, v, ch) {
		const bp = m.filter('bandpass', 1300, 1.2);
		const g = m.gain();
		g.gain.setValueAtTime(0, t);
		for (const k of [0, 0.011, 0.022]) {
			g.gain.setValueAtTime(0.42 * v, t + k);
			g.gain.setTargetAtTime(0.05 * v, t + k + 0.001, 0.004);
		}
		g.gain.setValueAtTime(0.38 * v, t + 0.033);
		g.gain.setTargetAtTime(0, t + 0.034, 0.05);
		m.noiseSrc(t, t + 0.4).connect(bp).connect(g).connect(ch);
	},
	rim(m, t, _n, _d, v, ch) {
		const a = m.gain();
		const end = env(a, t, 0.002, 0.2 * v, 0.001, 0.012, 0, 0.01);
		m.osc('sine', 1650, t, end).connect(a).connect(ch);
		const bp = m.filter('bandpass', 2300, 4);
		const g = m.gain();
		env(g, t, 0.002, 0.45 * v, 0.001, 0.015, 0, 0.01);
		m.noiseSrc(t, t + 0.08).connect(bp).connect(g).connect(ch);
	},
	// Palminhas: the wooden clappers that drive a toada.
	palminha(m, t, _n, _d, v, ch) {
		const bp = m.filter('bandpass', rand(1650, 1900), 2.2);
		const g = m.gain();
		g.gain.setValueAtTime(0, t);
		g.gain.linearRampToValueAtTime(0.4 * v, t + 0.002);
		g.gain.setTargetAtTime(0.1 * v, t + 0.004, 0.004);
		g.gain.linearRampToValueAtTime(0.35 * v, t + 0.011);
		g.gain.setTargetAtTime(0, t + 0.013, 0.018);
		m.noiseSrc(t, t + 0.12).connect(bp).connect(g).connect(ch);
	},
	shaker(m, t, _n, _d, v, ch) {
		const bp = m.filter('bandpass', 6200, 0.9);
		const g = m.gain();
		g.gain.setValueAtTime(0, t);
		g.gain.linearRampToValueAtTime(0.16 * v, t + 0.012);
		g.gain.setTargetAtTime(0, t + 0.014, 0.028);
		m.noiseSrc(t, t + 0.15).connect(bp).connect(g).connect(ch);
	},
	hat(m, t, _n, d, v, ch) {
		const hp = m.filter('highpass', 7500, 0.5);
		const g = m.gain();
		env(g, t, 0.002, 0.14 * v, 0.001, d > 0.2 ? 0.09 : 0.022, 0, 0.02);
		m.noiseSrc(t, t + 0.4).connect(hp).connect(g).connect(ch);
	},
	// A brush swish on the snare.
	brush(m, t, _n, _d, v, ch) {
		const bp = m.filter('bandpass', 3200, 0.5);
		const g = m.gain();
		g.gain.setValueAtTime(0, t);
		g.gain.linearRampToValueAtTime(0.1 * v, t + 0.04);
		g.gain.setTargetAtTime(0, t + 0.05, 0.08);
		m.noiseSrc(t, t + 0.5).connect(bp).connect(g).connect(ch);
	},
	// A drop falling into the igarapé.
	drop(m, t, midi, _d, v, ch) {
		const f = mtof(midi);
		const a = m.gain();
		const end = env(a, t, 0.01, 0.2 * v, 0.002, 0.07, 0, 0.04);
		const o = m.osc('sine', f, t, end);
		o.frequency.setValueAtTime(f, t);
		o.frequency.exponentialRampToValueAtTime(f * 2.3, t + 0.07);
		o.connect(a).connect(ch);
	},
	// A small bird far away.
	bird(m, t, _n, _d, v, ch) {
		const base = rand(2300, 3100);
		const chirps = 2 + Math.floor(Math.random() * 4);
		for (let k = 0; k < chirps; k++) {
			const s = t + k * rand(0.08, 0.12);
			const a = m.gain();
			const end = env(a, s, 0.04, 0.035 * v, 0.004, 0.02, 0, 0.01);
			const o = m.osc('sine', base, s, end);
			o.frequency.setValueAtTime(base, s);
			o.frequency.linearRampToValueAtTime(base * rand(1.25, 1.5), s + 0.045);
			o.connect(a).connect(ch);
		}
	}
} satisfies Record<string, Inst>;

export type InstName = keyof typeof INST;
