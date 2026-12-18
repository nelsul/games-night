<script lang="ts">
	import { page } from '$app/state';
	import { inbox } from '$lib/inbox.svelte';
	import { session } from '$lib/session.svelte';
	import { openTab, tabOf } from '$lib/tabs';
	import Icon from './Icon.svelte';
	import Avatar from './Avatar.svelte';
	import CotinhaMark from './CotinhaMark.svelte';
	import Logo from './Logo.svelte';

	// desktop: only the top bar, on pages that aren't tabs (a game's page, Conquistas…); phones
	// get no tab bar there, just the page's own way back.
	let { desktop = false }: { desktop?: boolean } = $props();

	const path = $derived(page.url.pathname);
	// The tab lit up: this page's, or the one the page was reached from (Conquistas: Perfil).
	const section = $derived(tabOf(path));
	// Invites to rooms, Secret Santa groups and retrospectives all wait on the home page.
	const invites = $derived(inbox.invites.length + inbox.santaInvites.length + inbox.retroInvites.length);

	const current = (href: string) => (path === href ? 'page' : undefined);
</script>

<!-- On phones a tab bar at the bottom; from 900px wide a bar across the top, with the logo. -->
<nav class="tabbar" class:desktop aria-label="Navegação">
	<div class="inner">
		<a class="brand" href="/" aria-label="Games Night, início" onclick={(e) => openTab(e, '/')}><Logo size={30} /></a>
		<a href="/" class:on={section === '/'} aria-current={current('/')} onclick={(e) => openTab(e, '/')}>
			<span class="ico"><Icon name="home" />{#if invites}<span class="dot" aria-hidden="true"></span>{/if}</span>
			Início{#if invites}<span class="sr-only">, {invites} {invites === 1 ? 'convite' : 'convites'}</span>{/if}
		</a>
		<a href="/salas" class:on={section === '/salas'} aria-current={current('/salas')} onclick={(e) => openTab(e, '/salas')}>
			<Icon name="rooms" />Salas
		</a>
		<a href="/cotinha" class="cotinha" class:on={section === '/cotinha'} aria-current={current('/cotinha')} onclick={(e) => openTab(e, '/cotinha')}>
			<span class="mark"><CotinhaMark size={24} /></span>Cotinha
		</a>
		<a href="/amigos" class:on={section === '/amigos'} aria-current={current('/amigos')} onclick={(e) => openTab(e, '/amigos')}>
			<span class="ico"
				><Icon name="friends" />{#if inbox.requests}<span class="count" aria-hidden="true">{inbox.requests}</span>{/if}</span
			>
			Amigos{#if inbox.requests}<span class="sr-only">, {inbox.requests} pedidos</span>{/if}
		</a>
		<a class="me" href="/perfil" class:on={section === '/perfil'} aria-current={current('/perfil')} onclick={(e) => openTab(e, '/perfil')}>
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
	a.on {
		color: #fff;
		font-weight: 600;
	}
	/* Cotinha's own logo, dimmed like the other icons until its tab is open; then its lime. */
	.mark {
		display: flex;
		opacity: 0.7;
	}
	a.cotinha.on {
		color: var(--cotinha);
	}
	a.cotinha.on .mark {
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
	/* On a phone the bar makes way for the keyboard: it would ride on top of it, taking room
	   from the field being typed in (Android shrinks the page for the keyboard). */
	@media (max-width: 899px) and (pointer: coarse) {
		:global(body:has(:is(input:not([type='checkbox'], [type='radio'], [type='range'], [type='button'], [type='submit'], [type='file']), textarea, [contenteditable='true']):focus))
			nav {
			display: none;
		}
	}
	@media (max-width: 899px) {
		nav.desktop {
			display: none;
		}
	}
	@media (min-width: 900px) {
		/* Below the status bar when a phone in landscape is this wide (the app). */
		nav {
			position: sticky;
			top: 0;
			bottom: auto;
			border-top: none;
			border-bottom: 1px solid #262626;
			padding: var(--safe-top) var(--safe-right) 0 var(--safe-left);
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
		a.on:not(.brand) {
			background: var(--surface);
		}
		.me {
			margin-left: auto;
		}
	}
	@media (min-width: 900px) and (hover: hover) and (pointer: fine) {
		a:hover {
			color: #fff;
		}
	}
</style>
