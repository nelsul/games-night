<script lang="ts">
	// The poster: the original's wooden table in its dark room, a hand of its cards and two of
	// its green backs, with the spade over it.
	import Logo from './art/Logo.svelte';
	import Card from './Card.svelte';

	let { height = 200 }: { height?: number } = $props();
</script>

<div class="t2-art" style="height: {height}px; --h: {height}px" aria-hidden="true">
	<div class="wood"></div>
	<div class="logo"><Logo size={height * 0.62} /></div>
	<div class="fan">
		<span style="transform: rotate(-16deg) translateY(6%)"><Card card={30} scale={(height * 0.27) / 75} /></span>
		<span style="transform: rotate(-5deg)"><Card card={19} scale={(height * 0.27) / 75} /></span>
		<span style="transform: rotate(7deg) translateY(4%)"><Card card={37} scale={(height * 0.27) / 75} /></span>
	</div>
	<div class="backs">
		<span style="transform: rotate(12deg)"><Card back scale={(height * 0.2) / 75} /></span>
		<span style="transform: rotate(24deg) translateX(-55%)"><Card back scale={(height * 0.2) / 75} /></span>
	</div>
</div>

<style>
	.t2-art {
		position: relative;
		overflow: hidden;
		background: #1c1c1c;
	}
	.wood {
		position: absolute;
		left: 50%;
		top: 46%;
		width: calc(var(--h) * 2.6);
		height: calc(var(--h) * 2.6);
		transform: translateX(-50%);
		background: url('/games/truco2/table.svg') center / cover;
	}
	.logo {
		position: absolute;
		left: 50%;
		top: 5%;
		transform: translateX(-50%);
		filter: drop-shadow(0 4px 10px rgba(0, 0, 0, 0.6));
	}
	.fan {
		position: absolute;
		left: 8%;
		bottom: -8%;
		display: flex;
	}
	.fan span {
		margin-right: calc(var(--h) * -0.1);
		transform-origin: 50% 100%;
	}
	.backs {
		position: absolute;
		right: 9%;
		bottom: 6%;
		display: flex;
	}
</style>
