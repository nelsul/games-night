<script lang="ts">
	// Face to face with a group: who they are, who would fight, and three ways to go.
	import Cena from '../art/Cena.svelte';
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { heroName, item, join } from '../dados';
	import { pintada } from '../art/pintadas';
	import { useJogo } from '../jogo.svelte';
	import Tempo from '../mapa/Tempo.svelte';
	import { sizeOf } from '../partes/palco';
	import PorOutro from '../partes/PorOutro.svelte';
	import Vida from '../partes/Vida.svelte';

	const jogo = useJogo();
	const m = $derived(jogo.v.meeting!);
	const mine = $derived(jogo.can(m.hero));
	const hero = $derived(jogo.hero(m.hero));
	const away = $derived(jogo.v.heroes.filter((h) => !m.with.includes(h.id)));
	// Everyone at their own size, as in the fight, filling the picture's height or its width.
	const sizes = $derived(m.foes.map((f) => Math.min(1.35, sizeOf(f.def))));
	const wide = $derived(
		m.foes.reduce((sum, f, i) => {
			const p = pintada(`inimigo/${f.def}`);
			return sum + sizes[i] * (p ? p.w / p.h : 1);
		}, 0)
	);
	const unit = $derived(`min(${100 / Math.max(...sizes)}cqh, ${100 / wide}cqw)`);
	/** Something that takes to the air, and nobody with a weapon that reaches it. */
	const above = $derived(m.foes.some((f) => f.flies) && !m.with.some((id) => item(jogo.hero(id)?.weapon.item ?? '').far));
	/** Somebody in the back row, and nobody who reaches there. */
	const behind = $derived(!above && m.foes.some((f) => f.back) && m.foes.some((f) => !f.back) && !m.with.some((id) => ['lanca'].includes(item(jogo.hero(id)?.weapon.item ?? '').type ?? '') || item(jogo.hero(id)?.weapon.item ?? '').far));
	const cold = $derived((hero?.y ?? 0) >= jogo.v.ice.row);
	const tower = $derived(m.foes[0]?.def === 'invernia' ? 'combate/torre' : m.foes[0]?.def === 'nuno' ? 'combate/porta' : `combate/${m.region}`);
	/** The odds are good: it is what to do. */
	const sly = $derived(!m.stuck && !m.late && m.ambush >= 70);
	const engage = (how: string) => jogo.act({ type: 'engage', hero: m.hero, how });
	const off = $derived(!mine || jogo.locked || !!hero?.roll);
</script>

<div class="meet">
	<div class="stage">
		<Cena id={tower} winter={cold} />{#if cold}<Tempo season="neve" />{/if}
		<div class="foes">
			{#each m.foes as f, i (i)}<div class="foe" class:painted={!!pintada(`inimigo/${f.def}`)}><Figura tipo="inimigo" id={f.def} height="calc({sizes[i]} * {unit})" label={f.name} /></div>{/each}
		</div>
	</div>
	<div class="info nv-wood">
		<h2>{m.name}</h2>
		<ul>
			{#each m.foes as f, i (i)}<li><b>{f.name}</b><small>nível {f.level}{f.flies ? ' · voa' : ''}{f.back ? ' · atrás' : ''}{f.fast ? ' · rápido' : ''}</small><span class="bar"><Vida hp={f.hp} max={f.max} foe small label="Vida de {f.name}" /></span></li>{/each}
		</ul>
		<p class="with">
			<span class="faces">{#each m.with as id (id)}<Retrato {id} size={28} />{/each}</span>
			{m.with.length === 1 ? `${heroName(m.with[0])} luta só.` : `${join(m.with.map(heroName))} lutam.`}
			{#if away.length}<span class="nv-muted">{join(away.map((h) => heroName(h.id)))} {away.length === 1 ? 'está longe demais' : 'estão longe demais'}.</span>{/if}
		</p>
		{#if above}<p class="warn">No ar, só armas de longe alcançam. Ninguém aqui tem uma: ataquem quando descer.</p>{/if}
		{#if behind}<p class="warn">Quem está atrás só é alcançado por lança, tiro ou magia. Derrubem primeiro quem está na frente.</p>{/if}
		{#if !mine}<p class="nv-muted">{jogo.waited(hero?.owner ?? '')} decide por {heroName(m.hero)}, que chegou primeiro.</p>{/if}
	</div>
	<div class="acts nv-wood">
		{#if !mine}<PorOutro {hero} />{/if}
		{#if sly}<button class="nv-btn main" disabled={off} onclick={() => engage('ambush')}><span><span class="with-icon"><Glifo nome="emboscar" size={19} />Emboscar</span><small>{m.ambush}% de dar certo, com a ação do turno: vocês começam, +20% no 1º golpe</small></span></button>{/if}
		{#if !sly}<button class="nv-btn main" disabled={off} onclick={() => engage('fight')}><Glifo nome="lutar" size={19} />Lutar</button>{/if}
		{#if m.toll}
			<button class="nv-btn" disabled={off || jogo.v.purse < m.toll} onclick={() => engage('pay')}><Glifo nome="ouro" size={18} />Pagar a travessia ({m.toll} de ouro)</button>
		{/if}
		{#if !m.stuck}
			<div class="two">
				{#if sly}<button class="nv-btn" disabled={off} onclick={() => engage('fight')}><span>Lutar<small>sem emboscar</small></span></button>
				{:else}<button class="nv-btn" disabled={off || !!m.late} onclick={() => engage('ambush')}><span>Emboscar<small>{m.late ?? `${m.ambush}%, com a ação do turno. Se falhar, eles começam.`}</small></span></button>{/if}
				<button class="nv-btn" disabled={off} onclick={() => engage('retreat')}><span>Recuar<small>perde os passos de hoje</small></span></button>
			</div>
		{:else}<p class="nv-muted">Foram eles que encontraram vocês: não dá para recuar.</p>{/if}
	</div>
</div>

<style>
	.meet {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 720px;
		margin: 0 auto;
	}
	.stage {
		position: relative;
		flex: 1 1 200px;
		min-height: 130px;
		overflow: hidden;
	}
	.foes {
		position: absolute;
		inset: 12% 8px 7%;
		display: flex;
		justify-content: center;
		align-items: flex-end;
		container-type: size;
	}
	.foe {
		position: relative;
		margin: 0 -4px;
	}
	/* What puts a painted creature on the ground; the drawn ones bring their own shadow. */
	.painted::before {
		content: '';
		position: absolute;
		left: 8%;
		right: 8%;
		bottom: 0;
		aspect-ratio: 5 / 1;
		border-radius: 50%;
		transform: translateY(38%);
		background: radial-gradient(closest-side, rgba(47, 42, 51, 0.5), rgba(47, 42, 51, 0.28) 55%, transparent);
	}
	.info {
		border-top: 3px solid #b98a42;
		box-shadow: inset 0 1.5px 0 #1a100c, 0 -4px 14px rgba(20, 12, 9, 0.45);
		padding: 12px 16px 6px;
		display: flex;
		flex-direction: column;
		gap: 8px;
		overflow-y: auto;
	}
	.warn {
		margin: 0;
		padding: 7px 12px;
		border-left: 3px solid #8a3d35;
		background: #f7e1d8;
		color: #3b3a45;
		font-size: 15.5px;
		line-height: 1.35;
	}
	h2 {
		margin: 0;
		font: 700 30px/1 var(--nv-serif);
		color: #f8d894;
		text-shadow: 0 1.5px 0 #140c09;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	li {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 17px;
	}
	li b {
		white-space: nowrap;
	}
	li small {
		white-space: nowrap;
		font-size: 14px;
		color: var(--nv-ink-2);
	}
	.bar {
		margin-left: auto;
		flex: 1 1 60px;
		min-width: 60px;
		max-width: 104px;
	}
	.with {
		margin: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 8px;
		font-size: 16px;
	}
	.faces {
		display: flex;
		gap: 9px;
		padding: 3px;
	}
	p {
		margin: 0;
	}
	.acts {
		padding: 10px 16px calc(12px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.two {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
	}
	.with-icon {
		display: inline-flex;
		align-items: center;
		gap: 7px;
	}
	.main small {
		display: block;
		font-size: 13.5px;
		font-weight: 500;
	}
	.two .nv-btn {
		padding-block: 9px 11px;
	}
	.two small {
		display: block;
		font-size: 13.5px;
		font-weight: 500;
	}
	@media (min-width: 900px) {
		.stage {
			border-radius: 16px;
		}
	}
	/* Side by side, as in the fight: a computer, or a phone on its side. */
	@media (min-width: 900px), (min-width: 560px) and (max-height: 500px) {
		.meet {
			display: grid;
			grid-template: 1fr 1fr / 1.4fr 1fr;
			column-gap: 20px;
			max-width: 1160px;
			padding: 62px 16px 12px;
		}
		:global(main.neve:has(.meet)) {
			background: #1d120d url(/games/neve/ui/madeira.webp) 0 0 / 420px;
		}
		.info,
		.acts {
			border: 0;
			background: none;
			box-shadow: none;
		}
		.stage {
			grid-row: 1 / 3;
			border: 3px solid #b98a42;
			border-radius: 10px;
		}
		.info {
			align-self: end;
			max-height: 100%;
		}
		.acts {
			align-self: start;
		}
		.meet h2 {
			font-size: 38px;
		}
	}
</style>
