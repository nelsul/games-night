<script lang="ts">
	// An item, small: its painted picture if figuras.json lists one ("item/<id>"; an item and
	// its improved version share it), and until then its glyph.
	import { glyphOf } from '../dados';
	import Glifo from './Glifo.svelte';
	import { pintada } from './pintadas';

	let { id, size = 24 }: { id: string; size?: number } = $props();
	const img = $derived(pintada(`item/${id.replace(/\+$/, '')}`));
	// A painting needs a little more room than a line drawing to read as well.
	const side = $derived(Math.round(size * 1.3));
</script>

{#if img}
	<img src={img.src} alt="" width={side} height={side} draggable="false" />
{:else}
	<Glifo nome={glyphOf(id)} {size} />
{/if}

<style>
	img {
		display: block;
		flex: none;
		object-fit: contain;
	}
</style>
