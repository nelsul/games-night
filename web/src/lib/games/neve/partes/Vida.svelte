<script lang="ts">
	// A life bar with its number. The bar slides; a pale part shows what was just lost.
	let { hp, max, label = 'Vida', foe = false, small = false, cut = 0 }: { hp: number; max: number; label?: string; foe?: boolean; small?: boolean; /** What a blow being chosen could take: a paler end. */ cut?: number } = $props();
	const left = $derived(Math.max(0, Math.min(100, ((hp - cut) / Math.max(1, max)) * 100)));
	const pct = $derived(Math.max(0, Math.min(100, (hp / Math.max(1, max)) * 100)));
</script>

<span class="vida" class:foe class:small class:low={pct <= 30} role="img" aria-label="{label}: {hp} de {max}">
	<i class="lost" style="width: {pct}%"></i>
	<i style="width: {pct}%"></i>
	{#if cut > 0}<i class="cut" style="left: {left}%; width: {pct - left}%"></i>{/if}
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
		background: linear-gradient(#5fae83, #35805a 45%, #245f43);
		transition: width 0.3s ease-out;
	}
	i.lost {
		background: #f6d9a0;
		transition: width 0.7s 0.25s ease-out;
	}
	.foe i:not(.lost, .cut) {
		background: linear-gradient(#ec8a72, #c04a37 45%, #942f25);
	}
	.low:not(.foe) i:not(.lost, .cut) {
		background: linear-gradient(#e9a94c, #b06a1c 45%, #8a4f12);
	}
	i.cut {
		inset: 0 auto 0 auto;
		background: repeating-linear-gradient(115deg, rgba(255, 226, 180, 0.85) 0 3px, rgba(255, 226, 180, 0.5) 3px 6px);
		transition: none;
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
		text-shadow: 0 0 2px #140c09, 0 0 2px #140c09, 0 1px 2px #140c09;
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
