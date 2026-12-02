<script lang="ts">
	// A solid box for the CSS 3D board: four walls standing up from the board and a top
	// (or a pitched roof). x/y place it on its parent, z lifts it, rot turns it around its
	// center. `front` draws on the south wall: its top edge is the ground.
	import type { Snippet } from 'svelte';

	let {
		x,
		y,
		z = 0,
		w,
		d,
		h,
		wall,
		roof = wall,
		pattern = '',
		sidePattern = '',
		gable = 0,
		rot = 0,
		front,
		top
	}: {
		x: number;
		y: number;
		z?: number;
		w: number;
		d: number;
		h: number;
		wall: string;
		roof?: string;
		pattern?: string;
		sidePattern?: string;
		gable?: number;
		rot?: number;
		front?: Snippet;
		top?: Snippet;
	} = $props();

	const side = $derived(sidePattern || pattern);
	// Shading by an inset shadow, not a filter: filters on hundreds of 3D faces are slow.
	const face = (pat: string, shade: number) =>
		`background-color:${wall};${pat ? `background-image:${pat};` : ''}${shade < 1 ? `box-shadow:inset 0 0 0 999px rgba(0,0,0,${(1 - shade).toFixed(2)})` : ''}`;
	const gableClip = $derived(
		gable ? `width:${h + gable}px;clip-path:polygon(0 0,${h}px 0,${h + gable}px 50%,${h}px 100%,0 100%)` : `width:${h}px`
	);
	const slope = $derived(Math.hypot(d / 2, gable) + 3);
	const angle = $derived((Math.atan2(gable, d / 2) * 180) / Math.PI);
</script>

<div
	class="box"
	style="left:{x}px;top:{y}px;width:{w}px;height:{d}px;transform:translateZ({z}px){rot ? ` rotateZ(${rot}deg)` : ''}"
>
	<div style="left:0;top:0;width:{w}px;height:{h}px;transform-origin:0 0;transform:rotateX(90deg);{face(pattern, 0.78)}"></div>
	<div style="left:0;top:{d}px;width:{w}px;height:{h}px;transform-origin:0 0;transform:rotateX(90deg);{face(pattern, 1)}">
		{@render front?.()}
	</div>
	<div style="left:0;top:0;height:{d}px;transform-origin:0 0;transform:rotateY(-90deg);{gableClip};{face(side, 0.9)}"></div>
	<div style="left:{w}px;top:0;height:{d}px;transform-origin:0 0;transform:rotateY(-90deg);{gableClip};{face(side, 0.68)}"></div>
	{#if gable}
		<div
			class="roof"
			style="left:-3px;top:0;width:{w + 6}px;height:{slope}px;transform-origin:50% 0;transform:translateZ({h}px) rotateX({angle}deg);background-color:{roof};box-shadow:inset 0 0 0 999px rgba(0,0,0,0.2)"
		></div>
		<div
			class="roof"
			style="left:-3px;top:{d}px;width:{w + 6}px;height:{slope}px;transform-origin:50% 0;transform:translateZ({h}px) rotateX({180 - angle}deg);background-color:{roof}"
		></div>
	{:else}
		<div style="left:0;top:0;width:{w}px;height:{d}px;transform:translateZ({h}px);background:{roof}">{@render top?.()}</div>
	{/if}
</div>

<style>
	.box {
		position: absolute;
		transform-origin: 50% 50%;
		transform-style: preserve-3d;
		pointer-events: none;
	}
	.box > div {
		position: absolute;
		backface-visibility: visible;
	}
	.roof {
		background-image: repeating-linear-gradient(90deg, transparent 0 5px, rgba(0, 0, 0, 0.14) 5px 6px);
	}
</style>
