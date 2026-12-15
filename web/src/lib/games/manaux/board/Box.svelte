<script lang="ts">
	// A solid box for the CSS 3D board: four walls standing up from the board and a top
	// (or a pitched roof). x/y place it on its parent, z lifts it. `front` draws on the
	// south wall: its top edge is the floor. With legs, the box stands that much higher on
	// four stilts at its corners (palafitas), drawn on its own walls. A post (a column, a
	// pier: a few px wide) is two planes crossed through its middle instead; lid={false}
	// leaves out a top that something else covers.
	//
	// The faces are the parent's own children, with no element of the box around them: in a
	// 3D scene every element is a compositing layer of its own, and phones run out of memory
	// for them (a wrapper, or a separate box per stilt, would each be one more).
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
		legs = 0,
		post = false,
		lid = true,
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
		legs?: number;
		post?: boolean;
		lid?: boolean;
		front?: Snippet;
		top?: Snippet;
	} = $props();

	const side = $derived(sidePattern || pattern);
	// Where the floor is, and the roof.
	const floor = $derived(z + legs);
	const up = $derived(floor + h);
	// Shading by an inset shadow, not a filter: filters on hundreds of 3D faces are slow.
	// A wall on legs reaches down to z; its part under the floor is a transparent border, out
	// of the background and the shade, where the stilts are drawn.
	const face = (pat: string, shade: number) =>
		`background-color:${wall};${pat ? `background-image:${pat};` : ''}${shade < 1 ? `box-shadow:inset 0 0 0 999px rgba(0,0,0,${(1 - shade).toFixed(2)})` : ''}`;
	const STILT = '#5a3a22';
	// Two stilts, 3px wide and 1px in from each end of a wall.
	const stilts = (ns: boolean, shade: number) => {
		const c = `color-mix(in srgb,${STILT} ${Math.round(shade * 100)}%,#000)`;
		const at = ns ? `left:0;right:0;bottom:100%;height:${legs}px` : `top:0;bottom:0;right:100%;width:${legs}px`;
		return `${at};background:linear-gradient(${ns ? 90 : 180}deg,transparent 1px,${c} 1px 4px,transparent 4px calc(100% - 4px),${c} calc(100% - 4px) calc(100% - 1px),transparent calc(100% - 1px))`;
	};
	// North and south walls: the floor-to-roof height runs down the element.
	const across = $derived(`width:${w}px;height:${h + legs}px;border-top:${legs}px solid transparent`);
	// West and east walls: it runs across.
	const along = $derived(`height:${d}px;width:${legs + h + gable}px;border-left:${legs}px solid transparent`);
	// A gable wall (plain, shaded in its color) has the triangle under the roof painted on, as
	// a clip-path would be one more layer per wall.
	const gabled = (shade: number) => {
		const c = `color-mix(in srgb,${wall} ${Math.round(shade * 100)}%,#000)`;
		return `background:linear-gradient(${c},${c}) 0 0/${h}px 100% no-repeat,linear-gradient(to top right,${c} 50%,transparent 50%) ${h}px 0/${gable}px 50% no-repeat,linear-gradient(to bottom right,${c} 50%,transparent 50%) ${h}px 100%/${gable}px 50% no-repeat`;
	};
	const sideFace = (shade: number) => (gable ? gabled(shade) : face(side, shade));
	const slope = $derived(Math.hypot(d / 2, gable) + 3);
	const angle = $derived((Math.atan2(gable, d / 2) * 180) / Math.PI);
</script>

{#if post}
	<div class="f" style="left:{x}px;top:{y + d / 2}px;width:{w}px;height:{h}px;transform:translateZ({z}px) rotateX(90deg);{face(pattern, 0.9)}"></div>
	<div class="f" style="left:{x + w / 2}px;top:{y}px;width:{h}px;height:{d}px;transform:translateZ({z}px) rotateY(-90deg);{face(side, 0.75)}"></div>
{:else}
	<div class="f" style="left:{x}px;top:{y}px;{across};transform:translateZ({z}px) rotateX(90deg);{face(pattern, 0.78)}">
		{#if legs}<i class="legs" style={stilts(true, 0.78)}></i>{/if}
	</div>
	<div class="f" style="left:{x}px;top:{y + d}px;{across};transform:translateZ({z}px) rotateX(90deg);{face(pattern, 1)}">
		{#if legs}<i class="legs" style={stilts(true, 1)}></i>{/if}
		{@render front?.()}
	</div>
	<div class="f" style="left:{x}px;top:{y}px;{along};transform:translateZ({z}px) rotateY(-90deg);{sideFace(0.9)}">
		{#if legs}<i class="legs" style={stilts(false, 0.9)}></i>{/if}
	</div>
	<div class="f" style="left:{x + w}px;top:{y}px;{along};transform:translateZ({z}px) rotateY(-90deg);{sideFace(0.68)}">
		{#if legs}<i class="legs" style={stilts(false, 0.68)}></i>{/if}
	</div>
	{#if gable}
		<div
			class="f roof"
			style="left:{x - 3}px;top:{y}px;width:{w + 6}px;height:{slope}px;transform-origin:50% 0;transform:translateZ({up}px) rotateX({angle}deg);background-color:{roof};box-shadow:inset 0 0 0 999px rgba(0,0,0,0.2)"
		></div>
		<div
			class="f roof"
			style="left:{x - 3}px;top:{y + d}px;width:{w + 6}px;height:{slope}px;transform-origin:50% 0;transform:translateZ({up}px) rotateX({180 - angle}deg);background-color:{roof}"
		></div>
	{:else if lid}
		<div class="f" style="left:{x}px;top:{y}px;width:{w}px;height:{d}px;transform:translateZ({up}px);background:{roof}">{@render top?.()}</div>
	{/if}
{/if}

<style>
	.f {
		position: absolute;
		transform-origin: 0 0;
		background-clip: padding-box;
		backface-visibility: visible;
		pointer-events: none;
	}
	/* in the transparent border under the floor */
	.legs {
		position: absolute;
	}
</style>
