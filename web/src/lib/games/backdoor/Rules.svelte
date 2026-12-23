<script lang="ts">
	// The rules inside a match: the goal, the steps, the words the table uses and the roles that
	// are in play. It says nothing about anyone's own badge.
	import { howTo, roles } from './rules';
	import type { MatchView } from './types';

	let { match }: { match: MatchView } = $props();

	const optional: Record<string, boolean> = $derived({
		'Product Owner': match.options.product_owner,
		'Zero-day': match.options.zero_day,
		Deepfake: match.options.deepfake,
		Freelancer: match.options.freelancer
	});
	const inPlay = $derived(roles.filter((r) => optional[r.name] ?? true));
	const doubles = $derived(match.backdoors_per_sprint.flatMap((need, i) => (need > 1 ? [`${i + 1}ª`] : [])));

	const words: [string, string][] = [
		['Scrum Master', 'quem monta o squad desta vez. Muda a cada votação recusada e a cada sprint.'],
		['PR', 'o squad proposto, que a mesa aprova ou recusa.'],
		['Approve', 'aprovar o squad. Precisa de mais da metade da mesa; empate recusa.'],
		['Request changes', 'recusar o squad. O próximo Scrum Master monta outro.'],
		['Deploy', 'a sprint foi entregue. Ponto dos devs.'],
		['Rollback', 'a sprint caiu. Ponto dos hackers.']
	];
</script>

<p class="goal">
	<strong>Devs</strong> vencem com 3 deploys, se o Analista não for descoberto. <strong>Hackers</strong> vencem com 3 rollbacks,
	com {match.max_failed} reuniões seguidas sem decisão ou achando o Analista no fim.
</p>
{#if doubles.length}
	<p class="goal">★ Nesta mesa, a {doubles.join(' e a ')} sprint só {doubles.length > 1 ? 'caem' : 'cai'} com 2 backdoors.</p>
{/if}

<h3>Passo a passo</h3>
<ol>
	{#each howTo as step, i (i)}<li>{step}</li>{/each}
</ol>

<h3>Palavras da mesa</h3>
<dl>
	{#each words as [word, text] (word)}
		<div><dt>{word}</dt><dd>{text}</dd></div>
	{/each}
</dl>

<h3>Papéis nesta partida</h3>
<ul>
	{#each inPlay as r (r.name)}
		<li>
			<r.art size={40} />
			<span><strong>{r.name}</strong> <span class="team">{r.team}</span><br />{r.text.replace(/^Opcional[^.]*\. /, '')}</span>
		</li>
	{/each}
</ul>

<style>
	h3 {
		margin: 6px 0 0;
		font-size: 15px;
	}
	.goal,
	ol,
	dl,
	ul {
		margin: 0;
		font-size: 14px;
		line-height: 1.45;
		color: #c9d1d9;
	}
	.goal strong,
	dt,
	li strong {
		color: var(--bd-text);
	}
	ol {
		padding-left: 20px;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	dl {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	dt {
		display: inline;
		font-weight: 700;
	}
	dt::after {
		content: ': ';
	}
	dd {
		display: inline;
		margin: 0;
	}
	ul {
		list-style: none;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	ul li {
		display: grid;
		grid-template-columns: 40px 1fr;
		gap: 12px;
		align-items: center;
	}
	.team {
		font-size: 12px;
		color: var(--bd-muted);
	}
</style>
