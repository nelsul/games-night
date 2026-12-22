// Plays tracks.ts with the instruments of voices.ts. Notes are scheduled a third of a second
// ahead. Changing track crosses one into the other, and a track that comes back (the road's,
// after a fight) goes on from where it stopped. Whether music is wanted at all is the
// player's own setting.
import { ac, freq, musicOut, roomIn, running } from './core';
import { read, tracks, type Note, type Track } from './tracks';
import { drum, play, type Out } from './voices';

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

class Player {
	private gain: GainNode;
	private wet: GainNode;
	private out: Out;
	private timer: ReturnType<typeof setInterval>;
	private next: number;
	private readonly dur: number;
	private readonly bars: Note[][][];
	private readonly length: number;
	manner: Manner;

	constructor(
		private a: AudioContext,
		private track: Track,
		public step: number,
		manner: Manner
	) {
		this.manner = manner;
		this.dur = 60 / (track.bpm * (manner.snow ? 0.92 : 1)) / track.beat;
		this.bars = track.parts.map((p) => p.bars.map((l) => read(l, track.steps)));
		this.length = Math.max(...track.parts.map((p) => p.bars.length));
		const t = a.currentTime;
		this.gain = a.createGain();
		this.gain.gain.setValueAtTime(0.0001, t);
		this.gain.gain.linearRampToValueAtTime(track.level, t + (track.once ? 0.05 : CROSS));
		this.gain.connect(musicOut());
		this.wet = a.createGain();
		this.wet.gain.setValueAtTime(0.0001, t);
		this.wet.gain.linearRampToValueAtTime(track.level, t + (track.once ? 0.05 : CROSS));
		this.wet.connect(roomIn());
		this.out = { dry: this.gain, wet: this.wet };
		this.next = t + 0.1;
		this.timer = setInterval(() => this.tick(), 60);
		this.tick();
	}

	private tick() {
		const a = this.a;
		// After a pause (a hidden page), pick the beat up from now instead of rushing to catch up.
		if (this.next < a.currentTime) this.next = a.currentTime + 0.05;
		while (this.next < a.currentTime + 0.33) {
			if (this.track.once && this.step >= this.length * this.track.steps) {
				clearInterval(this.timer);
				return;
			}
			this.schedule(this.step, this.next);
			this.step++;
			this.next += this.dur;
		}
	}

	private schedule(step: number, t: number) {
		const { steps, parts } = this.track;
		const bar = Math.floor(step / steps);
		const pos = step % steps;
		parts.forEach((p, i) => {
			if ((p.from ?? 0) > (this.manner.build ?? 9)) return;
			for (const n of this.bars[i][bar % this.bars[i].length]) {
				if (n.step !== pos) continue;
				if (p.voice === 'tambor') {
					drum(this.a, this.out, n.note, t, p.vol);
					continue;
				}
				const f = freq(n.note);
				// A hair of looseness, so it breathes.
				const at = t + Math.random() * 0.008;
				play(this.a, this.out, p.voice, f, at, n.len * this.dur, p.vol);
				if (p.lead && this.manner.snow && n.len > 1) play(this.a, this.out, 'sino', f, at, n.len * this.dur, 0.025);
			}
		});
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
		const a = ac();
		if (key && (!a || !running())) return;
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
