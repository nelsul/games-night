<script lang="ts">
	// A scene of the story, over everything: a painting that moves slowly, and a few lines that
	// come one after the other. A tap brings the rest of them at once; the button goes on.
	import { fade } from 'svelte/transition';
	import { ms, reducedMotion } from '$lib/feel.svelte';
	import Cena from '../art/Cena.svelte';
	import Torre from '../partes/Torre.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { sfx } from '../audio/sfx';
	import { sceneDef } from '../dados';
	import { useJogo } from '../jogo.svelte';

	const jogo = useJogo();
	const scene = $derived(sceneDef(jogo.scene));
	const picture = $derived(scene?.picture.replace('-', '/') ?? '');
	let shown = $state(1);
	const all = $derived(shown >= (scene?.lines.length ?? 0));

	$effect(() => {
		void scene?.id;
		shown = reducedMotion ? 99 : 1;
		sfx.page();
	});
	$effect(() => {
		if (all || !scene) return;
		// Each line stays alone for as long as it takes to read it.
		const t = setTimeout(() => shown++, 900 + scene.lines[shown - 1].length * 34);
		return () => clearTimeout(t);
	});
	function tap() {
		if (!all) shown = 99;
	}
	function key(e: KeyboardEvent) {
		if (e.key !== 'Enter' && e.key !== ' ' && e.key !== 'Escape') return;
		e.preventDefault();
		e.stopPropagation();
		if (all) jogo.closeScene();
		else shown = 99;
	}
	const focus = (n: HTMLElement) => n.focus({ preventScroll: true });
</script>

{#if scene}
	<!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_click_events_have_key_events -->
	<div class="historia" role="dialog" aria-modal="true" aria-label={scene.title} tabindex="-1" {@attach focus} onclick={tap} onkeydown={key} in:fade={{ duration: ms(500) }} out:fade={{ duration: ms(260) }}>
		<div class="picture">{#if picture === 'fim/sino'}<Torre calm />{:else}<Cena id={picture} />{/if}</div>
		<div class="text">
			<h2>{#if scene.who}<Retrato tipo={scene.who === 'nuno' ? 'inimigo' : 'gente'} id={scene.who} size={44} ring="#c98f45" />{/if}{scene.title}</h2>
			<div class="lines" aria-live="polite">
				{#each scene.lines as l, i (i)}{#if i < shown}<p in:fade|global={{ duration: ms(700), delay: shown > 90 ? 0 : 60 }}>{l}</p>{/if}{/each}
			</div>
			<button class="nv-btn main" class:wait={!all} onclick={(e) => (e.stopPropagation(), all ? jogo.closeScene() : (shown = 99))}>{all ? 'Continuar' : 'Ler tudo'}</button>
		</div>
	</div>
{/if}

<style>
	.historia {
		position: absolute;
		inset: 0;
		z-index: 37;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		background: #1d120d;
		color: #f6e9cd;
	}
	.historia:focus-visible {
		outline: none !important;
	}
	.picture {
		position: relative;
		flex: 1 1 40%;
		min-height: 120px;
		overflow: hidden;
	}
	.picture > :global(*) {
		animation: near 26s ease-out forwards;
	}
	.picture::after {
		content: '';
		position: absolute;
		inset: auto 0 0;
		height: 90px;
		background: linear-gradient(transparent, #1d120d);
	}
	.text {
		position: relative;
		flex: 0 1 auto;
		min-height: 45%;
		max-height: 64%;
		display: flex;
		flex-direction: column;
		gap: 12px;
		width: 100%;
		max-width: 620px;
		margin: -26px auto 0;
		padding: 0 22px calc(18px + var(--safe-bottom));
	}
	h2 {
		display: flex;
		align-items: center;
		gap: 14px;
		margin: 0;
		font: 700 34px/1 var(--nv-serif);
		color: #f8d894;
		text-shadow: 0 2px 6px #1d120d;
	}
	.lines {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 9px;
	}
	p {
		margin: 0;
		font: 600 20px/1.32 var(--nv-serif);
		text-wrap: pretty;
	}
	button {
		flex: none;
	}
	.wait {
		--nv-side: url(/games/neve/ui/botao-madeira.svg) !important;
	}
	@keyframes near {
		from {
			transform: scale(1.12);
		}
	}
	@media (max-height: 620px) {
		.text {
			max-height: 74%;
			gap: 8px;
		}
		h2 {
			font-size: 27px;
		}
		p {
			font-size: 17.5px;
			line-height: 1.26;
		}
	}
	@media (min-width: 900px) {
		.text {
			max-width: 760px;
			padding-bottom: 34px;
		}
		p {
			font-size: 23px;
		}
	}
	/* A phone on its side: the picture and the words side by side. */
	@media (min-width: 560px) and (max-height: 500px) {
		.historia {
			flex-direction: row;
		}
		.text {
			flex: 1 1 54%;
			max-height: none;
			margin: 0;
			padding-top: 18px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.picture > :global(*) {
			animation: none;
		}
	}
</style>
