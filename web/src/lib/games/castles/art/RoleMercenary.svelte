<script lang="ts">
	import RoleCard from './RoleCard.svelte';
	let { size = 64 }: { size?: number } = $props();
</script>

<RoleCard role="mercenary" {size} />
