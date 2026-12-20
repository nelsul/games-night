<script lang="ts">
	// The wordmark: PIPAS on five squares of tissue paper strung on a line, "céu de" above.
	// Only its letters are loaded, and the numbers of the kites shown around it. In a box
	// narrower than it, it shrinks to fit (never past `size`), measured and painted in the
	// same frame.
	let { size = 60 }: { size?: number } = $props();

	const letters = [
		{ l: 'P', c: '#ff7a63', t: '#5f1207', r: -7, y: 0.02 },
		{ l: 'I', c: '#58cfdb', t: '#06404c', r: 4, y: 0.09 },
		{ l: 'P', c: '#ffc94a', t: '#573500', r: -3, y: 0.12 },
		{ l: 'A', c: '#b58cf0', t: '#351566', r: 5, y: 0.08 },
		{ l: 'S', c: '#fff3df', t: '#a12f1c', r: -5, y: 0.01 }
	];

	function fit(node: HTMLElement, size: number) {
		let want = size;
		const box = node.parentElement;
		function measure() {
			node.style.fontSize = `${want}px`;
			if (!box) return;
			const cs = getComputedStyle(box);
			const room = box.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
			const need = node.offsetWidth;
			if (room > 0 && need > room) node.style.fontSize = `${Math.floor(((want * (room - 1)) / need) * 2) / 2}px`;
		}
		measure();
		const ro = new ResizeObserver(measure);
		if (box) ro.observe(box);
		return {
			update(next: number) {
				want = next;
				measure();
			},
			destroy: () => ro.disconnect()
		};
	}
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Londrina+Solid:wght@900&text=PIASc%C3%A9ude%200123456789&display=swap" />
</svelte:head>

<span class="pp-title" use:fit={size} role="img" aria-label="Céu de Pipas">
	<span class="over" aria-hidden="true">céu de</span>
	<span class="row" aria-hidden="true">
		<svg class="line" viewBox="0 0 100 20" preserveAspectRatio="none"><path d="M0 3Q50 19 100 3" /></svg>
		{#each letters as x, i (i)}
			<span class="paper" style="--c: {x.c}; --t: {x.t}; --r: {x.r}deg; --y: {x.y}em; --i: {i}">{x.l}</span>
		{/each}
	</span>
</span>

<style>
	.pp-title {
		position: relative;
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		font-family: 'Londrina Solid', 'Arial Narrow', Impact, sans-serif;
		font-weight: 900;
		line-height: 1;
		white-space: nowrap;
		vertical-align: top;
	}
	.over {
		font-size: 0.36em;
		letter-spacing: 0.06em;
		color: #fff3df;
		text-shadow: 0 0.06em 0.2em rgb(34 19 56 / 0.75);
		margin-bottom: -0.02em;
	}
	.row {
		position: relative;
		display: inline-flex;
		gap: 0.07em;
		padding: 0.06em 0.1em 0.16em;
	}
	.line {
		position: absolute;
		left: -0.12em;
		right: -0.12em;
		top: 0.02em;
		width: calc(100% + 0.24em);
		height: 0.3em;
		overflow: visible;
	}
	.line path {
		fill: none;
		stroke: #fff3df;
		stroke-width: 1.4;
		vector-effect: non-scaling-stroke;
	}
	.paper {
		position: relative;
		display: grid;
		place-items: center;
		width: 0.82em;
		height: 1em;
		rotate: var(--r);
		translate: 0 var(--y);
		transform-origin: 50% 0;
		background:
			linear-gradient(100deg, rgb(255 255 255 / 0.28), transparent 42%),
			var(--c);
		color: var(--t);
		font-size: 1em;
		clip-path: polygon(0 0, 100% 0, 100% 84%, 90% 100%, 80% 84%, 70% 100%, 60% 84%, 50% 100%, 40% 84%, 30% 100%, 20% 84%, 10% 100%, 0 84%);
		padding-bottom: 0.1em;
		box-sizing: border-box;
	}
</style>
