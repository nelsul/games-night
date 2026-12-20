<script lang="ts">
	import Kite from '../../Kite.svelte';
	let { size = 48 }: { size?: number } = $props();
</script>

<span style="display: grid; place-items: center; width: {size}px; height: {size}px"><Kite tile={{ id: 0, s: 'wind', n: 0 }} size={size * 0.86} /></span>
