<script lang="ts">
	// The wordmark: chunky Lilita One with a brown outline, the letters of CAPYBARAS
	// bouncing, and CRAZY on an orange tag. From 40px up it stacks (game page, billboard);
	// smaller it's one line (two where it doesn't fit), for headers and room cards. Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();
	const stacked = $derived(size >= 40);

	// Stacked, CAPYBARAS can't break, so where its container is narrower than the word
	// (the home billboard's text column between 900 and ~1280 px) the letters shrink to fit
	// instead of running off the side. The wordmark asks for the word's full width and gets
	// at most its container's (max-width: 100%); where that is less, the size scales down.
	function fit(node: HTMLElement, px: number) {
		const word = node.querySelector<HTMLElement>('.name');
		let room = 0;
		let frame = 0;
		// The word's width over its font size: only another font changes it.
		let shape = 0;
		const measure = () => {
			if (!word) return;
			node.style.width = '';
			node.style.fontSize = `${px}px`;
			const full = word.getBoundingClientRect().width;
			// Not laid out yet (hidden): measure again once it shows up.
			if (!full) {
				room = -1;
				return;
			}
			node.style.width = `${full}px`;
			room = node.getBoundingClientRect().width;
			const fitted = room < full - 0.5 ? (px * room) / full : px;
			node.style.fontSize = `${fitted}px`;
			shape = word.getBoundingClientRect().width / fitted;
		};
		// Only a new width (the container's or the word's) matters, and the next frame applies it (changing the size inside
		// the observer's callback would trip its loop limit).
		const resized = () => {
			const now = word ? word.getBoundingClientRect().width / parseFloat(node.style.fontSize) : shape;
			if (Math.abs(node.getBoundingClientRect().width - room) < 0.5 && Math.abs(now - shape) < 0.02) return;
			cancelAnimationFrame(frame);
			frame = requestAnimationFrame(measure);
		};
		const observer = new ResizeObserver(resized);
		measure();
		observer.observe(node);
		// The word's width changes once Lilita One arrives. Not every browser says so with the
		// event below, so the word is watched too.
		if (word) observer.observe(word);
		document.fonts?.addEventListener('loadingdone', measure);
		return {
			update(next: number) {
				px = next;
				measure();
			},
			destroy() {
				observer.disconnect();
				cancelAnimationFrame(frame);
				document.fonts?.removeEventListener('loadingdone', measure);
			}
		};
	}
	// Tilt and lift of each letter of CAPYBARAS, in degrees and em.
	const bounce: [number, number][] = [
		[0, 0],
		[-5, -0.04],
		[0, 0],
		[6, 0.04],
		[0, 0],
		[-4, 0],
		[0, 0],
		[5, -0.04],
		[0, 0]
	];
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Lilita+One&text=CRAZYPBS%20&display=swap" />
</svelte:head>

{#if stacked}
	<span class="cc-title stacked" style="font-size: {size}px" use:fit={size}>
		<span class="tag">CRAZY</span>
		<span class="name">
			{#each 'CAPYBARAS' as ch, i (i)}
				<span style="display: inline-block; transform: rotate({bounce[i][0]}deg) translateY({bounce[i][1]}em)">{ch}</span>
			{/each}
		</span>
	</span>
{:else}
	<span class="cc-title line" style="font-size: {size * 0.82}px"><span class="crazy">CRAZY</span> <span class="word">CAPYBARAS</span></span>
{/if}

<style>
	.cc-title {
		font-family: 'Lilita One', var(--display);
		color: #f6e7c8;
		-webkit-text-stroke: 0.07em #5a3418;
		paint-order: stroke fill;
		letter-spacing: 0.02em;
		line-height: 0.95;
		white-space: nowrap;
	}
	.stacked {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		max-width: 100%;
		font-size: inherit;
	}
	.tag {
		font-size: 0.45em;
		letter-spacing: 0.14em;
		color: #2b1a0e;
		-webkit-text-stroke: 0;
		background: #ff9f1c;
		padding: 0.06em 0.5em 0.04em;
		border-radius: 0.25em;
		transform: rotate(-6deg);
		margin-bottom: 0.08em;
	}
	/* Where one line doesn't fit (room cards, posters), it breaks between the words. */
	.line {
		display: inline-block;
		white-space: normal;
		text-align: center;
	}
	.line .crazy {
		color: #ff9f1c;
	}
	.line .crazy,
	.line .word {
		white-space: nowrap;
	}
</style>
