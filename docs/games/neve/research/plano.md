# Antes da Neve: plano da nova jornada

> Versão 12, de 23/12/2026. **O plano inteiro entrou no jogo**, menos a música gravada, que fica para depois (o Nelson decidiu em 23/12/2026). O que o jogo é hoje está em [rules.md](../rules.md) e [graficos.md](../graficos.md); este arquivo fica como registro de como se chegou lá, com o que mudou no caminho em [O que entrou, e o que mudou](#o-que-entrou-e-o-que-mudou). Gasto até aqui: R$ 345,74 (R$ 7,43 na opção B, R$ 14,85 no Bento em 3D, R$ 40,14 nas peças trocáveis e no lobo, R$ 14,98 no teste do molde com pintura, R$ 9,40 na primeira etapa dele, R$ 4,27 nos dois personagens prontos, R$ 10,09 no visual novo, R$ 25,13 nas primeiras armaduras e armas dele e R$ 219,45 no elenco inteiro). O que está marcado **[decidir]** espera o Nelson.
>
> Custos em reais, a R$ 5,66 por dólar (PTAX de 22/12/2026). Os serviços cobram em dólar: o valor final muda com a cotação e com IOF e taxas do cartão, que não estão na conta.

## O que existe hoje e o que muda

| # | Pedido | Hoje | Depois |
|---|---|---|---|
| 1 | Criar personagens | 6 heróis fixos, pintados de corpo inteiro em 8 poses | Criador por peças, com 5 raças |
| 2 | Classes | Cada herói tem a sua habilidade | 6 classes, separadas da aparência |
| 3 | Tipos de item | 28 armas; 1 machado, 1 lança, 1 besta, nenhum escudo de mão | 8 tipos com regra própria, todos visíveis no corpo |
| 4 | Drops e durabilidade | Sorteio depois da luta; item é só um nome, sem estado | Cada item é um objeto com durabilidade; o inimigo deixa o que usava |
| 5 | Trilha dos especiais | Os 3 guardiões e os 5 Presságios dividem uma faixa | Uma faixa por chefe |
| 6 | Música com IA | Tudo sintetizado no navegador | Chefes em áudio gravado, o resto continua |
| 7 | Lore | Jornada calma até o Sino | Feiticeira, guerra contra o gelo, segredo por trás |
| 8 | Turnos | Só a luta; no mapa todos andam ao mesmo tempo | Mapa também em turnos |
| 9 | Armas especiais | Mesma animação das outras | Animação própria |
| 10, 11 | UI, celular e desktop | Feita primeiro para celular; oito telas e partes já se ajustam ao desktop | As duas desenhadas desde o começo |

## 1. Criador de personagens

### Quatro caminhos

| | A. IA pinta cada personagem na hora | B. Peças pintadas uma vez, dobradas pelo jogo | C. Personagens 3D | D. Molde em 3D, pintura por cima |
|---|---|---|---|---|
| Custo inicial | baixo | **R$ 31 a 94** | R$ 801 a 1.602 com as criaturas (medido no teste das peças) | **R$ 118 a 355** (preços medidos, dois corpos) |
| Custo por personagem | **~R$ 1,85 a 2,40, para sempre** | **zero** | zero | zero |
| Trocar de armadura | repinta: ~R$ 2,40 cada vez | na hora | na hora | na hora |
| Arma certa na mão | só por família | sim | sim | sim |
| Combina com a arte atual | sim | **não: reprovou na comparação** | quase: o Nelson acha a pintura mais bonita | **sim: ganhou 5 das 8 poses na comparação** |
| Risco | personagem sai errado, espera, moderação | parecer boneco articulado | perder a cara do jogo; peso no celular | cada pose nova pede pintar todas as roupas |

**Situação em 23/12/2026:** a opção B foi testada e **recusada pelo Nelson**: ao lado da arte atual, a diferença de qualidade é enorme. A opção C passou nos testes, mas o Nelson acha a pintura mais bonita. A opção D, ideia dele, foi testada e **aprovada em 23/12/2026**. No mesmo dia o Nelson pediu para testar um visual inteiramente novo, em 3D simples com poses-chave: o resultado e a comparação de tudo estão em [O visual novo](#o-visual-novo-3d-simples-em-poses-chave-ideia-do-nelson-aprovada-em-23122026).

A opção A tem um problema de contrato: os termos da API do Gemini proíbem usá-la dentro de um site dirigido a menores de 18 anos ou que eles provavelmente acessem. (O Vel Aster chama o Gemini ao vivo: vale conferir esse ponto lá também.)

### Conta da opção B

Preços do Nano Banana 3, por imagem: R$ 0,19 (1K), R$ 0,29 (2K), R$ 0,64 (4K).

| Peças | Imagens | Uma tentativa |
|---|---|---|
| Corpos: 2 silhuetas × 2 portes | 4 em 4K | R$ 2,56 |
| Traços das 5 raças | 5 | R$ 1,43 |
| 24 cabelos, frente e costas | 12 | R$ 3,42 |
| Olhos (12), narizes (8), bocas (8), sobrancelhas e expressões | 8 | R$ 2,28 |
| Barbas, cicatrizes, óculos, brincos, chapéus, capas | 6 | R$ 1,71 |
| Mãos segurando cada tipo de arma | 2 | R$ 0,57 |
| 18 armaduras × 2 silhuetas | 36 | R$ 10,27 |
| 48 armas | 48 em 1K | R$ 9,13 |
| **Total** | **121** | **R$ 31,37** (até R$ 94,11 com 3 tentativas cada) |

O resto da arte nova (feiticeira, Nuno, cenas, ícones) soma R$ 12 a 37. **Arte toda: R$ 44 a 131.** O modo Batch do Gemini custa metade, para quem pode esperar até um dia.

São 368.640 combinações de raça, corpo, cabelo, olhos, nariz e boca, antes das cores. A altura é uma régua contínua, sem imagem nova.

### Raças (nomes provisórios), uma por canto do vale

| Raça | De onde | Aparência | Traço de jogo, pequeno |
|---|---|---|---|
| Valeiros | Campos de Trigal | humanos | +1 Brasa no começo |
| Galhados | Bosque de Cobre | orelhas pontudas, pequenos galhos | mata custa 1 passo |
| Brumeiros | Charneca | pele cinza-azulada, olhos grandes | veem 1 hexágono mais longe na bruma |
| Pedreiros | Serra | baixos, largos, marcas de pedra na pele | armadura gasta mais devagar |
| Penados | de passagem | penas no cabelo e nos braços | +5 de Presteza |

### O que mais muda
- O personagem fica salvo na conta e volta em outras partidas (tabela nova no schema do jogo). Nível e itens recomeçam a cada jornada.
- Botão **Sortear**, para quem não quer montar.
- A comitiva continua com três: sozinho você cria os três; em dois, um cria dois; em três, um cada. **[decidir]**
- Bento, Isolda, Coruja, Anselmo, Dália e Quim deixam de ser jogáveis e viram gente das vilas. A arte deles é aproveitada. **[decidir]**
- Inimigos humanoides são montados com as mesmas peças. Assim o que eles usam aparece neles, e é isso que cai.

### Opção B: o que foi testado e por que não serve

Protótipo em `prototipo/`: 7 raças, 6 olhos, 6 narizes, 6 bocas, 6 cabelos, 4 roupas em 2 silhuetas, 10 armas e 10 animações. Custou R$ 7,43 em 28 imagens.

**A comparação que decidiu** (à esquerda, montado por peças; à direita, o Bento de hoje):

![O print do Nelson: personagem por peças ao lado do Bento](plano-imagens/b-comparacao-do-nelson.png)

O que está pior no da esquerda:
- sobras brancas nas mãos e no pescoço, e manchas no ombro, vindas do recorte;
- trocar o tom tinge a roupa inteira, até as botas;
- traço mais grosso e duro, e a cor chapada, sem a luz suave da pintura;
- o corpo dobra, mas a luz e as dobras do tecido não mudam com a pose.

Os três primeiros têm conserto. O último é do método: só uma pintura nova por pose resolve, e é isso que a arte atual faz.

**Os outros prints**

| | |
|---|---|
| ![Couro, ao lado do Bento](plano-imagens/b-1-ao-lado-do-bento.jpg) Couro, ao lado do Bento | ![Machado e placas](plano-imagens/b-2-machado-e-placas.jpg) Machado e armadura de placas |
| ![Espada de Brasa](plano-imagens/b-3-espada-de-brasa.jpg) Especial: Espada de Brasa | ![Machado de Gelo](plano-imagens/b-4-machado-de-gelo.jpg) Especial: Machado de Gelo |
| ![Arco da Lua](plano-imagens/b-5-arco-da-lua.jpg) Especial: Arco da Lua | ![Cajado do Sol](plano-imagens/b-6-cajado-do-sol.jpg) Especial: Cajado do Sol |

![Rostos, raças e expressões](plano-imagens/b-7-rostos.jpg)

**O que se aproveita:** os rostos, olhos e bocas pintados podem virar a textura do rosto em 3D, e as animações servem de roteiro.

### Opção C: personagens em 3D com qualidade

**De onde vêm os modelos**

| Caminho | Qualidade | Serve para o criador? | Custo |
|---|---|---|---|
| VRoid Studio | feito para estilo anime; não cheguei a comparar | **não**: os termos proíbem usar as peças em aplicativo de criação de avatar que combine malhas, sem licença à parte | grátis |
| Pacotes livres (Quaternius, CC0) | boa, mas com cara de jogo ocidental, não de anime | sim, já vêm em peças, com 20 cabelos e 12 roupas | R$ 0 a 113 por pacote |
| **IA que transforma pintura em 3D (Tripo, Meshy, Rodin)** | parte da **nossa** arte; não achei avaliação confiável de rosto e cabelo de anime | sim, com trabalho de separar e ajustar as peças | ver abaixo |
| Artista 3D contratado | a mais segura | sim | não pesquisei |

**Recomendado: IA a partir da nossa arte, com acabamento nosso.** O que faz a diferença entre "3D de IA" e bonito:

1. **Pintar de todos os lados.** O Nano Banana 3 pinta o personagem de frente, de lado e de costas, na mesma pose neutra. A IA de 3D aceita várias vistas.
2. **Rosto plano, pintado.** Rosto é onde IA de 3D mais erra. A cabeça fica lisa, e olhos, nariz e boca são pintura do Gemini sobre ela. Assim também mudam de expressão e de cor.
3. **Malha refeita** com poucos polígonos bem distribuídos, para o cotovelo e o joelho dobrarem limpos.
4. **Luz de desenho:** duas ou três faixas de tom em vez de sombra realista, contorno fino colorido e sombra do rosto controlada. É isto que faz o 3D parecer pintado.
5. **Animações prontas e livres** (Quaternius, CC0, mais de 120), ajustadas para o ritmo de anime: menos quadros, poses mais seguradas.
6. **Tudo na mesma técnica.** Herói em 3D ao lado de lobo pintado repete o problema da opção B. As 31 criaturas teriam de virar 3D também.

**Conta** (preços do Tripo por modelo, mais as vistas pintadas no Gemini)

| Peças | Quantas | Uma tentativa |
|---|---|---|
| Corpos (2) e roupas (9 em 2 silhuetas) | 20 | R$ 158 |
| Cabelos | 12 | R$ 54 |
| Armas, escudos, capas e traços de raça | 35 | R$ 149 |
| As 31 criaturas de hoje e a feiticeira em 3 fases | 34 | R$ 241 |
| Vistas pintadas para cada uma | 101 | R$ 65 |
| **Total** | **101** | **R$ 667** (R$ 1.333 com duas tentativas) |

Só os heróis, sem as criaturas: R$ 404 a 808. É bem mais que os R$ 31 a 94 da opção B.

### O teste do Bento em 3D: feito em 23/12/2026

Página: `prototipo3d/pagina/`. Gastou **R$ 14,85** dos R$ 30: R$ 2,11 no Gemini e R$ 12,74 no Tripo (225 créditos).

Nos prints com dois Bentos, o da esquerda é 3D e o da direita é o pintado de hoje.

![Em guarda](plano-imagens/c-1-em-guarda.jpg)

![Armando o golpe](plano-imagens/c-3-armando.jpg)

![O golpe](plano-imagens/c-2-golpe.jpg)

![A defesa](plano-imagens/c-6-defesa.jpg)

![Apanhando](plano-imagens/c-7-apanhando.jpg)

![A vitória](plano-imagens/c-8-vitoria.jpg)

![O rosto de perto, com quatro expressões](plano-imagens/c-4-rosto-de-perto.jpg)

![De todos os lados](plano-imagens/c-5-de-todos-os-lados.jpg)

**Como foi feito**
1. O Nano Banana 3 pintou o Bento de frente, lados e costas, e depois quatro expressões na mesma cabeça: decidido, grito, dor e sorriso.
2. O Tripo (modelo P2) devolveu uma malha limpa, de cerca de 23.400 triângulos, e o esqueleto com dedos.
3. A textura do Tripo veio borrada. **As nossas vistas foram projetadas de volta na malha**: é o que trouxe o traço, a costura e as sardas.
4. Luz em dois tons, contorno e rosto sem sombra projetada, em código.
5. As poses de combate são nossas. Das animações do Tripo, só a caminhada foi aproveitada.

**O que ainda perde para o pintado**
- o cabelo tem pontas mais tímidas e pequenos calombos no topo;
- a costura da túnica fica torta e fraca, e o laço da gola vira um rabisco;
- de perfil há borrões pequenos no nariz e na boca, e pontos soltos no cabelo;
- a manga estica na axila quando ele levanta o braço;
- as dobras da roupa são fixas: não mudam com a pose.

**O que ficou por provar** (trocar peças, uma criatura, o celular): ver o teste seguinte.

### Como os personagens são examinados

Você girou o Bento e viu que ele segurava o escudo de um jeito que não faz sentido. Eu só tinha olhado de frente. Agora nada em 3D é mostrado sem passar por três exames:

1. **Medidas.** Um inspetor roda sozinho em 20 segundos, com a túnica, a armadura e o lobo ao mesmo tempo, põe o personagem em cada quadro de cada movimento (60 por segundo) e faz 42 medidas no herói e 23 no lobo: pulso quebrado, dedos longe do cabo, escudo dentro do corpo, pé que desliza, junta que salta, golpe com a chapa da lâmina, rosto tapado, defesa que não cobre, movimento que mal se distingue da guarda.
2. **Fotos.** Ele fotografa cada movimento de quatro lados, as mãos de perto e o rosto, e circula em vermelho onde uma medida falhou. Eu olho todas.
3. **Um olhar de fora.** Um revisor recebe só as fotos e a pintura original, sem saber o que foi feito.

| | Antes | Depois |
|---|---|---|
| Medidas reprovadas | 18 | 0 |
| Dedos até a alça do escudo | não havia alça | 2,8 cm do centro dela |
| Antebraço torcido | 312° | 73° |
| Maior salto de uma junta entre dois quadros | 160° | 5° |
| Pé que desliza no chão | 72 cm | 3,7 cm |

O seu print ao lado do Bento de agora, e a mão do escudo vista de seis lados:

![O escudo do mesmo lado, antes e depois](plano-imagens/c-escudo-antes-e-depois.jpg)

![A mão do escudo, antes](plano-imagens/c-inspetor-antes-escudo.jpg)

![A mão do escudo, depois](plano-imagens/c-inspetor-depois-escudo.jpg)

As medidas não bastam sozinhas. Com zero erros nelas, os dois revisores ainda reprovaram a atuação: a defesa não parecia defesa, ele apanhava sem mexer os pés, a vitória era dura. Foi tudo refeito, e três medidas novas e duas mais exigentes passaram a cobrar parte disso. O que os revisores apontaram na pintura (costura, laço, perfil) continua na lista acima.

Quando um erro passar pelo inspetor, o conserto são duas coisas: o erro, e uma medida que o teria pego. Como rodar: `prototipo3d/README.md`.

### O teste das peças trocáveis e do lobo: feito em 23/12/2026

Página: `prototipo3d/pagina/`. Gastou **R$ 40,14** dos R$ 60: R$ 5,61 no Gemini e R$ 34,53 no Tripo (610 créditos). Nenhum modelo 3D precisou ser pedido de novo; o lobo levou três pinturas a mais, uma de pelo e duas de expressão.

![Oito combinações do mesmo corpo](plano-imagens/d-0-combinacoes.jpg)

![A armadura e o lobo, em guarda](plano-imagens/d-1-armadura-e-lobo.jpg)

![O golpe](plano-imagens/d-2-golpe-no-lobo.jpg)

![O bote](plano-imagens/d-4-bote.jpg)

![A mordida no escudo](plano-imagens/d-3-mordida-no-escudo.jpg)

![A mesma cena, pintada, como é no jogo hoje](plano-imagens/d-7-pintado-hoje.jpg)

![A vitória](plano-imagens/d-6-vitoria.jpg)

![O rosto do lobo, de todos os lados](plano-imagens/d-8-rosto-do-lobo.jpg)

**As duas perguntas**
- **Dá para trocar roupa e cabelo no mesmo corpo? Sim.** Duas roupas, dois cabelos (e careca) e cinco cores de cabelo usam o mesmo esqueleto, as mesmas mãos, a mesma cabeça e as mesmas animações. Nenhuma pose foi refeita para a armadura.
- **Uma criatura passa pelo mesmo caminho? Sim.** O lobo tem guarda, bote com mordida, golpe recebido, uivo e caminhada. Só a caminhada veio pronta do Tripo; o resto é nosso.

**Como as peças funcionam**
1. O Gemini pinta tudo a partir da mesma imagem: o mesmo busto careca, de cabelo curto e de rabo de cavalo; o mesmo corpo com outra roupa. Assim o rosto e as medidas não mudam.
2. O Tripo devolve cabelo, gola, ombreiras e mãos como pedaços soltos. É isso que deixa separar sem recortar.
3. A roupa nova é presa aos ossos do Bento. As placas de metal andam inteiras, sem dobrar; pano e couro dobram.
4. O rabo de cavalo tem ossos próprios e fica para trás no golpe. A sobrancelha acompanha a cor do cabelo.
5. O lobo foi pintado de boca entreaberta, e ganhou uma mandíbula que abre e fecha, presas e orelhas que deitam.
6. Ombreiras e joelheiras têm ossos próprios: acompanham só parte do movimento do braço e da perna, como placas de verdade.

**O que custa cada peça, medido**

| Peça | Pintura | 3D | Total |
|---|---|---|---|
| Roupa completa | R$ 0,65 | R$ 7,64 | **R$ 8,29** |
| Cabelo | R$ 0,65 | R$ 6,23 | **R$ 6,88** |
| Rosto com 5 expressões | R$ 1,05 | R$ 6,23 | **R$ 7,28** |
| Criatura de quatro patas | R$ 2,60 | R$ 8,21 | **R$ 10,81** |

**A conta refeita com esses números** (a de cima era estimativa)

| Peças | Quantas | Uma tentativa |
|---|---|---|
| Roupas (9 em 2 silhuetas) | 18 | R$ 149 |
| Cabelos | 12 | R$ 83 |
| Rostos com expressões | 4 | R$ 29 |
| Armas, escudos, capas e traços de raça (ainda estimado) | 35 | R$ 172 |
| As 31 criaturas e a feiticeira em 3 fases | 34 | R$ 368 |
| **Total** | **103** | **R$ 801** (R$ 1.602 com duas tentativas) |

A espada e o escudo do Bento saíram de uma pintura só, sem o Tripo, por R$ 0,20 cada. Se as armas simples seguirem esse caminho, a linha delas cai bastante.

**O que ainda perde para o pintado**
O último revisor, que viu só as telas do jogo, deu este veredito: **o herói está à altura do pintado, por pouco; o lobo ainda está abaixo.** Depois disso corrigi dois dos pontos dele, a ombreira na vitória e a cara do lobo ferido, e eles não voltaram a um revisor.
- **Lobo:** o pelo do pescoço tem riscos miúdos demais, as patas de trás quase não têm dedos, e a boca em guarda tem a borda irregular.
- **Cabelo curto:** contorno liso, com menos mechas do que o do Bento pintado.
- **Armadura:** na axila direita o pano abre quando o braço sobe.
- **Túnica:** a costura é fraca no peito, e o laço da gola parece um rabisco.

**O que ainda não foi provado**
- **Um celular de verdade.** Cada quadro desenha perto de 200 mil triângulos, e o herói com o lobo baixa cerca de 5 MB. Neste Mac um quadro em tela cheia leva cerca de 1 milésimo de segundo; falta abrir num telefone.
- **Outro corpo.** As roupas foram testadas num corpo só. Mulher, criança ou outra raça pede outra silhueta, e cada roupa teria de servir nela.
- **Criatura sem quatro patas.** Ave, aranha e fantasma pedem esqueleto e movimentos próprios.

### Opção D: molde em 3D, pintura por cima (ideia do Nelson, testada em 23/12/2026)

Referência: Super Mario Bros. Wonder. A Nintendo conta que o corpo do Mario aponta para onde ele corre e o rosto fica virado para quem joga, que o modelo é entortado para ficar bom daquele ângulo, e que certas expressões trocam o modelo por outro. O Guilty Gear Xrd usa só poses-chave, sem movimento calculado entre elas.

![O molde: a mesma pose, da câmera do jogo, separada por peça](plano-imagens/e-0-molde.jpg)

**Duas formas de misturar**

| | D1. O 3D aparece na tela, só em poses-chave | D2. O 3D é o molde, o que aparece é pintura |
|---|---|---|
| Resolve | defeitos entre uma pose e outra, movimento com cara de desenho | isso e o acabamento: pelo, costura, mechas |
| Não resolve | o acabamento continua sendo o do 3D | a peça tem de sair igual em todas as poses |
| Pose nova | de graça | pintar cada roupa naquela pose |
| Girar o personagem | sim | não |

*Recomendada: D2.* O 3D dá a pose, a câmera e o recorte de cada peça; o Gemini pinta cada peça naquela pose; o jogo empilha os desenhos. A opção B girava o mesmo desenho do braço, e por isso parecia boneco articulado. Aqui cada pose tem o seu desenho.

**Quantas artes:** peça × pose, e não peça × peça. A espada é uma camada separada e serve em qualquer roupa. Hoje cada herói já tem 16 poses pintadas, 8 por folha.

### O teste do molde: feito em 23/12/2026

Página: `prototipo-molde/pagina/`. Gastou **R$ 14,98** dos R$ 15, só no Gemini. Fez 3 roupas, 2 cabelos, 1 rosto, a espada e o escudo, em 8 poses. Cada peça foi pintada de três a cinco vezes, porque eu estava aprendendo e mudei as poses duas vezes; na última rodada, 7 das 7 folhas serviram e só uma pose foi repintada.

![Como é feito](plano-imagens/e-2-como-e-feito.jpg)

![Três roupas, oito poses, e o Bento de hoje embaixo](plano-imagens/e-1-as-8-poses.jpg)

![O golpe, com o casaco de mago](plano-imagens/e-3-golpe.jpg)

![A defesa, com a armadura](plano-imagens/e-4-defesa.jpg)

**As quatro perguntas**
1. **O Gemini respeita o contorno do molde?** Sim. A máscara da cabeça ficou, na mediana, a 1 a 4 milímetros do lugar, na escala do herói.
2. **A mesma roupa sai igual nas 8 poses?** Sim, porque as 8 são pintadas juntas, na mesma folha.
3. **As peças encaixam?** Sim. O inspetor montou 7 combinações completas e não achou furo entre peças nem sobra da máscara.
4. **Roupa nova precisa de modelo 3D?** Não. O casaco de mago foi pintado direto sobre o corpo de argila.

**O que aprendi no caminho**
- O molde tem de ser argila lisa. Pintado sobre o 3D com textura, o desenho copia as manchas dele.
- Um braço azul e o outro laranja. Onde os braços se cruzam, a argila lisa confundia, e a espada ia para a mão errada.
- A pose vale mais que a pintura. Comparei com o Bento de hoje três vezes, com revisores que não sabiam qual era qual. Com as primeiras poses, o de hoje ganhou 7 das 8. Com as segundas, ganhou as 8. Com as terceiras, **o novo ganhou 5, empatou 2 e perdeu 1**, sem mudar o jeito de pintar.
- Os revisores são a mesma IA que fez o trabalho, e pelo menos um percebeu que um dos dois vinha de 3D. A palavra final é do Nelson.

**Como fica no jogo:** o celular empilha as peças no começo da luta, em cerca de um décimo de segundo neste Mac, e entrega uma folha igual às que o jogo já usa. A página do teste roda com o código de animação do próprio jogo, sem mudança. Cada roupa pesa cerca de 350 KB e cada cabelo cerca de 65 KB.

**O que ficou errado no teste, e foi para a etapa seguinte:** o rabo de cavalo sumia em duas poses, o punho da espada saía virado no casaco de mago, o escudo não tinha correia e havia um rosto só.

### Primeira etapa: corpo de mulher, rostos e cabelos (23/12/2026)

Página: a mesma, agora com criador (corpo, rosto, pele, cabelo, cor, roupa, o que vai na mão, altura e **Sortear**). Gastou **R$ 9,40** dos R$ 12 previstos, só no Gemini.

![Oito pessoas montadas com as mesmas peças](plano-imagens/e-5-oito-pessoas.jpg)

![O criador](plano-imagens/e-6-criador.jpg)

**O que existe agora:** 2 corpos, 3 rostos (rapaz, moça, veterano), 5 tons de pele, 4 cabelos e a careca, 5 cores de cabelo, 3 roupas para cada corpo, espada e escudo.

**O que a etapa provou**
- **O corpo de mulher não precisou de modelo novo.** É o mesmo molde com outras medidas nos ossos. A altura, a cabeça e as mãos ficam no mesmo lugar, então rosto, cabelo e arma servem nos dois corpos. Só a roupa é pintada duas vezes. As primeiras pinturas pareciam um homem magro: a armadura vinha copiada da masculina. Refiz o molde com cintura e quadril mais marcados e pedi um peitoral próprio.
- **Cabelo não precisa de modelo 3D.** O cacheado e o solto foram pintados direto sobre a cabeça careca: uma folha, R$ 0,31, 8 poses.
- **Pele e cor de cabelo são tinta aplicada na hora**, sem pintura nova, inclusive a pele cinza-azulada dos Brumeiros.
- **A mão é uma camada à parte** e fecha por cima do que segura. O escudo ganhou alça curva e correia no antebraço.

**A conta, corrigida.** A anterior dizia R$ 98 a R$ 262 e estava errada: previa os dois corpos no 3D, mas contava cada roupa pintada uma vez só. São cerca de 24 poses por roupa e 8 por arma.

| Peças | Folhas | Uma tentativa |
|---|---|---|
| 18 roupas × 2 corpos | 108 | R$ 73 |
| 12 cabelos e 4 rostos | 48 | R$ 15 |
| 25 armas e escudos | 13 | R$ 9 |
| 10 capas e traços de raça | 30 | R$ 20 |
| Feiticeira em 3 fases | 3 | R$ 2 |
| Corpos em 3D para o molde | | R$ 0 |
| As 31 criaturas: já estão pintadas, com poses | 0 | R$ 0 |
| **Total** | **202** | **R$ 118** (R$ 355 com três tentativas) |

Nesta etapa gastei o dobro do que custariam só as folhas aproveitadas (21 pinturas, 11 no uso). Nesse ritmo a conta fica perto de **R$ 250**. Um terceiro corpo, para os Pedreiros, soma R$ 36 por tentativa. Com 12 roupas em vez de 18, o total cai R$ 24 por tentativa.

**Como ficou ao lado da arte de hoje.** Um revisor de fora (a mesma IA que fez o trabalho) olhou três vezes, e eu corrigi o que ele apontou entre uma e outra. Na última: **igual no tamanho em que se joga, ainda abaixo de perto**. Depois disso mexi mais uma vez na expressão da moça, no punho, na correia e na nuca, e ele não viu essa versão. A palavra final é do Nelson.

**O que ainda está errado**
- **De perto aparecem emendas:** uma fresta fina entre a nuca e a gola em duas ou três poses e bordas serrilhadas onde uma peça passa na frente da outra.
- **Mulher de armadura:** a cintura aparece, mas com a careca e o rosto do rapaz ainda parece um rapaz magro.
- **Túnica feminina:** resta uma sombra dura sob o peito em duas poses.
- **Punhos da túnica masculina:** o do golpe tem os dedos mal definidos.
- **Rebites da ombreira de trás** na armadura feminina viraram rabiscos em duas poses.
- **Careca:** lisa demais, sem volume.
- **Correia:** no golpe, em homens, o braço da frente a esconde quase toda.

**O que não foi provado**
- **Um celular de verdade.** Medi só neste Mac, com a tela no tamanho de telefone.
- **Outra arma na mão.** Arco, besta, cajado, lança e machado de duas mãos pedem cerca de 16 poses próprias, que ainda não existem no molde. É a próxima etapa.
- **Os Pedreiros**, baixos e largos, e os traços das raças: galhos, penas, marcas de pedra.

### E se os personagens fossem prontos, em vez de criados? (ideia do Nelson, testada em 23/12/2026) **[decidir]**

Cada personagem tem rosto, corpo, raça e classe fixos, e troca de traje, elmo, luvas, botas e arma. Quatro caminhos, com o mesmo arsenal (18 trajes, 8 elmos, 6 pares de luvas, 6 de botas, 25 armas):

| Caminho | Mínimo | Provável | Qualidade |
|---|---|---|---|
| 1. Criador por peças | R$ 142 | R$ 300 | igual ao jogo no tamanho em que se joga, abaixo de perto |
| 2. 10 prontos, todos vestem tudo | R$ 127 | R$ 265 | um pouco melhor |
| 3. 10 prontos, cada classe com o seu arsenal | R$ 88 | R$ 185 | igual à do 2 |
| **4. 10 prontos, pintados inteiros com cada traje da classe; o resto por cima** | **R$ 132** | **R$ 200** | **a melhor: testada abaixo** |

O caminho 4 foi refeito com os preços do teste. Nos outros, o provável é o ritmo de repintura da primeira etapa.

**O teste do caminho 4.** Uma feiticeira (Galhada, de cajado) e um cavaleiro (Pedreiro, largo e barbudo), dois trajes cada, com chapéu ou elmo, luvas e botas, nas 8 poses. Gastou **R$ 4,27** dos R$ 8 autorizados: 7 pinturas, as 7 aproveitadas de primeira. Página: a mesma, aba **Prontos**.

![Do jeito que foram pintados, e vestindo cada peça](plano-imagens/f-2-vestindo.jpg)

![Os dois, nas oito poses](plano-imagens/f-1-as-8-poses.jpg)

![Lutando juntos](plano-imagens/f-3-luta.jpg)

**O que o teste respondeu**
- **O rosto continua o mesmo de um traje para outro?** Sim. Era o maior risco. O primeiro traje vai como modelo para o segundo.
- **Elmo por cima do cabelo funciona?** Sim. O cabelo que sobraria acima do elmo é apagado, o que cai pelos ombros fica.
- **Luvas e botas separadas funcionam?** Sim. A bota entra por baixo da saia e por cima da calça.
- **Corpo de outra raça?** Sim, sem modelo novo: o Pedreiro é o mesmo molde com outras medidas.
- **Outra arma?** Sim, o cajado. Arma comprida e fina pede **uma pintura só** (R$ 0,30), girada em cada pose. As poses próprias do cajado foram feitas no molde, de graça.

**O que muda no jogo se for este o caminho**
- O jogador escolhe um personagem em vez de criar o seu, que era o pedido do tópico 1. Cor de cabelo e tom de pele poderiam ficar à escolha, sem pintura nova; não testei neles.
- Cada classe usa só as suas armaduras e armas.
- Inimigos humanos não aproveitam as peças: cada um é pintado como personagem.
- Um personagem novo, com 6 trajes e 3 conjuntos de elmo, luvas e botas em 16 poses, custa cerca de R$ 12. Um traje novo para um personagem, R$ 1,36.

**O que ficou errado.** Dois revisores (a mesma IA que fez o trabalho) olharam as folhas. Os dois puseram o desenho no nível do jogo e apontaram o recorte das peças como o defeito. Corrigi quase tudo o que listaram, mas eles não chegaram a ver a versão corrigida. Sobraram:
- no golpe, o punho da manopla do escudo cortado reto;
- na vitória, a luva da feiticeira lendo como uma bola;
- na armadura de placas, a barra de couro sob as placas some em quatro poses, e na defesa some a ponta da faixa da feiticeira. Esses dois são da pintura.

**O que o Nelson achou:** montar por cima causa problemas e fica inconsistente. Ele pediu para estudar cada combinação pintada inteira.

**Cada combinação pintada inteira.** É o desenho mais bonito e mais consistente possível em 2D, mas o número de combinações multiplica. Deixando variar só o traje, elmo sim ou não e três armas, são 36 aparências por personagem e 360 folhas ao todo: R$ 238 no mínimo, R$ 357 provável, 165 MB de imagens. Com tudo livre, passa de R$ 7.600.

### O visual novo: 3D simples em poses-chave (ideia do Nelson, aprovada em 23/12/2026)

Todo o jogo muda de cara: personagens 3D facetados, de livro ilustrado, com textura pintada, parados em poses-chave como no Mario Wonder, na frente de um cenário pintado. A foto dos dois modelos que o Nelson aprovou é a régua; poucos polígonos só onde não se perde nada.

![À esquerda de cada par, a foto aprovada; à direita, o modelo leve na luz do jogo](plano-imagens/g-1-foto-e-jogo.jpg)

![A luta](plano-imagens/g-3-mordida-no-escudo.jpg)

![Hoje e o visual novo](plano-imagens/g-7-hoje-e-novo.jpg)

| | |
|---|---|
| ![Em guarda](plano-imagens/g-2-em-guarda.jpg) Em guarda | ![Magia](plano-imagens/g-4-magia.jpg) Magia |
| ![Vitória](plano-imagens/g-5-vitoria.jpg) Vitória | ![As oito poses](plano-imagens/g-6-as-8-poses.jpg) As oito poses |

Página: `prototipo-poligonos/pagina/`. Gastou **R$ 10,09** dos R$ 15 previstos: R$ 1,60 no Gemini e R$ 8,49 no Tripo. (Uma pintura do lobo falhou no servidor do Gemini, erro 504. Se tiver sido cobrada, são mais R$ 0,65.)

**O que o teste respondeu**
- **Dá para deixar o modelo leve sem perder a foto?** Sim. De 1,95 milhão de triângulos para 16 mil, 122 vezes menos. Medidas na luz neutra, antes de eu pôr o tom de pôr do sol, as cores ficaram perto das da foto: verde 70/124/119 contra 58/121/120, vermelho 181/93/76 contra 180/85/73.
- **As mesmas poses servem para corpos diferentes?** Sim. As 8 de espada e as 8 de cajado já existiam; foram adaptadas por código para a cabeça grande e as pernas curtas.
- **Equipamento por cima fica consistente?** Sim, é a maior vantagem. Chapéu, elmo, espada, escudo e cajado são objetos na mesma luz, presos ao osso. Saem de código e não custam pintura.
- **Encaixa no jogo?** O tempo dos golpes e os efeitos são o código de hoje, sem mudança. Só muda quem desenha as pessoas.
- **Cada modelo saiu de primeira?** Os dois, sim.

**Quanto custa o jogo inteiro.** Um personagem com um traje sai por **R$ 4,90**: R$ 0,65 a pintura, R$ 2,83 o modelo, R$ 1,42 o esqueleto.

| Peças | Quantidade | Uma tentativa |
|---|---|---|
| 10 personagens, 3 a 6 trajes cada | 30 a 60 modelos | R$ 147 a 294 |
| Criaturas | 31 modelos | R$ 152 |
| Cenários | 58 imagens | R$ 17 |
| Armas, elmos e poses | por código | R$ 0 |
| **Total** | | **R$ 316 a 463** (R$ 474 a 694 com metade refeita) |

Fora da conta: retratos, ícones, telas e o mapa, que também teriam de combinar com o visual novo.

**A comparação de tudo**

| Caminho | Qualidade | Variedade | Para fechar | Pose, arma ou elmo novo |
|---|---|---|---|---|
| Peças 2D que dobram (B) | recusada | enorme | R$ 44 a 131 | grátis |
| 3D de anime (C) | boa, mas a pintura ganha | grande | R$ 801 a 1.602 | arma ~R$ 6 |
| Criador por peças pintadas (D) | igual ao jogo de longe, abaixo de perto | enorme | R$ 118 a 355 | pinta de novo |
| Prontos com peças por cima (4) | desenho no nível do jogo, encaixe inconsistente | média | R$ 132 a 277 | pinta de novo |
| Cada combinação inteira | a mais bonita em 2D | pequena | R$ 238 a 357 | multiplica tudo |
| **3D simples em poses-chave** | **a da foto aprovada, com ressalvas abaixo** | **grande** | **R$ 316 a 694, já com criaturas e cenários** | **grátis, vale para todos** |

*Recomendo o visual novo*, porque é o único em que o equipamento fica consistente e em que um item novo não custa pintura. É também o único que obriga a refazer criaturas e cenários.

**O que um revisor de fora achou.** É a mesma IA que fez o trabalho, sem saber como foi feito. Na primeira olhada, preferiu a arte de hoje. Corrigi quase tudo o que ele listou, e na segunda ele escolheu **o visual novo na tela grande, por pouco, e a arte de hoje no celular**, porque lá as figuras saíam pequenas e borradas. O borrado era da minha foto, tirada com um terço da nitidez de um telefone; o tamanho era real. Refiz a formação para tela estreita, e ele não viu essa versão:

![Num celular em pé](plano-imagens/g-8-no-celular.jpg)

**O que ainda está errado**
- **O lobo não combina.** É o modelo realista do teste anterior, deixado leve e com cabeça e patas maiores. A pintura do lobo no estilo novo falhou no Gemini e eu não insisti. Refazer custa R$ 4,90.
- **O rosto não muda.** A feiticeira tem a mesma cara quando ataca e quando apanha; a arte de hoje tem uma expressão por pose. Dá para resolver trocando só a pintura do rosto; não testei.
- **O lobo caído** ainda é um bloco duro.
- **Na luta em grupo**, a magia passa por cima do escudo do cavaleiro, e o lobo o cobre quando pula na feiticeira.
- **Cabelo, vestido e barba** não balançam: seguem o corpo.
- **De perto**, o sombreado é um pouco mais chapado que o da foto.

**O que não foi provado**
- **Um celular de verdade.** São cerca de 38 mil triângulos na tela, pouco para um telefone atual, mas só medi neste Mac.
- **O peso.** Cada pessoa tem 1,3 MB e o lobo 0,6 MB. Uma luta de três contra três baixaria cerca de 6 MB na primeira vez, contra perto de 1,6 MB hoje. Há como comprimir; não tentei.
- **Trocar de traje mantendo o rosto.** Testado em seguida: funciona (abaixo).

### Personagens, armaduras e armas no visual novo (feito em 23/12/2026)

O Nelson mandou **seguir com o visual novo, com foco nos personagens, nas armaduras e nas armas**. Lobo, criaturas e cenários ficam para depois.

![As três roupas da feiticeira](plano-imagens/h-1-feiticeira.jpg)

![As três do cavaleiro](plano-imagens/h-2-cavaleiro.jpg)

| | |
|---|---|
| ![O caçador](plano-imagens/h-3-cacador.jpg) O caçador, do povo do brejo | ![Na luta](plano-imagens/h-5-luta.jpg) Os três na luta |

![Cada armadura com a sua peça de cabeça](plano-imagens/h-7-cabecas.jpg)

![As armas e os escudos](plano-imagens/h-4-armas.jpg)

![Os sete trajes com as dez armas, no golpe](plano-imagens/h-6-tudo.jpg)

Página: a mesma, agora um provador. Gastou **R$ 25,13** dos R$ 30 que eu tinha posto como limite: R$ 3,91 no Gemini e R$ 21,22 no Tripo.

**O que existe agora**
- **3 personagens:** a feiticeira, o cavaleiro e um caçador novo, de pele cinza-azulada (os Brumeiros).
- **7 trajes:** manto de folhas, armadura de casca e armadura de geada; cota de malha, Placas do Sino e couro de caça; gibão do brejo.
- **10 armas:** espada, machado, malho, montante, machado de guerra, lança, dois cajados, arco e besta. **2 escudos** e **6 peças de cabeça.**
- **Todos usam tudo:** 70 pares de traje e arma, 8 poses cada.

**O que a etapa provou**
- **O rosto não muda de uma armadura para outra.** A primeira folha do personagem vai ao Gemini como modelo da seguinte. As quatro armaduras serviram na primeira pintura. O caçador foi pintado duas vezes: a primeira parecia uma criança.
- **Cada armadura é um modelo inteiro**, da gola às botas. Nada é posto por cima, que era a queixa do caminho 4. Só o que é duro e solto é peça à parte: arma, escudo e elmo.
- **Arma nova custa zero.** As dez saíram de código, com textura de madeira, aço e couro pintada também por código.
- **Um jeito de lutar serve para todos.** São seis: uma mão com escudo, duas mãos, lança, cajado, arco e besta. O corpo se corrige sozinho: aproxima o pé que não alcança o chão e desliza a mão que não alcança o cabo.
- **O exame é automático.** Mede as 560 combinações em segundos. Achou 88 defeitos na primeira passada, com três trajes; na última, com os sete, sobrou um, de 1 cm.

**O preço se confirmou:** R$ 4,90 por personagem com um traje, e o mesmo por armadura nova. A conta do jogo inteiro continua a de cima.

**O que um revisor de fora achou.** A mesma IA, sem ter visto o trabalho antes, olhou duas vezes. Na primeira aprovou os corpos e reprovou elmos, besta e poses de duas mãos. Refiz as seis peças de cabeça, moldadas na cabeça de cada um. Na segunda respondeu que **aceitaria o conjunto como o visual do jogo**, desde que eu tirasse uma correia que furava a saia da armadura de geada. Tirei, e corrigi quase todo o resto da lista; essa última versão ele não viu.

**O que ainda está errado**
- **O rosto não muda de expressão** entre ataque, dor e vitória.
- **Punhos na frente do peito:** com arma de duas mãos, o braço de trás some e as mãos viram um bloco, mais no traje de couro.
- **A besta:** a corda passa na frente da mão que a segura.
- **Cabelo, saia e barba** não balançam.
- **O caçador** só tem um traje e nenhuma peça de cabeça.
- **Celular de verdade:** continua sem teste. A luta com os três tem cerca de 55 mil triângulos.
- **Peso:** cada traje tem entre 1,2 e 1,5 MB, baixado só quando é vestido.

### O elenco inteiro: 10 personagens, 5 trajes cada (feito em 23/12/2026)

O Nelson pôs US$ 36 no Tripo e R$ 60 no Gemini e pediu **o que fosse possível com isso**. Deu para o elenco todo. Lobo, criaturas e cenários continuam para depois.

![Os dez, com o traje de começo](plano-imagens/i-1-elenco.jpg)

![Cinco trajes para cada um: feiticeira, cavaleiro, caçador, barda e curandeira](plano-imagens/i-2-trajes.jpg)

![E guardiã, mago, lanceira, besteiro e monge](plano-imagens/i-3-trajes.jpg)

![Quatro expressões por pessoa](plano-imagens/i-4-expressoes.jpg)

![As 32 armas e os 3 escudos](plano-imagens/i-6-armas.jpg)

![As relíquias](plano-imagens/i-5-reliquias.jpg)

![Na luta](plano-imagens/i-8-luta.jpg)

Página: a mesma. Gastou **R$ 219,45**: R$ 36,91 no Gemini e R$ 182,54 no Tripo (US$ 32,25). Sobraram cerca de R$ 23 no Gemini e US$ 4,15 no Tripo.

| Povo | | |
|---|---|---|
| Galhados | Feiticeira (mago) | Besteiro (caçador) |
| Pedreiros | Cavaleiro | Guardiã (tanque) |
| Brumeiros | Caçador | Mago |
| Penados | Barda (bardo) | Monge (curandeiro) |
| Valeiros | Curandeira | Lanceira (cavaleiro) |

**O que existe agora**
- **50 trajes.** Cada pessoa tem o de começo, um leve, um médio, um pesado e uma relíquia: os mesmos degraus das armaduras do jogo.
- **O rosto muda.** Determinação, grito, dor e alegria. São pintadas uma vez por pessoa, por cima do rosto do modelo, e servem para todas as armaduras dela. Era o maior defeito da etapa passada.
- **As 28 armas do jogo de hoje**, com os mesmos nomes, mais 4 ideias novas (montante de ferro, machado de guerra, cajado de gelo e alaúde) e 3 escudos. Todas por código, custo zero.
- **Jeitos de lutar novos:** tocar sino ou turíbulo, ler um livro com a magia na outra mão, tocar alaúde, duas adagas e funda.
- **Todos usam tudo:** 1.600 pares de traje e arma, 8 poses cada. O exame mede as 12.800 combinações em menos de um minuto e achou 3 defeitos, o maior de 1 cm.

**O preço se confirmou de novo:** R$ 4,90 por traje. As expressões custam R$ 0,81 por pessoa, uma vez só. Os 43 modelos novos serviram na primeira tentativa; só uma pintura foi refeita, o casaco do monge, que tinha saído com cara de Papai Noel.

**O que falta para o jogo inteiro no visual novo** (inventário feito em 23/12/2026, contando os arquivos do jogo)

![Os personagens novos em dois cenários de luta que já existem](plano-imagens/j-1-cenarios-de-hoje.jpg)

| O que | Já existe | Falta |
|---|---|---|
| Personagens e trajes | 50 modelos | nada |
| Armas e escudos | 35 | 4 relíquias (machado, lança, besta e escudo), por código |
| Criaturas de hoje | 0 de 31 | **27 modelos**; 2 lobos saem recolorindo o terceiro, e o Fogo-Fátuo e o Coração, por código |
| Guerreiros congelados da história nova | | os 50 trajes, tingidos de gelo, de graça |
| Feiticeira de gelo em 3 fases e Nuno | 0 | **4 modelos**, se a história nova for aprovada |
| Cenários | 58 pinturas, que **servem como estão** | ~10 da história nova |
| Ícones de itens | 77, que servem; os das armas podem vir do 3D | ~8 dos itens novos |
| Mapa, molduras e botões | 30 arquivos, que servem | nada |
| Retratos e telas do lobby | saem dos modelos | por código |
| Música | 13 faixas sintetizadas | **12 faixas de chefe** |

| O que pagar, com metade refeita | Tripo | Gemini |
|---|---|---|
| Criaturas de hoje | US$ 30 | R$ 26 |
| História nova | US$ 5 | R$ 11 |
| Música dos chefes | | R$ 102 |
| Já temos | −US$ 4 | −R$ 23 |
| **Falta pôr** | **US$ 31 (~R$ 175)** | **~R$ 116** |

O risco está nas criaturas: 12 das 27 não têm corpo de gente (7 quadrúpedes, 3 aves, o sapo e a aranha). Para elas não há poses prontas; só o lobo foi testado.

**O que dois revisores de fora acharam.** A mesma IA, sem ter visto o trabalho.
- O primeiro aceitou o visual, mas não como pronto: braços que entravam na couraça nos corpos largos, cinturas que abriam, turíbulo de cabeça para baixo, armaduras ocre parecidas demais. Corrigi quase tudo: o corpo agora sabe o volume do próprio tronco, o pano se move sem degraus, e cinco armaduras mudaram de cor, de graça.
- O segundo viu a versão corrigida e respondeu **sim, como o visual do jogo, no computador e no celular**. Na primeira vez que perguntei, com três personagens, no celular ainda ganhava a arte de hoje. Ele apontou mais dez defeitos menores; corrigi três depois (estocada da lança, rasgos no joelho das túnicas, corrente do turíbulo), e essa última versão ninguém de fora viu.

**A feiticeira lembra a princesa Zelda.** O primeiro revisor disse isso do cabelo, das orelhas e dos olhos, já na foto aprovada. O jogo não pode ter personagem parecido com o de outro. Fiz uma prova grátis, com os pequenos galhos do povo dela e cabelo escuro. **O Nelson decidiu em 23/12/2026 deixar como está.**

![Hoje e a prova](plano-imagens/i-7-feiticeira-prova.jpg)

**O que ainda está errado**
- **A guardiã não sorri.** O filtro do Gemini recusou duas vezes a pintura da alegria dela, sem motivo que eu entenda, e eu não insisti. Na vitória ela fica séria.
- **Quem ataca de perto saindo de trás** passa pela frente do companheiro, e os dois se misturam por um instante.
- **O monge na casca de bronze:** no golpe, o começo do braço some atrás da couraça.
- **O mago** é todo claro: pele, barba e túnica quase do mesmo tom, e o rosto se perde de longe.
- **Lança em peito largo** e **túnica longa no golpe** ainda ficam um pouco duras.
- **Semelhanças mais leves**, ditas pelo revisor: o besteiro (cabelo ruivo e galhos) lembra a Keyleth, de Critical Role, e o monge de faixas laranja, o guru de Avatar.
- **Cabelo, saia e barba** não balançam.
- **O lobo** continua o antigo e não combina.
- **Barda e besteiro** não têm peça de cabeça: as penas e os galhos atravessariam o chapéu.
- **Celular de verdade:** continua sem teste.
- **Peso:** cada traje tem entre 1,2 e 1,7 MB, baixado só quando é vestido. O elenco todo soma 70 MB.

## 2. Classes

| Classe | Papel | Armas naturais | Habilidade |
|---|---|---|---|
| Cavaleiro | dano de perto | espada, lança, machado | **Investida:** golpe certeiro que ignora armadura |
| Caçador | dano de longe | arco, besta | **Tocaia:** cada slot que falha rola de novo |
| Bardo | fortalece o grupo | instrumento, espada leve | **Refrão:** todos Inspirados, 1 Faísca para cada |
| Mago | dano em área | cajado, grimório | **Sem Pressa:** o próximo feitiço é Perfeito |
| Curandeiro | cura e limpa | cajado, sineta | **Alento:** cura todos, sem rolar |
| Tanque | protege | escudo, machado, malho | **Interpor:** recebe os golpes de um aliado |

Qualquer classe usa qualquer arma. Fora das naturais, −10% por slot. Quatro das seis habilidades já existem no motor; Refrão é nova e Investida adapta a da Isolda.

## 3. Itens

Espaços: mão principal, mão secundária, armadura, 2 acessórios.

| Tipo | Mãos | O que só ele faz |
|---|---|---|
| Espada | 1 | equilibrada; Perfeito faz sangrar |
| Machado | 1 ou 2 | gasta em dobro o equipamento do inimigo |
| Lança | 2 | alcança a fileira de trás |
| Arco | 2 | de longe; alcança quem voa |
| Besta | 2 | o tiro mais forte; perde um turno recarregando |
| Cajado | 2 | magia; ignora armadura física |
| Escudo | secundária | bloqueia; defender protege também o vizinho |
| Armadura | corpo | leve, média ou pesada: proteção contra Presteza |

Instrumentos e sinetas continuam, para Bardo e Curandeiro. A luta ganha **duas fileiras**, frente e trás: sem isso, Tanque, lança e arco não têm diferença real.

## 4. Drops e durabilidade

- Cada item vira um objeto próprio, com durabilidade atual e máxima.
- **Gasta:** arma, 1 por ataque; armadura e escudo, 1 por golpe recebido. Referência inicial: uma arma comum aguenta umas 20 ações. O simulador que o jogo já tem ajusta.
- **Quebrado:** não some. Fica no corpo ou no alforje e não funciona. Sem arma, luta-se com os punhos.
- **Conserto:** no ferreiro, por ouro, até o máximo; ou com o item **Kit de Reparo**, fora da luta, que recupera metade. Os dois servem para item quebrado.
- **O inimigo também gasta o dele.** Ele deixa cair tudo o que não quebrou. Quebrar a arma dele o enfraquece, mas você perde a arma: uma escolha em toda luta.
- Feras não usam equipamento: deixam couro, garras e presas, que o ferreiro usa.
- O alforje tem limite de 16, então a tela de espólio passa a comparar e deixar para trás.

## 5 e 6. Trilhas e música com IA

### Ferramentas

| | Lyria 4 (Google) | ElevenLabs Music | Suno |
|---|---|---|---|
| Preço | **R$ 0,57 por pedido**, edição inclusive | R$ 34 a 560/mês; ~R$ 0,85 a 1,02 o minuto extra | R$ 57/mês, 20 downloads |
| Duração | 45 s a 5 min | até 10 min | não confirmei |
| Qualidade do arquivo | WAV 48 kHz | WAV só no plano de R$ 560 | não confirmei |
| Segue uma melodia nossa | **sim, áudio de referência** | não confirmei | não confirmei |
| API | sim, mesma conta do Gemini | sim, plano pago | não encontrei |
| Direitos | Google não reivindica o resultado | há cláusulas sobre jogos e sobre arquivos disponíveis para baixar | comercial só nos planos pagos; termos não citam jogos |

**Recomendado: Lyria 4.** O repositório é público, então a cláusula da ElevenLabs sobre arquivos disponíveis para baixar pesa contra ela. Toda faixa do Lyria leva uma marca d'água inaudível (SynthID).

### Como chegar em qualidade alta
1. **Partir da nossa melodia.** O jogo já tem o Tema do Sino escrito em notas. Exportamos em WAV e mandamos como referência: todos os chefes soam do mesmo mundo.
2. **Pedido concreto:** gênero, instrumentos e como soam, andamento, tom, seções com tempo ("aos 0:40 entram os tambores") e "Instrumental only".
3. **Gerar várias, escolher de ouvido.** Conto com 15 pedidos por faixa. A escolha é sua: eu não ouço o resultado.
4. **Editar em vez de refazer:** mudar um trecho ou um instrumento por vez.
5. **Acabamento:** cortar no compasso, emendar a volta com transição cruzada, igualar o volume entre faixas.

### Faixas: 12, ~R$ 102
Três guardiões, cinco Presságios, Nuno e três fases da feiticeira. Cada faixa de 90 s pesa ~1,4 MB (17 MB no total) e só baixa quando o chefe está perto. Em falha, toca a faixa sintetizada de hoje.

## 7. Lore: "O nome do Sino" (aprovada em 23/12/2026)

O Nelson corrigiu um ponto: a promessa não foi quebrada em dois anos. Subiram por gerações, a história virou lenda, e foram parando.

**O que todos sabem.** Na montanha mais alta, uma feiticeira de gelo acordou depois de mil anos. A neve desce a serra fora de época, vila por vila. Guerreiros sobem para matá-la e nenhum volta. No caminho, vocês enfrentam esses guerreiros, congelados, ainda com suas armas.

**O que o vale esqueceu.** Ela se chamava **Alvorada** e era a maior maga do vale. Num inverno que mataria todos, os fundadores pediram ajuda, e ela prendeu o inverno dentro do próprio corpo. Em troca, prometeram subir todo ano com fogo. E subiram, por anos: os filhos deles também, e os netos. Mas, com o passar das gerações, a promessa virou lenda. Cada ano subia menos gente, até que não subiu mais ninguém. O frio a consumiu, e ela concluiu que quem vive aquecido esquece. Agora quer congelar tudo, porque no gelo nada se perde.

**O Sino.** Quando o inverno voltou, já ninguém sabia quem ela tinha sido. Da lenda só restava um nome. Com medo, a gente do vale fundiu um sino com ele. O Sino da Alvorada não anuncia o amanhecer: ele a chama. A cada sessenta anos ela ouve o próprio nome, lembra quem foi por um instante e adormece. Cada toque leva um pedaço da memória dela, e ela acorda pior.

**A última Comitiva, os Cinco.** Alda, Baltazar, Tobias, Hilda e Nuno descobriram isso lá em cima, há sessenta anos, quando Alda tocou o Sino. Nuno ficou para manter o fogo aceso, sozinho. Alda voltou, contou que ele tinha morrido, trancou o badalo na gaveta e jurou não tocar de novo. Neste ano o prazo passou e ela não contou a ninguém. **O inverno é culpa dela, e ela sabe.**

**A virada.** O guardião da última porta é Nuno, congelado, com o arco dele.

**Três finais, por voto da mesa:**
- **Matar:** a neve para, mas ninguém mais segura o inverno. Ele volta todo ano.
- **Tocar o Sino:** ela dorme por mais sessenta anos, e a mentira continua.
- **Lembrar:** só para quem achou as pistas nos marcos. Vocês dizem o nome dela, e o vale volta a cumprir a promessa.

Ela é má de verdade, coleciona pessoas no gelo, e a história explica sem desculpar. Quase tudo o que existe se encaixa: a gaveta trancada, os sessenta anos, os marcos, o nome do Sino.

**Outras bases possíveis**
- **O verão roubado:** o vale só é fértil porque os fundadores roubaram dela o verão.
- **A carcereira:** ela congela tudo para manter preso algo pior, e matá-la o solta.

**Mais ação:** a jornada começa com a vila atacada à noite; vilas podem ser defendidas; há resgates, perseguição e avalanche. O guia de arte de hoje pede um jogo gentil: o tom sobe, sem sangue.

## 8. Turnos no mapa

1. **Turno de cada herói**, por Presteza: 4 passos e 1 ação (entrar, acampar, consertar, vasculhar, armar emboscada).
2. **Turno do gelo:** criaturas e patrulhas andam à vista de todos, e a **frente de gelo** avança no mapa.

A frente substitui o calendário: em vez de "neve no dia 21", você vê o gelo chegando. Vila alcançada congela: sem cama, mercado nem ferreiro, a não ser que vocês a defendam.

Para ninguém ficar parado: enquanto o outro joga, dá para traçar o próprio caminho, mexer no alforje e marcar lugares. O mapa deve tomar uns 20 minutos da jornada de uma hora.

## 9. Armas especiais

As 8 relíquias de hoje são 4 armas e suas versões melhoradas (Tição, Arco de Nuno, Cajado de Hilda, Sineta de Tobias). Somamos uma para cada tipo que falta: machado, lança, besta e escudo. Cada uma tem uma animação própria: aproximação da câmera, efeito e som seus. São feitas em código, com o esqueleto dos personagens: uma animação serve para qualquer personagem. Quem pede menos movimento vê a versão curta.

## 10 e 11. UI

- **Vestir arrastando:** o item vai para o corpo, e o personagem muda na hora. No celular também funciona com toque.
- **Escolher alvo no palco**, com o dano previsto sobre o inimigo e a barra de desgaste da arma dele.
- **Desktop:** mapa ou luta no centro, grupo de um lado, detalhes e registro do outro; atalhos de teclado; informação ao passar o mouse.
- **Celular:** uma decisão por vez, botão principal ao alcance do polegar.
- Conferir em 390 px, 375×547, 900 px e 1440 px em toda etapa.

## Ordem

Cada merge vai para produção, então cada etapa deixa o jogo inteiro e jogável.

| Etapa | O que entra | Pronto quando |
|---|---|---|
| 0 | Protótipo do personagem em 3D; uma faixa de chefe de teste | você aprova o visual e o som |
| 1 | Itens com durabilidade, conserto, drops, tipos novos | o simulador mostra dificuldade parecida com a de hoje |
| 2 | Turnos no mapa e frente de gelo | uma jornada a três cabe em ~60 min |
| 3 | Criador, raças e classes | três pessoas criam e jogam no celular e no desktop |
| 4 | Lore nova, feiticeira, Nuno e os finais | os três finais são alcançáveis |
| 5 | Trilhas dos chefes e armas especiais | cada chefe tem a sua |
| 6 | Acabamento da UI e equilíbrio final | revisão nas quatro larguras |

**Cuidados**
- A partida fica salva num formato só. Itens e heróis mudam de forma, então partidas abertas no momento do deploy precisam ser convertidas ou encerradas com aviso.
- As conquistas atuais têm ids permanentes: ficam, mesmo as que mudarem de descrição.
- As regras citam os seis heróis pelo nome em 10 arquivos do servidor. A etapa 3 é a maior.

**Orçamento:** depende do tópico 1. Com o visual novo em 3D simples, entre R$ 316 e R$ 694, com criaturas e cenários; os personagens já estão pagos, e os cenários de hoje servem: faltam perto de R$ 190 em arte, e R$ 102 de música. Com o molde e a pintura (opção D), a arte fica entre R$ 118 e R$ 355; no ritmo da primeira etapa, perto de R$ 250. Com personagens prontos (caminho 4), entre R$ 132 e R$ 277, provável R$ 200. Com personagens e criaturas em 3D, entre R$ 801 e R$ 1.602; a música continua em R$ 102. A conta de R$ 146 a 233 valia para a opção B, recusada.

## Decisões abertas

1. Personagens: B recusada. O 3D (opção C) passou nos dois testes, mas o Nelson acha a pintura mais bonita. **Decidido em 23/12/2026: opção D**, molde em 3D com pintura por cima. As criaturas continuam pintadas como hoje. Depois o Nelson achou inconsistente montar peças por cima dos prontos e pediu o visual novo, em 3D simples com poses-chave, testado no mesmo dia. **Decidido em 23/12/2026: seguir com o visual novo**, primeiro nos personagens, nas armaduras e nas armas, que estão feitos: 10 personagens, 50 trajes e 32 armas.
2. Lore "O nome do Sino". **Aprovada em 23/12/2026**, com a correção de que a promessa foi cumprida por gerações e se perdeu quando virou lenda.
3. Comitiva sempre de três, escolhida entre os dez personagens. **Aprovado em 23/12/2026.**
4. Os seis heróis atuais viram gente das vilas. **Aprovado em 23/12/2026.**
5. A feiticeira. **Decidido em 23/12/2026: fica como está**, sem a prova dos galhos e do cabelo escuro.

## Fontes
- Super Mario Bros. Wonder, entrevista da Nintendo: https://www.nintendo.com/us/whatsnew/ask-the-developer-vol-11-super-mario-bros-wonder-part-2/
- Guilty Gear Xrd, relato da palestra na GDC 2015 (em japonês): https://game.watch.impress.co.jp/docs/news/20150307_691725.html
- Preços do Gemini e do Lyria: https://aistudio.google.com/docs/pricing
- Lyria, capacidades e guia de prompts: https://aistudio.google.com/docs/music-generation, https://aistudio.google.com/docs/lyria-prompt-guide
- Termos da API do Gemini: https://aistudio.google.com/docs/terms
- ElevenLabs: https://elevenlabs.io/music, https://elevenlabs.io/pricing, https://elevenlabs.io/music-terms
- Suno: https://suno.com/pricing, https://suno.com/legal/terms
- IA de 3D: https://developers.tripo3d.ai/en/pricing, https://developers.tripo3d.ai/en/terms, https://www.meshy.ai/pricing, https://hyper3d.ai/pricing
- Termos do VRoid Studio (em japonês, artigos 7 e 13): https://policies.pixiv.net/
- Pacotes 3D CC0: https://quaternius.com/packs/universalbasecharacters.html, https://quaternius.com/packs/modularcharacteroutfitsfantasy.html, https://kaylousberg.itch.io/kaykit-adventurers

## O que entrou, e o que mudou

Tudo o que o plano pedia, de 1 a 11, está no jogo, em um pull request só. O que saiu diferente do texto acima, e por quê:

| Tópico | O plano dizia | Ficou |
|---|---|---|
| 1. Personagens | criador por peças | dez personagens prontos, com cinco trajes cada, no visual 3D |
| 2. Classes | habilidade por classe | também uma vantagem constante por classe e outra por povo |
| 3. Itens | 8 tipos | 15 tipos de arma, contando punhos, e escudo na outra mão |
| 4. Durabilidade | arma comum aguenta ~20 ações | 16, 20, 26 e 36 usos, por raridade: com 20 quase nada quebrava |
| 5 e 6. Música | 12 faixas gravadas | **adiado**: por enquanto, o sintetizador de sempre |
| 7. Lore | "foram uma vez, duas, e pararam" | subiram por gerações, até virar lenda. E ficou dito que foi a Alda quem tocou o Sino |
| 8. Turnos no mapa | acampar é uma ação | quem encerra o turno sem usar a ação já descansa melhor |
| 9. Relíquias | 4 novas | Machado da Alda, Lança da Promessa, Besta da Vigia e Escudo da Alvorada |
| 10 e 11. UI | escolher alvo no palco, vestir arrastando | feito, no celular e no desktop |

### Depois dos testes

Seis agentes de IA, sem saber nada do projeto, jogaram ou leram a versão pronta: um para cada foco (telas, facilidade de uso, jogabilidade, design, história e defeitos), e mais um no fim, para conferir. O que mudou por causa deles:

- **Voto secreto** no final: antes, o primeiro voto puxava os outros.
- **Lenha para o alto:** cada vila pode mandar uma carroça, por ouro, e o gelo perde um dia. Dá uso ao ouro que sobrava, e conta de novo a promessa.
- **Defender uma vila** antes de congelar segura o gelo por 2 dias; libertar depois, por 1.
- **Refrão não gasta o turno**, Interpor cobre os dois aliados, e um nível soma 1 ponto em vez de 2: a rolagem continua importando até o fim.
- **Inimigos rápidos** mostram o golpe seguinte logo depois de agir.
- **Espólio:** o que serve a alguém vem primeiro, e o resto vira ouro num toque. O que se usa empilha no alforje.
- **Mapa:** objetivo escrito nos primeiros dias, missões marcadas e câmera mais perto no celular.
- **Derrota** diz onde os dias foram gastos.

### Quanto custou

| | Nesta etapa | No projeto todo |
|---|---|---|
| Pinturas (Gemini) | R$ 32,17 | R$ 75,23 no livro do visual novo |
| Modelos (Tripo) | US$ 19,50 (R$ 110) | sobraram US$ 11,65 (R$ 66) |

A R$ 5,66 o dólar.

### Depois do merge: o Grande Sapo e a marreta

Em 24 de dezembro entrou a primeira arma **lendária**, a Marreta do Marreta Preta, pedida pelo Nelson: ela fica dentro do Grande Sapo Lendário, no charco da terceira região, e só sai de lá quando ele cai. O sapo foi feito do mesmo jeito que as outras criaturas (uma folha pintada, um modelo do Tripo, esqueleto e poses nossos), e a marreta, por código, como as outras armas.

- **Marreta Preta é um herói negro, de armadura pesada.** A primeira pintura da página de história mostrava outra pessoa, e foi refeita.
- O sapo com 16 mil triângulos saía com a tinta rasgada numa perna; com 20 mil, não.
- Custo: R$ 1,28 no Gemini (três pinturas) e US$ 0,50 no Tripo (R$ 2,83). Sobraram US$ 11,15 no Tripo.
