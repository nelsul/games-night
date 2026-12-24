<script lang="ts" module>
	/** Pictures already taken, by who and how: the last ones. */
	const taken = new Map<string, string>();
	const KEEP = 24;
	/** One at a time: they share a renderer. */
	let line: Promise<unknown> = Promise.resolve();
	let broken = false;
</script>

<script lang="ts">
	// Somebody in a still fight, with what they wear and hold now: one picture taken of their
	// figure. Until it is there, or with no 3D at all, the picture they came with.
	import Figura from '../art/Figura.svelte';
	import { tem3d } from '../graficos.svelte';
	import type { Quadro, Vestido } from './quem';

	let { tipo, id, veste, quadro = 'pronto' }: { tipo: 'heroi' | 'inimigo'; id: string; veste: Vestido; quadro?: Quadro } = $props();
	const key = $derived(JSON.stringify([veste, quadro]));
	let src = $state('');

	async function take(v: Vestido, q: Quadro, k: string): Promise<string> {
		const had = taken.get(k);
		if (had) return had;
		const [show, { Boneco }] = await Promise.all([import('./vitrine'), import('./boneco')]);
		const b = await Boneco.faz(v);
		show.entra();
		try {
			b.poe(q, 0, true);
			const canvas = document.createElement('canvas');
			show.desenha(b, tipo === 'heroi' ? 0 : Math.PI, canvas, 300, v.gelo);
			const url = canvas.toDataURL('image/webp', 0.9);
			taken.set(k, url);
			for (const old of taken.keys()) if (taken.size > KEEP) taken.delete(old);
			return url;
		} finally {
			b.larga();
			show.sai();
		}
	}
	$effect(() => {
		const [k, v, q] = [key, veste, quadro];
		if (broken || !tem3d()) return;
		let on = true;
		line = line.then(() => (on ? take(v, q, k) : '')).then(
			(url) => on && url && (src = url),
			() => (broken = true)
		);
		return () => (on = false);
	});
</script>

{#if src}<img {src} alt="" draggable="false" />{:else}<Figura {tipo} {id} height="100%" pose={quadro === 'cai' ? 'caido' : ''} />{/if}

<style>
	img {
		/* As vitrine.ts frames them: from a little under the feet to a little over the head. */
		position: absolute;
		left: 50%;
		bottom: -3.6%;
		height: 120%;
		max-width: none;
		transform: translateX(-50%);
	}
</style>
