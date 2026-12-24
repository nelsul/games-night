<script lang="ts">
	// What somebody carries, small: each thing with its wear under it, crossed out once it breaks.
	import type { Attachment } from 'svelte/attachments';
	import { reducedMotion } from '$lib/feel.svelte';
	import Item from '../art/Item.svelte';
	import { broken, item, left } from '../dados';
	import type { Thing } from '../types';

	let { things, size = 18 }: { things: (Thing | null | undefined)[]; size?: number } = $props();
	const list = $derived(things.filter((t): t is Thing => !!t));
	/** What an axe tears at shakes: more than a use went at once. */
	const last = new Map<number, number>();
	const torn =
		(t: Thing): Attachment<HTMLElement> =>
		(node) => {
			const was = last.get(t.uid);
			last.set(t.uid, t.dur);
			if (was === undefined || was - t.dur < 2 || reducedMotion) return;
			node.animate({ transform: ['none', 'translateX(-3px) rotate(-12deg)', 'translateX(3px) rotate(10deg)', 'translateX(-2px) rotate(-6deg)', 'none'], filter: ['brightness(2)', 'none'] }, { duration: 460, easing: 'ease-out' });
		};
	const say = (t: Thing) => `${item(t.item).name}: ${broken(t) ? 'quebrado' : `${t.dur} de ${t.max} usos`}`;
</script>

{#if list.length}
	<span class="pecas" role="img" aria-label={list.map(say).join('. ')}>
		{#each list as t (t.uid)}
			{@const n = left(t) ?? 1}
			<span class="one" class:out={n === 0} class:low={n > 0 && n <= 0.25} title={say(t)} {@attach torn(t)}><Item id={t.item} size={size / 1.3} /><i><b style="width: {n * 100}%"></b></i></span>
		{/each}
	</span>
{/if}

<style>
	.pecas {
		display: inline-flex;
		gap: 4px;
	}
	.one {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1px;
	}
	i {
		width: 100%;
		height: 3.5px;
		border-radius: 2px;
		background: rgba(0, 0, 0, 0.5);
		box-shadow: 0 0 0 0.5px rgba(246, 233, 205, 0.4);
		overflow: hidden;
	}
	b {
		display: block;
		height: 100%;
		background: #e2b665;
		transition: width 0.3s;
	}
	.low b {
		background: #ff7a4a;
	}
	.out {
		opacity: 0.6;
		filter: grayscale(0.7);
	}
	.out::after {
		content: '';
		position: absolute;
		left: -1px;
		right: -1px;
		top: 42%;
		height: 2px;
		border-radius: 1px;
		background: #ff6a52;
		box-shadow: 0 0 0 1px #20140f;
		transform: rotate(-42deg);
	}
	@media (prefers-reduced-motion: reduce) {
		b {
			transition: none;
		}
	}
</style>
