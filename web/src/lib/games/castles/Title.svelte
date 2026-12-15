<script lang="ts">
	// The wordmark: CASTLES in a blackletter-flavored serif, gold on dark with a stone
	// outline, between two small banners. Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();

	// One word can't wrap, so in a box narrower than it (the home carousel's text column
	// between 900 and ~1280 px wide) the wordmark shrinks to fit instead of being cut off.
	// It never grows past `size`, so wherever it fits it looks the same as ever. It measures
	// at full size and shrinks in the same frame, so nothing paints in between.
	function fit(node: HTMLElement, size: number) {
		let want = size;
		const box = node.parentElement;
		function measure() {
			node.style.fontSize = `${want}px`;
			if (!box) return;
			const cs = getComputedStyle(box);
			const room = box.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
			const need = node.offsetWidth;
			// An inline box has no width of its own (0): the word keeps its size there.
			if (room > 0 && need > room) node.style.fontSize = `${Math.floor(((want * (room - 1)) / need) * 2) / 2}px`;
		}
		measure();
		// The box changing (the column), the window changing (a box as wide as its content),
		// and the font arriving (wider than the fallback) all change the fit.
		const ro = new ResizeObserver(measure);
		if (box) ro.observe(box);
		addEventListener('resize', measure);
		document.fonts?.addEventListener('loadingdone', measure);
		return {
			update(next: number) {
				want = next;
				measure();
			},
			destroy() {
				ro.disconnect();
				removeEventListener('resize', measure);
				document.fonts?.removeEventListener('loadingdone', measure);
			}
		};
	}
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Cinzel+Decorative:wght@700&text=CASTLE&display=swap" />
</svelte:head>

<span class="ct-title" use:fit={size}><span class="tick" aria-hidden="true"></span>CASTLES<span class="tick" aria-hidden="true"></span></span>

<style>
	.ct-title {
		font-family: 'Cinzel Decorative', Georgia, serif;
		font-weight: 700;
		color: #e8b54d;
		-webkit-text-stroke: 0.04em #3a2610;
		paint-order: stroke fill;
		letter-spacing: 0.04em;
		line-height: 1;
		white-space: nowrap;
		display: inline-flex;
		align-items: center;
		gap: 0.18em;
	}
	.tick {
		width: 0.28em;
		height: 0.42em;
		background: #c0453a;
		clip-path: polygon(0 0, 100% 0, 100% 100%, 50% 75%, 0 100%);
	}
</style>
