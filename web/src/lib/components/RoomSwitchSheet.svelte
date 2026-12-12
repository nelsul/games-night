<script lang="ts">
	// One room at a time: asked when someone already in a room creates or joins another
	// (enterRoom in lib/rooms.svelte.ts). Lives once, in the root layout.
	import { fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import { backToCurrentRoom, keepCurrentRoom, roomSwitch, switchRooms } from '$lib/rooms.svelte';
	import Icon from './Icon.svelte';
</script>

{#if roomSwitch.current}
	{@const c = roomSwitch.current}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && keepCurrentRoom()}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="switch-title"
			aria-describedby="switch-text"
			use:dialog={keepCurrentRoom}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="switch-title">Você está na sala {c.code} ({c.game.name}).</h2>
			{#if c.can_leave}
				<p id="switch-text">{roomSwitch.creating ? 'Sair dela e criar uma sala nova?' : 'Sair dela e entrar nesta?'}</p>
				{#if c.status === 'playing'}
					<p class="muted">Ninguém joga lá há mais de 1 hora: sair encerra aquela partida para todos.</p>
				{:else}
					<p class="muted">É uma sala por vez. Dá para voltar para a {c.code} com o código enquanto ela estiver aberta.</p>
				{/if}
				{#if roomSwitch.error}<p class="error" role="alert">{roomSwitch.error}</p>{/if}
				<button class="btn btn-danger btn-block" onclick={switchRooms} disabled={roomSwitch.busy}>
					<Icon name="door" size={18} />{roomSwitch.busy ? 'Trocando de sala…' : roomSwitch.creating ? 'Sair e criar' : 'Sair e entrar'}
				</button>
				<button class="btn btn-ghost btn-block" onclick={backToCurrentRoom} disabled={roomSwitch.busy}>Voltar para a sala {c.code}</button>
			{:else}
				<!-- Its match is being played: no way out but the host ending it. -->
				<p id="switch-text" class="error" role="alert">
					{roomSwitch.error || 'A partida de lá está rolando. Volte para ela ou peça para o host encerrar antes de entrar em outra sala.'}
				</p>
				<button class="btn btn-primary btn-block" onclick={backToCurrentRoom}>
					<Icon name="play" size={18} />Voltar para a sala {c.code}
				</button>
			{/if}
			<button class="btn btn-ghost btn-block quiet" onclick={keepCurrentRoom} disabled={roomSwitch.busy}>Cancelar</button>
		</div>
	</div>
{/if}

<style>
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 95;
		background: rgba(0, 0, 0, 0.75);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 560px;
		max-height: 92dvh;
		overflow-y: auto;
		overscroll-behavior: contain;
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
		line-height: 1.3;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.quiet {
		border-color: transparent;
		color: var(--muted);
	}
</style>
