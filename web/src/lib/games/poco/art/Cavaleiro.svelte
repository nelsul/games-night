<script lang="ts">
	import Hero from './Hero.svelte';
	let { size = 80 }: { size?: number } = $props();
</script>

<span class="frame" style="width: {size}px; height: {size}px"><Hero hero="cavaleiro" size={size * 0.78} label="Cavaleiro" /></span>

<style>
	.frame {
		display: grid;
		place-items: center;
		border-radius: 8px;
		background: radial-gradient(circle at 50% 35%, #4a3a2a, #1a1410);
		overflow: hidden;
	}
</style>
