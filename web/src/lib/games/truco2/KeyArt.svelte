<script lang="ts">
	// The poster: Truco 2's round wooden table seen from above, in its dark room. A hand of its
	// cards lies in the middle and the other players' cards, backs up, sit round it. The bottom
	// fades out: that is where the hub writes the game's name, so nothing is drawn under it.
	import Card from './Card.svelte';

	let { height = 200 }: { height?: number } = $props();

	// The hub stretches a poster to its own box (a tall slide, a small card), so everything is
	// sized from the box as it turns out, not from the height asked for.
	let w = $state(0);
	let h = $state(0);
	const H = $derived(h || height);
	const W = $derived(w || H * 1.4);
	const table = $derived(Math.min(H * 0.78, W * 0.86));
	const face = $derived((table * 0.25) / 75);
	const back = $derived((table * 0.14) / 75);
	// Four seats round the far side of the table (degrees, clockwise from the right).
	const seats = [192, 244, 296, 348];
	const at = (a: number) => `left: ${(50 + Math.cos((a * Math.PI) / 180) * 50).toFixed(1)}%; top: ${(50 + Math.sin((a * Math.PI) / 180) * 50).toFixed(1)}%`;
	const fan = (k: number, n: number) => `transform: translateX(${(k - (n - 1) / 2) * 34}%) rotate(${(k - (n - 1) / 2) * 9}deg) translateY(${Math.abs(k - (n - 1) / 2) * 4}%)`;
</script>

<div class="t2-art" style="height: {height}px; --table: {table.toFixed(1)}px; --h: {H}px" bind:clientWidth={w} bind:clientHeight={h} aria-hidden="true">
	<!-- The four suits, faint, where a wide poster has room beside the table. -->
	{#if W > table * 1.7}
		<span class="suit" style="left: calc(50% - var(--table) * 0.98); top: 12%; transform: rotate(-14deg)">♠</span>
		<span class="suit" style="left: calc(50% - var(--table) * 0.84); top: 46%; transform: rotate(10deg)">♥</span>
		<span class="suit" style="left: calc(50% + var(--table) * 0.62); top: 10%; transform: rotate(12deg)">♦</span>
		<span class="suit" style="left: calc(50% + var(--table) * 0.74); top: 44%; transform: rotate(-9deg)">♣</span>
	{/if}
	<div class="table">
		{#each seats as a, i (a)}
			<span class="seat" style="{at(a)}; transform: translate(-50%, -50%) rotate({a - 90}deg)">
				{#each { length: i % 2 ? 4 : 3 } as _, k (k)}
					<span style={fan(k, i % 2 ? 4 : 3)}><Card back scale={back} /></span>
				{/each}
			</span>
		{/each}
		<span class="hand">
			<span style="transform: rotate(-15deg) translateY(7%)"><Card card={30} scale={face} /></span>
			<span style="transform: translateY(-3%)"><Card card={19} scale={face} manilha /></span>
			<span style="transform: rotate(15deg) translateY(7%)"><Card card={37} scale={face} /></span>
		</span>
	</div>
	<div class="fade"></div>
</div>

<style>
	.t2-art {
		position: relative;
		overflow: hidden;
		/* The dark room, with a warm light over the table. */
		background: radial-gradient(90% 75% at 50% 40%, #3b2414 0%, #1c1310 50%, #0c0709 100%);
	}
	.table {
		position: absolute;
		left: 50%;
		top: calc(var(--h) * 0.09);
		width: var(--table);
		height: var(--table);
		margin-left: calc(var(--table) / -2);
		border-radius: 50%;
		background: url('/games/truco2/table.svg') center / cover;
		box-shadow:
			0 calc(var(--table) * 0.05) calc(var(--table) * 0.12) rgba(0, 0, 0, 0.6),
			0 0 calc(var(--table) * 0.35) rgba(254, 107, 1, 0.16);
	}
	.seat,
	.hand {
		position: absolute;
		display: grid;
		place-items: center;
		line-height: 0;
	}
	.seat > span {
		grid-area: 1 / 1;
		transform-origin: 50% 120%;
	}
	.hand {
		left: 50%;
		top: 47%;
		transform: translate(-50%, -50%);
		display: flex;
		filter: drop-shadow(0 calc(var(--table) * 0.02) calc(var(--table) * 0.04) rgba(0, 0, 0, 0.5));
	}
	.hand > span {
		margin: 0 calc(var(--table) * -0.035);
		transform-origin: 50% 100%;
	}
	.hand > span:nth-child(2) {
		z-index: 1;
	}
	.suit {
		position: absolute;
		font-family: Arial, sans-serif;
		font-size: calc(var(--h) * 0.3);
		line-height: 1;
		color: rgba(254, 107, 1, 0.13);
	}
	/* Down to the color the hub puts under a poster. */
	.fade {
		position: absolute;
		inset: 58% 0 0;
		background: linear-gradient(transparent, rgba(27, 11, 14, 0.82) 55%, #1b0b0e);
	}
</style>
