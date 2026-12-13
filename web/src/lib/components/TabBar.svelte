<script lang="ts">
	import { page } from '$app/state';
	import { inbox } from '$lib/inbox.svelte';
	import { session } from '$lib/session.svelte';
	import Icon from './Icon.svelte';
	import Avatar from './Avatar.svelte';
	import CotinhaMark from './CotinhaMark.svelte';
	import Logo from './Logo.svelte';

	const path = $derived(page.url.pathname);
	// Room invites and Secret Santa invites both wait on the home page.
	const invites = $derived(inbox.invites.length + inbox.santaInvites.length);
</script>

<!-- On phones a tab bar at the bottom; from 900px wide a bar across the top, with the logo. -->
<nav class="tabbar" aria-label="Navegação">
	<div class="inner">
		<a class="brand" href="/" aria-label="Games Night, início"><Logo size={30} /></a>
		<a href="/" aria-current={path === '/' ? 'page' : undefined}>
			<span class="ico"><Icon name="home" />{#if invites}<span class="dot" aria-hidden="true"></span>{/if}</span>
			Início{#if invites}<span class="sr-only">, {invites} {invites === 1 ? 'convite' : 'convites'}</span>{/if}
		</a>
		<a href="/salas" aria-current={path === '/salas' ? 'page' : undefined}>
			<Icon name="rooms" />Salas
		</a>
		<a href="/cotinha" class="cotinha" aria-current={path === '/cotinha' ? 'page' : undefined}>
			<span class="mark"><CotinhaMark size={24} /></span>Cotinha
		</a>
		<a href="/amigos" aria-current={path === '/amigos' ? 'page' : undefined}>
			<span class="ico"
				><Icon name="friends" />{#if inbox.requests}<span class="count" aria-hidden="true">{inbox.requests}</span>{/if}</span
			>
			Amigos{#if inbox.requests}<span class="sr-only">, {inbox.requests} pedidos</span>{/if}
		</a>
		<a class="me" href="/perfil" aria-current={path === '/perfil' ? 'page' : undefined}>
			{#if session.me}<Avatar user={session.me} size={24} />{/if}Perfil
		</a>
	</div>
</nav>

<style>
	nav {
		position: fixed;
		left: 0;
		right: 0;
		bottom: 0;
		z-index: 20;
		background: rgba(20, 20, 20, 0.96);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
		border-top: 1px solid #262626;
		padding-bottom: var(--safe-bottom);
	}
	.inner {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
	}
	.brand {
		display: none;
	}
	a {
		height: 62px;
		color: var(--muted);
		text-decoration: none;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
		font-size: 11px;
		font-weight: 500;
	}
	a[aria-current='page'] {
		color: #fff;
		font-weight: 600;
	}
	/* Cotinha's own logo, dimmed like the other icons until its tab is open; then its lime. */
	.mark {
		display: flex;
		opacity: 0.7;
	}
	a.cotinha[aria-current='page'] {
		color: var(--cotinha);
	}
	a.cotinha[aria-current='page'] .mark {
		opacity: 1;
	}
	.ico {
		position: relative;
		display: flex;
	}
	.count {
		position: absolute;
		top: -4px;
		right: -10px;
		min-width: 18px;
		height: 18px;
		padding: 0 5px;
		border-radius: 9px;
		background: var(--brand);
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.dot {
		position: absolute;
		top: -2px;
		right: -4px;
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: var(--brand);
		border: 2px solid #141414;
	}
	@media (min-width: 900px) {
		nav {
			position: sticky;
			top: 0;
			bottom: auto;
			border-top: none;
			border-bottom: 1px solid #262626;
			padding-bottom: 0;
		}
		.inner {
			max-width: 1200px;
			height: 64px;
			margin: 0 auto;
			padding: 0 32px;
			display: flex;
			align-items: center;
			gap: 4px;
		}
		.brand {
			display: flex;
			height: 44px;
			margin-right: 24px;
			padding: 0;
		}
		a {
			flex-direction: row;
			height: 44px;
			padding: 0 14px;
			gap: 8px;
			font-size: 15px;
			border-radius: var(--radius);
			transition:
				color 0.15s ease,
				background-color 0.15s ease;
		}
		a:hover {
			color: #fff;
		}
		a[aria-current='page']:not(.brand) {
			background: var(--surface);
		}
		.me {
			margin-left: auto;
		}
	}
</style>
