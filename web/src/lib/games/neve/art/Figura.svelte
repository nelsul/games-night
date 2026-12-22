<script lang="ts">
	// A hero or a creature, whole. If figuras.json lists a painted image for it, that is what
	// shows; until then, the drawing made in code. Swapping the art needs no change anywhere
	// else: tools in docs/games/neve/arte/ write the images and the list.
	import figuras from './figuras.json';
	import Heroi from './Heroi.svelte';
	import Inimigo from './Inimigo.svelte';

	let { tipo, id, height = 120, label = '' }: { tipo: 'heroi' | 'inimigo'; id: string; height?: number | string; label?: string } = $props();

	type Entry = { src: string; w: number; h: number };
	const img = $derived((figuras as Record<string, Entry>)[`${tipo}/${id}`]);
	const ratio = $derived(img ? img.w / img.h : tipo === 'heroi' ? 160 / 240 : 1);
	const h = $derived(typeof height === 'number' ? `${height}px` : height);
</script>

<span class="figura" style="height: {h}; aspect-ratio: {ratio}" role={label ? 'img' : undefined} aria-label={label || undefined} aria-hidden={label ? undefined : 'true'}>
	{#if img}
		<img src={img.src} alt="" draggable="false" />
	{:else if tipo === 'heroi'}
		<Heroi {id} />
	{:else}
		<Inimigo {id} />
	{/if}
</span>

<style>
	.figura {
		position: relative;
		display: block;
		flex: none;
	}
	img {
		/* Out of the flow, so a large picture never stretches what holds it. */
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: contain;
	}
</style>
