<script lang="ts">
	// The picture of a piece of armor, by its id.
	let { id, size = 36 }: { id: string; size?: number } = $props();
</script>

<img class="gear" src="/games/poco/sprites/itens/{id}.png" alt="" draggable="false" style="width: {size}px; height: {size}px" />

<style>
	.gear {
		display: block;
		object-fit: contain;
		image-rendering: pixelated;
	}
</style>
