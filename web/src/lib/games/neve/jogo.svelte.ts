// What the match screen shows and how it gets there. The server's view says how things are;
// its events say what happened since the last one, and this plays them in order (a roll
// settles slot by slot, a creature strikes, a day turns) before showing the new state.
// Nothing here decides a rule. Reloading in the middle just shows the latest view.
import { getContext, setContext, tick } from 'svelte';
import { api, ApiError, type Room } from '$lib/api';
import { haptic, reducedMotion } from '$lib/feel.svelte';
import { Animador, type Tiro } from './animacao/animador';
import { CHEGA, VOO, type Nome } from './animacao/movimentos';
import { pintada } from './art/pintadas';
import { folha } from './art/poses';
import { sfx } from './audio/sfx';
import { heroDef, heroName, inName, item, join, seasonName, statusDef } from './dados';
import { CACADA, type Termo } from './glossario';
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
	/** Who it is for, when it is known: in words, and the creature. */
	at?: string;
	foe?: number;
}

export interface FoeAct {
	foe: number;
	text: string;
	/** "em Bento", "em todos". */
	at: string;
	/** The heroes it is about to hit. */
	on: string[];
	slots: Slot[];
	shown: number;
}

export interface Banner {
	id: number;
	title: string;
	text: string;
	tone: Tone;
	glyph: string;
	/** Over the screen it talks about, which stays in sight. */
	clear?: boolean;
	/** The snow closes over everything with it. */
	storm?: boolean;
}

/** What is happening in a fight, in words: who does what, and what came of it. */
export interface Tale {
	title: string;
	lines: string[];
	/** The title says it all: it is remembered even with no lines. */
	whole?: boolean;
	/** What was told just before, which stays a moment longer. */
	was?: string;
}

export interface Float {
	id: number;
	key: string;
	text: string;
	tone: Tone | 'dano';
	n?: number;
}

export type Sheet =
	| { kind: 'alforje' | 'diario' | 'calendario' | 'menu' | 'graficos' | 'regras' | 'encerrar' | 'marchar' }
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
/** What leaves a weapon that strikes from afar; nothing for one that needs to be close. */
function shotOf(weapon: string): Tiro | '' {
	const it = item(weapon);
	if (!it.far) return '';
	if (it.uses === 1) return weapon.startsWith('funda') ? 'pedra' : 'flecha';
	return it.uses === 2 ? 'arcano' : 'devocao';
}
/** Weapons used with the same gesture. */
export const gestureOf = (weapon: string) => {
	const s = shotOf(weapon);
	return s === 'arcano' || s === 'devocao' ? 'luz' : s;
};
/** Creatures whose blow on everybody goes through them all: one rolls, one flies low. */
const RUNS_THROUGH = ['rola_neve', 'garca_cinzenta'];
/** Creatures that bite or claw, by ear. */
const BITES = /lobo|raposa|javali|urso|lince|coruja|corvo|garca|tecela|sapo|uivante/;
/** Moves with the weapon in them. */
const WEAPON_MOVES: Nome[] = ['golpe', 'desfere', 'empunha', 'tensiona', 'solta', 'tiro', 'erra'];
/** What may come between a roll and what it does. */
const STILL_ROLLING = ['roll', 'reignite', 'spark', 'brasa', 'hit', 'heal', 'miss'];
/** What may come between two hits of the same blow. */
const SAME_BLOW = ['hit', 'down', 'status', 'gold', 'item', 'burn', 'spark', 'brasa'];

/** How long the company waits for someone before anybody may play for them (the server counts 40 s). */
const PATIENCE = 45_000;
/** Sheets with something to read, which somebody else's news doesn't close. */
const READING = ['alforje', 'diario', 'calendario', 'menu', 'graficos', 'regras'];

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
	floats = $state<Float[]>([]);
	tale = $state<Tale | null>(null);
	/** Heroes who have just run, and heroes whose life ended but who haven't hit the ground yet. */
	ran = $state<string[]>([]);
	falling = $state<string[]>([]);
	/** The First Snow is coming down over the map. */
	snowing = $state(false);
	/** The Bell is being rung. */
	ringing = $state(false);
	/** From the moment the Bell is rung to the last screen: nothing of the hub's goes over it. */
	finale = $state(false);
	/** The first words of the journey. */
	opening = $state(false);
	/** A word being explained, over whatever is open. */
	term = $state<Termo | ''>('');
	/** Nothing has happened for a while: anybody may play for whoever the company waits for. */
	idle = $state(false);
	private idling: ReturnType<typeof setTimeout> | undefined;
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
	/** The figures of a fight, moving. The stage draws them; here is said what they do. */
	readonly anim = new Animador();
	/** Whose blow is landing: it may land on several, and they strike once. */
	private blow = '';
	/** Who is wound up, with a roll of theirs still to land. */
	private wound = '';
	/** What hits came out of the bag (a firework), not from their weapon. */
	private thrown = false;
	/** The roll that was waiting for an answer when this began. */
	private decided: { hero: string; label: string; chance: number; target?: number; at?: string } | null = null;
	/** What the night gave each one, for the morning to say. */
	private night = new Map<string, { hp: number; brasa: number }>();
	/** Whoever the candles lift was already said, all at once. */
	private lifted = false;
	/** The same of the cold, and whose embers of the night were already told, with what it took. */
	private chilled = false;
	private settled = new Set<string>();
	/** The events still to come after the one playing. */
	private ahead: GameEvent[] = [];

	constructor(view: View, room: Room, onroom: (r: Room) => void) {
		this.v = view;
		this.room = room;
		this.last = view.seq;
		this.match = view.match;
		this.rev = view.rev;
		this.onroom = onroom;
		this.wait();
	}
	private wait(fresh = false) {
		this.idle = false;
		clearTimeout(this.idling);
		// Somebody who has just arrived doesn't wait all over again. A clock that is off never makes it longer.
		const gone = this.v.changed && !fresh ? Date.now() - this.v.changed : 0;
		this.idling = setTimeout(() => (this.idle = true), Math.max(0, Math.min(PATIENCE, PATIENCE - gone)));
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
		return !!id && (this.v.mine.includes(id) || this.stand.includes(id));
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
	/** Somebody is away: the host may always play for them, the others once the company has waited. */
	canStandIn(h?: Hero): boolean {
		if (!h || this.can(h.id)) return false;
		return this.idle || this.v.stood?.[h.id] === this.me || (this.host && this.away(h.owner));
	}
	/** Playing for someone else, with all their heroes, until they are back or it is given back. */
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
		this.anim.clear();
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
			this.wait();
			return;
		}
		// The answer to an action may come after newer news: what is already here wins.
		if (next.rev <= Math.max(this.rev, this.queue?.rev ?? 0)) return;
		this.wait(true);
		if (next.events.some((e) => (e.type === 'ring' || e.type === 'over') && e.seq > this.last) && !document.hidden) this.finale = true;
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
		this.term = '';
		this.finale = false;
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
		if (this.v.phase !== next.phase) this.floats = [];
		this.noticed(next);
		const turn = next.fight?.acting;
		if (this.sheet?.kind === 'usar' && (turn !== this.v.fight?.acting || next.fight?.round !== this.v.fight?.round || !this.can(turn))) this.sheet = null;
		if (turn && turn !== this.v.fight?.acting && next.fight?.acts) this.said = `Vez de ${heroName(turn)}${this.can(turn) ? ': escolha o que fazer.' : '.'}`;
		this.v = next;
		this.stage = [];
		this.tale = null;
		this.ran = [];
		this.falling = [];
		this.snowing = false;
		this.ringing = false;
		this.opening = false;
		if (next.phase === 'fim') this.finale = false;
		this.roll = null;
		this.act_ = null;
		this.fx = {};
		this.anim.settle();
		this.wound = '';
	}

	/** Whoever is playing this person's heroes, while they are away or still. */
	stoodBy = $derived.by(() => Object.entries(this.v.stood ?? {}).find(([h, who]) => this.v.mine.includes(h) && who !== this.me)?.[1] ?? '');
	private noticed(next: View) {
		// Back in their own hands: whoever stood in lets go.
		const gone = this.stand.filter((h) => this.v.stood?.[h] === this.me && next.stood?.[h] !== this.me);
		if (gone.length) this.giveBack(...gone.flatMap((h) => this.kin(h)));
	}

	stop() {
		clearTimeout(this.idling);
		this.run++;
		this.playing = false;
		this.wound = '';
		this.wakes = [];
		this.queue = null;
		this.banner = null;
		this.anim.clear();
	}

	private async play(next: View, events: GameEvent[]) {
		const run = ++this.run;
		this.playing = true;
		this.fast = false;
		this.lifted = false;
		this.chilled = false;
		this.settled.clear();
		this.night.clear();
		for (const h of this.v.heroes) {
			if (!h.roll) continue;
			// Still waiting for its answer: what is playing is about somebody else.
			const then = next.heroes.find((o) => o.id === h.id)?.roll;
			if (then && then.label === h.roll.label && JSON.stringify(then.slots) === JSON.stringify(h.roll.slots)) continue;
			this.decided = { hero: h.id, label: h.roll.label, chance: h.roll.chance, target: h.roll.target, at: this.aimOf(h.roll.target, h.roll.ally, h.id) };
			if (this.v.phase === 'combate' && h.roll.kind === 'habilidade') {
				this.wound = h.id;
				this.move(heroKey(h.id), 'tensiona');
			}
			if (this.v.phase === 'combate') this.told([`${heroName(h.id)}: ${h.roll.label}`, this.decided.at].filter(Boolean).join(' '));
			h.roll = undefined;
		}
		this.stage = this.v.fight?.foes.filter((f) => f.hp > 0 && !f.fled).map((f) => f.id) ?? [];
		const big = ['day', 'fight', 'omen', 'first_snow', 'over'];
		this.holding = this.v.phase !== 'estrada' || next.phase !== 'estrada' || events.some((e) => this.can(e.hero) || big.includes(e.type));
		for (const [i, e] of events.entries()) {
			this.ahead = events.slice(i + 1);
			if (!SAME_BLOW.includes(e.type)) this.blow = '';
			if (!STILL_ROLLING.includes(e.type) && !(e.type === 'use' && e.slots)) this.letGo();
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
	/** Somebody in the fight does this, unless it is being skipped. */
	private move(key: string, nome: Nome, to?: string) {
		const h = this.v.heroes.find((o) => heroKey(o.id) === key);
		if (!this.fast) this.anim.play(key, nome, to, !!h && WEAPON_MOVES.includes(nome) && !this.own(h) && !folha(`heroi/${h.id}/outras`));
	}
	/** They hold a weapon of the kind they were painted with. */
	own(h: Hero): boolean {
		return gestureOf(h.weapon) === gestureOf(heroDef(h.id).weapon);
	}
	/** Who the creature acting now is about to hit. */
	private struckBy(foe: number): string[] {
		const out = new Set<string>();
		const drained = new Set<string>();
		for (const o of this.ahead) {
			if (!SAME_BLOW.includes(o.type)) break;
			if (o.type === 'hit' && o.from_foe === foe && o.hero) out.add(o.hero);
			if (o.type === 'brasa' && (o.amount ?? 0) < 0 && o.hero) drained.add(o.hero);
		}
		// What puts out everybody's embers hurts only those with none left: it is still for them all.
		const all = new Set([...out, ...drained]);
		return [...(drained.size && all.size > 1 ? all : out)];
	}
	/** "na Velha Galhada", from a creature's number, or "em Bento", when it is for another hero. */
	private aimOf(foe?: number, ally?: string, by?: string): string | undefined {
		const f = this.v.fight?.foes.find((o) => o.id === foe);
		return f ? inName(f.name) : ally && ally !== by ? `em ${heroName(ally)}` : undefined;
	}
	private told(title: string, whole = false) {
		const t = this.tale;
		this.tale = { title, lines: [], whole, was: t && (t.lines.length || t.whole) ? [t.title, ...t.lines].join('. ') : undefined };
	}
	/** One more line of what is happening. */
	private tell(line: string) {
		if (this.tale) this.tale.lines = [...this.tale.lines, line].slice(-4);
	}
	/** Whoever is wound up lets go. */
	private letGo() {
		if (this.wound) this.move(heroKey(this.wound), 'solta');
		this.wound = '';
	}
	/** A hero strikes a creature, and this waits for it to land. How it got there. */
	private async strike(hero: string, foe: string): Promise<Tiro | 'corte'> {
		const shot = this.thrown ? 'rojao' : shotOf(this.hero(hero)?.weapon ?? '');
		const first = this.blow !== hero;
		this.blow = hero;
		this.flash(heroKey(hero), 'golpe');
		if (!this.anim.on || this.fast) return shot || 'corte';
		// Already wound up by the roll, only the blow is left.
		const nome = this.wound === hero ? (shot ? 'solta' : 'desfere') : this.thrown ? 'arremessa' : shot ? 'tiro' : 'golpe';
		const lead = CHEGA[nome === 'arremessa' ? 'tiro' : nome];
		if (first) {
			this.move(heroKey(hero), nome, foe);
			this.wound = '';
		}
		if (shot) this.anim.shoot(shot, heroKey(hero), foe, first ? lead - VOO : 0, VOO);
		if (first && !this.fast) {
			if (shot === 'flecha') setTimeout(() => sfx.string(), Math.max(0, lead - VOO));
			else if (!shot) setTimeout(() => sfx.swing(), Math.max(0, lead - 130));
		}
		if (first || shot) await this.pause(first ? lead : VOO);
		return shot || 'corte';
	}
	/** A creature's pictures, before it steps in. A slow network only holds it for a moment. */
	private async arrive(def: string) {
		if (!this.anim.on || this.fast) return;
		const key = `inimigo/${def}`;
		const load = [pintada(key)?.src, folha(key)?.src].filter((s): s is string => !!s).map((src) => {
			const i = new Image();
			i.src = src;
			return i.decode().catch(() => {});
		});
		await Promise.race([Promise.all(load), this.pause(2500, true)]);
	}
	private float(key: string, text: string, tone: Float['tone'], n?: number) {
		// Skipped, everything lands at once: one number for all of it.
		const same = this.fast && n !== undefined ? this.floats.find((f) => f.key === key && f.n !== undefined) : undefined;
		if (same) {
			const sum = same.n! + n!;
			this.floats = this.floats.map((f) => (f === same ? { ...f, n: sum, text: `−${sum}` } : f));
			return;
		}
		const id = ++this.ids;
		// A new number starts over: what was said before it has been read.
		if (n !== undefined && !this.fast) this.floats = this.floats.filter((f) => f.key !== key);
		this.floats = [...this.floats, { id, key, text, tone, n }];
		setTimeout(() => (this.floats = this.floats.filter((f) => f.id !== id)), 1300);
	}
	/** Bento didn't fall, once: without a word, the numbers wouldn't add up. */
	private stood(e: GameEvent) {
		if (!e.text) return;
		this.float(heroKey(e.hero ?? ''), e.text, 'bom');
		this.tell(`${e.text}: ficou de pé com ${e.hp} de vida`);
		this.said = `${e.text}: ${heroName(e.hero)} ficou de pé com ${e.hp} de vida.`;
	}
	private gain(id: string, hp: number, brasa: number) {
		const g = this.night.get(id) ?? { hp: 0, brasa: 0 };
		this.night.set(id, { hp: g.hp + hp, brasa: g.brasa + brasa });
	}
	private async sign(title: string, text: string, tone: Tone, glyph: string, n: number, clear = false, storm = false) {
		this.banner = { id: ++this.ids, title, text, tone, glyph, clear, storm };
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
		if (e.type !== 'roll' && e.type !== 'reignite' && e.type !== 'spark' && e.type !== 'brasa' && !(e.type === 'use' && e.slots)) this.roll = null;
		switch (e.type) {
			case 'pick':
				sfx.item();
				this.said = `${name} entrou na comitiva.`;
				return;

			// ---- Rolls ----
			case 'roll': {
				const slots = e.slots ?? [];
				this.lastPerfect = !!e.perfect;
				this.thrown = false;
				if (road && !mine) {
					this.toast(`${name} · ${e.text}: ${slots.filter((s) => s.ok).length} de ${slots.length}`);
					return;
				}
				this.roll = { hero: e.hero ?? '', label: e.text ?? '', chance: e.amount ?? 0, slots, shown: 0, perfect: !!e.perfect, relit: false, foe: e.foe, at: this.aimOf(e.foe, e.ally, e.hero) };
				if (v.phase === 'combate') this.told(`${name}: ${e.text}${this.roll.at ? ` ${this.roll.at}` : ''}`);
				// The hero draws as the slots settle, and lets go when they are done.
				const draws = v.phase === 'combate' && !!h && e.text !== 'Fugir';
				if (draws) {
					this.wound = h.id;
					this.move(heroKey(h.id), 'empunha');
				}
				await this.pause(260);
				let hits = 0;
				for (let i = 0; i < slots.length; i++) {
					if (this.roll) this.roll.shown = i + 1;
					if (draws && i === Math.min(1, slots.length - 1)) this.move(heroKey(h.id), 'tensiona');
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
				const was = this.decided?.hero === e.hero ? this.decided : null;
				if (h && v.phase === 'combate' && (this.roll?.label ?? was?.label) !== 'Fugir') {
					this.wound = h.id;
					this.move(heroKey(h.id), 'tensiona');
				}
				if (road && !mine) return;
				this.lastPerfect = slots.every((s) => s.ok);
				this.roll = { hero: e.hero ?? '', label: this.roll?.label ?? was?.label ?? '', chance: this.roll?.chance ?? was?.chance ?? 0, at: this.roll?.at ?? was?.at, foe: this.roll?.foe ?? was?.target, slots, shown: slots.length, perfect: this.lastPerfect, relit: true };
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
				if (road && h) {
					this.gain(h.id, 0, e.amount ?? 0);
					// The fire gave one and the cold took it: what is left of it is told, once.
					if (this.settled.has(h.id)) return;
					const cold = this.ahead.find((o) => o.type === 'brasa' && o.hero === e.hero && (o.amount ?? 0) < 0);
					if ((e.amount ?? 0) > 0 && cold) {
						this.settled.add(h.id);
						h.brasa = cold.hp;
						if (e.amount === 1) return;
						this.float(heroKey(h.id), `+${e.amount! - 1} Brasa`, 'brasa');
						await this.pause(120);
						return;
					}
				}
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
				this.anim.clear();
				sfx.battle();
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
				}
				return;
			case 'act':
				if (!foe || !v.fight) return;
				v.fight.at = v.fight.order.findIndex((o) => o.foe === e.foe);
				v.fight.acting = undefined;
				{
					const struck = this.struckBy(foe.id);
					const aim = foe.intent?.target;
					foe.intent = undefined;
					const at = struck.length > 1 ? 'em todos' : struck.length ? `em ${heroName(struck[0])}` : aim ? `em ${heroName(aim)}` : '';
					this.act_ = { foe: foe.id, text: e.text ?? '', at, on: struck.length ? struck : aim ? [aim] : [], slots: e.slots ?? [], shown: 0 };
					this.told(`${foe.name}: ${e.text ?? ''}${at ? ` ${at}` : ''}`);
				}
				this.move(foeKey(foe.id), 'prepara');
				await this.pause(520);
				for (let i = 0; i < (e.slots?.length ?? 0); i++) {
					if (this.act_) this.act_.shown = i + 1;
					await this.pause(130);
				}
				await this.pause(220);
				this.flash(foeKey(foe.id), 'golpe');
				{
					// At whoever it hits first; a howl or a call has nobody to go to.
					const then = this.ahead[0];
					const struck = this.struckBy(foe.id);
					if (struck.length > 1 && !RUNS_THROUGH.includes(foe.def)) this.move(foeKey(foe.id), 'espalha');
					else if (struck.length) this.move(foeKey(foe.id), 'bote', heroKey(struck[0]));
					else if (then?.type !== 'miss' && then?.type !== 'fled') this.move(foeKey(foe.id), 'gesto');
				}
				await this.pause(this.anim.on ? CHEGA.bote : 140);
				return;
			case 'hit': {
				const n = e.amount ?? 0;
				const how = e.from_hero && foe ? await this.strike(e.from_hero, foeKey(foe.id)) : 'corte';
				if (foe) {
					foe.hp = Math.max(0, e.hp);
					this.float(foeKey(foe.id), n ? `−${n}` : 'Nada', n ? 'dano' : 'neutro', n || undefined);
					this.tell(`${foe.name}: ${n ? `${n} de dano` : 'nada'}`);
					this.flash(foeKey(foe.id), how === 'rojao' ? 'estouro' : this.lastPerfect ? 'perfeito' : 'dano', 520);
					this.move(foeKey(foe.id), !n ? 'segura' : this.lastPerfect ? 'perfeito' : 'dano');
					if (n && !this.fast) this.anim.land(foeKey(foe.id), n / foe.max, this.lastPerfect, how);
					if (how === 'arcano' || how === 'devocao') sfx.magic();
					else if (how === 'rojao') sfx.burst();
					else if (how === 'corte') sfx.blade(n);
					else sfx.hit(n);
					this.said = `${heroName(e.from_hero)} causou ${n} de dano ${inName(foe.name)}.`;
				} else if (h) {
					h.hp = Math.max(0, e.hp);
					if (!h.hp) this.falling = [...this.falling, h.id];
					this.float(heroKey(h.id), n ? `−${n}` : 'Nada', n ? 'dano' : 'neutro', n || undefined);
					this.tell(`${name}: ${n ? `${n} de dano` : 'nada'}`);
					this.stood(e);
					if (n) this.flash(heroKey(h.id), 'dano', 520);
					this.move(heroKey(h.id), n ? 'dano' : 'segura');
					if (n && !this.fast) this.anim.land(heroKey(h.id), n / h.max, false, how);
					if (n) (v.fight?.foes.find((o) => o.id === e.from_foe)?.def.match(BITES) ? sfx.bite : sfx.hurt)();
					else sfx.guard();
					this.said = `${this.foeName(e.from_foe)} causou ${n} de dano em ${name}.`;
				}
				haptic('thud');
				await this.pause(360);
				return;
			}
			case 'burn': {
				const who = foe ?? h;
				if (!who) return;
				const key = foe ? foeKey(foe.id) : heroKey(h!.id);
				who.hp = Math.max(0, e.hp);
				if (h && !h.hp) this.falling = [...this.falling, h.id];
				this.float(key, `−${e.amount}`, 'dano', e.amount);
				if (!road) {
					// Nobody did it now: it has a title of its own, or it would look like the last one who acted.
					this.told(`${foe ? foe.name : name} ${e.status === 'envenenado' ? 'sente o veneno' : e.status === 'sangrando' ? 'sangra' : 'se machuca'}: ${e.amount} de dano`, true);
					if (e.status) this.float(key, statusDef(e.status).name, foe ? 'bom' : 'mau');
					if (h) this.stood(e);
				}
				this.move(key, 'dano');
				sfx.status();
				await this.pause(road ? 200 : 480);
				return;
			}
			case 'heal':
				if (this.wound && e.from_hero === this.wound) {
					this.letGo();
					await this.pause(120);
				}
				if (foe) {
					foe.hp = e.hp;
					this.float(foeKey(foe.id), `+${e.amount ?? ''}`, 'bom');
				} else if (h) {
					const n = e.amount || e.hp - h.hp;
					if (road) this.gain(h.id, n, 0);
					h.hp = e.hp;
					if (n > 0) {
						this.float(heroKey(h.id), `+${n}`, 'bom');
						if (!road) this.tell(`${name}: +${n} de vida`);
					}
				}
				{
					const key = foe ? foeKey(foe.id) : heroKey(e.hero ?? '');
					this.move(key, 'cura');
					if (!this.fast) this.anim.rise(key);
				}
				sfx.heal();
				await this.pause(road ? 160 : 340);
				return;
			case 'miss': {
				const key = e.foe ? foeKey(e.foe) : heroKey(e.hero ?? '');
				this.float(key, e.text || 'Errou', 'neutro');
				this.tell(e.text || 'Errou');
				// The arrow that goes nowhere is let down, not loosed.
				this.move(key, e.foe || (!e.text && !shotOf(h?.weapon ?? '')) ? 'erra' : 'desiste');
				this.wound = '';
				await this.pause(420);
				return;
			}
			case 'status': {
				const who = foe ?? h;
				const st = statusDef(e.status ?? '');
				if (who && e.status) {
					who.status = [...who.status.filter((s) => s.id !== e.status), { id: e.status, n: e.amount, turns: 2 }];
					this.float(foe ? foeKey(foe.id) : heroKey(h!.id), st.name, st.bad === !foe ? 'mau' : 'bom');
					if (!road) this.tell(`${foe ? foe.name : name}: ${st.name}`);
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
				this.told(e.text ? `${foe ? foe.name : name}: ${e.text}` : `${foe ? foe.name : name} perde a vez`, true);
				this.float(key, e.text || 'Perde a vez', 'neutro');
				this.move(key, 'tonto');
				await this.pause(520);
				return;
			}
			case 'guard':
				if (v.fight && e.hero) v.fight.guard = [...v.fight.guard, e.hero];
				this.told(`${name}: Defender`);
				this.tell('Metade do dano até a próxima vez');
				this.float(heroKey(e.hero ?? ''), 'Em guarda', 'bom');
				this.move(heroKey(e.hero ?? ''), 'guarda');
				sfx.guard();
				await this.pause(360);
				return;
			case 'cover':
				if (v.fight) v.fight.cover = { by: e.from_hero, for: e.hero };
				this.float(heroKey(e.hero ?? ''), `${heroName(e.from_hero)} protege`, 'bom');
				this.tell(`${heroName(e.from_hero)} recebe os golpes contra ${name}`);
				this.move(heroKey(e.from_hero ?? ''), 'guarda');
				sfx.guard();
				await this.pause(420);
				return;
			case 'class':
				// A blow or an item of theirs says its own title next.
				this.told(`${name}: ${e.text ?? ''}`, !['roll', 'use'].includes(this.ahead[0]?.type));
				this.float(heroKey(e.hero ?? ''), e.text ?? '', 'brasa');
				this.flash(heroKey(e.hero ?? ''), 'brilho', 700);
				this.move(heroKey(e.hero ?? ''), 'gesto');
				this.thrown = false;
				sfx.brasa();
				await this.pause(480);
				return;
			case 'use': {
				const it = item(e.item ?? '');
				if (e.slots) {
					// The clover turned a slot over: the roll goes on from there.
					this.float(heroKey(e.hero ?? ''), it.name, 'bom');
					if (h) this.roll = { hero: h.id, label: this.roll?.label ?? this.decided?.label ?? '', chance: this.roll?.chance ?? this.decided?.chance ?? 0, at: this.roll?.at ?? this.decided?.at, foe: this.roll?.foe ?? this.decided?.target, slots: e.slots, shown: e.slots.length, perfect: false, relit: true };
					sfx.reignite();
					await this.pause(620);
					return;
				}
				if (it.kind === 'consumivel') {
					const at = v.bag.indexOf(e.item ?? '');
					if (at >= 0) v.bag.splice(at, 1);
				}
				if (road && !mine && !this.can(e.from_hero)) return;
				const by = e.from_hero || e.hero || '';
				if (v.phase === 'combate') this.told(`${heroName(by)}: ${it.name}${by === e.hero ? '' : ` em ${name}`}`, true);
				this.float(heroKey(e.hero ?? ''), it.name, 'bom');
				this.move(heroKey(by), 'gesto');
				// Whatever hits from here on is what came out of the bag.
				this.thrown = it.kind === 'consumivel';
				sfx.item();
				await this.pause(320);
				return;
			}
			case 'summon': {
				const add = next.fight?.foes.find((f) => f.id === e.foe);
				if (add) await this.arrive(add.def);
				if (v.fight && add && !v.fight.foes.some((f) => f.id === add.id)) v.fight.foes = [...v.fight.foes, { ...add, hp: e.hp, status: [], intent: undefined }];
				if (add) {
					this.stage = [...this.stage, add.id];
					this.move(foeKey(add.id), 'surge');
				}
				sfx.gone();
				await this.pause(620);
				return;
			}
			case 'fled':
				if (foe) foe.fled = true;
				else if (e.hero) this.ran = [...this.ran, e.hero];
				this.float(foe ? foeKey(foe.id) : heroKey(e.hero ?? ''), 'Fugiu', 'neutro');
				this.move(foe ? foeKey(foe.id) : heroKey(e.hero ?? ''), 'foge');
				sfx.gone();
				await this.pause(460);
				return;
			case 'down':
				if (foe) {
					foe.hp = 0;
					foe.intent = undefined;
					this.move(foeKey(foe.id), 'some');
					sfx.gone();
					this.said = `${foe.name} caiu.`;
					this.tell(`${foe.name} caiu`);
				} else if (h) {
					h.hp = 0;
					this.falling = this.falling.filter((id) => id !== h.id);
					this.move(heroKey(h.id), 'cai');
					this.tell(`${name} caiu`);
					sfx.down();
					haptic('warning');
					this.said = `${name} caiu.`;
				}
				await this.pause(560);
				return;
			case 'up':
				if (h) h.hp = e.hp;
				if (road && this.lifted) return;
				this.float(heroKey(e.hero ?? ''), 'De pé', 'bom');
				this.move(heroKey(e.hero ?? ''), 'levanta');
				if (!this.fast) this.anim.rise(heroKey(e.hero ?? ''));
				sfx.heal();
				await this.pause(260);
				return;
			case 'phase2': {
				const n = e.amount ?? 0;
				this.tale = null;
				// The tower shakes, and the heart comes up from where the mantle fell.
				sfx.omen();
				haptic('warning');
				this.anim.quake();
				await this.pause(500);
				const said = this.sign('O Sino treme na torre', n ? `A Comitiva responde: ${n === 1 ? '1 marco visitado' : `${n} marcos visitados`}.` : 'O manto caiu. Falta o coração.', 'brasa', 'sineta', 2600, true);
				await Promise.all([this.pause(700), ...(next.fight?.foes ?? []).map((f) => this.arrive(f.def))]);
				if (v.fight && next.fight) v.fight.foes = next.fight.foes.map((f) => ({ ...f, hp: f.max, status: [], intent: undefined }));
				this.stage = next.fight?.foes.map((f) => f.id) ?? [];
				this.anim.clear();
				await tick();
				for (const id of this.stage) {
					this.move(foeKey(id), 'surge');
					if (!this.fast) this.anim.rise(foeKey(id));
				}
				await said;
				return;
			}
			case 'win':
				sfx.win();
				haptic('success');
				this.act_ = null;
				for (const o of v.heroes) if (o.hp > 0 && v.fight?.heroes.includes(o.id)) this.move(heroKey(o.id), 'vence');
				await this.pause(900);
				return;
			case 'lost_fight': {
				sfx.lost();
				const lit = this.ahead.filter((o) => o.type === 'candle' && o.hero).map((o) => heroName(o.hero));
				const rest = this.ahead.some((o) => o.type === 'up');
				const said = this.sign('A comitiva caiu', lit.length ? `${lit.length === 1 ? '1 Vela acesa' : `${lit.length} Velas acesas`}: ${join(lit)} ${lit.length === 1 ? 'se levanta' : 'se levantam'} no último lugar seguro.${rest ? ' Para os outros não havia Vela.' : ''}` : 'Não há mais Velas. Vocês acordam, dias depois, no último lugar seguro.', 'mau', 'vela', 2600);
				this.lifted = true;
				await this.pause(300, true);
				if (next.phase === 'estrada') {
					// Behind the words the company is already there: nobody gets up in front of what beat them.
					this.turnTo(next);
					this.v = { ...next, day: v.day, season: v.season };
					this.stage = [];
					this.tale = null;
					this.act_ = null;
					this.falling = [];
					this.floats = [];
					this.anim.clear();
				}
				await said;
				return;
			}

			// ---- The road ----
			case 'move':
				if (h) {
					// The server leaves zeros out.
					h.x = e.x ?? 0;
					h.y = e.y ?? 0;
				}
				this.night.clear();
				if (mine) sfx.step();
				await this.pause(mine ? 180 : 60);
				return;
			case 'day': {
				if (e.amount === 1) {
					// How it all began, once, for whoever hasn't left home yet.
					this.opening = true;
					await this.pause(9000, true);
					this.opening = false;
					return;
				}
				v.day = e.amount ?? v.day;
				const gains = [...this.night].map(([id, g]) => `${heroName(id)} ${[g.hp > 0 && `+${g.hp} de vida`, g.brasa > 0 && `+${g.brasa} ${g.brasa === 1 ? 'Brasa' : 'Brasas'}`].filter(Boolean).join(', ')}`).filter((s) => s.includes('+'));
				this.night.clear();
				// The First Snow says the day itself.
				if (this.ahead.some((o) => o.type === 'first_snow')) return;
				sfx.day();
				await this.sign(`Dia ${e.amount}`, [seasonName[next.season] ?? '', ...gains].join('\n'), 'neutro', next.season === 'neve' ? 'neve' : 'folha', gains.length ? 1500 : 1000);
				return;
			}
			case 'season':
				this.toast(`${seasonName[e.text ?? ''] ?? 'O tempo mudou'}.`, 'neutro');
				return;
			case 'first_snow':
				// It comes down over the map, from the mountains south, while the title stands over it.
				haptic('warning');
				sfx.snow();
				this.sheet = null;
				this.snowing = true;
				v.season = 'neve';
				v.day = next.day;
				await this.pause(900);
				await this.sign('A Primeira Neve', `Dia ${next.day}. Dormir ao relento agora apaga 1 Brasa, as criaturas acertam mais e andam em grupos maiores. O passo fecha no dia ${next.close}.`, 'neutro', 'neve', 4200, true);
				return;
			case 'cold_night':
				{
					// The whole company's at once; and on the last night, there is something else to say.
					if (this.chilled) return;
					this.chilled = true;
					const all = [e, ...this.ahead.filter((o) => o.type === 'cold_night')];
					if (this.ahead.some((o) => o.type === 'over')) return;
					const [out, hurt] = [all.filter((o) => !o.amount), all.filter((o) => o.amount)].map((l) => join(l.map((o) => heroName(o.hero))));
					if (out) this.toast(`O frio da noite apagou 1 Brasa de ${out}.`, 'mau');
					if (hurt) this.toast(`O frio da noite tirou ${all.find((o) => o.amount)!.amount} de vida de ${hurt}.`, 'mau');
				}
				return;
			case 'days_lost':
				await this.sign(e.amount === 1 ? '1 dia perdido' : `${e.amount} dias perdidos`, 'Sem Velas, a comitiva precisou parar para se recuperar.', 'mau', 'esperar', 2000);
				return;
			case 'omen': {
				sfx.omen();
				haptic('warning');
				const o = next.omens.find((w) => w.name === e.text);
				await this.sign(e.text ?? 'Um Presságio', o ? `${o.text}\n${CACADA}` : 'Um Presságio acordou.', 'mau', 'sineta', 3600);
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
					if (road && this.lifted) return;
					sfx.candle();
					if (!this.lifted) {
						const all = [e, ...this.ahead.filter((o) => o.type === 'candle' && o.hero)].map((o) => heroName(o.hero));
						this.toast(all.length === 1 ? `Uma Vela levantou ${name}.` : `${all.length} Velas levantaram ${join(all)}.`, 'neutro', 4200);
						this.lifted = true;
					}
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
				this.ringing = true;
				await this.pause(5600);
				return;
			case 'over':
				if (next.ending?.won) return;
				// The snow comes down on the map first, then over everything: the last screen is under it.
				haptic('warning');
				sfx.snow();
				this.sheet = null;
				this.term = '';
				this.act_ = null;
				this.toasts = [];
				v.day = v.close;
				if (road) {
					v.season = 'neve';
					this.snowing = true;
					await this.pause(700);
				}
				await this.sign('A neve fechou o passo', `Acabou o dia ${v.close}, e o Sino não tocou.`, 'neutro', 'neve', 2800, false, true);
				return;
		}
	}
}

const KEY = Symbol('neve');
export const provide = (j: Jogo) => setContext(KEY, j);
export const useJogo = () => getContext<Jogo>(KEY);
