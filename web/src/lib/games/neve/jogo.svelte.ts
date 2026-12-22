// What the match screen shows and how it gets there. The server's view says how things are;
// its events say what happened since the last one, and this plays them in order (a roll
// settles slot by slot, a creature strikes, a day turns) before showing the new state.
// Nothing here decides a rule. Reloading in the middle just shows the latest view.
import { getContext, setContext, tick } from 'svelte';
import { api, ApiError, type Room } from '$lib/api';
import { haptic, reducedMotion } from '$lib/feel.svelte';
import { sfx } from './audio/sfx';
import { heroName, inName, item, seasonName, statusDef } from './dados';
import type { Action, GameEvent, Hero, Slot, View } from './types';

export type Tone = 'bom' | 'mau' | 'neutro' | 'brasa';

/** A roll on screen while its slots settle. */
export interface RollShow {
	hero: string;
	label: string;
	chance: number;
	slots: Slot[];
	/** How many have settled. */
	shown: number;
	perfect: boolean;
	/** The slots a Brasa has just lit. */
	relit: boolean;
}

export interface FoeAct {
	foe: number;
	text: string;
	slots: Slot[];
	shown: number;
}

export interface Banner {
	id: number;
	title: string;
	text: string;
	tone: Tone;
	glyph: string;
}

export type Sheet =
	| { kind: 'alforje' | 'diario' | 'calendario' | 'menu' | 'regras' | 'encerrar' }
	| { kind: 'ficha'; hero: string }
	| { kind: 'inimigo'; foe: number }
	| { kind: 'vila'; hero: string }
	| { kind: 'item'; item: string }
	| { kind: 'usar'; bySkill: boolean };

export const heroKey = (id: string) => `h:${id}`;
export const foeKey = (id: number) => `f:${id}`;

const SLOT = 340;
/** More than this since the last look (a phone that was locked): it goes straight to now. */
const LONG = 45;
/** So is this many actions at once: a phone sees them one by one while it is awake. */
const MANY = 4;
/** Sheets with something to read, which somebody else's news doesn't close. */
const READING = ['alforje', 'diario', 'calendario', 'menu', 'regras'];

export class Jogo {
	room = $state.raw<Room>()!;
	me = $state('');
	host = $state(false);
	/** What is on screen: the server's view, or a step on the way to it. */
	v = $state<View>()!;

	busy = $state(false);
	playing = $state(false);
	/** Whether what is playing holds this person's hands: their own heroes, or a fight. */
	private holding = $state(false);
	error = $state('');

	sheet = $state<Sheet | null>(null);
	/** The hero this person is moving on the road. */
	sel = $state('');
	/** Heroes of others the host plays for, because their phone is off. */
	stand = $state<string[]>([]);

	roll = $state<RollShow | null>(null);
	act_ = $state<FoeAct | null>(null);
	banner = $state<Banner | null>(null);
	fx = $state<Record<string, string>>({});
	floats = $state<{ id: number; key: string; text: string; tone: Tone }[]>([]);
	toasts = $state<{ id: number; text: string; tone: Tone }[]>([]);
	/** For screen readers: the last thing that happened. */
	said = $state('');

	/** The creatures that were up when what is playing began: they stay on stage until it ends. */
	stage = $state<number[]>([]);

	private match = '';
	private rev = 0;
	private last = 0;
	private queue: View | null = null;
	private run = 0;
	private fast = false;
	private ids = 0;
	private wakes: (() => void)[] = [];
	private onroom: (r: Room) => void;
	private lastPerfect = false;
	private lastMagic = false;

	constructor(view: View, room: Room, onroom: (r: Room) => void) {
		this.v = view;
		this.room = room;
		this.last = view.seq;
		this.match = view.match;
		this.rev = view.rev;
		this.onroom = onroom;
	}

	// ---- Who and what ----

	/** What is playing is for this person to watch before doing anything else. */
	held = $derived.by(() => this.playing && this.holding);
	locked = $derived.by(() => this.busy || this.held);

	hero(id?: string): Hero | undefined {
		return this.v.heroes.find((h) => h.id === id);
	}
	/** This person decides for that hero. */
	can(id?: string): boolean {
		return !!id && (this.v.mine.includes(id) || (this.host && this.stand.includes(id)));
	}
	controlled = $derived.by(() => this.v.heroes.filter((h) => this.can(h.id)));
	/** The hero selected on the road, or the first of this person's. */
	current = $derived.by(() => this.controlled.find((h) => h.id === this.sel) ?? this.controlled.find((h) => !h.done) ?? this.controlled[0]);

	person(userId: string): string {
		if (userId === this.me) return 'Você';
		return this.room.players.find((p) => p.id === userId)?.name ?? 'Alguém';
	}
	away(userId: string): boolean {
		return userId !== this.me && this.room.players.find((p) => p.id === userId)?.online === false;
	}
	/** The person everyone waits for, and whether their phone is off. */
	waited(userId: string): string {
		return this.person(userId) + (this.away(userId) ? ' (sem conexão)' : '');
	}
	/** The host plays for someone else, with all their heroes, until they are back or the host
	 *  gives it back. */
	standIn(id: string) {
		this.stand = [...new Set([...this.stand, ...this.kin(id)])];
	}
	/** All the heroes of the person one belongs to. */
	kin(id: string): string[] {
		const owner = this.hero(id)?.owner;
		return this.v.heroes.filter((h) => h.owner === owner).map((h) => h.id);
	}
	giveBack(...ids: string[]) {
		if (this.stand.some((s) => ids.includes(s))) this.stand = this.stand.filter((s) => !ids.includes(s));
	}
	foeName(id?: number): string {
		return this.v.fight?.foes.find((f) => f.id === id)?.name ?? 'O inimigo';
	}

	// ---- Doing things ----

	act = async (action: Action): Promise<boolean> => {
		if (this.locked) return false;
		this.error = '';
		this.busy = true;
		try {
			// In a fight an action is for the turn on screen: somebody else may have just played it.
			const now = this.v.phase === 'combate' ? { ...action, rev: this.v.rev } : action;
			this.onroom(await api.post<Room>(`/rooms/${this.room.code}/action`, now));
			// Somebody else's walk may still be playing: what this person did comes first.
			await tick();
			if (this.queue) this.skip();
			return true;
		} catch (err) {
			// The bell was already rung by the other one who could: the journey is over, and won.
			if (action.type !== 'ring' || !(err instanceof ApiError) || err.status !== 409) this.fail(err);
			return false;
		} finally {
			this.busy = false;
		}
	};

	fail(err: unknown) {
		const text = err instanceof ApiError ? err.message : 'Algo deu errado. Tente de novo.';
		this.toast(text, 'mau');
		haptic('warning');
	}

	open(s: Sheet | null) {
		this.sheet = s;
		if (s) sfx.tap();
	}
	close = () => (this.sheet = null);

	toast(text: string, tone: Tone = 'neutro', stay = 3200) {
		const id = ++this.ids;
		this.toasts = [...this.toasts.slice(-2), { id, text, tone }];
		this.said = text;
		setTimeout(() => (this.toasts = this.toasts.filter((t) => t.id !== id)), stay);
	}

	// ---- Playing what happened ----

	/** A tap anywhere: whatever is playing goes straight to the end. */
	skip = () => {
		if (!this.playing) return;
		this.fast = true;
		const w = this.wakes;
		this.wakes = [];
		for (const f of w) f();
	};

	/** Waits, unless it was skipped. Words to read keep their time with reduced motion too. */
	private pause(n: number, read = false): Promise<void> {
		if (this.fast) return Promise.resolve();
		const run = this.run;
		return new Promise((done) => {
			// What was stopped never goes on.
			const go = () => run === this.run && done();
			const t = setTimeout(go, reducedMotion && !read ? Math.min(n, 260) : n);
			this.wakes.push(() => {
				clearTimeout(t);
				go();
			});
		});
	}

	receive(next: View) {
		if (next.match !== this.match) {
			// A new journey in the same room.
			this.stop();
			this.match = next.match;
			this.rev = next.rev;
			this.last = next.seq;
			this.show(next);
			this.reset();
			return;
		}
		// The answer to an action may come after newer news: what is already here wins.
		if (next.rev <= Math.max(this.rev, this.queue?.rev ?? 0)) return;
		if (this.playing) {
			this.queue = next;
			return;
		}
		const missed = next.rev - this.rev;
		this.rev = next.rev;
		if (next.seq <= this.last) {
			// Nothing to play: a hero equipped, say.
			this.show(next);
			return;
		}
		const fresh = next.events.filter((e) => e.seq > this.last);
		const gap = !fresh.length || fresh[0].seq > this.last + 1 || fresh.length > LONG || (missed >= MANY && fresh.length > 12);
		if (gap || document.hidden) {
			this.last = next.seq;
			this.show(next);
			return;
		}
		this.play(next, fresh);
	}

	private reset() {
		this.sheet = null;
		this.sel = '';
		this.stand = [];
		this.toasts = [];
	}

	/** The match went on to something else. What someone is reading stays open while it isn't
	 *  about their own heroes. */
	private turnTo(next: View) {
		const there = next.fight?.heroes ?? next.meeting?.with ?? [];
		const apart = next.phase !== 'fim' && next.phase !== 'preparo' && !!this.controlled.length && !this.controlled.some((h) => there.includes(h.id) || h.id === next.meeting?.hero);
		if (!apart || !READING.includes(this.sheet?.kind ?? '')) this.sheet = null;
	}

	private show(next: View) {
		if (this.v.phase !== next.phase) this.turnTo(next);
		if (next.phase === 'fim' && this.v.phase !== 'fim') this.toasts = [];
		const turn = next.fight?.acting;
		if (turn && turn !== this.v.fight?.acting && next.fight?.acts) this.said = `Vez de ${heroName(turn)}${this.can(turn) ? ': escolha o que fazer.' : '.'}`;
		this.v = next;
		this.stage = [];
		this.roll = null;
		this.act_ = null;
		this.fx = {};
	}

	stop() {
		this.run++;
		this.playing = false;
		this.wakes = [];
		this.queue = null;
		this.banner = null;
	}

	private async play(next: View, events: GameEvent[]) {
		const run = ++this.run;
		this.playing = true;
		this.fast = false;
		this.stage = this.v.fight?.foes.filter((f) => f.hp > 0 && !f.fled).map((f) => f.id) ?? [];
		const big = ['day', 'fight', 'omen', 'first_snow', 'over'];
		this.holding = this.v.phase !== 'estrada' || next.phase !== 'estrada' || events.some((e) => this.can(e.hero) || big.includes(e.type));
		for (const e of events) {
			await this.one(e, next);
			if (run !== this.run) return;
			this.last = e.seq;
		}
		this.wakes = [];
		this.last = next.seq;
		this.show(next);
		this.playing = false;
		const q = this.queue;
		this.queue = null;
		if (q) this.receive(q);
	}

	private flash(key: string, what: string, n = 420) {
		this.fx[key] = what;
		setTimeout(() => {
			if (this.fx[key] === what) delete this.fx[key];
		}, n);
	}
	private float(key: string, text: string, tone: Tone) {
		const id = ++this.ids;
		this.floats = [...this.floats, { id, key, text, tone }];
		setTimeout(() => (this.floats = this.floats.filter((f) => f.id !== id)), 1200);
	}
	private async sign(title: string, text: string, tone: Tone, glyph: string, n: number) {
		this.banner = { id: ++this.ids, title, text, tone, glyph };
		this.said = `${title}. ${text}`;
		await this.pause(n, true);
		this.banner = null;
	}

	private async one(e: GameEvent, next: View): Promise<void> {
		const v = this.v;
		const h = this.hero(e.hero);
		const foe = v.fight?.foes.find((f) => f.id === e.foe);
		const name = heroName(e.hero);
		const road = v.phase === 'estrada';
		const mine = this.can(e.hero);
		if (e.type !== 'roll' && e.type !== 'reignite' && e.type !== 'spark' && e.type !== 'brasa') this.roll = null;
		switch (e.type) {
			case 'pick':
				sfx.item();
				this.said = `${name} entrou na comitiva.`;
				return;

			// ---- Rolls ----
			case 'roll': {
				const slots = e.slots ?? [];
				this.lastPerfect = !!e.perfect;
				this.lastMagic = !!h && [2, 3].includes(item(h.weapon).uses ?? 0);
				if (road && !mine) {
					this.toast(`${name} · ${e.text}: ${slots.filter((s) => s.ok).length} de ${slots.length}`);
					return;
				}
				this.roll = { hero: e.hero ?? '', label: e.text ?? '', chance: e.amount ?? 0, slots, shown: 0, perfect: !!e.perfect, relit: false };
				await this.pause(260);
				let hits = 0;
				for (let i = 0; i < slots.length; i++) {
					if (this.roll) this.roll.shown = i + 1;
					if (slots[i].ok) {
						sfx.slot(hits++);
						haptic('tap');
					} else sfx.miss();
					await this.pause(SLOT);
				}
				if (e.perfect) {
					sfx.perfect();
					haptic('success');
				} else if (!hits) sfx.nothing();
				this.said = `${name}, ${e.text}: ${hits} de ${slots.length}${e.perfect ? ', Perfeito' : ''}.`;
				await this.pause(e.perfect ? 620 : 380);
				return;
			}
			case 'reignite': {
				if (h) h.brasa = e.hp;
				const slots = e.slots ?? [];
				if (road && !mine) return;
				this.lastPerfect = slots.every((s) => s.ok);
				this.roll = { hero: e.hero ?? '', label: this.roll?.label ?? h?.roll?.label ?? '', chance: this.roll?.chance ?? h?.roll?.chance ?? 0, slots, shown: slots.length, perfect: this.lastPerfect, relit: true };
				if (h) h.roll = undefined;
				sfx.reignite();
				haptic('select');
				await this.pause(620);
				if (this.lastPerfect) {
					sfx.perfect();
					await this.pause(380);
				}
				return;
			}
			case 'spark':
				if (h) h.sparks = e.amount ?? h.sparks;
				if (road && !mine) return;
				sfx.spark();
				this.float(heroKey(e.hero ?? ''), 'Faísca', 'brasa');
				await this.pause(160);
				return;
			case 'brasa':
				if (h) h.brasa = e.hp;
				if ((e.amount ?? 0) > 0) {
					if (h && h.sparks >= 4) h.sparks = 0;
					this.float(heroKey(e.hero ?? ''), `+${e.amount} Brasa`, 'brasa');
					if (!road || mine) sfx.brasa();
					await this.pause(road ? 120 : 260);
				} else this.float(heroKey(e.hero ?? ''), '−1 Brasa', 'mau');
				return;

			// ---- The fight ----
			case 'fight': {
				if (!next.fight) return;
				// The stage as it is set, before anybody moved.
				const kept = $state.snapshot(v.heroes);
				const before = new Map(kept.map((o) => [o.id, o]));
				this.turnTo(next);
				this.v = {
					...next,
					phase: 'combate',
					heroes: next.heroes.map((o) => {
						const b = before.get(o.id);
						return b ? { ...o, hp: b.hp, brasa: b.brasa, sparks: b.sparks, roll: undefined, status: b.status } : o;
					}),
					fight: { ...next.fight, round: 1, at: -1, acting: undefined, acts: undefined, foes: next.fight.foes.map((f) => ({ ...f, status: [] })) }
				};
				this.stage = next.fight.foes.map((f) => f.id);
				sfx.lost();
				haptic('thud');
				await this.pause(900);
				return;
			}
			case 'round':
				if (v.fight) {
					v.fight.round = e.amount ?? v.fight.round;
					v.fight.at = -1;
					if (next.fight) {
						v.fight.order = next.fight.order;
						for (const f of v.fight.foes) f.intent = next.fight.foes.find((o) => o.id === f.id)?.intent;
					}
					v.fight.guard = [];
				}
				return;
			case 'act':
				if (!foe || !v.fight) return;
				v.fight.at = v.fight.order.findIndex((o) => o.foe === e.foe);
				v.fight.acting = undefined;
				foe.intent = undefined;
				this.act_ = { foe: foe.id, text: e.text ?? '', slots: e.slots ?? [], shown: 0 };
				await this.pause(520);
				for (let i = 0; i < (e.slots?.length ?? 0); i++) {
					if (this.act_) this.act_.shown = i + 1;
					await this.pause(130);
				}
				await this.pause(220);
				this.flash(foeKey(foe.id), 'golpe');
				await this.pause(140);
				return;
			case 'hit': {
				const n = e.amount ?? 0;
				if (e.from_hero) this.flash(heroKey(e.from_hero), 'golpe');
				if (foe) {
					foe.hp = Math.max(0, e.hp);
					this.float(foeKey(foe.id), n ? `−${n}` : 'Nada', n ? 'mau' : 'neutro');
					this.flash(foeKey(foe.id), this.lastPerfect ? 'perfeito' : 'dano', 520);
					if (this.lastMagic) sfx.magic();
					else sfx.hit(n);
					this.said = `${heroName(e.from_hero)} causou ${n} de dano ${inName(foe.name)}.`;
				} else if (h) {
					h.hp = Math.max(0, e.hp);
					this.float(heroKey(h.id), n ? `−${n}` : 'Nada', n ? 'mau' : 'neutro');
					if (n) this.flash(heroKey(h.id), 'dano', 520);
					if (n) sfx.hurt();
					else sfx.guard();
					this.said = `${this.foeName(e.from_foe)} causou ${n} de dano em ${name}.`;
				}
				haptic('thud');
				await this.pause(360);
				return;
			}
			case 'burn':
				if (foe) {
					foe.hp = Math.max(0, e.hp);
					this.float(foeKey(foe.id), `−${e.amount}`, 'mau');
				} else if (h) {
					h.hp = Math.max(0, e.hp);
					this.float(heroKey(h.id), `−${e.amount}`, 'mau');
				}
				sfx.status();
				await this.pause(road ? 200 : 340);
				return;
			case 'heal':
				if (foe) {
					foe.hp = e.hp;
					this.float(foeKey(foe.id), `+${e.amount ?? ''}`, 'bom');
				} else if (h) {
					const n = e.amount || e.hp - h.hp;
					h.hp = e.hp;
					if (n > 0) this.float(heroKey(h.id), `+${n}`, 'bom');
				}
				sfx.heal();
				await this.pause(road ? 160 : 340);
				return;
			case 'miss': {
				const key = e.foe ? foeKey(e.foe) : heroKey(e.hero ?? '');
				this.float(key, e.text || 'Errou', 'neutro');
				await this.pause(420);
				return;
			}
			case 'status': {
				const who = foe ?? h;
				const st = statusDef(e.status ?? '');
				if (who && e.status) {
					who.status = [...who.status.filter((s) => s.id !== e.status), { id: e.status, n: e.amount, turns: 2 }];
					this.float(foe ? foeKey(foe.id) : heroKey(h!.id), st.name, st.bad === !foe ? 'mau' : 'bom');
				}
				sfx.status();
				await this.pause(260);
				return;
			}
			case 'cleanse':
				if (h) h.status = h.status.filter((s) => !statusDef(s.id).bad);
				this.float(heroKey(e.hero ?? ''), 'Alívio', 'bom');
				sfx.heal();
				await this.pause(260);
				return;
			case 'stunned': {
				const key = foe ? foeKey(foe.id) : heroKey(e.hero ?? '');
				this.float(key, e.text || 'Perde a vez', 'neutro');
				await this.pause(520);
				return;
			}
			case 'guard':
				if (v.fight && e.hero) v.fight.guard = [...v.fight.guard, e.hero];
				this.float(heroKey(e.hero ?? ''), 'Em guarda', 'bom');
				sfx.guard();
				await this.pause(360);
				return;
			case 'cover':
				if (v.fight) v.fight.cover = { by: e.from_hero, for: e.hero };
				this.float(heroKey(e.hero ?? ''), `${heroName(e.from_hero)} protege`, 'bom');
				sfx.guard();
				await this.pause(420);
				return;
			case 'class':
				this.float(heroKey(e.hero ?? ''), e.text ?? '', 'brasa');
				this.flash(heroKey(e.hero ?? ''), 'brilho', 700);
				sfx.brasa();
				await this.pause(480);
				return;
			case 'use': {
				const it = item(e.item ?? '');
				if (it.kind === 'consumivel') {
					const at = v.bag.indexOf(e.item ?? '');
					if (at >= 0) v.bag.splice(at, 1);
				}
				if (road && !mine && !this.can(e.from_hero)) return;
				this.float(heroKey(e.hero ?? ''), it.name, 'bom');
				sfx.item();
				await this.pause(320);
				return;
			}
			case 'summon': {
				const add = next.fight?.foes.find((f) => f.id === e.foe);
				if (v.fight && add && !v.fight.foes.some((f) => f.id === add.id)) v.fight.foes = [...v.fight.foes, { ...add, hp: e.hp, status: [], intent: undefined }];
				if (add) this.stage = [...this.stage, add.id];
				sfx.gone();
				await this.pause(620);
				return;
			}
			case 'fled':
				if (foe) foe.fled = true;
				this.float(foe ? foeKey(foe.id) : heroKey(e.hero ?? ''), 'Fugiu', 'neutro');
				sfx.gone();
				await this.pause(460);
				return;
			case 'down':
				if (foe) {
					foe.hp = 0;
					foe.intent = undefined;
					sfx.gone();
					this.said = `${foe.name} caiu.`;
				} else if (h) {
					h.hp = 0;
					sfx.down();
					haptic('warning');
					this.said = `${name} caiu.`;
				}
				await this.pause(560);
				return;
			case 'up':
				if (h) h.hp = e.hp;
				this.float(heroKey(e.hero ?? ''), 'De pé', 'bom');
				sfx.heal();
				await this.pause(260);
				return;
			case 'phase2': {
				const n = e.amount ?? 0;
				await this.sign('O Sino treme na torre', n ? `A Comitiva responde: ${n === 1 ? '1 marco visitado' : `${n} marcos visitados`}.` : 'O manto caiu. Falta o coração.', 'brasa', 'sineta', 2400);
				if (v.fight && next.fight) v.fight.foes = next.fight.foes.map((f) => ({ ...f, hp: f.max, status: [], intent: undefined }));
				this.stage = next.fight?.foes.map((f) => f.id) ?? [];
				sfx.omen();
				return;
			}
			case 'win':
				sfx.win();
				haptic('success');
				this.act_ = null;
				await this.pause(900);
				return;
			case 'lost_fight':
				sfx.lost();
				await this.sign('A comitiva caiu', `${v.candles ? 'Alguém acende uma Vela, e vocês acordam' : 'Não há mais Velas. Vocês acordam, dias depois,'} no último lugar seguro.`, 'mau', 'vela', 1900);
				return;

			// ---- The road ----
			case 'move':
				if (h) {
					// The server leaves zeros out.
					h.x = e.x ?? 0;
					h.y = e.y ?? 0;
				}
				if (mine) sfx.step();
				await this.pause(mine ? 180 : 60);
				return;
			case 'day':
				if (e.amount === 1) return;
				sfx.day();
				v.day = e.amount ?? v.day;
				await this.sign(`Dia ${e.amount}`, seasonName[next.season] ?? '', 'neutro', 'folha', 1000);
				return;
			case 'season':
				this.toast(`${seasonName[e.text ?? ''] ?? 'O tempo mudou'}.`, 'neutro');
				return;
			case 'first_snow':
				haptic('warning');
				await this.sign('A Primeira Neve', 'Dormir ao relento agora apaga 1 Brasa de cada um. O passo fecha no dia ' + next.close + '.', 'neutro', 'neve', 2600);
				return;
			case 'cold_night':
				this.toast(e.amount ? `O frio da noite tirou ${e.amount} de vida de ${name}.` : `O frio da noite apagou 1 Brasa de ${name}.`, 'mau');
				return;
			case 'days_lost':
				await this.sign(e.amount === 1 ? '1 dia perdido' : `${e.amount} dias perdidos`, 'Sem Velas, a comitiva precisou parar para se recuperar.', 'mau', 'esperar', 2000);
				return;
			case 'omen': {
				sfx.omen();
				haptic('warning');
				const o = next.omens.find((w) => w.name === e.text);
				await this.sign(e.text ?? 'Um Presságio', o?.text ?? 'Um Presságio acordou.', 'mau', 'sineta', 2600);
				return;
			}
			case 'omen_down':
				this.toast(`${e.text} passou.`, 'bom');
				return;
			case 'blessing':
				sfx.mark();
				await this.pause(500);
				return;
			case 'quest':
				this.toast(e.perfect ? `Missão cumprida: ${e.text}.` : `Missão aceita: ${e.text}.`, e.perfect ? 'bom' : 'neutro');
				sfx.item();
				return;
			case 'level':
				if (h) h.level = e.amount ?? h.level;
				sfx.level();
				if (next.phase !== 'espolio') this.toast(`${name} chegou ao nível ${e.amount}.`, 'bom', 4200);
				await this.pause(200);
				return;
			case 'candle':
				v.candles = e.amount ?? 0;
				if (e.hero) {
					if (h) h.hp = e.hp;
					sfx.candle();
					this.toast(`Uma Vela levantou ${name}.`, 'neutro', 4200);
					await this.pause(420);
				} else {
					sfx.item();
					this.toast('A comitiva ganhou uma Vela.', 'bom');
				}
				return;
			case 'gold': {
				const n = e.amount ?? 0;
				v.purse = Math.max(0, v.purse + n);
				if (n) sfx.gold();
				if (foe && n < 0) this.float(foeKey(foe.id), `Levou ${-n} de ouro`, 'mau');
				await this.pause(80);
				return;
			}
			case 'item':
				if (foe && (e.amount ?? 0) < 0) {
					this.float(foeKey(foe.id), `Levou ${item(e.item ?? '').name}`, 'mau');
					await this.pause(300);
					return;
				}
				if (road && e.item) this.toast(`${e.hero ? `${name}: ` : 'No alforje: '}${item(e.item).name}.`, 'bom');
				sfx.item();
				return;

			// ---- The end ----
			case 'bell':
				this.act_ = null;
				await this.pause(400);
				return;
			case 'ring':
				sfx.ring();
				haptic('success');
				await this.pause(2600);
				return;
		}
	}
}

const KEY = Symbol('neve');
export const provide = (j: Jogo) => setContext(KEY, j);
export const useJogo = () => getContext<Jogo>(KEY);
