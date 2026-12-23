<script lang="ts">
	// Draws the cards in the air (flights.svelte.ts) above the table. Nothing here takes a tap.
	import type { Flight, Flights, Spot } from './flights.svelte';
	import Back from './art/Back.svelte';
	import CardFace from './CardFace.svelte';

	let { flights }: { flights: Flights } = $props();

	// Drawn big and scaled down, so it stays sharp where it is read.
	const W = 140;
	const at = (s: Spot) => `translate(${s.x}px, ${s.y}px) translate(-50%, -50%) scale(${s.w / W})`;

	function go(node: HTMLElement, f: Flight) {
		const stop = (1 - f.rest) / 2;
		const out = 'cubic-bezier(0.2, 0.8, 0.3, 1)';
		const path = node.animate(
			[
				{ transform: at(f.from), easing: f.rest ? out : 'ease-out' },
				{ transform: at(f.via), offset: stop, easing: 'linear' },
				...(f.rest ? [{ transform: at(f.via), offset: stop + f.rest, easing: 'ease-in-out' }] : []),
				{ transform: at(f.to) }
			],
			{ duration: f.duration, fill: 'both' }
		);
		path.onfinish = () => flights.land(f.id);
		const all = [path];
		if (f.flip) {
			// Half a turn each: the back closes, then the face opens.
			const half = (f.duration * stop) / 2;
			const [back, face] = [...node.children] as HTMLElement[];
			all.push(back.animate([{ transform: 'scaleX(1)' }, { transform: 'scaleX(0)' }], { duration: half, easing: 'ease-in', fill: 'both' }));
			all.push(face?.animate([{ transform: 'scaleX(0)' }, { transform: 'scaleX(1)' }], { duration: half, delay: half, easing: 'ease-out', fill: 'both' }));
		}
		return { destroy: () => all.forEach((a) => a?.cancel()) };
	}
</script>

<div class="air" aria-hidden="true">
	{#each flights.items as f (f.id)}
		<span class="card" use:go={f}>
			{#if f.flip || !f.kind}<span class="side"><Back width={W * 0.9} /></span>{/if}
			{#if f.kind}<span class="side"><CardFace kind={f.kind} width={W} /></span>{/if}
		</span>
	{/each}
</div>

<style>
	.air {
		position: fixed;
		inset: 0;
		z-index: 40;
		overflow: hidden;
		pointer-events: none;
	}
	.card {
		position: absolute;
		left: 0;
		top: 0;
		width: 140px;
		height: 182px;
		will-change: transform;
	}
	.side {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: center;
		justify-content: center;
	}
</style>
