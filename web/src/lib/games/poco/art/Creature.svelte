<script lang="ts">
	// An enemy of the well, looking left at the hero.
	import Sprite from './Sprite.svelte';

	let { id, size = 0, label = '' }: { id: string; size?: number; label?: string } = $props();
</script>

<Sprite {id} {size} {label} />
