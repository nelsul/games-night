<script lang="ts">
	// How the journey ended: the bell and what became of each one, or the road under the snow.
	import { fade } from 'svelte/transition';
	import { ms, reducedMotion } from '$lib/feel.svelte';
	import Cena from '../art/Cena.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { levelName } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import Diario from '../partes/Diario.svelte';
	import Torre from '../partes/Torre.svelte';

	let { onagain, onlobby, busy }: { onagain: () => void; onlobby: () => void; busy: boolean } = $props();
	const jogo = useJogo();
	const e = $derived(jogo.v.ending!);
	const slow = (i: number) => ({ duration: ms(800), delay: reducedMotion ? 0 : 500 + i * 900 });
	const numbers = $derived([
		['Dia', `${e.day} de ${jogo.v.close}`],
		['Marcos', `${e.marks}`],
		['Presságios vencidos', `${e.omens}`],
		['Velas que sobraram', `${e.candles}`],
		['Lutas', `${e.fights}`],
		['Perfeitos', `${e.perfects}`]
	]);
	let diary = $state(false);
</script>

<div class="end">
	<div class="scroll">
		<div class="scene">{#if e.won}<Torre calm />{:else}<Cena id="fim/estrada" />{/if}</div>
		<div class="text">
			<h2>{e.won ? 'O Sino tocou' : 'A neve fechou o caminho'}</h2>
			<p class="nv-muted">{levelName[jogo.v.difficulty]} · {e.summary}</p>
			<ul class="lines">
				{#each e.lines as l, i (l.name)}<li in:fade|global={slow(i)}><Retrato id={l.name} size={40} ring="var(--nv-bronze)" /><p>{l.text}</p></li>{/each}
			</ul>
			<p class="last" in:fade|global={slow(e.lines.length)}>{e.last}</p>
			<dl>{#each numbers as [k, n] (k)}<div><dd>{n}</dd><dt>{k}</dt></div>{/each}</dl>
			<p class="score">{e.score} pontos</p>
			<button class="nv-link" onclick={() => (diary = !diary)} aria-expanded={diary}>{diary ? 'Fechar o diário' : 'Ler o diário da jornada'}</button>
			{#if diary}<div {@attach (n) => n.scrollIntoView({ block: 'nearest', behavior: reducedMotion ? 'auto' : 'smooth' })}><Diario /></div>{/if}
		</div>
	</div>
	<footer>
		{#if jogo.host}
			<button class="nv-btn" disabled={busy} onclick={onlobby}>Voltar ao lobby</button>
			<button class="nv-btn main" disabled={busy} onclick={onagain}>Jogar de novo</button>
		{:else}<p class="nv-muted">Esperando o anfitrião.</p>{/if}
	</footer>
</div>

<style>
	.end {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
	}
	.scene {
		height: 38dvh;
	}
	@media (max-height: 460px) {
		.scene {
			display: none;
		}
	}
	.text,
	footer {
		width: 100%;
		max-width: 560px;
		margin: 0 auto;
	}
	.text {
		padding: 16px 18px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	h2 {
		margin: 0;
		font: 700 36px/1 var(--nv-serif);
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.lines {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.lines li {
		display: flex;
		gap: 12px;
		align-items: center;
	}
	.last {
		font: italic 500 21px/1.35 var(--nv-serif);
	}
	dl {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px 8px;
		margin: 0;
		padding: 12px 0;
		border-block: 1px solid var(--nv-line);
		text-align: center;
	}
	dd {
		margin: 0;
		font-size: 18px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	dt {
		font-size: 12px;
		color: var(--nv-ink-2);
	}
	.score {
		text-align: center;
		font-weight: 700;
	}
	footer {
		border-top: 1.5px solid #c9ae7c;
		display: flex;
		gap: 8px;
		padding: 10px 16px calc(12px + var(--safe-bottom));
	}
	footer > * {
		flex: 1;
		text-align: center;
	}
	@media (min-width: 900px) {
		.end {
			flex-direction: column;
		}
		.scene {
			max-width: 560px;
			margin: 0 auto;
			border-radius: 16px;
			overflow: hidden;
		}
	}
</style>
