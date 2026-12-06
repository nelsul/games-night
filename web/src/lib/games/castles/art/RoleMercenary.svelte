<script lang="ts">
	import RoleArt from './RoleArt.svelte';
	let { size = 64 }: { size?: number } = $props();
</script>

<RoleArt role="mercenary" {size} />
