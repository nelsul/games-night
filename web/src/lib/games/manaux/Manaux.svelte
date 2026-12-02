<script lang="ts">
	// A Banco Manaux match. The 3D board fills the middle; everything you read or tap to
	// play (money, cards, deeds, trades, auctions, rules) lives in plain panels around it.
	// Everything shown comes from the server's view; this file never decides a rule.
	import { fade, fly } from 'svelte/transition';
	import { feel, haptic, ms, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import Title from './Title.svelte';
	import Board from './board/Board.svelte';
	import Sheet from './hud/Sheet.svelte';
	import Deed from './hud/Deed.svelte';
	import CardFace from './hud/CardFace.svelte';
	import TradeSheet from './hud/TradeSheet.svelte';
	import { CHARS, charById, charSvg } from './art/chars';
	import { rules } from './rules';
	import { decks, money, seatColors, unmortgageCost, type Card, type GameEvent, type MatchView } from './types';

	let {
		room,
		match,
		me,
		isHost,
		onroom,
		onchat,
		onleave,
		unread = 0,
		onplayer
	}: {
		room: Room;
		match: MatchView;
		me: string;
		isHost: boolean;
		onroom: (r: Room) => void;
		onchat: () => void;
		onleave: () => void;
		unread?: number;
		onplayer?: (userId: string) => void;
	} = $props();

	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])) as Record<string, RoomPlayer>);
	const first = (id?: string) => (!id ? 'Alguém' : id === me ? 'você' : (people[id]?.name ?? 'Alguém').split(' ')[0]);
	const Name = (id?: string) => {
		const n = first(id);
		return n.charAt(0).toUpperCase() + n.slice(1);
	};
	const colors = $derived(Object.fromEntries(match.players.map((p, k) => [p.id, seatColors[k % seatColors.length]])) as Record<string, string>);
	const cardById = $derived(Object.fromEntries(match.cards.map((c) => [c.id, c])) as Record<string, Card>);
	const spaceName = (i: number) => match.board[i]?.name ?? '';

	const mine = $derived(match.players.find((p) => p.id === me));
	const playing = $derived(!!mine && !mine.out);
	const current = $derived(match.players.find((p) => p.id === match.turn));
	const myTurn = $derived(playing && match.turn === me && match.phase !== 'over' && match.phase !== 'pick');
	const ranking = $derived([...match.players].filter((p) => !p.out).sort((a, b) => a.rank - b.rank));

	// ---- sending actions ----
	let error = $state('');
	let busy = $state(false);
	async function send(action: Record<string, unknown>) {
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
			return true;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			haptic('warning');
			return false;
		} finally {
			busy = false;
		}
	}
	let confirmStop = $state(false);
	async function stop() {
		confirmStop = false;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}
	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	// ---- panels ----
	type Panel = 'wallet' | 'cards' | 'rules' | 'trade' | 'player' | 'space' | null;
	let panel = $state<Panel>(null);
	let selected = $state(-1);
	let who = $state('');
	let tradeWith = $state('');
	let embargoPick = $state(false);
	let confirmBankrupt = $state(false);
	let follow = $state(true);
	let board = $state<ReturnType<typeof Board>>();

	function openSpace(i: number) {
		selected = i;
		panel = 'space';
		sound('tap');
	}
	function openPlayer(id: string) {
		who = id;
		panel = 'player';
	}
	function openTrade(id = '') {
		tradeWith = id;
		panel = 'trade';
	}
	function close() {
		panel = null;
		selected = -1;
		embargoPick = false;
	}

	// ---- what my spaces can do now ----
	const can = $derived({
		build: new Set(match.mine.build),
		sell: new Set(match.mine.sell),
		mortgage: new Set(match.mine.mortgage),
		unmortgage: new Set(match.mine.unmortgage)
	});
	const buildCost = (i: number) => {
		const g = match.groups[match.board[i].group];
		return match.discount ? g.build / 2 : g.build;
	};
	const myProps = $derived(match.board.map((sp, i) => ({ sp, i })).filter(({ i }) => match.owner[i] === me));
	const hand = $derived(mine?.hand ?? []);
	const playable = (id: string) => {
		if (!myTurn) return false;
		switch (id) {
			case 'habeas':
				return match.phase === 'roll' && !!mine?.in_jail;
			case 'catraia':
				return match.phase === 'roll' && !mine?.in_jail;
			case 'promo':
				return (match.phase === 'roll' || match.phase === 'done') && !match.discount;
			case 'embargo':
				return match.phase === 'roll' || match.phase === 'done';
		}
		return false;
	};
	const embargoGroups = $derived(
		match.groups
			.map((g, k) => ({ g, k }))
			.filter(({ k }) => match.board.some((sp, i) => sp.kind === 'prop' && sp.group === k && match.owner[i] && match.owner[i] !== me))
	);
	async function play(id: string) {
		if (id === 'embargo') {
			embargoPick = true;
			return;
		}
		if (await send({ type: 'play', card: id })) close();
	}

	// ---- auction ----
	const au = $derived(match.auction);
	const auOut = $derived(!!au && au.out.includes(me));
	const minBid = $derived(au ? Math.max(10, au.high + 10) : 10);
	const bids = $derived([minBid, minBid + 40, minBid + 90].filter((v) => v <= (mine?.cash ?? 0)));

	// ---- what happened: sounds, announcements, the ticker ----
	const announcer = new Announcer(() => match.phase);
	let lastSeq = -1;
	$effect(() => {
		const events = match.events;
		const newest = events.length ? events[events.length - 1].seq : 0;
		if (lastSeq < 0) {
			lastSeq = newest;
			return;
		}
		for (const e of events) if (e.seq > lastSeq) react(e);
		lastSeq = newest;
	});

	const riverText = (cheia: boolean) =>
		cheia ? 'Beira-rio cobra metade do aluguel; barcos cobram o dobro.' : 'A praia apareceu: beira-rio cobra o dobro; barcos cobram metade.';

	function react(e: GameEvent) {
		switch (e.type) {
			case 'turn':
				if (e.player === me) {
					sound('turn');
					haptic('select');
				}
				break;
			case 'roll':
				sound('tap');
				break;
			case 'buy':
			case 'won':
				sound('reveal');
				break;
			case 'jail':
				sound('rollback');
				break;
			case 'card': {
				const c = cardById[e.card ?? ''];
				if (!c) break;
				sound('push');
				announcer.push({
					kicker: `${Name(e.player)} · ${decks[c.deck].name}`,
					title: c.title,
					text: c.keep ? `${c.text} Foi para a mão.` : c.text,
					tone: decks[c.deck].color,
					faces: e.player ? [e.player] : []
				});
				break;
			}
			case 'river':
				announcer.push({ kicker: 'O rio virou', title: e.text === 'cheia' ? 'Cheia' : 'Vazante', text: riverText(e.text === 'cheia'), tone: '#8fd3e8' });
				break;
			case 'trade':
				sound('deploy');
				announcer.push({ kicker: 'Troca feita', title: `${Name(e.player)} e ${first(e.to)}`, tone: '#f2c230', faces: [e.player ?? '', e.to ?? ''] });
				break;
			case 'offer':
				if (e.to === me) {
					sound('chat');
					haptic('select');
				}
				break;
			case 'bankrupt':
				sound('lose');
				announcer.push({ kicker: 'Falência', title: `${Name(e.player)} faliu`, text: 'Está fora da partida e fica assistindo.', tone: '#e23d3d', faces: e.player ? [e.player] : [] });
				break;
			case 'over':
				sound(e.player === me ? 'win' : 'lose');
				announcer.push({ kicker: 'Fim da partida', title: `${Name(e.player)} venceu!`, text: `Patrimônio de ${money(e.amount ?? 0)}.`, tone: '#f2c230', faces: e.player ? [e.player] : [] });
				break;
		}
	}

	function story(e: GameEvent): string {
		const p = Name(e.player);
		const sp = spaceName(e.space);
		switch (e.type) {
			case 'begin':
				return `A partida começou. ${p} abre a rodada.`;
			case 'turn':
				return e.player === me ? 'Sua vez!' : `Vez de ${first(e.player)}.`;
			case 'roll':
				return `${p} tirou ${e.dice?.[0]} + ${e.dice?.[1]}${e.dice?.[0] === e.dice?.[1] ? ' (dupla!)' : ''}.`;
			case 'start':
				return `${p} passou pelo Encontro das Águas: +${money(e.amount ?? 0)}.`;
			case 'buy':
				return `${p} comprou ${sp} por ${money(e.amount ?? 0)}.`;
			case 'auction':
				return `${sp} foi a leilão.`;
			case 'bid':
				return `${p} deu um lance de ${money(e.amount ?? 0)} em ${sp}.`;
			case 'won':
				return `${p} arrematou ${sp} por ${money(e.amount ?? 0)}.`;
			case 'unsold':
				return `Ninguém quis ${sp}.`;
			case 'pay':
				if (e.to === '') return `${p} pagou ${money(e.amount ?? 0)} (${e.text}) para o Fundo do Igarapé.`;
				if (e.text === 'Aluguel') return `${p} pagou ${money(e.amount ?? 0)} de aluguel para ${first(e.to)}.`;
				return `${p} pagou ${money(e.amount ?? 0)} para ${first(e.to)} (${e.text}).`;
			case 'debt':
				return `${p} deve ${money(e.amount ?? 0)} (${e.text}) e precisa levantar dinheiro.`;
			case 'gain':
				return `${p} recebeu ${money(e.amount ?? 0)}: ${e.text}.`;
			case 'card':
				return `${p} tirou “${cardById[e.card ?? '']?.title ?? ''}”.`;
			case 'choice':
				return `${p} está escolhendo entre duas cartas.`;
			case 'lei':
				return `${p} recebeu ${money(e.amount ?? 0)} pela Lei de Informática.`;
			case 'jail':
				return `${p} foi parar na Djalma Batista.`;
			case 'free':
				return `${p} tirou dupla e saiu da Djalma Batista.`;
			case 'pot':
				return `${p} levou ${money(e.amount ?? 0)} do Fundo do Igarapé!`;
			case 'zf':
				return `${p} chegou na Zona Franca: construção pela metade nesta vez.`;
			case 'build':
				return `${p} construiu em ${sp}: ${match.levels[e.amount ?? 0]}.`;
			case 'sell':
				return `${p} vendeu uma construção em ${sp}.`;
			case 'mortgage':
				return `${p} hipotecou ${sp}.`;
			case 'unmortgage':
				return `${p} tirou ${sp} da hipoteca.`;
			case 'offer':
				return `${p} propôs uma troca para ${first(e.to)}.`;
			case 'reject':
				return `${p} recusou a troca de ${first(e.to)}.`;
			case 'trade':
				return `${p} e ${first(e.to)} fizeram uma troca.`;
			case 'play':
				return `${p} usou “${cardById[e.card ?? '']?.title ?? ''}”${e.card === 'embargo' ? ` no grupo ${match.groups[e.amount ?? 0]?.name}` : ''}.`;
			case 'bankrupt':
				return `${p} faliu.`;
			case 'river':
				return `O rio virou: ${e.text}.`;
			case 'over':
				return `${p} venceu a partida.`;
		}
		return '';
	}
	const ticker = $derived(
		[...match.events]
			.reverse()
			.filter((e) => !['move', 'land', 'auction_pass'].includes(e.type))
			.slice(0, 3)
	);

	// ---- the dock ----
	const pendingSpace = $derived(match.pending >= 0 ? match.board[match.pending] : null);
	const waiting = $derived.by(() => {
		const n = Name(match.turn);
		switch (match.phase) {
			case 'roll':
				return current?.in_jail ? `${n} está na Djalma Batista…` : `${n} vai jogar os dados…`;
			case 'buy':
				return `${n} decide se compra ${pendingSpace?.name ?? ''}…`;
			case 'card':
				return `${n} está escolhendo uma carta…`;
			case 'debt':
				return `${n} está levantando dinheiro para pagar uma dívida…`;
			case 'done':
				return `${n} está construindo e negociando…`;
		}
		return '';
	});
	const tradeIn = $derived(match.trade && match.trade.to === me ? match.trade : null);
	const tradeOut = $derived(match.trade && match.trade.from === me ? match.trade : null);
	const listSpaces = (spaces: number[]) => spaces.map(spaceName).join(', ');
	const tradeSummary = (give: number[], giveMoney: number) =>
		[listSpaces(give), giveMoney ? money(giveMoney) : ''].filter(Boolean).join(' + ') || 'nada';
</script>

<div class="bm">
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={22} />
		<span class="chips">
			<span class="chip">Rodada {match.round}/{match.max_rounds}</span>
			<button class="chip river" class:low={!match.cheia} onclick={() => (panel = 'rules')} aria-label="Rio: {match.cheia ? 'cheia' : 'vazante'}, vira em {match.river_in} rodadas">
				{match.cheia ? 'Cheia' : 'Vazante'}
			</button>
		</span>
		<span class="bar-actions">
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	<!-- Everyone at the table: photo, character, money -->
	<div class="players" aria-label="Jogadores">
		{#each match.players as p (p.id)}
			<button class="pl" class:turn={match.turn === p.id && match.phase !== 'over'} class:out={p.out} style="--c:{colors[p.id]}" onclick={() => openPlayer(p.id)} aria-label="{Name(p.id)}: {money(p.cash)}">
				<span class="ph">
					{#if people[p.id]}<Avatar user={people[p.id]} size={26} radius={13} />{/if}
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					{#if p.char}<span class="mini">{@html charSvg(p.char, 16)}</span>{/if}
				</span>
				<span class="tx">
					<span class="nm">{p.id === me ? 'Você' : first(p.id)}{#if p.behind && !p.out}<i class="up" title="Na metade de baixo: recebe ajudas">↑</i>{/if}</span>
					<b>{p.out ? 'Faliu' : money(p.cash)}</b>
				</span>
			</button>
		{/each}
	</div>

	<div class="arena">
		<Board bind:this={board} {match} {people} {colors} {selected} {follow} onselect={openSpace} />
		<ol class="ticker" aria-live="polite">
			{#each ticker as e, i (e.seq)}
				<li class:latest={i === 0} in:fly={{ y: -8, duration: ms(200) }}>{story(e)}</li>
			{/each}
		</ol>
		<div class="cam" aria-label="Câmera">
			<button onclick={() => board?.overview()}>Ver tudo</button>
			<button onclick={() => board?.turn()}>Girar</button>
			<button onclick={() => board?.tilt()}>Inclinar</button>
			<button aria-pressed={follow} onclick={() => (follow = !follow)}>{follow ? 'Seguindo' : 'Seguir'}</button>
		</div>
	</div>

	<!-- The dock: what this person can do now -->
	<div class="dock">
		{#if tradeIn}
			<div class="trade-in" in:fly={{ y: 12, duration: ms(200) }}>
				<p><b>{Name(tradeIn.from)}</b> propõe: você recebe <b>{tradeSummary(tradeIn.give_spaces, tradeIn.give_money)}</b> e dá <b>{tradeSummary(tradeIn.get_spaces, tradeIn.get_money)}</b>.</p>
				<div class="row">
					<button class="btn ghost" disabled={busy} onclick={() => send({ type: 'reject' })}>Recusar</button>
					<button class="btn gold" disabled={busy} onclick={() => send({ type: 'accept' })}>Aceitar</button>
				</div>
			</div>
		{:else if tradeOut}
			<div class="trade-in">
				<p>Proposta para <b>{first(tradeOut.to)}</b>: você dá {tradeSummary(tradeOut.give_spaces, tradeOut.give_money)} e recebe {tradeSummary(tradeOut.get_spaces, tradeOut.get_money)}.</p>
				<button class="btn ghost" disabled={busy} onclick={() => send({ type: 'cancel' })}>Cancelar proposta</button>
			</div>
		{/if}

		{#if match.phase === 'over'}
			<p class="status">Fim da partida.</p>
		{:else if match.phase === 'auction' && au}
			<div class="auction">
				<button class="what" onclick={() => openSpace(au.space)}>
					<span class="k">Leilão</span>
					<b>{spaceName(au.space)}</b>
					<span class="k">Preço de tabela {money(match.board[au.space].price ?? 0)} · ver</span>
				</button>
				<div class="high">
					{#if au.bidder}
						{#if people[au.bidder]}<Avatar user={people[au.bidder]} size={28} radius={14} />{/if}
						<span><b>{money(au.high)}</b> · {Name(au.bidder)}</span>
					{:else}
						<span>Ninguém deu lance ainda. Mínimo: {money(10)}.</span>
					{/if}
				</div>
				{#if !playing}
					<p class="status">Você está assistindo.</p>
				{:else if auOut}
					<p class="status">Você saiu deste leilão. Esperando os outros…</p>
				{:else if au.bidder === me}
					<p class="status">Seu lance está ganhando. Esperando os outros…</p>
				{:else}
					<div class="row">
						{#each bids as v (v)}
							<button class="btn gold" disabled={busy} onclick={() => send({ type: 'bid', amount: v })}>{money(v)}</button>
						{/each}
						<button class="btn ghost" disabled={busy} onclick={() => send({ type: 'pass' })}>Sair</button>
					</div>
				{/if}
			</div>
		{:else if myTurn && match.phase === 'roll'}
			{#if mine?.in_jail}
				<p class="status">Você está preso na Djalma Batista (tentativa {(mine?.jail_tries ?? 0) + 1} de 3).</p>
				<div class="row">
					<button class="btn gold" disabled={busy} onclick={() => send({ type: 'roll' })}>Tentar uma dupla</button>
					<button class="btn ghost" disabled={busy || (mine?.cash ?? 0) < 50} onclick={() => send({ type: 'pay_jail' })}>Pagar R$ 50</button>
				</div>
				{#if hand.includes('habeas')}<button class="btn ghost block" disabled={busy} onclick={() => play('habeas')}>Usar habeas corpus</button>{/if}
			{:else}
				<button class="btn gold block big" disabled={busy} onclick={() => send({ type: 'roll' })}>{match.again ? 'Dupla! Jogar de novo' : 'Jogar dados'}</button>
				{#if hand.includes('catraia')}<button class="btn ghost block" disabled={busy} onclick={() => play('catraia')}>Usar a catraia expressa (no lugar dos dados)</button>{/if}
			{/if}
		{:else if myTurn && match.phase === 'buy' && pendingSpace}
			<button class="what" onclick={() => openSpace(match.pending)}>
				<span class="k">Você caiu em</span>
				<b>{pendingSpace.name}</b>
				<span class="k">Sem dono · ver o que cobra</span>
			</button>
			<div class="row">
				<button class="btn gold" disabled={busy || (mine?.cash ?? 0) < (pendingSpace.price ?? 0)} onclick={() => send({ type: 'buy' })}>Comprar por {money(pendingSpace.price ?? 0)}</button>
				<button class="btn ghost" disabled={busy} onclick={() => send({ type: 'decline' })}>Leiloar</button>
			</div>
		{:else if myTurn && match.phase === 'card' && match.choice}
			<p class="status">Você está atrás no ranking: escolha uma das duas cartas.</p>
			<div class="choices">
				{#each match.choice as id, k (id)}
					<button class="choice" disabled={busy} onclick={() => send({ type: 'choose', index: k })}>
						{#if cardById[id]}<CardFace card={cardById[id]} small />{/if}
					</button>
				{/each}
			</div>
		{:else if myTurn && match.phase === 'debt' && match.debt}
			<p class="status warn">
				Você deve <b>{money(match.debt.amount)}</b> ({match.debt.reason}) para {match.debt.to === '' ? 'o Fundo do Igarapé' : match.debt.to === 'bank' ? 'o banco' : first(match.debt.to)} e tem {money(mine?.cash ?? 0)}.
			</p>
			<div class="row">
				<button class="btn gold" disabled={busy || (mine?.cash ?? 0) < match.debt.amount} onclick={() => send({ type: 'pay' })}>Pagar</button>
				<button class="btn ghost" onclick={() => (panel = 'wallet')}>Vender ou hipotecar</button>
			</div>
			{#if confirmBankrupt}
				<div class="row">
					<button class="btn ghost" onclick={() => (confirmBankrupt = false)}>Voltar</button>
					<button class="btn danger" disabled={busy} onclick={() => send({ type: 'bankrupt' })}>Confirmar falência</button>
				</div>
			{:else}
				<button class="link" onclick={() => (confirmBankrupt = true)}>Não tem como pagar? Declarar falência</button>
			{/if}
		{:else if myTurn && match.phase === 'done'}
			<button class="btn gold block big" disabled={busy} onclick={() => send({ type: 'end' })}>Encerrar a vez</button>
			<p class="hint">Antes de encerrar: construa, negocie ou use cartas na Carteira e em Cartas.{match.discount ? ' Construção pela metade nesta vez!' : ''}</p>
		{:else if match.phase !== 'pick'}
			<p class="status">{waiting}</p>
		{/if}
		{#if error}<p class="error" role="alert" transition:fade={{ duration: ms(150) }}>{error}</p>{/if}
	</div>

	<nav class="tabs" aria-label="Painéis">
		<button onclick={() => (panel = 'wallet')}><span>Carteira</span><b>{money(mine?.cash ?? 0)}</b></button>
		<button onclick={() => (panel = 'cards')}><span>Cartas</span><b>{hand.length} na mão</b></button>
		<button onclick={() => openTrade()} disabled={!playing || match.phase === 'pick' || match.phase === 'over' || !!match.trade}><span>Trocar</span><b>Propor</b></button>
		<button onclick={() => (panel = 'rules')}><span>Regras</span><b>Como jogar</b></button>
	</nav>
</div>

<!-- Picking characters -->
{#if match.phase === 'pick'}
	<section class="pick" transition:fade={{ duration: ms(160) }} aria-labelledby="pick-title">
		<Title size={44} />
		<h1 id="pick-title">{mine?.char ? 'Esperando os outros escolherem…' : 'Escolha seu personagem'}</h1>
		<p class="muted">Cada pessoa joga com um bicho ou personagem da região. Sua foto aparece em cima dele no tabuleiro.</p>
		<div class="grid">
			{#each CHARS as c (c.id)}
				{@const owner = match.players.find((p) => p.char === c.id)}
				<button class="ch" class:mine={owner?.id === me} disabled={busy || !playing || (!!owner && owner.id !== me)} onclick={() => send({ type: 'pick', char: c.id })} aria-pressed={owner?.id === me}>
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					{@html charSvg(c.id, 56)}
					<span>{c.name}</span>
					{#if owner && people[owner.id]}<span class="taken"><Avatar user={people[owner.id]} size={22} radius={11} /></span>{/if}
				</button>
			{/each}
		</div>
		<p class="muted small">
			Faltam: {match.players.filter((p) => !p.char).map((p) => (p.id === me ? 'você' : first(p.id))).join(', ') || 'ninguém'}.
		</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>
{/if}

<!-- End of the match -->
{#if match.phase === 'over'}
	<section class="over" in:fly={{ y: 20, duration: ms(320) }}>
		<h1>{Name(match.winner)} venceu!</h1>
		<ol class="rank">
			{#each [...match.players].sort((a, b) => (a.out ? 1 : 0) - (b.out ? 1 : 0) || b.worth - a.worth) as p, k (p.id)}
				<li class:win={p.id === match.winner}>
					<span class="pos">{p.out ? '–' : k + 1}</span>
					{#if people[p.id]}<Avatar user={people[p.id]} size={30} radius={15} />{/if}
					<span class="nm">{p.id === me ? 'Você' : first(p.id)}</span>
					<b>{p.out ? 'Faliu' : money(p.worth)}</b>
				</li>
			{/each}
		</ol>
		{#if isHost}
			<button class="btn gold block" onclick={stop}>Jogar de novo</button>
		{:else}
			<p class="muted center">Esperando o host começar outra partida.</p>
		{/if}
		<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
	</section>
{/if}

{#if panel === 'space' && selected >= 0}
	<Sheet title={spaceName(selected)} onclose={close}>
		<Deed {match} space={selected} ownerName={match.owner[selected] ? Name(match.owner[selected]) : ''} />
		{#if match.owner[selected] === me}
			{@render manage(selected)}
		{/if}
	</Sheet>
{/if}

{#if panel === 'wallet'}
	<Sheet title="Sua carteira" onclose={close}>
		{#if mine}
			<div class="stats">
				<div><span>Dinheiro</span><b>{money(mine.cash)}</b></div>
				<div><span>Patrimônio</span><b>{money(mine.worth)}</b></div>
				<div><span>Posição</span><b>{mine.out ? 'Faliu' : `${mine.rank}º de ${ranking.length}`}</b></div>
			</div>
			{#if mine.behind && !mine.out}
				<p class="perk">Você está na metade de baixo do ranking: recebe R$ 300 na largada, escolhe entre duas cartas{match.last === me ? ' e paga metade do aluguel ao primeiro colocado' : ''}.</p>
			{/if}
			{#if match.discount && myTurn}<p class="perk">Construção pela metade até o fim desta vez.</p>{/if}
		{/if}
		{#if myProps.length === 0}
			<p class="muted">Você ainda não tem espaços. Caia num sem dono para comprar, ou ganhe um leilão.</p>
		{:else}
			<ul class="props">
				{#each myProps as { sp, i } (i)}
					<li>
						<button class="pname" onclick={() => openSpace(i)}>
							<i style="background:{sp.kind === 'prop' ? match.groups[sp.group].color : sp.kind === 'inst' ? '#39d0b8' : '#8fd3e8'}"></i>
							<span>
								<b>{sp.name}</b>
								<small>
									{#if match.mortgaged[i]}Hipotecado{:else}{sp.kind === 'prop' ? match.levels[match.level[i]] : ''} · cobra {sp.kind === 'inst' ? `${match.rent[i]}× dados` : money(match.rent[i])}{/if}
								</small>
							</span>
						</button>
						{@render manage(i)}
					</li>
				{/each}
			</ul>
		{/if}
		{#if !myTurn}<p class="muted small">Construir, vender e hipotecar só na sua vez.</p>{/if}
	</Sheet>
{/if}

{#snippet manage(i: number)}
	{#if can.build.has(i) || can.sell.has(i) || can.mortgage.has(i) || can.unmortgage.has(i)}
		<div class="acts">
			{#if can.build.has(i)}<button class="btn gold sm" disabled={busy} onclick={() => send({ type: 'build', space: i })}>Construir {money(buildCost(i))}</button>{/if}
			{#if can.sell.has(i)}<button class="btn ghost sm" disabled={busy} onclick={() => send({ type: 'sell', space: i })}>Vender +{money(match.groups[match.board[i].group].build / 2)}</button>{/if}
			{#if can.mortgage.has(i)}<button class="btn ghost sm" disabled={busy} onclick={() => send({ type: 'mortgage', space: i })}>Hipotecar +{money((match.board[i].price ?? 0) / 2)}</button>{/if}
			{#if can.unmortgage.has(i)}<button class="btn ghost sm" disabled={busy} onclick={() => send({ type: 'unmortgage', space: i })}>Tirar da hipoteca {money(unmortgageCost(match.board[i].price ?? 0))}</button>{/if}
		</div>
	{/if}
{/snippet}

{#if panel === 'cards'}
	<Sheet title="Cartas" onclose={close}>
		<h3 class="sub">Na sua mão</h3>
		{#if hand.length === 0}
			<p class="muted">Nenhuma carta guardada. As cartas marcadas “Guarde” vêm para cá.</p>
		{/if}
		{#each hand as id (id)}
			{#if cardById[id]}
				<CardFace card={cardById[id]} />
				{#if id === 'embargo' && embargoPick}
					<div class="acts">
						{#each embargoGroups as { g, k } (k)}
							<button class="btn sm" style="background:{g.color};color:#0b1311" disabled={busy} onclick={async () => { if (await send({ type: 'play', card: 'embargo', group: k })) close(); }}>{g.name}</button>
						{:else}
							<p class="muted small">Nenhum outro jogador tem bairros ainda.</p>
						{/each}
					</div>
				{:else if playable(id)}
					<button class="btn gold block" disabled={busy} onclick={() => play(id)}>Usar agora</button>
				{/if}
			{/if}
		{/each}
		{#each Object.entries(decks) as [key, d] (key)}
			<h3 class="sub">{d.name} <small>· {match.deck_sizes[key] ?? 0} no monte</small></h3>
			<div class="catalog">
				{#each match.cards.filter((c) => c.deck === key) as c (c.id)}
					<CardFace card={c} small />
				{/each}
			</div>
		{/each}
	</Sheet>
{/if}

{#if panel === 'rules'}
	<Sheet title="Como jogar" onclose={close}>
		<p class="river-now">
			Agora: <b>{match.cheia ? 'cheia' : 'vazante'}</b>, vira em {match.river_in} {match.river_in === 1 ? 'rodada' : 'rodadas'}. {riverText(match.cheia)} Fundo do Igarapé: <b>{money(match.pot)}</b>.
		</p>
		{#each rules as s (s.title)}
			<section class="rules">
				<h3 class="sub">{s.title}</h3>
				<ul>
					{#each s.items as item, k (k)}<li>{item}</li>{/each}
				</ul>
			</section>
		{/each}
		{#if isHost && match.phase !== 'over'}
			{#if confirmStop}
				<div class="row">
					<button class="btn ghost" onclick={() => (confirmStop = false)}>Voltar</button>
					<button class="btn danger" onclick={stop}>Encerrar para todos</button>
				</div>
			{:else}
				<button class="link" onclick={() => (confirmStop = true)}>Encerrar partida</button>
			{/if}
		{/if}
		<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
	</Sheet>
{/if}

{#if panel === 'player' && who}
	{@const p = match.players.find((x) => x.id === who)}
	{#if p}
		<Sheet title={p.id === me ? 'Você' : Name(p.id)} onclose={close}>
			<div class="pcard" style="--c:{colors[p.id]}">
				{#if people[p.id]}<Avatar user={people[p.id]} size={56} radius={28} />{/if}
				<!-- eslint-disable-next-line svelte/no-at-html-tags -->
				<span class="pchar">{@html charSvg(p.char, 44)}</span>
				<span>
					<b>{charById(p.char).name}</b>
					<small>{p.out ? 'Faliu' : `${p.rank}º lugar${p.behind ? ' · recebe ajudas de quem está atrás' : ''}`}{p.in_jail ? ' · preso na Djalma' : ''}</small>
				</span>
			</div>
			<div class="stats">
				<div><span>Dinheiro</span><b>{money(p.cash)}</b></div>
				<div><span>Patrimônio</span><b>{money(p.worth)}</b></div>
				<div><span>Cartas</span><b>{p.hand_count}</b></div>
			</div>
			<ul class="props">
				{#each match.board.map((sp, i) => ({ sp, i })).filter(({ i }) => match.owner[i] === p.id) as { sp, i } (i)}
					<li>
						<button class="pname" onclick={() => openSpace(i)}>
							<i style="background:{sp.kind === 'prop' ? match.groups[sp.group].color : sp.kind === 'inst' ? '#39d0b8' : '#8fd3e8'}"></i>
							<span><b>{sp.name}</b><small>{match.mortgaged[i] ? 'Hipotecado' : sp.kind === 'prop' ? match.levels[match.level[i]] : ''}</small></span>
						</button>
					</li>
				{:else}
					<li class="muted">Nenhum espaço ainda.</li>
				{/each}
			</ul>
			<div class="row">
				{#if p.id !== me && playing && !p.out && match.phase !== 'pick' && match.phase !== 'over' && !match.trade}
					<button class="btn gold" onclick={() => openTrade(p.id)}>Propor troca</button>
				{/if}
				{#if onplayer}<button class="btn ghost" onclick={() => onplayer?.(p.id)}>Ver perfil</button>{/if}
			</div>
		</Sheet>
	{/if}
{/if}

{#if panel === 'trade'}
	<TradeSheet
		{match}
		{me}
		{people}
		{colors}
		partner={tradeWith}
		{busy}
		onclose={close}
		onsend={async (a) => {
			if (await send(a)) close();
		}}
	/>
{/if}

<Announcements {announcer} {people} />

<style>
	.bm {
		position: fixed;
		inset: 0;
		display: flex;
		flex-direction: column;
		background: #0b1311;
		color: #f4efe6;
		font-family: var(--sans);
		padding-top: var(--safe-top);
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 6px 12px 4px;
	}
	.bar a {
		color: inherit;
		display: flex;
	}
	.chips {
		display: flex;
		gap: 6px;
		margin-left: auto;
	}
	.chip {
		font-size: 12px;
		font-weight: 700;
		padding: 5px 9px;
		border-radius: 999px;
		background: #17231f;
		color: #b7c2bb;
		white-space: nowrap;
		border: none;
		font-family: inherit;
	}
	.chip.river {
		background: #8fd3e8;
		color: #0b1311;
	}
	.chip.river.low {
		background: #c9a26b;
	}
	.bar-actions {
		display: flex;
		gap: 6px;
	}
	.pill {
		position: relative;
		width: 36px;
		height: 36px;
		border-radius: 999px;
		border: 1px solid #2a3833;
		background: #17231f;
		color: inherit;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.badge {
		position: absolute;
		top: -4px;
		right: -4px;
		min-width: 18px;
		height: 18px;
		border-radius: 9px;
		background: #e5383b;
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 0 4px;
	}
	.players {
		display: flex;
		gap: 6px;
		padding: 2px 12px 8px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.pl {
		flex: none;
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 4px 8px 4px 4px;
		border-radius: 12px;
		border: 2px solid transparent;
		background: #17231f;
		color: inherit;
		font: inherit;
		box-shadow: inset 0 -3px 0 var(--c);
	}
	.pl.turn {
		border-color: #f2c230;
		background: #26342f;
	}
	.pl.out {
		opacity: 0.45;
	}
	.ph {
		position: relative;
		display: flex;
	}
	.mini {
		position: absolute;
		right: -6px;
		bottom: -6px;
		line-height: 0;
	}
	.tx {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		line-height: 1.15;
	}
	.tx .nm {
		font-size: 12px;
		color: #b7c2bb;
	}
	.tx b {
		font-size: 13px;
		font-variant-numeric: tabular-nums;
	}
	.up {
		font-style: normal;
		color: #3fbf6f;
		font-weight: 800;
		margin-left: 3px;
	}
	.arena {
		position: relative;
		flex: 1;
		min-height: 0;
	}
	.ticker {
		position: absolute;
		left: 10px;
		right: 10px;
		top: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 3px;
		pointer-events: none;
	}
	.ticker li {
		align-self: flex-start;
		max-width: 100%;
		font-size: 12px;
		line-height: 1.3;
		color: #d8d0bf;
		background: rgba(11, 19, 17, 0.78);
		padding: 4px 8px;
		border-radius: 8px;
	}
	.ticker li.latest {
		font-size: 13px;
		color: #f4efe6;
		font-weight: 600;
	}
	.ticker li:not(.latest) {
		opacity: 0.75;
	}
	.cam {
		position: absolute;
		right: 8px;
		bottom: 8px;
		display: flex;
		gap: 6px;
	}
	.cam button {
		min-height: 36px;
		padding: 0 10px;
		border-radius: 999px;
		border: 1px solid #4a5a54;
		background: rgba(23, 35, 31, 0.9);
		color: #f4efe6;
		font: inherit;
		font-size: 12px;
		font-weight: 600;
	}
	.cam button[aria-pressed='true'] {
		border-color: #f2c230;
		color: #f2c230;
	}
	.dock {
		padding: 10px 12px 6px;
		display: flex;
		flex-direction: column;
		gap: 8px;
		background: #0e1714;
		border-top: 1px solid #2a3833;
		max-height: 52dvh;
		overflow-y: auto;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.row > :global(*) {
		flex: 1;
	}
	.btn {
		min-height: 48px;
		border-radius: 12px;
		border: 1px solid #4a5a54;
		background: transparent;
		color: #f4efe6;
		font: inherit;
		font-weight: 700;
		font-size: 15px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		padding: 0 12px;
		cursor: pointer;
	}
	.btn:disabled {
		opacity: 0.45;
	}
	.btn.gold {
		background: #f2c230;
		border-color: #f2c230;
		color: #14201c;
	}
	.btn.danger {
		background: #e23d3d;
		border-color: #e23d3d;
		color: #fff;
	}
	.btn.block {
		width: 100%;
	}
	.btn.big {
		min-height: 54px;
		font-size: 17px;
	}
	.btn.sm {
		min-height: 40px;
		font-size: 13px;
		padding: 0 10px;
	}
	.link {
		background: none;
		border: none;
		color: #b7c2bb;
		text-decoration: underline;
		font: inherit;
		font-size: 13px;
		min-height: 40px;
	}
	.status,
	.hint {
		margin: 0;
		font-size: 14px;
		color: #d8d0bf;
		text-align: center;
	}
	.hint {
		font-size: 12px;
		color: #b7c2bb;
	}
	.status.warn {
		color: #ffd2c7;
		text-align: left;
	}
	.error {
		margin: 0;
		color: #ff8a7a;
		font-size: 14px;
		text-align: center;
	}
	.what {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 2px;
		background: #17231f;
		border: 1px solid #2a3833;
		border-radius: 12px;
		padding: 8px 12px;
		color: inherit;
		font: inherit;
		text-align: left;
	}
	.what b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 22px;
	}
	.what .k {
		font-size: 12px;
		color: #b7c2bb;
	}
	.auction {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.high {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 15px;
	}
	.choices {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
	}
	.choice {
		border: none;
		background: none;
		padding: 0;
		text-align: left;
		font: inherit;
		color: inherit;
		cursor: pointer;
	}
	.trade-in {
		background: #26342f;
		border: 1px solid #f2c230;
		border-radius: 12px;
		padding: 10px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.trade-in p {
		margin: 0;
		font-size: 14px;
		line-height: 1.4;
	}
	.tabs {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 6px;
		padding: 6px 12px calc(8px + var(--safe-bottom));
		background: #0e1714;
	}
	.tabs button {
		min-height: 48px;
		border-radius: 12px;
		border: 1px solid #2a3833;
		background: #17231f;
		color: inherit;
		font: inherit;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 1px;
		min-width: 0;
	}
	.tabs button:disabled {
		opacity: 0.45;
	}
	.tabs span {
		font-size: 13px;
		font-weight: 700;
	}
	.tabs b {
		font-size: 11px;
		color: #b7c2bb;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		max-width: 100%;
	}

	/* picking characters */
	.pick {
		position: fixed;
		inset: 0;
		z-index: 50;
		background: #0b1311;
		overflow-y: auto;
		padding: calc(20px + var(--safe-top)) 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		color: #f4efe6;
	}
	.pick h1 {
		margin: 0;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 26px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 8px;
		max-width: 520px;
	}
	.ch {
		position: relative;
		background: #17231f;
		border: 2px solid #2a3833;
		border-radius: 14px;
		padding: 10px 4px 8px;
		color: inherit;
		font: inherit;
		font-weight: 700;
		font-size: 13px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		line-height: 0;
	}
	.ch span {
		line-height: 1.2;
	}
	.ch.mine {
		border-color: #f2c230;
		background: #26342f;
	}
	.ch:disabled:not(.mine) {
		opacity: 0.45;
	}
	.taken {
		position: absolute;
		top: 6px;
		right: 6px;
	}
	.muted {
		margin: 0;
		color: #b7c2bb;
		font-size: 14px;
	}
	.small {
		font-size: 12px;
	}
	.center {
		text-align: center;
	}

	/* end */
	.over {
		position: fixed;
		left: 12px;
		right: 12px;
		bottom: calc(12px + var(--safe-bottom));
		z-index: 45;
		max-width: 520px;
		margin: 0 auto;
		background: #121c19;
		border: 1px solid #f2c230;
		border-radius: 18px;
		padding: 16px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.over h1 {
		margin: 0;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 28px;
		color: #f2c230;
	}
	.rank {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.rank li {
		display: flex;
		align-items: center;
		gap: 8px;
		background: #17231f;
		border-radius: 10px;
		padding: 6px 10px;
	}
	.rank li.win {
		background: #3a3212;
	}
	.rank .pos {
		width: 18px;
		font-weight: 800;
	}
	.rank .nm {
		flex: 1;
	}

	/* sheets content */
	.stats {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	.stats div {
		background: #17231f;
		border-radius: 10px;
		padding: 8px;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.stats span {
		font-size: 11px;
		color: #b7c2bb;
	}
	.stats b {
		font-size: 15px;
		font-variant-numeric: tabular-nums;
	}
	.perk {
		margin: 0;
		background: #183126;
		border: 1px solid #2f5a44;
		border-radius: 10px;
		padding: 8px 10px;
		font-size: 13px;
		line-height: 1.4;
		color: #dff2e6;
	}
	.props {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.props li {
		background: #17231f;
		border-radius: 12px;
		padding: 8px;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.pname {
		display: flex;
		align-items: center;
		gap: 10px;
		background: none;
		border: none;
		color: inherit;
		font: inherit;
		text-align: left;
		padding: 2px;
		min-height: 40px;
	}
	.pname i {
		width: 10px;
		height: 32px;
		border-radius: 4px;
		flex: none;
	}
	.pname span {
		display: flex;
		flex-direction: column;
	}
	.pname small {
		color: #b7c2bb;
		font-size: 12px;
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.sub {
		margin: 6px 0 0;
		font-size: 13px;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #b7c2bb;
	}
	.sub small {
		text-transform: none;
		letter-spacing: 0;
	}
	.catalog {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.rules ul {
		margin: 4px 0 0;
		padding-left: 18px;
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 14px;
		line-height: 1.45;
	}
	.river-now {
		margin: 0;
		background: #17231f;
		border-radius: 10px;
		padding: 8px 10px;
		font-size: 13px;
		line-height: 1.4;
	}
	.pcard {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.pcard span {
		display: flex;
		flex-direction: column;
	}
	.pcard small {
		color: #b7c2bb;
	}
	.pchar {
		line-height: 0;
	}
</style>
