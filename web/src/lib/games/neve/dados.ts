// The catalog the engine writes (api/games/neve/catalog.go): heroes, items, creatures, scenes
// and statuses by id, and small words the screens need about them.
import catalogo from './catalogo.json';
import type { Thing } from './types';

export interface HeroDef {
	id: string;
	name: string;
	craft: string;
	class: string;
	people: string;
	age: number;
	about: string;
	line: string;
	attr: number[];
	life: number;
	brasa: number;
	hearth: number;
	keys: number[];
	weapon: string;
	shield?: string;
	outfit: string;
	pack: string[];
}

export interface ClassDef {
	id: string;
	name: string;
	text: string;
	skill: { name: string; text: string; side: string };
	passive: [string, string];
	/** The types of weapon that come naturally. */
	types: string[];
	front: boolean;
}

export interface PeopleDef {
	id: string;
	name: string;
	from: string;
	text: string;
	trait: [string, string];
}

/** A scene of the story. */
export interface Scene {
	id: string;
	title: string;
	picture: string;
	/** A villager, or a creature, who tells it. */
	who?: string;
	lines: string[];
}

export interface ItemAbility {
	name: string;
	power?: number;
	heal?: number;
	slots: number;
	mod?: number;
	all?: boolean;
	magic?: boolean;
	text?: string;
	/** It shoots what was loaded. */
	bolt?: boolean;
}

export interface Item {
	name: string;
	kind: 'arma' | 'escudo' | 'traje' | 'acessorio' | 'consumivel' | 'material' | 'carga';
	rarity: 'inicial' | 'comum' | 'bom' | 'raro' | 'reliquia' | 'lendaria';
	price: number;
	text?: string;
	/** Of weapon (typeName), and the hands it takes. */
	type?: string;
	hands?: number;
	weight?: 'leve' | 'media' | 'pesada';
	/** Which of each hero's five looks an outfit is. */
	look?: number;
	/** What it takes before it breaks. */
	dur?: number;
	/** The attribute a weapon rolls. */
	uses?: number;
	far?: boolean;
	abilities?: ItemAbility[];
	attr?: number[];
	armor?: number;
	resist?: number;
	life?: number;
	hearth?: number;
	/** Who a consumable is for. */
	aim?: 'aliado' | 'inimigo' | 'peca';
	/** All it does is give life back. */
	heals?: boolean;
	/** When it can be used, if not always. */
	where?: 'combate' | 'estrada';
}

export const heroes = catalogo.heroes as unknown as HeroDef[];
export const classes = catalogo.classes as unknown as ClassDef[];
export const peoples = catalogo.peoples as unknown as PeopleDef[];
export const scenes = catalogo.scenes as unknown as Scene[];
const items = catalogo.items as unknown as Record<string, Item>;
const foes = catalogo.foes as Record<string, { name: string; region: number; great?: boolean; back?: boolean }>;
export const statuses = catalogo.statuses as Record<string, { name: string; text: string; bad: boolean }>;
export const levels = catalogo.levels as Record<string, { days: number; candles: number }>;
export const regions = catalogo.regions;
export const attrs = catalogo.attrs;
/** Attributes in three letters, for tight rows. */
export const attrShort = ['For', 'Des', 'Arc', 'Dev', 'Vig', 'Pre'];
export const attrIcons = ['forca', 'destreza', 'arcano', 'devocao', 'vigor', 'presteza'];

const byId = new Map(heroes.map((h) => [h.id, h]));
export const heroDef = (id: string): HeroDef => byId.get(id) ?? heroes[0];
export const heroName = (id?: string) => (id ? (byId.get(id)?.name ?? '') : '');
export const classOf = (hero: string): ClassDef => classes.find((c) => c.id === heroDef(hero).class) ?? classes[0];
export const peopleOf = (hero: string): PeopleDef => peoples.find((p) => p.id === heroDef(hero).people) ?? peoples[0];
export const sceneDef = (id: string) => scenes.find((s) => s.id === id);
export const item = (id: string): Item => items[id] ?? { name: id, kind: 'consumivel', rarity: 'comum', price: 0 };
export const foeDef = (id: string) => foes[id] ?? { name: id, region: 0 };
export const statusDef = (id: string) => statuses[id] ?? { name: id, text: '', bad: true };

export const rarityName: Record<Item['rarity'], string> = {
	inicial: 'De casa',
	comum: 'Comum',
	bom: 'Bom',
	raro: 'Raro',
	reliquia: 'Relíquia',
	lendaria: 'Lendária'
};
/** One of a kind: nobody sells it, drops it or takes it apart. */
export const unique = (id: string) => ['reliquia', 'lendaria'].includes(item(id).rarity);
/** What is left to whoever has no weapon: it broke, or a toad has it. */
export const barehanded = (weapon?: Thing | null) => !weapon || broken(weapon) || weapon.item === 'punhos';
export const kindName: Record<Item['kind'], string> = {
	arma: 'Arma',
	escudo: 'Escudo',
	traje: 'Traje',
	acessorio: 'Acessório',
	consumivel: 'Consumível',
	material: 'Material',
	carga: 'Encomenda'
};
export const typeName: Record<string, string> = {
	punhos: 'Punhos',
	espada: 'Espada',
	machado: 'Machado',
	malho: 'Malho',
	lanca: 'Lança',
	adagas: 'Adagas',
	arco: 'Arco',
	besta: 'Besta',
	funda: 'Funda',
	cajado: 'Cajado',
	varinha: 'Varinha',
	livro: 'Livro',
	sineta: 'Sineta',
	instrumento: 'Instrumento',
	bordao: 'Bordão'
};
/** What only one type of weapon does, in few words. */
export const typeRule: Record<string, string> = {
	machado: 'Gasta em dobro o que o inimigo usa',
	lanca: 'Alcança a fileira de trás',
	arco: 'Alcança qualquer fileira e quem voa',
	besta: 'Precisa recarregar depois de atirar',
	malho: 'Pode atordoar'
};
export const weightName: Record<string, string> = { leve: 'Leve', media: 'Média', pesada: 'Pesada' };
export const rowName = { frente: 'Frente', tras: 'Atrás' } as const;

/** A thing's wear: how much is left from 0 to 1, or null when it doesn't wear. */
export const left = (t?: Thing | null) => (t?.max ? Math.max(0, t.dur) / t.max : null);
export const broken = (t?: Thing | null) => !!t?.max && t.dur <= 0;

export const seasonName: Record<string, string> = {
	dourado: 'Outono dourado',
	folhas: 'Folhas caindo',
	geada: 'Geada',
	neve: 'Neve'
};
export const levelName: Record<string, string> = { passeio: 'Passeio', jornada: 'Jornada', invernada: 'Invernada' };

/** "em" before a creature's name: "na Velha Galhada", "no Coração da Invernia", "em Gralha". */
export const inName = (name: string) => (name.startsWith('A ') ? `na ${name.slice(2)}` : name.startsWith('O ') ? `no ${name.slice(2)}` : `em ${name}`);

/** "Bento, Dália e Quim". */
export function join(list: string[]): string {
	if (list.length < 2) return list.join('');
	return `${list.slice(0, -1).join(', ')} e ${list[list.length - 1]}`;
}

/** "Bento e Quim ainda têm 4 passos, e Isolda ainda tem 1 passo": the walking left for today. */
export function stepsLeft(hs: { id: string; steps: number }[]): string {
	const by = new Map<number, string[]>();
	for (const h of hs) if (h.steps > 0) by.set(h.steps, [...(by.get(h.steps) ?? []), heroName(h.id)]);
	return join([...by].map(([n, names]) => `${join(names)} ainda ${names.length > 1 ? 'têm' : 'tem'} ${n === 1 ? '1 passo' : `${n} passos`}`));
}

/** What wearing something changes, in short pieces: "+1 Armadura", "+4 Vida"… */
export function bonuses(it: Item): string[] {
	const out: string[] = [];
	const add = (n: number | undefined, what: string) => n && out.push(`${n > 0 ? '+' : '−'}${Math.abs(n)} ${what}`);
	add(it.armor, 'Armadura');
	add(it.resist, 'Resistência');
	add(it.life, 'Vida');
	add(it.hearth, 'Brasa máxima');
	it.attr?.forEach((n, i) => add(n, attrs[i]));
	return out;
}

/** Where a kind of item goes on a hero. */
export type Wearer = { id: string; attr: number[]; weapon: Thing; shield?: Thing; outfit?: Thing; trinkets: (Thing | null)[] };
export const wornAt = (h: Wearer, id: string, index = 0) =>
	({ arma: h.weapon, escudo: h.shield, traje: h.outfit, acessorio: h.trinkets[index] ?? undefined })[item(id).kind as 'arma'];
/** Whether a weapon comes naturally to a hero. */
export const natural = (hero: string, id: string) => {
	const type = item(id).type;
	return !type || type === 'punhos' || classOf(hero).types.includes(type);
};

/** Whether wearing this instead is better or worse in what it is for: to color it. */
export function verdict(h: Wearer, id: string, index = 0): '' | 'melhor' | 'pior' {
	const it = item(id);
	const worth = (x: string | undefined) => {
		if (!x) return 0;
		const o = item(x);
		const a = o.abilities?.[0];
		if (a) return ((a.power ?? a.heal ?? 0) * Math.min(90, (h.attr[o.uses ?? 0] ?? 0) + (a.mod ?? 0) - (natural(h.id, x) ? 0 : 10))) / 100;
		return (o.armor ?? 0) + (o.resist ?? 0) + (o.life ?? 0) * 0.2;
	};
	if (it.kind === 'acessorio') return '';
	const old = wornAt(h, id, index);
	const n = worth(id) - (old && !broken(old) ? worth(old.item) : 0);
	return n > 0.4 ? 'melhor' : n < -0.4 ? 'pior' : '';
}

/** What a thing does, in a few words: for a shop's shelf. */
export function gist(id: string): string {
	const it = item(id);
	const rare = it.rarity === 'comum' ? '' : rarityName[it.rarity];
	const a = it.abilities?.[0];
	if (it.kind === 'arma' && a) return [rare, typeName[it.type ?? ''], a.heal ? `cura ${a.heal}` : `${a.power} de dano`, `${a.slots} slots`].filter(Boolean).join(' · ');
	return [rare, ...bonuses(it), it.text].filter(Boolean).join(' · ');
}

/** What a hero would gain or lose by wearing this instead: "7 → 11 de dano, 78% por slot". */
export function compare(h: Wearer, id: string, index = 0): string {
	const it = item(id);
	const cap = (n: number) => Math.max(5, Math.min(90, n));
	if (it.kind === 'arma') {
		const [a, b] = [h.weapon.item, id].map((i) => ({ id: i, w: item(i), a: item(i).abilities?.[0] }));
		const what = (x: typeof a) => (x.a?.heal ? 'cura' : 'dano');
		const n = (x: typeof a) => x.a?.power ?? x.a?.heal ?? 0;
		const odds = (x: typeof a) => cap((h.attr[x.w.uses ?? 0] ?? 0) + (x.a?.mod ?? 0) - (natural(h.id, x.id) ? 0 : 10));
		const same = what(a) === what(b);
		const out = [`${same ? `${n(a)} → ${n(b)}` : `${n(a)} de ${what(a)} → ${n(b)}`} de ${what(b)}, ${odds(a) === odds(b) ? '' : `${odds(a)}% → `}${odds(b)}% por slot`];
		if (!natural(h.id, id)) out.push('fora do ofício');
		if (h.shield && (it.hands ?? 1) > 1 && (a.w.hands ?? 1) < 2) out.push('o escudo fica nas costas');
		return out.join(', ');
	}
	const old = wornAt(h, id, index);
	const was = old && !broken(old) ? item(old.item) : null;
	const out: string[] = [];
	const add = (to: number | undefined, from: number | undefined, what: string) => {
		const n = (to ?? 0) - (from ?? 0);
		if (n) out.push(`${n > 0 ? '+' : '−'}${Math.abs(n)} ${what}`);
	};
	add(it.armor, was?.armor, 'Armadura');
	add(it.resist, was?.resist, 'Resistência');
	add(it.life, was?.life, 'Vida');
	add(it.hearth, was?.hearth, 'Brasa máxima');
	attrs.forEach((name, i) => add(it.attr?.[i], was?.attr?.[i], name));
	if (it.kind === 'escudo' && (item(h.weapon.item).hands ?? 1) > 1) out.push('mas a arma ocupa as duas mãos');
	return [old && `troca ${item(old.item).name}`, out.join(', ')].filter(Boolean).join(': ') || 'lugar vazio';
}

/** What a thing gives when it is scrapped, as the server counts it: less, the more it is worn. */
export function scrapOf(t: Thing): number {
	let n = item(t.item.replace(/\+$/, '')).price ?? 0;
	if (t.max) n = Math.floor((n * (t.max + 3 * t.dur)) / (4 * t.max));
	return Math.max(1, Math.floor(Math.floor(n / 4) / 2));
}
/** The place on a hero where a trinket would do the most good: an empty one, or over the lesser. */
export const trinketAt = (h: Wearer): number => Math.max(0, h.trinkets.findIndex((t) => !t));

/** How much better off a hero would be with this very thing on, for the loot to say who wants it:
 *  0 or less when it isn't worth it. A rough count: what it does, a little less the more it is worn. */
export function gain(h: Wearer, t: Thing): number {
	const it = item(t.item);
	const worth = (x: Thing | null | undefined): number => {
		if (!x || broken(x)) return 0;
		const o = item(x.item);
		if (o.kind === 'arma') {
			const a = o.abilities ?? [];
			const n = Math.max(...a.map((b) => (b.power ?? (b.heal ?? 0) * 0.8) * (b.bolt ? 0.6 : b.all ? 1.35 : 1)));
			const odds = Math.min(90, (h.attr[o.uses ?? 0] ?? 0) - (natural(h.id, x.item) ? 0 : 10));
			return (n * odds) / 100;
		}
		return (o.armor ?? 0) * 2 + (o.resist ?? 0) * 1.6 + (o.life ?? 0) * 0.3 + (o.hearth ?? 0) * 2 + (o.attr ?? []).reduce((s, n, i) => s + n * (i === item(h.weapon.item).uses ? 0.4 : 0.12), 0) + (o.kind === 'acessorio' && o.text ? 1.2 : 0);
	};
	if (!['arma', 'escudo', 'traje', 'acessorio'].includes(it.kind)) return 0;
	if (it.kind === 'escudo' && (item(h.weapon.item).hands ?? 1) > 1) return 0;
	const now = it.kind === 'acessorio' ? Math.min(...h.trinkets.map(worth)) : worth(wornAt(h, t.item));
	const n = worth(t) * (t.max ? 0.75 + (0.25 * t.dur) / t.max : 1) - now;
	return n > 0.5 ? n : 0;
}

/** The odds of at least `need` of `slots` slots, each with `chance` percent. */
export function atLeast(need: number, slots: number, chance: number): number {
	const p = chance / 100;
	let sum = 0;
	for (let k = need; k <= slots; k++) {
		let ways = 1;
		for (let i = 0; i < k; i++) ways = (ways * (slots - i)) / (i + 1);
		sum += ways * p ** k * (1 - p) ** (slots - k);
	}
	return Math.round(sum * 100);
}

/** The glyph of an item (art/Glifo.svelte), by what it is. */
const glyphs: [RegExp, string][] = [
	[/^alfanje/, 'alfanje'],
	[/^arco/, 'arco'],
	[/^besta/, 'besta'],
	[/^(bordao|cajado)/, 'cajado'],
	[/^(carrilhao|sineta|sino)/, 'sineta'],
	[/^turibulo/, 'turibulo'],
	[/^cetro/, 'cetro'],
	[/^(cartilha|grimorio)/, 'livro'],
	[/^espada/, 'espada'],
	[/^funda/, 'funda'],
	[/^lanca/, 'lanca'],
	[/^machado/, 'machado'],
	[/^(malho|marreta)/, 'malho'],
	[/^montante/, 'montante'],
	[/^par_de_adagas/, 'adagas'],
	[/^(ticao|varinha)/, 'varinha'],
	[/^(capa|manto|habito)/, 'manto'],
	[/^(cota|couraca)/, 'malha'],
	[/^(couro|capote)/, 'couro'],
	[/^(gibao|roupa)/, 'roupa'],
	[/^broquel/, 'broquel'],
	[/^(anel|dedal)/, 'anel'],
	[/^pena/, 'pena'],
	[/^cachecol/, 'cachecol'],
	[/^pederneira/, 'pederneira'],
	[/^(trevo|ramo)/, 'trevo'],
	[/^botas/, 'botas'],
	[/^(luneta|lente)/, 'luneta'],
	[/^(amuleto|pingente|fivela|terco|guizo)/, 'amuleto'],
	[/^bolsa/, 'bolsa'],
	[/^relicario/, 'relicario'],
	[/^ampulheta/, 'ampulheta'],
	[/^escudo/, 'broquel'],
	[/^alaude/, 'sineta'],
	[/^placas/, 'malha'],
	[/^(kit|ferro)/, 'malho'],
	[/^(garra|presa)/, 'pena'],
	[/^luvas/, 'luvas'],
	[/^pao/, 'pao'],
	[/^caldo/, 'tigela'],
	[/^(mel|geleia|unguento)/, 'pote'],
	[/^cha/, 'xicara'],
	[/^(sal)/, 'saquinho'],
	[/^(pedra|giz)/, 'pedra'],
	[/^rojao/, 'rojao'],
	[/^bomba/, 'frasco'],
	[/^pergaminho/, 'pergaminho'],
	[/^vela/, 'vela'],
	[/^(lenha|fardo)/, 'lenha']
];
export const glyphOf = (id: string) => glyphs.find(([re]) => re.test(id))?.[1] ?? 'saquinho';
