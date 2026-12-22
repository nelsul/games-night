<script lang="ts">
	// A life bar with its number. The bar slides; a pale part shows what was just lost.
	let { hp, max, label = 'Vida', foe = false, small = false }: { hp: number; max: number; label?: string; foe?: boolean; small?: boolean } = $props();
	const pct = $derived(Math.max(0, Math.min(100, (hp / Math.max(1, max)) * 100)));
</script>

<span class="vida" class:foe class:small class:low={pct <= 30} role="img" aria-label="{label}: {hp} de {max}">
	<i class="lost" style="width: {pct}%"></i>
	<i style="width: {pct}%"></i>
	<span>{hp}<small>/{max}</small></span>
</span>

<style>
	.vida {
		position: relative;
		display: block;
		height: 16px;
		border-radius: 8px;
		border: 1px solid var(--nv-ink-2);
		background: #fffaf0;
		overflow: hidden;
	}
	i {
		position: absolute;
		inset: 0 auto 0 0;
		background: #8fbfa8;
		transition: width 0.3s ease-out;
	}
	i.lost {
		background: #e9b9a9;
		transition: width 0.7s 0.25s ease-out;
	}
	.foe i:not(.lost) {
		background: #dd9a8c;
	}
	.low:not(.foe) i:not(.lost) {
		background: #e6b067;
	}
	span span {
		position: absolute;
		inset: 0;
		display: grid;
		place-content: center;
		grid-auto-flow: column;
		align-items: baseline;
		font: 700 11px/1 var(--sans);
		font-variant-numeric: tabular-nums;
		color: var(--nv-ink);
	}
	small {
		font-weight: 500;
		font-size: 11px;
	}
	.small {
		height: 14px;
	}
	@media (prefers-reduced-motion: reduce) {
		i,
		i.lost {
			transition: none;
		}
	}
</style>
