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
		<span class="line"><b>Dia {v.day}</b><small class="of">de {v.close}</small><em>{what}</em></span>
		<span class="days" aria-hidden="true" style="--done: {((v.day - 0.5) / v.close) * 100}%; --snow: {(v.snow / v.close) * 100}%">
			{#each days as d (d)}
				{@const m = marks.get(d)}
				<i class:gone={d < v.day} class:now={d === v.day} class:mark={m && !m.down}>{#if m && !m.down && d !== v.day}<Glifo nome={icon[m.kind]} size={13} />{/if}</i>
			{/each}
		</span>
	</button>
{/if}

<style>
	.strip {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 5px;
		width: 100%;
		padding: 0;
		border: 0;
		background: none;
		text-align: left;
	}
	.strip::after {
		content: '';
		position: absolute;
		inset: -6px;
	}
	.line {
		display: flex;
		align-items: baseline;
		gap: 4px;
		min-width: 0;
	}
	.line b {
		font: 700 23px/1 var(--nv-serif);
		color: #f8d894;
		text-shadow: 0 1.5px 0 #140c09;
		white-space: nowrap;
	}
	small,
	em {
		font-size: 14px;
		font-style: normal;
		color: var(--nv-ink-2);
		white-space: nowrap;
	}
	em {
		margin-left: auto;
		padding-left: 6px;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	@container (max-width: 330px) {
		.line .of {
			display: none;
		}
	}
	/* The road of days: walked so far in gold, white from the First Snow on. */
	.days {
		position: relative;
		display: flex;
		height: 16px;
	}
	.days::before {
		content: '';
		position: absolute;
		inset: 5px 0;
		border-radius: 3px;
		border: 1px solid #1a100c;
		box-shadow: 0 1px 0 rgba(241, 208, 138, 0.35);
		background:
			linear-gradient(#ffd98c, #c98a35) 0 0 / var(--done) 100% no-repeat,
			linear-gradient(90deg, #1f1511 var(--snow), #a9c3d6 var(--snow));
	}
	.days i {
		position: relative;
		flex: 1 1 0;
		width: 0;
		display: grid;
		place-items: center;
	}
	.days i.mark:not(.now) :global(svg) {
		padding: 1px;
		border-radius: 50%;
		background: #f6e9cd;
		box-shadow: 0 0 0 1.5px #20140f;
		color: #8a2f25;
		stroke-width: 2;
	}
	.days i.now::after {
		content: '';
		width: 13px;
		height: 13px;
		rotate: 45deg;
		border: 2px solid #20140f;
		border-radius: 2px;
		background: linear-gradient(135deg, #ffb469, #c4521f);
		box-shadow: 0 0 0 1px #f1d08a, 0 0 8px rgba(255, 180, 90, 0.9);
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
		white-space: normal;
		font-size: 15px;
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
