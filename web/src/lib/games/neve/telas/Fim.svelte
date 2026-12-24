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
		['Dias', `${e.day}`],
		['Marcos', `${e.marks}`],
		['Presságios vencidos', `${e.omens}`],
		['Vilas acesas', `${e.villages}`],
		['Velas que sobraram', `${e.candles}`],
		['Lutas', `${e.fights}`],
		['Perfeitos', `${e.perfects}`]
	]);
	/** What the company wanted, one by one: it was a secret until now. */
	const wishes = $derived.by(() => {
		const plays = jogo.room.players.filter((p) => e.votes?.[p.id]);
		return plays.length > 1 ? plays.map((p) => `${jogo.person(p.id)}: ${{ matar: 'matar', tocar: 'tocar o Sino', lembrar: 'dizer o nome' }[e.votes![p.id]]}`).join(' · ') : '';
	});
	/** Lost: where the days went, for the next time. */
	const lesson = $derived(e.won ? '' : e.lost ? `${e.lost === 1 ? '1 dia ficou' : `${e.lost} dias ficaram`} pelo caminho em quedas sem Vela. Velas, camas de estalagem e vilas salvas seguram o gelo.` : e.villages ? 'Cada vila salva segura o gelo por mais tempo. Carroças de lenha também.' : 'Nenhuma vila foi salva: cada uma defendida, libertada ou que manda lenha para o alto segura o gelo por mais tempo.');
	const title = $derived(e.how ? { matar: 'O inverno sem dona', tocar: 'O Sino tocou', lembrar: 'Alvorada' }[e.how] : 'O gelo chegou primeiro');
	const scene = $derived(e.how === 'matar' ? 'fim/matar' : e.how === 'lembrar' ? 'fim/lembrar' : 'fim/estrada');
	let diary = $state(false);
</script>

{#if e.old}
	<div class="end old">
		<h2>A estrada mudou</h2>
		<p>Esta jornada começou antes da nova versão do jogo, e não dá para continuar de onde parou. A próxima já começa na história nova.</p>
		{#if jogo.host}<button class="nv-btn main" disabled={busy} onclick={onlobby}>Voltar ao lobby</button>{:else}<p class="nv-muted">O anfitrião pode abrir outra.</p>{/if}
	</div>
{:else}
<div class="end">
	<div class="scroll">
		<div class="scene">{#if e.how === 'tocar'}<Torre calm />{:else}<Cena id={scene} />{/if}</div>
		<div class="text">
			<h2>{title}</h2>
			<p class="nv-muted">{levelName[jogo.v.difficulty]} · {e.summary}</p>
			<ul class="lines">
				{#each e.lines as l, i (l.name)}<li in:fade|global={slow(i)}><Retrato id={l.name} size={40} ring="var(--nv-bronze)" /><p>{l.text}</p></li>{/each}
			</ul>
			<p class="last" in:fade|global={slow(e.lines.length)}>{e.last}</p>
			{#if lesson}<p class="lesson">{lesson}</p>{/if}
			{#if wishes}<p class="nv-muted">Os votos: {wishes}.</p>{/if}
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
{/if}

<style>
	.old {
		align-items: center;
		justify-content: center;
		gap: 16px;
		padding: 30px;
		max-width: 480px;
		text-align: center;
	}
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
		/* The picture on one side, what became of everyone on the other. */
		.scroll {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			gap: 34px;
			width: 100%;
			max-width: 1180px;
			margin: 0 auto;
			padding: 62px 24px 24px;
		}
		.scene {
			position: sticky;
			top: 0;
			height: min(100%, 100dvh - 170px);
			border: 3px solid #b98a42;
			border-radius: 10px;
			overflow: hidden;
		}
		.text {
			margin: 0;
			padding: 6px 0 0;
		}
	}
</style>
