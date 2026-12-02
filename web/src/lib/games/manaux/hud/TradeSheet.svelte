<script lang="ts">
	// Builds a trade offer: pick someone, then what you give and what you want back
	// (spaces and money). Spaces of a group with constructions can't be traded.
	import { untrack } from 'svelte';
	import type { RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import { money, type MatchView } from '../types';
	import Foot from './Foot.svelte';
	import Sheet from './Sheet.svelte';
	import { radios } from './radios';

	let {
		match,
		me,
		people,
		colors,
		partner = '',
		busy = false,
		onsend,
		onclose
	}: {
		match: MatchView;
		me: string;
		people: Record<string, RoomPlayer>;
		colors: Record<string, string>;
		partner?: string;
		busy?: boolean;
		onsend: (a: Record<string, unknown>) => void;
		onclose: () => void;
	} = $props();

	const others = $derived(match.players.filter((p) => !p.out && p.id !== me));
	// The sheet is opened fresh each time, so starting from the partner passed in is enough.
	let to = $state(untrack(() => partner));
	let give = $state<number[]>([]);
	let get = $state<number[]>([]);
	// Money is typed in thousands of reais.
	let giveMil = $state(0);
	let getMil = $state(0);
	const giveMoney = $derived(Math.round((giveMil || 0) * 1000));
	const getMoney = $derived(Math.round((getMil || 0) * 1000));

	const built = (g: number) => match.board.some((b, i) => b.kind === 'prop' && b.group === g && match.level[i] > 0);
	const tradeable = (owner: string) =>
		match.board.map((sp, i) => ({ sp, i })).filter(({ sp, i }) => match.owner[i] === owner && (sp.kind !== 'prop' || !built(sp.group)));
	const myCash = $derived(match.players.find((p) => p.id === me)?.cash ?? 0);
	const theirCash = $derived(match.players.find((p) => p.id === to)?.cash ?? 0);
	const ok = $derived(
		!!to && (give.length + get.length > 0 || giveMoney > 0 || getMoney > 0) && giveMoney <= myCash && getMoney <= theirCash && giveMoney >= 0 && getMoney >= 0
	);
	const inDebt = $derived(match.phase === 'debt' && match.turn === me);
	const toggle = (list: number[], i: number) => (list.includes(i) ? list.filter((x) => x !== i) : [...list, i]);
	const dot = (i: number) => {
		const sp = match.board[i];
		return sp.kind === 'prop' ? match.groups[sp.group].color : sp.kind === 'inst' ? '#39d0b8' : '#8fd3e8';
	};
	const first = (id: string) => (people[id]?.name ?? 'Alguém').split(' ')[0];
	// Why "Enviar" is off, said under it.
	const why = $derived(
		!to
			? ''
			: giveMoney > myCash
				? `Você só tem ${money(myCash)}.`
				: getMoney > theirCash
					? `${first(to)} só tem ${money(theirCash)}.`
					: give.length + get.length === 0 && giveMoney === 0 && getMoney === 0
						? 'Escolha espaços ou dinheiro para a proposta.'
						: ''
	);

	function send() {
		onsend({ type: 'offer', to, give_money: giveMoney, give_spaces: give, get_money: getMoney, get_spaces: get });
	}
</script>

<Sheet title="Propor troca" icon="swap" {onclose}>
	<div class="who" role="radiogroup" aria-label="Com quem" use:radios>
		{#each others as p (p.id)}
			<button type="button" role="radio" aria-checked={to === p.id} class:on={to === p.id} style="--c:{colors[p.id]}" onclick={() => ((to = p.id), (get = []), (getMil = 0))}>
				{#if people[p.id]}<Avatar user={people[p.id]} size={28} radius={14} />{/if}
				<span>{first(p.id)}</span>
			</button>
		{/each}
	</div>
	{#if to}
		<section>
			<h3>Você dá</h3>
			<div class="list">
				{#each tradeable(me) as { sp, i } (i)}
					<button type="button" class="space" aria-pressed={give.includes(i)} onclick={() => (give = toggle(give, i))}>
						<i style="background:{dot(i)}"></i>{sp.name} · {money(match.mortgaged[i] ? (sp.price ?? 0) / 2 : (sp.price ?? 0))}{match.mortgaged[i] ? ' (hipotecado)' : ''}
					</button>
				{:else}
					<p class="muted">Nenhum espaço seu pode ser trocado agora.</p>
				{/each}
			</div>
			<label class="money"
				>Dinheiro <input
					type="number"
					inputmode="numeric"
					min="0"
					max={myCash / 1000}
					step="10"
					bind:value={giveMil}
					aria-label="Dinheiro que você dá, em mil reais"
				/><span class="unit">mil</span></label
			>
		</section>
		<section>
			<h3>Você recebe de {first(to)}</h3>
			<div class="list">
				{#each tradeable(to) as { sp, i } (i)}
					<button type="button" class="space" aria-pressed={get.includes(i)} onclick={() => (get = toggle(get, i))}>
						<i style="background:{dot(i)}"></i>{sp.name} · {money(match.mortgaged[i] ? (sp.price ?? 0) / 2 : (sp.price ?? 0))}{match.mortgaged[i] ? ' (hipotecado)' : ''}
					</button>
				{:else}
					<p class="muted">{first(to)} não tem espaços que possam ser trocados.</p>
				{/each}
			</div>
			<label class="money"
				>Dinheiro <input
					type="number"
					inputmode="numeric"
					min="0"
					max={theirCash / 1000}
					step="10"
					bind:value={getMil}
					aria-label="Dinheiro que você recebe, em mil reais"
				/><span class="unit">mil</span></label
			>
			<p class="muted small">{first(to)} tem {money(theirCash)}; você tem {money(myCash)}.</p>
		</section>
		{#if inDebt}
			<p class="muted small">Devendo, você só negocia para levantar dinheiro: não dá dinheiro e recebe pelo menos metade do preço de cada espaço não hipotecado que entrega.</p>
		{/if}
		<Foot>
			<button class="send" disabled={!ok || busy} onclick={send}>Enviar proposta</button>
			{#if why}<p class="why" role="status">{why}</p>{/if}
		</Foot>
	{:else}
		<p class="muted">Escolha com quem você quer negociar.</p>
	{/if}
</Sheet>

<style>
	.who {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	.who button {
		display: flex;
		align-items: center;
		gap: 6px;
		min-height: 44px;
		padding: 4px 12px 4px 6px;
		border-radius: 999px;
		border: 2px solid #2a3833;
		background: #17231f;
		color: inherit;
		font: inherit;
		font-weight: 700;
	}
	.who button.on {
		border-color: var(--c);
	}
	section {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	h3 {
		margin: 0;
		font-size: 13px;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #b7c2bb;
	}
	.list {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.space {
		display: flex;
		align-items: center;
		gap: 6px;
		min-height: 44px;
		padding: 4px 10px;
		border-radius: 10px;
		border: 1px solid #2a3833;
		background: #17231f;
		color: inherit;
		font: inherit;
		font-size: 14px;
	}
	.space i {
		width: 10px;
		height: 10px;
		border-radius: 3px;
	}
	.space[aria-pressed='true'] {
		background: #f2c230;
		color: #14201c;
		border-color: #f2c230;
	}
	.money {
		display: flex;
		align-items: center;
		gap: 8px;
		font-weight: 600;
	}
	.unit {
		color: #b7c2bb;
		font-weight: 600;
	}
	.money input {
		flex: 1;
		min-height: 44px;
		border-radius: 10px;
		border: 1px solid #2a3833;
		background: #0e1714;
		color: inherit;
		padding: 0 10px;
	}
	.muted {
		margin: 0;
		color: #b7c2bb;
		font-size: 14px;
	}
	.small {
		font-size: 12px;
	}
	.send {
		min-height: 52px;
		border: none;
		border-radius: 12px;
		background: #f2c230;
		color: #14201c;
		font: inherit;
		font-weight: 700;
		font-size: 16px;
	}
	.send:disabled {
		opacity: 0.5;
	}
	.why {
		margin: 0;
		text-align: center;
		font-size: 13px;
		color: #ffcf8a;
	}
</style>
