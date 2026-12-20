<script lang="ts">
	import Creature from './Creature.svelte';
	let { size = 80 }: { size?: number } = $props();
</script>

<span class="frame" style="width: {size}px; height: {size}px"><Creature id="dragao" size={size * 0.8} label="Dragão" /></span>

<style>
	.frame {
		display: grid;
		place-items: center;
		border-radius: 8px;
		background: radial-gradient(circle at 50% 35%, #5a2a1e, #1a1410);
		overflow: hidden;
	}
</style>
