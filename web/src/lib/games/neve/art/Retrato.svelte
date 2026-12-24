<script lang="ts">
	// A round portrait: the head of a hero, of a creature or of somebody of the villages, a small
	// picture of its own ("retrato" in figuras.json).
	import { pintada } from './pintadas';

	let { tipo = 'heroi', id, size = 44, ring = 'var(--nv-line)', twice = false, label = '' }: { tipo?: 'heroi' | 'inimigo' | 'gente'; id: string; size?: number; ring?: string; twice?: boolean; label?: string } = $props();

	const img = $derived(pintada(`${tipo}/${id}`));
</script>

<span class="retrato" class:twice style="width: {size}px; height: {size}px; --nv-ring: {ring}" role={label ? 'img' : undefined} aria-label={label || undefined} aria-hidden={label ? undefined : 'true'}>
	{#if img}<img src={img.retrato ?? img.src} alt="" draggable="false" />{/if}
</span>

<style>
	.retrato {
		position: relative;
		display: block;
		flex: none;
		overflow: hidden;
		border-radius: 50%;
		background: radial-gradient(circle at 50% 30%, #f6ecd4, #cdb98f);
		box-shadow:
			0 0 0 1px #20140f,
			0 0 0 3px var(--nv-ring),
			0 0 0 4px #20140f,
			0 3px 5px rgba(20, 12, 9, 0.45);
	}
	.retrato.twice {
		box-shadow:
			0 0 0 1px #20140f,
			0 0 0 3.5px #ffe3a6,
			0 0 0 5px #a8501f,
			0 0 12px 5px rgba(255, 196, 94, 0.75);
	}
	img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
		object-position: 50% 0;
	}
</style>
