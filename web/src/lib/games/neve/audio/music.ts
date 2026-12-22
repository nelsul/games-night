// Plays tracks.ts with the instruments of voices.ts. Notes are scheduled a third of a second
// ahead. Changing track crosses one into the other, and a track that comes back (the road's,
// after a fight) goes on from where it stopped. Whether music is wanted at all is the
// player's own setting.
import { ac, freq, musicOut, roomIn, running } from './core';
import { read, tracks, type Note, type Track } from './tracks';
import { drum, play, seat, type Out } from './voices';

const KEY = 'neve:music';
const CROSS = 1.5;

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

/** How a track is played: after the First Snow, slower and with a bell on the melody. */
export interface Manner {
	snow?: boolean;
	/** How many of the parts that join in are in (Part.from). */
	build?: number;
}

const between = (lo: number, hi: number) => lo + Math.random() * (hi - lo);

/** A track with its players in their seats, ready to sound any step of it. */
export class Score {
	private readonly bars: Note[][][];
	private readonly seats: Out[];
	/** The lowest and the highest note of each part: a line grows as it climbs. */
	private readonly range: [number, number][];
	private readonly bells: Out;
	/** Bars in one time through. */
	readonly length: number;

	constructor(
		private a: BaseAudioContext,
		readonly track: Track,
		dry: AudioNode,
		wet: AudioNode
	) {
		this.bars = track.parts.map((p) => p.bars.map((l) => read(l, track.steps)));
		this.length = Math.max(...track.parts.map((p) => p.bars.length));
		this.seats = track.parts.map((p) => seat(a, p.voice, dry, wet));
		this.bells = seat(a, 'sino', dry, wet);
		this.range = this.bars.map((bars, i) => {
			if (track.parts[i].voice === 'tambor') return [1, 1];
			const f = bars.flat().map((n) => Math.log2(freq(n.note)));
			return [Math.min(...f), Math.max(...f)];
		});
	}

	/** Seconds in a step. */
	pace(manner: Manner) {
		return 60 / (this.track.bpm * (manner.snow ? 0.92 : 1)) / this.track.beat;
	}

	/** How hard a note is played: the beat, the phrase and the line decide, and a hand is never exact. */
	private touch(i: number, bar: number, n: Note): number {
		const { voice } = this.track.parts[i];
		const phrase = [0.95, 1, 1.05, 0.95][bar % 4];
		if (voice === 'tambor') return (n.step === 0 ? 1 : between(0.62, 0.86)) * phrase;
		if (voice === 'harpa' || voice === 'alaude') return (n.step === 0 ? 1 : between(0.7, 0.86)) * phrase;
		if (voice === 'cordas') return phrase;
		const [lo, hi] = this.range[i];
		const climb = hi > lo ? (Math.log2(freq(n.note)) - lo) / (hi - lo) : 0.5;
		return (0.84 + 0.18 * climb + (n.step === 0 ? 0.06 : 0)) * (n.len === 1 ? 0.9 : 1) * phrase * between(0.96, 1.02);
	}

	step(step: number, t: number, dur: number, manner: Manner) {
		const { steps, parts, passes } = this.track;
		const bar = Math.floor(step / steps);
		const pos = step % steps;
		const pass = Math.floor(bar / this.length) % (passes ?? 1);
		parts.forEach((p, i) => {
			if ((p.from ?? 0) > (manner.build ?? 9) || (p.on && !p.on.includes(pass))) return;
			for (const n of this.bars[i][(bar % this.length) % this.bars[i].length]) {
				if (n.step !== pos) continue;
				const vol = p.vol * this.touch(i, bar, n);
				if (p.voice === 'tambor') {
					drum(this.a, this.seats[i], n.note, t + between(0, 0.005), vol);
					continue;
				}
				const f = freq(n.note);
				// A hair of looseness, so it breathes.
				const at = t + between(0, 0.012);
				play(this.a, this.seats[i], p.voice, f, at, n.len * dur, vol);
				if (p.lead && manner.snow && n.len > 1) play(this.a, this.bells, 'sino', f, at, n.len * dur, 0.022);
			}
		});
	}
}

class Player {
	private gain: GainNode;
	private wet: GainNode;
	private score: Score;
	private timer: ReturnType<typeof setInterval>;
	private next: number;
	private readonly dur: number;
	manner: Manner;

	constructor(
		private a: AudioContext,
		private track: Track,
		public step: number,
		manner: Manner
	) {
		this.manner = manner;
		const t = a.currentTime;
		this.gain = a.createGain();
		this.gain.gain.setValueAtTime(0.0001, t);
		this.gain.gain.linearRampToValueAtTime(track.level, t + (track.once ? 0.05 : CROSS));
		this.gain.connect(musicOut());
		this.wet = a.createGain();
		this.wet.gain.setValueAtTime(0.0001, t);
		this.wet.gain.linearRampToValueAtTime(track.level, t + (track.once ? 0.05 : CROSS));
		this.wet.connect(roomIn());
		this.score = new Score(a, track, this.gain, this.wet);
		this.dur = this.score.pace(manner);
		this.next = t + 0.1;
		this.timer = setInterval(() => this.tick(), 60);
		this.tick();
	}

	private tick() {
		const a = this.a;
		// After a pause (a hidden page), pick the beat up from now instead of rushing to catch up.
		if (this.next < a.currentTime) this.next = a.currentTime + 0.05;
		while (this.next < a.currentTime + 0.33) {
			if (this.track.once && this.step >= this.score.length * this.track.steps) {
				clearInterval(this.timer);
				return;
			}
			this.score.step(this.step, this.next, this.dur, this.manner);
			this.step++;
			this.next += this.dur;
		}
	}

	stop(fade: number) {
		clearInterval(this.timer);
		const t = this.a.currentTime;
		for (const g of [this.gain, this.wet]) {
			g.gain.cancelScheduledValues(t);
			g.gain.setValueAtTime(Math.max(g.gain.value, 0.0001), t);
			g.gain.linearRampToValueAtTime(0.0001, t + fade);
		}
		setTimeout(() => {
			this.gain.disconnect();
			this.wet.disconnect();
		}, (fade + 0.8) * 1000);
	}
}

/** The match screen's music: say which track should be playing, and it sees to the rest. */
export class Music {
	private player: Player | null = null;
	private playing = '';
	private want = '';
	private manner: Manner = {};
	private left = new Map<string, number>();

	/** Plays a track of tracks.ts; '' for silence. */
	play(id: string, manner: Manner = {}) {
		this.want = id;
		this.manner = manner;
		if (this.player) this.player.manner = { ...this.player.manner, build: manner.build };
		this.sync();
	}

	/** Starts what is wanted once sound can play (call after a tap unlocked it). */
	sync() {
		const key = this.want ? `${this.want}${this.manner.snow ? ':neve' : ''}` : '';
		if (key === this.playing) return;
		if (key && !running()) return;
		const a = ac();
		if (this.player) {
			this.left.set(this.playing.split(':')[0], this.player.step);
			this.player.stop(key ? CROSS : 0.5);
		}
		this.player = null;
		this.playing = key;
		const track = tracks[this.want];
		if (key && a && track) this.player = new Player(a, track, track.once ? 0 : (this.left.get(this.want) ?? 0), this.manner);
	}

	destroy() {
		this.player?.stop(0.4);
		this.player = null;
		this.playing = this.want = '';
	}
}
