<script lang="ts">
	// One card, drawn by the site from its numbers and text; only the picture is a file. The
	// card is designed once, at its reading size (280 by 392), and scaled down to fit a hand
	// or a table slot, so every size looks the same. Small ones are read by holding them.
	//
	// The look is "borderless": the picture fills the whole card, and everything else floats
	// over it on glass. A silver name plate with the cost at the top, a type line and a dark
	// text box at the bottom, and a metal box with the attack and the life in the corner.
	import { getContext } from 'svelte';
	import SpaceArt from './SpaceArt.svelte';
	import { keywordNames, sealColor, sealNames, type CardInfo } from './types';

	let {
		card,
		width = 280,
		atk = null,
		hp = null,
		dim = false,
		faceDown = false,
		hand = false,
		shine = false
	}: {
		card: CardInfo;
		width?: number;
		/** The numbers a creature has on the table, when they differ from the card. */
		atk?: number | null;
		hp?: number | null;
		dim?: boolean;
		faceDown?: boolean;
		/** In the hand, the next card covers the right side: the numbers go to the left. */
		hand?: boolean;
		/** A moving glint over the card, for the one that is picked. */
		shine?: boolean;
	} = $props();

	// In the quick game cards have no cost and the keywords that only the full game uses are
	// left out of the type line.
	const quickCtx = getContext<(() => boolean) | undefined>('mv-quick');
	const quick = $derived(quickCtx?.() ?? false);
	const shownKeywords = $derived(quick ? card.keywords.filter((k) => k === 'sorteio') : card.keywords);
	const scale = $derived(width / 280);
	// On the table the numbers decide a fight: they never get smaller than 15 px.
	const ptScale = $derived(atk === null && !hand ? 1 : Math.max(1, (hand ? 12 : 15) / (21 * scale)));
	const shownAtk = $derived(atk ?? card.atk);
	const shownHp = $derived(hp ?? card.hp);
	const buffAtk = $derived(atk !== null && atk > card.atk);
	const hurt = $derived(hp !== null && hp < card.hp);
	const kindName = $derived({ creature: 'Criatura', action: 'Ação', reaction: 'Reação' }[card.kind]);
	const type = $derived(card.legendary ? kindName + ' lendária' : kindName);
	let artFailed = $state(false);
	// A long effect gets a smaller type, so that what the card does is always all there.
	const textSize = $derived(card.text.length > 150 ? 11.5 : card.text.length > 110 ? 12.5 : card.text.length > 70 ? 13.5 : 14.5);
	// Long names get a smaller type so they fit the plate.
	const nameSize = $derived(card.name.length > 30 ? 10.5 : card.name.length > 28 ? 12 : card.name.length > 24 ? 13 : card.name.length > 20 ? 14.5 : 17);
	// The neon of each kind of card.
	const neon = $derived(card.legendary ? '#ffd24a' : card.kind === 'action' ? '#c77dff' : card.kind === 'reaction' ? '#ffcf4a' : card.collection === 'caes' ? '#ffa94d' : card.collection === 'macacos' ? '#ff4fd8' : '#3fe6ff');
</script>

<div class="box" style="width:{width}px;height:{width * 1.4}px" class:dim>
	{#if faceDown}
		<div class="back" style="transform:scale({scale})"><div class="back-in"><span>?</span></div></div>
	{:else}
		<article class="card {card.kind}" class:shine class:lite={width < 150} class:hand class:legendary={card.legendary} style="transform:scale({scale});--neon:{neon}" aria-label="{card.name}, custo {card.cost}">
			<div class="art">
				{#if !artFailed}
					<img src="/games/multiverso/cards/{card.id}.webp" alt="" onerror={() => (artFailed = true)} draggable="false" />
				{:else}
					<SpaceArt id={card.id} kind={card.kind} collection={card.collection} />
				{/if}
			</div>
			<div class="shade"></div>

			<header class="plate">
				<span class="name" style="font-size:{nameSize}px">{card.name}</span>
				{#if !quick}<span class="cost" aria-label="Custo {card.cost}"><b>{card.cost}</b></span>{/if}
			</header>

			{#if width >= 150 && card.seals?.length}
				<div class="chips">
					{#each card.seals.filter((x) => x !== 'acao' && x !== 'reacao' && x !== 'lendaria').slice(0, 3) as x (x)}<i style="--k:{sealColor[x] ?? '#fff'}">{sealNames[x]}</i>{/each}
				</div>
			{/if}

			<div class="bottom">
				<div class="type">
					<span class="kind">{type}{#if shownKeywords.length}<i>&nbsp;· {shownKeywords.map((k) => keywordNames[k] ?? k).join(', ')}</i>{/if}</span>
				</div>
				<div class="text">
					<p style="font-size:{textSize}px">{card.text}</p>
					{#if card.flavor}<em style="font-size:{Math.max(10, textSize - 2.5)}px">{card.flavor}</em>{/if}
				</div>
			</div>

			{#if card.kind === 'creature'}
				<span class="pt" style="transform:scale({ptScale})" aria-label="Ataque {shownAtk}, vida {shownHp}">
					<b class:up={buffAtk}>{shownAtk}</b><span>/</span><b class:down={hurt}>{shownHp}</b>
				</span>
			{/if}
			<span class="glint"></span>
		</article>
	{/if}
</div>

<style>
	.box {
		position: relative;
		flex: none;
	}
	.box.dim {
		filter: grayscale(0.55) brightness(0.72);
	}
	.card,
	.back {
		position: absolute;
		left: 0;
		top: 0;
		width: 280px;
		height: 392px;
		transform-origin: 0 0;
		border-radius: 18px;
		box-sizing: border-box;
		background: #07060f;
		box-shadow:
			0 12px 26px #000b,
			0 0 0 3px #000,
			0 0 0 4px #ffffff22,
			0 0 18px -4px var(--neon, #000);
		color: #f3f0ff;
		font-family: system-ui, 'Segoe UI', sans-serif;
		line-height: 1.2;
		text-align: left;
		overflow: hidden;
	}
	/* small cards skip the blur behind the glass: it costs a lot on phones and can not be seen at that size */
	.lite .plate,
	.lite .type,
	.lite .text {
		backdrop-filter: none;
	}
	.art {
		position: absolute;
		inset: 0;
	}
	.art img {
		width: 100%;
		height: 100%;
		object-fit: cover;
		image-rendering: pixelated;
		display: block;
	}
	/* darkens the top and bottom so the glass reads over any picture */
	.shade {
		position: absolute;
		inset: 0;
		background: linear-gradient(180deg, #05040c99 0, transparent 22%, transparent 42%, #05040ccc 100%);
		pointer-events: none;
	}
	.plate {
		position: absolute;
		left: 10px;
		right: 10px;
		top: 10px;
		height: 36px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding: 0 5px 0 14px;
		border-radius: 18px;
		background: linear-gradient(180deg, #f4f6fcd9, #aab3c8c4 55%, #d3d9e8cc);
		box-shadow: inset 0 0 0 1.5px #ffffffaa, inset 0 -2px 0 #0003, 0 2px 6px #0007;
		backdrop-filter: blur(6px);
		color: #12101c;
	}
	.chips {
		position: absolute;
		left: 12px;
		right: 12px;
		top: 50px;
		display: flex;
		gap: 4px;
		pointer-events: none;
	}
	.chips i {
		font-style: normal;
		font-size: 10.5px;
		font-weight: 800;
		line-height: 1;
		padding: 3px 8px;
		border-radius: 999px;
		color: #0b0e1c;
		background: var(--k);
		box-shadow: 0 1px 4px #000a;
	}
	.legendary .plate {
		background: linear-gradient(180deg, #fff3c4e0, #d9a93ec8 55%, #f4d77fd0);
	}
	.name {
		font-weight: 800;
		line-height: 1;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		font-family: Georgia, 'Times New Roman', serif;
	}
	.cost {
		flex: none;
		width: 28px;
		height: 28px;
		display: grid;
		place-items: center;
		border-radius: 50%;
		background: radial-gradient(circle at 35% 28%, #7be9ff 0%, #2b7cf0 48%, #3a1d9a 100%);
		box-shadow: 0 0 0 2px #fff9, 0 0 0 3px #0008, 0 0 8px #3fe6ff88, inset 0 -3px 4px #0006;
	}
	.cost b {
		font-size: 17px;
		font-weight: 900;
		color: #fff;
		text-shadow: 0 1px 0 #1a0f5a;
	}
	.bottom {
		position: absolute;
		left: 10px;
		right: 10px;
		bottom: 10px;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.type {
		height: 24px;
		display: flex;
		align-items: center;
		padding: 0 12px;
		border-radius: 12px;
		background: linear-gradient(180deg, #f4f6fcc4, #aab3c8b0);
		box-shadow: inset 0 0 0 1.5px #ffffff88, 0 2px 5px #0006;
		backdrop-filter: blur(6px);
		color: #12101c;
	}
	.kind {
		font-size: 12px;
		font-weight: 800;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.kind i {
		font-style: normal;
		font-weight: 600;
		color: #3a3350;
	}
	.text {
		padding: 8px 11px 12px;
		border-radius: 8px;
		background: linear-gradient(180deg, #0d0a1ee6, #07050fe6);
		box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--neon) 55%, transparent), 0 0 14px -4px var(--neon), 0 3px 8px #000a;
		backdrop-filter: blur(8px);
	}
	/* the attack and life box overlaps the corner of the text, so leave room for it */
	.creature .text {
		padding-right: 70px;
		min-height: 62px;
	}
	.text p {
		margin: 0;
		line-height: 1.25;
		color: #f4f1ff;
	}
	.text em {
		display: block;
		margin-top: 5px;
		padding-top: 4px;
		border-top: 1px solid #ffffff2a;
		line-height: 1.2;
		color: #b8b0d8;
	}
	.pt {
		position: absolute;
		right: 8px;
		bottom: 8px;
		transform-origin: 100% 100%;
		min-width: 58px;
		height: 30px;
		padding: 0 10px;
		box-sizing: border-box;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 2px;
		border-radius: 8px;
		background: linear-gradient(180deg, #e8ebf4, #8e97ad 55%, #c5cbdb);
		box-shadow: 0 0 0 2px #0d0a1e, inset 0 0 0 1.5px #fffa, 0 3px 7px #000a;
		font-weight: 900;
		font-size: 21px;
		color: #12101c;
	}
	.hand .pt {
		right: auto;
		left: 8px;
		transform-origin: 0 100%;
	}
	.creature.hand .text {
		padding: 8px 11px 12px 76px;
	}
	.pt span {
		color: #4a4560;
		font-weight: 700;
	}
	.pt b.up {
		color: #0c8a3a;
	}
	.pt b.down {
		color: #c8283a;
	}
	.glint {
		position: absolute;
		inset: 0;
		background: linear-gradient(115deg, transparent 38%, #ffffff44 50%, transparent 62%);
		background-size: 250% 100%;
		background-position: 130% 0;
		pointer-events: none;
	}
	.shine .glint {
		animation: glint 2.4s ease-in-out infinite;
	}
	@keyframes glint {
		0% {
			background-position: 130% 0;
		}
		60%,
		100% {
			background-position: -40% 0;
		}
	}
	/* the back of a card */
	.back-in {
		position: absolute;
		inset: 10px;
		border-radius: 12px;
		display: grid;
		place-items: center;
		background: repeating-linear-gradient(45deg, #c77dff14 0 10px, #00000040 10px 20px), #0d0a1e;
		box-shadow: inset 0 0 0 3px #3fe6ff88;
	}
	.back span {
		font-size: 120px;
		font-weight: 900;
		color: #3fe6ff;
		text-shadow: 0 4px 0 #000a, 0 0 20px #3fe6ff88;
	}
</style>
