<script lang="ts">
	// A number of coins that counts up or down to its new value instead of jumping.
	import { Tween } from 'svelte/motion';
	import { cubicOut } from 'svelte/easing';
	import { ms } from '$lib/feel.svelte';

	let { value }: { value: number } = $props();

	const shown = Tween.of(() => value, { duration: ms(500), delay: ms(250), easing: cubicOut });
</script>

{Math.round(shown.current)}
