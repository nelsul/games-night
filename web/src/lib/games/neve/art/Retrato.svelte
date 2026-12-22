<script lang="ts">
	// A round portrait: the figure's head. Painted figures say where the head is in
	// figuras.json ("face": center x, center y and side, as parts of the image's width).
	import figuras from './figuras.json';
	import Heroi from './Heroi.svelte';
	import Inimigo from './Inimigo.svelte';

	let { tipo = 'heroi', id, size = 44, ring = 'var(--nv-line)', twice = false, label = '' }: { tipo?: 'heroi' | 'inimigo'; id: string; size?: number; ring?: string; twice?: boolean; label?: string } = $props();

	type Entry = { src: string; w: number; h: number; face?: [number, number, number] };
	const img = $derived((figuras as unknown as Record<string, Entry>)[`${tipo}/${id}`]);
	const crop = $derived.by(() => {
		if (!img) return '';
		const [x, y, side] = img.face ?? [0.5, 0.18, 0.5];
		const k = 1 / side;
		return `width: ${k * 100}%; left: ${(0.5 - x * k) * 100}%; top: ${50 - y * k * 100}%`;
	});
</script>

<span class="retrato" class:twice style="width: {size}px; height: {size}px; --ring: {ring}" role={label ? 'img' : undefined} aria-label={label || undefined} aria-hidden={label ? undefined : 'true'}>
	{#if img}
		<img src={img.src} alt="" style={crop} draggable="false" />
	{:else if tipo === 'heroi'}
		<Heroi {id} face />
	{:else}
		<Inimigo {id} />
	{/if}
</span>

<style>
	.retrato {
		position: relative;
		display: block;
		flex: none;
		overflow: hidden;
		border-radius: 50%;
		background: #e6dcc6;
		box-shadow: 0 0 0 2px var(--ring);
	}
	.retrato.twice {
		box-shadow:
			0 0 0 2px var(--ring),
			0 0 0 4px #f4ede0,
			0 0 0 5.5px var(--ring);
	}
	img {
		position: absolute;
		max-width: none;
	}
</style>
