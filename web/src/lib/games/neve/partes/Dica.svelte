<script lang="ts" module>
	/** Said once on each device, the first time each thing comes up. Two lines on a phone at most:
	 *  it covers the title, and nothing under it. */
	const DICAS = {
		mover: 'Toque num hexágono claro para escolher aonde ir. O número é quantos passos custa.',
		turno: 'Cada herói tem o seu turno, do mais rápido ao mais lento. Enquanto espera, dá para marcar um lugar no mapa.',
		acao: 'Sem passos? Ainda há 1 ação: o botão da fogueira mostra quais. Se sobrar, o descanso é melhor.',
		noite: 'Depois do último turno é a vez do gelo: ele desce, e o que ronda a estrada anda. Vila e fogueira recuperam muito mais.'
	} as const;
	const KEY = 'gn-neve-dicas-2';
	const read = (): string[] => {
		try {
			return JSON.parse(localStorage.getItem(KEY) ?? '[]');
		} catch {
			return [];
		}
	};
</script>

<script lang="ts">
	import Icon from '$lib/components/Icon.svelte';
	import { heroName } from '../dados';

	let { id, hero = '' }: { id: keyof typeof DICAS; hero?: string } = $props();
	let seen = $state(read());
	const text = $derived(hero && id === 'mover' ? DICAS.mover.replace('aonde ir', `aonde ${heroName(hero)} vai`) : hero && id === 'turno' ? `Agora é ${heroName(hero)}. ${DICAS.turno}` : DICAS[id]);
	function close() {
		seen = [...new Set([...read(), id])];
		try {
			localStorage.setItem(KEY, JSON.stringify(seen));
		} catch {
			// Private windows may refuse: it is only said again.
		}
	}
	// Whoever did what it says doesn't need it any more.
	$effect(() => () => close());
</script>

{#if !seen.includes(id)}
	<div class="dica" role="note">
		<p>{text}</p>
		<button onclick={close} aria-label="Entendi"><Icon name="close" size={16} /></button>
	</div>
{/if}

<style>
	/* A note pinned over the land, under the days: what it talks about stays in sight, and nothing
	   moves for it. The first fight has its own (Guia.svelte). */
	.dica {
		position: absolute;
		inset: var(--dica-top) 0 auto;
		z-index: 7;
		width: min(100% - 28px, 430px);
		min-height: 48px;
		margin: 0 auto;
		display: flex;
		align-items: center;
		gap: 4px;
		padding: 5px 2px 5px 14px;
		border: 1.5px solid #a8813f;
		border-radius: 6px;
		background: #f7efdd url(/games/neve/ui/pergaminho.webp) 0 0 / 300px;
		box-shadow: 0 6px 18px rgba(40, 38, 48, 0.3);
		color: #3b3a45;
		font-size: 16px;
		line-height: 1.2;
	}
	p {
		flex: 1;
		margin: 0;
	}
	button {
		flex: none;
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		border: 0;
		background: none;
		color: inherit;
	}
	/* Clear of the bags beside the map. */
	@media (min-width: 900px) {
		:global(.road) .dica {
			right: calc(min(400px, 27vw) + 18px);
		}
	}
</style>
