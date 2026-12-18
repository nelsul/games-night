<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { accounts, api, ApiError, type Me } from '$lib/api';
	import { forgetCode, forgetNext } from '$lib/invite-links';
	import { session } from '$lib/session.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import PhotoPicker from '$lib/components/PhotoPicker.svelte';
	import HandleField from '$lib/components/HandleField.svelte';
	import { canVibrate, feel, haptic, saveFeel, sound, type Graphics } from '$lib/feel.svelte';
	import { isApp } from '$lib/native';
	import { myAchievements, recentlyUnlocked, type Achievements } from '$lib/history';
	import AchievementList from '$lib/components/AchievementList.svelte';
	import AchievementProgress from '$lib/components/AchievementProgress.svelte';

	// No vibration setting where nothing vibrates (a computer).
	const vibrates = canVibrate();

	const graphicsOptions: { value: Graphics; label: string }[] = [
		{ value: 'auto', label: 'Automático' },
		{ value: 'leve', label: 'Leves' },
		{ value: 'caprichado', label: 'Caprichados' }
	];

	let name = $state(session.me?.name ?? '');
	let handle = $state(session.me?.handle ?? '');
	let handleOk = $state(false);
	const handleChanged = $derived(handle !== (session.me?.handle ?? ''));
	const nameChanged = $derived(name.trim() !== (session.me?.name ?? ''));
	let error = $state('');
	let saved = $state(false);
	let busy = $state(false);

	// The achievements summary: how many, and the latest unlocked.
	let achievements = $state<Achievements | null>(null);
	const recent = $derived(achievements ? recentlyUnlocked(achievements.items, 3) : []);
	onMount(async () => {
		achievements = await myAchievements().catch(() => null);
	});

	async function save(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		saved = false;
		busy = true;
		try {
			// Name and @ belong to the account: the same in every nelsul.com app.
			await accounts.patch('/me', handleChanged ? { name, handle } : { name });
			session.me = await api.post<Me>('/me/sync');
			saved = true;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	async function removePhoto() {
		try {
			await accounts.del('/me/avatar');
			session.me = await api.post<Me>('/me/sync');
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	async function logout() {
		// In the app, first (while the session still works): no more pushes to this phone, and
		// the widgets and the lock screen forget this person.
		if (isApp()) await (await import('$lib/app-shell').catch(() => null))?.appSignOut();
		// Logs out of every nelsul.com app.
		await api.post('/session/forget').catch(() => {});
		await accounts.post('/auth/logout').catch(() => {});
		forgetNext();
		forgetCode();
		session.me = null;
		await goto('/entrar', { replaceState: true });
	}
</script>

<svelte:head><title>Perfil · Games Night</title></svelte:head>

<main class="page wide profile">
	<h1>Perfil</h1>
	<!-- One column on a phone; on desktop the account on the left, the rest on the right. -->
	<div class="account">
		<PhotoPicker />
		{#if session.me?.avatar_url}
			<button type="button" class="link" onclick={removePhoto}>Remover foto</button>
		{/if}
		<form onsubmit={save}>
			<div class="field">
				<label for="name">Nome</label>
				<input id="name" class="input" maxlength="24" required bind:value={name} oninput={() => (saved = false)} />
			</div>
			<HandleField bind:handle bind:ok={handleOk} current={session.me?.handle ?? ''} />
			<p class="muted email">{session.me?.email}</p>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<button class="btn btn-primary btn-block" disabled={busy || !name.trim() || (!nameChanged && !handleChanged) || (handleChanged && !handleOk)}>
				{saved ? 'Salvo' : 'Salvar'}
			</button>
		</form>
	</div>
	<div class="side">
		{#if achievements}
			<a class="achievements" href="/conquistas">
				<span class="ach-head">
					<span class="ach-icon" aria-hidden="true"><Icon name="trophy" size={22} /></span>
					<strong>Conquistas</strong>
					<span class="ach-more">Ver todas<Icon name="next" size={18} /></span>
				</span>
				<AchievementProgress unlocked={achievements.unlocked} total={achievements.total} />
				{#if recent.length}
					<AchievementList items={recent} showGame compact />
				{:else}
					<span class="muted ach-empty">Termine uma partida para ganhar a primeira.</span>
				{/if}
			</a>
		{/if}
		<section class="prefs" aria-labelledby="prefs-title">
			<h2 id="prefs-title">Nos jogos</h2>
			<label class="pref">
				<span><strong>Sons</strong><span class="muted">Efeitos sonoros dos jogos e do chat.</span></span>
				<input
					type="checkbox"
					role="switch"
					bind:checked={feel.sound}
					onchange={() => {
						saveFeel();
						if (feel.sound) sound('select');
					}}
				/>
			</label>
			{#if vibrates}
				<label class="pref">
					<span><strong>Vibração</strong><span class="muted">Ao tocar nos botões e nos momentos importantes.</span></span>
					<input
						type="checkbox"
						role="switch"
						bind:checked={feel.haptics}
						onchange={() => {
							saveFeel();
							if (feel.haptics) haptic('select');
						}}
					/>
				</label>
			{/if}
			<div class="pref graphics" role="radiogroup" aria-labelledby="graphics-title" aria-describedby="graphics-hint">
				<span>
					<strong id="graphics-title">Gráficos</strong>
					<span class="muted" id="graphics-hint">Caprichados são mais bonitos e gastam mais bateria. No automático, cada aparelho usa o que roda bem nele.</span>
				</span>
				<div class="choices">
					{#each graphicsOptions as o (o.value)}
						<label class:on={feel.graphics === o.value}>
							<input
								type="radio"
								name="graphics"
								value={o.value}
								bind:group={feel.graphics}
								onchange={() => {
									saveFeel();
									haptic('select');
								}}
							/>{o.label}
						</label>
					{/each}
				</div>
			</div>
		</section>

		<nav class="links" aria-label="Mais">
			<a href="/feedback">
				<Icon name="chat" size={20} /><span><strong>Feedback, bugs e ideias</strong><span class="muted">Conte o que achou ou sugira um jogo.</span></span><Icon name="next" size={18} />
			</a>
			{#if session.me?.is_admin}
				<a href="/admin/feedbacks">
					<Icon name="inbox" size={20} /><span><strong>Feedbacks recebidos</strong><span class="muted">Só admins veem.</span></span><Icon name="next" size={18} />
				</a>
				<a href="/admin/estatisticas">
					<Icon name="chart" size={20} /><span><strong>Estatísticas</strong><span class="muted">Salas, partidas e quem usou. Só admins veem.</span></span><Icon
						name="next"
						size={18}
					/>
				</a>
				<a href="/admin/jogos">
					<Icon name="wrench" size={20} /><span><strong>Jogos em manutenção</strong><span class="muted">Tire um jogo da mesa por um tempo. Só admins veem.</span></span><Icon
						name="next"
						size={18}
					/>
				</a>
			{/if}
		</nav>

		<button type="button" class="btn btn-ghost btn-block" onclick={logout}><Icon name="logout" size={20} />Sair</button>
	</div>
</main>

<style>
	.profile {
		display: flex;
		flex-direction: column;
		gap: 22px;
	}
	.account,
	.side {
		display: contents;
	}
	@media (min-width: 900px) {
		.profile {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			align-items: start;
			/* The page is at least as tall as the screen: rows stay at the top. */
			align-content: start;
			gap: 22px 48px;
		}
		.profile h1 {
			grid-column: 1 / -1;
		}
		.account,
		.side {
			display: flex;
			flex-direction: column;
			gap: 22px;
		}
	}
	h1 {
		margin: 8px 0 0;
		font-size: 28px;
	}
	form {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.email {
		margin: 0;
		font-size: 14px;
		word-break: break-all;
	}
	.achievements {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 12px;
		border-radius: var(--radius);
		background: var(--surface);
		color: #fff;
		text-decoration: none;
		--card: var(--surface-2);
	}
	.ach-head {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
	}
	.ach-head strong {
		flex: 1;
		font-size: 16px;
	}
	.ach-icon {
		width: 36px;
		height: 36px;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		background: rgba(227, 179, 65, 0.18);
		color: var(--gold);
	}
	.ach-more {
		display: flex;
		align-items: center;
		gap: 2px;
		font-size: 13px;
		color: var(--muted);
	}
	.ach-empty {
		font-size: 13px;
	}
	.prefs {
		display: flex;
		flex-direction: column;
		gap: 2px;
		background: var(--surface);
		border-radius: var(--radius);
		padding: 4px 12px;
	}
	.prefs h2 {
		margin: 8px 0 4px;
		font-size: 16px;
	}
	.pref {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 60px;
		cursor: pointer;
	}
	.pref > span {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.pref strong {
		font-size: 15px;
	}
	.pref input[type='checkbox'] {
		appearance: none;
		width: 52px;
		height: 32px;
		border-radius: 16px;
		background: #4d4d4d;
		position: relative;
		cursor: pointer;
		flex-shrink: 0;
		transition: background-color 0.15s;
	}
	.pref input[type='checkbox']::after {
		content: '';
		position: absolute;
		top: 3px;
		left: 3px;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		background: #fff;
		transition: transform 0.15s;
	}
	.pref input[type='checkbox']:checked {
		background: var(--brand);
	}
	.pref input[type='checkbox']:checked::after {
		transform: translateX(20px);
	}
	.graphics {
		flex-direction: column;
		align-items: stretch;
		gap: 10px;
		padding: 10px 0 12px;
		border-top: 1px solid var(--line);
		cursor: default;
	}
	.choices {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 4px;
		padding: 4px;
		border-radius: 12px;
		background: var(--bg);
	}
	.choices label {
		position: relative;
		min-height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		border-radius: 9px;
		font-size: 14px;
		color: var(--muted);
		cursor: pointer;
		transition:
			background-color 0.15s,
			color 0.15s;
	}
	.choices label.on {
		background: var(--line-strong);
		color: #fff;
		font-weight: 600;
	}
	.choices label:has(input:focus-visible) {
		outline: 2px solid var(--brand);
		outline-offset: 1px;
	}
	.choices input {
		position: absolute;
		opacity: 0;
		width: 1px;
		height: 1px;
		pointer-events: none;
	}
	.links {
		display: flex;
		flex-direction: column;
		background: var(--surface);
		border-radius: var(--radius);
		overflow: hidden;
	}
	.links a {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 60px;
		padding: 8px 12px;
		color: #fff;
		text-decoration: none;
	}
	.links a + a {
		border-top: 1px solid var(--line);
	}
	.links a > span {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.links strong {
		font-size: 15px;
	}
	.link {
		align-self: center;
		background: none;
		border: none;
		color: var(--muted);
		text-decoration: underline;
		min-height: 44px;
		margin-top: -12px;
		cursor: pointer;
	}
</style>
