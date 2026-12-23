<script lang="ts">
	// A bottom sheet over the board: a title, a close button and the content. It scrolls
	// inside when it's taller than the screen. On a computer, a dialog in the middle.
	import type { Snippet } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import GIcon, { type GIconName } from './GIcon.svelte';

	let {
		title,
		icon,
		tone = '#f2c230',
		onclose,
		children
	}: { title: string; icon?: GIconName; tone?: string; onclose: () => void; children: Snippet } = $props();
	const id = $props.id();
	let closeBtn = $state<HTMLButtonElement>();
	let card = $state<HTMLDivElement>();
	// Focus moves into the sheet when it opens and back to what opened it when it closes
	// (a frame later: the page behind is inert until the sheet is gone).
	$effect(() => {
		const opener = document.activeElement as HTMLElement | null;
		closeBtn?.focus({ preventScroll: true });
		return () => {
			requestAnimationFrame(() => {
				if (opener?.isConnected) opener.focus({ preventScroll: true });
			});
		};
	});

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') onclose();
		// Tab stays inside the sheet.
		if (e.key === 'Tab' && card) {
			const all = [...card.querySelectorAll<HTMLElement>('button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])')].filter(
				(el) => !(el as HTMLButtonElement).disabled && el.offsetParent !== null
			);
			if (!all.length) return;
			const first = all[0];
			const last = all[all.length - 1];
			const at = document.activeElement;
			if (e.shiftKey && (at === first || !card.contains(at))) {
				e.preventDefault();
				last.focus();
			} else if (!e.shiftKey && (at === last || !card.contains(at))) {
				e.preventDefault();
				first.focus();
			}
		}
	}
</script>

<svelte:window {onkeydown} />

<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="t{id}" transition:fade={{ duration: ms(140) }}>
	<i class="edge" aria-hidden="true"></i>
	<button class="backdrop" onclick={onclose} tabindex="-1" aria-hidden="true"></button>
	<div class="card" bind:this={card} style="--tone:{tone}" in:fly={{ y: 80, duration: ms(300), opacity: 1 }} out:fly={{ y: 80, duration: ms(180), opacity: 1 }}>
		<span class="grip" aria-hidden="true"></span>
		<header>
			{#if icon}<span class="ico"><GIcon name={icon} size={18} /></span>{/if}
			<h2 id="t{id}">{title}</h2>
			<button class="close" bind:this={closeBtn} onclick={onclose} aria-label="Fechar"><Icon name="close" size={20} /></button>
		</header>
		{@render children()}
	</div>
</div>

<style>
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		/* no backdrop blur: the board keeps moving behind it and the blur would be redone every frame */
		background: rgba(0, 0, 0, 0.62);
	}
	/* A strip of the sheet's own color at the bottom edge, over whatever scrolls by there:
	   it is what Safari tints its bar with. */
	.edge {
		position: fixed;
		left: 0;
		right: 0;
		bottom: 0;
		height: 4px;
		z-index: 2;
		background: #101a17;
		pointer-events: none;
	}
	.backdrop {
		position: absolute;
		inset: 0;
		border: none;
		background: none;
		cursor: default;
	}
	.card {
		position: relative;
		width: 100%;
		max-width: 560px;
		max-height: calc(100dvh - 40px - var(--safe-top));
		overflow-y: auto;
		overscroll-behavior: contain;
		background: #101a17;
		color: #f4efe6;
		border-radius: 22px 22px 0 0;
		border-top: 2px solid color-mix(in srgb, var(--tone) 70%, #2a3833);
		box-shadow: 0 -12px 40px rgba(0, 0, 0, 0.5);
		padding: 8px 16px calc(18px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		box-sizing: border-box;
	}
	/* The card scrolls; its pieces keep their size instead of squeezing to fit. */
	.card > :global(*) {
		flex-shrink: 0;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		position: sticky;
		top: -8px;
		background: #101a17;
		padding: 2px 0;
		z-index: 1;
	}
	.grip {
		align-self: center;
		width: 40px;
		height: 4px;
		border-radius: 2px;
		background: #3a4843;
	}
	.ico {
		width: 32px;
		height: 32px;
		border-radius: 10px;
		flex: none;
		display: flex;
		align-items: center;
		justify-content: center;
		background: var(--tone);
		color: #0b1311;
	}
	h2 {
		flex: 1;
		margin: 0;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 22px;
	}
	.close {
		width: 44px;
		height: 44px;
		margin-right: -8px;
		border: none;
		background: none;
		color: inherit;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	@media (min-width: 900px) {
		.edge {
			display: none;
		}
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.card {
			max-height: calc(100dvh - 48px);
			border-radius: 22px;
			border: 1px solid #26342f;
			border-top: 2px solid color-mix(in srgb, var(--tone) 70%, #2a3833);
			box-shadow: 0 20px 60px rgba(0, 0, 0, 0.6);
			padding: 16px 20px 20px;
		}
		.grip {
			display: none;
		}
		header {
			top: -16px;
		}
	}
</style>
