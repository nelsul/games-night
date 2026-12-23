<script lang="ts">
	// The journey's calendar, one small square a day: today, the omens to come, the First
	// Snow and the day the pass closes. Folded it is a strip; `full` spells it all out.
	import Glifo from '../art/Glifo.svelte';
	import { CACADA } from '../glossario';
	import { useJogo } from '../jogo.svelte';
	import Termo from '../partes/Termo.svelte';

	let { full = false }: { full?: boolean } = $props();
	const jogo = useJogo();
	const v = $derived(jogo.v);
	const days = $derived(Array.from({ length: v.close }, (_, i) => i + 1));
	const marks = $derived(new Map(v.calendar.filter((m) => m.day <= v.close).map((m) => [m.day, m])));
	const next = $derived(v.calendar.filter((m) => m.day >= v.day && !m.down).sort((a, b) => a.day - b.day)[0]);
	const what = $derived.by(() => {
		if (!next) return '';
		const n = next.day - v.day;
		const name = next.name ?? 'um Presságio';
		return n === 0 ? `hoje: ${name}` : `${name} em ${n === 1 ? '1 dia' : `${n} dias`}`;
	});
	const icon = { pressagio: 'sineta', neve: 'neve', fecha: 'porta' } as const;
</script>

{#if full}
	<p class="nv-muted">Toque para saber mais: <Termo id="pressagio">Presságio</Termo>, <Termo id="vela">Vela</Termo>, <Termo id="marco">Marco</Termo>.</p>
	<ol>
		<li><span class="n">{v.day}</span><b>Hoje</b></li>
		{#each v.calendar.toSorted((a, b) => a.day - b.day) as m (m.kind + m.day)}
			<li class:past={m.down || (m.kind !== 'pressagio' && m.day < v.day)}>
				<span class="n">{m.day}</span>
				<Glifo nome={icon[m.kind]} size={22} />
				<span>
					<b>{m.name ?? 'Um Presságio'}</b>
					<small>
						{#if m.kind === 'neve'}Dormir ao relento apaga 1 Brasa e a neve funda custa mais. As criaturas acertam 10% mais e andam em grupos maiores.
						{:else if m.kind === 'fecha'}No fim deste dia a jornada acaba, se o Sino não tiver tocado.
						{:else if m.down}Vencido.
						{:else if m.day <= v.day}Acordado. {v.omens.find((o) => o.name === m.name)?.text ?? ''} {CACADA}
						{:else}{m.name ? 'Está chegando.' : 'O nome dele aparece dois dias antes.'}{/if}
					</small>
				</span>
			</li>
		{/each}
	</ol>
	{#if v.effects.length}
		<h3>Valendo agora</h3>
		<ul>
			{#each v.effects as e (e.name)}<li><span><b>{e.name}</b><small>{e.text}</small></span></li>{/each}
		</ul>
	{/if}
	{#if v.quests.length}
		<h3>Missões</h3>
		<ul>
			{#each v.quests as q (q.name)}<li class:past={q.done}><span><b>{q.name}{q.done ? ' (cumprida)' : ''}</b><small>{q.text} Em troca: {q.reward}</small></span></li>{/each}
		</ul>
	{/if}
{:else}
	<button class="strip" onclick={() => jogo.open({ kind: 'calendario' })} aria-label="Dia {v.day} de {v.close}. Abrir o calendário{what ? `. ${what}` : ''}">
		<span class="line"><b>Dia {v.day}</b><small>de {v.close}</small><em>{what}</em></span>
		<span class="days" aria-hidden="true">
			{#each days as d (d)}
				{@const m = marks.get(d)}
				<i class:gone={d < v.day} class:now={d === v.day} class:snow={d > v.snow} class:mark={m && !m.down}>{#if m && !m.down}<Glifo nome={icon[m.kind]} size={11} />{/if}</i>
			{/each}
		</span>
	</button>
{/if}

<style>
	.strip {
		display: flex;
		flex-direction: column;
		gap: 3px;
		width: 100%;
		min-height: 44px;
		padding: 4px 0;
		border: 0;
		background: none;
		text-align: left;
	}
	.line {
		display: flex;
		align-items: baseline;
		gap: 5px;
		min-width: 0;
	}
	.line b {
		font: 600 19px/1 var(--nv-serif);
	}
	small,
	em {
		font-size: 12.5px;
		font-style: normal;
		color: var(--nv-ink-2);
	}
	em {
		margin-left: auto;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.days {
		display: flex;
		gap: 2px;
	}
	.days i {
		flex: 1;
		height: 14px;
		display: grid;
		place-items: center;
		border-radius: 3px;
		background: #efe3c6;
		box-shadow: inset 0 0 0 1px rgba(59, 58, 69, 0.28);
	}
	.days i.snow {
		background: #dfe8ee;
	}
	.days i.gone {
		background: #b9b2a6;
		box-shadow: none;
	}
	.days i.mark {
		color: #8a3d35;
		background: #f7e1d8;
	}
	.days i.now {
		background: var(--nv-ember);
		color: #fff;
		transform: scaleY(1.35);
	}
	ol,
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	li {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	li b,
	li small {
		display: block;
	}
	li small {
		font-size: 13.5px;
		line-height: 1.35;
	}
	p {
		margin: 0;
	}
	.past :global(svg),
	.past .n {
		opacity: 0.5;
	}
	.past b {
		color: var(--nv-ink-2);
		text-decoration: line-through;
	}
	.n {
		flex: none;
		width: 38px;
		height: 38px;
		display: grid;
		place-items: center;
		border: 1px solid var(--nv-ink-2);
		border-radius: 10px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	h3 {
		margin: 8px 0 0;
		font: 600 19px/1.2 var(--nv-serif);
	}
</style>
