<script lang="ts">
	// A hero or a creature, whole and still: a picture taken from its 3D model (figuras.json; the tool
	// is docs/games/neve/arte/ferramentas/modelos/retratos.mjs). `pose` asks for the one where they
	// have fallen.
	import { pintada } from './pintadas';

	let { tipo, id, height = 120, label = '', pose = '' }: { tipo: 'heroi' | 'inimigo'; id: string; height?: number | string; label?: string; pose?: '' | 'caido' } = $props();

	const img = $derived((pose && pintada(`${tipo}/${id}/${pose}`)) || pintada(`${tipo}/${id}`));
	const ratio = $derived(img ? img.w / img.h : 0.7);
	const h = $derived(typeof height === 'number' ? `${height}px` : height);
</script>

<span class="figura" style="height: {h}; aspect-ratio: {ratio}" role={label ? 'img' : undefined} aria-label={label || undefined} aria-hidden={label ? undefined : 'true'}>
	{#if img}<img src={img.src} alt="" draggable="false" decoding="sync" />{/if}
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
