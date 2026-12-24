<script lang="ts">
	// She fell, and the company says what to do with her: three choices, one vote each. A tie, or
	// somebody who is away, is for whoever leads the room.
	import Cena from '../art/Cena.svelte';
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import { join } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import type { Choice3 } from '../types';

	const jogo = useJogo();
	const vote = $derived(jogo.v.vote!);
	const mine = $derived(vote.votes[jogo.me]);
	const plays = $derived(jogo.room.players.filter((p) => jogo.v.heroes.some((h) => h.owner === p.id)));
	const alone = $derived(plays.length < 2);
	const missing = $derived(plays.filter((p) => !vote.voted.includes(p.id)));
	/** The host settles a tie, or what is left when nobody voted. */
	const settles = $derived(jogo.host && !!vote.counted);
	/** Somebody is away: the host may count the votes there are. */
	const counts = $derived(jogo.host && !vote.counted && missing.length > 0 && !!mine && jogo.idle);
	let picked = $state<Choice3 | ''>('');
	/** Voted, and waiting: what they said stays marked. */
	const shown = $derived(picked || (settles ? '' : (mine ?? '')));
	const leader = $derived(jogo.person(jogo.room.host_id));
	const chosen = $derived(vote.options.find((o) => o.id === picked));
	const glyph = { matar: 'lutar', tocar: 'sineta', lembrar: 'conversa' } as const;
	const who = (id: Choice3) => plays.filter((p) => vote.votes[p.id] === id).map((p) => jogo.person(p.id));

	async function send() {
		if (!picked) return;
		if (await jogo.act({ type: settles ? 'decide' : 'vote', option: picked })) picked = '';
	}
</script>

<div class="choice">
	<div class="scene"><Cena id="combate/cume" /><span class="her"><Figura tipo="inimigo" id="alvorada" height="100%" pose="caido" /></span></div>
	<div class="text nv-wood">
		<h2>O que fazer com ela?</h2>
		<p class="now">Ela está no chão, e o céu começou a clarear. Vocês têm um sino, três armas e um pouco de fogo.</p>
		<div class="list" role="radiogroup" aria-label="O que fazer com ela?">
			{#each vote.options as o (o.id)}
				{@const said = who(o.id)}
				<button class="nv-row" role="radio" aria-checked={shown === o.id} class:on={shown === o.id} disabled={jogo.locked || !!o.why || (!!vote.counted && !jogo.host) || (settles && !!vote.tie && !vote.tie.includes(o.id))} onclick={() => (picked = o.id)}>
					<Glifo nome={glyph[o.id]} size={30} />
					<span class="grow"><b>{o.name}</b><small>{o.why || o.text}</small>{#if said.length && !alone}<em>{join(said)}</em>{/if}</span>
				</button>
			{/each}
		</div>
		<p class="state" role="status">
			{#if vote.tie}Deu empate. {jogo.host ? 'Você decide entre as mais votadas.' : `${leader} desempata.`}
			{:else if alone}Só vocês três sabem o que viram no caminho.
			{:else if mine && missing.length}Falta votar: {join(missing.map((p) => jogo.waited(p.id)))}. Dá para mudar de ideia até lá.
			{:else}O voto é secreto até todos votarem. A maioria decide.{/if}
		</p>
		{#if counts}<button class="nv-btn" disabled={jogo.locked} onclick={() => jogo.act({ type: 'decide' })}>Contar os votos sem {join(missing.map((p) => jogo.person(p.id)))}</button>{/if}
		{#if !vote.counted || jogo.host}<button class="nv-btn main" disabled={!picked || jogo.locked || (!settles && picked === mine)} onclick={send}>{!chosen ? (settles && vote.tie ? `Escolha uma das ${vote.tie.length === 2 ? 'duas' : 'três'}` : mine ? 'Voto registrado' : 'Escolha uma das três') : settles ? `Decidir: ${chosen.name}` : alone ? chosen.name : picked === mine ? 'Esse já é o seu voto' : mine ? `Trocar o voto: ${chosen.name}` : `Votar: ${chosen.name}`}</button>{/if}
	</div>
</div>

<style>
	.choice {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.scene {
		position: relative;
		flex: 1;
		min-height: 110px;
		overflow: hidden;
	}
	.her {
		position: absolute;
		inset: 34% 0 8%;
		display: grid;
		place-items: end center;
	}
	.text {
		border-top: 3px solid #b98a42;
		padding: 14px 16px calc(14px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.text > * {
		width: 100%;
		max-width: 620px;
		margin-inline: auto;
	}
	h2 {
		margin: 0;
		font: 700 31px/1 var(--nv-serif);
		color: #f8d894;
		text-align: center;
	}
	.list {
		display: grid;
		gap: 9px;
	}
	.nv-row {
		border-color: #8a6533;
	}
	.on {
		--nv-face: #6b4522;
		border-color: #f1d08a;
	}
	em {
		display: block;
		font-style: normal;
		font-weight: 700;
		font-size: 14.5px;
		color: #f1d08a;
	}
	.now {
		margin-block: 0;
		text-align: center;
		font: italic 600 19px/1.25 var(--nv-serif);
	}
	.state {
		margin: 0 auto;
		text-align: center;
		color: var(--nv-ink-2);
	}
	/* As wide as this, the picture shows its floor: she kneels on it. */
	@media (min-width: 900px) {
		.scene > :global(:first-child img) {
			object-position: 50% 96%;
		}
	}
	@media (max-height: 620px) {
		.scene {
			min-height: 60px;
		}
		.text {
			gap: 7px;
			padding-top: 10px;
		}
		.now {
			display: none;
		}
		h2 {
			font-size: 25px;
		}
		.nv-row {
			min-height: 50px;
			padding-block: 5px;
		}
	}
</style>
