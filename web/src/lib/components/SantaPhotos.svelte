<script lang="ts">
	// The exchange's photos and videos, from the group's album at Albums: send from the camera
	// or the gallery, watch them go up, and see everyone's in a grid. Shown from the exchange
	// day on (photos === 'open').
	import { onMount, untrack } from 'svelte';
	import { api, ApiError, type SantaMedia, type SantaMediaPage } from '$lib/api';
	import { addUploads, cancelUpload, groupUploads, removeUpload, retryUpload, uploads } from '$lib/santa-uploads.svelte';
	import Icon from './Icon.svelte';
	import SantaMediaViewer from './SantaMediaViewer.svelte';

	let { groupId, albumName }: { groupId: string; albumName: string } = $props();

	const REFRESH_MS = 20_000;

	let list = $state<SantaMedia[]>([]);
	let next = $state<string | null>(null);
	// "Ver mais" was used: the list runs past the newest page.
	let extended = false;
	let loaded = $state(false);
	let loadError = $state('');
	let loadingMore = $state(false);
	let viewing = $state<string | null>(null);
	let camera = $state<HTMLInputElement>();
	let gallery = $state<HTMLInputElement>();

	// Pages can overlap when the album changes between them.
	const items = $derived.by(() => {
		const seen = new Set<string>();
		return list.filter((m) => !seen.has(m.id) && !!seen.add(m.id));
	});

	const mine = $derived(groupUploads(groupId));
	const active = $derived(mine.find((u) => u.status === 'sending'));
	const waiting = $derived(mine.filter((u) => u.status === 'waiting').length);
	const failed = $derived(mine.filter((u) => u.status === 'failed').length);
	const sentCount = $derived(mine.filter((u) => u.status === 'done').length);
	const position = $derived(active ? mine.filter((u) => u.status !== 'failed').indexOf(active) + 1 : 0);
	const total = $derived(mine.filter((u) => u.status !== 'failed').length);
	const percent = $derived(active ? Math.round(active.progress * 100) : 0);
	// For screen readers: only the step changes, not every percent.
	const spoken = $derived(
		active ? `Enviando ${position} de ${total}` : waiting ? '' : sentCount ? `${sentCount === 1 ? '1 enviado' : `${sentCount} enviados`}` : ''
	);

	async function refresh() {
		try {
			const page = await api.get<SantaMediaPage>(`/secret-santas/${groupId}/media`);
			if (extended && page.next) {
				// Older pages are on screen: keep them under the fresh newest page.
				list = withNewest(list, page.items);
			} else {
				list = page.items;
				next = page.next;
				extended = false;
			}
			loadError = '';
		} catch (err) {
			// Keep what's on screen if a refresh fails; say why only when there's nothing.
			if (!loaded || !items.length) loadError = err instanceof ApiError ? err.message : 'Não deu para carregar as fotos.';
		} finally {
			loaded = true;
		}
	}

	// The fresh newest page, then the loaded items past the last one both share, so items
	// that new ones pushed off the newest page stay. Above that point, items the page no
	// longer has were deleted.
	function withNewest(current: SantaMedia[], newest: SantaMedia[]): SantaMedia[] {
		const at = new Map(current.map((m, i) => [m.id, i]));
		let cut = -1;
		for (let i = newest.length - 1; i >= 0 && cut < 0; i--) cut = at.get(newest[i].id) ?? -1;
		const fresh = new Set(newest.map((m) => m.id));
		return [...newest, ...current.slice(cut + 1).filter((m) => !fresh.has(m.id))];
	}

	async function more() {
		if (!next || loadingMore) return;
		loadingMore = true;
		const cursor = next;
		try {
			const page = await api.get<SantaMediaPage>(`/secret-santas/${groupId}/media?before=${encodeURIComponent(cursor)}`);
			if (next !== cursor) return; // a refresh started the list over: this page may not follow it
			list = [...list, ...page.items];
			next = page.next;
			extended = true;
		} catch {
			/* the button stays: try again */
		} finally {
			loadingMore = false;
		}
	}

	onMount(() => {
		refresh();
		const timer = setInterval(() => {
			if (!document.hidden) refresh();
		}, REFRESH_MS);
		const onVisible = () => {
			if (!document.hidden) refresh();
		};
		document.addEventListener('visibilitychange', onVisible);
		return () => {
			clearInterval(timer);
			document.removeEventListener('visibilitychange', onVisible);
		};
	});

	// Each file that finishes shows up in the grid.
	let seenSent = uploads.sent;
	$effect(() => {
		const n = uploads.sent;
		if (n !== seenSent) {
			seenSent = n;
			untrack(refresh);
		}
	});

	function picked(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const files = input.files ? [...input.files] : [];
		input.value = ''; // so picking the same file again still counts
		if (files.length) addUploads(groupId, files);
	}

	async function remove(m: SantaMedia) {
		try {
			await api.del(`/secret-santas/${groupId}/media/${m.id}`);
		} catch (err) {
			// Someone else already deleted it: just take it off the grid.
			if (!(err instanceof ApiError && err.status === 404)) throw err;
		}
		list = list.filter((x) => x.id !== m.id);
	}

	const thumb = (m: SantaMedia) => m.thumb_url || m.preview_url;

	function duration(s: number | null): string {
		if (s == null) return '';
		const t = Math.round(s);
		return `${Math.floor(t / 60)}:${String(t % 60).padStart(2, '0')}`;
	}

	function itemLabel(m: SantaMedia): string {
		const d = m.kind === 'video' && m.duration_s != null ? `, ${duration(m.duration_s)}` : '';
		return `${m.kind === 'video' ? 'Vídeo' : 'Foto'} de ${m.uploader.name}${d}`;
	}
</script>

<section class="photos" aria-labelledby="photos-title">
	<h2 id="photos-title" class="row-title">Fotos e vídeos da troca</h2>

	<div class="pick">
		<button class="btn btn-primary btn-block" onclick={() => camera?.click()}><Icon name="camera" size={20} />Tirar foto ou gravar</button>
		<button class="btn btn-secondary btn-block" onclick={() => gallery?.click()}><Icon name="image" size={20} />Escolher da galeria</button>
		<input bind:this={camera} type="file" accept="image/*,video/*" capture="environment" hidden aria-label="Tirar foto ou gravar" onchange={picked} />
		<input bind:this={gallery} type="file" accept="image/*,video/*" multiple hidden aria-label="Escolher da galeria" onchange={picked} />
	</div>

	{#if mine.length}
		<div class="queue">
			<p class="summary" aria-hidden="true">
				{#if active}
					Enviando {position} de {total} · {percent}%
				{:else if waiting}
					Preparando…
				{:else if sentCount}
					{sentCount === 1 ? '1 enviado' : `${sentCount} enviados`}{failed ? ` · ${failed} não ${failed === 1 ? 'foi' : 'foram'}` : ''}
				{:else if failed}
					{failed === 1 ? '1 não foi' : `${failed} não foram`}
				{/if}
			</p>
			<p class="sr-only" role="status">{spoken}</p>
			<ul>
				{#each mine as u (u.key)}
					<li class={u.status}>
						<span class="kind"><Icon name={u.video ? 'video' : 'image'} size={18} /></span>
						<span class="file">
							<span class="name">{u.name}</span>
							{#if u.status === 'failed'}
								<span class="error" role="alert">{u.error}</span>
							{:else}
								<span class="bar" aria-hidden="true"><span style="width: {Math.round(u.progress * 100)}%"></span></span>
								<span class="state">
									{u.status === 'waiting' ? 'Na fila' : u.status === 'done' ? 'Enviado' : `${Math.round(u.progress * 100)}%`}
								</span>
							{/if}
						</span>
						{#if u.status === 'failed'}
							<button class="icon-btn" onclick={() => retryUpload(u.key)} aria-label="Tentar enviar {u.name} de novo"><Icon name="rotate" size={20} /></button>
							<button class="icon-btn" onclick={() => removeUpload(u.key)} aria-label="Tirar {u.name} da lista"><Icon name="close" size={20} /></button>
						{:else if u.status === 'done'}
							<span class="icon-btn ok" aria-hidden="true"><Icon name="check" size={20} /></span>
						{:else}
							<button class="icon-btn" onclick={() => cancelUpload(u.key)} aria-label="Cancelar o envio de {u.name}"><Icon name="close" size={20} /></button>
						{/if}
					</li>
				{/each}
			</ul>
		</div>
	{/if}

	{#if loadError}
		<div class="problem">
			<p class="error" role="alert">{loadError}</p>
			<button class="btn btn-ghost" onclick={refresh}>Tentar de novo</button>
		</div>
	{:else if !loaded}
		<p class="muted">Carregando as fotos…</p>
	{:else if !items.length}
		<p class="muted">Ninguém mandou nada ainda. Comece você!</p>
	{:else}
		<ul class="grid">
			{#each items as m (m.id)}
				<li>
					<button class="tile" onclick={() => (viewing = m.id)} aria-label={itemLabel(m)}>
						{#if m.placeholder}<img class="ph" src={m.placeholder} alt="" />{/if}
						{#if thumb(m)}
							<img class="th" src={thumb(m)} alt="" loading="lazy" decoding="async" />
						{:else if !m.placeholder}
							<span class="empty" aria-hidden="true"><Icon name={m.kind === 'video' ? 'video' : 'image'} size={24} /></span>
						{/if}
						{#if m.kind === 'video'}
							<span class="play" aria-hidden="true"><Icon name="play" size={12} />{duration(m.duration_s)}</span>
						{/if}
					</button>
				</li>
			{/each}
		</ul>
		{#if next}
			<button class="btn btn-ghost btn-block" onclick={more} disabled={loadingMore}>{loadingMore ? 'Carregando…' : 'Ver mais'}</button>
		{/if}
	{/if}

	<p class="albums muted">Também no app Albums, no álbum {albumName}.</p>
</section>

{#if viewing}
	<SantaMediaViewer {items} bind:currentId={viewing} onclose={() => (viewing = null)} ondelete={remove} />
{/if}

<style>
	.photos {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.pick {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.queue {
		background: var(--surface);
		border-radius: var(--radius);
		padding: 10px 12px;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.summary {
		font-weight: 700;
		font-size: 15px;
	}
	.queue ul,
	.grid {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.queue li {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 48px;
	}
	.kind {
		color: var(--muted);
		display: flex;
	}
	.file {
		flex: 1;
		min-width: 0;
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
		gap: 4px 10px;
		font-size: 13px;
	}
	.name {
		grid-column: 1 / -1;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 14px;
	}
	.file .error {
		grid-column: 1 / -1;
		font-size: 13px;
	}
	.bar {
		height: 4px;
		border-radius: 2px;
		background: var(--line-strong);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		background: var(--brand);
		transition: width 0.2s linear;
	}
	.done .bar span {
		background: var(--ok);
	}
	.state {
		color: var(--muted);
		font-variant-numeric: tabular-nums;
		min-width: 50px;
		text-align: right;
	}
	.icon-btn {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border: none;
		background: none;
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.icon-btn.ok {
		color: var(--ok);
		cursor: default;
	}
	.problem {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 10px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 3px;
		border-radius: var(--radius);
		overflow: hidden;
	}
	.tile {
		position: relative;
		display: block;
		width: 100%;
		aspect-ratio: 1;
		padding: 0;
		border: none;
		background: var(--surface-2);
		overflow: hidden;
		cursor: pointer;
	}
	.tile:focus-visible {
		outline-offset: -3px;
	}
	.tile img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.ph {
		filter: blur(8px);
		transform: scale(1.15);
	}
	.empty {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: center;
		justify-content: center;
		color: var(--muted);
	}
	.play {
		position: absolute;
		left: 5px;
		bottom: 5px;
		display: inline-flex;
		align-items: center;
		gap: 3px;
		padding: 2px 6px;
		border-radius: 10px;
		background: rgba(0, 0, 0, 0.65);
		color: #fff;
		font-size: 11px;
		font-weight: 700;
	}
	.albums {
		font-size: 13px;
	}
</style>
