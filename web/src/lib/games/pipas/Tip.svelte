<script lang="ts">
	// A paper balloon that points at the element marked data-tip="<anchor>": above it when
	// there is room, below otherwise, and always inside the screen. The match goes on around
	// it: everything it doesn't cover can still be tapped.
	import { onDestroy } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import type { Now, Tip } from './tips';

	let { tip, now, onok, onoff }: { tip: Tip; now: Now; onok: () => void; onoff: () => void } = $props();

	// "Toque" on a phone, "clique" with a mouse.
	const mouse = new MediaQuery('(hover: hover) and (pointer: fine)');
	const text = $derived(mouse.current && tip.click ? tip.click : typeof tip.text === 'string' ? tip.text : tip.text(now));

	let box = $state<HTMLDivElement>();
	let pos = $state({ top: 0, left: 12, arrow: 40, below: false, ready: false });

	function place() {
		const el = document.querySelector<HTMLElement>(`[data-tip="${tip.anchor}"]`);
		if (!box) return;
		if (!el) {
			pos = { ...pos, ready: false };
			return;
		}
		const vw = document.documentElement.clientWidth;
		const vh = window.innerHeight;
		const w = Math.min(320, vw - 24);
		const h = box.offsetHeight;
		const r = el.getBoundingClientRect();
		// Something tall (the sky) is pointed at from inside, near its bottom.
		const tall = r.height > vh * 0.3;
		const top = tall ? r.bottom - h - 20 : r.top - h - 12;
		const below = !tall && top < 8;
		const cx = Math.min(Math.max(r.left + r.width / 2, 24), vw - 24);
		const left = Math.min(Math.max(cx - w / 2, 12), vw - w - 12);
		pos = { top: Math.min(Math.max(below ? r.bottom + 12 : top, 8), vh - h - 8), left, arrow: tall ? -1 : cx - left, below, ready: true };
	}

	$effect(() => {
		void tip.id;
		requestAnimationFrame(place);
	});
	const again = setInterval(place, 400); // the screen moves under it as the match goes on
	onDestroy(() => clearInterval(again));
</script>

<svelte:window onresize={place} />

<div
	class="tip pp-theme pp-paper"
	class:below={pos.below}
	class:ready={pos.ready}
	bind:this={box}
	role="status"
	aria-live="polite"
	style="top: {pos.top}px; left: {pos.left}px; --arrow: {pos.arrow}px"
	in:fly={{ y: 8, duration: ms(220) }}
>
	{#if pos.arrow >= 0}<span class="arrow" aria-hidden="true"></span>{/if}
	<strong>{tip.title}</strong>
	<p>{text}</p>
	<div class="row">
		<button class="ppx-link" onclick={onoff}>Não mostrar mais dicas</button>
		<button class="ppx-btn ppx-gold" onclick={onok}>Entendi</button>
	</div>
</div>

<style>
	.tip {
		position: fixed;
		z-index: 55;
		width: min(320px, calc(100vw - 24px));
		box-sizing: border-box;
		padding: 12px 14px 10px;
		border-radius: 16px;
		box-shadow:
			0 0 0 3px var(--pp-gold),
			0 10px 28px rgb(34 19 56 / 0.55);
		opacity: 0;
		visibility: hidden;
	}
	.tip.ready {
		opacity: 1;
		visibility: visible;
	}
	strong {
		display: block;
		margin-bottom: 3px;
		font: 900 21px / 1.1 var(--pp-display);
	}
	p {
		margin: 0 0 8px;
		font-size: 14.5px;
		line-height: 1.4;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.ppx-link {
		font-size: 13px;
		color: var(--pp-ink-soft);
	}
	.ppx-btn {
		min-height: 44px;
		font-size: 18px;
	}
	.arrow {
		position: absolute;
		left: calc(var(--arrow) - 10px);
		bottom: -13px;
		width: 20px;
		height: 12px;
		background: var(--pp-gold);
		clip-path: polygon(0 0, 100% 0, 50% 100%);
	}
	.below .arrow {
		bottom: auto;
		top: -13px;
		clip-path: polygon(50% 0, 100% 100%, 0 100%);
	}
</style>
