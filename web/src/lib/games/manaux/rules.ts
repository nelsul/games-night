// The rules of Banco Manaux as people read them: on the game page (index.ts) and in
// the "Regras" sheet during a match. Every number here matches api/games/manaux.

export const synopsis =
	'Compre Manaus bairro a bairro. Cada pessoa escolhe um bicho ou personagem da região e dá voltas num tabuleiro de 40 casas, comprando bairros, barcos e institutos de tecnologia, construindo puxadinhos até prédios e cobrando aluguel de quem passa. O rio muda o jogo a cada três rodadas, e quem fica para trás tem como dar a volta por cima: ganha mais ao passar pelo Encontro das Águas, escolhe entre duas cartas, paga metade do aluguel ao primeiro colocado e guarda cartas para usar na hora certa. Ganha quem tiver o maior patrimônio no fim das rodadas.';

export interface RuleSection {
	title: string;
	items: string[];
}

export const rules: RuleSection[] = [
	{
		title: 'Começo',
		items: [
			'De 2 a 6 pessoas. Quem criou a sala escolhe a duração: 12, 20 ou 30 rodadas. Numa rodada, cada pessoa joga uma vez.',
			'Cada pessoa escolhe um personagem (não pode repetir) e começa com R$ 1,5 milhão no Encontro das Águas. Quem abre as rodadas é sorteado.',
			'Na partida de 12 rodadas, abrir é vantagem, então quem joga depois começa com mais: R$ 50 mil a mais por posição na ordem. O primeiro começa com R$ 1,5 milhão, o segundo com R$ 1,55 milhão, o terceiro com R$ 1,6 milhão, e assim por diante.'
		]
	},
	{
		title: 'Sua vez',
		items: [
			'Jogue os dois dados e ande o total. Tirou dois números iguais (dupla)? Depois de resolver a casa, jogue de novo. Na terceira dupla seguida você vai direto para a Djalma Batista.',
			'Passou pelo Encontro das Águas (ou parou nele)? Receba R$ 200 mil, ou R$ 300 mil se você estiver na metade de baixo do ranking.',
			'Antes de jogar os dados e depois de andar, você pode construir, vender construções, hipotecar, tirar da hipoteca, propor trocas e usar cartas guardadas. Quando terminar, toque em Encerrar a vez. Decidindo se compra um espaço, dá para vender, hipotecar ou abrir o cofrinho para juntar o dinheiro.'
		]
	},
	{
		title: 'Antes de jogar os dados: Tigrinho e Cofrinho',
		items: [
			'Tigrinho: uma vez por vez, antes de jogar os dados, aposte de R$ 10 mil até 10% do seu patrimônio e jogue três dados (eles não andam com o peão). Sempre que ganha, a aposta volta junto: três 6 dão +10 vezes a aposta, três iguais +5 vezes, dois iguais +70%. Tudo diferente: perde a aposta para o banco. A chance de ganhar alguma coisa é de 44%, mas a casa sempre ganha no fim: em média, cada aposta perde uns 10%.',
			'Cofrinho CDB: antes de jogar os dados, guarde a partir de R$ 10 mil. O cofrinho rende 2% no começo de cada vez sua, mas todo depósito trava o cofrinho inteiro (até o que já estava lá) por 2 vezes suas: ele libera no começo da sua segunda vez depois do depósito. Liberado, dá para resgatar tudo ou metade na sua vez (antes ou depois dos dados, ou para pagar uma dívida). Travado, ele só abre para pagar uma dívida, e o banco fica com 10% como multa. O cofrinho conta no patrimônio e, numa falência, vai para quem você devia.'
		]
	},
	{
		title: 'Bairros, barcos e institutos',
		items: [
			'Caiu num espaço sem dono? Compre pelo preço ou deixe com o banco: aí ninguém compra agora, e quem cair ali depois tem a mesma escolha.',
			'Caiu num espaço de outra pessoa? Pague o aluguel mostrado na casa. Espaço hipotecado não cobra aluguel. Aluguel social: o último colocado paga só metade ao primeiro, e o histórico avisa.',
			'Os 22 bairros estão em 8 grupos de cores, do mais barato (Leste) ao mais caro (Luxo). Com todos os bairros de um grupo, o aluguel do terreno dobra e você pode construir.',
			'Barcos (Balsa, Recreio, Catraia) e o Aeroporto custam R$ 200 mil. O aluguel é R$ 25 mil, 50 mil, 100 mil ou 200 mil conforme você tenha 1, 2, 3 ou 4 transportes.',
			'Institutos de tecnologia (Instituto Sídio e Instituto Eldourado) custam R$ 150 mil. O aluguel é R$ 4 mil por ponto dos dados, ou R$ 10 mil por ponto se você tiver os dois. Lei de Informática: sempre que alguém tira uma carta do Edital de P&D, o dono de cada instituto que não está hipotecado recebe R$ 50 mil.'
		]
	},
	{
		title: 'Construções',
		items: [
			'Em cada bairro de um grupo completo dá para construir 4 níveis: puxadinho, casa, sobrado e prédio. Cada nível custa o valor de construção do grupo (de R$ 50 mil no Leste a R$ 200 mil no Luxo) e o aluguel sobe bastante.',
			'Construa por igual: um bairro só ganha mais um nível quando os outros do grupo estão no mesmo nível. Nenhum bairro do grupo pode estar hipotecado.',
			'Vender uma construção devolve metade do que você pagou por ela; venda sempre onde tem mais. Construa antes de jogar os dados ou no fim da sua vez.'
		]
	},
	{
		title: 'O rio e o IPCA',
		items: [
			'As rodadas 1 a 3 são de cheia, 4 a 6 de vazante, e assim por diante. A carta “Chuva das três da tarde” vira o rio na hora.',
			'Na cheia, os bairros da beira-rio (Educandos, Centro, Compensa, São Raimundo, Tarumã e Ponta Negra) cobram metade do aluguel, e os barcos cobram o dobro.',
			'Na vazante, a praia aparece: a beira-rio cobra o dobro e os barcos cobram metade. O Aeroporto não muda.',
			'IPCA de Manaus: a cada 4 rodadas (no começo das rodadas 5, 9, 13...), os aluguéis, o dinheiro das cartas e a Lei de Informática sobem 25% sobre o que já valiam. Os preços de compra e de construção, o dinheiro do Encontro das Águas e a fiança da Djalma Batista não mudam: quanto mais a partida avança, mais pesa o aluguel.'
		]
	},
	{
		title: 'Casas especiais',
		items: [
			'IPTU: pague 10% de tudo o que você tem (dinheiro, cofrinho, espaços e construções), no mínimo R$ 10 mil. Quem tem mais paga mais.',
			'Banho no Igarapé: todo imposto, multa e carta que manda pagar vai para o Fundo do Igarapé. Quem para aqui leva o fundo inteiro.',
			'Zona Franca: até o fim da sua vez, construir custa metade. Se você ainda não tem nenhum grupo completo, recebe também R$ 100 mil de incentivo.',
			'Pegou o ônibus errado: vá direto para a Djalma Batista, sem passar pelo Encontro das Águas.',
			'Djalma Batista: quem só passa por ela não sofre nada. Quem está preso pode pagar R$ 50 mil antes de jogar, usar o Habeas corpus, ou tentar tirar uma dupla (até 3 vezes; na terceira falha paga R$ 50 mil e anda). Preso também recebe aluguel.'
		]
	},
	{
		title: 'Cartas',
		items: [
			'Há três montes: Notícia do Porto (acontecimentos que mexem com você e com o rio), Conversa de Feira (dinheiro do dia a dia) e Edital de P&D (dinheiro de tecnologia). O que cada carta faz está na aba Cartas.',
			'Cartas marcadas “guarde” vão para a sua mão: Catraia expressa, Embargo da prefeitura, Habeas corpus e Promoção da Zona Franca. Use quando quiser, na sua vez. Só um Embargo vale por vez.',
			'Quando uma carta manda outras pessoas te pagarem, quem não tiver o valor paga o que tiver.'
		]
	},
	{
		title: 'Dar a volta por cima',
		items: [
			'O ranking é pelo patrimônio (dinheiro + cofrinho + espaços pelo preço, metade se hipotecado + o que você pagou pelas construções). A metade de baixo do ranking (o último com 2 ou 3 pessoas, os dois últimos com 4 ou 5, os três últimos com 6) tem ajudas. Empate não conta: com todo mundo igual, no começo das partidas de 20 e 30 rodadas, ninguém está atrás. Na de 12, quem joga primeiro já começa atrás e com as ajudas.',
			'Recebe R$ 300 mil em vez de R$ 200 mil ao passar pelo Encontro das Águas.',
			'Ao cair numa casa de carta, vê duas cartas e escolhe uma (a outra volta para o fim do monte).',
			'O Hackathon paga mais para quem está atrás, a Incubadora paga mais para quem ainda não tem grupo completo, e o Mutirão junta dinheiro para quem tem menos na mão.',
			'Aluguel social: o último colocado paga só metade do aluguel quando cai num espaço do primeiro colocado (se houver empate no primeiro ou no último lugar, não vale).',
			'Estratégia: um espaço que ninguém quis continua à venda, então dá para voltar nele depois com mais dinheiro; o Embargo trava o grupo mais caro do líder por uma rodada; e uma boa troca pode fechar um grupo que muda a partida.'
		]
	},
	{
		title: 'Dívida, trocas e fim',
		items: [
			'Se você deve mais do que tem, a partida espera: resgate o cofrinho, venda construções, hipoteque (recebe metade do preço; para tirar da hipoteca paga metade mais 10%) ou negocie, e então pague. Devendo, você só negocia para levantar dinheiro: não dá dinheiro, recebe algum dinheiro e pelo menos metade do preço de cada espaço não hipotecado que entrega. Só quando nada disso cobre a dívida, declare falência: suas construções voltam ao banco pela metade e tudo o que sobra vai para quem você devia (ou para o fundo). Você sai da partida e fica assistindo.',
			'Trocas: qualquer pessoa pode propor a qualquer momento uma troca de espaços e dinheiro com outra. Só uma proposta por vez na mesa; espaços de um grupo com construções não podem ser trocados.',
			'A partida acaba no fim da última rodada (ou quando só sobra uma pessoa). Ganha quem tiver o maior patrimônio; no empate, quem tiver mais dinheiro.',
			'Alguém sumiu? Não há relógio, mas depois de um minuto sem nenhuma jogada o host pode jogar por quem a mesa está esperando, com um botão no painel. O jogo escolhe o personagem, recusa a troca parada, ou joga a vez como um bot jogaria (paga dívidas, compra e constrói), sem apostar, guardar no cofrinho nem propor trocas. Quando a pessoa voltar, é só jogar.',
			'O host pode terminar a partida a qualquer momento, no menu da partida: ganha quem tiver o maior patrimônio naquela hora, e a partida não conta para o ranking. Também dá para cancelar a partida e voltar para a sala sem vencedor.'
		]
	}
];
