<script lang="ts">
	// A full-screen look at the exchange's photos and videos: swipe or use the arrows, Esc
	// closes. Follows an item by id, so the album refreshing underneath doesn't jump it.
	import { fade, fly } from 'svelte/transition';
	import { ApiError, type SantaMedia } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import Icon from './Icon.svelte';

	let {
		items,
		currentId = $bindable(),
		onclose,
		ondelete
	}: {
		items: SantaMedia[];
		currentId: string;
		onclose: () => void;
		/** Deletes the item at Albums; throws an ApiError to show its message. */
		ondelete: (item: SantaMedia) => Promise<void>;
	} = $props();

	const index = $derived(items.findIndex((m) => m.id === currentId));
	const item = $derived(index >= 0 ? items[index] : undefined);
	const photoSrc = $derived(item ? item.display_url || item.preview_url || item.thumb_url || item.url : '');
	const videoSrc = $derived(item?.kind === 'video' ? item.video_url || item.url : '');
	const poster = $derived(item ? item.poster_url || item.preview_url || item.thumb_url : '');
	const what = $derived(item?.kind === 'video' ? 'vídeo' : 'foto');

	let confirming = $state(false);
	let deleting = $state(false);
	let error = $state('');

	// Gone (deleted here or by someone else): show the one that took its place, or close
	// when nothing is left.
	let lastIndex = 0;
	$effect(() => {
		if (index >= 0) lastIndex = index;
		else if (items.length) currentId = items[Math.min(lastIndex, items.length - 1)].id;
		else onclose();
	});

	function go(d: number) {
		if (items.length < 2 || index < 0) return;
		currentId = items[(index + d + items.length) % items.length].id;
		confirming = false;
		error = '';
	}

	let startX: number | null = null;
	function down(e: PointerEvent) {
		// Dragging along a video's controls (the scrubber) isn't a swipe.
		startX = (e.target as Element).closest('video') ? null : e.clientX;
	}
	function up(e: PointerEvent) {
		if (startX === null) return;
		const dx = e.clientX - startX;
		startX = null;
		if (Math.abs(dx) > 40) go(dx < 0 ? 1 : -1);
	}

	function onKey(e: KeyboardEvent) {
		// Arrows on a focused video seek it instead.
		if (confirming || (e.target instanceof Element && e.target.closest('video'))) return;
		if (e.key === 'ArrowRight') go(1);
		else if (e.key === 'ArrowLeft') go(-1);
	}

	async function remove() {
		if (!item) return;
		error = '';
		deleting = true;
		try {
			await ondelete(item);
			confirming = false;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Não deu para apagar. Tente de novo.';
		} finally {
			deleting = false;
		}
	}
</script>

<svelte:window onkeydown={onKey} />

{#if item}
	<div
		class="viewer"
		role="dialog"
		aria-modal="true"
		aria-label="Fotos e vídeos da troca"
		transition:fade={{ duration: ms(160) }}
		use:dialog={() => (confirming ? (confirming = false) : onclose())}
	>
		<div class="top">
			{#if item.can_delete}
				<button class="btn btn-ghost trash" onclick={() => (confirming = true)}><Icon name="trash" size={18} />Apagar</button>
			{:else}
				<span></span>
			{/if}
			<button class="round" onclick={onclose} aria-label="Fechar"><Icon name="close" size={22} /></button>
		</div>

		<div class="stage" onpointerdown={down} onpointerup={up} role="presentation">
			{#key item.id}
				{#if item.kind === 'video' && videoSrc}
					<!-- svelte-ignore a11y_media_has_caption -->
					<video src={videoSrc} poster={poster || undefined} controls playsinline preload="metadata" in:fade={{ duration: ms(140) }}></video>
				{:else if photoSrc || poster || item.placeholder}
					<img
						src={photoSrc || poster || item.placeholder}
						alt="{item.kind === 'video' ? 'Vídeo' : 'Foto'} de {item.uploader.name}"
						class:blur={!photoSrc && !poster}
						draggable="false"
						in:fade={{ duration: ms(140) }}
					/>
				{:else}
					<p class="muted">Ainda processando.</p>
				{/if}
			{/key}
			{#if item.kind === 'video' && !videoSrc}
				<p class="note">O vídeo ainda está chegando. Já já dá para ver.</p>
			{/if}
		</div>

		<div class="bar">
			<button class="round" onclick={() => go(-1)} aria-label="Anterior" disabled={items.length < 2}><Icon name="back" size={22} /></button>
			<p>
				<span>Por {item.uploader.name}</span>
				<span class="count">{index + 1} de {items.length}</span>
			</p>
			<button class="round" onclick={() => go(1)} aria-label="Próximo" disabled={items.length < 2}><Icon name="next" size={22} /></button>
		</div>

		{#if confirming}
			<div
				class="confirm"
				role="alertdialog"
				aria-modal="true"
				aria-labelledby="del-title"
				aria-describedby="del-text"
				use:dialog={() => (confirming = false)}
				transition:fly={{ y: 40, duration: ms(220) }}
			>
				<h2 id="del-title">Apagar {item.kind === 'video' ? 'este vídeo' : 'esta foto'}?</h2>
				<p id="del-text" class="muted">Some do álbum para todo mundo, também no app Albums.</p>
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<button class="btn btn-danger btn-block" onclick={remove} disabled={deleting}>{deleting ? 'Apagando…' : `Apagar ${what}`}</button>
				<button class="btn btn-ghost btn-block" onclick={() => (confirming = false)}>Cancelar</button>
			</div>
		{/if}
	</div>
{/if}

<style>
	.viewer {
		position: fixed;
		inset: 0;
		z-index: 90;
		background: #000;
		display: flex;
		flex-direction: column;
		padding: calc(12px + var(--safe-top)) 12px calc(12px + var(--safe-bottom));
	}
	.viewer:focus {
		outline: none;
	}
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.round {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border: none;
		background: rgba(255, 255, 255, 0.1);
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		color: #fff;
	}
	.round:disabled {
		opacity: 0.3;
	}
	.trash {
		height: 44px;
		font-size: 14px;
		padding: 0 14px;
	}
	.stage {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 10px;
		padding: 10px 0;
		touch-action: pan-y;
		user-select: none;
	}
	img,
	video {
		max-width: 100%;
		max-height: 100%;
		min-height: 0;
		object-fit: contain;
		border-radius: 8px;
	}
	video {
		width: 100%;
		background: #000;
	}
	.blur {
		width: 100%;
		filter: blur(12px);
	}
	.note {
		margin: 0;
		font-size: 14px;
		color: var(--muted);
		text-align: center;
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.bar p {
		flex: 1;
		min-width: 0;
		margin: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		text-align: center;
		font-size: 14px;
		color: #fff;
	}
	.bar p span {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.count {
		font-size: 12px;
		color: var(--muted);
	}
	.confirm {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		background: var(--surface);
		border-radius: 16px 16px 0 0;
		padding: 24px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.confirm:focus {
		outline: none;
	}
	.confirm h2 {
		margin: 0;
		font-size: 20px;
	}
	.confirm p {
		margin: 0;
		line-height: 1.45;
	}
	.btn-danger {
		background: var(--brand);
		color: #fff;
	}
</style>
