<script lang="ts">
	// A round portrait: the figure's head. A painted figure brings it as a small picture of
	// its own ("retrato"), or says where the head is in the whole one ("face": center x,
	// center y and side, as parts of the image's width).
	import Heroi from './Heroi.svelte';
	import Inimigo from './Inimigo.svelte';
	import { pintada } from './pintadas';

	let { tipo = 'heroi', id, size = 44, ring = 'var(--nv-line)', twice = false, label = '' }: { tipo?: 'heroi' | 'inimigo'; id: string; size?: number; ring?: string; twice?: boolean; label?: string } = $props();

	const img = $derived(pintada(`${tipo}/${id}`));
	const crop = $derived.by(() => {
		if (!img) return '';
		if (img.retrato) return 'width: 100%; height: 100%; left: 0; top: 0';
		const [x, y, side] = img.face ?? [0.5, 0.18, 0.5];
		const k = 1 / side;
		return `width: ${k * 100}%; left: ${(0.5 - x * k) * 100}%; top: ${50 - y * k * 100}%`;
	});
</script>

<span class="retrato" class:twice style="width: {size}px; height: {size}px; --nv-ring: {ring}" role={label ? 'img' : undefined} aria-label={label || undefined} aria-hidden={label ? undefined : 'true'}>
	{#if img}
		<img src={img.retrato ?? img.src} alt="" style={crop} draggable="false" />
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
		box-shadow: 0 0 0 2px var(--nv-ring);
	}
	.retrato.twice {
		box-shadow:
			0 0 0 2px var(--nv-ring),
			0 0 0 4px #f4ede0,
			0 0 0 5.5px var(--nv-ring);
	}
	img {
		position: absolute;
		max-width: none;
	}
</style>
