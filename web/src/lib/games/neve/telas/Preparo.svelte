<script lang="ts">
	// Choosing who goes: six neighbors, three places. Alone, one person takes all three.
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import Brasas from '../partes/Brasas.svelte';
	import CartaoItem from '../partes/CartaoItem.svelte';
	import Folha from '../partes/Folha.svelte';
	import { sfx } from '../audio/sfx';
	import { attrIcons, attrs, heroDef, heroes, levelName, levels } from '../dados';
	import { useJogo } from '../jogo.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	let open = $state('');
	const def = $derived(open ? heroDef(open) : null);
	const taken = $derived(new Map(v.heroes.map((h) => [h.id, h.owner])));
	const myTurn = $derived(v.picker === jogo.me);
	const own = $derived(v.heroes.filter((h) => h.owner === jogo.me).length);
	const full = $derived(v.heroes.length >= 3);
	const level = $derived(levels[v.difficulty]);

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

<div class="scroll">
	<p class="intro">Três vizinhos levam o badalo até o Sino, antes que a neve feche o caminho. <span class="nv-muted">{levelName[v.difficulty]}: neve no dia {level.snow + 1}, passo fecha no dia {level.close}, {level.candles} Velas.</span></p>
	<div class="grid">
		{#each heroes as h (h.id)}
			{@const owner = taken.get(h.id)}
			<button class="hero" class:taken={!!owner} onclick={() => look(h.id)} aria-label="{h.name}, {h.craft}{owner ? `, com ${jogo.person(owner)}` : ''}">
				<span class="fig"><Figura tipo="heroi" id={h.id} height="100%" /></span>
				<span class="info">
					<b>{h.name}</b><small>{h.craft}</small>
					<span class="nums"><span><Glifo nome="vigor" size={13} />{h.life}</span><span><Glifo nome="brasa" size={13} />{h.hearth}</span></span>
					<span class="keys">{#each h.keys as k (k)}<span><Glifo nome={attrIcons[k]} size={13} />{attrs[k]}</span>{/each}</span>
				</span>
				{#if owner}<span class="who">{jogo.person(owner)}</span>{/if}
			</button>
		{/each}
	</div>
</div>

<footer class="bar">
	<div class="places">
		{#each [0, 1, 2] as i (i)}
			{@const h = v.heroes[i]}
			{#if h}
				<button class="place" onclick={() => look(h.id)} aria-label="{heroDef(h.id).name}, com {jogo.person(h.owner)}"><Retrato id={h.id} size={42} ring={h.owner === jogo.me ? '#a8501f' : '#3b5a7a'} /><small>{jogo.person(h.owner)}</small></button>
			{:else}<span class="place"><span class="gap" class:next={i === v.heroes.length}></span><small>{i === v.heroes.length && v.picker ? jogo.person(v.picker) : ''}</small></span>{/if}
		{/each}
	</div>
	{#if full && jogo.host}
		<button class="nv-btn main" disabled={jogo.locked} onclick={() => jogo.act({ type: 'depart' })}>Pegar a estrada</button>
	{:else}
		<p class="state" role="status">{full ? 'Esperando o anfitrião abrir a estrada' : myTurn ? (own ? 'Escolha mais um herói' : 'Escolha um herói') : `Vez de ${jogo.waited(v.picker ?? '')} escolher`}</p>
	{/if}
</footer>

{#if def}
	{@const owner = taken.get(def.id)}
	<Folha title="{def.name}, {def.craft}" onclose={() => (open = '')}>
		<div class="sheet-top">
			<Figura tipo="heroi" id={def.id} height={170} />
			<div>
				<p>{def.about}</p>
				<p class="nv-muted">{def.age} anos · {def.life} de vida</p>
				<Brasas n={def.brasa} max={def.hearth} size={18} />
				<p class="nv-muted">Começa com {def.brasa} de {def.hearth} Brasas.</p>
			</div>
		</div>
		<dl class="attrs">
			{#each def.attr as n, i (i)}
				<div class:key={def.keys.includes(i)}><Glifo nome={attrIcons[i]} size={18} /><dt>{attrs[i]}</dt><dd>{n}</dd><i style="width: {n}%"></i></div>
			{/each}
		</dl>
		<section><h3>{def.skill.name}</h3><p>{def.skill.text} <span class="nv-muted">Uma vez por combate.</span></p></section>
		<section><h3>{def.passive[0]}</h3><p>{def.passive[1]}</p></section>
		<h3>Leva</h3>
		{#each [def.weapon, def.outfit, def.trinket, ...def.pack].filter(Boolean) as id (id)}<CartaoItem {id} slim />{/each}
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
	.scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 4px 14px 14px;
	}
	.intro {
		margin: 0 auto 12px;
		max-width: 860px;
		font-size: 14.5px;
		line-height: 1.4;
	}
	.grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 10px;
		max-width: 860px;
		margin: 0 auto;
	}
	.hero {
		position: relative;
		display: grid;
		grid-template-columns: 74px 1fr;
		gap: 4px;
		height: 142px;
		padding: 8px 6px 8px 4px;
		text-align: left;
		border: 1px solid var(--nv-line);
		border-radius: 14px;
		background: #fffaf0;
		overflow: hidden;
	}
	.hero.taken {
		background: #ece4d2;
	}
	.fig {
		height: 126px;
		display: grid;
		place-items: center;
	}
	.info {
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-width: 0;
		font-size: 12px;
	}
	.info b {
		font: 600 20px/1 var(--nv-serif);
	}
	.info small {
		color: var(--nv-ink-2);
		font-size: 12px;
		line-height: 1.15;
	}
	.nums {
		display: flex;
		gap: 8px;
		font-weight: 700;
		margin-top: 3px;
	}
	.nums span,
	.keys span {
		display: inline-flex;
		align-items: center;
		gap: 3px;
	}
	.keys {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.who {
		position: absolute;
		right: 6px;
		bottom: 6px;
		max-width: 90%;
		padding: 2px 8px;
		border-radius: 10px;
		background: var(--nv-ink);
		color: var(--nv-paper);
		font-size: 11.5px;
		font-weight: 600;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.bar {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 8px 14px calc(10px + var(--safe-bottom));
		border-top: 1px solid var(--nv-line);
		background: var(--nv-paper);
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
		font-size: 11.5px;
		color: var(--nv-ink-2);
		min-height: 14px;
		max-width: 88px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.gap {
		width: 42px;
		height: 42px;
		border-radius: 50%;
		border: 2px dashed var(--nv-line);
	}
	.gap.next {
		border-color: var(--nv-ember);
	}
	.state {
		margin-block: 0;
		min-height: 48px;
		display: grid;
		place-items: center;
		text-align: center;
		font-weight: 600;
	}
	.sheet-top {
		display: flex;
		gap: 14px;
		align-items: center;
	}
	.sheet-top p,
	section p {
		margin: 0 0 6px;
		font-size: 14.5px;
		line-height: 1.4;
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
		font-size: 14px;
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
		.grid {
			grid-template-columns: repeat(3, 1fr);
			gap: 16px;
		}
		.hero {
			height: 212px;
			grid-template-columns: 124px 1fr;
			padding: 12px 10px;
		}
		.fig {
			height: 186px;
		}
		.info {
			font-size: 14px;
			gap: 6px;
		}
		.info b {
			font-size: 25px;
		}
		.info small {
			font-size: 13.5px;
		}
	}
	@media (max-width: 359px) {
		.hero {
			grid-template-columns: 54px 1fr;
			padding-right: 4px;
		}
		.info,
		.info small {
			font-size: 11px;
		}
		.info b {
			font-size: 17px;
		}
	}
	@media (max-height: 460px) {
		.bar {
			flex-direction: row;
			align-items: center;
		}
	}
	@media (max-height: 620px) {
		/* The next row shows its head: there is more below. */
		.hero {
			height: 128px;
		}
		.fig {
			height: 112px;
		}
		.place small {
			display: none;
		}
	}
</style>
