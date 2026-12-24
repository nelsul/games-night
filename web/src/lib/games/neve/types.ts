// The journey as the server sends it (api/games/neve/view.go). Names, texts and numbers that
// never change come from catalogo.json instead (dados.ts); here there are only their ids.

export type Phase = 'preparo' | 'estrada' | 'encontro' | 'combate' | 'espolio' | 'escolha' | 'sino' | 'fim';
export type Season = 'dourado' | 'folhas' | 'geada' | 'neve';

/** Which of the two rows somebody fights in. */
export type Row = 'frente' | 'tras';

/** One object: two swords of the same kind are two things, each with its own wear. */
export interface Thing {
	uid: number;
	item: string;
	/** What it still takes before it breaks; 0 is broken, when it has a `max`. */
	dur: number;
	/** Missing for what doesn't wear. */
	max?: number;
}

export interface Slot {
	ok: boolean;
	/** It had failed, and a Brasa lit it again. */
	lit?: boolean;
}

export interface GameEvent {
	seq: number;
	type: string;
	hero?: string;
	foe?: number;
	from_hero?: string;
	from_foe?: number;
	amount?: number;
	/** Life left after a hit or a heal. */
	hp: number;
	status?: string;
	item?: string;
	text?: string;
	slots?: Slot[];
	perfect?: boolean;
	/** Who a roll is for, when it is another hero. */
	ally?: string;
	x?: number;
	y?: number;
	/** Who or what on the map it is about. */
	place?: number;
}

export interface Status {
	id: string;
	n?: number;
	turns: number;
}

export interface Words {
	name: string;
	text: string;
}

export interface CalendarMark {
	day: number;
	kind: 'pressagio';
	name?: string;
	down?: boolean;
}

export interface Quest extends Words {
	/** Where on the map: a place's id. */
	place?: number;
	reward: string;
	done: boolean;
}

export interface Roll {
	kind: 'habilidade' | 'fuga' | 'emboscada' | 'marcha' | 'escolha';
	label: string;
	attr: number;
	chance: number;
	/** Successes needed; 0 when every one counts. */
	need: number;
	slots: Slot[];
	/** What each number of successes is worth, from 0. */
	by_hits: string[];
	/** It already did all it is for, in words, and what a Brasa is still worth. */
	enough?: string;
	/** The creature, or the hero, it is aimed at. */
	target?: number;
	ally?: string;
}

export interface Choice {
	id: string;
	label: string;
	text: string;
	attr?: string;
	slots?: number;
	need?: number;
	/** Of each slot. */
	chance?: number;
	/** Of the whole thing working. */
	odds?: number;
	gold?: number;
	/** Who takes the test, or gets the gift. */
	ally?: string;
	/** What it takes from the bag. */
	item?: string;
	/** It is there because of this hero. */
	only?: string;
	/** Why it can't be chosen now. */
	why?: string;
	/** What to send, when it isn't the id. */
	option?: string;
	/** Everybody here this person could send, with their odds. */
	tries?: { hero: string; chance: number; pass?: number }[];
}

export interface Busy {
	kind: 'evento' | 'marco' | 'sitio' | 'bau' | 'vestigio';
	def?: string;
	name: string;
	lines: string[];
	result?: string;
	over: boolean;
	choices: Choice[];
	rooms?: number;
	room?: number;
}

export interface Hero {
	id: string;
	owner: string;
	level: number;
	xp: number;
	xp_from: number;
	xp_to: number;
	hp: number;
	max: number;
	brasa: number;
	max_brasa: number;
	sparks: number;
	attr: number[];
	armor: number;
	resist: number;
	weapon: Thing;
	shield?: Thing;
	outfit?: Thing;
	trinkets: [Thing | null, Thing | null];
	/** Why the shield does nothing now. */
	no_shield?: string;
	/** The weapon isn't one of their class's: 10% less on each slot. */
	foreign?: boolean;
	row: Row;
	x: number;
	y: number;
	steps: number;
	max_steps: number;
	/** This turn's action is spent. */
	acted: boolean;
	/** Their turn today is over. */
	done: boolean;
	/** It ended with a good camp, or lying in wait. */
	camped?: boolean;
	ambush?: boolean;
	/** Where they mean to go: a flag on the map for everyone. */
	goal?: { x: number; y: number };
	/** A day that ended for good: a bed at the inn, or a vigil. */
	rested?: 'inn' | 'vigil';
	/** What sleeping where they are would give, in words. */
	night?: string;
	/** The forced march's chance. */
	march: number;
	status: Status[];
	busy?: Busy;
	roll?: Roll;
}

export interface Tile {
	x: number;
	y: number;
	t: string;
	/** A hero sees it now. */
	near?: boolean;
	/** The ice has come to it. */
	ice?: boolean;
	cost?: number;
}

export interface FoeCard {
	def: string;
	/** It takes to the air, where only ranged weapons reach. */
	flies?: boolean;
	name: string;
	level: number;
	hp: number;
	max: number;
	/** It stands in the back row. */
	back?: boolean;
	/** It acts before anybody in the company could. */
	fast?: boolean;
}

export interface Place {
	id: number;
	kind: string;
	x: number;
	y: number;
	def?: string;
	name: string;
	text?: string;
	foes?: FoeCard[];
	done?: boolean;
	quest?: boolean;
	/** It walks at night. */
	roams?: boolean;
	/** A village the ice took; or one that stood. */
	frozen?: boolean;
	held?: boolean;
}

export interface JourneyMap {
	cols: number;
	rows: number;
	tiles: Tile[];
	places: Place[];
}

export interface Step {
	x: number;
	y: number;
	cost: number;
	/** The way there, as x,y pairs one after the other. */
	way: number[];
}

export interface Town {
	place: number;
	def: string;
	name: string;
	/** Who lives there; the first one receives the company. */
	folks: { id: string; name: string; line: string }[];
	/** Nobody there can move: with this, only `foes` and `heroes` come. */
	frozen?: boolean;
	/** It stood: everything costs a fifth less. */
	held?: boolean;
	foes?: FoeCard[];
	/** Who mends things there. */
	smith: string;
	heroes: string[];
	inn: number;
	/** The inn only gives half the life back. */
	half?: boolean;
	soup: number;
	/** The life a soup is worth. */
	broth: number;
	bless?: number;
	candle?: number;
	/** Sending firewood up the mountain: the ice loses a day. Once from each village. */
	wood?: number;
	/** By thing: what making it better takes, and what of the beasts' goes with it. */
	forge?: Record<number, { gold: number; stuff?: string }>;
	/** By thing: what making it whole costs. */
	mend: Record<number, number>;
	/** The next work at the forge is on the house. */
	free?: boolean;
	offers: { item: string; price: number; sold?: boolean }[];
	/** By thing. */
	sell: Record<number, number>;
	quest?: Quest;
	relic?: string;
}

export interface Meeting {
	hero: string;
	with: string[];
	name: string;
	foes: FoeCard[];
	/** The odds of an ambush working. */
	ambush: number;
	chance: number;
	/** There is no retreat. */
	stuck?: boolean;
	/** Why there is no ambush: it takes the turn's action. */
	late?: string;
	toll?: number;
	region: number;
}

export interface Intent {
	name: string;
	kind: 'golpe' | 'todos' | 'estado' | 'espera';
	target?: string;
	/** It reaches the back row. */
	far?: boolean;
	/** It has already acted: this is for the next round. */
	next?: boolean;
	/** The most it can do. */
	max?: number;
	text?: string;
}

export interface Foe {
	id: number;
	def: string;
	name: string;
	level: number;
	hp: number;
	max: number;
	armor: number;
	resist: number;
	speed: number;
	aim: number;
	trait?: string;
	status: Status[];
	fled?: boolean;
	/** Out of reach of close weapons now. */
	aloft?: boolean;
	flies?: boolean;
	/** A stun only rattles it. */
	no_stun?: boolean;
	intent?: Intent;
	moves: Words[];
	row: Row;
	/** Whose body a frozen warrior has: a hero's id. */
	look?: string;
	/** What it carries: it wears, and what doesn't break is left behind. */
	weapon?: Thing;
	shield?: Thing;
	outfit?: Thing;
	/** A hero's weapon it swallowed. */
	belly?: Thing;
}

export interface Aim {
	foe: number;
	chance: number;
	/** By successes, from 0. */
	damage: number[];
	/** Out of reach, and why in few words. */
	out?: boolean;
	far?: string;
	/** What the ability does besides damage, when it isn't the same against this one. */
	text?: string;
	/** What moves the chance away from the hero's attribute: "Arisco −15%". */
	why?: string;
}

export interface Ability {
	id: 'basica' | 'especial';
	name: string;
	side: 'inimigo' | 'inimigos' | 'aliado' | 'aliados';
	magic?: boolean;
	slots: number;
	text?: string;
	/** For each hero it could go to, by successes, from 0. */
	heal?: Record<string, number[]>;
	aims?: Aim[];
	chance?: number;
	/** The same as an aim's, when it has no creature of its own. */
	why?: string;
	/** Why it can't be used now. */
	off?: string;
}

export interface Acts {
	abilities: Ability[];
	class: { name: string; text: string; side: string; why?: string; aims?: Aim[] };
	flee: number;
	hourglass?: boolean;
	/** Somebody means to hit them: defending gives a Faísca. */
	spark?: boolean;
	/** The next ability is a Perfeito, with nothing to roll. */
	ready?: boolean;
	/** They can still change rows this turn. */
	row?: boolean;
	/** The crossbow has to be loaded. */
	load?: boolean;
	/** Who else defending would protect, with a shield. */
	cover?: string[];
}

export interface Fight {
	region: number;
	/** The picture it happens in front of: cenas/combate-<scene>.webp. */
	scene: string;
	tower?: boolean;
	/** Each hero's row. */
	rows: Record<string, Row>;
	/** Whose crossbow has to be loaded. */
	empty?: string[];
	round: number;
	order: { hero?: string; foe?: number }[];
	at: number;
	acting?: string;
	heroes: string[];
	/** Who ran. */
	left?: string[];
	guard: string[];
	/** Who is taking everybody else's blows. */
	cover: { by?: string };
	hush?: boolean;
	/** It has gone on for too long: the weapons' cures are worth half. */
	tired?: boolean;
	foes: Foe[];
	acts?: Acts;
}

export interface Loot {
	title: string;
	gold: number;
	xp: number;
	/** `from` is who was carrying it. */
	items: (Thing & { by?: string; from?: string })[];
	/** Only one of them may be taken. */
	one: boolean;
	notes: string[] | null;
}

export interface VoteView {
	options: { id: Choice3; name: string; text: string; why?: string }[];
	/** User to option: only the viewer's own, until they are counted. */
	votes: Record<string, Choice3>;
	/** Who already voted. */
	voted: string[];
	/** Everyone's are in, or the host went on without whoever is away. */
	counted?: boolean;
	/** They were counted and nothing won: whoever leads the room settles between these. */
	tie?: Choice3[];
}

export type Choice3 = 'matar' | 'tocar' | 'lembrar';

export interface Ending {
	won: boolean;
	/** What the company chose; missing when it was lost. */
	how?: Choice3;
	/** It was started by older rules, and can't go on. */
	old?: boolean;
	/** Defended or freed. */
	villages: number;
	/** Things that broke. */
	broken: number;
	/** Days lost to falls. */
	lost: number;
	summary: string;
	score: number;
	day: number;
	marks: number;
	omens: number;
	candles: number;
	fights: number;
	perfects: number;
	/** Hero id, and how it goes on for them. */
	lines: Words[];
	last: string;
	/** Who wanted what. */
	votes?: Record<string, Choice3>;
}

export interface View {
	/** Which journey this is, and how many actions it has taken. */
	match: string;
	rev: number;
	phase: Phase;
	difficulty: string;
	seq: number;
	day: number;
	/** The southern edge of the ice, in rows (from it north everything is frozen), how much it comes
	    a day, the days it still waits, and the days until it gets to the first village. */
	ice: { row: number; pace: number; hold: number; days: number };
	/** On the road: whose turn it is, and today's order. */
	turn?: string;
	queue: string[];
	/** What the company knows about who the Invernia was. */
	clues: number;
	clues_needed: number;
	/** The scenes of the story already told (catalogo.json has them). */
	stories: string[];
	vote?: VoteView;
	season: Season;
	region: number;
	calendar: CalendarMark[];
	picker?: string;
	mine: string[];
	heroes: Hero[];
	purse: number;
	candles: number;
	max_candles: number;
	bag: Thing[];
	/** Places taken: things of a kind that pile up (what is used, what beasts leave) take one. */
	bag_used: number;
	bag_size: number;
	omens: Words[];
	effects: Words[];
	quests: Quest[];
	marks: string[];
	map?: JourneyMap;
	reach: Record<string, Step[]>;
	towns: Town[];
	meeting?: Meeting;
	fight?: Fight;
	loot?: Loot;
	ringer?: string;
	events: GameEvent[];
	diary: { day: number; text: string }[];
	ending?: Ending;
	/** Heroes last played by somebody other than their owner: hero id, user id. */
	stood?: Record<string, string>;
	/** When something last happened, in Unix milliseconds. */
	changed?: number;
}

/** What a phone sends. The server checks everything. */
export type Action = { type: string } & Record<string, unknown>;
