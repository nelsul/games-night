<script lang="ts">
	// Says a game is in maintenance where its play button would be: on its page and in a
	// lobby. The server refuses to start it anyway (api/maintenance.go).
	import type { GameMaintenance } from '$lib/api';
	import Icon from './Icon.svelte';

	let { maintenance, text = 'Dá para ver tudo sobre o jogo, mas não para jogar agora. Tente de novo mais tarde.' }: { maintenance: GameMaintenance; text?: string } =
		$props();
</script>

<div class="notice" role="status">
	<span class="icon" aria-hidden="true"><Icon name="wrench" size={20} /></span>
	<span class="text">
		<strong>Em manutenção</strong>
		<span>{text}</span>
		{#if maintenance.note}<span class="note">{maintenance.note}</span>{/if}
	</span>
</div>

<style>
	.notice {
		display: flex;
		gap: 12px;
		align-items: flex-start;
		padding: 12px 14px;
		border-radius: var(--radius);
		background: rgba(227, 179, 65, 0.1);
		border: 1px solid rgba(227, 179, 65, 0.45);
		color: var(--text-2);
		font-size: 14px;
		line-height: 1.4;
		text-align: left;
	}
	.icon {
		width: 36px;
		height: 36px;
		flex-shrink: 0;
		border-radius: 50%;
		background: rgba(227, 179, 65, 0.18);
		color: var(--gold);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	strong {
		color: var(--gold);
		font-size: 15px;
	}
	.note {
		margin-top: 4px;
		color: var(--muted);
		font-style: italic;
		overflow-wrap: anywhere;
	}
</style>
