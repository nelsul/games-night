<script lang="ts">
	// What stands on a hex, each kind with a silhouette of its own. Drawn around 0,0.
	// A painted piece listed in figuras.json ("mapa/<kind>") takes a silhouette's place.
	import { pintada } from '../art/pintadas';
	import type { Place } from '../types';
	let { place }: { place: Place } = $props();

	const kind = $derived(place.kind === 'lenha' ? 'fogueira' : place.kind === 'passagem' && place.done ? 'passagem_aberta' : place.kind);
	const img = $derived(pintada(`mapa/${kind}`));
	/** Every piece stands on the same line; the tower, where the road ends, rises above its hex. */
	const size = $derived(kind === 'torre' ? 76 : 50);
	const ticked = $derived(place.done && place.kind !== 'vila' && place.kind !== 'passagem' && place.kind !== 'fogueira');
</script>

{#if img}
	<g class="marcador" class:done={place.done && place.kind !== 'vila' && place.kind !== 'passagem'} class:frozen={place.frozen}>
		<image href={img.src} x={-size / 2} y={16 - size * 0.88} width={size} height={size} />
		{#if place.frozen || place.held}<g transform="translate(15 11)"><circle r="9" fill={place.held ? '#ffd27a' : '#cfe6fb'} stroke="#3b3a45" stroke-width="1.4" />{#if place.held}<path d="M0-6c1 3 5 4 5 8a5 5 0 0 1-10 0c0-3 2-4 3-6 .5 1.5 1 2 2 2.500C-.5-3 0-4 0-6z" fill="#c4521f" />{:else}<path d="M0-6V6M-5.2-3 5.2 3M5.2-3-5.2 3" stroke="#2f567d" stroke-width="1.8" stroke-linecap="round" />{/if}</g>{/if}
		{#if ticked}<g stroke="#3b3a45" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" fill="none"><circle cx="13" cy="12" r="7" fill="#f4ede0" stroke-width="1.4" /><path d="M10 12l2.5 2.5L16.5 9.5" /></g>{/if}
	</g>
{:else}
<g class="marcador" class:done={place.done && place.kind !== 'vila'} stroke="#3b3a45" stroke-width="1.4" stroke-linejoin="round" stroke-linecap="round" fill="none">
	{#if place.kind === 'vila'}
		<path d="M-20 13V-1h16v14zM2 13V-4h18v17z" fill="#f6ecd6" />
		<path d="M-23 0-12-11-1 0zM-1-3 11-16 23-3z" fill="#b5523a" />
		<path d="M-15 13V6h5v7zM8 13V5h6v8z" fill="#7a5a3c" /><path d="M-17-14c0-3 3-3 2-7" opacity=".6" />
	{:else if place.kind === 'fogueira' || place.kind === 'lenha'}
		<path d="M-14 13 13 5M14 13-13 5" stroke-width="4.5" stroke="#6e4f31" />
		<path d="M0-17c3 7 11 10 11 18a11 11 0 0 1-22 0c0-6 4-8 6-12 1 3 2 4 4 5-1-5 0-8 1-11z" fill="#e07b39" />
		<path d="M0-4c2 3 5 5 5 8a5 5 0 0 1-10 0c0-3 3-5 5-8z" fill="#f2c14e" stroke="none" />
	{:else if place.kind === 'marco'}
		<path d="M-11 14C-12-6-8-19 0-19S12-6 11 14z" fill="#cfc6b4" />
		<path d="M0-12c4 0 5 4 5.5 8l2 3h-15l2-3C-5-8-4-12 0-12z" fill="#b08d57" /><circle cx="0" cy="1.5" r="1.8" fill="#b08d57" /><path d="M-6 9h12" opacity=".6" />
		<path d="M-17 14c2-4 4-4 6 0M11 14c2-4 4-4 6 0" stroke="#6f8459" />
	{:else if place.kind === 'sitio'}
		<path d="M-18 14C-18-8-10-18 0-18S18-8 18 14z" fill="#a89584" /><path d="M-9 14C-9 0-6-7 0-7S9 0 9 14z" fill="#3b3a45" />
		<path d="M-15-2l6 2M15-2l-6 2M-8-14l3 6M8-14l-3 6" opacity=".7" />
	{:else if place.kind === 'evento'}
		<path d="M0 15V-16" stroke-width="3" stroke="#7a5a3c" /><path d="M-15-15h24l6 5-6 5h-24z" fill="#ead9b0" /><path d="M-9-10h3M-3-10h3M3-10h3" stroke-width="2.2" />
		<path d="M10 2h-20l-5 4 5 4h20z" fill="#ead9b0" />
	{:else if place.kind === 'bau'}
		<path d="M-15 12V-3h30v15z" fill="#a8703f" /><path d="M-15-3c0-13 30-13 30 0z" fill="#c08a52" /><path d="M-4-6h8v9h-8z" fill="#f2c14e" /><path d="M-10-10v22M10-10v22" opacity=".6" />
	{:else if place.kind === 'passagem'}
		<path d="M-22 15V-14h9v29zM13 15V-14h9v29z" fill="#b8ad9c" /><path d="M-25-14h50v-7h-50z" fill="#a89b88" />
		{#if place.done}<path d="M-13 15V-14M13 15V-14" opacity=".5" />{:else}<path d="M-13 14V-14h26v28zM-6 14v-28M0 14v-28M6 14v-28M-13-4h26M-13 6h26" stroke-width="1.8" fill="#6e6a75" fill-opacity=".45" />{/if}
	{:else if place.kind === 'vestigio'}
		<path d="M-6 12c-5-1-7-5-4-8 2-2 6-2 7 1s1 7-3 7zM6-1C1-2-1-6 2-9c2-2 6-2 7 1s1 7-3 7z" fill="#7a5a3c" opacity=".75" stroke="none" /><path d="M14 6l1.6 3.4L19 11l-3.4 1.6L14 16l-1.6-3.4L9 11l3.4-1.6z" fill="#f2c14e" stroke-width="1" />
	{:else if place.kind === 'torre'}
		<path d="M-10 15-8-14H8l2 29z" fill="#d9d0c1" /><path d="M-13-14H13L0-33z" fill="#6f7f92" /><path d="M-5-3c0-9 10-9 10 0v6H-5z" fill="#4e5a6b" /><path d="M0-4c3 0 3 3 3.5 5h-7C-3-1-3-4 0-4z" fill="#f2c14e" />
		<path d="M-3 15v-6h6v6z" fill="#5e4a3a" />
	{/if}
	{#if ticked}
		<circle cx="13" cy="12" r="7" fill="#f4ede0" /><path d="M10 12l2.5 2.5L16.5 9.5" stroke-width="1.8" />
	{/if}
</g>
{/if}

<style>
	.frozen > image {
		filter: saturate(0.35) brightness(1.12) hue-rotate(160deg);
	}
	.done {
		opacity: 0.72;
	}
</style>
