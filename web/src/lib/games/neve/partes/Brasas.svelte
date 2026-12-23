<script lang="ts">
	// A hero's Brasas, lit and out, and the Faíscas on their way to the next one.
	import Glifo from '../art/Glifo.svelte';
	let { n, max, sparks = -1, size = 14 }: { n: number; max: number; sparks?: number; size?: number } = $props();
	const label = $derived(`${n} de ${max} Brasas${sparks >= 0 ? `, ${sparks} de 4 Faíscas` : ''}`);
</script>

<span class="brasas" role="img" aria-label={label}>
	{#each Array(Math.max(max, n)) as _, i (i)}<span class:out={i >= n}><Glifo nome="brasa" {size} /></span>{/each}
	{#if sparks >= 0}
		<span class="sparks" aria-hidden="true">{#each Array(4) as _, i (i)}<i class:on={i < sparks}></i>{/each}</span>
	{/if}
</span>

<style>
	.brasas {
		display: inline-flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 1px;
	}
	.out {
		filter: grayscale(1) brightness(var(--nv-out, 1));
		opacity: 0.45;
	}
	.sparks {
		display: inline-grid;
		grid-template-columns: 1fr 1fr;
		gap: 2px;
		margin-left: 3px;
	}
	.sparks i {
		width: 4px;
		height: 4px;
		border-radius: 50%;
		background: transparent;
		box-shadow: 0 0 0 1px currentColor;
	}
	.sparks i.on {
		background: #f2c14e;
	}
</style>
