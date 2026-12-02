<script lang="ts">
	// What stands on a neighborhood, by level: a wooden puxadinho, a house with a pitched
	// roof, a two-floor sobrado, a tower with a water tank. The roof is in the owner's
	// color; by the river everything stands on stilts (palafitas).
	import Box from './Box.svelte';

	let { x, y, level, color, river = false }: { x: number; y: number; level: number; color: string; river?: boolean } = $props();

	const specs = [
		null,
		{ w: 26, d: 22, h: 15, wall: '#c9a27a' },
		{ w: 30, d: 26, h: 20, wall: '#f1e3c8', gable: 13 },
		{ w: 32, d: 28, h: 38, wall: '#f4c9c9', gable: 12 },
		{ w: 34, d: 34, h: 92, wall: '#dfe6e8' }
	];
	const spec = $derived(specs[level]!);
	const z = $derived(river ? 10 : 0);
	const WIN = (wall: string) =>
		`repeating-linear-gradient(90deg,${wall} 0 4px,transparent 4px 10px),repeating-linear-gradient(0deg,${wall} 0 5px,#2c4a5a 5px 11px)`;
	const stilts = $derived([
		[1, 1],
		[spec.w - 4, 1],
		[1, spec.d - 4],
		[spec.w - 4, spec.d - 4]
	]);
</script>

{#if river}
	{#each stilts as [sx, sy] (`${sx},${sy}`)}
		<Box x={x + sx} y={y + sy} w={3} d={3} h={z} wall="#5a3a22" />
	{/each}
{/if}
{#if level === 1}
	<Box {x} {y} {z} w={spec.w} d={spec.d} h={spec.h} wall={spec.wall} roof={color} pattern="repeating-linear-gradient(90deg,transparent 0 5px,rgba(0,0,0,0.18) 5px 6px)">
		{#snippet front()}<i class="part" style="left:9px;top:0;width:8px;height:11px;background:#3b2a1c"></i>{/snippet}
	</Box>
	<i
		class="tin"
		style="left:{x - 3}px;top:{y - 3}px;width:{spec.w + 6}px;height:{spec.d + 6}px;transform:translateZ({z + spec.h + 1}px) rotateX(-12deg);background-color:{color}"
	></i>
{:else if level === 2}
	<Box {x} {y} {z} w={spec.w} d={spec.d} h={spec.h} wall={spec.wall} roof={color} gable={spec.gable}>
		{#snippet front()}
			<i class="part" style="left:6px;top:0;width:7px;height:13px;background:#3b2a1c"></i>
			<i class="part win" style="left:17px;top:6px;width:8px;height:7px"></i>
		{/snippet}
	</Box>
{:else if level === 3}
	<Box {x} {y} {z} w={spec.w} d={spec.d} h={spec.h} wall={spec.wall} roof={color} gable={spec.gable}>
		{#snippet front()}
			<i class="part" style="left:12px;top:0;width:8px;height:13px;background:#3b2a1c"></i>
			<i class="part win" style="left:4px;top:22px;width:8px;height:10px"></i>
			<i class="part win" style="left:20px;top:22px;width:8px;height:10px"></i>
			<i class="part win" style="left:21px;top:5px;width:8px;height:10px"></i>
		{/snippet}
	</Box>
{:else if level === 4}
	<Box {x} {y} {z} w={spec.w} d={spec.d} h={spec.h} wall={spec.wall} roof={color} pattern={WIN(spec.wall)}>
		{#snippet top()}<i class="part" style="inset:0;box-shadow:inset 0 0 0 4px {color};background:#c9d1d4"></i>{/snippet}
	</Box>
	<Box x={x + 6} y={y + 6} z={z + spec.h} w={12} d={12} h={9} wall="#3a8fd0" roof="#5fb4e8" />
{/if}

<style>
	.part {
		position: absolute;
	}
	.win {
		background: #2c4a5a;
		outline: 2px solid #fff;
	}
	.tin {
		position: absolute;
		transform-origin: 50% 100%;
		background-image: repeating-linear-gradient(90deg, transparent 0 4px, rgba(0, 0, 0, 0.2) 4px 5px);
		pointer-events: none;
	}
</style>
