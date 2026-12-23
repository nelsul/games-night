<script lang="ts">
	// A creature on the table of a phone. The whole card (Card.svelte) is unreadable at this
	// size, so this keeps what a fight needs: the picture, the first name, the shield, what is
	// going on with it, and the attack and the life big enough to read. Hold it to see the card.
	import SpaceArt from './SpaceArt.svelte';
	import type { CardInfo, CreatureView } from './types';

	let {
		card,
		c,
		width,
		height,
		status = '',
		dim = false,
		shine = false
	}: {
		card: CardInfo;
		c: CreatureView;
		width: number;
		height: number;
		/** What is going on with it, in a word ("Laçado"). */
		status?: string;
		dim?: boolean;
		shine?: boolean;
	} = $props();

	let artFailed = $state(false);
	const name = $derived(card.name.split(' ')[0].replace(/,$/, ''));
	const neon = $derived(card.legendary ? '#ffd24a' : card.collection === 'caes' ? '#ffa94d' : card.collection === 'macacos' ? '#ff4fd8' : '#3fe6ff');
</script>

<span class="tc" class:dim class:shine class:legendary={card.legendary} style="width:{width}px;height:{height}px;--neon:{neon}">
	{#if artFailed}
		<SpaceArt id={card.id} kind="creature" collection={card.collection} />
	{:else}
		<img src="/games/multiverso/cards/{card.id}.webp" alt="" onerror={() => (artFailed = true)} draggable="false" />
	{/if}
	<span class="name">{name}</span>
	{#if status}<span class="status">{status}</span>{/if}
	{#if c.shield}
		<svg class="shield" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 2l8 3v6c0 5.2-3.4 9.2-8 11-4.6-1.8-8-5.8-8-11V5z" /></svg>
	{/if}
	<span class="pt"><b class:up={c.atk > card.atk} class:down={c.atk < card.atk}>{c.atk}</b><i>/</i><b class:up={c.hp > card.hp} class:down={c.hp < card.hp}>{c.hp}</b></span>
</span>

<style>
	.tc {
		position: relative;
		display: block;
		box-sizing: border-box;
		overflow: hidden;
		border-radius: 10px;
		background: #07060f;
		box-shadow:
			0 0 0 1.5px var(--neon),
			0 4px 10px #000a;
		color: #12101c;
		font-family: system-ui, 'Segoe UI', sans-serif;
		line-height: 1;
	}
	.tc.dim {
		filter: grayscale(0.55) brightness(0.72);
	}
	/* the art starts under the name, and its top is what stays: that is where the faces are */
	img {
		position: absolute;
		left: 0;
		top: 15px;
		width: 100%;
		height: calc(100% - 15px);
		object-fit: cover;
		object-position: 50% 8%;
		image-rendering: pixelated;
		display: block;
	}
	.name {
		position: absolute;
		inset: 0 0 auto;
		box-sizing: border-box;
		height: 16px;
		padding: 3px 5px;
		font-size: 10px;
		font-weight: 800;
		text-align: center;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		background: linear-gradient(180deg, #f4f6fcee, #aab3c8e0);
	}
	.legendary .name {
		background: linear-gradient(180deg, #fff3c4f0, #d9a93ee0);
	}
	.status {
		position: absolute;
		left: 50%;
		top: 20px;
		translate: -50% 0;
		padding: 2px 7px;
		border-radius: 999px;
		font-size: 10px;
		font-weight: 800;
		white-space: nowrap;
		background: #000d;
		color: #fff1d6;
	}
	.shield {
		position: absolute;
		left: 3px;
		bottom: 3px;
		width: 22px;
		height: 24px;
		fill: #6ad7ff;
		stroke: #06253a;
		stroke-width: 2;
		filter: drop-shadow(0 1px 2px #000);
	}
	.pt {
		position: absolute;
		right: 3px;
		bottom: 3px;
		display: flex;
		align-items: center;
		gap: 1px;
		padding: 3px 6px;
		border-radius: 7px;
		background: linear-gradient(180deg, #e8ebf4, #a4adc2 55%, #cfd5e3);
		box-shadow: 0 0 0 1.5px #0d0a1e;
		font-size: 17px;
		font-weight: 900;
		font-variant-numeric: tabular-nums;
	}
	.pt i {
		font-style: normal;
		font-weight: 700;
		color: #4a4560;
	}
	.pt b.up {
		color: #0a7a33;
	}
	.pt b.down {
		color: #b81c30;
	}
	.shine {
		box-shadow:
			0 0 0 2.5px #ffd36e,
			0 0 16px #ffd36ecc;
	}
</style>
