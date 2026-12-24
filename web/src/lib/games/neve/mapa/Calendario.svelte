<script lang="ts">
	// The journey's clock: the valley on its side, Trigal on the left and the tower on the right,
	// with the ice coming from there. Folded it is a strip; `full` spells everything out.
	import Glifo from '../art/Glifo.svelte';
	import { CACADA } from '../glossario';
	import { useJogo } from '../jogo.svelte';
	import Termo from '../partes/Termo.svelte';

	let { full = false }: { full?: boolean } = $props();
	const jogo = useJogo();
	const v = $derived(jogo.v);
	const rows = $derived(v.map?.rows ?? 32);
	/** Where a row of the map stands on the strip, from 0 to 100. */
	const at = (row: number) => Math.max(0, Math.min(100, (row / rows) * 100));
	const front = $derived(Math.max(0, v.ice.row));
	const people = $derived(jogo.v.heroes.map((h) => ({ id: h.id, y: h.y + 0.5 })));
	const towns = $derived((v.map?.places ?? []).filter((p) => p.kind === 'vila'));
	const days = $derived(v.ice.days === 1 ? '1 dia' : `${v.ice.days} dias`);
	const next = $derived(v.calendar.filter((m) => m.day >= v.day && !m.down).sort((a, b) => a.day - b.day)[0]);
	const omen = $derived.by(() => {
		if (!next) return '';
		const n = next.day - v.day;
		return `${next.name ?? 'Presságio'} ${n === 0 ? 'hoje' : n === 1 ? 'amanhã' : `em ${n} dias`}`;
	});
	/** Under the ice: whoever sleeps there without a roof feels it. */
	const inside = $derived(v.heroes.some((h) => h.y >= front));
</script>

{#snippet valley(tall: boolean)}
	<span class="valley" class:tall aria-hidden="true">
		<i class="ice" style="left: {at(front)}%"></i>
		<i class="walked" style="width: {at(Math.max(...people.map((p) => p.y)))}%"></i>
		{#each towns as t (t.id)}<i class="town" class:frozen={t.frozen} class:held={t.held} style="left: {at(t.y + 0.5)}%"></i>{/each}
		{#each people as p (p.id)}<i class="hero" style="left: {at(p.y)}%"></i>{/each}
	</span>
{/snippet}

{#if full}
	<div class="nv-card">
		{@render valley(true)}
		<p class="ends"><span>Trigal-de-Baixo</span><span>Torre do Sino</span></p>
		<p><b>O gelo chega a Trigal em {days}.</b> Desce {v.ice.pace.toLocaleString('pt-BR')} {v.ice.pace < 2 ? 'fileira' : 'fileiras'} do mapa por noite. Quando chegar lá, a jornada acaba.</p>
		{#if v.ice.hold}<p class="good">Ele ainda fica parado {v.ice.hold === 1 ? '1 noite' : `${v.ice.hold} noites`}, por causa das vilas que resistiram.</p>{/if}
		<p class="nv-muted">Onde o gelo já chegou: dormir ao relento apaga 1 Brasa, a neve funda custa 3 passos, os inimigos acertam um pouco mais e andam em grupos maiores. Vila que ele alcança congela, a não ser que vocês estejam lá para defender. Vila libertada segura o gelo por 1 dia; defendida antes de congelar, por 2.</p>
	</div>
	<h3><Termo id="pressagio">Presságios</Termo></h3>
	<ol>
		{#each v.calendar.toSorted((a, b) => a.day - b.day) as m (m.day)}
			<li class:past={m.down}>
				<span class="n"><small>Dia</small>{m.day}</span>
				<Glifo nome="sineta" size={22} />
				<span>
					<b>{m.name ?? 'Um Presságio'}</b>
					<small>{#if m.down}Vencido.{:else if m.day <= v.day}Acordado. {v.omens.find((o) => o.name === m.name)?.text ?? ''} {CACADA}{:else}{m.name ? 'Está chegando.' : 'O nome dele aparece dois dias antes.'}{/if}</small>
				</span>
			</li>
		{/each}
	</ol>
	<h3><Termo id="pista">Pistas</Termo>: {v.clues} de {v.clues_needed}</h3>
	<p class="nv-muted">{v.clues >= v.clues_needed ? 'Vocês já sabem o bastante sobre quem a Invernia foi. Isso abre um terceiro final.' : 'Os marcos dos Cinco contam quem a Invernia foi. Com o bastante, há outro jeito de acabar com isso.'}</p>
	{#if v.effects.length}
		<h3>Valendo agora</h3>
		<ul>{#each v.effects as e (e.name)}<li><span><b>{e.name}</b><small>{e.text}</small></span></li>{/each}</ul>
	{/if}
	{#if v.quests.length}
		<h3>Missões</h3>
		<ul>{#each v.quests as q (q.name)}<li class:past={q.done}><span><b>{q.name}{q.done ? ' (cumprida)' : ''}</b><small>{q.text} Em troca: {q.reward}.{q.place && !q.done ? ' Está marcado com ! no mapa.' : ''}</small></span></li>{/each}</ul>
	{/if}
{:else}
	<button class="strip" onclick={() => jogo.open({ kind: 'calendario' })} aria-label="Dia {v.day}. O gelo chega a Trigal em {days}. {omen}. Abrir o andamento da jornada">
		<span class="line"><b>Dia {v.day}</b><em class:hot={v.ice.days <= 5}><Glifo nome="neve" size={14} />Trigal em {days}</em></span>
		{@render valley(false)}
		<span class="under"><small class:cold={inside}>{v.day <= 2 ? 'Subam para o norte, até a Torre do Sino' : inside ? 'Tem gente dentro do gelo' : omen || 'Sem mais Presságios'}</small></span>
	</button>
{/if}

<style>
	.strip {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 4px;
		width: 100%;
		padding: 0;
		border: 0;
		background: none;
		text-align: left;
	}
	.strip::after {
		content: '';
		position: absolute;
		inset: -6px -10px;
	}
	.line {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
	}
	.line b {
		font: 700 22px/1 var(--nv-serif);
		color: #f8d894;
	}
	em {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-style: normal;
		font-weight: 800;
		font-size: 15px;
		white-space: nowrap;
		font-variant-numeric: tabular-nums;
	}
	.hot {
		color: #ffb59c;
	}
	.under {
		display: flex;
		justify-content: center;
		font-size: 13.5px;
		line-height: 1;
	}
	.under small {
		font-size: 13.5px;
		color: var(--nv-ink-2);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.under .cold {
		color: #bfe0ff;
		font-weight: 700;
	}
	/* The valley: gold where it is still autumn, white where the ice has come. */
	.valley {
		position: relative;
		display: block;
		height: 10px;
		margin: 3px 0;
		border-radius: 5px;
		background: linear-gradient(90deg, #d9a94b, #b8693a 38%, #7e8f86 68%, #8d9fb2);
		box-shadow: inset 0 0 0 1px #20140f, 0 0 0 1.5px #b98a42;
	}
	.valley.tall {
		height: 18px;
		border-radius: 9px;
	}
	.ice {
		position: absolute;
		inset: 0 0 0 auto;
		border-radius: 0 5px 5px 0;
		background: repeating-linear-gradient(115deg, #fff 0 5px, #dcebf7 5px 9px);
		box-shadow: -2px 0 6px #cfe6fb;
		transition: left 0.9s cubic-bezier(0.3, 0.8, 0.4, 1);
	}
	.walked {
		position: absolute;
		inset: auto auto 2px 0;
		height: 2px;
		background: rgba(32, 20, 15, 0.55);
	}
	.town,
	.hero {
		position: absolute;
		top: 50%;
		translate: -50% -50%;
	}
	.town {
		width: 9px;
		height: 12px;
		background: #b5523a;
		border: 1px solid #20140f;
		clip-path: polygon(50% 0, 100% 42%, 100% 100%, 0 100%, 0 42%);
	}
	.town.frozen {
		background: #8fb6d8;
	}
	.town.held {
		background: #ffc04d;
	}
	.hero {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #ffe3a6;
		box-shadow: 0 0 0 1.5px #20140f, 0 0 5px #ffbe60;
		transition: left 0.5s;
	}
	.tall .hero {
		width: 13px;
		height: 13px;
	}
	.tall .town {
		width: 13px;
		height: 17px;
	}
	.ends {
		display: flex;
		justify-content: space-between;
		font-size: 14px;
		color: var(--nv-ink-2);
	}
	.good {
		color: var(--nv-good);
		font-weight: 700;
	}
	p {
		margin: 0;
		line-height: 1.4;
	}
	h3 {
		margin: 6px 0 0;
		font: 700 21px/1.2 var(--nv-serif);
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
		align-items: flex-start;
		gap: 10px;
	}
	li small {
		display: block;
		font-size: 15px;
		line-height: 1.35;
		color: var(--nv-ink-2);
	}
	.n {
		flex: none;
		min-width: 34px;
		text-align: center;
		font: 700 20px/1.2 var(--nv-serif);
		color: var(--nv-ember);
	}
	.n small {
		display: block;
		font: 600 13px/1 var(--sans);
		color: var(--nv-ink-2);
	}
	.past {
		opacity: 0.55;
	}
	@media (prefers-reduced-motion: reduce) {
		.ice,
		.hero {
			transition: none;
		}
	}
</style>
