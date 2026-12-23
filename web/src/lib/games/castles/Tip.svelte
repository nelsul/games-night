<script module lang="ts">
	// Where the page was before a tip scrolled it, until it is put back. Shared by the tips,
	// which follow one another: the last one to go puts it back.
	let home: number | null = null;
	let goHome: ReturnType<typeof setTimeout> | undefined;
</script>

<script lang="ts">
	// A floating tip balloon that points at the element marked data-tip="<anchor>". It
	// sits above the element when there is room, below otherwise, and always inside the
	// screen. It does not block the page: the player can still tap the buttons around it.
	// It never covers an element marked data-tip-clear (the buttons the table is waiting
	// on): when it can't sit clear of them it waits, hidden, until they go, and it doesn't
	// scroll the page away from them either. A page it did scroll goes back when it closes.
	import { onDestroy, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { fly } from 'svelte/transition';
	import { ms, reducedMotion } from '$lib/feel.svelte';
	import type { Tip } from './tips';

	let { tip, onok, onoff }: { tip: Tip; onok: () => void; onoff: () => void } = $props();

	// "Toque" on a phone, "clique" with a mouse.
	const mouse = new MediaQuery('(hover: hover) and (pointer: fine)');
	const text = $derived(mouse.current && tip.click ? tip.click : tip.text);

	let box = $state<HTMLDivElement>();
	let pos = $state({ top: 0, left: 12, arrow: 40, below: false, ready: false });
	let scrolled = false;
	let left = 0; // where its own scroll left the page

	// It waits for the screen to be still this long: a moment between two bots' plays is too short
	// to read anything in.
	const SETTLE = 700;
	let since = 0;

	function place() {
		if (!box || !tip) return; // on its way out
		if (performance.now() - since < SETTLE) return;
		const el = document.querySelector<HTMLElement>(`[data-tip="${tip.anchor}"]`);
		const vw = document.documentElement.clientWidth;
		const vh = window.innerHeight;
		const w = Math.min(320, vw - 24);
		const h = box.offsetHeight;
		const keep = document.querySelector('[data-tip-clear]')?.getBoundingClientRect();
		// Brings what it talks about into view, once, unless the table is waiting on a choice.
		if (!keep && !scrolled) {
			scrolled = true;
			clearTimeout(goHome);
			home ??= window.scrollY;
			el?.scrollIntoView({ block: 'nearest' });
			left = window.scrollY;
		}
		// A balloon at this top stays on screen and off the buttons it must leave clear.
		const clear = (top: number) => !keep || (top >= 8 && top + h <= vh - 8 && (top + h <= keep.top - 4 || top >= keep.bottom + 4));
		if (!el) {
			const top = vh - h - 24;
			pos = { top, left: (vw - w) / 2, arrow: -1, below: false, ready: clear(top) };
			return;
		}
		const r = el.getBoundingClientRect();
		const cx = Math.min(Math.max(r.left + r.width / 2, 24), vw - 24);
		const x = Math.min(Math.max(cx - w / 2, 12), vw - w - 12);
		if (keep) {
			const above = r.top - h - 12;
			const under = r.bottom + 12;
			const top = clear(above) ? above : clear(under) ? under : null;
			pos = top === null ? { ...pos, ready: false } : { top, left: x, arrow: cx - x, below: top === under, ready: true };
			return;
		}
		const roomAbove = r.top - 12;
		const below = roomAbove < h + 12;
		let top = below ? r.bottom + 12 : r.top - h - 12;
		top = Math.min(Math.max(top, 8), vh - h - 8);
		pos = { top, left: x, arrow: cx - x, below, ready: true };
	}

	$effect(() => {
		void tip.id;
		since = performance.now();
		pos = untrack(() => ({ ...pos, ready: false }));
		const t = setTimeout(place, SETTLE + 20);
		return () => clearTimeout(t);
	});
	const onMove = () => place();
	if (typeof window !== 'undefined') {
		window.addEventListener('resize', onMove);
		window.addEventListener('scroll', onMove, true);
	}
	const again = setInterval(place, 500); // the page moves under it as the match goes on
	onDestroy(() => {
		clearInterval(again);
		if (scrolled && home !== null) {
			const top = home;
			const stayed = Math.abs(window.scrollY - left) < 2; // the person didn't scroll on
			// A moment later, in case another tip comes up right away.
			goHome = setTimeout(() => {
				home = null;
				if (stayed && document.querySelector('.ct')) window.scrollTo({ top, behavior: reducedMotion ? 'auto' : 'smooth' });
			}, 80);
		}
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
	<p>{text}</p>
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
	/* Waiting for its moment: out of the way of taps too. */
	.tip:not(.ready) {
		visibility: hidden;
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
