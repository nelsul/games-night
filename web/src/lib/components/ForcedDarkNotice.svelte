<script lang="ts">
	// Chrome on Android can "apply dark theme to sites": it repaints light colors dark,
	// whatever the site says, when the phone reports a light preference. The site is
	// already dark, so the only things it changes are the light parts (cards, buttons),
	// and they come out wrong. No CSS can turn it off (color-scheme, even "only light",
	// is ignored in that case), so we detect it and tell the person how to turn it off.
	//
	// Detection is the one Chrome documents: the system color `canvas` on a light element
	// is white, unless the browser is darkening the page.
	import { onMount } from 'svelte';

	const KEY = 'gn.forcedDarkNotice';
	let show = $state(false);

	onMount(() => {
		try {
			if (localStorage.getItem(KEY)) return;
		} catch {
			// no storage (private window): show it every time, it's still useful
		}
		const probe = document.createElement('div');
		probe.style.cssText = 'display:none;background-color:canvas;color-scheme:light';
		document.body.append(probe);
		const bg = getComputedStyle(probe).backgroundColor;
		probe.remove();
		const darkened = bg !== 'rgb(255, 255, 255)' && bg !== '#ffffff' && bg !== 'white';
		show = darkened && !matchMedia('(prefers-color-scheme: dark)').matches;
	});

	function close() {
		show = false;
		try {
			localStorage.setItem(KEY, '1');
		} catch {
			// nothing to remember it in
		}
	}
</script>

{#if show}
	<div class="notice" role="status">
		<strong>O Chrome está mudando as cores do site</strong>
		<p>
			A opção de tema escuro para sites deixa cartas e botões com cores estranhas. O Games Night já é escuro, então pode desligar: no Chrome, menu
			<b>⋮</b> → <b>Configurações</b> → <b>Tema</b>, e desmarque <b>Aplicar tema escuro aos sites</b>.
		</p>
		<button onclick={close}>Entendi</button>
	</div>
{/if}

<style>
	.notice {
		position: fixed;
		left: 12px;
		right: 12px;
		top: calc(8px + var(--safe-top));
		z-index: 200;
		max-width: 520px;
		margin: 0 auto;
		padding: 14px 16px;
		border-radius: 14px;
		background: #000;
		border: 1px solid var(--line-strong);
		color: #fff;
		box-shadow: 0 10px 30px rgba(0, 0, 0, 0.5);
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	strong {
		font-size: 15px;
	}
	p {
		margin: 0;
		font-size: 13px;
		line-height: 1.4;
		color: #d9d9d9;
	}
	b {
		color: #fff;
	}
	button {
		align-self: flex-end;
		height: 36px;
		padding: 0 16px;
		border-radius: 999px;
		border: none;
		background: #fff;
		color: #000;
		font: inherit;
		font-weight: 700;
		cursor: pointer;
	}
</style>
