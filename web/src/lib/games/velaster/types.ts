// The server's view of a Vel Aster match (api/games/velaster/view.go) and the campaign data
// both sides share (campanha.json, kept equal to the server's copy by a Go test).
import campanhaJSON from './campanha.json';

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

export interface Campanha {
	titulo: string;
	premissa: string;
	casas: Record<string, { nome: string; cor: string; lema: string; desc: string }>;
	atributos: { id: string; nome: string; desc: string }[];
	classes: { id: string; nome: string; desc: string; attrs: Record<string, number>; vigor: number; itens: string[] }[];
	retratos_jogador: string[];
	npcs: Record<string, { nome: string; casa: string; papel: string; personalidade: string; voz: Voz }>;
	estados: string[];
	climas: string[];
	efeitos: string[];
	noite: string[];
	itens: Record<string, { nome: string; vigor?: number }>;
	capitulos: { titulo: string; resumo: string; objetivo: string; abertura: Batida[] }[];
	epilogo: Batida[];
}

export const C = campanhaJSON as unknown as Campanha;

export const ART = '/games/velaster';

/** The picture of a place (a night version is "<id>_noite"). */
export function cenarioSrc(id: string): string {
	if (id.endsWith('_noite') && C.noite.includes(id.slice(0, -6))) return `${ART}/cenarios_noite/${id}.png`;
	return `${ART}/cenarios/${id}.png`;
}

export const cenaSrc = (id: string) => `${ART}/cenas/${id}.png`;
export const itemSrc = (id: string) => `${ART}/itens/${id}.png`;

/** Which portrait files exist for each cast member's states (the rest fall back to neutral). */
const estadosArte: Record<string, string[]> = {
	maren: ['sorriso', 'bravo', 'triste', 'surpreso', 'determinado'],
	dario: ['sorriso', 'bravo', 'surpreso'],
	isadora: ['sorriso', 'bravo', 'triste', 'surpreso', 'determinado'],
	bento: ['sorriso', 'bravo', 'triste', 'surpreso', 'determinado'],
	tomas: ['sorriso', 'bravo', 'triste', 'surpreso'],
	nina: ['sorriso', 'bravo', 'triste', 'surpreso'],
	aurelio: ['sorriso', 'bravo', 'triste', 'surpreso'],
	lys: ['sorriso', 'bravo', 'triste', 'surpreso'],
	bram: ['sorriso', 'bravo', 'triste', 'surpreso'],
	seraphine: ['sorriso', 'triste', 'surpreso'],
	elara: ['sorriso', 'triste', 'surpreso', 'determinado', 'desperta'],
	odo: ['sorriso', 'surpreso', 'triste'],
	vharos: ['sorriso', 'surpreso'],
	celine: ['sorriso'],
	gaspar: ['sorriso'],
	rainha: ['sorriso', 'triste'],
	reva: ['sorriso', 'surpreso'],
	chefe_bandido: ['bravo']
};

export function retratoSrc(id: string, estado?: string): string {
	if (estado && estado !== 'neutro' && estadosArte[id]?.includes(estado)) return `${ART}/retratos/${id}_${estado}.png`;
	return `${ART}/retratos/${id}.png`;
}

export const resultadoNome: Record<string, string> = { sucesso: 'Sucesso', parcial: 'Sucesso com custo', falha: 'Falha' };
