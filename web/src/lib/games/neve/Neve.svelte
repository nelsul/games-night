<script lang="ts">
	// A journey of Antes da Neve. This file is the frame: it hands the server's view to the
	// controller (jogo.svelte.ts), picks the screen for the phase, and keeps the music, the
	// wind and the sheets that any screen can open.
	import { tick, untrack } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { api, type Room } from '$lib/api';
	import Icon from '$lib/components/Icon.svelte';
	import { feel, ms, saveFeel } from '$lib/feel.svelte';
	import Glifo from './art/Glifo.svelte';
	import { hush, rest, stay, unlock } from './audio/core';
	import { Music, musicWanted, saveMusicWanted } from './audio/music';
	import { Wind } from './audio/sfx';
	import { heroName, levelName } from './dados';
	import { glossario } from './glossario';
	import { Jogo, provide } from './jogo.svelte';
	import Calendario from './mapa/Calendario.svelte';
	import Tempo from './mapa/Tempo.svelte';
	import Alforje from './partes/Alforje.svelte';
	import Diario from './partes/Diario.svelte';
	import Ficha from './partes/Ficha.svelte';
	import Folha from './partes/Folha.svelte';
	import Graficos from './partes/Graficos.svelte';
	import Rolagem from './partes/Rolagem.svelte';
	import { rules } from './rules';
	import Abertura from './telas/Abertura.svelte';
	import Combate from './telas/Combate.svelte';
	import Encontro from './telas/Encontro.svelte';
	import Espolio from './telas/Espolio.svelte';
	import Estrada from './telas/Estrada.svelte';
	import Fim from './telas/Fim.svelte';
	import Preparo from './telas/Preparo.svelte';
	import Sino from './telas/Sino.svelte';
	import Title from './Title.svelte';
	import type { View } from './types';

	let {
		room,
		match,
		me,
		isHost,
		onroom,
		onchat,
		onleave,
		unread = 0,
		onmoment
	}: {
		room: Room;
		match: View;
		me: string;
		isHost: boolean;
		onroom: (r: Room) => void;
		onchat: () => void;
		onleave: () => void;
		unread?: number;
		onplayer?: (userId: string) => void;
		/** Asks the hub to keep its notices for later. */
		onmoment?: (on: boolean) => void;
	} = $props();

	const jogo = untrack(() => new Jogo($state.snapshot(match) as View, room, (r) => onroom(r)));
	provide(jogo);
	$effect.pre(() => {
		jogo.room = room;
		jogo.me = me;
		jogo.host = isHost;
	});
	$effect(() => {
		const next = $state.snapshot(match) as View;
		untrack(() => jogo.receive(next));
	});
	$effect(() => onmoment?.(jogo.finale));
	$effect(() => () => {
		jogo.stop();
		onmoment?.(false);
	});
	// Someone the host was playing for is back: their heroes are theirs again.
	let off = new Set<string>();
	$effect(() => {
		const now = new Set(room.players.filter((p) => !p.online).map((p) => p.id));
		const back = [...off].filter((id) => !now.has(id));
		off = now;
		untrack(() => jogo.giveBack(...jogo.v.heroes.filter((h) => back.includes(h.owner)).map((h) => h.id)));
	});

	// Someone on a keyboard loses their place when the button they pressed goes away: it goes on
	// from the next main button.
	let keys = false;
	let main: HTMLElement;
	$effect(() => {
		if (jogo.locked || !keys) return;
		void jogo.v;
		tick().then(() => {
			const at = document.activeElement;
			if (at && at !== document.body) return;
			const box = main?.querySelector('[role="dialog"]') ?? main;
			box?.querySelector<HTMLElement>('.nv-btn.main:not(:disabled), .nv-btn:not(:disabled)')?.focus({ preventScroll: true });
		});
	});

	/** The same from a keyboard. */
	function onskipkey(e: KeyboardEvent) {
		if (!jogo.held || !['Enter', ' ', 'Escape'].includes(e.key) || (e.target as Element).closest?.('header, [role="presentation"]')) return;
		e.stopPropagation();
		e.preventDefault();
		if (!e.repeat) jogo.skip();
	}
	// One guard for every screen, against the tap nobody meant. A second one in the same place soon
	// after the first (or after its answer, on a slow network) lands on whatever has just come up
	// there, and so does the one that was hurrying something that ended by itself. Going to another
	// button is never held back, nor is walking on the map.
	const HOLD = 500;
	const NEAR = 48;
	let tapped = { t: -HOLD, x: -999, y: -999 };
	let fresh = 0;
	$effect(() => {
		void v.phase;
		if (!jogo.held) fresh = performance.now();
	});
	$effect(() => {
		if (!jogo.busy) tapped.t = performance.now();
	});
	function early(e: MouseEvent): boolean {
		const on = e.target as Element;
		const button = on.closest('button');
		// From a keyboard there is no place: it is the button's.
		const r = !e.detail && button?.getBoundingClientRect();
		const [x, y] = r ? [r.x + r.width / 2, r.y + r.height / 2] : [e.clientX, e.clientY];
		const now = performance.now();
		if (now - tapped.t < HOLD && Math.hypot(x - tapped.x, y - tapped.y) < NEAR) return true;
		if (!jogo.held && now - fresh < HOLD && button && !on.closest('header, .map, .party')) return true;
		tapped = { t: now, x, y };
		return false;
	}
	/** A tap while something plays only skips it: it never lands on what was underneath. */
	function ontap(e: MouseEvent) {
		if (early(e)) {
			e.stopPropagation();
			e.preventDefault();
			// The echo of the tap that did something doesn't hurry what it did, either.
			if (performance.now() - tapped.t > 300) jogo.skip();
			return;
		}
		if (!jogo.playing || (e.target as Element).closest('header, [role="presentation"]')) return;
		if (jogo.held) {
			e.stopPropagation();
			e.preventDefault();
		}
		jogo.skip();
	}

	const v = $derived(jogo.v);
	const sheet = $derived(jogo.sheet);
	const snowing = $derived(v.season === 'neve');

	// ---- Sound ----
	const music = new Music();
	const wind = new Wind();
	let musicOn = $state(musicWanted());
	const tune = $derived.by((): [string, { snow?: boolean; build?: number }] => {
		const snow = snowing;
		if (!musicOn) return ['', {}];
		switch (v.phase) {
			case 'preparo':
				return ['tema', {}];
			case 'sino':
				return ['fogueira', {}];
			case 'fim':
				return [v.ending?.won ? 'vitoria' : 'derrota', {}];
			case 'encontro':
			case 'combate': {
				const defs = v.fight?.foes.map((f) => f.def) ?? v.meeting?.foes.map((f) => f.def) ?? [];
				const heart = v.fight?.foes.find((f) => f.def === 'coracao_da_invernia');
				// The bell's theme comes in, one part more for each quarter of her life gone.
				if (heart) return ['coracao', { build: Math.min(3, Math.floor((1 - heart.hp / heart.max) * 4)) }];
				if (defs.includes('invernia')) return ['manto', {}];
				const great = ['ceifador_de_palha', 'velha_galhada', 'barqueiro', 'uivante', 'ceifeira_de_geada', 'coruja_palida', 'lobo_magro', 'dama_do_silencio'];
				return [defs.some((d) => great.includes(d)) ? 'guardiao' : 'combate', {}];
			}
		}
		if (jogo.sheet?.kind === 'vila') return ['vila', {}];
		const busy = jogo.controlled.find((h) => h.busy)?.busy;
		if (busy?.kind === 'marco') return ['fogueira', {}];
		if (jogo.controlled.length && jogo.controlled.every((h) => h.done)) return ['fogueira', {}];
		const y = jogo.current?.y ?? v.region * 8;
		return [['trigal', 'bosque', 'charneca', 'serra'][Math.min(3, Math.floor(y / 8))], { snow }];
	});
	$effect(() => music.play(...tune));
	$effect(() => wind.set(snowing && feel.sound && v.phase !== 'fim'));
	$effect(() => {
		stay();
		return () => {
			music.destroy();
			wind.stop();
			rest();
		};
	});
	// Browsers only let sound start from a tap, so every one of them wakes it.
	function start() {
		music.sync();
		wind.set(snowing && feel.sound && v.phase !== 'fim');
	}
	function wake() {
		if (unlock()) start();
		else setTimeout(start, 250);
	}
	$effect(() => {
		const onhide = () => {
			hush(document.hidden);
			// Nothing goes on being drawn behind: coming back finds things as they are.
			if (document.hidden) jogo.skip();
			jogo.anim.clear();
			// The journey may have moved on meanwhile: the right track, once the sound is back.
			if (!document.hidden) setTimeout(start, 300);
		};
		document.addEventListener('visibilitychange', onhide);
		return () => document.removeEventListener('visibilitychange', onhide);
	});
	function flipMusic() {
		musicOn = !musicOn;
		saveMusicWanted(musicOn);
	}
	function flipSound() {
		feel.sound = !feel.sound;
		saveFeel();
	}

	// ---- The room ----
	let leaving = $state(false);
	let ending = $state(false);
	async function again() {
		ending = true;
		try {
			await api.post<Room>(`/rooms/${room.code}/stop`, {});
			onroom(await api.post<Room>(`/rooms/${room.code}/start`, {}));
		} catch (err) {
			jogo.fail(err);
		} finally {
			ending = false;
		}
	}
	async function toLobby() {
		ending = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`, {}));
		} catch (err) {
			jogo.fail(err);
		} finally {
			ending = false;
		}
	}
</script>

<svelte:window
	onpointerdown={() => {
		keys = false;
		wake();
	}}
	onkeydowncapture={onskipkey}
	onkeydown={() => {
		keys = true;
		wake();
	}}
/>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<main class="neve" bind:this={main} aria-busy={jogo.busy || jogo.playing} onclickcapture={ontap}>
	<header>
		<button class="round" onclick={() => ((leaving = false), jogo.open({ kind: 'menu' }))} aria-label="Menu"><Glifo nome="ajustes" size={22} /></button>
		<h1><Title size={34} ink /></h1>
		<button class="round" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}><Icon name="chat" size={21} />{#if unread}<i aria-hidden="true">{unread}</i>{/if}</button>
	</header>

	{#if jogo.stoodBy}<p class="stood">{jogo.person(jogo.stoodBy)} está jogando por você. É só fazer uma jogada para assumir de volta.</p>{/if}
	{#if v.phase === 'preparo'}<Preparo />
	{:else if v.phase === 'encontro' && v.meeting}<Encontro />
	{:else if v.phase === 'combate' && v.fight}<Combate />
	{:else if v.phase === 'espolio' && v.loot}<Espolio />
	{:else if v.phase === 'sino'}<Sino />
	{:else if v.phase === 'fim' && v.ending}<Fim onagain={again} onlobby={toLobby} busy={ending} />
	{:else if v.map}<Estrada />{/if}

	{#if v.phase !== 'combate'}<Rolagem />{/if}

	{#if sheet?.kind === 'alforje'}<Folha title="Alforje" onclose={jogo.close}><Alforje /></Folha>
	{:else if sheet?.kind === 'diario'}<Folha title="Diário" onclose={jogo.close}><Diario /></Folha>
	{:else if sheet?.kind === 'calendario'}<Folha title="Calendário" onclose={jogo.close}><Calendario full /></Folha>
	{:else if sheet?.kind === 'ficha' && jogo.hero(sheet.hero)}<Folha title={heroName(sheet.hero)} onclose={jogo.close}><Ficha hero={jogo.hero(sheet.hero)!} /></Folha>
	{:else if sheet?.kind === 'regras'}
		<Folha title="Como jogar" onclose={jogo.close}><ol class="rules">{#each rules as r, i (i)}<li>{r}</li>{/each}</ol>
			<h3>As palavras do jogo</h3>
			<dl class="words">{#each Object.entries(glossario) as [k, [name, text]] (k)}<div><dt>{name}</dt><dd>{text}</dd></div>{/each}</dl>
		</Folha>
	{:else if sheet?.kind === 'graficos'}<Folha title="Gráficos" onclose={jogo.close}><Graficos /></Folha>
	{:else if sheet?.kind === 'menu'}
		<Folha title="Antes da Neve" onclose={jogo.close}>
			<p class="nv-muted">Sala {room.code} · {levelName[v.difficulty]}</p>
			<button class="nv-row" onclick={() => jogo.open({ kind: 'regras' })}><Icon name="book" size={20} /><span class="grow"><b>Como jogar</b></span></button>
			<button class="nv-row" role="switch" aria-checked={musicOn} onclick={flipMusic}><Glifo nome="musica" size={22} /><span class="grow"><b>Música</b></span><span>{musicOn ? 'Ligada' : 'Desligada'}</span></button>
			<button class="nv-row" role="switch" aria-checked={feel.sound} onclick={flipSound}><Icon name={feel.sound ? 'sound' : 'mute'} size={20} /><span class="grow"><b>Efeitos</b></span><span>{feel.sound ? 'Ligados' : 'Desligados'}</span></button>
			<button class="nv-row" onclick={() => jogo.open({ kind: 'graficos' })}><Glifo nome="ajustes" size={22} /><span class="grow"><b>Gráficos</b><small>A luta e o mapa, do seu jeito</small></span></button>
			{#if isHost && v.phase === 'fim'}
				<button class="nv-btn" disabled={ending} onclick={toLobby}>Voltar ao lobby</button>
			{:else if isHost}
				{#if leaving}
					<p class="sure">Acabar agora encerra a jornada de todo mundo, sem volta.</p>
					<!-- On a short phone the sheet has no more room to grow: both come into sight. -->
					<div class="leaving" {@attach (node) => node.scrollIntoView({ block: 'end' })}>
						<button class="nv-btn main" onclick={() => (leaving = false)}>Continuar jogando</button>
						<button class="nv-btn danger" disabled={ending} onclick={toLobby}>Acabar a jornada</button>
					</div>
				{:else}<button class="nv-btn" onclick={() => (leaving = true)}>Acabar a jornada…</button>{/if}
			{:else}<button class="nv-btn" onclick={onleave}>Sair</button>{/if}
		</Folha>
	{/if}

	{#if jogo.term}
		{@const [name, text] = glossario[jogo.term]}
		<Folha title={name} onclose={() => (jogo.term = '')}><p class="term">{text}</p></Folha>
	{/if}

	{#if jogo.opening}<Abertura />{/if}

	{#each jogo.banner ? [jogo.banner] : [] as b (b.id)}
		<div class="banner {b.tone}" class:clear={b.clear} class:storm={b.storm} in:fade={{ duration: ms(b.storm ? 700 : 220) }} out:fade={{ duration: ms(b.storm ? 700 : 180) }}>
			{#if b.storm}<Tempo season="neve" storm="cheia" />{/if}
			<Glifo nome={b.glyph} size={46} />
			<h2>{b.title}</h2>
			<p>{b.text}</p>
		</div>
	{/each}

	<div class="toasts" aria-hidden="true">
		{#each jogo.toasts as t (t.id)}<p class={t.tone} in:fly={{ y: -10, duration: ms(180) }} out:fade={{ duration: ms(180) }}>{t.text}</p>{/each}
	</div>
	<p class="sr" aria-live="polite">{jogo.said}</p>
</main>

<style>
	:global(body:has(.neve)) {
		background: #f4ede0;
	}
	.neve {
		--nv-paper: #f4ede0;
		--nv-ink: #3b3a45;
		--nv-ink-2: #5f5e6c;
		--nv-line: #d5c9b1;
		--nv-ember: #a8501f;
		--nv-bronze: #b08d57;
		--nv-off-bg: #e4dccb;
		--nv-off: #5b5963;
		--nv-serif: 'Cormorant Garamond', Georgia, serif;
		position: relative;
		height: 100dvh;
		display: flex;
		flex-direction: column;
		overflow: clip;
		background: var(--nv-paper);
		color: var(--nv-ink);
		color-scheme: light;
		font-family: var(--sans);
		user-select: none;
		-webkit-user-select: none;
	}
	/* Cormorant's own figures are old-style (a 1 that reads as an I). The `font` shorthand resets
	   this in every rule that uses it, hence the !important. */
	.neve :global(*) {
		font-variant-numeric: lining-nums !important;
	}
	:global(:where(.neve) button) {
		font-family: inherit;
		color: inherit;
		cursor: pointer;
		touch-action: manipulation;
	}
	:global(:where(.neve) button:disabled) {
		cursor: default;
	}
	/* Not on what only holds the focus: a sheet, or the roll once it is answered. */
	.neve :global(:focus-visible:not([role='dialog'], [role='status'])) {
		outline: 3px solid #3b5a7a;
		outline-offset: 2px;
	}
	header {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: calc(2px + var(--safe-top)) 6px 2px;
	}
	h1 {
		margin: 0;
		font-size: 0;
	}
	.round {
		position: relative;
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		border: 0;
		background: none;
	}
	.round i {
		position: absolute;
		top: 3px;
		right: 2px;
		min-width: 17px;
		padding: 0 4px;
		border-radius: 9px;
		background: var(--nv-ember);
		color: #fff;
		font: 700 11px/17px var(--sans);
	}
	:global(:where(.neve) .nv-btn) {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 7px;
		width: 100%;
		min-height: 48px;
		padding: 6px 14px;
		border: 1.5px solid var(--nv-ink);
		border-radius: 14px;
		background: #fffaf0;
		font-size: 15.5px;
		font-weight: 600;
		line-height: 1.15;
		text-align: center;
	}
	:global(:where(.neve) .nv-btn.main) {
		background: var(--nv-ember);
		border-color: var(--nv-ember);
		color: #fff6e6;
	}
	:global(:where(.neve) .nv-btn.small) {
		flex-wrap: wrap;
		min-height: 44px;
		padding: 5px 8px;
		border-width: 1px;
		border-radius: 12px;
		font-size: 13.5px;
	}
	:global(:where(.neve) .nv-btn small) {
		display: block;
		font-size: 11.5px;
		font-weight: 500;
	}
	:global(:where(.neve) .nv-btn.small > small) {
		width: 100%;
	}
	:global(:where(.neve) .nv-btn.icon) {
		width: 48px;
		padding: 0;
	}
	:global(:where(.neve) .nv-btn.on) {
		background: #fbe9d3;
		border-color: var(--nv-ember);
	}
	:global(:where(.neve) .nv-btn:disabled) {
		background: var(--nv-off-bg);
		border-color: #cfc4ad;
		color: var(--nv-off);
	}
	:global(:where(.neve) .nv-link) {
		align-self: center;
		min-height: 44px;
		padding: 0 12px;
		border: 0;
		background: none;
		color: var(--nv-ember);
		font-size: 14.5px;
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	:global(:where(.neve) .nv-row) {
		flex-shrink: 0;
		display: flex;
		align-items: center;
		gap: 12px;
		width: 100%;
		min-height: 56px;
		padding: 8px 12px;
		text-align: left;
		border: 1px solid var(--nv-line);
		border-radius: 14px;
		background: #fffaf0;
		font-size: 14px;
	}
	:global(:where(.neve) .nv-row .grow) {
		flex: 1;
		min-width: 0;
	}
	:global(:where(.neve) .nv-row b) {
		display: block;
		font: 600 18px/1.15 var(--nv-serif);
	}
	:global(:where(.neve) .nv-row small) {
		display: block;
		font-size: 13px;
		line-height: 1.3;
		color: var(--nv-ink-2);
	}
	:global(:where(.neve) .nv-row .nv-btn) {
		width: auto;
		flex: none;
	}
	:global(:where(.neve) button.nv-row:disabled) {
		background: var(--nv-off-bg);
		color: var(--nv-off);
	}
	:global(:where(.neve) button.nv-row:disabled small) {
		color: var(--nv-off);
	}
	:global(:where(.neve) .nv-card) {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 12px;
		border: 1px solid var(--nv-line);
		border-radius: 14px;
		background: #fbf5e8;
	}
	:global(:where(.neve) .nv-muted) {
		color: var(--nv-ink-2);
		font-size: 13.5px;
	}
	:global(:where(.neve) .nv-float) {
		position: absolute;
		left: 50%;
		top: 30%;
		z-index: 6;
		padding: 2px 9px;
		border-radius: 10px;
		background: var(--nv-ink);
		color: #fff;
		font: 700 15px/1.3 var(--sans);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
		pointer-events: none;
		animation: nv-rise 1.15s ease-out forwards;
	}
	:global(:where(.neve) .nv-float.mau) {
		background: #8a3d35;
	}
	/* Damage is a number, with nothing around it: the blow stays in sight. */
	:global(:where(.neve) .nv-float.dano) {
		padding: 0;
		background: none;
		color: #9c2f25;
		font-size: 27px;
		line-height: 1;
		font-weight: 800;
		text-shadow:
			2px 0 #fffaf0,
			-2px 0 #fffaf0,
			0 2px #fffaf0,
			0 -2px #fffaf0,
			1.5px 1.5px #fffaf0,
			-1.5px 1.5px #fffaf0,
			1.5px -1.5px #fffaf0,
			-1.5px -1.5px #fffaf0,
			0 3px 6px rgba(47, 42, 51, 0.45);
	}
	:global(:where(.neve) .nv-float.bom) {
		background: #35634d;
	}
	:global(:where(.neve) .nv-float.brasa) {
		background: var(--nv-ember);
	}
	@keyframes -global-nv-rise {
		from {
			transform: translate(-50%, 6px);
			opacity: 0;
		}
		/* It stands still while it is read: what comes a line over it never lands on it. */
		15%,
		72% {
			transform: translate(-50%, 0);
			opacity: 1;
		}
		to {
			transform: translate(-50%, -6px);
			opacity: 0;
		}
	}
	@keyframes -global-nv-shake {
		20% {
			transform: translateX(-6px);
		}
		45% {
			transform: translateX(5px);
		}
		70% {
			transform: translateX(-3px);
		}
	}
	.banner {
		position: absolute;
		inset: 0;
		z-index: 36;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 10px;
		padding: 30px;
		background: rgba(244, 237, 224, 0.94);
		text-align: center;
	}
	.banner h2 {
		margin: 0;
		font: 600 40px/1.05 var(--nv-serif);
	}
	.banner p {
		margin: 0;
		white-space: pre-line;
		max-width: 340px;
		text-wrap: balance;
		font-size: 16px;
		line-height: 1.45;
	}
	.banner.mau {
		background: rgba(52, 48, 66, 0.95);
		color: #f4ede0;
	}
	/* The snow over everything, and behind the words: what comes next is found under it. */
	.banner.storm > :global(:not(.tempo)) {
		position: relative;
		transition: opacity 0.2s;
	}
	/* On its way out: the next screen has a title of its own. */
	:global(.neve .banner.storm[inert] > :not(.tempo)) {
		opacity: 0;
	}
	.banner.storm {
		background: linear-gradient(#cfdbe4, #e9eff3 55%, #f4f7f9);
	}
	/* Over what it talks about, which goes on behind it. */
	.banner.clear {
		inset: auto 0 auto;
		top: 16%;
		padding: 22px 26px;
		background: linear-gradient(transparent, rgba(244, 237, 224, 0.94) 16%, rgba(244, 237, 224, 0.94) 84%, transparent);
	}
	.banner.clear h2 {
		font-size: 34px;
	}
	/* A low stage would be all title: in a fight it goes over the panel instead. */
	@media (max-height: 620px) {
		.banner.clear {
			top: 9%;
			gap: 4px;
			padding: 16px 20px 22px;
		}
		.banner.clear > :global(svg) {
			display: none;
		}
		.banner.clear p {
			max-width: none;
			font-size: 14.5px;
			line-height: 1.35;
		}
		.banner.clear.brasa {
			top: auto;
			bottom: 0;
			min-height: 212px;
			padding-block: 14px;
			background: var(--nv-paper);
		}
	}
	.stood {
		flex: none;
		margin: 0;
		padding: 7px 14px;
		background: #fbe9d3;
		font-size: 13.5px;
		text-align: center;
	}
	.term {
		margin: 0;
		font-size: 16px;
		line-height: 1.45;
	}
	.words {
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.words dt {
		font: 600 18px/1.2 var(--nv-serif);
	}
	.words dd {
		margin: 0;
		font-size: 14.5px;
		line-height: 1.4;
	}
	h3 {
		margin: 8px 0 0;
		font: 600 21px/1.2 var(--nv-serif);
	}
	.sure {
		margin: 0;
	}
	.leaving {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
		scroll-margin-bottom: 16px;
	}
	.leaving .nv-btn {
		padding-inline: 8px;
	}
	:global(:where(.neve) .nv-btn.danger) {
		border-color: #8a3d35;
		background: none;
		color: #8a3d35;
	}
	.toasts {
		position: absolute;
		top: calc(4px + var(--safe-top));
		left: 54px;
		right: 54px;
		z-index: 40;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		pointer-events: none;
	}
	.toasts p {
		margin: 0;
		max-width: 400px;
		padding: 7px 13px;
		border-radius: 12px;
		background: var(--nv-ink);
		color: #fff;
		font-size: 13.5px;
		line-height: 1.3;
		text-align: center;
	}
	.toasts .mau {
		background: #8a3d35;
	}
	.toasts .bom {
		background: #35634d;
	}
	.rules {
		margin: 0;
		padding-left: 22px;
		display: flex;
		flex-direction: column;
		gap: 10px;
		line-height: 1.45;
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: 0;
		overflow: hidden;
		clip-path: inset(50%);
	}
	@media (hover: hover) and (pointer: fine) {
		:global(:where(.neve) .nv-btn:not(:disabled):hover),
		:global(:where(.neve) button.nv-row:not(:disabled):hover) {
			filter: brightness(0.96);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		:global(:where(.neve) .nv-float) {
			animation-duration: 0.9s;
			animation-timing-function: step-end;
		}
	}

</style>
