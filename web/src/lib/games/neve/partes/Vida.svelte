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
		height: 17px;
		border-radius: 4px;
		border: 1.5px solid #20140f;
		background: #43312a;
		box-shadow:
			0 0 0 1px #b98a42,
			0 1px 0 1px rgba(20, 12, 9, 0.4);
		overflow: hidden;
	}
	i {
		position: absolute;
		inset: 0 auto 0 0;
		background: linear-gradient(#8fd0a4, #4f9a72 45%, #37795a);
		transition: width 0.3s ease-out;
	}
	i.lost {
		background: #f6d9a0;
		transition: width 0.7s 0.25s ease-out;
	}
	.foe i:not(.lost) {
		background: linear-gradient(#ec8a72, #c04a37 45%, #942f25);
	}
	.low:not(.foe) i:not(.lost) {
		background: linear-gradient(#ffcf7d, #dc8f35 45%, #b56c1d);
	}
	span span {
		position: absolute;
		inset: 0;
		display: grid;
		place-content: center;
		grid-auto-flow: column;
		align-items: baseline;
		font: 800 13px/1 var(--sans);
		font-variant-numeric: tabular-nums;
		color: #fff;
		text-shadow: 0 1px 1px #20140f, 0 0 2px #20140f;
	}
	small {
		font-weight: 700;
		font-size: 11.5px;
	}
	.small {
		height: 15px;
	}
	@media (prefers-reduced-motion: reduce) {
		i,
		i.lost {
			transition: none;
		}
	}
</style>
