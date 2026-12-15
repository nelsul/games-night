<script lang="ts">
	// A Vel Aster match: a tabletop RPG campaign told by a game master (a language model on
	// the server). Everything shown comes from the server's view; this file never decides a
	// rule. The stage plays the story; above it tick the threats the party knows of; below
	// it, each player writes what their character does, or votes where the party goes.
	import { onDestroy, onMount } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { feel, haptic, ms, saveFeel } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Icon from '$lib/components/Icon.svelte';
	import Title from './Title.svelte';
	import Palco from './Palco.svelte';
	import Criacao from './Criacao.svelte';
	import { createSound } from './audio';
	import { C, itemSrc, retratoSrc, testeDica, type Jogador, type MatchView } from './types';

	let {
		room,
		match,
		me,
		isHost,
		onroom,
		onchat,
		onleave,
		unread = 0
	}: {
		room: Room;
		match: MatchView;
		me: string;
		isHost: boolean;
		onroom: (r: Room) => void;
		onchat: () => void;
		onleave: () => void;
		unread?: number;
	} = $props();

	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])) as Record<string, RoomPlayer>);
	const nomeDe = (id: string) => (id === me ? 'você' : (people[id]?.name ?? 'Alguém').split(' ')[0]);

	// ---- sound: music on by default (it starts on the first tap), voices follow the hub's sound switch
	const som = createSound();
	let musica = $state(true);
	onMount(() => {
		try {
			musica = localStorage.getItem('velaster:musica') !== 'off';
		} catch {
			// keep the default
		}
		som.music = musica;
		som.voices = feel.sound;
		if (match.fase === 'criacao') som.play('titulo');
	});
	onDestroy(() => som.destroy());
	function alternarMusica() {
		musica = !musica;
		som.setMusic(musica);
		try {
			localStorage.setItem('velaster:musica', musica ? 'on' : 'off');
		} catch {
			// not remembered
		}
	}
	function alternarVozes() {
		feel.sound = !feel.sound;
		saveFeel();
		som.voices = feel.sound;
		if (feel.sound) som.grunt(C.npcs.maren.voz, 'sorriso');
	}

	// ---- actions
	let error = $state('');
	let busy = $state(false);
	async function send(action: Record<string, unknown>) {
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
			haptic('tap');
			return true;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			haptic('warning');
			return false;
		} finally {
			busy = false;
		}
	}
	// Ending the campaign is for good: it asks first, in a sheet that shows wherever the page
	// is scrolled to.
	let confirmar = $state(false);
	async function encerrar() {
		confirmar = false;
		await send({ type: 'encerrar' });
	}
	// The host ended it early: no epilogue to wait for, so the end shows at once (the stage
	// skips what it hadn't played yet).
	const encerrada = $derived(match.fase === 'fim' && !match.final);
	async function stop() {
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	const eu = $derived(match.jogadores.find((j) => j.alias === match.eu));
	const minhaFicha = $derived(eu?.ficha);
	const agiram = $derived(match.jogadores.filter((j) => j.agiu).length);

	// ---- what I do this round
	let texto = $state('');
	let atributo = $state('');
	let editando = $state(false);
	const podeAgir = $derived(match.fase === 'cena' && !!minhaFicha && (!match.minha || editando));
	async function agir(e: SubmitEvent) {
		e.preventDefault();
		if (texto.trim().length < 3) return;
		if (await send({ type: 'agir', texto: texto.trim(), atributo })) {
			editando = false;
			texto = '';
		}
	}
	function editar() {
		texto = match.minha?.passou ? '' : (match.minha?.texto ?? '');
		atributo = match.minha?.atributo ?? '';
		editando = true;
	}
	$effect(() => {
		// A new round clears the form.
		void match.rodada;
		editando = false;
	});

	// ---- the stage tells us when it's done playing
	let parado = $state(true);
	let palcoRef = $state<ReturnType<typeof Palco>>();

	// ---- panels
	let fichaAberta = $state<Jogador | null>(null);
	let diario = $state(false);

	const sinal = (n: number) => (n > 0 ? `+${n}` : n < 0 ? `−${-n}` : '0');
	const coracoes = (v: number) => (v > 0 ? '\u2665\uFE0E'.repeat(v) : v < 0 ? '✕'.repeat(-v) : '—');
	const personagem = (alias: string) => match.jogadores.find((j) => j.alias === alias)?.ficha?.nome ?? alias;
	const relogioNome = (id: string) => C.relogios.find((r) => r.id === id)?.nome ?? id;
	const votos = $derived(match.rumo ? Object.keys(match.rumo.votos).length : 0);
	// The vigor bars as of the beat on stage. A round's beats arrive with the sheets as they
	// ended up, but a bar only moves when the beat that tells why plays: each beat that
	// changes vigor carries the bar before it, so the first one still to play is the bar now.
	// Once the stage has caught up (or before it says where it is), the sheet's own.
	let vistoPalco = $state(Number.POSITIVE_INFINITY);
	const vigorAgora = $derived(
		Object.fromEntries(
			match.jogadores
				.filter((j) => j.ficha)
				.map((j) => {
					const b = (match.batidas ?? []).find((x) => (x.seq ?? 0) > vistoPalco && x.quem === j.alias && x.antes);
					return [j.alias, b?.antes ?? { vigor: j.ficha!.vigor, vigor_max: j.ficha!.vigor_max }] as const;
				})
		)
	);
	const vigorPct = (j: Jogador) => {
		const v = vigorAgora[j.alias];
		return v ? Math.round((100 * v.vigor) / v.vigor_max) : 0;
	};

	// On a computer: Esc closes a panel, and space, Enter or the right arrow move the story on
	// (unless you're typing or on a button, which take those keys themselves).
	function tecla(e: KeyboardEvent) {
		if (e.key === 'Escape' && (fichaAberta || diario || confirmar)) {
			fichaAberta = null;
			diario = false;
			confirmar = false;
			return;
		}
		if (parado || fichaAberta || diario || confirmar || e.metaKey || e.ctrlKey || e.altKey) return;
		const alvo = e.target as HTMLElement | null;
		if (alvo?.closest('input, textarea, select, button, a, [contenteditable]')) return;
		if (e.key === ' ' || e.key === 'Enter' || e.key === 'ArrowRight') {
			e.preventDefault();
			palcoRef?.avancar();
		}
	}
</script>

<svelte:window onkeydown={tecla} />

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Pixelify+Sans:wght@400;600&display=swap" />
</svelte:head>

<div class="vel" class:criacao={match.fase === 'criacao'}>
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={24} />
		<span class="bar-actions">
			<button class="pill" onclick={alternarMusica} aria-pressed={musica} aria-label={musica ? 'Desligar música' : 'Ligar música'}>
				<span class="nota" class:off={!musica}>♪</span>
			</button>
			<button class="pill" onclick={alternarVozes} aria-pressed={feel.sound} aria-label={feel.sound ? 'Desligar vozes e efeitos' : 'Ligar vozes e efeitos'}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	{#if match.fase === 'criacao'}
		<Criacao eu={match.eu} jogadores={match.jogadores} {nomeDe} {busy} onenviar={send} />
		{#if error}<p class="error" role="alert" transition:fade={{ duration: ms(150) }}>{error}</p>{/if}
	{:else}
		{#if match.titulo}
			<p class="cap">Capítulo {match.capitulo + 1}: {match.titulo}<span> · rodada {match.rodada}</span></p>
		{/if}
		{#if match.mundo?.relogios?.length}
			<!-- The threats tick where everyone can see them, like clocks on the table. -->
			<section class="ameacas" aria-label="Ameaças">
				{#each match.mundo.relogios as r (r.id)}
					<div class="relogio" class:cheio={r.disparou} role="img" aria-label="{relogioNome(r.id)}: {r.disparou ? 'aconteceu' : `${r.valor} de ${r.tamanho}`}">
						<span class="segs" aria-hidden="true">{#each { length: r.tamanho }, i (i)}<span class:on={r.disparou || i < r.valor}></span>{/each}</span>
						<small aria-hidden="true">{relogioNome(r.id)}</small>
					</div>
				{/each}
			</section>
		{/if}

		<div class="stage">
			<Palco
				bind:this={palcoRef}
				batidas={match.batidas ?? []}
				palco={match.palco}
				jogadores={match.jogadores}
				{som}
				chave="velaster:visto:{room.code}:{me}"
				{encerrada}
				onidle={(v) => (parado = v)}
				onvisto={(seq) => (vistoPalco = seq)}
			/>
		</div>

		<!-- The party -->
		<section class="grupo" aria-label="Grupo">
			{#each match.jogadores as j (j.alias)}
				{#if j.ficha}
					<button class="membro" class:eu={j.alias === match.eu} onclick={() => (fichaAberta = j)} aria-label="Ficha de {j.ficha.nome}">
						<img src={retratoSrc(j.ficha.retrato)} alt="" />
						<span class="nome">{j.ficha.nome}</span>
						<span class="barra" style="--p:{vigorPct(j)}%; --casa:{C.casas[j.ficha.casa]?.cor}"></span>
						{#if match.fase === 'cena'}<span class="ok" class:sim={j.agiu}>{j.agiu ? '✓' : '…'}</span>{/if}
					</button>
				{/if}
			{/each}
		</section>

		<!-- What happens now -->
		<div class="agora">
			{#if match.fase === 'fim' && (parado || encerrada)}
				<!-- Once the last beats (the epilogue) have played, or at once when the host ended it. -->
				<section class="fim" in:fly={{ y: 12, duration: ms(300) }}>
					<h2>{match.final ?? 'Fim da campanha'}</h2>
					<p class="muted">{match.final ? 'Um dos finais da Academia de Vel Aster. Outras escolhas levam a outros.' : 'A campanha foi encerrada.'} A história de vocês está no diário.</p>
					<button class="btn btn-ghost btn-block" onclick={() => (diario = true)}><Icon name="book" size={18} />Ler o diário</button>
					{#if isHost}<button class="btn btn-primary btn-block" onclick={stop}>Voltar ao lobby</button>{/if}
					<button class="btn btn-ghost btn-block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
				</section>
			{:else if !parado}
				<p class="dica"><span class="toque">Toque na caixa para avançar.</span><span class="clique">Clique na caixa ou aperte espaço para avançar.</span></p>
			{:else if match.fase === 'rumo' && match.rumo}
				<!-- A crossroads: everyone votes; a tie goes the host's way. -->
				<section class="rumo" in:fade={{ duration: ms(200) }}>
					<p class="gancho">Votem no caminho do grupo.</p>
					{#each match.rumo.opcoes as o (o.id)}
						{@const quem = Object.entries(match.rumo.votos)
							.filter(([, v]) => v === o.id)
							.map(([a]) => personagem(a))}
						<button class="caminho" class:on={match.rumo.votos[match.eu] === o.id} aria-pressed={match.rumo.votos[match.eu] === o.id} disabled={busy || !minhaFicha} onclick={() => send({ type: 'votar', rumo: o.id })}>
							<strong>{o.titulo}</strong>
							<span>{o.desc}</span>
							{#if quem.length}<span class="quem-votou">Votos: {quem.join(', ')}</span>{/if}
						</button>
					{/each}
					<p class="muted">{votos} de {match.jogadores.length} votaram.{#if match.rumo.votos[match.eu] && votos < match.jogadores.length} Dá para mudar o voto até todos votarem.{/if}</p>
					{#if isHost && votos > 0 && votos < match.jogadores.length}
						<button class="btn btn-ghost btn-block" disabled={busy} onclick={() => send({ type: 'resolver' })}>Decidir agora</button>
					{/if}
				</section>
			{:else if match.fase === 'mestre'}
				<p class="pensando" in:fade={{ duration: ms(200) }}>
					<span class="pena">{'\u2712\uFE0E'}</span> O mestre está narrando…{#if match.mestre.erro}<span class="small"> (tentando de novo)</span>{/if}
				</p>
			{:else if podeAgir}
				<form class="acao" onsubmit={agir} in:fade={{ duration: ms(200) }}>
					{#if match.gancho}<p class="gancho">{match.gancho}</p>{/if}
					{#if match.sugestoes?.length}
						<div class="ideias">
							{#each match.sugestoes as s (s)}<button type="button" class="ideia" onclick={() => (texto = s)}>{s}</button>{/each}
						</div>
					{/if}
					<label class="sr" for="vel-acao">O que {minhaFicha?.nome} faz?</label>
					<textarea id="vel-acao" bind:value={texto} maxlength="280" rows="3" placeholder="O que {minhaFicha?.nome} faz?"></textarea>
					<div class="attrs" role="radiogroup" aria-label="O que você testa" aria-describedby="vel-teste">
						<button type="button" role="radio" aria-checked={atributo === ''} class:on={atributo === ''} onclick={() => (atributo = '')}>Sem teste</button>
						{#each C.atributos as a (a.id)}
							<button type="button" role="radio" aria-checked={atributo === a.id} class:on={atributo === a.id} aria-label="{a.nome} {sinal(minhaFicha?.attrs[a.id] ?? 0)}: {a.desc}" onclick={() => (atributo = a.id)}>
								{a.nome} <b>{sinal(minhaFicha?.attrs[a.id] ?? 0)}</b>
							</button>
						{/each}
					</div>
					<!-- What the pick rolls and what each total gives, before anyone rolls. -->
					<p class="teste small muted" id="vel-teste">{testeDica(atributo, minhaFicha?.attrs[atributo] ?? 0)}</p>
					<div class="row">
						<button class="btn btn-ghost" type="button" disabled={busy} onclick={() => send({ type: 'passar' })}>Só observar</button>
						<button class="btn btn-primary grow" disabled={busy || texto.trim().length < 3}>Agir</button>
					</div>
				</form>
			{:else if match.fase === 'cena'}
				<section class="esperando">
					{#if match.minha}
						<p>
							{#if match.minha.passou}Você está só observando nesta rodada.{:else}Você: “{match.minha.texto}”{#if match.minha.atributo}
									<span class="small"> · {C.atributos.find((a) => a.id === match.minha?.atributo)?.nome}</span>{/if}{/if}
						</p>
						<button class="link" onclick={editar}>Mudar</button>
					{/if}
					<p class="muted">{agiram} de {match.jogadores.length} já agiram.</p>
					{#if isHost && agiram > 0 && agiram < match.jogadores.length}
						<button class="btn btn-ghost btn-block" disabled={busy} onclick={() => send({ type: 'resolver' })}>Chamar o mestre agora</button>
					{/if}
				</section>
			{/if}

			{#if error}<p class="error" role="alert" transition:fade={{ duration: ms(150) }}>{error}</p>{/if}
		</div>
	{/if}

	<!-- While the characters are made there's no story for a diary yet, but the host can
	     already end the campaign (one room per person: nobody stays stuck in it). -->
	{#if match.fase !== 'criacao' || isHost}
		<nav class="rodape">
			{#if match.fase !== 'criacao'}
				<button class="link" onclick={() => (diario = true)}><Icon name="book" size={16} />Diário</button>
				{#if match.mestre.reserva}<span class="small muted" title="O último trecho foi contado pelo narrador de reserva">narrador reserva</span>{/if}
			{/if}
			{#if isHost && match.fase !== 'fim'}
				<button class="link" onclick={() => (confirmar = true)}>Encerrar a campanha</button>
			{/if}
		</nav>
	{/if}
</div>

{#if fichaAberta?.ficha}
	{@const j = match.jogadores.find((x) => x.alias === fichaAberta?.alias) ?? fichaAberta}
	{@const f = j.ficha!}
	{@const vig = vigorAgora[j.alias] ?? f}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="veu" onclick={() => (fichaAberta = null)} transition:fade={{ duration: ms(150) }}>
		<div class="painel" role="dialog" aria-label="Ficha de {f.nome}" tabindex="-1" onclick={(e) => e.stopPropagation()}>
			<button class="fechar" onclick={() => (fichaAberta = null)} aria-label="Fechar"><Icon name="close" /></button>
			<div class="ficha-topo">
				<img src={retratoSrc(f.retrato)} alt="" />
				<div>
					<h3>{f.nome}</h3>
					<p class="muted">{C.classes.find((k) => k.id === f.classe)?.nome} da {C.casas[f.casa]?.nome} · {nomeDe(j.user_id)}</p>
					<p class="vig">Vigor {vig.vigor}/{vig.vigor_max}</p>
					{#if f.motivacao}
						<p class="motivo">{C.motivacoes.find((m) => m.id === f.motivacao)?.nome}{#if f.laco} · já conhecia {C.npcs[f.laco]?.nome}{/if}</p>
					{/if}
				</div>
			</div>
			<ul class="lista-attrs">
				{#each C.atributos as a (a.id)}<li><span>{a.nome}</span><b>{sinal(f.attrs[a.id] ?? 0)}</b><small>{a.desc}</small></li>{/each}
			</ul>
			<h4>Itens</h4>
			<ul class="inv">
				{#each f.itens ?? [] as it, i (i)}
					<li>
						<img src={itemSrc(it)} alt="" /><span>{C.itens[it]?.nome ?? it}</span>
						{#if j.alias === match.eu && match.fase === 'cena' && (C.itens[it]?.vigor ?? 0) > 0}
							<!-- Off while either bar is full, the one shown (as of the beat on stage) or the
							     server's: an open button would give away a blow the story hasn't told yet. -->
							<button class="link" disabled={busy || f.vigor >= f.vigor_max || vig.vigor >= vig.vigor_max} onclick={() => send({ type: 'usar', item: it })}>Usar (+{C.itens[it].vigor})</button>
						{/if}
					</li>
				{:else}<li class="muted">Nada.</li>{/each}
			</ul>
			{#if j.afinidades && Object.keys(j.afinidades).length}
				<h4>O que pensam dele(a)</h4>
				<ul class="afin">
					{#each Object.entries(j.afinidades) as [npc, v] (npc)}<li><span>{C.npcs[npc]?.nome}</span><b class:bom={v > 0}>{v > 0 ? '\u2665\uFE0E'.repeat(v) : '✕'.repeat(-v)}</b></li>{/each}
				</ul>
			{/if}
		</div>
	</div>
{/if}

{#if confirmar}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="veu" onclick={() => (confirmar = false)} transition:fade={{ duration: ms(150) }}>
		<div class="painel confirmar" role="alertdialog" aria-modal="true" aria-labelledby="vel-encerrar" aria-describedby="vel-encerrar-desc" tabindex="-1" onclick={(e) => e.stopPropagation()}>
			<h3 id="vel-encerrar">Encerrar a campanha?</h3>
			<p id="vel-encerrar-desc" class="muted">
				Ela acaba para todo mundo, sem um final, e não dá para continuar depois.{match.fase === 'criacao' ? '' : ' O diário guarda a história até aqui.'}
			</p>
			<div class="escolha">
				<button class="btn btn-perigo btn-block" disabled={busy} onclick={encerrar}>Encerrar a campanha</button>
				<button class="btn btn-ghost btn-block" {@attach (el) => el.focus()} onclick={() => (confirmar = false)}>Continuar jogando</button>
			</div>
		</div>
	</div>
{/if}

{#if diario}
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div class="veu" onclick={() => (diario = false)} transition:fade={{ duration: ms(150) }}>
		<div class="painel diario" role="dialog" aria-label="Diário" tabindex="-1" onclick={(e) => e.stopPropagation()}>
			<button class="fechar" onclick={() => (diario = false)} aria-label="Fechar"><Icon name="close" /></button>
			<h3>Diário</h3>
			<h4>O mundo</h4>
			<ul class="afin mundo">
				{#each match.mundo?.relogios ?? [] as r (r.id)}
					<li><span>{relogioNome(r.id)}</span><b class="neutro">{r.disparou ? 'aconteceu' : `${r.valor} de ${r.tamanho}`}</b></li>
				{/each}
				{#each C.faccoes as fac (fac.id)}
					{@const v = match.mundo?.reputacao?.[fac.id] ?? 0}
					<li><span>{fac.nome}</span><b class:bom={v > 0} class:neutro={v === 0} aria-label={v > 0 ? `confia ${v}` : v < 0 ? `desconfia ${-v}` : 'neutra'}>{coracoes(v)}</b></li>
				{/each}
			</ul>
			<h4>A história</h4>
			<ol>
				{#each match.batidas ?? [] as b (b.seq)}
					<li class={b.tipo}>
						{#if b.tipo === 'fala'}<b>{match.jogadores.find((j) => j.alias === b.quem)?.ficha?.nome ?? C.npcs[b.quem ?? '']?.nome}:</b> “{b.texto}”{:else}{b.texto}{/if}
					</li>
				{/each}
			</ol>
		</div>
	</div>
{/if}

<style>
	/* The game's own take on the hub buttons: gold for the main one. */
	.btn-primary {
		background: #f0cf7a;
		color: #2a1a10;
		font-family: 'Pixelify Sans', var(--sans);
		font-size: 17px;
	}
	.btn-ghost {
		background: transparent;
		border: 1px solid #3a3150;
		color: inherit;
	}
	/* Ending the campaign: a red that white text still reads on (4.8:1). */
	.btn-perigo {
		background: #c8453a;
		color: #fff;
		font-family: 'Pixelify Sans', var(--sans);
		font-size: 17px;
	}
	.vel {
		/* Quick taps on choices must not zoom the page (Safari's double-tap zoom). */
		touch-action: manipulation;
		--vel-bg: #14111d;
		--vel-panel: #1f1a2c;
		--vel-panel-on: #2c2440;
		--vel-line: #3a3150;
		--vel-text: #f3ecdf;
		--vel-muted: #b3a8c6;
		--vel-gold: #f0cf7a;
		min-height: 100dvh;
		padding: calc(4px + var(--safe-top)) 14px calc(24px + var(--safe-bottom));
		color: var(--vel-text);
		display: flex;
		flex-direction: column;
		gap: 12px;
		font-family: var(--sans);
		max-width: 640px;
		margin: 0 auto;
		/* Its own layer, so the sky below paints over the hub's background. */
		position: relative;
		z-index: 0;
	}
	/* The night sky fills the whole window, however wide the game is. */
	.vel::before {
		content: '';
		position: fixed;
		inset: 0;
		z-index: -1;
		background: radial-gradient(120% 40% at 50% 0%, #2a2140, var(--vel-bg) 70%), var(--vel-bg);
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 48px;
	}
	.bar a {
		color: inherit;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
	}
	.bar-actions {
		margin-left: auto;
		display: flex;
		gap: 6px;
	}
	.pill {
		position: relative;
		min-width: 44px;
		height: 40px;
		border-radius: 20px;
		border: 1px solid var(--vel-line);
		background: var(--vel-panel);
		color: inherit;
		display: grid;
		place-items: center;
		cursor: pointer;
	}
	.nota {
		font-size: 18px;
	}
	.nota.off {
		opacity: 0.35;
		text-decoration: line-through;
	}
	.badge {
		position: absolute;
		top: -4px;
		right: -4px;
		min-width: 18px;
		height: 18px;
		border-radius: 9px;
		background: #ff5a5a;
		color: #fff;
		font-size: 11px;
		display: grid;
		place-items: center;
	}
	.cap {
		margin: 0;
		font: 15px 'Pixelify Sans', monospace;
		color: var(--vel-gold);
	}
	.cap span {
		color: var(--vel-muted);
	}
	.grupo {
		display: flex;
		gap: 8px;
		overflow-x: auto;
		padding-bottom: 2px;
	}
	/* Five fit in a row: a card narrows (its picture too) rather than push the others out. */
	.membro {
		position: relative;
		flex: 1 1 64px;
		min-width: 0;
		max-width: 110px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 3px;
		padding: 6px 4px;
		border-radius: 8px;
		border: 1px solid var(--vel-line);
		background: var(--vel-panel);
		color: inherit;
		cursor: pointer;
	}
	.membro.eu {
		border-color: var(--vel-gold);
	}
	.membro img {
		width: 56px;
		max-width: 100%;
		height: 47px;
		image-rendering: pixelated;
		object-fit: cover;
		object-position: top;
		transform: scaleX(-1);
	}
	.membro .nome {
		font: 13px 'Pixelify Sans', monospace;
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.barra {
		width: 90%;
		height: 6px;
		background: #3a2a2a;
		border: 1px solid #000;
		position: relative;
	}
	.barra::after {
		content: '';
		position: absolute;
		inset: 0;
		width: var(--p);
		background: linear-gradient(#9aff9a, #3ab04a);
		transition: width 0.4s;
	}
	.ok {
		position: absolute;
		top: 2px;
		right: 5px;
		font-size: 12px;
		color: var(--vel-muted);
	}
	.ok.sim {
		color: #9affb0;
	}
	.dica .clique {
		display: none;
	}
	@media (hover: hover) and (pointer: fine) {
		.dica .toque {
			display: none;
		}
		.dica .clique {
			display: inline;
		}
	}
	.agora {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.dica,
	.pensando {
		margin: 0;
		text-align: center;
		color: var(--vel-muted);
		font: 15px 'Pixelify Sans', monospace;
	}
	.pena {
		display: inline-block;
		animation: escrever 1s ease-in-out infinite;
	}
	.acao {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	/* The round's question can run to a few lines: the text face, not the pixel one. */
	.gancho {
		margin: 0;
		font: 500 16px/1.45 var(--sans);
		color: var(--vel-gold);
	}
	.ideias {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.ideia {
		font: 13px var(--sans);
		padding: 6px 10px;
		border-radius: 14px;
		border: 1px dashed var(--vel-line);
		background: transparent;
		color: var(--vel-text);
		cursor: pointer;
	}
	textarea {
		font: 16px/1.4 var(--sans);
		padding: 12px;
		border-radius: 8px;
		border: 2px solid var(--vel-line);
		background: var(--vel-panel);
		color: var(--vel-text);
		resize: vertical;
	}
	.attrs {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.attrs button {
		font: 13px var(--sans);
		min-height: 36px;
		padding: 6px 10px;
		border-radius: 8px;
		border: 1px solid var(--vel-line);
		background: var(--vel-panel);
		color: var(--vel-text);
		cursor: pointer;
	}
	.attrs button.on {
		border-color: var(--vel-gold);
		background: var(--vel-panel-on);
		color: var(--vel-gold);
	}
	.teste {
		margin: 0;
		line-height: 1.4;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	/* The main button stays in reach on short phones, at the bottom of the screen. What scrolls
	   under it (the round's question, the attributes) fades out above it and never shows
	   through the buttons, the ghost one included. */
	.acao .row {
		position: sticky;
		bottom: 0;
		padding: 8px 0 calc(8px + var(--safe-bottom));
		background: var(--vel-bg);
	}
	.acao .row::before {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		bottom: 100%;
		height: 16px;
		background: linear-gradient(transparent, var(--vel-bg));
		pointer-events: none;
	}
	.grow {
		flex: 1;
	}
	.esperando {
		display: flex;
		flex-direction: column;
		gap: 8px;
		align-items: flex-start;
	}
	.esperando p {
		margin: 0;
	}
	.muted {
		color: var(--vel-muted);
	}
	.small {
		font-size: 13px;
	}
	.error {
		color: #ff9a9a;
		margin: 0;
	}
	.rodape {
		display: flex;
		align-items: center;
		gap: 14px;
		flex-wrap: wrap;
		margin-top: 4px;
	}
	.link {
		background: none;
		border: 0;
		color: var(--vel-muted);
		text-decoration: underline;
		cursor: pointer;
		font: 14px var(--sans);
		display: inline-flex;
		align-items: center;
		gap: 4px;
		min-height: 44px;
	}
	.fim {
		display: flex;
		flex-direction: column;
		gap: 10px;
		text-align: center;
	}
	.fim h2 {
		margin: 0;
		font: 26px 'Pixelify Sans', monospace;
		color: var(--vel-gold);
	}
	.sr {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
	}
	.veu {
		position: fixed;
		inset: 0;
		z-index: 30;
		background: rgba(0, 0, 0, 0.6);
		display: grid;
		place-items: end center;
	}
	.painel {
		position: relative;
		width: min(640px, 100%);
		max-height: 86dvh;
		overflow-y: auto;
		background: var(--vel-panel, #1f1a2c);
		color: var(--vel-text, #f3ecdf);
		border-radius: 14px 14px 0 0;
		padding: 18px 16px calc(20px + var(--safe-bottom));
	}
	.fechar {
		position: absolute;
		top: 8px;
		right: 8px;
		width: 44px;
		height: 44px;
		border: 0;
		background: none;
		color: inherit;
		cursor: pointer;
	}
	.ficha-topo {
		display: flex;
		gap: 12px;
		align-items: center;
	}
	.ficha-topo img {
		width: 120px;
		image-rendering: pixelated;
		transform: scaleX(-1);
	}
	.painel h3 {
		margin: 0;
		font: 22px 'Pixelify Sans', monospace;
	}
	.painel.confirmar p {
		margin: 8px 0 18px;
		line-height: 1.45;
	}
	.escolha {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.painel h4 {
		margin: 14px 0 6px;
		font: 16px 'Pixelify Sans', monospace;
		color: #f0cf7a;
	}
	.painel p {
		margin: 2px 0;
	}
	.vig {
		color: #9affb0;
	}
	.lista-attrs,
	.inv,
	.afin {
		list-style: none;
		padding: 0;
		margin: 10px 0 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.lista-attrs li {
		display: grid;
		grid-template-columns: 90px 36px 1fr;
		align-items: baseline;
		gap: 6px;
	}
	.lista-attrs small {
		color: #b3a8c6;
	}
	.inv li,
	.afin li {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.inv img {
		width: 32px;
		height: 32px;
		image-rendering: pixelated;
	}
	.afin b {
		color: #ff9a9a;
	}
	.afin b.bom {
		color: #ff8ab0;
	}
	.afin b.neutro {
		color: var(--vel-muted);
		font-weight: 400;
	}
	.mundo li {
		justify-content: space-between;
	}
	/* The hub's feedback button floats on the right edge: keep the values clear of it. */
	.mundo {
		padding-right: 48px;
	}
	.motivo {
		margin: 4px 0 0;
		font-size: 13px;
		color: var(--vel-gold);
	}
	.ameacas {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(96px, 1fr));
		gap: 10px;
	}
	.relogio {
		display: flex;
		flex-direction: column;
		gap: 4px;
		min-width: 0;
	}
	.relogio small {
		font-size: 11px;
		line-height: 1.2;
		color: var(--vel-muted);
	}
	.segs {
		display: flex;
		gap: 2px;
	}
	.segs span {
		flex: 1;
		height: 6px;
		border-radius: 1px;
		background: var(--vel-line);
	}
	.segs span.on {
		background: #e0604a;
	}
	.relogio.cheio small {
		color: #ff9a8a;
	}
	.rumo {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.caminho {
		text-align: left;
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 12px;
		border-radius: 8px;
		border: 2px solid var(--vel-line);
		background: var(--vel-panel);
		color: var(--vel-text);
		font: 14px/1.4 var(--sans);
		cursor: pointer;
	}
	.caminho strong {
		font: 17px 'Pixelify Sans', monospace;
	}
	.caminho span {
		color: var(--vel-muted);
	}
	.caminho .quem-votou {
		color: var(--vel-gold);
		font-size: 13px;
	}
	.caminho.on {
		border-color: var(--vel-gold);
		background: var(--vel-panel-on);
	}
	.diario ol {
		list-style: none;
		padding: 0;
		margin: 12px 0 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
		font-size: 15px;
		line-height: 1.45;
	}
	.diario .narracao,
	.diario .mudanca {
		color: #b3a8c6;
		font-style: italic;
	}
	.diario .capitulo {
		font: 17px 'Pixelify Sans', monospace;
		color: #f0cf7a;
		margin-top: 8px;
	}
	.diario .rolagem {
		color: #ffe28a;
		font-size: 14px;
	}
	/* A computer: the stage as big as the window's height allows, and everything about the
	   round in a column beside it that scrolls on its own, so nothing hides below the fold. */
	@media (min-width: 900px) {
		.vel {
			/* The stage is 3:2, under it a dialogue box, above it the bar: about 270 px in all. */
			--lado: 380px;
			--palco: calc((100dvh - 270px) * 1.5);
			max-width: min(1600px, calc(var(--palco) + var(--lado) + 80px));
			height: 100dvh;
			padding: calc(4px + var(--safe-top)) 24px 20px;
			display: grid;
			grid-template-columns: minmax(0, 1fr) var(--lado);
			grid-template-rows: auto auto auto auto minmax(0, 1fr) auto;
			grid-template-areas:
				'bar bar'
				'stage cap'
				'stage ameacas'
				'stage grupo'
				'stage agora'
				'stage rodape';
			column-gap: 28px;
			row-gap: 14px;
		}
		.bar {
			grid-area: bar;
		}
		.cap {
			grid-area: cap;
			font-size: 17px;
		}
		.ameacas {
			grid-area: ameacas;
		}
		.stage {
			grid-area: stage;
			align-self: start;
			min-width: 0;
			max-width: var(--palco);
			width: 100%;
			justify-self: end;
		}
		.grupo {
			grid-area: grupo;
			overflow: visible;
		}
		.agora {
			grid-area: agora;
			min-height: 0;
			overflow-y: auto;
			/* Room for focus rings and the scrollbar. */
			padding: 2px 6px 0 2px;
			margin: -2px -6px 0 -2px;
		}
		.rodape {
			grid-area: rodape;
			margin: 0;
		}
		/* A narrow computer: the stage is held by the width, so the threats and the party fill
		   the room left under it, and the column keeps to the round. */
		@media (max-width: 1199px) {
			.vel {
				--lado: 340px;
				/* Above the picture the bar; under it a four-line box, the threats, the party and
				   the footer's row: about 420 px in all with a little to spare. From 600 px wide the
				   box switches to its 20 px text (Palco's container query), 22 px taller, so the
				   stage stays under 600 px until the window also holds that box (444 px). Never
				   smaller than a small phone's stage: a window too short for that scrolls instead. */
				--palco: max(300px, min(599px, calc((100dvh - 420px) * 1.5)), calc((100dvh - 444px) * 1.5));
				/* The party's row never squeezes its cards: a beat too long for the window
				   scrolls the page instead. */
				grid-template-rows: auto auto auto auto minmax(auto, 1fr) auto;
				grid-template-areas:
					'bar bar'
					'stage cap'
					'stage agora'
					'ameacas agora'
					'grupo agora'
					'. rodape';
			}
		}
		/* Creating characters is a long form: Criacao lays it out in two columns itself. */
		.vel.criacao {
			display: flex;
			height: auto;
			max-width: 1180px;
		}
		.veu {
			place-items: center;
		}
		.painel {
			width: min(560px, 92vw);
			border-radius: 14px;
			padding: 22px 22px 24px;
		}
		.painel.diario {
			width: min(720px, 92vw);
		}
	}
	@keyframes escrever {
		50% {
			transform: translate(3px, -2px) rotate(-8deg);
		}
	}
</style>
