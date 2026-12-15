<script lang="ts">
	// A page that doesn't exist (a mistyped or old link), or one that failed to load: said in
	// Portuguese, with the hub's look and a way back.
	import { page } from '$app/state';
	import Icon from '$lib/components/Icon.svelte';
	import Logo from '$lib/components/Logo.svelte';

	const missing = $derived(page.status === 404);
</script>

<svelte:head><title>{missing ? 'Página não encontrada' : 'Algo deu errado'} · Games Night</title></svelte:head>

<main class="page oops">
	<header><a href="/" aria-label="Games Night, início"><Logo size={30} /></a></header>
	<div class="body">
		<span class="code" aria-hidden="true">{page.status}</span>
		<h1>{missing ? 'Essa página não existe' : 'Algo deu errado'}</h1>
		<p class="muted">
			{missing
				? 'O link pode estar errado ou ser de algo que já saiu do ar.'
				: 'Não deu para abrir esta página agora. Tente de novo daqui a pouco.'}
		</p>
		<div class="actions">
			<a class="btn btn-primary" href="/"><Icon name="home" size={18} />Voltar ao início</a>
			{#if !missing}
				<button class="btn btn-ghost" onclick={() => location.reload()}>Tentar de novo</button>
			{/if}
		</div>
	</div>
</main>

<style>
	.oops {
		display: flex;
		flex-direction: column;
	}
	header {
		height: 44px;
		display: flex;
		align-items: center;
	}
	header a {
		display: flex;
		align-items: center;
		min-height: 44px;
	}
	.body {
		flex: 1;
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 12px;
		padding-bottom: 10vh;
	}
	.code {
		font-family: var(--display);
		font-size: 96px;
		line-height: 1;
		letter-spacing: 2px;
		color: var(--brand);
	}
	h1 {
		margin: 0;
		font-size: 28px;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		margin-top: 8px;
	}
	.actions .btn {
		flex: 1 1 200px;
	}
	/* The top bar has the logo on desktop. */
	@media (min-width: 900px) {
		:global(.tabbar) ~ .oops header {
			display: none;
		}
		.body {
			align-items: flex-start;
		}
		.actions .btn {
			flex: 0 0 auto;
		}
	}
</style>
