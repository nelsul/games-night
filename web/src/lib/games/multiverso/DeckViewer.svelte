<script lang="ts">
	// A deck read card by card. The first page explains how to read a card; then there is one
	// page for each card, with what its seals mean. Swipe sideways or use the arrows.
	import { MediaQuery } from 'svelte/reactivity';
	import { fade } from 'svelte/transition';
	import Card from './Card.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { dialog } from '$lib/dialog';
	import { sealColor, sealHelp, sealNames, type CardInfo } from './types';

	let {
		cards,
		title,
		quick,
		onclose,
		onchoose,
		chosen = false
	}: {
		cards: CardInfo[];
		title: string;
		quick: boolean;
		onclose: () => void;
		onchoose?: () => void;
		chosen?: boolean;
	} = $props();

	// a mouse can't swipe the pages: it uses the buttons below
	const mouse = new MediaQuery('(hover: hover) and (pointer: fine)');
	let track = $state<HTMLElement | null>(null);
	let page = $state(0);
	const total = $derived(cards.length + 1);

	function onscroll() {
		if (track) page = Math.round(track.scrollLeft / track.clientWidth);
	}
	function go(i: number) {
		track?.scrollTo({ left: Math.max(0, Math.min(total - 1, i)) * (track?.clientWidth ?? 0), behavior: 'smooth' });
	}

	// numbered in the order they are listed: without the cost there is no gap
	const parts = $derived([
		{ name: 'Nome', text: 'O nome da criatura, da ação ou da reação.' },
		...(quick ? [] : [{ name: 'Custo', text: 'A energia que se gasta para jogar a carta.' }]),
		{
			name: 'Tipo e selos',
			text: 'Criatura fica na mesa e ataca. Ação funciona na hora e vai para o cemitério. Reação fica virada e dispara sozinha. Os selos coloridos dizem as palavras-chave e quando o efeito acontece.'
		},
		{ name: 'Efeito', text: 'O que a carta faz, sempre escrito por inteiro.' },
		{ name: 'Frase', text: 'A piada da carta: não muda o jogo.' },
		{ name: 'ATQ / PV', text: 'O ataque é o dano que a criatura causa ao atacar. PV é a vida dela. Um 3/2 ataca com 3 e tem 2 de vida.' }
	]);
	// the number of a part after the cost
	const num = (n: number) => (quick ? n - 1 : n);
</script>

<div class="dv" role="dialog" aria-modal="true" aria-label="Deck {title}" use:dialog={onclose} transition:fade={{ duration: 160 }}>
	<header>
		<strong>{title}</strong>
		<span class="pager">{page === 0 ? 'Como ler' : `${page} de ${cards.length}`}</span>
		<button class="pill" onclick={onclose} aria-label="Fechar"><Icon name="close" size={18} /></button>
	</header>

	<div class="track" bind:this={track} {onscroll}>
		<section class="leaf">
			<h2>Como ler uma carta</h2>
			<svg class="mock" viewBox="0 0 220 300" role="img" aria-label="Uma carta com as partes numeradas">
				<rect x="4" y="4" width="212" height="292" rx="14" fill="#10142a" stroke="#ffffff33" stroke-width="2" />
				<rect x="12" y="44" width="196" height="120" rx="8" fill="#2a2f66" />
				<rect x="14" y="12" width="150" height="26" rx="13" fill="#d6dbe8" />
				{#if !quick}<circle cx="186" cy="25" r="14" fill="#3a7cf0" />{/if}
				<rect x="14" y="170" width="192" height="20" rx="10" fill="#c3cadb" />
				<rect x="14" y="196" width="192" height="68" rx="8" fill="#0a0818" stroke="#3fe6ff55" />
				<path d="M24 210h130M24 222h110M24 234h120" stroke="#f4f1ff" stroke-width="4" stroke-linecap="round" opacity=".7" />
				<path d="M24 250h100" stroke="#b8b0d8" stroke-width="3" stroke-linecap="round" opacity=".6" />
				<rect x="150" y="262" width="58" height="26" rx="7" fill="#c5cbdb" />
				<g class="n">
					<circle cx="40" cy="25" r="10" /><text x="40" y="29" text-anchor="middle">1</text>
					{#if !quick}<circle cx="186" cy="25" r="10" /><text x="186" y="29" text-anchor="middle">2</text>{/if}
					<circle cx="40" cy="180" r="10" /><text x="40" y="184" text-anchor="middle">{num(3)}</text>
					<circle cx="190" cy="212" r="10" /><text x="190" y="216" text-anchor="middle">{num(4)}</text>
					<circle cx="40" cy="252" r="10" /><text x="40" y="256" text-anchor="middle">{num(5)}</text>
					<circle cx="179" cy="275" r="10" /><text x="179" y="279" text-anchor="middle">{num(6)}</text>
				</g>
			</svg>
			<ol class="parts">
				{#each parts as p, i (p.name)}
					<li><b>{i + 1}</b><span><strong>{p.name}</strong> {p.text}</span></li>
				{/each}
			</ol>
			<p class="swipe">{mouse.current ? 'Clique em Próxima para ver as cartas do deck' : 'Deslize para ver as cartas do deck →'}</p>
		</section>

		{#each cards as c (c.id)}
			<section class="leaf">
				<Card card={c} width={236} />
				<ul class="help">
					{#each c.seals ?? [] as s (s)}
						<li style="--k:{sealColor[s] ?? '#fff'}"><i>{sealNames[s]}</i><span>{sealHelp[s]}</span></li>
					{/each}
					{#if c.kind === 'creature'}
						<li style="--k:#e8ebf4"><i>{c.atk}/{c.hp}</i><span>{c.atk} de ataque e {c.hp} de vida.</span></li>
					{/if}
					{#if !quick}
						<li style="--k:#6ab0ff"><i>Custo {c.cost}</i><span>Gasta {c.cost} de energia para jogar.</span></li>
					{/if}
				</ul>
			</section>
		{/each}
	</div>

	<footer>
		<button class="btn btn-ghost" onclick={() => go(page - 1)} disabled={page === 0} aria-label="Carta anterior">‹ Anterior</button>
		{#if onchoose}
			<button class="btn btn-primary" onclick={onchoose} disabled={chosen}>{chosen ? 'Escolhido' : 'Escolher'}</button>
		{/if}
		<button class="btn btn-ghost" onclick={() => go(page + 1)} disabled={page >= total - 1} aria-label="Próxima carta">Próxima ›</button>
	</footer>
</div>

<style>
	.dv {
		position: fixed;
		inset: 0;
		z-index: 200;
		display: flex;
		flex-direction: column;
		background: #070b1af2;
		backdrop-filter: blur(6px);
		color: #eaf0ff;
		font-family: system-ui, 'Segoe UI', sans-serif;
	}
	header,
	footer {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: calc(8px + env(safe-area-inset-top, 0px)) 14px 8px;
	}
	footer {
		padding: 8px 14px calc(12px + env(safe-area-inset-bottom, 0px));
	}
	header strong {
		flex: 1;
		font-size: 17px;
	}
	.pager {
		font-size: 13px;
		font-weight: 700;
		color: #9fb3d6;
	}
	.pill {
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		border-radius: 999px;
		border: 1px solid #ffffff22;
		background: #ffffff0d;
		color: inherit;
	}
	footer .btn {
		flex: 1;
		min-height: 48px;
	}
	.track {
		flex: 1;
		min-height: 0;
		display: flex;
		overflow-x: auto;
		scroll-snap-type: x mandatory;
		scrollbar-width: none;
	}
	.track::-webkit-scrollbar {
		display: none;
	}
	/* not .page: that is the hub's page column (max-width 560px), which on a computer made the
	   leaves narrower than the track and the arrows skip cards */
	.leaf {
		flex: 0 0 100%;
		scroll-snap-align: center;
		overflow-y: auto;
		padding: 6px 18px 12px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
	}
	h2 {
		margin: 0;
		font-size: 20px;
		font-family: var(--display, inherit);
		letter-spacing: 1px;
	}
	.mock {
		width: min(60vw, 200px);
		flex: none;
	}
	.n circle {
		fill: #ffd24a;
		stroke: #000;
		stroke-width: 1.5;
	}
	.n text {
		font-size: 12px;
		font-weight: 900;
		fill: #10142a;
	}
	.parts {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
		width: 100%;
		max-width: 420px;
	}
	.parts li {
		display: flex;
		gap: 10px;
		font-size: 14px;
		line-height: 1.3;
		color: #c8d6f0;
	}
	.parts b {
		flex: none;
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		border-radius: 50%;
		background: #ffd24a;
		color: #10142a;
		font-size: 13px;
	}
	.parts strong {
		color: #fff;
	}
	.swipe {
		margin: 0;
		font-size: 12px;
		color: #9fb3d6;
	}
	.help {
		list-style: none;
		margin: 0;
		padding: 0;
		width: 100%;
		max-width: 420px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.help li {
		display: flex;
		align-items: flex-start;
		gap: 10px;
		font-size: 14px;
		line-height: 1.3;
		color: #c8d6f0;
	}
	.help i {
		flex: none;
		min-width: 74px;
		text-align: center;
		font-style: normal;
		font-size: 12px;
		font-weight: 800;
		padding: 3px 8px;
		border-radius: 999px;
		color: #0b0e1c;
		background: var(--k);
	}
</style>
