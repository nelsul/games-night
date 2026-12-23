// What the server sends for a CardVerse match (api/games/multiverso/view.go).
export interface CardInfo {
	id: string;
	name: string;
	collection: string;
	kind: 'creature' | 'action' | 'reaction';
	cost: number;
	atk: number;
	hp: number;
	keywords: string[];
	text: string;
	flavor?: string;
	cant_attack?: boolean;
	legendary?: boolean;
	/** "any", "small" (3 PV or less) or "common" (not a legendary, cost under 6) when it is aimed
	 * at an enemy creature, and "player" when it is aimed at an opponent. */
	aim?: string;
	/** "any" when the action is aimed at one of your own creatures. */
	aim_own?: string;
	copies: number;
	/** Short labels: keywords and when the effect happens. */
	seals: string[];
	trigger?: string;
	/** The place of the card in its collection, like 3 of 18. */
	number: number;
	total: number;
}

export interface CreatureView {
	uid: number;
	card: string;
	atk: number;
	hp: number;
	sick: boolean;
	attacked: boolean;
	can_attack: boolean;
	held?: boolean;
	silenced?: boolean;
	/** Has to be attacked before anything else of its owner. */
	shield?: boolean;
	/** Attacks whatever it wants, shields or not. */
	pierces?: boolean;
	burn?: number;
	hidden?: boolean;
	wanted?: boolean;
	ability?: boolean;
	off?: boolean;
	/** Its once-a-turn ability already worked this turn. */
	used?: boolean;
}

export interface PlayerView {
	index: number;
	id: string;
	collection: string;
	hp: number;
	energy: number;
	max_energy: number;
	hand: number;
	deck: number;
	discard: number;
	alive: boolean;
	crown: boolean;
	field: CreatureView[];
	traps: number;
	bet_used: boolean;
	graveyard: string[];
	plays: number;
	picks: number;
	drafting?: boolean;
	mat: string;
	team: number;
	/** The final place, once the match is over. */
	place?: number;
}

export interface GameEvent {
	seq: number;
	uid?: number;
	uid2?: number;
	card?: string;
	kind: 'roll' | 'damage' | 'heal' | 'draw' | 'play' | 'attack' | 'trap' | 'die' | 'crown' | 'out' | 'turn' | 'timeup' | 'text' | 'special';
	player: number;
	value?: number;
	text: string;
	/** A die rolled when somebody is about to fall: shown bigger and slower. */
	tense?: boolean;
	/** How long to stay on it before the next event, in ms (api/games/multiverso/pace.go). */
	show?: number;
}

export interface Collection {
	id: string;
	name: string;
	about: string;
	preset?: string[];
}

export interface MatchView {
	phase: 'pick' | 'play' | 'over';
	turn: number;
	round: number;
	me: number;
	arena: boolean;
	slots: number;
	support: number;
	start_hp: number;
	remaining_ms: number;
	players: PlayerView[];
	hand: string[];
	my_traps: string[];
	cards: Record<string, CardInfo>;
	events: GameEvent[];
	winner?: string;
	winners?: string[];
	teams?: boolean;
	quick?: boolean;
	turn_seconds: number;
	offer?: string[];
	picked?: string[];
	draft_picks?: number;
	mats?: { id: string; name: string }[];
	collections?: Collection[];
}

export const keywordNames: Record<string, string> = {
	protetor: 'Escudo',
	agil: 'Rápido',
	sorteio: 'Sorteio',
	impacto: 'Impacto'
};

export const keywordHelp: Record<string, string> = {
	protetor: 'Os inimigos precisam atacar esta criatura antes de qualquer outra coisa.',
	agil: 'Pode atacar no turno em que entra em campo.',
	sorteio: 'Rola 1D6 e o resultado decide o efeito.',
	impacto: 'Se destruir uma criatura, o dano que sobra vai para o dono dela.'
};

/** The colors of each collection, for its cards. */
export const palette: Record<string, { c1: string; c2: string; glow: string; sky1: string; sky2: string }> = {
	gatos: { c1: '#3fe6ff', c2: '#7a3cff', glow: '#3fe6ff88', sky1: '#140a2e', sky2: '#4a1f9a' },
	caes: { c1: '#ffa94d', c2: '#8a4a1e', glow: '#ffa94d88', sky1: '#2a1408', sky2: '#8a4a1e' },
	macacos: { c1: '#ff4fd8', c2: '#3fe6ff', glow: '#ff4fd888', sky1: '#05030f', sky2: '#2a0a4a' }
};

/** The short name of each seal, drawn under a card on the table. */
export const sealNames: Record<string, string> = {
	escudo: 'Escudo',
	rapido: 'Rápido',
	impacto: 'Impacto',
	dado: 'Dado',
	entrada: 'Ao entrar',
	fim: 'Fim do turno',
	inicio: 'Início do turno',
	suspiro: 'Suspiro final',
	passiva: 'Passiva',
	acao: 'Ação',
	reacao: 'Reação',
	lendaria: 'Lendária'
};

/** What each seal means, in a sentence. */
export const sealHelp: Record<string, string> = {
	escudo: 'Os inimigos precisam atacar esta criatura antes de qualquer outra coisa, e antes do jogador.',
	rapido: 'Pode atacar no turno em que entra em campo.',
	impacto: 'O dano que sobra de uma criatura destruída vai para o dono dela.',
	dado: 'Usa o dado de 6 lados (1D6): o resultado decide o efeito.',
	entrada: 'O efeito acontece quando a criatura é jogada.',
	fim: 'O efeito acontece quando o seu turno termina.',
	inicio: 'O efeito acontece quando o seu turno começa.',
	suspiro: 'O efeito acontece quando a criatura é destruída.',
	passiva: 'Vale o tempo todo, enquanto a criatura estiver na mesa.',
	acao: 'Funciona na hora e depois a carta vai para o cemitério.',
	reacao: 'Fica virada na mesa e dispara sozinha quando a condição acontece.',
	lendaria: 'Uma carta única: só pode ter uma cópia no deck.'
};

/** The switch of the creatures with an ability that can be turned off, by card. */
export const abilityNames: Record<string, string> = {
	engenheiro: 'Dado +1',
	servidor: 'Rolar de novo',
	poodle: 'Trocar o dado'
};

/** The color of each seal. */
export const sealColor: Record<string, string> = {
	escudo: '#6ad7ff',
	rapido: '#ffd24a',
	impacto: '#ff9a4a',
	dado: '#e9e2ff',
	entrada: '#7be8a0',
	fim: '#ffb86b',
	inicio: '#9be8c0',
	suspiro: '#ff8a9a',
	passiva: '#a8b4ff',
	acao: '#c77dff',
	reacao: '#ffcf4a',
	lendaria: '#ffd24a'
};
