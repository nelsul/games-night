<script lang="ts">
	// A Fofoca match. Everything shown comes from the server's view for this player; this
	// file never decides a rule. Who lives behind each closed window only arrives for the
	// two Fontes (and for everyone once the match is over).
	import { fade, fly, scale } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { feel, haptic, ms, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import Title from './Title.svelte';
	import WindowArt from './art/WindowArt.svelte';
	import { fit, split } from './fit';
	import { groups, sindicoColor, type GameEvent, type MatchView, type WindowView } from './types';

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
	const name = (id?: string) => (!id ? 'Alguém' : id === me ? 'você' : (people[id]?.name ?? 'Alguém').split(' ')[0]);
	const Name = (id?: string) => {
		const n = name(id);
		return n.charAt(0).toUpperCase() + n.slice(1);
	};
	const group = (t: number) => groups[t] ?? groups[0];

	const playing = $derived(match.turn);
	const myTurn = $derived(match.my_team === playing && match.phase !== 'over');
	const canClue = $derived(myTurn && match.is_fonte && match.phase === 'clue');
	const canOpen = $derived(myTurn && !match.is_fonte && match.phase === 'guess');
	const fonteOf = (t: number) => match.teams[t]?.fonte;

	let error = $state('');
	let busy = $state(false);
	let confirmStop = $state(false);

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

	async function stop() {
		confirmStop = false;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	function onkeydown(e: KeyboardEvent) {
		if (confirmStop && e.key === 'Escape') confirmStop = false;
	}

	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	// ---- The Fonte writes the clue ----
	let clueWord = $state('');
	let clueNumber = $state(1);
	const clueOk = $derived(/^[\p{L}-]{2,24}$/u.test(clueWord.trim()));
	async function giveClue(e: SubmitEvent) {
		e.preventDefault();
		if (await send({ type: 'clue', word: clueWord.trim(), number: clueNumber })) {
			sound('push');
			haptic('select');
			clueWord = '';
			clueNumber = 1;
		}
	}

	// ---- Vizinhos open windows ----
	let selected = $state(-1);
	$effect(() => {
		// A window opened (by anyone) or a turn change drops the pick.
		if (selected >= 0 && (!canOpen || match.windows[selected]?.open)) selected = -1;
	});
	function tapWindow(i: number) {
		if (!canOpen || match.windows[i].open) return;
		sound('tap');
		selected = selected === i ? -1 : i;
	}
	async function openSelected() {
		const i = selected;
		if (i < 0) return;
		await send({ type: 'open', window: i });
	}
	async function pass() {
		if (await send({ type: 'pass' })) sound('select');
	}

	// ---- What happened: announcements and sounds ----
	const announcer = new Announcer(() => match.phase);
	let lastSeq = -1;
	$effect(() => {
		const events = match.events;
		const newest = events.length ? events[events.length - 1].seq : 0;
		if (lastSeq < 0) {
			// Joining (or reloading) mid-match: no replay of the past.
			lastSeq = newest;
			return;
		}
		for (const e of events) {
			if (e.seq <= lastSeq) continue;
			react(e);
		}
		lastSeq = newest;
	});

	function react(e: GameEvent) {
		const g = group(e.team);
		switch (e.type) {
			case 'clue':
				sound('turn');
				announcer.push({
					kicker: `Fofoca do ${g.short}`,
					title: `${(e.word ?? '').toUpperCase()} · ${e.number}`,
					text: e.team === match.my_team && !match.is_fonte ? `Vocês podem abrir até ${(e.number ?? 0) + 1} janelas.` : `${Name(e.player)} soltou a fofoca.`,
					tone: g.color,
					faces: e.player ? [e.player] : [],
					phase: 'guess'
				});
				break;
			case 'open':
				if (e.owner === 'sindico') {
					sound('lose');
					haptic('warning');
				} else if (e.owner === `team${e.team}`) {
					sound('reveal');
					haptic('select');
				} else {
					sound('rollback');
				}
				break;
			case 'win': {
				const won = e.team === match.my_team;
				sound(won ? 'win' : 'lose');
				announcer.push({
					kicker: e.reason === 'sindico' ? 'O síndico apareceu!' : 'Fofoca completa',
					title: `${g.name} venceu!`,
					text:
						e.reason === 'sindico'
							? `A ${group(1 - e.team).name} abriu a janela do síndico.`
							: 'Acharam todos os vizinhos da turma.',
					tone: e.reason === 'sindico' ? sindicoColor : g.color,
					faces: match.teams[e.team]?.players ?? []
				});
				break;
			}
		}
	}

	function story(e: GameEvent): string {
		const g = group(e.team);
		switch (e.type) {
			case 'start':
				return `A ${g.name} começa. A Fonte é ${name(e.player)}.`;
			case 'clue':
				return `${Name(e.player)} (${g.short}): “${e.word}”, ${e.number}.`;
			case 'open': {
				const who =
					e.owner === 'sindico'
						? 'o síndico!'
						: e.owner === 'nobody'
							? 'ninguém em casa.'
							: e.owner === `team${e.team}`
								? `um vizinho do ${g.short}.`
								: `um vizinho do ${group(1 - e.team).short}.`;
				return `${Name(e.player)} abriu ${(e.word ?? '').toUpperCase()}: ${who}`;
			}
			case 'pass':
				return `${Name(e.player)} passou a vez do ${g.short}.`;
			case 'win':
				return `${g.name} venceu.`;
		}
		return '';
	}
	const recent = $derived([...match.events].reverse().slice(0, 3));

	// ---- Looks ----
	// Where each word may break in two, if its window is too narrow for it (fit.ts).
	const pieces = $derived(match.windows.map((w) => split(w.word)));
	function ownerColor(w: WindowView): string | undefined {
		if (w.owner === 'team0') return groups[0].color;
		if (w.owner === 'team1') return groups[1].color;
		if (w.owner === 'sindico') return sindicoColor;
		return undefined;
	}
	const waitingText = $derived.by(() => {
		const g = group(playing);
		if (match.phase === 'clue') {
			return myTurn ? `${Name(fonteOf(playing))} está pensando na fofoca…` : `A Fonte do ${g.short} está pensando na fofoca…`;
		}
		if (myTurn && match.is_fonte) return 'Agora é com os vizinhos. Bico calado!';
		return `A turma do ${g.short} está abrindo janelas…`;
	});
</script>

<svelte:window {onkeydown} />

<div class="ff" style="--c0:{groups[0].color}; --c1:{groups[1].color}; --now:{group(playing).color}">
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={26} />
		<span class="bar-actions">
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	<!-- Who is playing and what is going on; beside the building on a wide screen -->
	<div class="top">
		<!-- The two groups: who is in each, the Fonte, and how many neighbors are left -->
		<section class="groups" aria-label="Turmas">
			{#each match.teams as t, i (i)}
				<div class="group" class:active={i === playing && match.phase !== 'over'} class:mine={i === match.my_team} style="--g:{group(i).color}">
					<div class="g-top">
						<strong>{group(i).short}</strong>
						{#if i === match.my_team}<span class="you">sua turma</span>{/if}
						{#key t.left}
							<b class="left" in:scale={{ start: 1.6, duration: ms(260), easing: backOut }} aria-label="Faltam {t.left}">{t.left}</b>
						{/key}
					</div>
					<div class="faces">
						{#each t.players as p (p)}
							<button class="face" class:fonte={p === t.fonte} onclick={() => onplayer?.(p)} aria-label="{Name(p)}{p === t.fonte ? ', Fonte' : ''}">
								<Avatar user={people[p]} size={26} radius={13} />
							</button>
						{/each}
					</div>
					<span class="g-sub">faltam {t.left} de {t.total}</span>
				</div>
			{/each}
		</section>

		{#if match.phase !== 'over'}
			<!-- The clue being played, or who is thinking -->
			{#if match.clue}
				{@const c = match.clue}
				<div class="clue" style="--g:{group(c.team).color}" in:fly={{ y: -8, duration: ms(220) }}>
					<span class="bubble">“{c.word}”</span>
					<span class="num">{c.number}</span>
					<span class="clue-left small">{c.left} {c.left === 1 ? 'janela' : 'janelas'} ainda</span>
				</div>
			{:else}
				<p class="waiting">{waitingText}</p>
			{/if}
		{/if}

		{#if match.is_fonte && match.phase !== 'over'}
			<p class="legend small">
				Só você vê: <span class="sw" style="--s:var(--c0)"></span>301 <span class="sw" style="--s:var(--c1)"></span>302
				<span class="sw" style="--s:{sindicoColor}"></span>síndico <span class="sw empty"></span>ninguém
			</p>
		{/if}
	</div>

	<!-- The building -->
	<section class="facade" class:picking={canOpen} aria-label="Fachada do prédio">
		{#each match.windows as w, i (i)}
			{@const color = ownerColor(w)}
			{@const p = pieces[i]}
			<button
				class="win {w.owner ?? 'unknown'}"
				class:open={w.open}
				class:keyed={!w.open && !!w.owner}
				class:sel={selected === i}
				style="--o:{color ?? 'transparent'}"
				disabled={!canOpen || w.open}
				onclick={() => tapWindow(i)}
				aria-pressed={selected === i}
				aria-label="{w.word}{w.open ? (w.owner === 'nobody' ? ': ninguém em casa' : w.owner === 'sindico' ? ': síndico' : `: vizinho do ${w.owner === 'team0' ? '301' : '302'}`) : ''}"
			>
				{#if w.open}
					<span class="who" in:scale={{ start: 0.6, duration: ms(280), easing: backOut }}>
						<WindowArt kind={w.owner === 'team0' || w.owner === 'team1' || w.owner === 'sindico' ? w.owner : 'nobody'} size={30} />
					</span>
				{/if}
				<span class="word" use:fit={`${w.word} ${w.open}`}
					>{#if p}{p.head}<span class="dash" class:soft={!p.hard}>-</span><span class="tail">{p.tail}</span>{:else}{w.word}{/if}</span
				>
			</button>
		{/each}
	</section>

	<!-- What to do about it, and what happened -->
	<div class="side">
		{#if match.phase === 'over'}
			<section class="over" in:fly={{ y: 16, duration: ms(320) }} style="--g:{group(match.winner).color}">
				<h1>{group(match.winner).name} venceu!</h1>
				<p class="muted">
					{match.reason === 'sindico' ? `A turma do ${group(1 - match.winner).short} abriu a janela do síndico.` : 'Acharam todos os vizinhos da turma.'}
					Agora todo mundo vê quem morava onde.
				</p>
				{#if isHost}
					<button class="btn primary block" onclick={stop}>Jogar de novo</button>
				{:else}
					<p class="muted center small">Esperando o host começar outra partida.</p>
				{/if}
				<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
			</section>
		{/if}

		<!-- The dock: what this person can do now -->
		{#if match.phase !== 'over'}
			<div class="dock" class:still={canClue}>
				{#if canClue}
					<form class="clue-form" onsubmit={giveClue}>
						<label for="clue-word" class="small">Sua fofoca: uma palavra e quantas janelas têm a ver com ela</label>
						<input
							id="clue-word"
							class="clue-input"
							autocomplete="off"
							autocapitalize="none"
							spellcheck="false"
							maxlength="24"
							placeholder="uma palavra"
							bind:value={clueWord}
						/>
						<div class="numbers" role="radiogroup" aria-label="Quantas janelas">
							{#each [1, 2, 3, 4, 5, 6, 7, 8, 9] as n (n)}
								<button type="button" role="radio" aria-checked={clueNumber === n} class:on={clueNumber === n} onclick={() => (clueNumber = n)}>{n}</button>
							{/each}
						</div>
						<button class="btn primary block" disabled={!clueOk || busy}>Soltar a fofoca</button>
					</form>
				{:else if canOpen}
					{#if selected >= 0}
						<button class="btn primary block" disabled={busy} onclick={openSelected}>Abrir {match.windows[selected].word.toUpperCase()}</button>
					{:else}
						<p class="hint">
							Conversem e <span class="toque">toquem</span><span class="clique">cliquem</span> na janela que acham que é da turma.
						</p>
					{/if}
					{#if match.clue && match.clue.opened > 0}
						<button class="btn ghost block" disabled={busy} onclick={pass}>Passar a vez</button>
					{/if}
				{/if}
			</div>
		{/if}

		{#if error}<p class="error" role="alert" transition:fade={{ duration: ms(150) }}>{error}</p>{/if}

		<ol class="story" aria-live="polite">
			{#each recent as e, i (e.seq)}
				<li class:latest={i === 0} in:fly={{ y: -8, duration: ms(200) }}>{story(e)}</li>
			{/each}
		</ol>

		{#if match.clues.length}
			<section class="history" aria-label="Fofocas da partida">
				<strong class="small">Fofocas</strong>
				<ul>
					{#each match.clues as c, i (i)}
						<li style="--g:{group(c.team).color}">{c.word} <b>{c.number}</b>{#if c.opened}<span class="small"> · {c.opened} {c.opened === 1 ? 'aberta' : 'abertas'}</span>{/if}</li>
					{/each}
				</ul>
			</section>
		{/if}

		{#if isHost && match.phase !== 'over'}
			<button class="link" onclick={() => (confirmStop = true)}>Encerrar partida</button>
		{/if}
	</div>
</div>

<!-- Asked in the middle of the screen: the link is at the very end of the page. -->
{#if confirmStop && isHost && match.phase !== 'over'}
	<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="ff-stop-title" transition:fade={{ duration: ms(150) }}>
		<button class="sheet-close" tabindex="-1" aria-label="Fechar" onclick={() => (confirmStop = false)}></button>
		<div class="sheet-card" in:fly={{ y: 60, duration: ms(260) }}>
			<h2 id="ff-stop-title">Encerrar a partida?</h2>
			<p class="muted">Todo mundo volta para o lobby e a partida não conta.</p>
			<button class="btn danger block" onclick={stop}>Encerrar</button>
			<button class="btn ghost block" onclick={() => (confirmStop = false)} {@attach (b) => b.focus()}>Continuar jogando</button>
		</div>
	</div>
{/if}

<Announcements {announcer} {people} />

<style>
	/* The game's colors, also for the dialog, which sits outside .ff. */
	.ff,
	.sheet {
		--night: #120d24;
		--wall: #2b2142;
		--brick: #3b2f55;
		--cream: #fff3d6;
		--muted-f: #b9acd6;
	}
	.ff {
		min-height: 100dvh;
		padding: calc(4px + var(--safe-top)) 14px calc(24px + var(--safe-bottom));
		background:
			radial-gradient(120% 50% at 50% 0%, #2a1f4a, var(--night) 70%),
			var(--night);
		color: var(--cream);
		display: flex;
		flex-direction: column;
		gap: 10px;
		font-family: var(--sans);
	}
	.bar {
		height: 48px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.bar a {
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		color: inherit;
	}
	.bar-actions {
		display: flex;
		gap: 6px;
	}
	.pill {
		position: relative;
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		border-radius: 999px;
		border: 1px solid #4a3d6a;
		background: rgba(0, 0, 0, 0.25);
		color: var(--cream);
		cursor: pointer;
	}
	.badge {
		position: absolute;
		top: 2px;
		right: 2px;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		border-radius: 999px;
		background: var(--c0);
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		display: grid;
		place-items: center;
	}

	.groups {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
	}
	.group {
		padding: 8px 10px;
		border-radius: 14px;
		border: 2px solid transparent;
		background: rgba(255, 255, 255, 0.05);
		display: flex;
		flex-direction: column;
		gap: 6px;
		transition:
			border-color 0.2s,
			background 0.2s;
	}
	.group.active {
		border-color: var(--g);
		background: color-mix(in srgb, var(--g) 14%, transparent);
	}
	.g-top {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.g-top strong {
		font-family: var(--display);
		font-size: 24px;
		letter-spacing: 1px;
		color: var(--g);
		line-height: 1;
	}
	.you {
		font-size: 10px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 0.5px;
		padding: 2px 6px;
		border-radius: 999px;
		background: var(--g);
		color: #1b1530;
	}
	.left {
		margin-left: auto;
		font-family: var(--display);
		font-size: 28px;
		line-height: 1;
	}
	.faces {
		display: flex;
		flex-wrap: wrap;
		gap: 3px;
	}
	.face {
		position: relative;
		padding: 0;
		border: 2px solid transparent;
		border-radius: 50%;
		background: none;
		cursor: pointer;
	}
	.face.fonte {
		border-color: #ffd166;
	}
	.face.fonte::after {
		content: '💬';
		position: absolute;
		right: -7px;
		top: -8px;
		font-size: 12px;
	}
	.g-sub {
		font-size: 11px;
		color: var(--muted-f);
	}

	.clue {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 12px;
		border-radius: 14px;
		background: color-mix(in srgb, var(--g) 18%, #1b1530);
		border: 1px solid color-mix(in srgb, var(--g) 60%, transparent);
	}
	.bubble {
		font-family: var(--display);
		font-size: 30px;
		letter-spacing: 1px;
		line-height: 1;
		text-transform: uppercase;
		overflow: hidden;
		text-overflow: ellipsis;
		min-width: 0;
	}
	.num {
		flex-shrink: 0;
		width: 36px;
		height: 36px;
		border-radius: 50%;
		background: var(--g);
		color: #1b1530;
		font-family: var(--display);
		font-size: 24px;
		display: grid;
		place-items: center;
	}
	.clue-left {
		margin-left: auto;
		flex-shrink: 0;
		color: var(--muted-f);
	}
	.waiting {
		margin: 0;
		padding: 12px;
		border-radius: 14px;
		background: rgba(255, 255, 255, 0.05);
		text-align: center;
		font-size: 14px;
		color: var(--muted-f);
	}
	.legend {
		margin: 0;
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 4px 6px;
		color: var(--muted-f);
	}
	.sw {
		display: inline-block;
		width: 12px;
		height: 12px;
		border-radius: 3px;
		background: var(--s);
		margin-left: 4px;
	}
	.sw.empty {
		background: none;
		border: 2px solid #5a4f78;
	}

	.facade {
		display: grid;
		grid-template-columns: repeat(5, 1fr);
		gap: 6px;
		padding: 10px 8px;
		border-radius: 10px;
		background:
			repeating-linear-gradient(0deg, transparent 0 13px, rgba(0, 0, 0, 0.12) 13px 14px),
			var(--brick);
		box-shadow: inset 0 0 0 4px #4a3d6a;
	}
	.win {
		position: relative;
		aspect-ratio: 1.05;
		padding: 4px 2px;
		border-radius: 6px;
		border: 2px solid #4a3d6a;
		background: linear-gradient(180deg, #1d1733, #2a2246);
		color: var(--cream);
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-end;
		overflow: hidden;
		cursor: default;
		font: inherit;
		/* Its word is sized against it (cqi below, and fit.ts). */
		container-type: inline-size;
		transition:
			transform 0.15s,
			border-color 0.15s,
			box-shadow 0.15s;
	}
	.win:disabled {
		opacity: 1;
	}
	.picking .win:not(.open) {
		cursor: pointer;
	}
	.picking .win:not(.open):active {
		transform: scale(0.96);
	}
	.win.keyed {
		border-color: var(--o);
		box-shadow: inset 0 -18px 18px -10px color-mix(in srgb, var(--o) 55%, transparent);
	}
	.win.keyed.nobody {
		border-color: #4a3d6a;
		border-style: dashed;
	}
	.win.sel {
		border-color: #ffd166;
		box-shadow:
			0 0 0 2px #ffd166,
			0 0 18px rgba(255, 209, 102, 0.55);
		transform: translateY(-2px);
	}
	.win.open {
		background: var(--o);
		border-color: var(--o);
	}
	.win.open.nobody {
		background: #3a3350;
		border-color: #3a3350;
	}
	.win.open .word {
		color: #1b1530;
		background: rgba(255, 243, 214, 0.85);
		border-radius: 4px;
		padding: 0 3px;
	}
	.win.open.nobody .word {
		color: var(--muted-f);
		background: none;
		text-decoration: line-through;
	}
	.who {
		position: absolute;
		top: 2px;
		left: 50%;
		transform: translateX(-50%);
		display: flex;
	}
	.word {
		position: relative;
		max-width: 100%;
		/* At most about a third of the window; fit.ts shrinks it (--fit) until it fits. */
		font-size: calc(var(--fit, 1) * min(34cqi, 30px));
		font-family: var(--display);
		letter-spacing: 0.5px;
		line-height: 1;
		text-transform: uppercase;
		text-align: center;
		white-space: nowrap;
	}
	/* A long word on two lines (fit.ts): the dash ends the first, the tail is the second. */
	.dash.soft {
		display: none;
	}
	.word:global(.two) .dash {
		display: inline;
	}
	.word:global(.two) .tail {
		display: block;
	}

	.dock {
		position: sticky;
		bottom: calc(8px + var(--safe-bottom));
		z-index: 5;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.dock:empty {
		display: none;
	}
	/* The Fonte needs to see the whole building while writing: the form scrolls with the page. */
	.dock.still {
		position: static;
	}
	/* Said for a finger on a phone, for a mouse on a computer. */
	.clique {
		display: none;
	}
	.hint {
		margin: 0;
		padding: 10px 12px;
		border-radius: 12px;
		background: rgba(18, 13, 36, 0.92);
		text-align: center;
		font-size: 14px;
	}
	.clue-form {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 12px;
		border-radius: 16px;
		background: rgba(18, 13, 36, 0.96);
		border: 1px solid color-mix(in srgb, var(--now) 60%, transparent);
		box-shadow: 0 -8px 24px rgba(0, 0, 0, 0.4);
	}
	.clue-form label {
		color: var(--muted-f);
	}
	.clue-input {
		height: 50px;
		padding: 0 14px;
		border-radius: 12px;
		border: 2px solid #4a3d6a;
		background: #1b1530;
		color: var(--cream);
		font-family: var(--display);
		font-size: 26px;
		letter-spacing: 1px;
		text-transform: uppercase;
	}
	.clue-input:focus {
		outline: none;
		border-color: var(--now);
	}
	.numbers {
		display: grid;
		grid-template-columns: repeat(9, 1fr);
		gap: 4px;
	}
	.numbers button {
		height: 38px;
		border-radius: 10px;
		border: 1px solid #4a3d6a;
		background: #1b1530;
		color: var(--cream);
		font-family: var(--display);
		font-size: 20px;
		cursor: pointer;
	}
	.numbers button.on {
		background: var(--now);
		border-color: var(--now);
		color: #1b1530;
	}

	.btn {
		height: 52px;
		border-radius: 999px;
		border: none;
		font: inherit;
		font-weight: 800;
		font-size: 16px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		cursor: pointer;
	}
	.btn:disabled {
		opacity: 0.5;
		cursor: default;
	}
	.btn.block {
		width: 100%;
	}
	.btn.primary {
		background: var(--now);
		color: #1b1530;
	}
	.btn.ghost {
		background: rgba(18, 13, 36, 0.9);
		color: var(--cream);
		border: 1px solid #4a3d6a;
	}

	.over {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 16px;
		border-radius: 16px;
		background: color-mix(in srgb, var(--g) 16%, #1b1530);
		border: 2px solid var(--g);
	}
	.over h1 {
		margin: 0;
		font-family: var(--display);
		font-size: 34px;
		letter-spacing: 1px;
		color: var(--g);
	}
	.over p {
		margin: 0;
	}
	.over .btn.primary {
		background: var(--g);
	}

	.story {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
		font-size: 13px;
		color: var(--muted-f);
	}
	.story li.latest {
		color: var(--cream);
		font-weight: 600;
	}
	.history {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.history ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.history li {
		padding: 4px 10px;
		border-radius: 999px;
		border: 1px solid var(--g);
		font-size: 13px;
		text-transform: uppercase;
	}
	.history li b {
		color: var(--g);
	}
	.history li span {
		text-transform: none;
		color: var(--muted-f);
	}

	.error {
		margin: 0;
		padding: 10px 12px;
		border-radius: 12px;
		background: #3a1214;
		border: 1px solid #e5383b;
		color: #fff;
		font-size: 14px;
	}
	.muted {
		color: var(--muted-f);
	}
	.small {
		font-size: 12px;
	}
	.center {
		text-align: center;
	}
	.link {
		align-self: center;
		border: none;
		background: none;
		color: var(--muted-f);
		text-decoration: underline;
		font: inherit;
		font-size: 14px;
		cursor: pointer;
		padding: 8px;
	}
	.btn.danger {
		background: #e5383b;
		color: #fff;
	}

	/* The end-the-match question: a sheet from the bottom on a phone, a dialog in the
	   middle on a computer. */
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		background: rgba(0, 0, 0, 0.65);
		font-family: var(--sans);
	}
	.sheet-close {
		position: absolute;
		inset: 0;
		border: none;
		background: none;
		cursor: default;
	}
	.sheet-card {
		position: relative;
		width: 100%;
		max-width: 560px;
		padding: 22px 20px calc(22px + var(--safe-bottom));
		border-radius: 20px 20px 0 0;
		border: 1px solid #4a3d6a;
		border-bottom: none;
		background: #1b1530;
		color: var(--cream);
		display: flex;
		flex-direction: column;
		gap: 12px;
		text-align: center;
	}
	.sheet-card h2 {
		margin: 0;
		font-family: var(--display);
		font-weight: 400;
		font-size: 30px;
		letter-spacing: 1px;
	}
	.sheet-card p {
		margin: 0;
	}
	/* On a phone everything is one column, the building in the middle. */
	.top,
	.side {
		display: contents;
	}

	@media (hover: hover) and (pointer: fine) {
		.picking .win:not(.open):not(.sel):hover {
			border-color: color-mix(in srgb, #ffd166 70%, #4a3d6a);
		}
		.link:hover {
			color: var(--cream);
		}
		.toque {
			display: none;
		}
		.clique {
			display: inline;
		}
	}

	/* A computer, or a phone lying down: the building on the left, as big as the screen's
	   height allows, and everything else in a column beside it. Only that column grows past
	   the screen (a long history); the building stays in view. */
	@media (min-width: 900px), (orientation: landscape) and (max-height: 520px) {
		.ff {
			/* What the height leaves for the building: the page's padding, and on a computer
			   the bar above it and its gap. */
			--chrome: calc(24px + 48px + 12px + var(--safe-top) + var(--safe-bottom));
			/* The building's width for that height: five rows of windows 1.05 times wider
			   than tall, plus its gaps and padding (44px down, 40px across). */
			--board: calc((100dvh - var(--chrome) - 44px) * 1.05 + 40px);
			/* The column takes what the building leaves, between 300 and 380 px. */
			--column: clamp(300px, 100vw - var(--board) - 76px, 380px);
			display: grid;
			grid-template-columns: minmax(0, var(--board)) var(--column);
			grid-template-rows: auto auto 1fr;
			grid-template-areas:
				'bar bar'
				'board top'
				'board side';
			justify-content: center;
			align-items: start;
			gap: 12px 28px;
			padding: calc(4px + var(--safe-top)) 24px calc(20px + var(--safe-bottom));
		}
		.bar {
			grid-area: bar;
		}
		.top {
			grid-area: top;
		}
		.side {
			grid-area: side;
		}
		.top,
		.side {
			display: flex;
			flex-direction: column;
			gap: 10px;
			min-width: 0;
		}
		.facade {
			grid-area: board;
			position: sticky;
			top: calc(8px + var(--safe-top));
		}
		/* Bigger windows, bigger neighbors behind them. */
		.who :global(svg) {
			width: clamp(30px, 34cqi, 64px);
			height: auto;
		}
	}
	/* A phone lying down has no height to spare: the bar goes to the top of the column. */
	@media (orientation: landscape) and (max-height: 520px) {
		.ff {
			--chrome: calc(12px + var(--safe-top) + var(--safe-bottom));
			--column: clamp(260px, 100vw - var(--board) - 76px, 400px);
			grid-template-areas:
				'board bar'
				'board top'
				'board side';
			column-gap: 20px;
			padding: calc(4px + var(--safe-top)) max(14px, env(safe-area-inset-right)) calc(8px + var(--safe-bottom))
				max(14px, env(safe-area-inset-left));
		}
		.facade {
			top: calc(4px + var(--safe-top));
		}
		.g-sub {
			display: none;
		}
	}
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 420px;
			padding: 26px 24px 24px;
			border-radius: 18px;
			border-bottom: 1px solid #4a3d6a;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.win,
		.group {
			transition: none;
		}
	}
</style>
