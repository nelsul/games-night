<script lang="ts">
	// How the game is drawn for this person, on this device: the fight and the map apart. Each
	// choice is a small picture of itself, and shows in the game at once.
	import { feel, reducedMotion } from '$lib/feel.svelte';
	import { escolhe, graficos, guarda, luta, lutaAuto, mapaAuto, tem3d, type Luta, type Mapa } from '../graficos.svelte';
	import { arrows } from './teclas';

	const lutas: { id: Luta; name: string; about: string; img: string }[] = [
		{ id: 'completa', name: 'Completa', about: 'Figuras em 3D, com sombras no chão e toda a nitidez da tela.', img: 'luta-completa' },
		{ id: 'leve', name: 'Leve', about: 'As mesmas figuras, sem as sombras. Esquenta menos.', img: 'luta-leve' },
		{ id: 'parada', name: 'Parada', about: 'Figuras paradas, sem animação.', img: 'luta-parada' }
	];
	const mapas: { id: Mapa; name: string; about: string; img: string }[] = [
		{ id: 'classico', name: 'Clássico', about: 'O tabuleiro desenhado, visto de cima.', img: 'mapa-classico' },
		{ id: 'relevo', name: 'Em relevo', about: 'Uma maquete: a neve desce da serra com os dias. Arraste para o lado, com o mapa inteiro na tela, para girar.', img: 'mapa-relevo' }
	];
	/** What the automatic choice gives here, whatever is chosen now. */
	const autoFight = $derived({ parada: 'parada', leve: 'leve', completa: 'completa' }[lutaAuto()]);
	const autoMap = $derived(mapaAuto() === 'relevo' ? 'em relevo' : 'clássico');
	const light = $derived(feel.graphics === 'leve');
	const deep = tem3d();
</script>

{#snippet auto(on: boolean, now: string, pick: () => void)}
	<button role="radio" aria-checked={on} class="auto" class:on onclick={pick}><span><b>Automático</b><small>{light ? 'Segue os gráficos leves do seu perfil' : 'O melhor para este aparelho'}: {now}.</small></span></button>
{/snippet}

{#if !deep}<p class="nv-muted">Este aparelho não consegue mostrar o jogo em 3D.</p>{/if}
<h3 id="nv-g-luta">Luta</h3>
{#if reducedMotion}<p class="nv-muted">Seu aparelho pede menos movimento, então as figuras ficam paradas na luta.</p>
{:else}
	<div class="set" role="radiogroup" aria-labelledby="nv-g-luta" use:arrows>
		{@render auto(graficos.luta === 'auto', autoFight, () => escolhe({ luta: 'auto' }))}
		{#each lutas as l (l.id)}
			<button role="radio" aria-checked={graficos.luta === l.id} class:on={graficos.luta === l.id} disabled={!deep && l.id !== 'parada'} onclick={() => escolhe({ luta: l.id })}><img src="/games/neve/opcoes/{l.img}.webp" alt="" width="120" height="84" loading="lazy" /><span><b>{l.name}</b><small>{l.about}</small></span></button>
		{/each}
	</div>
	{#if luta() !== 'parada'}
		<button class="nv-row" role="switch" aria-checked={graficos.camera} onclick={() => guarda({ camera: !graficos.camera })}><span class="grow"><b>Câmera em movimento</b><small>Aproxima e gira nos golpes. Para espiar em volta, arraste o chão da luta para o lado.</small></span><span>{graficos.camera ? 'Ligada' : 'Desligada'}</span></button>
	{/if}
{/if}
<h3 id="nv-g-mapa">Mapa</h3>
<div class="set" role="radiogroup" aria-labelledby="nv-g-mapa" use:arrows>
	{@render auto(graficos.mapa === 'auto', autoMap, () => escolhe({ mapa: 'auto' }))}
	{#each mapas as m (m.id)}
		<button role="radio" aria-checked={graficos.mapa === m.id} class:on={graficos.mapa === m.id} disabled={!deep && m.id === 'relevo'} onclick={() => escolhe({ mapa: m.id })}><img src="/games/neve/opcoes/{m.img}.webp" alt="" width="120" height="84" loading="lazy" /><span><b>{m.name}</b><small>{m.about}</small></span></button>
	{/each}
</div>
<p class="nv-muted">Vale só para você, neste aparelho. Se esquentar ou travar, escolha as opções mais leves.</p>

<style>
	h3 {
		margin: 6px 0 -2px;
		font: 600 21px/1.2 var(--nv-serif);
	}
	p {
		margin: 0;
	}
	.set {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.set button {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 56px;
		padding: 6px 12px 6px 6px;
		border: 1.5px solid #b99a63;
		border-radius: 7px;
		background: var(--nv-face);
		text-align: left;
	}
	.set .auto {
		padding-left: 14px;
	}
	.set .on {
		border-color: var(--nv-ember);
		background: var(--nv-face-on);
		box-shadow: 0 0 0 1px var(--nv-ember);
	}
	.set button:disabled {
		background: var(--nv-off-bg);
		opacity: 0.6;
	}
	img {
		flex: none;
		width: 96px;
		height: 67px;
		object-fit: cover;
		border-radius: 5px;
		background: #e6ddcb;
	}
	b {
		display: block;
		font: 700 20px/1.15 var(--nv-serif);
	}
	small {
		display: block;
		font-size: 15px;
		line-height: 1.3;
		color: var(--nv-ink-2);
	}
</style>
