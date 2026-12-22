// The catalog the engine writes (api/games/neve/catalog.go): heroes, items, creatures and
// statuses by id, and small words the screens need about them.
import catalogo from './catalogo.json';

export interface HeroDef {
	id: string;
	name: string;
	craft: string;
	age: number;
	about: string;
	line: string;
	attr: number[];
	life: number;
	brasa: number;
	hearth: number;
	keys: number[];
	weapon: string;
	outfit: string;
	trinket: string;
	pack: string[];
	skill: { name: string; text: string; side: string };
	passive: string[];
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
}

export interface Item {
	name: string;
	kind: 'arma' | 'traje' | 'acessorio' | 'consumivel' | 'carga';
	rarity: 'inicial' | 'comum' | 'bom' | 'raro' | 'reliquia';
	price: number;
	text?: string;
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
	aim?: 'aliado' | 'inimigo';
	/** All it does is give life back. */
	heals?: boolean;
	/** When it can be used, if not always. */
	where?: 'combate' | 'estrada';
}

export const heroes = catalogo.heroes as unknown as HeroDef[];
const items = catalogo.items as unknown as Record<string, Item>;
const foes = catalogo.foes as Record<string, { name: string; region: number; great?: boolean }>;
export const statuses = catalogo.statuses as Record<string, { name: string; text: string; bad: boolean }>;
export const levels = catalogo.levels as Record<string, { snow: number; close: number; candles: number }>;
export const regions = catalogo.regions;
export const attrs = catalogo.attrs;
/** Attributes in three letters, for tight rows. */
export const attrShort = ['For', 'Des', 'Arc', 'Dev', 'Vig', 'Pre'];
export const attrIcons = ['forca', 'destreza', 'arcano', 'devocao', 'vigor', 'presteza'];

const byId = new Map(heroes.map((h) => [h.id, h]));
export const heroDef = (id: string): HeroDef => byId.get(id) ?? heroes[0];
export const heroName = (id?: string) => (id ? (byId.get(id)?.name ?? '') : '');
export const item = (id: string): Item => items[id] ?? { name: id, kind: 'consumivel', rarity: 'comum', price: 0 };
export const foeDef = (id: string) => foes[id] ?? { name: id, region: 0 };
export const statusDef = (id: string) => statuses[id] ?? { name: id, text: '', bad: true };

export const rarityName: Record<Item['rarity'], string> = {
	inicial: 'De casa',
	comum: 'Comum',
	bom: 'Bom',
	raro: 'Raro',
	reliquia: 'Relíquia'
};
export const kindName: Record<Item['kind'], string> = {
	arma: 'Arma',
	traje: 'Traje',
	acessorio: 'Acessório',
	consumivel: 'Consumível',
	carga: 'Encomenda'
};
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

/** What a hero would gain or lose by wearing this instead: "7 → 11 de dano, 78% por slot". */
export function compare(h: { attr: number[]; weapon: string; outfit: string; trinkets: string[] }, id: string, index = 0): string {
	const it = item(id);
	const cap = (n: number) => Math.max(5, Math.min(95, n));
	if (it.kind === 'arma') {
		const [a, b] = [item(h.weapon), it].map((w) => ({ w, a: w.abilities?.[0] }));
		const what = (x: typeof a) => (x.a?.heal ? 'cura' : 'dano');
		const n = (x: typeof a) => x.a?.power ?? x.a?.heal ?? 0;
		const odds = (x: typeof a) => cap((h.attr[x.w.uses ?? 0] ?? 0) + (x.a?.mod ?? 0));
		const same = what(a) === what(b);
		return `${same ? `${n(a)} → ${n(b)}` : `${n(a)} de ${what(a)} → ${n(b)}`} de ${what(b)}, ${odds(a) === odds(b) ? '' : `${odds(a)}% → `}${odds(b)}% por slot`;
	}
	const old = it.kind === 'traje' ? h.outfit : (h.trinkets[index] ?? '');
	const was = old ? item(old) : null;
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
	return [old && `troca ${was!.name}`, out.join(', ')].filter(Boolean).join(': ') || 'lugar vazio';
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
	[/^malho/, 'malho'],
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
