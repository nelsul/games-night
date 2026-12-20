<script lang="ts">
	// "Tem versão nova do Games Night": at the top of the home page, in the app only, when the server
	// knows of a newer build than the one running (as in Albums and Cotinha). Android downloads the
	// APK; iOS opens TestFlight. "Depois" hides it until the app opens again.
	import { checkUpdate, openUpdate, skipUpdate, type Update } from '$lib/native';
	import Icon from './Icon.svelte';

	let update = $state<Update | null>(null);
	checkUpdate().then((u) => (update = u));

	function later() {
		skipUpdate();
		update = null;
	}
</script>

{#if update}
	<section class="update" aria-labelledby="update-title">
		<div class="text">
			<strong id="update-title">Tem versão nova do Games Night</strong>
			<span class="muted">
				{#if update.platform === 'android'}
					Baixe a versão {update.version} e abra o arquivo para atualizar.
				{:else}
					A versão {update.version} já está no TestFlight.
				{/if}
			</span>
		</div>
		<div class="buttons">
			<button class="btn btn-primary" type="button" onclick={() => update && openUpdate(update)}>
				<Icon name="download" size={18} />
				{update.platform === 'android' ? 'Baixar' : 'Abrir TestFlight'}
			</button>
			<button class="btn btn-ghost" type="button" onclick={later}>Depois</button>
		</div>
	</section>
{/if}

<style>
	.update {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 14px;
		border-radius: var(--radius);
		background: var(--surface);
		border-left: 3px solid var(--brand);
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.text strong {
		font-size: 15px;
	}
	.buttons {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: 8px;
	}
	.btn {
		gap: 8px;
	}
	@media (min-width: 900px) {
		.update {
			flex-direction: row;
			align-items: center;
			justify-content: space-between;
		}
		.buttons {
			grid-template-columns: auto auto;
		}
	}
</style>
