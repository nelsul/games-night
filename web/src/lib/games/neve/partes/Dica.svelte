<script lang="ts" module>
	/** Said once on each device, the first time each thing comes up. Two lines on a phone at most:
	 *  it covers the title, and nothing under it. */
	const DICAS = {
		mover: 'Toque num hexágono claro do mapa para escolher aonde ir.',
		outros: 'Este herói já andou tudo por hoje. Toque nos outros, aqui embaixo.',
		luta: 'Em cima, o que cada inimigo vai fazer. Escolha a habilidade, o alvo e confirme.',
		noite: 'O dia vira quando todos encerram. Vila e fogueira recuperam muito mais.'
	} as const;
	const KEY = 'gn-neve-dicas';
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
	const text = $derived(hero && id === 'mover' ? DICAS.mover.replace('aonde ir', `aonde ${heroName(hero)} vai`) : DICAS[id]);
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
	/* Over the title: what it talks about stays in sight, and nothing moves for it. */
	.dica {
		position: absolute;
		inset: 0 0 auto;
		z-index: 7;
		min-height: 48px;
		display: flex;
		align-items: center;
		gap: 4px;
		padding: calc(2px + var(--safe-top)) 4px 2px 16px;
		box-shadow: 0 6px 18px rgba(40, 38, 48, 0.3);
		background: var(--nv-ink);
		color: #fff;
		font-size: 14px;
		line-height: 1.3;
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
</style>
