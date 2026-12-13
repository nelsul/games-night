<script lang="ts">
	// A floating tip balloon that points at the element marked data-tip="<anchor>". It
	// sits above the element when there is room, below otherwise, and always inside the
	// screen. It does not block the page: the player can still tap the buttons around it.
	import { onDestroy } from 'svelte';
	import { fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import type { Tip } from './tips';

	let { tip, onok, onoff }: { tip: Tip; onok: () => void; onoff: () => void } = $props();

	let box = $state<HTMLDivElement>();
	let pos = $state({ top: 0, left: 12, arrow: 40, below: false, ready: false });

	function place() {
		const el = document.querySelector<HTMLElement>(`[data-tip="${tip.anchor}"]`);
		if (!box) return;
		const vw = document.documentElement.clientWidth;
		const vh = window.innerHeight;
		const w = Math.min(320, vw - 24);
		const h = box.offsetHeight;
		if (!el) {
			pos = { top: vh - h - 24, left: (vw - w) / 2, arrow: -1, below: false, ready: true };
			return;
		}
		const r = el.getBoundingClientRect();
		const cx = Math.min(Math.max(r.left + r.width / 2, 24), vw - 24);
		const left = Math.min(Math.max(cx - w / 2, 12), vw - w - 12);
		const roomAbove = r.top - 12;
		const below = roomAbove < h + 12;
		let top = below ? r.bottom + 12 : r.top - h - 12;
		top = Math.min(Math.max(top, 8), vh - h - 8);
		pos = { top, left, arrow: cx - left, below, ready: true };
	}

	$effect(() => {
		void tip.id;
		requestAnimationFrame(() => {
			document.querySelector(`[data-tip="${tip.anchor}"]`)?.scrollIntoView({ block: 'nearest' });
			place();
		});
	});
	const onMove = () => place();
	if (typeof window !== 'undefined') {
		window.addEventListener('resize', onMove);
		window.addEventListener('scroll', onMove, true);
	}
	const again = setInterval(place, 500); // the page moves under it as the match goes on
	onDestroy(() => {
		clearInterval(again);
		if (typeof window !== 'undefined') {
			window.removeEventListener('resize', onMove);
			window.removeEventListener('scroll', onMove, true);
		}
	});
</script>

<div
	class="tip ct-theme ct-vellum"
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
	<p>{tip.text}</p>
	<div class="row">
		<button class="off" onclick={onoff}>Não mostrar mais dicas</button>
		<button class="ctx-btn ctx-gold" onclick={onok}>Entendi</button>
	</div>
</div>

<style>
	/* A parchment note pinned to the thing it explains. */
	.tip {
		position: fixed;
		z-index: 40;
		width: min(320px, calc(100vw - 24px));
		border: 2px solid var(--sepia);
		border-radius: var(--r-md);
		padding: 12px 14px 8px;
		box-shadow:
			0 0 0 3px rgba(232, 181, 77, 0.55),
			0 12px 30px rgba(0, 0, 0, 0.55);
		opacity: 0;
	}
	.tip.ready {
		opacity: 1;
	}
	strong {
		display: block;
		font-family: var(--display);
		font-size: 17px;
		margin-bottom: 4px;
	}
	p {
		margin: 0 0 8px;
		font-size: 14px;
		line-height: 1.4;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.off {
		min-height: 44px;
		background: none;
		border: none;
		color: var(--fg-soft);
		font: inherit;
		font-size: 13px;
		text-decoration: underline;
		text-underline-offset: 3px;
		padding: 0 4px;
		cursor: pointer;
	}
	.row :global(.ctx-btn) {
		width: auto;
		min-height: 44px;
		padding: 0 20px;
		font-size: 14px;
	}
	.arrow {
		position: absolute;
		left: calc(var(--arrow) - 9px);
		bottom: -11px;
		width: 18px;
		height: 10px;
		background: var(--sepia);
		clip-path: polygon(0 0, 100% 0, 50% 100%);
	}
	.below .arrow {
		bottom: auto;
		top: -11px;
		clip-path: polygon(50% 0, 100% 100%, 0 100%);
	}
</style>
