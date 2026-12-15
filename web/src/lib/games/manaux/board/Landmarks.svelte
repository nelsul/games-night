<script lang="ts">
	// The 3D pieces standing on the map in the middle of the board, in map coordinates
	// (744 × 744): the Teatro Amazonas on its square, the Ponte Rio Negro, a recreio boat,
	// a ferry with trucks and the trees. With ground, only what lies flat on the map under
	// them (their shadows, the boat's wake), for the board's one flat layer.
	import { ART } from '../art/art';
	import Box from './Box.svelte';
	import Cross from './Cross.svelte';

	let { ground = false }: { ground?: boolean } = $props();

	const shade = 'radial-gradient(closest-side, rgba(0,0,0,0.4), rgba(0,0,0,0))';
	const ARCH =
		'linear-gradient(0deg,#ee9fb2 0 5px,transparent 5px 20px,#ee9fb2 20px),repeating-linear-gradient(90deg,#ee9fb2 0 7px,#6a3d4c 7px 12px,#ee9fb2 12px 16px)';
	const MIDDLE =
		'linear-gradient(0deg,#f6bccb 0 8px,transparent 8px 22px,#f6bccb 22px),repeating-linear-gradient(90deg,#f6bccb 0 9px,#6a3d4c 9px 14px,#f6bccb 14px 20px)';
	const TILES = 'repeating-conic-gradient(#f2c230 0 12deg,#2f9e5a 12deg 24deg,#3a6ff0 24deg 36deg)';
	const STRIPE = 'linear-gradient(0deg,#f4efe6 0 2px,#3a6ff0 2px 5px,#f4efe6 5px)';
	const HAMMOCKS =
		'repeating-linear-gradient(90deg,#f4efe6 0 3px,#f2c230 3px 7px,#f4efe6 7px 9px,#3fbf6f 9px 13px,#f4efe6 13px 15px,#ff8a5c 15px 19px)';

	// Ponte Rio Negro: from one bank to the other.
	const A = [112, 118];
	const Bp = [196, 300];
	const bridgeLen = Math.hypot(Bp[0] - A[0], Bp[1] - A[1]) + 20;
	const bridgeDeg = (Math.atan2(Bp[1] - A[1], Bp[0] - A[0]) * 180) / Math.PI;
	const piers: number[] = [];
	for (let x = -bridgeLen / 2 + 14; x < bridgeLen / 2 - 8; x += 34) piers.push(x);

	const trees: [number, number, 'acai' | 'samauma'][] = [
		[360, 70, 'acai'],
		[700, 120, 'samauma'],
		[430, 220, 'acai'],
		[40, 300, 'samauma'],
		[120, 262, 'acai'],
		[330, 440, 'samauma'],
		[40, 470, 'acai'],
		[700, 250, 'acai'],
		[250, 470, 'samauma'],
		[410, 40, 'samauma']
	];
</script>

{#if ground}
	<i class="disc" style="left:460px;top:104px;width:200px;height:100px;background:{shade}"></i>
	<i class="disc" style="left:246px;top:272px;width:108px;height:40px;transform:rotate(27deg);background:radial-gradient(closest-side, rgba(255,255,255,0.18), rgba(255,255,255,0))"></i>
	{#each trees as [x, y, kind] (`${x},${y}`)}
		{#if kind === 'samauma'}
			<i class="disc" style="left:{x - 30}px;top:{y - 16}px;width:60px;height:32px;background:{shade}"></i>
		{:else}
			<i class="disc" style="left:{x - 12}px;top:{y - 7}px;width:24px;height:14px;background:{shade}"></i>
		{/if}
	{/each}
{:else}
	<!-- Teatro Amazonas -->
	<div class="g" style="left:560px;top:150px">
		<Box x={-86} y={-36} w={172} d={84} h={4} wall="#cfc4ae" roof="#e8e0cf" />
		<Box x={-80} y={-30} w={160} d={58} h={30} z={4} wall="#ee9fb2" roof="#e3879d" pattern={ARCH} />
		<Box x={-34} y={-36} w={68} d={64} h={44} z={4} wall="#f6bccb" roof="#eaa3b5" pattern={MIDDLE} />
		{#each [-26, -10, 6, 22] as cx (cx)}
			<Box x={cx} y={40} w={5} d={5} h={30} z={4} wall="#ffffff" post />
		{/each}
		<Box x={-30} y={26} w={60} d={22} h={5} z={34} wall="#f6bccb" roof="#eaa3b5" />
		<Cross svg={ART.pediment} x={0} y={48} w={60} h={14} n={1} z={39} />
		<Box x={-20} y={-24} w={40} d={40} h={12} z={48} wall="#efe3c8" pattern="repeating-linear-gradient(90deg,#efe3c8 0 5px,#c9b98f 5px 7px)" />
		<Cross svg={ART.dome} x={0} y={-4} w={46} h={30} n={4} z={60} />
		{#each [[22, 61], [19.5, 72], [14, 81], [7, 87]] as [r, z] (z)}
			<i class="disc" style="left:{-r}px;top:{-4 - r}px;width:{2 * r}px;height:{2 * r}px;background:{TILES};transform:translateZ({z}px)"></i>
		{/each}
		<Box x={-4} y={-8} w={8} d={8} h={9} z={88} wall="#efe3c8" roof="#f2c230" />
	</div>

	<!-- Ponte Rio Negro -->
	<div class="g" style="left:{(A[0] + Bp[0]) / 2}px;top:{(A[1] + Bp[1]) / 2}px;transform:rotateZ({bridgeDeg}deg)">
		{#each piers as x (x)}
			<Box x={x - 3} y={-4} w={6} d={8} h={22} wall="#bfb8a8" post />
		{/each}
		<Box x={-bridgeLen / 2} y={-6} w={bridgeLen} d={12} h={3} z={22} wall="#cfc8b8" roof="#8a8478" />
		<Box x={-4} y={-4} w={8} d={8} h={72} wall="#e8e1d2" />
		<Cross svg={ART.cables} x={0} y={0} w={Math.min(200, bridgeLen - 10)} h={72} n={1} />
	</div>

	<!-- A recreio on the Negro -->
	<div class="g" style="left:300px;top:292px;transform:rotateZ(27deg)">
		<Box x={-46} y={-14} w={92} d={28} h={10} wall="#f4efe6" roof="#c9bfa8" pattern={STRIPE} />
		<Box x={-36} y={-11} w={68} d={22} h={12} z={10} wall="#f4efe6" roof="#e23d3d" pattern={HAMMOCKS} sidePattern="none" />
		<Box x={-22} y={-8} w={40} d={16} h={10} z={22} wall="#f4efe6" roof="#e23d3d" pattern="repeating-linear-gradient(90deg,#f4efe6 0 4px,#2c4a5a 4px 9px)" />
	</div>

	<!-- A ferry with two trucks on the Solimões -->
	<div class="g" style="left:330px;top:524px;transform:rotateZ(-9deg)">
		<Box x={-54} y={-18} w={108} d={36} h={6} wall="#5d6f78" roof="#7c8d95" />
		{#each [[-46, '#e23d3d'], [-10, '#3a6ff0']] as [x, c] (x)}
			<Box x={+x} y={-8} w={24} d={14} h={14} z={6} wall={String(c)} />
			<Box x={+x + 24} y={-7} w={9} d={12} h={10} z={6} wall="#efe3c8" roof="#c9c0ae" pattern="linear-gradient(90deg,#efe3c8 0 2px,#2c4a5a 2px 7px,#efe3c8 7px)" />
		{/each}
		<Box x={32} y={-10} w={16} d={20} h={18} z={6} wall="#f4efe6" pattern="linear-gradient(0deg,#f4efe6 0 10px,#2c4a5a 10px 15px,#f4efe6 15px)" />
	</div>

	<!-- Trees -->
	{#each trees as [x, y, kind] (`${x},${y}`)}
		{#if kind === 'samauma'}
			<Cross svg={ART.samauma} {x} {y} w={64} h={84} />
			<i class="disc" style="left:{x - 26}px;top:{y - 14}px;width:52px;height:28px;background:#2b6e45;transform:translateZ(52px)"></i>
			<i class="disc" style="left:{x - 22}px;top:{y - 12}px;width:32px;height:18px;background:#3a8a55;transform:translateZ(60px)"></i>
		{:else}
			<Cross svg={ART.acai} {x} {y} w={40} h={64} />
		{/if}
	{/each}
{/if}

<style>
	.g {
		position: absolute;
		width: 0;
		height: 0;
		transform-style: preserve-3d;
		pointer-events: none;
	}
	.disc {
		position: absolute;
		border-radius: 50%;
		pointer-events: none;
	}
</style>
