<script lang="ts">
	// One room at a time: asked when someone already in a room creates or joins another
	// (enterRoom in lib/rooms.svelte.ts). Lives once, in the root layout. Someone in several rooms
	// from before the rule hears that switching leaves all of them, by code. The host of a match
	// being played there can end it from here; anyone else waits for the host.
	import { fade, fly } from 'svelte/transition';
	import { afterNavigate } from '$app/navigation';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import {
		backToCurrentRoom,
		codeList,
		endMatchAndSwitch,
		keepCurrentRoom,
		pageChanged,
		roomSwitch,
		staleWarning,
		switchRooms
	} from '$lib/rooms.svelte';
	import Icon from './Icon.svelte';

	// The question belongs to the page that asked: leaving that page drops it.
	afterNavigate(pageChanged);
</script>

{#if roomSwitch.current}
	{@const c = roomSwitch.current}
	{@const all = [c, ...roomSwitch.others]}
	{@const warning = staleWarning(all)}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && keepCurrentRoom()} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="switch-title"
			aria-describedby="switch-text"
			use:dialog={keepCurrentRoom}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="switch-title">
				{#if all.length > 1}Você está em {all.length} salas.{:else}Você está na sala {c.code} ({c.game.name}).{/if}
			</h2>
			{#if all.length > 1}<p class="muted codes">{codeList(all)}</p>{/if}
			{#if c.can_leave}
				<p id="switch-text">
					{all.length > 1 ? 'Sair de todas' : 'Sair dela'} e {roomSwitch.creating ? 'criar uma sala nova' : 'entrar nesta'}?
				</p>
				{#if warning}
					<p class="muted">{warning}</p>
				{:else if all.length > 1}
					<p class="muted">Agora é uma sala por vez. Dá para voltar para cada uma com o código enquanto ela estiver aberta.</p>
				{:else}
					<p class="muted">É uma sala por vez. Dá para voltar para a {c.code} com o código enquanto ela estiver aberta.</p>
				{/if}
				{#if roomSwitch.error}<p class="error" role="alert">{roomSwitch.error}</p>{/if}
				<button class="btn btn-danger btn-block" onclick={switchRooms} disabled={roomSwitch.busy}>
					<Icon name="door" size={18} />{roomSwitch.busy
						? 'Trocando de sala…'
						: `${all.length > 1 ? 'Sair de todas' : 'Sair'} e ${roomSwitch.creating ? 'criar' : 'entrar'}`}
				</button>
				<button class="btn btn-ghost btn-block" onclick={backToCurrentRoom} disabled={roomSwitch.busy}>Voltar para a sala {c.code}</button>
			{:else if c.is_host}
				<!-- Its match is being played, and it's theirs: ending it is the way out. -->
				<p id="switch-text" class="error" role="alert">
					{roomSwitch.error || `A partida na sala ${c.code} está rolando, e você é o host. Encerre a partida antes de entrar em outra sala.`}
				</p>
				<p class="muted">Encerrar acaba a partida para todo mundo na sala {c.code}.</p>
				<button class="btn btn-danger btn-block" onclick={endMatchAndSwitch} disabled={roomSwitch.busy}>
					<Icon name="door" size={18} />{roomSwitch.busy
						? 'Encerrando…'
						: `Encerrar a partida${all.length > 1 ? ', sair de todas' : ''} e ${roomSwitch.creating ? 'criar' : 'entrar'}`}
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
	.codes {
		margin-top: -6px;
		font-size: 13px;
		line-height: 1.5;
	}
	.quiet {
		border-color: transparent;
		color: var(--muted);
	}
	/* On desktop the sheet becomes a dialog in the middle of the screen. */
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
