// The server's view of a Vel Aster match (api/games/velaster/view.go) and the public part of
// the campaign (elenco.json: names, houses, voices, faces, items). The story itself, its
// secrets and its endings stay on the server; a Go test keeps elenco.json up to date.
import elencoJSON from './elenco.json';

export interface Rolagem {
	dados: [number, number];
	bonus: number;
	total: number;
	resultado: 'sucesso' | 'parcial' | 'falha';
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
	efeito?: string;
	entra?: string[];
	sai?: string[];
	rolagem?: Rolagem;
	atributo?: string;
}

export interface Presente {
	quem: string;
	estado?: string;
}

export interface Palco {
	cenario: string;
	cena?: string;
	clima: string;
	presentes: Presente[] | null;
}

export interface Ficha {
	nome: string;
	casa: string;
	classe: string;
	retrato: string;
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

export interface MatchView {
	fase: 'criacao' | 'cena' | 'mestre' | 'fim';
	rodada: number;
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
	npcs: Record<string, { nome: string; casa: string; voz: Voz; estados: string[] | null }>;
	estados: string[];
	climas: string[];
	efeitos: string[];
	noite: string[];
	itens: Record<string, { nome: string; vigor?: number }>;
	capitulos: number;
}

export const C = elencoJSON as unknown as Elenco;

export const ART = '/games/velaster';

/** The picture of a place (a night version is "<id>_noite"). */
export function cenarioSrc(id: string): string {
	if (id.endsWith('_noite') && C.noite.includes(id.slice(0, -6))) return `${ART}/cenarios_noite/${id}.png`;
	return `${ART}/cenarios/${id}.png`;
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

export const resultadoNome: Record<string, string> = { sucesso: 'Sucesso', parcial: 'Sucesso com custo', falha: 'Falha' };
