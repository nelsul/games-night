<script lang="ts" module>
	// The game's words inside what the server says: each opens its explanation the first time it
	// comes up in a sentence.
	import { statuses } from '../dados';
	import type { Palavra } from '../glossario';

	const WORDS = new Map<string, Palavra>([
		...Object.entries(statuses).map(([id, s]): [string, Palavra] => [s.name, `estado:${id}`]),
		['Perfeito', 'perfeito'],
		['slots', 'slot'],
		['slot', 'slot'],
		['Brasas', 'brasa'],
		['Brasa', 'brasa'],
		['Faíscas', 'faisca'],
		['Faísca', 'faisca'],
		['Armadura', 'armadura'],
		['Resistência', 'armadura']
	]);
	const FIND = new RegExp(`(?<![\\p{L}])(${[...WORDS.keys()].sort((a, b) => b.length - a.length).join('|')})(?![\\p{L}])`, 'u');
</script>

<script lang="ts">
	import Termo from './Termo.svelte';

	let { text }: { text: string } = $props();
	const parts = $derived.by(() => {
		const seen = new Set<Palavra>();
		return text.split(FIND).map((t, i) => {
			const id = i % 2 ? WORDS.get(t) : undefined;
			if (!id || seen.has(id)) return { t };
			seen.add(id);
			return { t, id };
		});
	});
</script>

{#each parts as p, i (i)}{#if p.id}<Termo id={p.id}>{p.t}</Termo>{:else}{p.t}{/if}{/each}
