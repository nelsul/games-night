<script lang="ts">
	// The journey in short lines, the latest day first.
	import { useJogo } from '../jogo.svelte';
	const jogo = useJogo();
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

{#if !days.length}<p class="nv-muted">A história começa quando vocês saírem.</p>{/if}
<ol>
	{#each days as d (d.day)}
		<li>
			<b>Dia {d.day}</b>
			{#each d.lines as l, i (i)}<p>{l}</p>{/each}
		</li>
	{/each}
</ol>

<style>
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
		font: 600 17px/1.2 var(--nv-serif);
		color: var(--nv-ember);
	}
	p {
		margin: 2px 0 0;
		font-size: 14.5px;
		line-height: 1.4;
	}
</style>
