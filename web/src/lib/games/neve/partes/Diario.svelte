<script lang="ts">
	// The journey in short lines, the latest day first.
	import { useJogo } from '../jogo.svelte';
	import { sceneDef } from '../dados';
	const jogo = useJogo();
	const told = $derived(jogo.v.stories.map(sceneDef).filter((s) => !!s));
	const days = $derived.by(() => {
		const out: { day: number; lines: string[] }[] = [];
		for (const n of jogo.v.diary) {
			const last = out[out.length - 1];
			if (last?.day === n.day) last.lines.push(n.text);
			else out.push({ day: n.day, lines: [n.text] });
		}
		return out.reverse();
	});
</script>

{#if told.length}
	<details>
		<summary>A história até aqui ({told.length})</summary>
		<div class="told">{#each told as s (s.id)}<button onclick={() => (jogo.close(), jogo.reread(s.id))}>{s.title}</button>{/each}</div>
	</details>
{/if}
{#if !days.length}<p class="nv-muted">A história começa quando vocês saírem.</p>{/if}
<ol>
	{#each days as d, i (i)}
		<li>
			<b>Dia {d.day}</b>
			{#each d.lines as l, j (j)}<p>{l}</p>{/each}
		</li>
	{/each}
</ol>

<style>
	details {
		border: 1.5px solid #c9ae7c;
		border-radius: 7px;
		padding: 0 12px;
	}
	summary {
		min-height: 44px;
		display: flex;
		align-items: center;
		font: 700 18px/1.2 var(--nv-serif);
		cursor: pointer;
	}
	.told {
		display: flex;
		flex-direction: column;
		padding-bottom: 8px;
	}
	.told button {
		min-height: 44px;
		border: 0;
		border-top: 1px solid var(--nv-line);
		background: none;
		text-align: left;
		font-size: 16.5px;
	}
	ol {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	li {
		border-left: 2px solid var(--nv-line);
		padding-left: 12px;
	}
	b {
		font: 700 19px/1.2 var(--nv-serif);
		color: var(--nv-ember);
	}
	p {
		margin: 2px 0 0;
		font-size: 16.5px;
		line-height: 1.4;
	}
</style>
