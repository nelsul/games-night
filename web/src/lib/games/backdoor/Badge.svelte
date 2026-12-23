<script lang="ts">
	// The secret badge: hidden until you hold it, so nobody peeks at your phone. Open or closed,
	// its frame looks the same for both teams: only who reads it up close learns the role.
	import { onDestroy } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import Dev from './art/Dev.svelte';
	import Hacker from './art/Hacker.svelte';
	import Security from './art/Security.svelte';
	import Social from './art/Social.svelte';
	import ProductOwner from './art/ProductOwner.svelte';
	import ZeroDay from './art/ZeroDay.svelte';
	import Deepfake from './art/Deepfake.svelte';
	import Freelancer from './art/Freelancer.svelte';
	import type { RoomPlayer } from '$lib/api';
	import { roleInfo, type MatchView } from './types';
	import { haptic, sound } from '$lib/feel.svelte';

	let { match, people }: { match: MatchView; people: Record<string, RoomPlayer> } = $props();

	const art = { dev: Dev, security: Security, hacker: Hacker, social: Social, po: ProductOwner, zeroday: ZeroDay, deepfake: Deepfake, freelancer: Freelancer };
	const info = $derived(roleInfo[match.me.role]);
	const Art = $derived(art[info.art]);
	let open = $state(false);
	const low = new MediaQuery('(max-height: 700px)');

	// A mouse opens it at once. A finger may be starting to scroll the page: the badge waits for
	// it to rest a moment, and a drag before that scrolls and shows nothing.
	const REST = 150;
	const DRAG = 8;
	let resting: { timer: ReturnType<typeof setTimeout>; x: number; y: number } | null = null;

	function show() {
		resting = null;
		open = true;
		sound('reveal');
		haptic('select');
	}
	function hide() {
		if (resting) clearTimeout(resting.timer);
		resting = null;
		open = false;
	}
	function press(e: PointerEvent) {
		hide();
		if (e.pointerType === 'mouse') show();
		else resting = { timer: setTimeout(show, REST), x: e.clientX, y: e.clientY };
	}
	function move(e: PointerEvent) {
		if (resting && Math.hypot(e.clientX - resting.x, e.clientY - resting.y) > DRAG) hide();
	}
	onDestroy(hide);

	// While the badge is open a finger that slips doesn't scroll the page (which would close it).
	// Svelte's own touch handlers are passive and can't stop a scroll.
	function holdStill(node: HTMLElement) {
		const stop = (e: TouchEvent) => open && e.cancelable && e.preventDefault();
		node.addEventListener('touchmove', stop, { passive: false });
		return { destroy: () => node.removeEventListener('touchmove', stop) };
	}

	const asLabel: Record<string, string> = {
		hacker: 'hacker',
		social_engineer: 'Engenharia Social',
		zero_day: 'Zero-day',
		deepfake: 'Deepfake',
		analyst_candidate: 'pode ser o Analista'
	};
	const knowsTitle = $derived(
		match.me.role === 'product_owner'
			? 'Um destes é o Analista de Segurança'
			: match.me.role === 'analyst'
				? 'Hackers que você enxerga'
				: 'Seus comparsas'
	);
</script>

<div class="badge">
	<div class="strip"><span>CUDIA · ACESSO</span><span>{open ? 'segure' : ''}</span></div>
	<button
		type="button"
		class="hold"
		use:holdStill
		onpointerdown={press}
		onpointermove={move}
		onpointerup={hide}
		onpointerleave={hide}
		onpointercancel={hide}
		onkeydown={(e) => (e.key === ' ' || e.key === 'Enter') && (open = true)}
		onkeyup={hide}
		onblur={hide}
		oncontextmenu={(e) => e.preventDefault()}
		aria-label="Segure para ver seu crachá"
	>
		{#if open}
			<span class="role">
				<Art size={low.current ? 56 : 96} />
				<span class="who">
					<span class="muted small">Você é</span>
					<strong>{info.name}</strong>
					<span class="team">{info.team === 'devs' ? 'Time Devs' : 'Time Hackers'}</span>
				</span>
			</span>
			<!-- The names come before the text: they are what a badge is opened for. -->
			{#if match.me.knows.length}
				<span class="knows">
					<span class="muted small">{knowsTitle}</span>
					{#each match.me.knows as k (k.id)}
						<span class="chip"
							><span class="n">{people[k.id]?.name ?? '?'}</span>{#if match.me.role !== 'product_owner' && k.as !== 'hacker'}<em>{asLabel[k.as]}</em>{/if}</span
						>
					{/each}
				</span>
			{/if}
			<span class="text">{info.text}</span>
		{:else}
			<span class="closed">
				<span class="lock" aria-hidden="true">
					<svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"
						><rect x="5" y="11" width="14" height="9" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg
					>
				</span>
				<strong><span class="touch">Segure para ver</span><span class="mouse">Clique e segure para ver</span></strong>
				<span class="muted small">Esconda a tela dos outros. Solte e o crachá fecha.</span>
			</span>
		{/if}
	</button>
</div>

<style>
	.badge {
		background: var(--bd-surface);
		border: 1px solid var(--bd-line);
		border-radius: 24px;
		overflow: hidden;
	}
	.strip {
		display: flex;
		justify-content: space-between;
		padding: 10px 16px;
		background: #161b22;
		font-family: var(--mono);
		font-size: 12px;
		font-weight: 700;
		color: var(--bd-muted);
	}
	.hold {
		width: 100%;
		min-height: 240px;
		border: none;
		background: none;
		padding: 18px 16px;
		display: flex;
		flex-direction: column;
		gap: 14px;
		text-align: left;
		cursor: pointer;
		touch-action: pan-y;
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
	}
	.closed {
		margin: auto;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		text-align: center;
	}
	.lock {
		color: var(--bd-muted);
	}
	/* With a mouse, "segure" means holding the click. */
	.mouse {
		display: none;
	}
	@media (hover: hover) and (pointer: fine) {
		.touch {
			display: none;
		}
		.mouse {
			display: inline;
		}
	}
	.role,
	.text,
	.knows {
		animation: bd-reveal 0.28s ease-out;
	}
	@keyframes bd-reveal {
		from {
			opacity: 0;
			transform: translateY(8px) scale(0.97);
		}
		to {
			opacity: 1;
			transform: none;
		}
	}
	.role {
		display: flex;
		gap: 14px;
		align-items: center;
	}
	.who {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.who strong {
		font-size: 26px;
		line-height: 1.1;
	}
	.team {
		font-size: 12px;
		font-weight: 600;
		color: var(--bd-muted);
	}
	.text {
		font-size: 15px;
		line-height: 1.45;
		color: #c9d1d9;
	}
	.knows {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		align-items: center;
		border-top: 1px solid var(--bd-line);
		border-bottom: 1px solid var(--bd-line);
		padding: 12px 0;
	}
	.knows .small {
		width: 100%;
	}
	.chip {
		display: inline-flex;
		align-items: baseline;
		gap: 8px;
		min-width: 0;
		max-width: 100%;
		padding: 6px 12px;
		border-radius: 14px;
		background: #21262d;
		font-family: var(--mono);
		font-size: 14px;
	}
	.n {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.chip em {
		flex: none;
		font-size: 12px;
		font-style: normal;
		color: var(--bd-muted);
	}
	.small {
		font-size: 13px;
	}
	/* A short phone (an iPhone SE in Safari): role, names and text all fit above the button. */
	@media (max-height: 700px) {
		.strip {
			padding: 6px 14px;
		}
		.hold {
			min-height: 200px;
			padding: 10px 14px;
			gap: 8px;
		}
		.who {
			gap: 1px;
		}
		.who strong {
			font-size: 21px;
		}
		.knows {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			padding: 8px 0;
		}
		.knows .small {
			grid-column: 1 / -1;
		}
		.chip {
			flex-direction: column;
			gap: 0;
			padding: 4px 10px;
			border-radius: 10px;
			font-size: 13px;
			line-height: 1.3;
		}
		.n {
			white-space: normal;
			overflow-wrap: anywhere;
		}
		.chip em {
			font-size: 11px;
		}
		.text {
			font-size: 13px;
			line-height: 1.35;
		}
	}
</style>
