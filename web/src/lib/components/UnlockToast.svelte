<script lang="ts">
	// "Conquista desbloqueada!": looks for achievements I unlocked and haven't been told about
	// (GET /api/me/achievements?new=1), shows them for a few seconds, and marks them as told.
	// It looks each time `when` turns true, and once on mount when it starts true: the room page
	// passes "the match just finished", the home page leaves it on to catch unlocks missed.
	// While `hold` is true what it found waits: the game is showing something of its own. `after`
	// is how long to wait once it's free, in ms: the result is seen before the toast covers it.
	import { untrack } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { haptic, ms } from '$lib/feel.svelte';
	import { gameName, markAchievementsSeen, unseenAchievements, type Achievement } from '$lib/history';
	import { stageClosed } from '$lib/native';
	import Icon from './Icon.svelte';

	let { when = true, hold = false, after = 0 }: { when?: boolean; hold?: boolean; after?: number } = $props();

	const HOLD_MS = 8000;
	const NAMES = 3;

	let items = $state<Achievement[]>([]);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let looking = false;
	// Gone before the answer came (the person moved on): they weren't told, so nothing is marked.
	let alive = true;

	// Shown only to someone looking: a hidden page (the app in the background, another tab) waits
	// until it is visible again, or nobody would ever see the toast that marked them as told. So
	// does a page behind a native game's stage.
	async function visible(): Promise<void> {
		await stageClosed();
		if (document.visibilityState === 'visible') return;
		await new Promise<void>((resolve) => {
			const on = () => {
				if (document.visibilityState !== 'visible') return;
				document.removeEventListener('visibilitychange', on);
				resolve();
			};
			document.addEventListener('visibilitychange', on);
		});
	}

	// Waits for the game to be done with what it is showing.
	let waiting: (() => void)[] = [];
	const free = () => (hold ? new Promise<void>((resolve) => waiting.push(resolve)) : Promise.resolve());
	$effect(() => {
		if (hold) return;
		for (const go of waiting) go();
		waiting = [];
	});

	async function look() {
		if (looking) return;
		looking = true;
		try {
			await visible();
			if (!alive) return;
			const fresh = await unseenAchievements();
			if (!fresh.length) return;
			await free();
			if (after) await new Promise((resolve) => setTimeout(resolve, after));
			await visible();
			if (!alive) return;
			const shown = new Set(items.map((a) => a.key));
			items = [...items, ...fresh.filter((a) => !shown.has(a.key))];
			haptic('success');
			clearTimeout(timer);
			timer = setTimeout(close, HOLD_MS);
			await markAchievementsSeen(fresh.map((a) => a.key));
		} finally {
			looking = false;
		}
	}

	function close() {
		clearTimeout(timer);
		items = [];
	}

	let was = false;
	$effect(() => {
		const on = when;
		if (on && !was) untrack(look);
		was = on;
	});

	$effect(() => () => {
		alive = false;
		clearTimeout(timer);
	});

	const label = (a: Achievement) => (a.game ? `${a.name} (${gameName(a.game)})` : a.name);
</script>

<div class="slot" aria-live="polite">
	{#if items.length}
		<div class="toast" in:fly={{ y: -24, duration: ms(380), easing: backOut }} out:fade={{ duration: ms(180) }}>
			<span class="icon" aria-hidden="true"><Icon name="trophy" size={24} /></span>
			<a class="text" href="/conquistas" onclick={close}>
				<strong>{items.length === 1 ? 'Conquista desbloqueada!' : `${items.length} conquistas desbloqueadas!`}</strong>
				{#each items.slice(0, NAMES) as a (a.key)}
					<span class="name">{label(a)}</span>
				{/each}
				{#if items.length > NAMES}<span class="more">e mais {items.length - NAMES}</span>{/if}
			</a>
			<button class="close" onclick={close} aria-label="Fechar aviso de conquista"><Icon name="close" size={18} /></button>
		</div>
	{/if}
</div>

<style>
	.slot {
		position: fixed;
		left: 50%;
		top: calc(10px + var(--safe-top));
		transform: translateX(-50%);
		z-index: 80;
		width: min(92vw, 520px);
		pointer-events: none;
	}
	.toast {
		pointer-events: auto;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 6px 10px 12px;
		border-radius: 14px;
		background: linear-gradient(100deg, #3a2c0c, rgba(40, 40, 40, 0.98) 70%);
		border: 1px solid rgba(227, 179, 65, 0.55);
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.55);
		color: #fff;
	}
	.icon {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		background: rgba(227, 179, 65, 0.2);
		color: var(--gold);
		animation: gn-pop 0.5s ease-out;
	}
	.text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		color: #fff;
		text-decoration: none;
		font-size: 14px;
		line-height: 1.3;
	}
	.text strong {
		font-size: 15px;
		color: var(--gold);
	}
	.name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.more {
		font-size: 13px;
		color: var(--muted);
	}
	.close {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border: none;
		background: none;
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
</style>
