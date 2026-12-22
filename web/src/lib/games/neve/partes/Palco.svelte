<script lang="ts">
	// The ground of a fight, with everybody on it: the company on the left, the creatures on the
	// right. Names, life and intentions are on the cards above and below; touching a figure does
	// the same as touching its card.
	import Figura from '../art/Figura.svelte';
	import { pintada } from '../art/pintadas';
	import { foeKey, heroKey, useJogo } from '../jogo.svelte';
	import type { Foe, Hero } from '../types';
	import { hovers, mirrored, sizeOf, spot, type Spot } from './palco';

	let {
		heroes,
		foes,
		shown,
		acting,
		near = false,
		foeAimed,
		allyAimed,
		out,
		onhero,
		onfoe
	}: { heroes: Hero[]; foes: Foe[]; shown: Foe[]; acting: string; near?: boolean; foeAimed?: number; allyAimed?: string; out: (e: Foe) => boolean; onhero: (h: Hero) => void; onfoe: (e: Foe) => void } = $props();
	const jogo = useJogo();
	// `near`: the picture behind has little ground (the tower's wall starts low), so nobody stands far back.

	const place = (s: Spot, size: number, ratio: number) => `--x: ${s.x}; --y: ${s.y}; --s: ${size * s.depth}; --r: ${ratio}; z-index: ${Math.round(40 - s.y)}`;
	/** The tallest one there, and how crowded the fuller side is: both make everybody a bit smaller. */
	const top = $derived(Math.max(1, ...foes.map((e) => sizeOf(e.def))));
	const crowd = $derived(Math.max(heroes.length, foes.length) > 2 ? 39 : 43);
	const ratioOf = (key: string, drawn: number) => {
		const p = pintada(key);
		return p ? p.w / p.h : drawn;
	};
</script>

<div class="palco">
	<div class="ground" style="--top: {top}; --crowd: {crowd}; --depth: {near ? 0.5 : 1}">
		{#each heroes as h, i (h.id)}
			{@const down = h.hp <= 0}
			{@const fallen = down && !!pintada(`heroi/${h.id}/caido`)}
			{@const key = `heroi/${h.id}`}
			<button class="who hero {jogo.fx[heroKey(h.id)] ?? ''}" class:down class:fallen class:painted={!!pintada(key)} class:now={acting === h.id} class:aimed={allyAimed === h.id} style={place(spot('heroi', i, heroes.length), 1, ratioOf(fallen ? `${key}/caido` : key, 160 / 240))} tabindex="-1" aria-hidden="true" onclick={() => onhero(h)}>
				<span class="mark"></span><span class="shadow"></span>
				<span class="fig"><span class="face" class:turned={mirrored(fallen ? `${key}/caido` : key)}><Figura tipo="heroi" id={h.id} height="100%" pose={down ? 'caido' : ''} /></span></span>
				{#each jogo.floats.filter((x) => x.key === heroKey(h.id)) as x (x.id)}<span class="nv-float {x.tone}">{x.text}</span>{/each}
			</button>
		{/each}
		{#each foes as e, i (e.id)}
			{@const key = `inimigo/${e.def}`}
			{@const gone = e.hp <= 0 || !!e.fled}
			{#if shown.includes(e)}
				<button class="who foe {jogo.fx[foeKey(e.id)] ?? ''}" class:gone class:painted={!!pintada(key)} class:up={!!e.aloft} class:hover={hovers(e.def)} class:out={out(e)} class:aimed={foeAimed === e.id} style={place(spot('inimigo', i, foes.length), sizeOf(e.def), ratioOf(key, 1))} tabindex="-1" aria-hidden="true" disabled={gone} onclick={() => onfoe(e)}>
					<span class="mark"></span><span class="shadow"></span>
					<span class="fig"><span class="face" class:turned={!!pintada(key) && mirrored(key)}><Figura tipo="inimigo" id={e.def} height="100%" /></span></span>
					{#each jogo.floats.filter((x) => x.key === foeKey(e.id)) as x (x.id)}<span class="nv-float {x.tone}">{x.text}</span>{/each}
				</button>
			{/if}
		{/each}
	</div>
</div>

<style>
	.palco {
		position: relative;
		flex: 1;
		min-height: 0;
		/* Who is in front of whom is a matter of the stage: nobody covers a roll or a sheet. */
		isolation: isolate;
		container: palco / size;
	}
	.ground {
		position: absolute;
		inset: 0;
	}
	.who {
		/* A grown hero's height; --k flattens the depth when there is little room for it. */
		--u: min(48cqh, var(--crowd) * 1cqw);
		--k: var(--depth);
		--h: min(var(--s) * var(--u), (99 - var(--y) * var(--k)) * 1cqh, 50cqw / var(--r));
		--w: calc(var(--h) * var(--r));
		position: absolute;
		bottom: calc(var(--y) * var(--k) * 1cqh);
		left: clamp(var(--w) / 2, var(--x) * 1cqw, 100cqw - var(--w) / 2);
		width: var(--w);
		height: var(--h);
		margin-left: calc(var(--w) / -2);
		padding: 0;
		border: 0;
		background: none;
		transition:
			left 0.4s,
			bottom 0.4s,
			opacity 0.4s;
	}
	@container palco (max-height: 190px) {
		.who {
			--u: min(86cqh, 96cqh / var(--top), 34cqw);
			--k: 0.12;
		}
	}
	.fig,
	.face {
		position: absolute;
		inset: 0;
		display: flex;
		justify-content: center;
	}
	.turned {
		transform: scaleX(-1);
	}
	/* The shadow is what puts a figure on the ground. The drawn ones bring their own. */
	.shadow,
	.mark {
		position: absolute;
		left: 50%;
		bottom: 0;
		width: min(86%, var(--h) * 0.8);
		aspect-ratio: 5 / 1;
		border-radius: 50%;
		transform: translate(-50%, 38%);
	}
	.painted .shadow {
		background: radial-gradient(closest-side, rgba(47, 42, 51, 0.5), rgba(47, 42, 51, 0.28) 55%, transparent);
	}
	.mark {
		display: none;
		width: min(104%, var(--h));
	}
	.now .mark,
	.aimed .mark {
		display: block;
		border: 2.5px solid #a8501f;
		background: rgba(242, 193, 78, 0.35);
	}
	.hero.aimed .mark {
		border-color: #35634d;
		background: rgba(143, 190, 160, 0.4);
	}
	/* Off the ground on purpose: the shadow stays where it was, smaller. */
	.up .fig,
	.hover .fig {
		animation: nv-hover 3.2s ease-in-out infinite;
	}
	.up {
		--lift: -34%;
	}
	.hover {
		--lift: -9%;
	}
	.up .shadow,
	.hover .shadow {
		width: 74%;
	}
	/* With nothing touching the ground, the shadow alone says where they are: darker. */
	.painted.up .shadow,
	.painted.hover .shadow {
		background: radial-gradient(closest-side, rgba(47, 42, 51, 0.72), rgba(47, 42, 51, 0.45) 60%, transparent);
	}
	@container palco (max-height: 190px) {
		.up {
			--u: min(66cqh, 34cqw);
			--lift: -20%;
		}
	}
	.out .fig {
		opacity: 0.8;
		filter: saturate(0.55);
	}
	.gone {
		opacity: 0;
		pointer-events: none;
	}
	.down .fig {
		/* Lying on the ground, until there is a picture of them fallen. */
		filter: grayscale(0.6);
		transform: translate(calc(var(--h) * -0.3), calc(var(--w) * -0.22)) rotate(84deg) scale(0.86);
		transform-origin: bottom;
		transition: transform 0.4s;
	}
	.down:not(.fallen) .shadow {
		width: calc(var(--h) * 0.9);
		transform: translate(-30%, 38%);
	}
	/* A hero painted fallen needs no turning: only the color goes. */
	.down.fallen .fig {
		filter: grayscale(0.45);
		transform: none;
	}
	.hero.golpe .fig {
		animation: strike-right 0.36s ease-in-out;
	}
	.foe.golpe .fig {
		animation: strike-left 0.36s ease-in-out;
	}
	.dano .fig,
	.perfeito .fig {
		animation: nv-shake 0.4s;
	}
	.perfeito::after {
		content: '';
		position: absolute;
		top: 50%;
		left: 50%;
		width: 90px;
		height: 90px;
		margin: -45px;
		border-radius: 50%;
		border: 3px solid var(--nv-bronze);
		animation: ring 0.5s ease-out forwards;
	}
	@keyframes nv-hover {
		0%,
		100% {
			transform: translateY(var(--lift));
		}
		50% {
			transform: translateY(calc(var(--lift) - 4%));
		}
	}
	@keyframes strike-right {
		50% {
			transform: translateX(18px);
		}
	}
	@keyframes strike-left {
		50% {
			transform: translateX(-18px);
		}
	}
	@keyframes ring {
		from {
			transform: scale(0.3);
		}
		to {
			transform: scale(1.5);
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.who,
		.who .fig,
		.perfeito::after {
			animation: none;
			transition: none;
		}
		.up .fig,
		.hover .fig {
			transform: translateY(var(--lift));
		}
	}
</style>
