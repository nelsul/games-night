// The server's view of a Vel Aster match (api/games/velaster/view.go) and the public part of
// the campaign (elenco.json: names, houses, voices, faces, items, drives, factions, the
// threats' names). The story, its map of chapters, its secrets, the cast's fates and the
// endings stay on the server; a Go test keeps elenco.json up to date.
import elencoJSON from './elenco.json';

export type Resultado = 'sucesso' | 'parcial' | 'falha';

export interface Rolagem {
	dados: [number, number];
	bonus: number;
	total: number;
	resultado: Resultado;
}

/** A band of a roll's totals and what it does to the story (state.go Faixas). */
export interface Faixa {
	id: Resultado;
	nome: string;
	faixa: string;
	sentido: string;
}

export interface Batida {
	seq?: number;
	rodada?: number;
	tipo: 'narracao' | 'fala' | 'rolagem' | 'mudanca' | 'capitulo';
	quem?: string;
	texto: string;
	estado?: string;
	cenario?: string;
	cena?: string;
	clima?: string;
	/** The hour turns with this beat; its picture is already the one for the hour. */
	hora?: 'dia' | 'noite';
	efeito?: string;
	entra?: string[];
	sai?: string[];
	rolagem?: Rolagem;
	atributo?: string;
	antes?: { vigor: number; vigor_max: number }; // quem's vigor bar before this beat changed it
}

export interface Presente {
	quem: string;
	estado?: string;
}

export interface Palco {
	cenario: string;
	cena?: string;
	clima: string;
	hora?: 'dia' | 'noite';
	presentes: Presente[] | null;
}

export interface Ficha {
	nome: string;
	casa: string;
	classe: string;
	retrato: string;
	motivacao: string;
	laco?: string;
	attrs: Record<string, number>;
	vigor: number;
	vigor_max: number;
	itens: string[] | null;
}

export interface Jogador {
	alias: string;
	user_id: string;
	ficha?: Ficha;
	agiu: boolean;
	afinidades?: Record<string, number>;
}

export interface Intencao {
	texto: string;
	atributo?: string;
	passou?: boolean;
	rolagem?: Rolagem;
}

export interface Opcao {
	id: string;
	titulo: string;
	desc: string;
}

/** A vote on where the party goes next; votes are open, as at a table (alias → option). */
export interface RumoView {
	pergunta: string;
	opcoes: Opcao[];
	votos: Record<string, string>;
}

export interface MundoView {
	relogios: { id: string; valor: number; tamanho: number; disparou?: boolean }[] | null;
	reputacao: Record<string, number>;
}

export interface MatchView {
	fase: 'criacao' | 'cena' | 'mestre' | 'rumo' | 'fim';
	rodada: number;
	/** The chapter's number, from 0 (each table's road differs). */
	capitulo: number;
	titulo: string;
	objetivo: string;
	final?: string;
	eu: string;
	jogadores: Jogador[];
	flags: string[] | null;
	palco: Palco;
	batidas: Batida[] | null;
	resumos: string[] | null;
	gancho: string;
	sugestoes: string[] | null;
	minha?: Intencao;
	mestre: { pensando: boolean; reserva: boolean; nome: string; erro?: boolean };
	rumo?: RumoView;
	mundo: MundoView;
}

export interface Voz {
	tom: number;
	tipo: 'f' | 'm';
	idade?: string;
	especial?: 'mascara' | 'elmo' | 'fera';
}

export interface Visual {
	id: string;
	casa: string;
	voz: Voz;
	estados?: string[];
}

export interface Elenco {
	titulo: string;
	premissa: string;
	casas: Record<string, { nome: string; cor: string; lema: string; desc: string }>;
	atributos: { id: string; nome: string; desc: string }[];
	classes: { id: string; nome: string; desc: string; attrs: Record<string, number>; vigor: number; itens: string[] }[];
	/** Ready-made looks players pick from, four per house. Nothing is ever generated in play. */
	retratos_jogador: Visual[];
	motivacoes: { id: string; nome: string; desc: string }[];
	/** Cast a character may have known before the academy. */
	lacos: string[];
	faccoes: { id: string; nome: string }[];
	/** The threats the players can see; their clocks tick in the match view. */
	relogios: { id: string; nome: string; tamanho: number }[];
	npcs: Record<string, { nome: string; casa: string; voz: Voz; estados: string[] | null }>;
	estados: string[];
	climas: string[];
	efeitos: string[];
	noite: string[];
	itens: Record<string, { nome: string; vigor?: number }>;
	/** A test is 2d6 plus the attribute; the bands run from the lowest to the highest. */
	teste: { sucesso: number; parcial: number; faixas: Faixa[] };
}

export const C = elencoJSON as unknown as Elenco;

export const ART = '/games/velaster';

/** The picture of a place (a night version is "<id>_noite"). */
export function cenarioSrc(id: string): string {
	if (id.endsWith('_noite') && C.noite.includes(id.slice(0, -6))) return `${ART}/cenarios_noite/${id}.png`;
	return `${ART}/cenarios/${id}.png`;
}

/** The place a picture shows, by day or by night: "biblioteca_noite" is the library (the server's lugar). */
export function lugar(id: string): string {
	if (id.endsWith('_noite') && C.noite.includes(id.slice(0, -6))) return id.slice(0, -6);
	return id;
}

export const cenaSrc = (id: string) => `${ART}/cenas/${id}.png`;
export const itemSrc = (id: string) => `${ART}/itens/${id}.png`;

/** A portrait (a cast member's or a player's look), with this face if it was drawn. */
export function retratoSrc(id: string, estado?: string): string {
	const faces = C.npcs[id]?.estados ?? C.retratos_jogador.find((r) => r.id === id)?.estados ?? [];
	if (estado && estado !== 'neutro' && faces.includes(estado)) return `${ART}/retratos/${id}_${estado}.png`;
	return `${ART}/retratos/${id}.png`;
}

export const visual = (id: string) => C.retratos_jogador.find((r) => r.id === id);

export const resultadoNome = Object.fromEntries(C.teste.faixas.map((f) => [f.id, f.nome])) as Record<string, string>;

export const atributoNome = (id?: string) => C.atributos.find((a) => a.id === id)?.nome ?? '';

/** A bonus as a roll prints it: "+ 2", "− 1", "+ 0". */
export const bonusTexto = (n: number) => `${n < 0 ? '−' : '+'} ${Math.abs(n)}`;

/** The bands from the highest down, the way the rules page and the action form tell them. */
export const faixasDeCima = [...C.teste.faixas].reverse();

/** What testing an attribute rolls and what each band does, for the action form: the same
 * words the roll's sentence on stage uses for its band. */
export function testeDica(atributo: string, bonus: number): string {
	if (!atributo) return 'Sem teste: sem dados. A ação acontece, mas não resolve um perigo sozinha.';
	const faixas = faixasDeCima.map((f) => `${f.faixa}: ${f.sentido}.`);
	return `Teste de ${atributoNome(atributo)}: 2d6 ${bonusTexto(bonus)}. ${faixas.join(' ')}`;
}
