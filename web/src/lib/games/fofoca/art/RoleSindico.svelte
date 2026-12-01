<script lang="ts">
	import WindowArt from './WindowArt.svelte';
	let { size = 88 }: { size?: number } = $props();
</script>

<WindowArt kind="sindico" {size} />
