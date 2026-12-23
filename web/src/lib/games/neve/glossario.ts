// The game's own words, each explained in a sentence or two. A dotted word on a screen opens its
// entry (partes/Termo.svelte), and "Como jogar" lists them all.
export const glossario = {
	brasa: ['Brasa', 'Gaste depois de rolar: 1 Brasa faz dar certo 1 slot que falhou. Volta dormindo na estalagem, junto a um fogo ou perto de um aliado.'],
	faisca: ['Faísca', 'O consolo do azar: uma rolagem que termina com algum slot falho dá 1 Faísca. Quatro Faíscas viram 1 Brasa. Defender também dá uma, a quem foi atacado há pouco.'],
	slot: ['Slot', 'Cada bolinha de uma rolagem. O atributo é a chance de cada uma dar certo, e quanto mais acertos, melhor o resultado.'],
	perfeito: ['Perfeito', 'Todos os slots deram certo: um quarto a mais de dano e o efeito extra da habilidade.'],
	dano: ['Dano por acertos', 'Os números são o resultado com 1 slot certo, com 2, e assim por diante. O último é o Perfeito.'],
	vela: ['Vela', 'Quem cai numa luta levanta depois dela, e isso gasta 1 Vela da comitiva. Sem Velas, a comitiva perde dias se recuperando.'],
	ouro: ['Ouro', 'A bolsa é da comitiva toda. Serve nas vilas: cama, sopa, mercado, capela e forja.'],
	pressagio: ['Presságio', 'Um mau sinal que acorda em dia marcado, atrapalha a comitiva inteira e põe uma criatura forte atrás de vocês. Vencer a criatura desfaz o efeito.'],
	marco: ['Marco', 'Um lugar que a última Comitiva deixou. Cada um dá uma bênção, e todos ajudam na luta final.'],
	passo: ['Passo', 'O quanto cada herói anda num dia. Estrada e campo custam 1. Floresta, charco, encosta e neve funda custam 2.'],
	marcha: ['Marcha forçada', 'Um teste de Vigor com 2 slots, uma vez por dia: cada acerto dá 1 passo. Sem nenhum acerto, o herói perde 3 de vida.'],
	forca: ['Força', 'A chance de cada slot com espadas, machados e malhos.'],
	destreza: ['Destreza', 'A chance de cada slot com arcos, fundas, lanças e adagas.'],
	arcano: ['Arcano', 'A chance de cada slot com cajados, varinhas e livros.'],
	devocao: ['Devoção', 'A chance de cada slot com sinetas, bordões e turíbulos, no ataque e na cura.'],
	vigor: ['Vigor', 'Ajuda em testes de resistência, como a marcha forçada e muitos acontecimentos da estrada.'],
	presteza: ['Presteza', 'Quem tem mais age primeiro na rodada. Também ajuda a fugir e a emboscar.'],
	armadura: ['Armadura e Resistência', 'Quanto se tira de cada golpe. A Armadura vale contra armas, a Resistência contra magia.']
} as const satisfies Record<string, readonly [string, string]>;
/** What every Presságio brings, said where one wakes. */
export const CACADA = 'Uma criatura forte vem atrás de vocês. Vencê-la desfaz isso.';
export type Termo = keyof typeof glossario;
export const attrTerms: Termo[] = ['forca', 'destreza', 'arcano', 'devocao', 'vigor', 'presteza'];
