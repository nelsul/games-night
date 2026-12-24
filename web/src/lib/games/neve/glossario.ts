// The game's own words, each explained in a sentence or two. A dotted word on a screen opens its
// entry (partes/Termo.svelte), and "Como jogar" lists them all.
import { statusDef } from './dados';

export const glossario = {
	brasa: ['Brasa', 'Gaste depois de rolar: 1 Brasa faz dar certo 1 slot que falhou. Volta dormindo na estalagem, junto a um fogo ou perto de um aliado.'],
	faisca: ['Faísca', 'O consolo do azar: uma rolagem que termina com algum slot falho dá 1 Faísca. Quatro Faíscas viram 1 Brasa. Defender também dá uma, a quem foi atacado há pouco.'],
	slot: ['Slot', 'Cada bolinha de uma rolagem. O atributo é a chance de cada uma dar certo, e quanto mais acertos, melhor o resultado.'],
	perfeito: ['Perfeito', 'Todos os slots deram certo: um quarto a mais de dano e o efeito extra da habilidade.'],
	dano: ['Dano por acertos', 'Os números são o resultado com 1 slot certo, com 2, e assim por diante. O último é o Perfeito.'],
	vela: ['Vela', 'Quem cai numa luta levanta depois dela, e isso gasta 1 Vela da comitiva. Sem Velas, a comitiva perde dias se recuperando.'],
	ouro: ['Ouro', 'A bolsa é da comitiva toda. Serve nas vilas: cama, sopa, mercado, capela, conserto e forja.'],
	gelo: ['O gelo', 'Desce do norte um pouco a cada noite. Vila que ele alcança congela, a não ser que vocês a defendam. Quando chegar a Trigal-de-Baixo, a jornada acaba.'],
	desgaste: ['Desgaste', 'Arma, escudo e traje gastam com o uso. O que quebra não some, mas para de funcionar. Um ferreiro conserta tudo; o Kit de Reparo, metade.'],
	fileira: ['Fileiras', 'Golpes de perto só alcançam a fileira da frente do inimigo, e só de quem está na frente. Lança alcança uma a mais; tiro e magia, qualquer uma.'],
	oficio: ['Ofício', 'Cada classe tem as suas armas. Com as outras, cada slot tem 10% a menos.'],
	pista: ['Pista', 'O que os marcos contam sobre quem a Invernia foi. Com 5, a jornada pode acabar de outro jeito.'],
	pressagio: ['Presságio', 'Um mau sinal que aparece em dia marcado, atrapalha a comitiva inteira e põe uma criatura forte atrás de vocês. Vencer a criatura desfaz o efeito.'],
	marco: ['Marco', 'Um lugar por onde os Cinco passaram, há sessenta anos. Cada um dá uma bênção e uma pista, e todos ajudam na luta final.'],
	passo: ['Passo', 'O quanto cada herói anda no seu turno. Estrada e campo custam 1. Floresta, charco, encosta e neve funda custam 2.'],
	marcha: ['Marcha forçada', 'Uma das ações do turno, quando os passos acabam. Teste de Vigor com 2 slots: cada acerto dá 1 passo. Sem nenhum acerto, o herói perde 3 de vida.'],
	forca: ['Força', 'A chance de cada slot com espadas, machados e malhos.'],
	destreza: ['Destreza', 'A chance de cada slot com arcos, bestas, fundas, lanças e adagas.'],
	arcano: ['Arcano', 'A chance de cada slot com cajados, varinhas e livros.'],
	devocao: ['Devoção', 'A chance de cada slot com sinetas, bordões e instrumentos, no ataque e na cura.'],
	vigor: ['Vigor', 'Ajuda em testes de resistência, como a marcha forçada e muitos acontecimentos da estrada.'],
	presteza: ['Presteza', 'Quem tem mais age primeiro, na luta e na estrada. Também ajuda a fugir.'],
	armadura: ['Armadura e Resistência', 'Quanto se tira de cada golpe. A Armadura vale contra armas, a Resistência contra magia.']
} as const satisfies Record<string, readonly [string, string]>;
/** What every Presságio brings, said where one wakes. */
export const CACADA = 'Uma criatura forte vem atrás de vocês. Vencê-la desfaz isso.';
export type Termo = keyof typeof glossario;
/** What a word means: one of the glossary, or a status ("estado:exposto"). */
export type Palavra = Termo | `estado:${string}`;
export function explica(word: Palavra): readonly [string, string] {
	if (!word.startsWith('estado:')) return glossario[word as Termo];
	const s = statusDef(word.slice(7));
	return [s.name, s.text];
}
export const attrTerms: Termo[] = ['forca', 'destreza', 'arcano', 'devocao', 'vigor', 'presteza'];
