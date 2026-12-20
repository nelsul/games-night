// Plays the tracks of tracks.ts with four chip voices: a pulse-wave melody with a little
// echo, a thinner pulse for the arpeggio, a triangle bass and drums made of noise. Notes
// are scheduled a quarter of a second ahead, one track at a time; changing track fades
// the old one out. Whether music is wanted at all is the player's own setting.
import { ac, musicOut, noise, running } from './core';
import { TRACKS, bar, type NoteOn, type Track } from './tracks';

const KEY = 'poco:music';

/** The player's choice, kept between visits. On unless they turned it off. */
export function musicWanted(): boolean {
	try {
		return localStorage.getItem(KEY) !== 'off';
	} catch {
		return true;
	}
}

export function saveMusicWanted(on: boolean) {
	try {
		localStorage.setItem(KEY, on ? 'on' : 'off');
	} catch {
		/* not saved; fine */
	}
}

const mtof = (m: number) => 440 * Math.pow(2, (m - 69) / 12);

const waves = new Map<number, PeriodicWave>();
/** A pulse wave of the given duty: thinner and more nasal the narrower it is. */
function pulse(a: AudioContext, duty: number): PeriodicWave {
	let w = waves.get(duty);
	if (!w) {
		const n = 32;
		const real = new Float32Array(n);
		const imag = new Float32Array(n);
		for (let i = 1; i < n; i++) real[i] = (2 / (i * Math.PI)) * Math.sin(i * Math.PI * duty);
		w = a.createPeriodicWave(real, imag);
		waves.set(duty, w);
	}
	return w;
}

class Player {
	private out: GainNode;
	private echo: DelayNode;
	private timer: ReturnType<typeof setInterval>;
	private step = 0;
	private next: number;
	private readonly stepDur: number;
	private readonly lead: NoteOn[][];
	private readonly arp: NoteOn[][];
	private readonly bass: NoteOn[][];
	private readonly drums: string[][];
	private readonly soft: boolean;

	constructor(
		private a: AudioContext,
		private track: Track,
		private transpose: number
	) {
		this.stepDur = 60 / track.bpm / 2;
		this.lead = track.lead.map((l) => bar(l, track.steps));
		this.arp = track.arp.map((l) => bar(l, track.steps));
		this.bass = track.bass.map((l) => bar(l, track.steps));
		this.drums = track.drums.map((l) => l.trim().split(/\s+/));
		// The resting tune is played softer: a flute and a plucked lute instead of square waves.
		this.soft = track.id === 'camp';

		this.out = a.createGain();
		this.out.gain.setValueAtTime(0.0001, a.currentTime);
		this.out.gain.exponentialRampToValueAtTime(track.level, a.currentTime + 0.6);
		this.out.connect(musicOut());
		// The melody's echo: a dotted eighth behind, fading.
		this.echo = a.createDelay(1);
		this.echo.delayTime.value = this.stepDur * 1.5;
		const back = a.createGain();
		back.gain.value = 0.3;
		const wet = a.createGain();
		wet.gain.value = 0.22;
		this.echo.connect(back).connect(this.echo);
		this.echo.connect(wet).connect(this.out);

		this.next = a.currentTime + 0.08;
		this.timer = setInterval(() => this.tick(), 50);
		this.tick();
	}

	private tick() {
		const a = this.a;
		// After a pause (a hidden page), pick the beat up from now instead of rushing to catch up.
		if (this.next < a.currentTime) this.next = a.currentTime + 0.05;
		while (this.next < a.currentTime + 0.25) {
			this.schedule(this.step, this.next);
			this.step++;
			this.next += this.stepDur;
		}
	}

	private schedule(step: number, t: number) {
		const { steps } = this.track;
		const b = Math.floor(step / steps) % this.lead.length;
		const pos = step % steps;
		const d = this.stepDur;
		for (const n of this.lead[b]) if (n.step === pos) this.voice('lead', t, n.midi, n.len * d);
		for (const n of this.arp[b]) if (n.step === pos) this.voice('arp', t, n.midi, n.len * d);
		for (const n of this.bass[b]) if (n.step === pos) this.voice('bass', t, n.midi, n.len * d);
		const hit = this.drums[b][pos];
		if (hit !== '-') this.drum(hit, t);
	}

	private voice(kind: 'lead' | 'arp' | 'bass', t: number, note: number, dur: number) {
		const a = this.a;
		const osc = a.createOscillator();
		const g = a.createGain();
		osc.frequency.value = mtof(note + this.transpose);
		let vol: number;
		let hold = dur;
		if (kind === 'lead') {
			if (this.soft) osc.type = 'triangle';
			else osc.setPeriodicWave(pulse(a, 0.25));
			vol = this.soft ? 0.2 : 0.1;
			hold = dur * 0.94;
		} else if (kind === 'arp') {
			osc.setPeriodicWave(pulse(a, this.soft ? 0.25 : 0.125));
			vol = this.soft ? 0.07 : 0.045;
			hold = this.soft ? dur * 1.6 : dur * 0.62;
		} else {
			osc.type = 'triangle';
			vol = 0.22;
			hold = dur * 0.9;
		}
		g.gain.setValueAtTime(0.0001, t);
		g.gain.exponentialRampToValueAtTime(vol, t + 0.008);
		if (kind === 'arp' && this.soft) {
			// A plucked string: all attack, then it rings out.
			g.gain.exponentialRampToValueAtTime(0.0001, t + hold);
		} else {
			g.gain.exponentialRampToValueAtTime(vol * 0.7, t + Math.min(0.08, hold * 0.5));
			g.gain.setValueAtTime(vol * 0.7, t + Math.max(hold - 0.03, 0.01));
			g.gain.exponentialRampToValueAtTime(0.0001, t + hold);
		}
		osc.connect(g).connect(this.out);
		if (kind === 'lead') g.connect(this.echo);
		osc.start(t);
		osc.stop(t + hold + 0.05);
	}

	private drum(hit: string, t: number) {
		const a = this.a;
		const quiet = this.soft ? 0.5 : 1;
		if (hit === 'k') {
			const osc = a.createOscillator();
			const g = a.createGain();
			osc.frequency.setValueAtTime(150, t);
			osc.frequency.exponentialRampToValueAtTime(45, t + 0.12);
			g.gain.setValueAtTime(0.34, t);
			g.gain.exponentialRampToValueAtTime(0.0001, t + 0.14);
			osc.connect(g).connect(this.out);
			osc.start(t);
			osc.stop(t + 0.16);
			return;
		}
		const src = a.createBufferSource();
		src.buffer = noise(a);
		const f = a.createBiquadFilter();
		const g = a.createGain();
		const snare = hit === 's';
		f.type = snare ? 'bandpass' : 'highpass';
		f.frequency.value = snare ? 1900 : 7500;
		f.Q.value = 0.8;
		const dur = snare ? 0.11 : 0.035;
		g.gain.setValueAtTime((snare ? 0.17 : 0.05) * quiet, t);
		g.gain.exponentialRampToValueAtTime(0.0001, t + dur);
		src.connect(f).connect(g).connect(this.out);
		src.start(t, Math.random());
		src.stop(t + dur + 0.02);
		if (snare) {
			const osc = a.createOscillator();
			const og = a.createGain();
			osc.type = 'triangle';
			osc.frequency.setValueAtTime(190, t);
			osc.frequency.exponentialRampToValueAtTime(120, t + 0.06);
			og.gain.setValueAtTime(0.1, t);
			og.gain.exponentialRampToValueAtTime(0.0001, t + 0.07);
			osc.connect(og).connect(this.out);
			osc.start(t);
			osc.stop(t + 0.09);
		}
	}

	stop(fade: number) {
		clearInterval(this.timer);
		const a = this.a;
		this.out.gain.cancelScheduledValues(a.currentTime);
		this.out.gain.setValueAtTime(Math.max(this.out.gain.value, 0.0001), a.currentTime);
		this.out.gain.exponentialRampToValueAtTime(0.0001, a.currentTime + fade);
		setTimeout(() => this.out.disconnect(), (fade + 0.6) * 1000);
	}
}

/** The match screen's music: say which track should be playing, and it sees to the rest. */
export class Music {
	private player: Player | null = null;
	private playing = '';
	private want = '';
	private wantShift = 0;

	/** Plays a track of tracks.ts, moved up or down by semitones; '' for silence. */
	play(id: string, transpose = 0) {
		this.want = id;
		this.wantShift = transpose;
		this.sync();
	}

	/** Starts what is wanted once sound can play (call after a tap unlocked it). */
	sync() {
		const key = this.want ? `${this.want}:${this.wantShift}` : '';
		if (key === this.playing) return;
		const a = ac();
		if (key && (!a || !running())) return;
		this.player?.stop(0.5);
		this.player = null;
		this.playing = key;
		const track = TRACKS[this.want];
		if (key && a && track) this.player = new Player(a, track, this.wantShift);
	}

	destroy() {
		this.player?.stop(0.3);
		this.player = null;
		this.playing = '';
		this.want = '';
	}
}
