<script lang="ts">
	// "Avisar quando for sua vez?": the app's own question before the system's notification prompt,
	// which only comes after a yes (lib/notify-ask). Mounted once by app-shell, in the app only.
	import { fade, fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import { allowNotifications, notifyAsk, notNow } from '$lib/notify-ask.svelte';
</script>

{#if notifyAsk.open}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && notNow()} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="notify-title"
			aria-describedby="notify-text"
			use:dialog={notNow}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="notify-title">Avisar quando for sua vez?</h2>
			<p id="notify-text">
				{#if notifyAsk.platform === 'android'}
					A partida fica na tela de bloqueio, e o celular avisa quando for a sua vez.
				{:else}
					O celular avisa quando for a sua vez e quando chamarem você para jogar.
				{/if}
			</p>
			<p class="muted">Dá para mudar depois nos ajustes do celular.</p>
			<button class="btn btn-primary btn-block" onclick={allowNotifications}>Ativar avisos</button>
			<button class="btn btn-ghost btn-block" onclick={notNow}>Agora não</button>
		</div>
	</div>
{/if}

<style>
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 90;
		background: rgba(0, 0, 0, 0.75);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 560px;
		background: var(--surface);
		border-radius: 16px 16px 0 0;
		padding: 24px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.sheet-card:focus {
		outline: none;
	}
	h2 {
		margin: 0;
		font-size: 20px;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	/* On a wide screen (a tablet) the sheet becomes a dialog in the middle. */
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 460px;
			border-radius: 16px;
			padding-bottom: 24px;
		}
	}
</style>
