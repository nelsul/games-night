<script lang="ts">
	// Character creation: a name, a house, a class (which sets the attributes, vigor and
	// starting items), a ready-made look of that house, what drives the character and,
	// maybe, someone from the cast they already knew. The server checks everything again.
	import { reducedMotion } from '$lib/feel.svelte';
	import { C, ART, itemSrc, retratoSrc, type Jogador } from './types';

	let {
		eu,
		jogadores,
		nomeDe,
		busy,
		onenviar
	}: {
		eu: string;
		jogadores: Jogador[];
		nomeDe: (userId: string) => string;
		busy: boolean;
		onenviar: (a: Record<string, unknown>) => void;
	} = $props();

	const minha = $derived(jogadores.find((j) => j.alias === eu)?.ficha);
	let nome = $state('');
	let casa = $state('');
	let classe = $state('');
	let retrato = $state('');
	let motivacao = $state('');
	let laco = $state('');
	const visuais = $derived(C.retratos_jogador.filter((r) => r.casa === casa));
	// What's still missing, in the form's order: said above the button, and a tap on the
	// button goes to the first of them (the look only shows up once there's a house, halfway
	// down a long form, and is easy to miss).
	const faltam = $derived(
		[
			{ id: 'vel-nome', nome: 'nome', falta: nome.trim().length < 2 },
			{ id: 'vel-casa', nome: 'casa', falta: !casa },
			{ id: 'vel-classe', nome: 'classe', falta: !classe },
			{ id: 'vel-visual', nome: 'visual', falta: !visuais.some((v) => v.id === retrato) },
			{ id: 'vel-motivo', nome: 'o que move você', falta: !motivacao }
		].filter((c) => c.falta)
	);
	const ok = $derived(faltam.length === 0);
	const lista = (xs: string[]) => (xs.length > 1 ? `${xs.slice(0, -1).join(', ')} e ${xs[xs.length - 1]}` : xs[0]);
	const sinal = (n: number) => (n > 0 ? `+${n}` : n < 0 ? `−${-n}` : '0');

	function enviar(e: SubmitEvent) {
		e.preventDefault();
		if (busy) return;
		if (faltam.length) return irPara(faltam[0].id);
		onenviar({ type: 'personagem', nome: nome.trim(), casa, classe, retrato, motivacao, laco });
	}
	function irPara(id: string) {
		const campo = document.getElementById(id);
		if (!campo) return;
		campo.scrollIntoView({ behavior: reducedMotion ? 'auto' : 'smooth', block: 'center' });
		const alvo = campo instanceof HTMLInputElement ? campo : campo.querySelector<HTMLElement>('button, input');
		alvo?.focus({ preventScroll: true });
	}
</script>

{#if minha}
	<section class="espera">
		<img class="retrato" src={retratoSrc(minha.retrato)} alt="" />
		<h2>{minha.nome}</h2>
		<p class="muted">{C.classes.find((k) => k.id === minha.classe)?.nome} da {C.casas[minha.casa]?.nome}</p>
		<p>Esperando os outros criarem seus personagens…</p>
		<ul class="quem">
			{#each jogadores as j (j.alias)}
				<li class:pronto={!!j.ficha}>{nomeDe(j.user_id)} {j.ficha ? `· ${j.ficha.nome}` : '· criando…'}</li>
			{/each}
		</ul>
	</section>
{:else}
	<form class="criar" onsubmit={enviar}>
		<header>
			<img class="arte" src="{ART}/cenas/titulo.png" alt="" />
			<p class="premissa">{C.premissa}</p>
		</header>

		<label class="campo">
			<span>Nome do personagem</span>
			<!-- A character's name, not the person's: no contact autofill, no autocorrect on made-up
			     names, and a capital to start each word. -->
			<input
				id="vel-nome"
				name="personagem"
				bind:value={nome}
				maxlength="20"
				autocomplete="off"
				autocapitalize="words"
				autocorrect="off"
				spellcheck="false"
				placeholder="Ex.: Lira"
			/>
		</label>

		<fieldset id="vel-casa">
			<legend>Casa</legend>
			<div class="casas">
				{#each Object.entries(C.casas) as [id, c] (id)}
					<button type="button" class="casa" class:on={casa === id} style="--c:{c.cor}" aria-pressed={casa === id} onclick={() => ((casa = id), (retrato = ''))}>
						<strong>{c.nome}</strong>
						<em>“{c.lema}”</em>
						<span>{c.desc}</span>
					</button>
				{/each}
			</div>
		</fieldset>

		<fieldset id="vel-classe">
			<legend>Classe</legend>
			<div class="classes">
				{#each C.classes as k (k.id)}
					<button type="button" class="classe" class:on={classe === k.id} aria-pressed={classe === k.id} onclick={() => (classe = k.id)}>
						<span class="topo"><strong>{k.nome}</strong><span class="vigor">Vigor {k.vigor}</span></span>
						<span class="desc">{k.desc}</span>
						<span class="attrs">
							{#each C.atributos as a (a.id)}
								<span class="attr" class:alto={k.attrs[a.id] > 0} class:baixo={k.attrs[a.id] < 0}>{a.nome} {sinal(k.attrs[a.id])}</span>
							{/each}
						</span>
						<span class="itens">
							{#each k.itens as it (it)}<img src={itemSrc(it)} alt={C.itens[it]?.nome} title={C.itens[it]?.nome} />{/each}
						</span>
					</button>
				{/each}
			</div>
		</fieldset>

		<fieldset id="vel-visual">
			<legend>Visual</legend>
			{#if casa}
				<div class="retratos">
					{#each visuais as v, i (v.id)}
						<button type="button" class="opcao" class:on={retrato === v.id} aria-pressed={retrato === v.id} onclick={() => (retrato = v.id)} aria-label="Visual {i + 1} da {C.casas[casa].nome}">
							<img src={retratoSrc(v.id)} alt="" />
						</button>
					{/each}
				</div>
			{:else}
				<p class="muted">Escolha uma casa para ver os visuais com o uniforme dela.</p>
			{/if}
		</fieldset>

		<fieldset id="vel-motivo">
			<legend>O que move você</legend>
			<div class="motivos">
				{#each C.motivacoes as m (m.id)}
					<button type="button" class="motivo" class:on={motivacao === m.id} aria-pressed={motivacao === m.id} onclick={() => (motivacao = m.id)}>
						<strong>{m.nome}</strong>
						<span>{m.desc}</span>
					</button>
				{/each}
			</div>
			<p class="nota">O mestre usa isso para criar cenas que testem você, e o seu epílogo depende disso.</p>
		</fieldset>

		<fieldset>
			<legend>Alguém que você já conhecia</legend>
			<div class="lacos">
				<button type="button" class="laco" class:on={laco === ''} aria-pressed={laco === ''} onclick={() => (laco = '')}>
					<span class="ninguem" aria-hidden="true">?</span><span>Ninguém</span>
				</button>
				{#each C.lacos as id (id)}
					<button type="button" class="laco" class:on={laco === id} aria-pressed={laco === id} onclick={() => (laco = id)}>
						<img src={retratoSrc(id)} alt="" /><span>{C.npcs[id]?.nome}</span>
					</button>
				{/each}
			</div>
		</fieldset>

		<div class="entrar">
			{#if !ok}<p class="falta" id="vel-falta">{faltam.length > 1 ? 'Faltam' : 'Falta'}: {lista(faltam.map((c) => c.nome))}.</p>{/if}
			<button class="btn btn-primary btn-block" class:incompleto={!ok} aria-disabled={!ok} aria-describedby={ok ? undefined : 'vel-falta'} disabled={busy}>Entrar na academia</button>
		</div>
	</form>
{/if}

<style>
	/* The game's own take on the hub buttons: gold for the main one. */
	.btn-primary {
		background: #f0cf7a;
		color: #2a1a10;
		font-family: 'Pixelify Sans', var(--sans);
		font-size: 17px;
	}
	/* Not ready yet: it looks off (the gold dimmed on the night, solid, so nothing scrolling
	   under the sticky button shows through), but a tap still goes to what's missing. */
	.btn-primary.incompleto {
		background: #776747;
		color: #1d130b;
	}
	.entrar {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.falta {
		margin: 0;
		font-size: 14px;
		line-height: 1.4;
		color: var(--vel-muted);
		text-align: center;
	}
	.criar,
	.espera {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	header {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.arte {
		width: 100%;
		aspect-ratio: 3 / 2;
		object-fit: cover;
		image-rendering: pixelated;
		border: 3px solid #2a1a10;
		border-radius: 6px;
	}
	.premissa {
		margin: 0;
		color: var(--vel-muted);
		font-size: 15px;
		line-height: 1.5;
	}
	.campo {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.campo span,
	legend {
		font: 16px 'Pixelify Sans', monospace;
		color: var(--vel-gold);
		padding: 0;
		margin-bottom: 8px;
	}
	input {
		font: 17px var(--sans);
		padding: 12px 14px;
		border-radius: 8px;
		border: 2px solid var(--vel-line);
		background: var(--vel-panel);
		color: var(--vel-text);
	}
	fieldset {
		border: 0;
		padding: 0;
		margin: 0;
	}
	.casas,
	.classes {
		display: grid;
		gap: 8px;
	}
	.casa,
	.classe {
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
	.casa {
		border-left: 8px solid var(--c);
	}
	.casa strong,
	.classe strong {
		font: 17px 'Pixelify Sans', monospace;
	}
	.casa em {
		color: var(--vel-gold);
	}
	.casa span,
	.desc {
		color: var(--vel-muted);
	}
	.on {
		border-color: var(--vel-gold) !important;
		background: var(--vel-panel-on);
	}
	.casa.on {
		border-left-color: var(--c) !important;
	}
	.topo {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
	}
	.vigor {
		font-size: 13px;
		color: #9affb0;
	}
	.attrs {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
	}
	.attr {
		font-size: 12px;
		padding: 2px 6px;
		border-radius: 4px;
		background: rgba(255, 255, 255, 0.06);
	}
	.attr.alto {
		color: #b8ff9a;
	}
	.attr.baixo {
		color: #ff9a9a;
	}
	.itens {
		display: flex;
		gap: 6px;
	}
	.itens img {
		width: 28px;
		height: 28px;
		image-rendering: pixelated;
	}
	.motivos {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
		gap: 8px;
	}
	.motivo {
		text-align: left;
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 10px;
		border-radius: 8px;
		border: 2px solid var(--vel-line);
		background: var(--vel-panel);
		color: var(--vel-text);
		font: 13px/1.35 var(--sans);
		cursor: pointer;
	}
	.motivo strong {
		font: 15px 'Pixelify Sans', monospace;
	}
	.motivo span {
		color: var(--vel-muted);
	}
	.nota {
		margin: 8px 0 0;
		font-size: 13px;
		color: var(--vel-muted);
	}
	.lacos {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(72px, 1fr));
		gap: 8px;
	}
	.laco {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		padding: 6px 4px;
		border-radius: 8px;
		border: 2px solid var(--vel-line);
		background: var(--vel-panel);
		color: var(--vel-text);
		font: 13px var(--sans);
		cursor: pointer;
	}
	.laco img,
	.ninguem {
		width: 100%;
		aspect-ratio: 96 / 80;
		image-rendering: pixelated;
	}
	.ninguem {
		display: grid;
		place-items: center;
		font: 28px 'Pixelify Sans', monospace;
		color: var(--vel-muted);
	}
	.retratos {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
		gap: 8px;
	}
	.opcao {
		padding: 4px;
		border-radius: 8px;
		border: 2px solid var(--vel-line);
		background: var(--vel-panel);
		cursor: pointer;
	}
	.opcao img,
	.espera .retrato {
		width: 100%;
		aspect-ratio: 96 / 80;
		image-rendering: pixelated;
		display: block;
	}
	.espera {
		align-items: center;
		text-align: center;
		padding-top: 16px;
	}
	.espera .retrato {
		width: 192px;
		transform: scaleX(-1);
	}
	.espera h2 {
		margin: 0;
		font: 26px 'Pixelify Sans', monospace;
	}
	.muted {
		color: var(--vel-muted);
		margin: 0;
	}
	.quem {
		list-style: none;
		padding: 0;
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		color: var(--vel-muted);
	}
	.quem .pronto {
		color: var(--vel-text);
	}
	/* A computer: the academy and its premise stay in view on the left while the sheet fills
	   the right, each choice laid out in a row instead of a long column. */
	@media (min-width: 900px) {
		.criar {
			display: grid;
			grid-template-columns: minmax(0, 5fr) minmax(0, 7fr);
			column-gap: 36px;
			row-gap: 20px;
			align-items: start;
		}
		.criar > header {
			grid-column: 1;
			grid-row: 1 / span 8;
			position: sticky;
			top: 16px;
		}
		.criar > :not(header) {
			grid-column: 2;
		}
		.casas {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.classes {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.motivos {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.retratos {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.lacos {
			grid-template-columns: repeat(auto-fill, minmax(76px, 1fr));
		}
		/* The way in (and what it still needs) stays on screen while the sheet scrolls. */
		.criar > .entrar {
			position: sticky;
			bottom: 16px;
		}
		.entrar .btn-primary {
			box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
		}
		.falta {
			align-self: center;
			padding: 4px 12px;
			border-radius: 14px;
			background: var(--vel-bg);
		}
		.espera {
			max-width: 520px;
			margin: 32px auto 0;
		}
	}
</style>
