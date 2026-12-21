<script lang="ts">
	// Each match starts on a screen of its own. A phone that slept on the results may wake up
	// with the next match already going, and nothing of the last one can stay on the screen.
	import type { ComponentProps } from 'svelte';
	import Pipas from './Pipas.svelte';

	let props: ComponentProps<typeof Pipas> = $props();
</script>

{#key props.match.id}<Pipas {...props} />{/key}
