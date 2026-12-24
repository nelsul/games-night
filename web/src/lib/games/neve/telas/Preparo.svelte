<script lang="ts">
	// Choosing who goes: ten travelers, three places. Alone, one person takes all three.
	import Cena from '../art/Cena.svelte';
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import Brasas from '../partes/Brasas.svelte';
	import CartaoItem from '../partes/CartaoItem.svelte';
	import Folha from '../partes/Folha.svelte';
	import { sfx } from '../audio/sfx';
	import { attrIcons, attrs, classes, classOf, heroDef, heroes, levelName, levels, peopleOf, typeName } from '../dados';
	import { arrows } from '../partes/teclas';
	import { useJogo } from '../jogo.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	let open = $state('');
	const def = $derived(open ? heroDef(open) : null);
	const taken = $derived(new Map(v.heroes.map((h) => [h.id, h.owner])));
	const myTurn = $derived(v.picker === jogo.me);
	const alone = $derived(jogo.room.players.length < 2);
	const own = $derived(v.heroes.filter((h) => h.owner === jogo.me).length);
	const full = $derived(v.heroes.length >= 3);
	const level = $derived(levels[v.difficulty]);
	/** Only one class, or everybody. */
	let only = $state('');
	const list = $derived(only ? heroes.filter((h) => h.class === only) : heroes);
	/** What the company still has nobody for, said once two are in. */
	const missing = $derived.by(() => {
		if (v.heroes.length < 2 || full) return '';
		const has = (...ids: string[]) => v.heroes.some((h) => ids.includes(heroDef(h.id).class));
		if (!has('tanque', 'cavaleiro')) return 'Falta alguém para a fileira da frente.';
		if (!has('curandeiro', 'bardo')) return 'Ninguém cura ainda.';
		return '';
	});

	function look(id: string) {
		open = id;
		sfx.tap();
	}
	async function choose() {
		// The host can choose for whoever's turn it is: their phone may be off.
		if (await jogo.act({ type: 'pick', hero: open, for: myTurn ? undefined : v.picker })) open = '';
	}
	async function back(id: string) {
		if (await jogo.act({ type: 'unpick', hero: id })) open = '';
	}
</script>

<div class="behind" aria-hidden="true"><Cena id="historia/ataque" /></div>
<div class="head">
	<p class="intro"><span class="tale">O gelo desce o vale. Três sobem para encontrar quem o manda.</span>{' '}<span>{levelName[v.difficulty]}: uns {level.days} dias até ele chegar aqui, {level.candles} Velas.</span></p>
	<div class="kinds" role="radiogroup" aria-label="Mostrar só uma classe" use:arrows>
		{#each [{ id: '', name: 'Todos' }, ...classes] as c (c.id)}<button role="radio" aria-checked={only === c.id} class:on={only === c.id} onclick={() => (only = c.id)}>{c.name}</button>{/each}
	</div>
</div>
<div class="scroll">
	<div class="grid">
		{#each list as h (h.id)}
			{@const owner = taken.get(h.id)}
			<button class="hero nv-plaque nv-paper" class:taken={!!owner} onclick={() => look(h.id)} aria-label="{h.name}, {h.craft}{owner ? `, com ${jogo.person(owner)}` : ''}">
				<span class="fig"><Figura tipo="heroi" id={h.id} height="100%" /></span>
				<span class="info nv-wood">
					<b>{h.name}</b><small>{h.craft}</small>
					<span class="nums"><span><Glifo nome="vida" size={14} />{h.life}</span><span><Glifo nome="brasa" size={14} />{h.hearth}</span>{#each h.keys as k (k)}<span class="key"><Glifo nome={attrIcons[k]} size={15} label={attrs[k]} /></span>{/each}</span>
				</span>
				{#if owner}<span class="who"><Glifo nome="certo" size={13} />{alone ? 'Vai' : jogo.person(owner)}</span>{/if}
			</button>
		{/each}
	</div>
</div>

<footer class="bar nv-wood">
	<div class="places">
		{#each [0, 1, 2] as i (i)}
			{@const h = v.heroes[i]}
			{#if h}
				<button class="place" onclick={() => look(h.id)} aria-label="{heroDef(h.id).name}, com {jogo.person(h.owner)}"><Retrato id={h.id} size={46} ring={h.owner === jogo.me ? '#c98f45' : '#6f93b8'} /><small>{alone ? heroDef(h.id).name : jogo.person(h.owner)}</small></button>
			{:else}<span class="place"><span class="gap" class:next={i === v.heroes.length}></span><small>{i === v.heroes.length && v.picker && !alone ? jogo.person(v.picker) : ''}</small></span>{/if}
		{/each}
	</div>
	{#if full && jogo.host}
		<button class="nv-btn main" disabled={jogo.locked} onclick={() => jogo.act({ type: 'depart' })}>Pegar a estrada</button>
	{:else}
		<p class="state" role="status">{missing ? `${missing} ` : ''}{full ? 'Esperando o anfitrião abrir a estrada' : myTurn ? (own ? 'Escolha mais um herói' : 'Escolha um herói') : `Vez de ${jogo.waited(v.picker ?? '')} escolher`}</p>
	{/if}
</footer>

{#if def}
	{@const owner = taken.get(def.id)}
	<Folha title="{def.name}, {def.craft}" onclose={() => (open = '')}>
		<div class="sheet-top">
			<Figura tipo="heroi" id={def.id} height={170} />
			<div>
				<p>{def.about}</p>
				<p class="nv-muted">{peopleOf(def.id).name}, {peopleOf(def.id).from.replace(/^de passagem$/, 'sempre de passagem')} · {def.age} anos · {def.life} de vida</p>
				<Brasas n={def.brasa} max={def.hearth} size={18} />
				<p class="nv-muted">Começa com {def.brasa} de {def.hearth} Brasas.</p>
			</div>
		</div>
		<dl class="attrs">
			{#each def.attr as n, i (i)}
				<div class:key={def.keys.includes(i)}><Glifo nome={attrIcons[i]} size={18} /><dt>{attrs[i]}</dt><dd>{n}</dd><i style="width: {n}%"></i></div>
			{/each}
		</dl>
		<section><h3>{classOf(def.id).name}: {classOf(def.id).skill.name}</h3><p>{classOf(def.id).skill.text} <span class="nv-muted">Uma vez por combate.</span></p></section>
		<section><h3>{classOf(def.id).passive[0]}</h3><p>{classOf(def.id).passive[1]}</p></section>
		<section><h3>{peopleOf(def.id).name}: {peopleOf(def.id).trait[0]}</h3><p>{peopleOf(def.id).trait[1]}</p></section>
		<p class="nv-muted">Armas do ofício: {classOf(def.id).types.map((t) => typeName[t].toLowerCase()).join(', ')}. Luta {classOf(def.id).front ? 'na fileira da frente' : 'na fileira de trás'}.</p>
		<h3>Leva</h3>
		{#each ([def.weapon, def.shield, def.outfit, ...def.pack].filter(Boolean) as string[]) as id (id)}<CartaoItem {id} slim />{/each}
		<blockquote>{def.line}</blockquote>
		{#snippet foot()}
			{#if owner}
				{#if owner === jogo.me || jogo.host}<button class="nv-btn" disabled={jogo.locked} onclick={() => back(def.id)}>Devolver {def.name}</button>{:else}<p class="state">{def.name} vai com {jogo.person(owner)}.</p>{/if}
			{:else}
				<button class="nv-btn" class:main={myTurn || full || !jogo.host} disabled={jogo.locked || !(myTurn || jogo.host) || full} onclick={choose}>{full ? 'A comitiva está completa' : myTurn ? `Escolher ${def.name}` : jogo.host ? `Escolher por ${jogo.person(v.picker ?? '')}` : `Vez de ${jogo.person(v.picker ?? '')}`}</button>
			{/if}
		{/snippet}
	</Folha>
{/if}

<style>
	.behind {
		position: absolute;
		inset: 0;
	}
	/* The day is about to begin: the land waits in the half light. */
	.behind::after {
		content: '';
		position: absolute;
		inset: 0;
		background: linear-gradient(rgba(29, 18, 13, 0.78), rgba(29, 18, 13, 0.42) 30%, rgba(29, 18, 13, 0.75));
	}
	/* What filters the list stays above it, clear of the buttons in the corners. */
	.head {
		position: relative;
		flex: none;
		padding: calc(var(--nv-top) + 8px) 12px 0;
	}
	.scroll {
		position: relative;
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 6px 12px 14px;
		mask: linear-gradient(transparent, #000 10px);
		display: flex;
		flex-direction: column;
	}
	.intro {
		margin: 0 auto 14px;
		max-width: 640px;
		font-size: 16px;
		line-height: 1.25;
		text-align: center;
		text-wrap: balance;
		color: #f6e9cd;
		text-shadow: 0 1px 3px #140c09;
	}
	.kinds {
		flex: none;
		display: flex;
		gap: 6px;
		margin: 0 -12px 12px;
		padding: 0 12px 2px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.kinds button {
		flex: none;
		min-height: 44px;
		padding: 0 14px;
		border: 1.5px solid #8a6533;
		border-radius: 22px;
		background: rgba(43, 31, 26, 0.82);
		color: #f6e9cd;
		font-size: 15.5px;
		font-weight: 700;
	}
	.kinds .on {
		border-color: #f1d08a;
		background: #6b4522;
		color: #ffe3a6;
	}
	.grid {
		flex: none;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		grid-auto-rows: 190px;
		gap: 12px 10px;
		width: 100%;
		max-width: 1120px;
		margin: 0 auto;
	}
	.hero {
		display: flex;
		flex-direction: column;
		min-width: 0;
		padding: 8px 4px 3px;
		transition: transform 0.15s;
	}
	.hero:active {
		transform: translateY(2px) scale(0.985);
	}
	.hero.taken {
		outline: 2.5px solid #ffc866;
		outline-offset: -1px;
	}
	.hero.taken .fig {
		filter: drop-shadow(0 0 7px #ffc866);
	}
	.fig {
		flex: 1;
		min-height: 0;
		height: 0;
		display: grid;
		place-items: end center;
		padding-bottom: 3px;
	}
	.info {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1px;
		margin: 0 -1px;
		padding: 4px 2px 6px;
		border-top: 2.5px solid #b98a42;
		border-radius: 0 0 6px 6px;
		text-align: center;
	}
	.info b {
		font: 700 22px/1 var(--nv-serif);
		text-shadow: 0 1.5px 0 #140c09;
	}
	.info small {
		color: var(--nv-ink-2);
		font-size: 14px;
		line-height: 1.1;
	}
	.nums {
		display: flex;
		align-items: center;
		gap: 6px;
		margin-top: 2px;
		font-size: 15px;
		font-weight: 800;
	}
	.nums span {
		display: inline-flex;
		align-items: center;
		gap: 2px;
	}
	.nums .key {
		color: #f1d08a;
	}
	.nums .key + .key {
		margin-left: -3px;
	}
	.who {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		position: absolute;
		left: 4px;
		top: 6px;
		max-width: 92%;
		padding: 1px 9px 2px;
		border-radius: 4px;
		background: #c4521f;
		box-shadow: 0 0 0 1.5px #f1d08a;
		color: #fff;
		font-size: 14px;
		font-weight: 700;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.bar {
		display: flex;
		flex-direction: column;
		position: relative;
		gap: 6px;
		padding: 12px 14px calc(10px + var(--safe-bottom));
		border-top: 3px solid #b98a42;
		box-shadow: inset 0 1.5px 0 #1a100c, 0 -4px 14px rgba(20, 12, 9, 0.45);
	}
	.bar > * {
		width: 100%;
		max-width: 480px;
		margin-inline: auto;
	}
	.places {
		display: flex;
		justify-content: center;
		gap: 26px;
	}
	.place {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		min-width: 60px;
		padding: 2px 0 0;
		border: 0;
		background: none;
	}
	.place small {
		font-size: 14px;
		color: var(--nv-ink-2);
		min-height: 17px;
		max-width: 88px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.gap {
		width: 48px;
		height: 48px;
		border-radius: 50%;
		border: 2px solid #8a6533;
		background: radial-gradient(circle at 50% 30%, #150d0a, #2b1f1a);
		box-shadow: inset 0 3px 6px #0c0705;
	}
	.gap.next {
		border-color: #ffe3a6;
		box-shadow: inset 0 3px 6px #0c0705, 0 0 12px 2px rgba(255, 190, 96, 0.6);
	}
	.state {
		margin-block: 0;
		min-height: 44px;
		display: grid;
		place-items: center;
		text-align: center;
		font: 700 23px/1.1 var(--nv-serif);
	}
	.sheet-top {
		display: flex;
		gap: 14px;
		align-items: center;
	}
	.sheet-top p,
	section p {
		margin: 0 0 6px;
		font-size: 16.5px;
		line-height: 1.35;
	}
	.attrs {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 6px 14px;
		margin: 0;
	}
	.attrs div {
		position: relative;
		display: flex;
		align-items: center;
		gap: 6px;
		padding-bottom: 6px;
		font-size: 16px;
	}
	.attrs .key {
		font-weight: 700;
	}
	.attrs i {
		position: absolute;
		left: 0;
		bottom: 0;
		height: 3px;
		border-radius: 2px;
		background: var(--nv-line);
	}
	.attrs .key i {
		background: var(--nv-ember);
	}
	dt {
		flex: 1;
	}
	dd {
		margin: 0;
		font-variant-numeric: tabular-nums;
	}
	h3 {
		margin: 0 0 2px;
		font: 600 18px/1.2 var(--nv-serif);
	}
	blockquote {
		margin: 0;
		padding-left: 12px;
		border-left: 2px solid var(--nv-bronze);
		font: italic 500 18px/1.3 var(--nv-serif);
	}
	@media (min-width: 900px) {
		.kinds {
			justify-content: center;
		}
		.grid {
			flex: 1;
			grid-template-columns: repeat(5, minmax(0, 1fr));
			grid-auto-rows: minmax(230px, 1fr);
			gap: 16px;
			max-height: 760px;
		}
		.info b {
			font-size: 27px;
		}
		.info small,
		.nums {
			font-size: 17px;
		}
		.nums {
			gap: 12px;
		}
	}
	@media (max-height: 460px) {
		.bar {
			flex-direction: row;
			align-items: center;
		}
	}
	@media (max-height: 620px) {
		/* As many as fit, and the main button always there. */
		.head {
			padding-top: calc(var(--nv-top) + 8px);
		}
		.scroll {
			padding: 6px 10px 8px;
		}
		.kinds {
			margin-bottom: 4px;
		}
		.intro,
		.info small {
			display: none;
		}
		.grid {
			grid-auto-rows: 146px;
			gap: 9px 8px;
		}
		.info b {
			font-size: 19px;
		}
		.bar {
			flex-direction: row;
			align-items: center;
			padding-top: 8px;
		}
		.places {
			flex: none;
			width: auto;
			gap: 4px;
		}
		.place {
			min-width: 50px;
		}
		.state {
			font-size: 19px;
		}
		.place small {
			display: none;
		}
	}
</style>
