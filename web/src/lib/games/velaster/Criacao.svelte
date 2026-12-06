<script lang="ts">
	// Character creation: a name, a house, a class (which sets the attributes, vigor and
	// starting items) and a portrait. The server checks everything again.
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
	const visuais = $derived(C.retratos_jogador.filter((r) => r.casa === casa));
	const ok = $derived(nome.trim().length >= 2 && !!casa && !!classe && visuais.some((v) => v.id === retrato));
	const sinal = (n: number) => (n > 0 ? `+${n}` : n < 0 ? `−${-n}` : '0');

	function enviar(e: SubmitEvent) {
		e.preventDefault();
		if (ok) onenviar({ type: 'personagem', nome: nome.trim(), casa, classe, retrato });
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
			<input id="vel-nome" bind:value={nome} maxlength="20" autocomplete="off" placeholder="Como você se chama?" />
		</label>

		<fieldset>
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

		<fieldset>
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

		<fieldset>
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

		<button class="btn btn-primary btn-block" disabled={!ok || busy}>Entrar na academia</button>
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
</style>
