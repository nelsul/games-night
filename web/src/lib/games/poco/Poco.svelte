<script lang="ts">
	// A run of Fundo do Poço. Everything shown comes from the server's view; this file never
	// decides a rule or rolls a die. Each answer from the server says what the last action did
	// (its events), and the screen plays them one after the other before showing the new state:
	// the die tumbles, the table busts, the creature strikes back.
	//
	// Look: a dungeon under a castle, laid out like a turn-based RPG, with pixel-art figures.
	// The hero stands on the left, more armored the more pieces they wear, the enemy on the
	// right; the table is in the middle and the hand and the big button at the bottom, within
	// thumb reach.
	import { untrack } from 'svelte';
	import { flip } from 'svelte/animate';
	import { fade, fly, scale } from 'svelte/transition';
	import { backOut, cubicOut } from 'svelte/easing';
	import Title from './Title.svelte';
	import DieTile from './Die.svelte';
	import KindIcon from './art/KindIcon.svelte';
	import Creature from './art/Creature.svelte';
	import Hero from './art/Hero.svelte';
	import SlotIcon from './art/SlotIcon.svelte';
	import GearIcon from './art/GearIcon.svelte';
	import { feel, haptic, ms, reducedMotion, saveFeel } from '$lib/feel.svelte';
	import { hush, unlock } from './audio/core';
	import { sfx } from './audio/sfx';
	import { Music, musicWanted, saveMusicWanted } from './audio/music';
	import { api, ApiError, type Room } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import Icon from '$lib/components/Icon.svelte';
	import { handName, kindName, type Die, type Gear, type MatchView, type Option } from './types';

	let {
		room,
		match,
		onroom,
		onleave,
		onmoment
	}: {
		room: Room;
		match: MatchView;
		onroom: (r: Room) => void;
		onleave: () => void;
		onmoment?: (on: boolean) => void;
	} = $props();

	// `shown` is what is on screen: the server's view, or a step on the way to it while the
	// last action's events play. `target` is the action the screen shows or is heading to.
	let shown = $state<MatchView>(untrack(() => $state.snapshot(match) as MatchView));
	let target = untrack(() => match.seq);
	let playing = $state(false);
	let runId = 0;

	let error = $state('');
	let busy = $state(false);
	let sheet = $state<'' | 'bag' | 'toss' | 'help' | 'quit' | 'gear' | 'foe' | 'swap'>('');
	// The reward a sheet is asking about: which die to throw away, or whether to wear a piece.
	let pending = $state(0);
	let tossing = $state(''); // the kind of die picked to be thrown away

	// What the events light up for a moment.
	let rolling = $state(0); // the die that is tumbling
	let deadDie = $state(0); // the die that repeated a value
	let clash = $state(0); // the value it repeated: the one it hit is marked too
	let bust = $state(false);
	let foeHurt = $state(false);
	let foeLunge = $state(false);
	let foeGone = $state(false);
	let meHurt = $state(false);
	let meLunge = $state(false);
	let meDown = $state(false); // the hero falls
	let slain = $state(false); // the dragon falls
	// The turn is being played out (the blows): the table's numbers and the button wait.
	let resolving = $state(false);
	let note = $state('');
	// The way down to a floor, over the whole screen.
	type Way = { floor: number; layer: string; boss: { id: string; name: string } | null };
	let way = $state<Way | null>(null);
	let sinking = $state(false); // the floor above goes up and away
	let arriving = $state(false); // the new one comes up from below
	let points = $state(untrack(() => match.score)); // the score as it counts up
	type Float = { id: number; where: 'foe' | 'me'; text: string; tone: 'bad' | 'good' | 'info' };
	let floats = $state<Float[]>([]);
	let floatSeq = 0;

	const locked = $derived(busy || playing);
	const foe = $derived(shown.enemy);
	const floors = $derived(Array.from({ length: shown.floors }, (_, i) => i + 1));
	// Values already on the table, as dice or as stones: the faces that would bust.
	// A die still in the air isn't one of them, or the hand would tell what it is about to land on.
	const taken = $derived(new Set([...shown.stones, ...shown.table.filter((d) => d.id !== rolling).map((d) => d.value)].filter((v) => v > 0)));

	const wait = (n: number) => new Promise<void>((r) => setTimeout(r, n));
	const pause = (n: number) => wait(reducedMotion ? n / 2 : n);
	// A screen, a sheet or a list that just appeared puts its buttons right under the finger that
	// brought it: for a moment every tap is taken as the second one of a pair, and dropped (guard).
	const NEWBORN = 600;
	let bornAt = performance.now();
	let turnAt = 0;
	const born = () => (bornAt = performance.now());
	function guard(e: MouseEvent) {
		const at = e.target instanceof Element ? e.target : null;
		// The scenes have a rule of their own (skip).
		if (performance.now() - bornAt >= NEWBORN || !at?.closest('.po') || at.closest('.way, .tap')) return;
		e.preventDefault();
		e.stopPropagation();
	}
	$effect(() => {
		void sheet;
		born();
	});

	// Scenes: the way down, the hero's fall, the dragon's. A tap anywhere skips the rest of
	// one, but not the second tap of the pair that started it.
	const AGAIN = 400;
	let scene = $state(false);
	let sceneAt = 0;
	let skipped = false;
	let cut: (() => void) | null = null;
	function hold(n: number) {
		if (!scene) {
			scene = true;
			skipped = false;
			sceneAt = performance.now();
		}
		if (skipped) return Promise.resolve();
		return new Promise<void>((done) => {
			const timer = setTimeout(() => cut?.(), reducedMotion ? n / 2 : n);
			cut = () => {
				clearTimeout(timer);
				cut = null;
				done();
			};
		});
	}
	function skip() {
		if (performance.now() - sceneAt < AGAIN) return;
		skipped = true;
		cut?.();
	}

	// The end: nothing covers it, the achievements included, until the points have counted up.
	let counting = $state(false);
	const finale = $derived((match.phase === 'over' && shown.phase !== 'over') || counting);
	$effect(() => onmoment?.(finale));
	let countFrame = 0;
	function countUp(total: number) {
		cancelAnimationFrame(countFrame);
		if (reducedMotion || !total) {
			points = total;
			return;
		}
		points = 0;
		counting = true;
		const from = performance.now();
		const step = (now: number) => {
			const t = Math.min(1, Math.max(0, now - from - 250) / 900);
			points = Math.round(total * cubicOut(t));
			if (t < 1) countFrame = requestAnimationFrame(step);
			else counting = false;
		};
		countFrame = requestAnimationFrame(step);
	}
	$effect(() => () => cancelAnimationFrame(countFrame));
	// Die.svelte's tumble: how long it takes, and when in it the die hits the table.
	const TUMBLE = 820;
	const LANDS = 640;

	function float(where: Float['where'], text: string, tone: Float['tone']) {
		const f = { id: ++floatSeq, where, text, tone };
		floats.push(f);
		setTimeout(() => (floats = floats.filter((o) => o.id !== f.id)), 1100);
	}

	function clearFx() {
		rolling = deadDie = clash = 0;
		bust = foeHurt = foeLunge = foeGone = meHurt = meLunge = meDown = slain = resolving = false;
		sinking = arriving = scene = false;
		way = null;
		note = '';
	}

	$effect(() => {
		const next = $state.snapshot(match) as MatchView;
		untrack(() => receive(next));
	});

	function receive(next: MatchView) {
		if (next.seq === target) {
			// The same moment again: the socket repeats what the action answered.
			if (!playing) shown = next;
			return;
		}
		const step = next.seq === target + 1 && !playing;
		target = next.seq;
		if (step) {
			play(next);
			return;
		}
		// Another run, or actions that happened while this screen was away: go straight there.
		runId++;
		playing = false;
		clearFx();
		cancelAnimationFrame(countFrame);
		counting = false;
		shown = next;
		points = next.score;
		born();
	}

	async function play(next: MatchView) {
		const run = ++runId;
		const from = shown.phase;
		playing = true;
		for (const e of next.events) {
			const last = shown.table[shown.table.length - 1];
			if (shown.phase === 'fight' && e.type !== 'roll' && e.type !== 'reroll' && e.type !== 'forgiven') resolving = true;
			switch (e.type) {
				case 'roll': {
					const i = shown.hand.findIndex((d) => d.id === e.die);
					if (i < 0) break;
					const [die] = shown.hand.splice(i, 1);
					die.value = e.value ?? 0;
					shown.table.push(die);
					rolling = die.id;
					sfx.roll();
					haptic('tap');
					// The die lands (Die.svelte's tumble), then a beat to read it.
					await pause(LANDS);
					haptic('thud');
					await pause(TUMBLE - LANDS + 90);
					rolling = 0;
					break;
				}
				case 'reroll':
					if (!last) break;
					deadDie = last.id;
					clash = last.value;
					shown.luck_ready = false;
					note = 'Luvas da sorte: esse dado rola de novo';
					sfx.charm();
					await pause(650);
					deadDie = clash = 0;
					last.value = e.value ?? 0;
					rolling = last.id;
					sfx.roll();
					await pause(TUMBLE + 90);
					rolling = 0;
					note = '';
					break;
				case 'forgiven':
					if (!last) break;
					deadDie = last.id;
					clash = last.value;
					shown.hood_ready = false;
					note = 'Capuz da sorte: esse não contou';
					sfx.charm();
					haptic('select');
					await pause(900);
					shown.table.pop();
					deadDie = clash = 0;
					note = '';
					break;
				case 'bust':
					if (last) {
						deadDie = last.id;
						clash = last.value;
					}
					bust = true;
					sfx.bust();
					haptic('warning');
					await pause(1100);
					bust = false;
					deadDie = clash = 0;
					shown.table = [];
					break;
				case 'shield':
					shown.block += e.amount ?? 0;
					float('me', `+${e.amount} de escudo`, 'info');
					sfx.shield();
					await pause(280);
					break;
				case 'heal':
					shown.hp = Math.min(shown.max_hp, shown.hp + (e.amount ?? 0));
					float('me', `+${e.amount} de vida`, 'good');
					sfx.heal();
					await pause(380);
					break;
				case 'hit':
					shown.table = [];
					meLunge = true;
					await pause(200);
					if (shown.enemy) shown.enemy.hp = Math.max(0, shown.enemy.hp - (e.amount ?? 0));
					float('foe', e.amount ? `−${e.amount}` : 'Não passou', e.amount ? 'bad' : 'info');
					foeHurt = true;
					if (e.amount) sfx.hit(e.amount);
					else sfx.clink();
					haptic('thud');
					await pause(520);
					foeHurt = meLunge = false;
					break;
				case 'kill':
					if (next.won) {
						// The dragon doesn't go like the others: it shakes the well, then comes down.
						slain = true;
						sfx.growl();
						haptic('warning');
						await hold(950);
						if (run !== runId) return;
						sfx.kill();
						haptic('thud');
						await hold(850);
						break;
					}
					foeGone = true;
					sfx.kill();
					haptic('success');
					await pause(800);
					break;
				case 'enemy_hit':
					foeLunge = true;
					sfx.whoosh();
					await pause(240);
					shown.table = [];
					shown.block = Math.max(0, shown.block - (e.value ?? 0));
					if (e.amount) {
						shown.hp = Math.max(0, shown.hp - e.amount);
						meHurt = true;
						float('me', `−${e.amount}`, 'bad');
						sfx.hurt();
						haptic('thud');
					} else {
						float('me', 'Seu escudo segurou', 'info');
						sfx.block();
						haptic('tap');
					}
					await pause(shown.hp ? 620 : 380);
					foeLunge = meHurt = false;
					break;
				case 'thorns':
					if (shown.enemy) shown.enemy.hp = Math.max(0, shown.enemy.hp - (e.amount ?? 0));
					float('foe', `−${e.amount}`, 'bad');
					sfx.hit(e.amount ?? 0);
					await pause(380);
					break;
				case 'enemy_heal':
					if (shown.enemy) shown.enemy.hp += e.amount ?? 0;
					float('foe', `+${e.amount} de vida`, 'good');
					sfx.mend();
					await pause(420);
					break;
				case 'rage':
					float('foe', 'Ficou mais bravo', 'bad');
					sfx.growl();
					await pause(560);
					break;
				case 'junk':
					note = 'Entulho na sua bolsa';
					sfx.junk();
					await pause(700);
					break;
				case 'stones':
					sfx.stones();
					await pause(320);
					break;
				case 'floor': {
					// Down to the next floor, always the last thing an action does. The new fight is
					// put on screen behind the scene.
					const boss = next.enemy?.guardian ? { id: next.enemy.id, name: next.enemy.name } : null;
					sfx.stairs();
					sinking = true;
					way = { floor: next.floor, layer: next.layer, boss };
					await hold(280);
					if (run !== runId) return;
					shown = next;
					sinking = false;
					window.scrollTo({ top: 0 });
					if (boss) {
						sfx.growl();
						haptic('thud');
					}
					await hold(boss ? 1300 : 480);
					if (run !== runId) return;
					break;
				}
				case 'dead':
					meDown = true;
					sfx.lose();
					haptic('warning');
					await hold(1000);
					break;
				case 'won':
					sfx.win();
					haptic('success');
					break;
			}
			if (run !== runId) return;
		}
		const turned = resolving;
		clearFx();
		shown = next;
		playing = false;
		if (turned) turnAt = performance.now();
		if (next.phase === 'over') countUp(next.score);
		// Another screen, or the same rewards with the armor changed.
		if (next.phase !== from || from === 'reward') born();
		if (next.phase === 'fight' && from !== 'fight') {
			arriving = true;
			setTimeout(() => (arriving = false), 450);
		}
	}

	function stop() {
		// With nothing on the table this ends the turn at once: not on a tap left over from the last one.
		if (!shown.table.length && performance.now() - turnAt < NEWBORN) return;
		act({ type: 'stop' });
	}

	async function act(action: Record<string, unknown>) {
		if (locked) return;
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			haptic('warning');
		} finally {
			busy = false;
		}
	}

	function choose(o: Option, i: number) {
		if (o.type === 'toss' || (o.type === 'gear' && o.replaces)) {
			// One more question first: which die goes, or whether the new piece goes on now.
			pending = i;
			tossing = '';
			sheet = o.type === 'toss' ? 'toss' : 'swap';
			return;
		}
		if (o.type === 'gear') sfx.equip();
		else sfx.pick();
		act({ type: 'pick', choice: i });
	}

	function toss() {
		const d = shown.bag.find((o) => o.def === tossing);
		if (!d) return;
		sheet = '';
		act({ type: 'pick', choice: pending, die: d.id });
	}

	function takeGear(stash: boolean) {
		sheet = '';
		if (stash) sfx.pick();
		else sfx.equip();
		act({ type: 'pick', choice: pending, stash });
	}

	const wornCount = $derived(shown.worn.filter((w) => w.gear).length);

	// Dice of the same kind together, with how many of each.
	function grouped(list: Die[]) {
		const groups: { die: Die; count: number }[] = [];
		for (const d of list) {
			const g = groups.find((o) => o.die.def === d.def);
			if (g) g.count++;
			else groups.push({ die: d, count: 1 });
		}
		return groups;
	}

	// Ends the run early: the room goes back to the lobby and the run doesn't count.
	async function quit() {
		sheet = '';
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	// Another run right away: back to the lobby and straight into a new match.
	async function again() {
		if (busy) return;
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
			onroom(await api.post<Room>(`/rooms/${room.code}/start`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		sfx.tap();
	}

	// ---- Music ----
	// The tune follows the run: a calm one while choosing, a fight tune that gets lower with
	// each layer of the well, one for the guardians and one for the dragon. It needs a tap
	// before the browser lets it start, so every pointer down wakes the sound up.
	const music = new Music();
	let tunes = $state(musicWanted());
	const SHIFT = [0, -2, -3];
	const tune = $derived.by(() => {
		if (!feel.sound || !tunes || shown.phase === 'over') return { id: '', shift: 0 };
		if (shown.phase !== 'fight') return { id: 'camp', shift: 0 };
		if (shown.floor >= shown.floors) return { id: 'dragon', shift: 0 };
		if (shown.floor % 3 === 0) return { id: 'guardian', shift: 0 };
		return { id: 'battle', shift: SHIFT[Math.floor((shown.floor - 1) / 3)] ?? 0 };
	});
	$effect(() => music.play(tune.id, tune.shift));
	$effect(() => () => music.destroy());
	function wake() {
		if (unlock()) music.sync();
		// The context may still be starting up on this very tap.
		else setTimeout(() => music.sync(), 250);
	}
	function toggleMusic() {
		tunes = !tunes;
		saveMusicWanted(tunes);
		sfx.tap();
	}
	$effect(() => {
		const onhide = () => hush(document.hidden);
		document.addEventListener('visibilitychange', onhide);
		return () => document.removeEventListener('visibilitychange', onhide);
	});

	// Smaller dice on a short phone: five of them and a stone still share one row.
	let tall = $state(800);
	const short = $derived(tall <= 640);
	const dieSize = $derived(short ? 44 : 54);
	const endSize = $derived(short ? 80 : 116);
	// The horned helm may hit with nothing on the table: that is stopping, not giving the turn away.
	const pays = $derived(shown.table.length > 0 || shown.tally.damage > 0);

	const bagGroups = $derived(grouped(shown.bag));
	const wears = (id: string) => shown.worn.some((w) => w.gear?.id === id);

	const rollLabel = (d: Die) =>
		`${d.name}, ${kindName[d.kind].toLowerCase()}, faces ${d.faces.map((f) => (f === 0 ? 'lisa' : f)).join(', ')}. ` +
		(d.kind === 'entulho' ? 'Não rola.' : d.risk === 0 ? 'Nenhuma face estoura.' : `${d.risk} de 6 faces estouram.`);
</script>

<!-- A die's six faces, small. The ones that would bust now are struck in red. -->
{#snippet faces(d: Die, mark: boolean)}
	<span class="faces" aria-hidden="true">
		{#each d.faces as f, i (i)}<i class:bad={mark && taken.has(f)} class:blank={f === 0}>{f === 0 ? '·' : f}</i>{/each}
	</span>
{/snippet}

{#snippet life(hp: number, max: number, label: string)}
	<div class="life" role="img" aria-label="{label}: {hp} de {max}">
		<i style="width: {Math.max(0, Math.min(100, (hp / max) * 100))}%"></i>
		<span>{hp}<small>/{max}</small></span>
	</div>
{/snippet}

<!-- The hero in what they wear now. -->
{#snippet heroFig(size: number)}
	<Hero hero={shown.hero} pieces={wornCount} {size} label={shown.hero_name} />
{/snippet}

{#snippet gearRow(g: Gear)}
	<span class="amulet small" class:rare={g.rare} aria-hidden="true"><GearIcon id={g.id} size={34} /></span>
	<span class="txt"><b>{g.name}</b><em>{g.slot_name}{g.rare ? ' · achado raro' : ''}</em><small>{g.text}</small></span>
{/snippet}

{#snippet offerCard(o: Option, i: number)}
	<button class="offer" class:rare={o.gear?.rare} class:wait={busy} disabled={locked} onclick={() => choose(o, i)} in:fly={{ y: 18, duration: ms(260), delay: ms(80 * i), easing: cubicOut }}>
		{#if o.type === 'die' && o.die}
			<DieTile kind={o.die.kind} def={o.die.def} size={52} />
			<span class="offer-text">
				<b>{o.die.name}</b>
				<em>Dado de {kindName[o.die.kind].toLowerCase()}</em>
				<small>{o.die.text}</small>
				{@render faces(o.die, false)}
			</span>
		{:else if o.type === 'gear' && o.gear}
			<span class="amulet item" class:rare={o.gear.rare} aria-hidden="true"><GearIcon id={o.gear.id} size={44} /></span>
			<span class="offer-text">
				<b>{o.gear.name}</b>
				<em>{o.gear.slot_name}{o.gear.rare ? ' · achado raro' : ''}</em>
				<small>{o.gear.text}</small>
				{#if o.replaces}<small class="swap">Você já veste {o.replaces.name} aí.</small>{/if}
			</span>
		{:else if o.type === 'heal'}
			<span class="amulet heal" aria-hidden="true"><KindIcon kind="cura" size={26} /></span>
			<span class="offer-text">
				<b>Curar {o.amount} de vida</b>
				<em>Descanso</em>
				<small>Você está com {shown.hp} de {shown.max_hp}.</small>
			</span>
		{:else}
			<span class="amulet toss" aria-hidden="true"><Icon name="trash" size={24} /></span>
			<span class="offer-text">
				<b>Jogar fora um dado</b>
				<em>Bolsa mais leve</em>
				<small>Tire um dado fraco da bolsa: os bons passam a sair mais vezes.</small>
			</span>
		{/if}
	</button>
{/snippet}

<!-- A piece of armor that forgives a repeat: whether it still has it to give. -->
{#snippet charm(id: string, ready: boolean, short: string, label: string)}
	<span class="perk" class:spent={!ready} role="img" aria-label={label}><GearIcon {id} size={16} />{short}</span>
{/snippet}

<svelte:window onpointerdown={wake} onclickcapture={guard} bind:innerHeight={tall} />

<div class="po" class:shake={bust} class:sinking class:arriving>
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={30} />
		<span class="bar-actions">
			<button class="pill" onclick={() => (sheet = 'help')} aria-label="Como jogar"><Icon name="book" size={18} /></button>
			<button class="pill" class:muted={!tunes} onclick={toggleMusic} aria-label={tunes ? 'Desligar a música' : 'Ligar a música'} aria-pressed={tunes}>
				<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
					<path d="M9 18V5l11-2v13" /><circle cx="6" cy="18" r="3" /><circle cx="17" cy="16" r="3" />
					{#if !tunes}<path d="M3 3l18 18" />{/if}
				</svg>
			</button>
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
		</span>
	</header>

	<div class="depth" role="img" aria-label="Andar {Math.max(shown.floor, 1)} de {shown.floors}, {shown.layer}{shown.hard ? ', modo difícil' : ''}">
		<span class="rope" aria-hidden="true">
			{#each floors as f (f)}
				<i class:done={f <= shown.stats.cleared} class:now={f === shown.floor && shown.phase !== 'over'} class:boss={f % 3 === 0}></i>
			{/each}
		</span>
		<span class="where" aria-hidden="true">
			{shown.floor > 0 ? `Andar ${shown.floor} · ${shown.layer}` : shown.layer}{#if shown.hard}<b>{' · Difícil'}</b>{/if}
		</span>
	</div>

	{#if shown.phase === 'hero'}
		<section class="pick" in:fade={{ duration: ms(200) }}>
			<h2>Quem desce o poço?</h2>
			<p class="lead">Cada um leva seus dados e já veste uma peça.</p>
			<div class="offers">
				{#each shown.heroes as h, i (h.id)}
					<button class="offer hero-card" class:wait={busy} disabled={locked} onclick={() => act({ type: 'pick', choice: i })} in:fly={{ y: 18, duration: ms(260), delay: ms(80 * i), easing: cubicOut }}>
						<span class="hero-fig">
							<Hero hero={h.id} size={104} label={h.name} />
						</span>
						<span class="offer-text">
							<b>{h.name}</b>
							<em>{h.hp} de vida · veste {h.gear.name}</em>
							<small>{h.text}</small>
							<span class="kit">
								{#each grouped(h.dice) as g (g.die.def)}
									<span><DieTile kind={g.die.kind} def={g.die.def} size={24} />{g.count} {g.die.name}{g.count > 1 ? 's' : ''}</span>
								{/each}
							</span>
						</span>
					</button>
				{/each}
			</div>
			<p class="tip">Lá embaixo: role um dado por vez e pare quando quiser. Valor repetido na mesa estoura o turno.</p>
		</section>
	{:else if shown.phase === 'fight' && foe}
		<section class="stage" class:quake={slain} class:dusk={meDown} aria-label="Combate">
			<div class="side me" class:hurt={meHurt} class:lunge={meLunge} class:down={meDown}>
				<div class="plate">
					<p class="who">
						<b>{shown.hero_name}</b>
						<span class="shield" class:on={shown.block > 0} role="img" aria-label="Seu escudo: {shown.block}"><KindIcon kind="escudo" size={14} />{shown.block}</span>
					</p>
					{@render life(shown.hp, shown.max_hp, 'Sua vida')}
				</div>
				<button class="figure" onclick={() => (sheet = 'gear')} aria-label="Ver a sua armadura">{@render heroFig(0)}</button>
				{#each floats.filter((f) => f.where === 'me') as f (f.id)}<span class="float {f.tone}" aria-hidden="true">{f.text}</span>{/each}
			</div>
			<div class="side foe" class:boss={foe.guardian} class:hurt={foeHurt} class:lunge={foeLunge} class:gone={foeGone} class:slain>
				<div class="plate">
					<p class="who">
						<b>{foe.name}</b>
						{#if foe.shell}<span class="shield shell" role="img" aria-label="Casco {foe.shell}: tira {foe.shell} de cada golpe seu">−{foe.shell}</span>{/if}
					</p>
					{@render life(foe.hp, foe.max_hp, `Vida de ${foe.name}`)}
				</div>
				<button class="figure" onclick={() => (sheet = 'foe')} aria-label="Ver {foe.name}">
					{#key foe.id}
						<span in:scale={{ start: 0.6, duration: ms(320), easing: backOut }}><Creature id={foe.id} label={foe.name} /></span>
					{/key}
				</button>
				{#each floats.filter((f) => f.where === 'foe') as f (f.id)}<span class="float {f.tone}" aria-hidden="true">{f.text}</span>{/each}
			</div>
		</section>

		<p class="intent">
			<span>{foe.guardian ? 'O guardião vai' : 'Vai'}</span>
			{#if foe.intent.atk}<b class="atk">bater {foe.intent.atk}</b>{/if}
			{#if foe.intent.stones}<b>pôr {foe.intent.stones} {foe.intent.stones > 1 ? 'pedras' : 'pedra'}{short ? '' : ' na mesa'}</b>{/if}
			{#if foe.intent.junk}<b>jogar entulho{short ? '' : ' na sua bolsa'}</b>{/if}
			{#if foe.intent.heal}<b>recuperar {foe.intent.heal}</b>{/if}
			{#if foe.intent.rage}<b>ficar {short ? '' : 'mais '}bravo (+{foe.intent.rage})</b>{/if}
		</p>

		<section class="table" class:bust aria-label="Mesa">
			<div class="slots">
				{#each shown.stones as v (`s${v}`)}
					<span class="stone" class:hit={clash === v} role="img" aria-label="Pedra no {v}: esse valor já conta como repetido" in:scale={{ duration: ms(240), easing: backOut }}>{v}</span>
				{/each}
				{#each shown.table as d (d.id)}
					<span class="slot" animate:flip={{ duration: ms(200) }} out:fly={{ y: -50, duration: ms(260) }} role="img" aria-label="{d.name}: {rolling === d.id ? 'rolando' : d.value === 0 ? 'face lisa' : d.value}">
						<DieTile kind={d.kind} value={d.value} faces={d.faces} size={dieSize} tumbling={rolling === d.id} dead={deadDie === d.id || (clash > 0 && d.value === clash)} />
					</span>
				{/each}
				{#if !shown.table.length && !shown.stones.length && !playing}
					<p class="hint">Toque num dado para rolar. Se sair um valor que já está na mesa, o turno estoura.</p>
				{/if}
			</div>
			<!-- Under the dice, never over them: what stopping is worth, or what just happened. -->
			<div class="foot">
				<div class="sums" class:off={resolving || !!note}>
					<p class="tally" aria-live="polite">
						<span>Se parar agora</span>
						<b class="atk" aria-label="{shown.tally.damage} de dano"><KindIcon kind="ataque" size={15} />{shown.tally.damage}</b>
						<b class="def" aria-label="{shown.tally.shield} de escudo"><KindIcon kind="escudo" size={15} />{shown.tally.shield}</b>
						{#if shown.tally.heal}<b class="heal" aria-label="{shown.tally.heal} de cura"><KindIcon kind="cura" size={15} />{shown.tally.heal}</b>{/if}
						{#if shown.tally.kills}
							<em class="kills">e vence</em>
						{:else if shown.tally.falls}
							<em class="falls">você cai</em>
						{:else}
							<em>perde {shown.tally.lost}{shown.tally.heal ? '' : ' de vida'}</em>
						{/if}
					</p>
					<p class="perks">
						{#if wears('capuz-da-sorte')}
							{@render charm('capuz-da-sorte', shown.hood_ready, shown.hood_ready ? 'Capuz pronto' : 'Capuz gasto', shown.hood_ready ? 'Capuz da sorte: ainda perdoa um estouro neste combate' : 'Capuz da sorte: já perdoou um estouro neste combate')}
						{/if}
						{#if wears('luvas-da-sorte')}
							{@render charm('luvas-da-sorte', shown.luck_ready, shown.luck_ready ? 'Luvas prontas' : 'Luvas gastas', shown.luck_ready ? 'Luvas da sorte: ainda rolam de novo um dado neste turno' : 'Luvas da sorte: já rolaram um dado de novo neste turno')}
						{/if}
						{#each shown.tally.bonuses as b (b.gear)}
							<span class="perk plus" role="img" aria-label="{b.name}: {b.amount ? `mais ${b.amount}` : 'dano em dobro'}" in:scale={{ start: 0.7, duration: ms(200), easing: backOut }}>
								<GearIcon id={b.gear} size={16} />{b.short} {b.amount ? `+${b.amount}` : '×2'}
							</span>
						{/each}
					</p>
				</div>
				{#if bust}
					<p class="boom" role="status" in:scale={{ start: 1.6, duration: ms(260), easing: backOut }}>Estourou!</p>
				{:else if note}
					<p class="note" role="status" in:fly={{ y: 8, duration: ms(180) }}><span>{note}</span></p>
				{/if}
			</div>
		</section>

		<section class="hand" aria-label="Sua mão">
			{#each shown.hand as d (d.id)}
				<button
					class="hd"
					class:off={d.kind === 'entulho' || d.risk === 6}
					class:sure={d.risk === 6}
					disabled={locked || d.kind === 'entulho' || d.risk === 6}
					onclick={() => act({ type: 'roll', die: d.id })}
					aria-label={rollLabel(d)}
					animate:flip={{ duration: ms(200) }}
					in:fly={{ y: 30, duration: ms(240), easing: cubicOut }}
				>
					<DieTile kind={d.kind} def={d.def} size={48} />
					<span class="hd-name">{handName(d)}</span>
					{#if d.kind !== 'entulho'}{@render faces(d, true)}{/if}
				</button>
			{/each}
			{#if !shown.hand.length}<p class="hint">Sua mão acabou. Pare para ficar com o que está na mesa.</p>{/if}
		</section>

		<div class="actions">
			<button class="bag" onclick={() => (sheet = 'bag')}><b>Bolsa</b><small>{shown.left} para sair</small></button>
			<button class="bag" onclick={() => (sheet = 'gear')}><b>Armadura</b><small>{wornCount} de {shown.worn.length}</small></button>
			<button class="stop" class:pass={!pays} class:wait={resolving} disabled={locked} onclick={stop}>
				{pays ? 'Parar' : 'Passar'}
			</button>
		</div>
	{:else if shown.phase === 'reward'}
		<section class="pick" in:fade={{ duration: ms(200) }}>
			<h2>{foe ? `${foe.name} caiu!` : 'Andar vencido'}</h2>
			<p class="lead">{foe?.guardian ? 'Guardiões dão armaduras raras. Escolha uma.' : 'Escolha um prêmio antes de descer mais.'}</p>
			<div class="offers">
				{#each shown.offer as o, i (i)}{@render offerCard(o, i)}{/each}
			</div>
			<button class="link" disabled={locked} onclick={() => act({ type: 'skip' })}>Descer sem pegar nada</button>
		</section>
		<section class="camp" aria-label="Você">
			<button class="figure" onclick={() => (sheet = 'gear')} aria-label="Ver a sua armadura">{@render heroFig(78)}</button>
			<div class="plate">
				<p class="who"><b>{shown.hero_name}</b></p>
				{@render life(shown.hp, shown.max_hp, 'Sua vida')}
			</div>
		</section>
		<div class="actions">
			<button class="bag wide" onclick={() => (sheet = 'bag')}><b>Bolsa</b><small>{shown.bag.length} dados</small></button>
			<button class="bag wide" class:hot={shown.pack.length > 0} onclick={() => (sheet = 'gear')}>
				<b>Armadura</b><small>{shown.pack.length ? `${shown.pack.length} na mochila` : `${wornCount} de ${shown.worn.length}`}</small>
			</button>
		</div>
	{:else if shown.phase === 'over'}
		<section class="over" class:won={shown.won} in:fade={{ duration: ms(300) }}>
			<div class="duel" aria-hidden="true">
				<span class:fallen={!shown.won}>{@render heroFig(endSize)}</span>
				{#if foe}<span class:fallen={shown.won}><Creature id={foe.id} size={endSize} /></span>{/if}
			</div>
			<h2>{shown.won ? 'Você chegou ao fundo do poço!' : `Você caiu no andar ${shown.floor}`}</h2>
			<p class="lead">
				{#if shown.won}
					O Dragão foi vencido, com {shown.hp} de vida sobrando.
				{:else if foe}
					{foe.name} levou a melhor. O poço continua lá.
				{/if}
			</p>
			<p class="score" aria-label="{shown.score} pontos"><b style="min-width: {String(shown.score).length * 0.56}em">{points}</b> pontos{#if shown.hard}<small>&nbsp;· modo difícil</small>{/if}</p>
			<dl class="stats">
				<div><dt>Inimigos vencidos</dt><dd>{shown.stats.cleared} de {shown.floors}</dd></div>
				<div><dt>Turnos</dt><dd>{shown.stats.turns}</dd></div>
				<div><dt>Estouros</dt><dd>{shown.stats.busts}</dd></div>
				<div><dt>Maior golpe</dt><dd>{shown.stats.best_hit}</dd></div>
			</dl>
			{#if wornCount}
				<p class="kept">{shown.hero_name} vestia: {shown.worn.filter((w) => w.gear).map((w) => w.gear?.name).join(', ')}</p>
			{/if}
			<button class="stop block" disabled={busy} onclick={again}>Descer de novo</button>
			<button class="ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
		</section>
	{/if}

	{#if way}
		<button class="way" class:boss={way.boss} onclick={skip} aria-label="Andar {way.floor}, {way.boss ? `guardião: ${way.boss.name}` : way.layer}. Toque para pular" in:fade={{ duration: ms(240) }} out:fade={{ duration: ms(260) }}>
			<span class="wall" aria-hidden="true"></span>
			{#if way.boss}<span class="way-fig" aria-hidden="true"><Creature id={way.boss.id} size={170} /></span>{/if}
			<span class="way-floor">Andar {way.floor}{way.boss ? ' · Guardião' : ''}</span>
			<b>{way.boss ? way.boss.name : way.layer}</b>
		</button>
	{:else if scene}
		<button class="tap" onclick={skip} aria-label="Pular"></button>
	{/if}

	{#if error}<p class="error" role="alert" in:fly={{ y: 8, duration: ms(200) }}>{error}</p>{/if}

	{#if shown.phase !== 'over'}
		<button class="link quit" onclick={() => (sheet = 'quit')}>Desistir da descida</button>
	{/if}

	{#if sheet}
		<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (sheet = '')} transition:fade={{ duration: ms(150) }}>
			<div class="sheet-card" role="dialog" aria-modal="true" aria-labelledby="po-sheet-title" use:dialog={() => (sheet = '')} in:fly={{ y: 40, duration: ms(220), easing: cubicOut }}>
				{#if sheet === 'quit'}
					<h2 id="po-sheet-title">Desistir da descida?</h2>
					<p class="small">Você volta para o lobby e essa descida não conta.</p>
					<button class="danger block" onclick={quit}>Desistir</button>
					<button class="ghost block" onclick={() => (sheet = '')}>Continuar descendo</button>
				{:else if sheet === 'help'}
					<h2 id="po-sheet-title">Como jogar</h2>
					<ol class="rules">
						<li>Toque num dado da mão para <b>rolar</b>. Ele vai para a mesa com o valor que saiu.</li>
						<li><b>Pare</b> quando quiser: ataque vira dano no inimigo, escudo segura o golpe que ele avisou.</li>
						<li>Saiu um valor que <b>já está na mesa</b>? O turno <b>estoura</b>: você perde a mesa e o inimigo ainda age.</li>
						<li>As faces de cada dado aparecem embaixo dele. As riscadas em vermelho estourariam agora.</li>
						<li>O escudo só segura <b>este</b> golpe: o que sobra some no fim do turno. A mão também muda: a cada turno você recebe outra.</li>
						<li>Cada inimigo repete sempre a mesma sequência de jogadas: dá para se preparar para a próxima.</li>
						<li>Face lisa (·) não vale nada, mas também nunca repete. Pedras são valores que o inimigo travou.</li>
						<li>Depois de cada inimigo você escolhe um prêmio. <b>Armadura</b> se veste: uma peça por lugar, e dá para trocar entre um combate e outro.</li>
						<li>São 9 andares; os guardiões ficam no 3, no 6 e no 9.</li>
					</ol>
					<button class="ghost block" onclick={() => (sheet = '')}>Entendi</button>
				{:else if sheet === 'foe' && foe}
					<h2 id="po-sheet-title">{foe.name}</h2>
					<div class="doll"><Creature id={foe.id} size={short ? 100 : 150} label={foe.name} /></div>
					<p class="small">{foe.text}</p>
					{#if foe.shell}<p class="small">Casco {foe.shell}: cada golpe seu tira {foe.shell} a menos.</p>{/if}
					{#if foe.rage}<p class="small">Está batendo {foe.rage} a mais do que no começo.</p>{/if}
					<button class="ghost block" onclick={() => (sheet = '')}>Fechar</button>
				{:else if sheet === 'swap' && shown.offer[pending]?.gear}
					{@const o = shown.offer[pending]}
					<h2 id="po-sheet-title">Vestir agora?</h2>
					<ul class="list">
						<li>{@render gearRow(o.gear!)}</li>
					</ul>
					{#if o.replaces}
						<h3>Você veste</h3>
						<ul class="list">
							<li>{@render gearRow(o.replaces)}</li>
						</ul>
					{/if}
					<p class="small">A peça que não ficar no corpo vai para a mochila. Dá para trocar de novo depois do próximo combate.</p>
					<div class="sheet-foot">
						<button class="stop block" onclick={() => takeGear(false)}>Vestir a nova</button>
						<button class="ghost block" onclick={() => takeGear(true)}>Guardar na mochila</button>
						<button class="link" onclick={() => (sheet = '')}>Voltar</button>
					</div>
				{:else if sheet === 'gear'}
					<h2 id="po-sheet-title">Sua armadura</h2>
					<div class="doll">{@render heroFig(short ? 84 : 160)}</div>
					<!-- What can be changed comes first: under four pieces nobody would find it. -->
					{#if shown.pack.length}
						<h3>Na mochila</h3>
						<ul class="list">
							{#each shown.pack as g (g.id)}
								<li>
									{@render gearRow(g)}
									<button class="wear" disabled={!shown.can_wear || locked} onclick={() => (sfx.equip(), act({ type: 'wear', item: g.id }))}>Vestir</button>
								</li>
							{/each}
						</ul>
						{#if !shown.can_wear}<p class="small">Você troca de armadura entre um combate e outro.</p>{/if}
						<h3>No corpo</h3>
					{/if}
					<ul class="list">
						{#each shown.worn as w (w.slot)}
							<li class:empty={!w.gear}>
								{#if w.gear}
									{@render gearRow(w.gear)}
								{:else}
									<span class="amulet small" aria-hidden="true"><SlotIcon slot={w.slot} size={18} /></span>
									<span class="txt"><b>{w.name}</b><small>Nada aí ainda.</small></span>
								{/if}
							</li>
						{/each}
					</ul>
					<button class="ghost block" onclick={() => (sheet = '')}>Fechar</button>
				{:else}
					<h2 id="po-sheet-title">{sheet === 'toss' ? 'Qual dado sai da bolsa?' : 'Sua bolsa'}</h2>
					{#if sheet === 'bag'}
						<p class="small">
							{shown.bag.length} dados.
							{#if shown.phase === 'fight'}{shown.left} ainda para sair nesta volta; os outros voltam quando a bolsa esvaziar.{/if}
						</p>
						<ul class="list">
							{#each bagGroups as g (g.die.def)}
								<li>
									<DieTile kind={g.die.kind} def={g.die.def} size={40} />
									<span class="txt">
										<b>{g.die.name}{#if g.count > 1}<i>&nbsp;×{g.count}</i>{/if}</b>
										<small>{kindName[g.die.kind]}. {g.die.text}</small>
										{#if g.die.kind !== 'entulho'}{@render faces(g.die, false)}{/if}
									</span>
								</li>
							{/each}
						</ul>
						<button class="ghost block" onclick={() => (sheet = '')}>Fechar</button>
					{:else}
						<p class="small">Escolha um: ele some da bolsa para o resto da descida.</p>
						<ul class="list">
							{#each bagGroups as g (g.die.def)}
								<li>
									<button class="toss-row" class:on={tossing === g.die.def} aria-pressed={tossing === g.die.def} onclick={() => ((tossing = g.die.def), sfx.tap())}>
										<DieTile kind={g.die.kind} def={g.die.def} size={40} />
										<span class="txt"><b>{g.die.name}{#if g.count > 1}<i>&nbsp;×{g.count}</i>{/if}</b><small>{kindName[g.die.kind]}</small>{@render faces(g.die, false)}</span>
									</button>
								</li>
							{/each}
						</ul>
						<div class="sheet-foot">
							<button class="stop block" disabled={!tossing} onclick={toss}>Jogar fora</button>
							<button class="ghost block" onclick={() => (sheet = '')}>Voltar</button>
						</div>
					{/if}
				{/if}
			</div>
		</div>
	{/if}
</div>

<style>
	.po {
		--bg: #14100d;
		--stone: #241c16;
		--stone-2: #33281f;
		--edge: #5c4a39;
		--ink: #f3e7d0;
		--dim: #b9a88c;
		--gold: #e8b84a;
		--atk: #ff8a6b;
		--def: #7dbdff;
		--good: #86dd8f;
		--bad: #ff6b6b;
		--title: 'Pirata One', var(--display);
		position: relative;
		overflow-x: clip;
		min-height: 100dvh;
		max-width: 520px;
		margin: 0 auto;
		padding: calc(8px + var(--safe-top)) 14px calc(14px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 9px;
		color: var(--ink);
		background:
			radial-gradient(80% 30% at 50% 0%, rgba(232, 140, 50, 0.28) 0%, transparent 70%),
			linear-gradient(180deg, #2a2018, var(--bg) 55%);
	}
	:global(body:has(.po)) {
		background: #14100d;
	}
	.po :global(button) {
		font: inherit;
		color: inherit;
	}
	h2,
	h3,
	p,
	ul,
	ol,
	dl,
	dd {
		margin: 0;
	}
	ul,
	ol {
		padding: 0;
		list-style: none;
	}

	/* ---- Top ---- */
	.bar {
		height: 46px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.bar a,
	.pill {
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		color: inherit;
	}
	.bar-actions {
		display: flex;
		gap: 4px;
	}
	.pill {
		border-radius: 999px;
		border: 1px solid var(--edge);
		background: transparent;
	}
	.pill:active {
		background: var(--stone-2);
	}
	.pill.muted {
		color: var(--dim);
	}
	.depth {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}
	.rope {
		display: flex;
		align-items: center;
		gap: 5px;
	}
	.rope i {
		width: 11px;
		height: 11px;
		border-radius: 50%;
		border: 2px solid var(--edge);
		background: transparent;
	}
	.rope i.boss {
		border-radius: 3px;
		transform: rotate(45deg);
	}
	.rope i.done {
		background: var(--good);
		border-color: var(--good);
	}
	.rope i.now {
		border-color: var(--gold);
		background: color-mix(in srgb, var(--gold) 35%, transparent);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--gold) 25%, transparent);
	}
	.where {
		font-size: 13px;
		color: var(--dim);
		white-space: nowrap;
	}
	.where b {
		color: var(--bad);
		font-weight: 600;
	}

	/* ---- The stage: the hero on the left, the enemy on the right ---- */
	.stage {
		position: relative;
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		padding: 10px 12px 0;
		border-radius: 16px;
		border: 1px solid var(--edge);
		overflow: hidden;
		/* A wall of stone blocks, a torch's glow in the middle, and the floor. */
		background:
			radial-gradient(60% 70% at 50% 30%, rgba(255, 170, 70, 0.22), transparent 70%),
			linear-gradient(180deg, transparent 0 calc(100% - 26px), #1a140f calc(100% - 26px)),
			repeating-linear-gradient(0deg, transparent 0 21px, rgba(0, 0, 0, 0.32) 21px 23px),
			repeating-linear-gradient(90deg, transparent 0 44px, rgba(0, 0, 0, 0.22) 44px 46px),
			linear-gradient(180deg, #4a3b2d, #33281f);
	}
	.side {
		position: relative;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.plate {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 6px 8px 7px;
		border-radius: 10px;
		background: rgba(16, 12, 9, 0.82);
		border: 1px solid var(--edge);
	}
	.foe.boss .plate {
		border-color: var(--gold);
	}
	.who {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 6px;
		min-height: 22px;
	}
	.who b {
		min-width: 0;
		font-family: var(--title);
		font-weight: 400;
		font-size: 19px;
		line-height: 1;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.figure {
		align-self: center;
		/* Taller on a tall phone, where the table has room to spare. */
		height: clamp(84px, 20dvh, 180px);
		display: grid;
		/* A row as tall as the figure, so what is inside can size itself by it. */
		grid-template-rows: 100%;
		place-items: end center;
		padding: 0;
		border: 0;
		background: none;
		transition: transform 0.18s cubic-bezier(0.3, 1.4, 0.5, 1), opacity 0.5s;
	}
	/* What is inside is a sprite, sized as a share of the figure's height (art/Sprite.svelte). */
	.figure > span {
		display: grid;
		grid-template-rows: 100%;
		height: 100%;
		align-items: end;
	}
	.me.lunge .figure {
		transform: translateX(46px) rotate(4deg);
	}
	.foe.lunge .figure {
		transform: translateX(-46px) rotate(-4deg);
	}
	.side.hurt .figure {
		animation: hurt 0.45s;
	}
	.foe.gone .figure {
		opacity: 0;
		transform: translateY(18px) rotate(12deg) scale(0.9);
	}
	/* The hero falls on their back: down by half their height, up by half their width. */
	.me.down .figure {
		transform: translateY(50%) rotate(-84deg) translateX(50%);
		filter: grayscale(0.8) brightness(0.75);
		transition: transform 0.6s cubic-bezier(0.55, 0, 0.8, 0.5), filter 0.8s;
	}
	/* The dragon shakes, burning brighter, then comes down (1.8 s: see play). */
	.foe.slain .figure {
		transform-origin: 50% 100%;
		animation: slain 1.8s both;
	}
	.foe.slain .life,
	.foe.slain .who {
		opacity: 0.4;
		transition: opacity 0.6s;
	}
	/* The torch's light over the whole stage: it flares for the dragon, goes low for the hero. */
	.stage::after {
		content: '';
		position: absolute;
		inset: 0;
		pointer-events: none;
		opacity: 0;
	}
	.stage.quake {
		animation: quake 0.95s linear;
	}
	.stage.quake::after {
		background: radial-gradient(70% 90% at 72% 65%, rgba(255, 190, 80, 0.75), transparent 75%);
		animation: flare 1.8s both;
	}
	.stage.dusk::after {
		background: #0a0504;
		opacity: 0.5;
		transition: opacity 0.9s;
	}
	.shield {
		flex: none;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 3px;
		padding: 1px 7px;
		border-radius: 999px;
		border: 1px solid var(--edge);
		font-size: 13px;
		font-weight: 800;
		color: var(--dim);
	}
	.shield.on {
		border-color: var(--def);
		color: var(--def);
		background: color-mix(in srgb, var(--def) 14%, transparent);
	}
	.shield.shell {
		color: var(--ink);
		background: #4a4038;
	}
	.intent {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: 4px 6px;
		min-height: 26px;
		font-size: 13px;
	}
	.intent span {
		color: var(--dim);
	}
	.intent b {
		padding: 2px 9px;
		border-radius: 999px;
		background: var(--stone);
		border: 1px solid var(--edge);
		font-weight: 700;
	}
	.intent b.atk {
		border-color: var(--bad);
		color: #ffd2cc;
	}

	.life {
		position: relative;
		height: 18px;
		border-radius: 999px;
		background: #0e0a08;
		border: 1px solid var(--edge);
		overflow: hidden;
	}
	.life i {
		position: absolute;
		inset: 0 auto 0 0;
		border-radius: 999px;
		background: linear-gradient(180deg, #ff8f7a, #d9493f);
		transition: width 0.4s cubic-bezier(0.2, 0.8, 0.3, 1);
	}
	.me .life i,
	.camp .life i {
		background: linear-gradient(180deg, #9ce8a3, #3fa85b);
	}
	.life span {
		position: relative;
		display: block;
		text-align: center;
		font-size: 12.5px;
		font-weight: 800;
		line-height: 16px;
		text-shadow: 0 1px 2px rgba(0, 0, 0, 0.8);
	}
	.life small {
		font-weight: 600;
		opacity: 0.8;
	}

	/* ---- The table ---- */
	.table {
		position: relative;
		flex: 1;
		min-height: 118px;
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 8px;
		padding: 12px 10px 8px;
		border-radius: 18px;
		background:
			radial-gradient(120% 90% at 50% 0%, rgba(255, 220, 160, 0.06), transparent 60%),
			#1c150f;
		border: 2px dashed var(--edge);
		transition: border-color 0.2s, background 0.2s;
	}
	.table.bust {
		border-color: var(--bad);
		background: #2e1512;
	}
	.slots {
		flex: 1;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 8px;
		min-height: 58px;
	}
	.slot {
		display: grid;
	}
	.stone {
		width: 46px;
		height: 46px;
		display: grid;
		place-items: center;
		border-radius: 46% 54% 50% 50% / 56% 50% 50% 44%;
		background: linear-gradient(160deg, #8a8478, #4f4a42);
		box-shadow: inset 0 -4px 0 rgba(0, 0, 0, 0.3);
		color: #14110e;
		font-family: 'Lilita One', var(--display);
		font-size: 24px;
	}
	.stone.hit {
		background: linear-gradient(160deg, #ff5d5d, #a82525);
		color: #fff;
	}
	.hint {
		max-width: 30ch;
		text-align: center;
		font-size: 14px;
		line-height: 1.35;
		color: var(--dim);
	}
	/* Under the dice: the numbers, or a word about what just happened in their place. */
	.foot {
		position: relative;
		min-height: 44px;
		display: grid;
	}
	.sums {
		display: flex;
		flex-direction: column;
		gap: 4px;
		transition: opacity 0.15s;
	}
	.sums.off {
		opacity: 0;
	}
	.boom,
	.note {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		pointer-events: none;
	}
	.boom {
		font-family: var(--title);
		font-size: 44px;
		line-height: 1;
		color: #fff;
		text-shadow:
			0 3px 0 #a82525,
			0 0 24px rgba(255, 80, 80, 0.8);
		transform: rotate(-3deg);
	}
	.note span {
		padding: 5px 14px;
		border-radius: 999px;
		background: var(--gold);
		color: #1b1410;
		font-size: 13px;
		font-weight: 700;
	}
	.tally {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: center;
		gap: 0 10px;
		line-height: 22px;
		font-size: 13px;
		color: var(--dim);
	}
	.tally b {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 17px;
		font-weight: 800;
	}
	.tally .atk {
		color: var(--atk);
	}
	.tally .def {
		color: var(--def);
	}
	.tally .heal {
		color: var(--good);
	}
	.tally em {
		font-style: normal;
		font-weight: 700;
		color: var(--ink);
	}
	.tally em.kills {
		color: var(--good);
	}
	.tally em.falls {
		padding: 0 9px;
		border-radius: 999px;
		background: var(--bad);
		color: #2a0707;
		font-weight: 800;
	}
	.perks {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 4px 6px;
		min-height: 20px;
	}
	.perk {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		height: 20px;
		padding: 0 8px 0 5px;
		border-radius: 999px;
		border: 1px solid var(--gold);
		font-size: 11.5px;
		font-weight: 700;
		color: var(--gold);
		white-space: nowrap;
	}
	.perk.plus {
		background: color-mix(in srgb, var(--gold) 16%, transparent);
	}
	.perk.spent {
		border-color: var(--edge);
		border-style: dashed;
		color: var(--dim);
	}
	.perk.spent :global(img) {
		filter: grayscale(1);
		opacity: 0.5;
	}

	/* ---- The hand ---- */
	.hand {
		display: flex;
		justify-content: center;
		gap: 6px;
		min-height: 104px;
	}
	.hd {
		flex: 1 1 0;
		min-width: 0;
		max-width: 76px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		padding: 7px 2px 6px;
		border-radius: 14px;
		border: 1px solid var(--edge);
		background: var(--stone);
		transition: transform 0.12s, opacity 0.2s;
	}
	.hd:active:not(:disabled) {
		transform: translateY(3px) scale(0.96);
	}
	/* Not every disabled die: they all are while a roll plays, and the hand shouldn't blink. */
	.hd.off {
		opacity: 0.5;
	}
	.hd.sure {
		border-color: var(--bad);
	}
	.hd-name {
		max-width: 100%;
		font-size: 11px;
		font-weight: 600;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.faces {
		display: grid;
		grid-template-columns: repeat(3, 15px);
		gap: 2px;
	}
	.faces i {
		height: 14px;
		border-radius: 4px;
		background: #0e0a08;
		font: 700 10px/14px var(--sans);
		font-style: normal;
		text-align: center;
		color: var(--ink);
	}
	.faces i.blank {
		color: var(--dim);
	}
	.faces i.bad {
		background: var(--bad);
		color: #2a0707;
		text-decoration: line-through;
	}

	.float {
		position: absolute;
		left: 50%;
		top: 44%;
		z-index: 2;
		transform: translateX(-50%);
		padding: 2px 10px;
		border-radius: 999px;
		background: rgba(14, 10, 8, 0.94);
		font-size: 15px;
		font-weight: 800;
		white-space: nowrap;
		pointer-events: none;
		animation: rise 1.05s ease-out forwards;
	}
	.float.bad {
		color: var(--bad);
	}
	.float.good {
		color: var(--good);
	}
	.float.info {
		color: var(--def);
	}

	/* ---- Buttons ---- */
	.actions {
		display: flex;
		gap: 8px;
	}
	.bag {
		flex: none;
		min-width: 82px;
		min-height: 54px;
		padding: 0 8px;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		border-radius: 14px;
		border: 1px solid var(--edge);
		background: var(--stone);
		line-height: 1.2;
	}
	.bag.wide {
		flex: 1;
	}
	.bag.hot {
		border-color: var(--gold);
	}
	.bag small {
		font-size: 11px;
		color: var(--dim);
		white-space: nowrap;
	}
	.stop {
		flex: 1;
		min-height: 54px;
		border: 0;
		border-radius: 14px;
		background: linear-gradient(180deg, #ffd66b, var(--gold));
		box-shadow:
			inset 0 -4px 0 rgba(0, 0, 0, 0.2),
			0 3px 0 rgba(0, 0, 0, 0.35);
		color: #1b1410 !important;
		font-family: var(--title) !important;
		font-size: 26px !important;
		letter-spacing: 0.02em;
		transition: transform 0.12s, opacity 0.2s;
	}
	/* Giving the turn away isn't what the button is for. */
	.stop.pass {
		border: 1px solid var(--edge);
		background: var(--stone-2);
		box-shadow: 0 3px 0 rgba(0, 0, 0, 0.35);
		color: var(--ink) !important;
	}
	/* Not every locked moment: the button shouldn't blink with each roll. */
	.stop.wait,
	.sheet-foot .stop:disabled {
		opacity: 0.4;
	}
	.stop:active:not(:disabled) {
		transform: translateY(3px);
	}
	.block {
		width: 100%;
	}
	.ghost,
	.danger {
		min-height: 48px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		border-radius: 14px;
		border: 1px solid var(--edge);
		background: transparent;
		font-weight: 600;
	}
	.danger {
		border-color: var(--bad);
		background: var(--bad);
		color: #2a0707 !important;
		font-weight: 800;
	}
	.link {
		align-self: center;
		min-height: 44px;
		padding: 0 12px;
		border: 0;
		background: none;
		color: var(--dim) !important;
		font-size: 14px !important;
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.link.quit {
		margin-top: -4px;
		font-size: 13px !important;
	}
	.error {
		text-align: center;
		color: var(--bad);
		font-size: 14px;
	}

	/* ---- Picking a hero or a reward ---- */
	.pick {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding-top: 6px;
	}
	.pick h2,
	.over h2 {
		font-family: var(--title);
		font-weight: 400;
		font-size: 32px;
		line-height: 1.05;
		text-align: center;
	}
	.lead {
		text-align: center;
		color: var(--dim);
		font-size: 15px;
		line-height: 1.35;
	}
	.tip {
		margin-top: auto;
		text-align: center;
		font-size: 13px;
		line-height: 1.4;
		color: var(--dim);
	}
	.offers {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.offer {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 84px;
		padding: 10px 12px;
		border-radius: 16px;
		border: 1px solid var(--edge);
		background: linear-gradient(180deg, var(--stone-2), var(--stone));
		text-align: left;
		transition: transform 0.12s, opacity 0.2s;
	}
	.offer.rare {
		border-color: var(--gold);
	}
	.offer:active:not(:disabled) {
		transform: scale(0.98);
	}
	.offer.wait {
		opacity: 0.6;
	}
	.hero-fig {
		flex: none;
		width: 78px;
		display: grid;
		place-items: center;
		padding: 6px 0;
		align-self: stretch;
		border-radius: 12px;
		background: radial-gradient(circle at 50% 40%, #5a4733, #1a140f);
	}
	.kit {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 10px;
		margin-top: 4px;
		font-size: 12px;
		font-weight: 600;
	}
	.kit span {
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}
	.offer-text,
	.txt {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.offer-text b,
	.list b {
		font-size: 16px;
		line-height: 1.2;
	}
	.offer-text em,
	.txt em {
		font-style: normal;
		font-size: 11px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: var(--gold);
	}
	.offer-text small,
	.list small {
		font-size: 13px;
		line-height: 1.3;
		color: var(--dim);
	}
	.offer-text small.swap {
		color: var(--ink);
		font-weight: 600;
	}
	.offer-text .faces,
	.list .faces {
		margin-top: 3px;
		grid-template-columns: repeat(6, 20px);
	}
	.offer-text .faces i,
	.list .faces i {
		height: 18px;
		font-size: 12px;
		line-height: 18px;
	}
	.amulet {
		flex: none;
		width: 52px;
		height: 52px;
		display: grid;
		place-items: center;
		border-radius: 50%;
		background: radial-gradient(circle at 35% 30%, #ffe9a8, var(--gold) 60%, #b98a1f);
		color: #3a2a05;
		box-shadow: 0 3px 0 rgba(0, 0, 0, 0.35);
	}
	/* A piece of armor in its own picture, on a slot of dark stone. */
	.amulet.item {
		border-radius: 12px;
		background: #17110d;
		border: 1px solid var(--edge);
		box-shadow: inset 0 2px 6px rgba(0, 0, 0, 0.6);
	}
	.amulet.item.rare {
		border-color: var(--gold);
	}
	.amulet.heal {
		background: radial-gradient(circle at 35% 30%, #d3f7d6, #86dd8f 60%, #3f9a55);
		color: #0d2b15;
	}
	.amulet.toss {
		background: radial-gradient(circle at 35% 30%, #cfd6d2, #99a19c 60%, #5d6561);
		color: #151a18;
	}
	.amulet.small {
		width: 44px;
		height: 44px;
		border-radius: 10px;
		background: #17110d;
		color: var(--dim);
		box-shadow: none;
		border: 1px solid var(--edge);
	}
	.amulet.small.rare {
		border-color: var(--gold);
		color: var(--gold);
	}

	/* The hero resting between two fights. */
	.camp {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.camp .figure {
		height: auto;
		align-self: auto;
	}
	.camp .plate {
		flex: 1;
	}

	/* ---- The end ---- */
	.over {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		padding-top: 6px;
	}
	.duel {
		display: flex;
		align-items: flex-end;
		justify-content: center;
		gap: 34px;
		width: 100%;
		min-height: 136px;
		padding: 8px 0 4px;
		border-radius: 16px;
		background: radial-gradient(60% 80% at 50% 40%, rgba(255, 170, 70, 0.2), transparent 70%);
	}
	.duel span {
		display: grid;
	}
	.duel .fallen {
		opacity: 0.45;
		filter: grayscale(0.8);
		/* On the ground: down by half their height, up by half their width. */
		transform: translateY(50%) rotate(-84deg) translateX(50%);
	}
	/* The dragon is as long as it is tall: a little smaller, or it reaches the title. */
	.duel span:last-child.fallen {
		transform: translateY(50%) rotate(80deg) translateX(-50%) scale(0.8);
	}
	.over.won h2 {
		color: var(--gold);
	}
	.score {
		font-size: 16px;
		color: var(--dim);
	}
	.score b {
		font-family: 'Lilita One', var(--display);
		font-weight: 400;
		font-size: 46px;
		line-height: 1;
		color: var(--ink);
		margin-right: 6px;
		display: inline-block;
		text-align: right;
	}
	.stats {
		width: 100%;
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
	}
	.stats div {
		padding: 10px 12px;
		border-radius: 14px;
		background: var(--stone);
		border: 1px solid var(--edge);
	}
	.stats dt {
		font-size: 12px;
		color: var(--dim);
	}
	.stats dd {
		font-size: 20px;
		font-weight: 800;
	}
	.kept {
		font-size: 13px;
		line-height: 1.4;
		color: var(--dim);
		text-align: center;
	}
	.over .stop {
		flex: none;
		margin-top: auto;
	}

	/* ---- Sheets ---- */
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 30;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		background: rgba(8, 5, 3, 0.74);
	}
	.sheet-card {
		width: 100%;
		max-width: 520px;
		max-height: 88dvh;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 20px 16px calc(16px + var(--safe-bottom));
		border-radius: 20px 20px 0 0;
		background: #241c16;
		border: 1px solid var(--edge);
		border-bottom: 0;
		color: var(--ink);
	}
	.sheet-card h2 {
		font-family: var(--title);
		font-weight: 400;
		font-size: 28px;
		line-height: 1.05;
	}
	.sheet-card h3 {
		font-size: 12px;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--dim);
	}
	.sheet-card .stop {
		flex: none;
	}
	.small {
		font-size: 14px;
		line-height: 1.4;
		color: var(--dim);
	}
	.doll {
		align-self: center;
		display: grid;
		place-items: center;
		min-width: 170px;
		padding: 12px 16px 10px;
		border-radius: 16px;
		background: radial-gradient(circle at 50% 40%, #5a4733, #1a140f);
	}
	.rules {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding-left: 20px;
		list-style: decimal;
		font-size: 15px;
		line-height: 1.4;
	}
	.list {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.list li,
	.toss-row {
		display: flex;
		align-items: flex-start;
		gap: 12px;
		text-align: left;
	}
	.list li.empty {
		opacity: 0.6;
	}
	.list b i {
		font-style: normal;
		color: var(--gold);
	}
	.toss-row {
		width: 100%;
		min-height: 56px;
		align-items: center;
		padding: 8px 10px;
		border-radius: 14px;
		border: 1px solid var(--edge);
		background: var(--stone);
	}
	.toss-row.on {
		border-color: var(--gold);
		background: color-mix(in srgb, var(--gold) 14%, var(--stone));
	}
	/* The button stays in sight under a long bag. */
	.sheet-foot {
		position: sticky;
		bottom: calc(-16px - var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin: 0 -16px calc(-16px - var(--safe-bottom));
		padding: 10px 16px calc(16px + var(--safe-bottom));
		background: #241c16;
	}
	.wear {
		flex: none;
		align-self: center;
		min-width: 76px;
		min-height: 44px;
		border-radius: 12px;
		border: 1px solid var(--gold);
		background: transparent;
		color: var(--gold) !important;
		font-weight: 700;
	}
	.wear:disabled {
		opacity: 0.4;
	}

	/* ---- The way down ---- */
	.way,
	.tap {
		position: fixed;
		inset: 0;
		z-index: 20;
		max-width: 520px;
		margin: 0 auto;
		padding: 0;
		border: 0;
		border-radius: 0;
		background: none;
	}
	.way {
		overflow: hidden;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 6px;
		background: #120d0a;
	}
	/* The well's wall, going up past whoever goes down. */
	.wall {
		position: absolute;
		inset: 0 0 -92px;
		background:
			repeating-linear-gradient(0deg, transparent 0 43px, rgba(0, 0, 0, 0.45) 43px 46px),
			repeating-linear-gradient(90deg, transparent 0 88px, rgba(0, 0, 0, 0.3) 88px 92px),
			#30251b;
		mask-image: radial-gradient(75% 60% at 50% 46%, #000 20%, transparent 100%);
		animation: wall 0.36s linear infinite;
	}
	.way-floor,
	.way b,
	.way-fig {
		position: relative;
		animation: come 0.42s cubic-bezier(0.2, 0.9, 0.3, 1) both;
	}
	.way-floor {
		font-size: 15px;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--gold);
		animation-delay: 0.08s;
	}
	.way b {
		font-family: var(--title);
		font-weight: 400;
		font-size: 44px;
		line-height: 1;
		animation-delay: 0.14s;
	}
	.way.boss b {
		font-size: 56px;
		color: #ff8f7a;
	}
	.way.boss .wall {
		background-color: #3a1d16;
	}
	.way-fig {
		margin-bottom: 10px;
		filter: drop-shadow(0 0 26px rgba(255, 90, 50, 0.6));
		animation: loom 0.8s cubic-bezier(0.2, 0.9, 0.3, 1) both;
	}
	.sinking > :is(section, .actions, .intent) {
		opacity: 0;
		transform: translateY(-46px);
		transition: transform 0.28s ease-in, opacity 0.28s;
	}
	.arriving > :is(section, .actions, .intent) {
		animation: come 0.4s cubic-bezier(0.2, 0.9, 0.3, 1);
	}
	@keyframes wall {
		to {
			transform: translateY(-92px);
		}
	}
	@keyframes come {
		from {
			opacity: 0;
			transform: translateY(38px);
		}
	}
	@keyframes loom {
		from {
			opacity: 0;
			transform: translateY(30px) scale(0.7);
		}
	}
	@keyframes slain {
		0% {
			transform: none;
			filter: none;
		}
		6%,
		18%,
		30%,
		42% {
			transform: translateX(-5px) rotate(-2deg);
		}
		12%,
		24%,
		36%,
		48% {
			transform: translateX(5px) rotate(2deg);
		}
		50% {
			transform: none;
			filter: brightness(2.4) saturate(0.6);
			opacity: 1;
		}
		62% {
			filter: brightness(1.4) saturate(0.6);
		}
		88% {
			opacity: 1;
		}
		100% {
			transform: translate(-34px, 10px) rotate(64deg);
			filter: grayscale(0.8) brightness(0.7);
			opacity: 0;
		}
	}
	@keyframes quake {
		10%,
		30%,
		50%,
		70%,
		90% {
			transform: translate(-3px, 2px);
		}
		20%,
		40%,
		60%,
		80% {
			transform: translate(3px, -2px);
		}
	}
	@keyframes flare {
		50% {
			opacity: 1;
		}
		100% {
			opacity: 0;
		}
	}

	.shake {
		animation: shake 0.5s;
	}
	@keyframes shake {
		10%,
		50%,
		90% {
			transform: translateX(-5px);
		}
		30%,
		70% {
			transform: translateX(5px);
		}
	}
	@keyframes hurt {
		20% {
			transform: translateX(-6px) rotate(-3deg);
			filter: brightness(1.9);
		}
		60% {
			transform: translateX(5px) rotate(2deg);
		}
	}
	@keyframes rise {
		0% {
			opacity: 0;
			transform: translate(-50%, 10px) scale(0.8);
		}
		18% {
			opacity: 1;
			transform: translate(-50%, 0) scale(1.1);
		}
		75% {
			opacity: 1;
		}
		100% {
			opacity: 0;
			transform: translate(-50%, var(--up, -30px));
		}
	}

	/* A narrow phone: three tags in a row, and a whole name under each of six dice. */
	@media (max-width: 389px) {
		.perk {
			gap: 3px;
			padding: 0 6px 0 4px;
			font-size: 11px;
		}
		.perks {
			column-gap: 5px;
		}
		.hd-name {
			font-size: 10.5px;
			letter-spacing: -0.02em;
		}
	}
	/* A short phone: smaller figures, so the hand and the button stay on screen. */
	@media (max-height: 640px) {
		.po {
			gap: 6px;
		}
		.figure {
			height: 70px;
		}
		.table {
			min-height: 84px;
			padding: 6px 8px;
			gap: 4px;
		}
		.slots {
			min-height: 46px;
			gap: 5px;
		}
		.stone {
			width: 34px;
			height: 34px;
			font-size: 19px;
		}
		.foot {
			min-height: 42px;
		}
		.sums {
			gap: 2px;
		}
		.boom {
			font-size: 38px;
		}
		.hd {
			gap: 3px;
			padding: 5px 2px 4px;
		}
		.stop,
		.bag {
			min-height: 50px;
		}
		/* Beside the figure, under the life it changes: there is no room to rise over it. */
		.float {
			top: 64px;
			--up: -4px;
		}
		.sheet-card {
			gap: 9px;
			padding-top: 14px;
		}
		.sheet-foot {
			gap: 4px;
			padding-top: 6px;
		}
		.sheet-foot .link {
			margin: -4px 0 -8px;
		}
		.doll {
			padding: 6px 16px 4px;
		}
		/* The end: "Descer de novo" without scrolling. */
		.over {
			gap: 8px;
			padding-top: 0;
		}
		.over h2 {
			font-size: 28px;
		}
		.duel {
			min-height: 94px;
			padding: 4px 0 0;
		}
		.score b {
			font-size: 38px;
		}
		.stats div {
			padding: 6px 12px;
		}
		.hint {
			font-size: 13px;
			max-width: 36ch;
		}
		.hand {
			min-height: 98px;
		}
	}
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
		}
		.sheet-card {
			border-radius: 20px;
			border-bottom: 1px solid var(--edge);
		}
	}
	@media (hover: hover) and (pointer: fine) {
		.hd:hover:not(:disabled),
		.offer:hover:not(:disabled),
		.toss-row:hover {
			border-color: var(--gold);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.shake,
		.side.hurt .figure,
		.foe.slain .figure,
		.stage.quake,
		.stage.quake::after,
		.wall,
		.way-floor,
		.way b,
		.way-fig,
		.arriving > :is(section, .actions, .intent) {
			animation: none;
		}
		.figure,
		.me.down .figure,
		.stage.dusk::after,
		.sinking > :is(section, .actions, .intent) {
			transition: none;
		}
		.sinking > :is(section, .actions, .intent) {
			transform: none;
		}
		.foe.slain .figure {
			opacity: 0.35;
			filter: grayscale(0.8);
		}
	}
</style>
