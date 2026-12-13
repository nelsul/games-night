<script lang="ts">
	// A character card face: the person painted in flat cut-paper shapes on old paper, a
	// darker tone for shade and no outlines, with the character's shield in the top-right
	// and bottom-left corners. size is the card's height.
	import RoleArt from './RoleArt.svelte';
	import { roleInfo, type Role } from '../types';

	let { role, size = 96, dim = false }: { role: Role; size?: number; dim?: boolean } = $props();

	const uid = $props.id();
	const w = $derived(Math.round(size * (100 / 140)));
	const corner = $derived(Math.max(8, Math.round(w * 0.24)));
	const c = $derived(roleInfo[role].color);
</script>

{#snippet portrait()}
	{#if role === 'baron'}
		<!-- Baron: a well-fed lord in an ermine collar and chain of office, purse in hand. -->
		<circle cx="50" cy="70" r="31" fill={c} opacity="0.18" />
		<!-- robe, its shaded side, and the doublet with gold buttons -->
		<path d="M14 136c2-28 16-40 36-40s34 12 36 40z" fill={c} />
		<path d="M50 96c20 0 34 12 36 40H66c0-20-6-34-16-40z" fill="#b8862e" />
		<path d="M43 102h14l2 34H41z" fill="#8a2f2a" />
		{#each [110, 118, 126] as y (y)}<circle cx="50" cy={y} r="1.4" fill="#e0ad45" />{/each}
		<!-- ermine collar -->
		<path d="M25 104c8-10 42-10 50 0-7 6-15 6-25 3-10 3-18 3-25-3z" fill="#f2e6c9" />
		{#each [[31, 104], [39, 101.4], [61, 101.4], [69, 104], [50, 104.6]] as [x, y] (x)}
			<path d="M{x} {y - 1.6}l1 3h-2z" fill="#2b2219" />
		{/each}
		<!-- chain of office and its medallion -->
		{#each [0, 1, 2, 3, 4, 5, 6] as k (k)}
			<circle cx={37 + k * (26 / 6)} cy={107 + Math.sin((k / 6) * Math.PI) * 7} r="1.4" fill="#e0ad45" />
		{/each}
		<circle cx="50" cy="118" r="4.4" fill="#e0ad45" />
		<circle cx="50" cy="118" r="2.4" fill="#a8771f" />
		<!-- face: round, with a shaded side and a double chin -->
		<path d="M36 67c0-11 6-17 14-17s14 6 14 17c0 12-6 21-14 21s-14-9-14-21z" fill="#f1c9a2" />
		<path d="M57 52c4 3 7 8 7 15 0 12-6 21-14 21 6-5 9-12 9-21 0-6-1-11-2-15z" fill="#d9a47e" />
		<path d="M44 86.6q6 2.6 12 0" fill="none" stroke="#d9a47e" stroke-width="1.2" stroke-linecap="round" />
		<path d="M42 66.4q2.4-1.8 4.6 0M53.4 66.4q2.4-1.8 4.6 0" fill="none" stroke="#2b2219" stroke-width="1.4" stroke-linecap="round" />
		<path d="M41.4 62.6l5-1M53.6 61.6l5 1" stroke="#6b3f22" stroke-width="1.5" stroke-linecap="round" />
		<circle cx="50" cy="72" r="3" fill="#e3a98a" />
		<circle cx="41.6" cy="74" r="3" fill="#e59a86" opacity="0.45" />
		<circle cx="58.4" cy="74" r="3" fill="#e59a86" opacity="0.45" />
		<!-- curled mustache and a pointed beard -->
		<path d="M50 76.4c-3-2.4-8-2.4-11 1 3-.4 4 1.6 6 1.6 2.4 0 4-1.2 5-2.6 1 1.4 2.6 2.6 5 2.6 2 0 3-2 6-1.6-3-3.4-8-3.4-11-1z" fill="#6b3f22" />
		<path d="M47.6 81.6q2.4 1.2 4.8 0l-2.4 6z" fill="#6b3f22" />
		<!-- hat: a wide velvet beret with a gold band and a long plume to the left -->
		<path d="M38 50c-8-24 36-24 26 0z" fill="#a33a33" />
		<path d="M29 56c6-8 36-8 42 0 2 3-2 5-6 4-9-4-21-4-30 0-4 1-8-1-6-4z" fill="#8a2f2a" />
		<path d="M33 54.4q17-6 34 0" fill="none" stroke="#e0ad45" stroke-width="2" />
		<path d="M38 50C26 44 18 34 20 20c6 10 12 18 22 26z" fill="#f2e6c9" />
		<path d="M38.4 48.6C30 42 23.6 33 21 22" fill="none" stroke="#d9c69c" stroke-width="1" />
		<!-- a fat purse, held at the side -->
		<path d="M68 112c-6 4-7 16 2 20h12c9-4 8-16 2-20z" fill="#7a5230" />
		<path d="M70 112h12l-2-3h-8z" fill="#5a3d29" />
		<circle cx="76" cy="122" r="2.4" fill="#e0ad45" />
		<ellipse cx="76" cy="110.4" rx="4.6" ry="3.2" fill="#f1c9a2" />
	{:else if role === 'knight'}
		<!-- Knight: a great helm with a crest of plumes, plate, and a crossed surcoat. -->
		<circle cx="50" cy="70" r="31" fill={c} opacity="0.18" />
		<!-- plate shoulders -->
		<path d="M18 136c2-26 14-38 32-38s30 12 32 38z" fill="#aab3bd" />
		<path d="M50 98c18 0 30 12 32 38H68c0-22-8-34-18-38z" fill="#8e98a3" />
		<!-- surcoat with a cross -->
		<path d="M37 104h26l4 32H33z" fill={c} />
		<path d="M50 104h13l4 32H50z" fill="#4a6a9e" />
		<path d="M47.6 108h4.8v8h8v4.6h-8V134h-4.8v-13.4h-8V116h8z" fill="#f2e6c9" />
		<!-- layered pauldrons -->
		{#each [[1, 20], [-1, 80]] as [d, x] (x)}
			<path d="M{x} 114c0-10 {d * 8}-16 {d * 18}-15l{d * 2} 8c{d * -9}-1 {d * -15} 2 {d * -20} 7z" fill="#7d8792" />
			<path d="M{x + d * 3} 107c{d * 3}-4 {d * 8}-6 {d * 14}-6" fill="none" stroke="#d3d9de" stroke-width="1.2" stroke-linecap="round" />
			<path d="M{x + d * 1} 116c{d * 4}-4 {d * 10}-6 {d * 18}-6" fill="none" stroke="#5f6873" stroke-width="1" />
		{/each}
		<!-- a sword hilt over the right shoulder -->
		<path d="M78 92l4-22" stroke="#5a3d29" stroke-width="2.6" stroke-linecap="round" />
		<path d="M73.4 93.6l10 2" stroke="#e0ad45" stroke-width="2.4" stroke-linecap="round" />
		<circle cx="82.4" cy="68" r="2.2" fill="#e0ad45" />
		<!-- gorget -->
		<path d="M38 96c6-5 18-5 24 0l-1 6c-7-3-15-3-22 0z" fill="#c4ccd3" />
		<!-- great helm: shaded side, ridge, eye slit and breaths -->
		<path d="M35 90V62c0-11 6-17 15-17s15 6 15 17v28c-10 4-20 4-30 0z" fill="#aab3bd" />
		<path d="M50 45c9 0 15 6 15 17v28c-4 1.6-9 2.6-15 2.6z" fill="#8e98a3" />
		<path d="M50 46v46" stroke="#d3d9de" stroke-width="1.4" />
		<path d="M37 67h26v3.6H37z" fill="#1d1a27" />
		<path d="M37 74h26" stroke="#7d8792" stroke-width="1" />
		{#each [0, 1, 2] as i (i)}{#each [0, 1] as j (j)}<circle cx={55 + i * 3} cy={79 + j * 3.4} r="0.9" fill="#1d1a27" />{/each}{/each}
		<path d="M37 60q13-4 26 0" fill="none" stroke="#e0ad45" stroke-width="1.8" />
		<!-- crest of plumes, sweeping up and left -->
		<path d="M50 45C46 32 36 24 22 22c8 6 14 14 18 24z" fill={c} />
		<path d="M48 45C42 36 33 30 24 30c7 4 11 9 14 16z" fill="#4a6a9e" />
		<path d="M50 45c0-10-4-18-10-24 2 8 3 16 4 24z" fill="#f2e6c9" />
	{:else if role === 'herald'}
		<!-- Herald: a feathered cap, a harlequin tabard, and a trumpet with its banner. -->
		<circle cx="50" cy="70" r="31" fill={c} opacity="0.18" />
		<!-- puffed sleeves and tabard -->
		<path d="M16 136c2-26 16-38 34-38s32 12 34 38z" fill="#3d7a53" />
		<path d="M18 116c0-12 8-18 18-17l-2 18c-6-2-12-2-16-1zM82 116c0-12-8-18-18-17l2 18c6-2 12-2 16-1z" fill={c} />
		<path d="M33 102h34l4 34H29z" fill={c} />
		{#each [[40, 110], [60, 110], [50, 122], [36, 130], [64, 130]] as [x, y] (x + y)}
			<path d="M{x} {y - 6}l5 6-5 6-5-6z" fill="#e0ad45" />
		{/each}
		<path d="M50 102h17l4 34H50z" fill="#2b2219" opacity="0.14" />
		<!-- ruffled collar -->
		<path d="M36 100c3-3 5 1 7-1.6s5 1 7-1.4 5 1 7 1.4 4-1.4 7 1.6l-2 5c-9-3-19-3-28 0z" fill="#f2e6c9" />
		<!-- face, young, cheeks puffed to blow -->
		<path d="M37 64c0-10 6-15 13-15s13 5 13 15l-1 10c-2 8-7 13-12 13s-10-5-12-13z" fill="#f1c9a2" />
		<path d="M56 51c4 3 7 7 7 13l-1 10c-2 8-7 13-12 13 6-5 9-13 9-23 0-5-1-10-3-13z" fill="#d9a47e" />
		<circle cx="42" cy="75" r="3.6" fill="#e59a86" opacity="0.5" />
		<circle cx="58" cy="75" r="3.6" fill="#e59a86" opacity="0.5" />
		<path d="M41.6 67.6q2.6-2.2 5.2 0M53.2 67.6q2.6-2.2 5.2 0" fill="none" stroke="#2b2219" stroke-width="1.4" stroke-linecap="round" />
		<path d="M41 63.4l5.6-1.6M53.4 61.8l5.6 1.6" stroke="#8a5a2a" stroke-width="1.5" stroke-linecap="round" />
		<path d="M50 68l-1.4 6 2.4.4" fill="none" stroke="#c48f68" stroke-width="1.1" stroke-linecap="round" stroke-linejoin="round" />
		<path d="M36.6 66c-1-6 1-10 3-12M63.4 66c1-6-1-10-3-12" stroke="#a8642a" stroke-width="2.6" stroke-linecap="round" />
		<!-- cap with a long feather to the left -->
		<path d="M34 60c-1-12 8-17 17-17 10 0 17 6 16 15-11-3-22-2-33 2z" fill="#2f6b45" />
		<path d="M33 60c11-5 24-6 35-2l-1 3c-11-3-22-2-33 2z" fill="#e0ad45" />
		<path d="M40 50C30 42 24 32 24 18c5 10 12 20 20 28z" fill="#f2e6c9" />
		<path d="M40.4 48.6C33 41 27.6 31 25 20" fill="none" stroke="#d9c69c" stroke-width="1" />
		<!-- trumpet, from the lips out to the right, and its hanging banner -->
		<path d="M52 79.4l30-5.4 8-8v24l-8-7.6-30 .6z" fill="#e0ad45" />
		<path d="M52 82.4l30-.4 8 7.6v.4l-8-5.6-30 .4z" fill="#a8771f" />
		<path d="M62 82l20-1.4v21l-10-5-10 5z" fill={c} />
		<path d="M72 82v14" stroke="#3d7a53" stroke-width="0.8" />
		<circle cx="72" cy="88.6" r="3" fill="#e0ad45" />
		<ellipse cx="60" cy="84.6" rx="3.4" ry="3" fill="#f1c9a2" />
	{:else if role === 'mercenary'}
		<!-- Mercenary: a hooded blade for hire, masked, with a dagger raised. -->
		<circle cx="50" cy="70" r="31" fill={c} opacity="0.14" />
		<!-- cloak, leather jerkin, a strap of throwing knives -->
		<path d="M16 136c2-26 16-38 34-38s32 12 34 38z" fill="#7d2a22" />
		<path d="M33 104c10-5 24-5 34 0l2 32H31z" fill="#6b4a32" />
		<path d="M50 101.5c7 0 13 1 17 2.5l2 32H50z" fill="#5a3d29" />
		<path d="M33 104l34 32" stroke="#3d2a1c" stroke-width="5.5" />
		{#each [[40, 111], [46, 116.6], [52, 122.2]] as [x, y] (x)}
			<path d="M{x - 1.4} {y - 3.6}h2.8l.4 5.6h-3.6z" fill="#c9ced3" transform="rotate(-43 {x} {y})" />
		{/each}
		<rect x="55.5" y="123.5" width="5" height="4.4" rx="0.8" fill="#e0ad45" />
		<!-- hood, its shaded side and the dark inside -->
		<path d="M23 106c-3-36 11-58 27-68 16 10 30 32 27 68-8-6-17-8-27-8s-19 2-27 8z" fill={c} />
		<path d="M50 38c16 10 30 32 27 68-4-3-8-5-12-6 3-26-3-47-15-62z" fill="#9a372d" />
		<path d="M34 87c-3-19 4-32 16-37 12 5 19 18 16 37-5 3-10 4-16 4s-11-1-16-4z" fill="#2b1a16" />
		<!-- the strip of face between hood and mask -->
		<path d="M38 72c0-8 5-13 12-13s12 5 12 13v5H38z" fill="#e0b48c" />
		<path d="M54.5 60c4 2 7.5 6.5 7.5 12v5h-4c0-7-1-12-3.5-17z" fill="#c08c66" />
		<path d="M38 68c3-6 7-9 12-9s9 3 12 9c-4-3-8-4.4-12-4.4S42 65 38 68z" fill="#2b1a16" opacity="0.55" />
		<path d="M41 71.4l6.6-1.2q-2.4 2.6-6.6 1.2z" fill="#f7efdc" />
		<path d="M52.4 70.2l6.6 1.2q-4.2 1.4-6.6-1.2z" fill="#f7efdc" />
		<circle cx="45.4" cy="71" r="1.15" fill="#2b2219" />
		<circle cx="54.6" cy="71" r="1.15" fill="#2b2219" />
		<path d="M40.4 67.6l7.4 1.8M52.2 69.4l7.4-1.8" stroke="#2b1a16" stroke-width="1.8" stroke-linecap="round" />
		<!-- an old scar across the brow -->
		<path d="M56.4 64.6l2.4 9" stroke="#a9503e" stroke-width="1" stroke-linecap="round" />
		<path d="M56.2 67.4l2-.6M57 70.4l2-.6" stroke="#a9503e" stroke-width="0.7" />
		<!-- mask, with a tail over the shoulder -->
		<path d="M36 76c9 3 19 3 28 0l2 13c-10 6-22 6-32 0z" fill="#3a3236" />
		<path d="M38.5 81q11.5 4 23 0M37 86q13 4.6 26 0" fill="none" stroke="#252024" stroke-width="1.3" stroke-linecap="round" />
		<path d="M59 88l11 19-6 2.4-8.6-19z" fill="#3a3236" />
		<path d="M61.6 92l5.4 11" stroke="#252024" stroke-width="1" />
		<!-- dagger, raised, with a glint -->
		<path d="M71.6 104l2.4-27 2.4 27z" fill="#d7dbdf" />
		<path d="M74 80.5v22" stroke="#f8fafb" stroke-width="0.8" opacity="0.8" />
		<path d="M67.6 104.5h12.8" stroke="#e0ad45" stroke-width="2.4" stroke-linecap="round" />
		<ellipse cx="74" cy="110" rx="4.2" ry="4.6" fill="#e0b48c" />
		<path d="M70.4 108.6h7.2M70.4 111.4h7.2" stroke="#c08c66" stroke-width="0.8" />
		<circle cx="74" cy="117" r="2" fill="#e0ad45" />
		<path d="M66 116c5 4 11 4 16 0l2 12H64z" fill="#4a3222" />
	{:else}
		<!-- Guardian: a braided warden in mail, with a kite shield and a pennoned spear. -->
		<circle cx="50" cy="70" r="31" fill={c} opacity="0.16" />
		<!-- cloak and mail -->
		<path d="M16 136C18 110 30 98 50 98s32 12 34 38z" fill="#5e4790" />
		<path d="M24 136C24 110 34 99 50 99s26 11 26 37z" fill="#aab3bd" />
		<path d="M50 99c10 0 26 11 26 37H62c0-20-4-32-12-37z" fill="#8e98a3" />
		{#each [108, 114, 120] as y (y)}
			<path d="M28 {y}q3 3 6 0q3 3 6 0M60 {y}q3 3 6 0q3 3 6 0" fill="none" stroke="#7d8792" stroke-width="0.9" />
		{/each}
		<!-- pauldrons -->
		<path d="M21 112c0-9 7-14 16-13l3 9c-8-1-14 1-19 4z" fill="#7d8792" />
		<path d="M79 112c0-9-7-14-16-13l-3 9c8-1 14 1 19 4z" fill="#7d8792" />
		<path d="M24 106c3-3 8-5 13-5" fill="none" stroke="#d3d9de" stroke-width="1.2" stroke-linecap="round" />
		<!-- tabard with a gold tower -->
		<path d="M39 104h22l3 32H36z" fill={c} />
		<path d="M50 104h11l3 32H50z" fill="#6f53a3" />
		<path d="M45.5 126v-8h-1.5v-3h2.5v1.6h2v-1.6h3v1.6h2v-1.6h2.5v3H54v8z" fill="#e0ad45" />
		<!-- neck and gorget -->
		<path d="M44 84h12v15H44z" fill="#d9a47e" />
		<path d="M40 97c4-4 16-4 20 0l-2 5c-5-3-11-3-16 0z" fill="#c4ccd3" />
		<!-- braids, over the shoulders -->
		{#each [[35, 1], [65, -1]] as [x, d] (x)}
			{#each [0, 1, 2, 3, 4] as k (k)}
				<ellipse cx={x - d * k * 0.6} cy={80 + k * 6.4} rx="3.6" ry="4" fill={k % 2 ? '#5a2c17' : '#7a3f22'} />
			{/each}
			<path d="M{x - d * 3.6} 110.5h{d * 4.8}" stroke="#e0ad45" stroke-width="2" />
			<path d="M{x - d * 3} 112l{d * 1.2} 4 {d * 1.4}-4z" fill="#7a3f22" />
		{/each}
		<!-- face, with its shaded side -->
		<path d="M37 61c0-10 6-16 13-16s13 6 13 16l-1 12c-2 9-7 14-12 14s-10-5-12-14z" fill="#f1c9a2" />
		<path d="M56 47c4 3 7 8 7 14l-1 12c-2 9-7 14-12 14 6-5 9-14 9-25 0-6-1-11-3-15z" fill="#d9a47e" />
		<!-- hair and circlet -->
		<path d="M35 68c-3-18 4-27 15-27s18 9 15 27c-1-8-4-13-6-15-5 3-14 3-18 0-2 2-5 7-6 15z" fill="#7a3f22" />
		<path d="M41 53c4 3 13 3 18 0 1 1 2 2 3 4-6 2-18 2-24 0 1-2 2-3 3-4z" fill="#5a2c17" />
		<path d="M37.5 57.5q12.5-5 25 0" fill="none" stroke="#e0ad45" stroke-width="2.2" stroke-linecap="round" />
		<path d="M50 51.6l2.6 2.6-2.6 2.6-2.6-2.6z" fill="#5fb3c9" stroke="#a8771f" stroke-width="0.8" />
		<!-- eyes, brows, nose, cheeks, mouth -->
		<path d="M41 66.5q3-2.6 6 0q-3 1.6-6 0z" fill="#f7efdc" />
		<path d="M53 66.5q3-2.6 6 0q-3 1.6-6 0z" fill="#f7efdc" />
		<circle cx="44.2" cy="66.2" r="1.35" fill="#2b2219" />
		<circle cx="56.2" cy="66.2" r="1.35" fill="#2b2219" />
		<path d="M40.5 62.6l6.5-1M53 61.6l6.5 1" stroke="#5a2c17" stroke-width="1.6" stroke-linecap="round" />
		<path d="M50 66.5l-1.6 7 2.6.4" fill="none" stroke="#c48f68" stroke-width="1.1" stroke-linecap="round" stroke-linejoin="round" />
		<circle cx="42.5" cy="73" r="2.6" fill="#e59a86" opacity="0.4" />
		<circle cx="57.5" cy="73" r="2.6" fill="#e59a86" opacity="0.4" />
		<path d="M46.4 79q3.6 1.8 7.2 0" fill="none" stroke="#a8473c" stroke-width="1.6" stroke-linecap="round" />
		<!-- spear: shaft, leaf blade, guard, pennant and the hand on it -->
		<path d="M84 50v86" stroke="#7a5230" stroke-width="2.6" />
		<path d="M84 33c3.4 5 3.4 11 0 16-3.4-5-3.4-11 0-16z" fill="#c9ced3" />
		<path d="M84 34.5v13" stroke="#8e98a3" stroke-width="0.8" />
		<path d="M79.5 50.5h9" stroke="#e0ad45" stroke-width="2" stroke-linecap="round" />
		<path d="M85.2 53l8.8 3.6-8.8 3.6z" fill={c} />
		<ellipse cx="84" cy="102" rx="3.6" ry="3" fill="#f1c9a2" />
		<path d="M79.5 104.5h9l-1 4h-7z" fill="#5e4790" />
		<!-- kite shield, held in front, clear of the corner emblem -->
		<g transform="translate(6 0)">
			<path d="M31 100h26v14c0 11-7 17-13 20-6-3-13-9-13-20z" fill="#a8771f" />
			<path d="M33.5 102.5h21v11.5c0 9-5.5 14-10.5 16.6-5-2.6-10.5-7.6-10.5-16.6z" fill="#f2e6c9" />
			<path d="M33.5 102.5h10.5v28.1c-5-2.6-10.5-7.6-10.5-16.6z" fill={c} />
			<path d="M44 107l4.6 4.6L44 116.2l-4.6-4.6z" fill="#e0ad45" />
		</g>
	{/if}
{/snippet}

<span class="rc" class:dim style="width: {w}px; height: {size}px">
	<svg viewBox="0 0 100 140" width={w} height={size} role="img" aria-label={roleInfo[role].name}>
		<defs>
			<radialGradient id="pp-{uid}" cx="45%" cy="40%" r="75%">
				<stop offset="0" stop-color="#f6ead0" />
				<stop offset="0.75" stop-color="#ead8b0" />
				<stop offset="1" stop-color="#d9c08e" />
			</radialGradient>
		</defs>
		<rect x="1" y="1" width="98" height="138" rx="8" fill="url(#pp-{uid})" />
		<rect x="5" y="5" width="90" height="130" rx="5" fill="none" stroke="#3b2616" stroke-width="1" opacity="0.45" />
		<!-- Clipped to the inner frame, so the cloaks end cleanly at the card's edge. -->
		<clipPath id="in-{uid}"><rect x="5" y="5" width="90" height="130" rx="5" /></clipPath>
		<g clip-path="url(#in-{uid})">{@render portrait()}</g>
		<rect x="1" y="1" width="98" height="138" rx="8" fill="none" stroke="#8a5a22" stroke-width="2" />
	</svg>
	<span class="corner tr" style="width: {corner}px; height: {corner}px"><RoleArt {role} size={corner} /></span>
	<span class="corner bl" style="width: {corner}px; height: {corner}px"><RoleArt {role} size={corner} /></span>
</span>

<style>
	.rc {
		position: relative;
		display: inline-block;
		flex: none;
		line-height: 0;
	}
	.rc svg {
		display: block;
	}
	.rc.dim {
		opacity: 0.5;
		filter: grayscale(0.6);
	}
	.corner {
		position: absolute;
		pointer-events: none;
	}
	.corner :global(svg) {
		width: 100%;
		height: 100%;
	}
	.tr {
		top: 5%;
		right: 6%;
	}
	.bl {
		bottom: 5%;
		left: 6%;
		transform: rotate(180deg);
	}
</style>
