<script lang="ts">
	// The six of the company, drawn in code: thin ink lines and soft washes. These stand in
	// until the painted figures are ready (Figura.svelte shows those instead, once
	// figuras.json lists them). `face` frames only the head, for portraits.
	let { id, face = false }: { id: string; face?: boolean } = $props();

	// Where each one's head is: they aren't the same height.
	const heads: Record<string, [number, number]> = { bento: [80, 47], isolda: [80, 45], coruja: [80, 84], anselmo: [80, 85], dalia: [80, 58], quim: [80, 62] };
	const head = $derived(heads[id] ?? [80, 50]);
	const box = $derived(face ? `${head[0] - 32} ${head[1] - 34} 64 64` : '0 0 160 240');
</script>

{#snippet eyes(x: number, y: number, gap = 8)}
	<g stroke="none" fill="#3B3A45">
		<ellipse cx={x - gap} cy={y} rx="1.7" ry="2.4" />
		<ellipse cx={x + gap} cy={y} rx="1.7" ry="2.4" />
	</g>
	<g stroke="none" fill="#C9705A" opacity=".28">
		<ellipse cx={x - gap - 3} cy={y + 6} rx="4" ry="2.4" />
		<ellipse cx={x + gap + 3} cy={y + 6} rx="4" ry="2.4" />
	</g>
{/snippet}
{#snippet ground(w: number)}
	<ellipse cx="80" cy="229" rx={w} ry="6" fill="#3B3A45" opacity=".14" stroke="none" />
{/snippet}

<svg viewBox={box} width="100%" height="100%" fill="none" stroke="#3B3A45" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
	{#if id === 'bento'}
		{@render ground(38)}
		<!-- legs and boots -->
		<path d="M64 158 62 218h16l2-50 2 50h16l-2-60z" fill="#8B7A62" />
		<path d="M60 208h19v18H54c0-6 3-8 6-9zM81 208h19v9c3 1 6 3 6 9H81z" fill="#6E5642" />
		<!-- the padded coat, moss green -->
		<path d="M52 86c4-9 14-12 28-12s24 3 28 12l4 40-6 38c-16 6-36 6-52 0l-6-38z" fill="#8E9B6B" />
		<path d="M66 78 62 164M80 75v93M94 78l4 86M50 108c20 6 40 6 60 0M49 134c20 6 42 6 62 0" stroke="#66724A" stroke-width="1.1" />
		<path d="M54 140c18 6 34 6 52 0v8c-18 6-34 6-52 0z" fill="#7A5A3C" />
		<rect x="75" y="141" width="10" height="10" rx="2" fill="#C9A66B" />
		<!-- right arm and the sword at rest -->
		<path d="M108 88c9 5 12 22 11 40l-3 14-9-2 1-18-5-18z" fill="#7F8D5D" />
		<circle cx="112" cy="146" r="6.5" fill="#EBC6A2" />
		<path d="M113 140 122 214l4 6-1-8-8-73z" fill="#D9DEE0" />
		<path d="M104 146l18-3" stroke-width="3" />
		<!-- the round shield of boards, a bell painted on it, flaking -->
		<path d="M52 88c-9 6-12 20-11 34" stroke="#66724A" />
		<circle cx="42" cy="138" r="27" fill="#C29A66" />
		<path d="M28 115v46M42 111v54M56 115v46" stroke="#8E6B40" stroke-width="1.1" />
		<circle cx="42" cy="138" r="27" />
		<path d="M42 122c8 0 9 8 10 15l4 5H28l4-5c1-7 2-15 10-15z" fill="#E9D9B4" stroke="#8E6B40" />
		<circle cx="42" cy="146" r="3" fill="#E9D9B4" stroke="#8E6B40" />
		<path d="M33 128l4 3M49 139l4-2" stroke="#C29A66" stroke-width="2.5" />
		<!-- head -->
		<path d="M72 66v12c4 4 12 4 16 0V66z" fill="#E2B892" />
		<path d="M61 46c0-14 8-21 19-21s19 7 19 21c0 14-8 24-19 24S61 60 61 46z" fill="#EFCBA8" />
		<path d="M59 45c-3-14 6-26 22-26 15 0 23 11 20 26-3-7-5-10-9-11-8 3-18 2-23-1-5 2-8 6-10 12z" fill="#E3C277" />
		<path d="M70 21l3 9M82 19l1 11M93 23l-4 8" stroke="#B9954C" stroke-width="1.1" />
		{@render eyes(80, 48)}
		<path d="M68 41c2-1.5 4-1.5 6-.5M86 40.5c2-1 4-1 6 .5M75 60c3 1.5 7 1.5 10 0" />
		<g fill="#B9805A" stroke="none"><circle cx="72" cy="54" r=".9" /><circle cx="75.5" cy="55.5" r=".9" /><circle cx="86" cy="55" r=".9" /><circle cx="89" cy="53.5" r=".9" /></g>
	{:else if id === 'isolda'}
		{@render ground(34)}
		<!-- the worn brown cape, behind -->
		<path d="M58 78C44 110 38 170 34 212c20 8 72 8 92 0-4-42-10-102-24-134z" fill="#8A6A4F" />
		<path d="M46 150l-6 60M58 170l-4 46M112 150l8 60M102 172l4 44" stroke="#64492F" stroke-width="1.1" />
		<!-- legs, patched boots -->
		<path d="M68 150 66 214h12l3-46 3 46h12l-3-64z" fill="#6B6A60" />
		<path d="M64 192h15v32H58c0-6 3-8 6-9zM82 192h15v23c3 1 6 3 6 9H82z" fill="#7A5A3C" />
		<path d="M67 200h6v7h-6zM88 206h6v6h-6z" fill="#A8835A" stroke-width="1" />
		<!-- tunic -->
		<path d="M62 80c8-6 28-6 36 0l3 40-2 42c-12 4-26 4-38 0l-2-42z" fill="#C9BBA0" />
		<path d="M61 126c12 4 26 4 38 0v7c-12 4-26 4-38 0z" fill="#5E4A3A" />
		<path d="M80 78v48" stroke="#A3926F" stroke-width="1.1" />
		<!-- cape over the shoulders -->
		<path d="M56 88c2-12 12-16 24-16s22 4 24 16c-8 9-16 12-24 12s-16-3-24-12z" fill="#9A785A" />
		<circle cx="80" cy="93" r="4" fill="#B08D57" />
		<!-- arm with the falchion, resting point down -->
		<path d="M103 92c8 8 9 24 7 40l-8 1-3-28z" fill="#B5A684" />
		<circle cx="106" cy="137" r="5.5" fill="#D9A983" />
		<path d="M108 141c10 20 12 44 6 66-3-22-6-44-12-62z" fill="#D3D8D8" />
		<path d="M99 143l14-4" stroke-width="2.8" />
		<!-- head -->
		<path d="M73 62v13c4 3 10 3 14 0V62z" fill="#CC9C76" />
		<path d="M62 44c0-13 7-20 18-20s18 7 18 20c0 13-8 23-18 23S62 57 62 44z" fill="#DDB08A" />
		<path d="M60 46c-3-16 6-27 20-27s23 11 20 27c-2-6-5-11-10-14-9 1-18 0-22-2-4 4-7 9-8 16z" fill="#33323C" />
		<path d="M70 23c-3 3-6 8-7 13M91 22c3 3 5 7 6 12" stroke="#A9A9B2" stroke-width="1.6" />
		<!-- the braid, over a shoulder -->
		<path d="M97 44c6 6 7 14 5 22l-1 34c0 6-6 6-7 0l1-32c-1-8 0-16 2-24z" fill="#33323C" />
		<path d="M95 68l7 4M95 77l7 4M95 86l6 4M94 95l6 3" stroke="#8D8D98" stroke-width="1.2" />
		<path d="M93 101h9" stroke="#B5524A" stroke-width="2.5" />
		{@render eyes(80, 46, 7.5)}
		<path d="M69 40.5c2-1 5-1 6.5 0M84.5 40.5c2-1 4.5-1 6.5 0M76 57.5h8" />
		<path d="M83 61l4 4" stroke="#A55D4A" stroke-width="1.3" />
	{:else if id === 'coruja'}
		{@render ground(30)}
		<!-- the bow, on her back -->
		<path d="M116 96c22 22 22 82 2 112" stroke="#7A5A3C" stroke-width="3.4" />
		<path d="M116 96 118 208" stroke-width=".9" />
		<!-- legs -->
		<path d="M68 178 67 216h11l2-30 2 30h11l-1-38z" fill="#7C6F5B" />
		<path d="M65 208h14v18H60c0-6 3-7 5-8zM81 208h14v10c2 1 5 2 5 8H81z" fill="#5E4A3A" />
		<!-- the coat, too big for her -->
		<path d="M56 118c6-9 14-11 24-11s18 2 24 11c6 22 9 52 10 78-22 8-46 8-68 0 1-26 4-56 10-78z" fill="#8FA0A8" />
		<path d="M80 110v92M66 118c-5 22-8 48-9 78M94 118c5 22 8 48 9 78" stroke="#64757E" stroke-width="1.1" />
		<path d="M61 172h12v12H60zM88 172h12l1 12H88z" fill="#7E9099" stroke-width="1.1" />
		<circle cx="84" cy="136" r="1.8" fill="#3B3A45" /><circle cx="84" cy="154" r="1.8" fill="#3B3A45" />
		<!-- rolled sleeves -->
		<path d="M56 120c-10 10-14 28-13 44h13c0-14 2-26 6-36z" fill="#8FA0A8" />
		<path d="M41 158h16v8H41z" fill="#D9CFB8" />
		<path d="M104 120c10 10 14 28 13 44h-13c0-14-2-26-6-36z" fill="#8FA0A8" />
		<path d="M103 158h16v8h-16z" fill="#D9CFB8" />
		<circle cx="49" cy="171" r="5" fill="#DDB08A" /><circle cx="111" cy="171" r="5" fill="#DDB08A" />
		<!-- scarf of a collar -->
		<path d="M62 108c10 8 26 8 36 0l2 8c-12 9-28 9-40 0z" fill="#B8673A" />
		<!-- head -->
		<path d="M60 84c0-14 8-22 20-22s20 8 20 22c0 13-8 23-20 23S60 97 60 84z" fill="#E8C09A" />
		<path d="M57 90c-6-20 4-34 24-34 19 0 28 13 22 33-2-5-3-9-5-12l-4 5-3-8-6 6-5-7-7 7-4-6-5 8-4-3c-1 4-2 7-3 11z" fill="#4A4048" />
		<path d="M60 66l-6-3M68 58l-3-6M94 59l5-5M102 69l6-2" stroke="#4A4048" stroke-width="2.6" />
		<!-- the feather -->
		<path d="M97 62c4-13 11-19 19-21 1 10-6 20-15 25z" fill="#C9A66B" />
		<path d="M99 64c5-7 9-13 15-20" stroke="#7A5A3C" stroke-width="1.1" />
		{@render eyes(80, 86, 8.5)}
		<path d="M68 78.5l6 1.5M92 78.5l-6 1.5M76 98c3 2 6 1.5 8-.5" />
		<path d="M66 93l6-2M67 96l4-1M90 91c2 0 4 1 5 2" stroke="#6B6A78" stroke-width="1.8" opacity=".55" />
	{:else if id === 'anselmo'}
		{@render ground(36)}
		<!-- the student's robe, blue, open over the apron -->
		<path d="M50 126c4-12 16-16 30-16s26 4 30 16c7 28 10 62 11 96-26 8-56 8-82 0 1-34 4-68 11-96z" fill="#7E95B5" />
		<path d="M66 116c-5 34-6 70-6 108h40c0-38-1-74-6-108-8 6-20 6-28 0z" fill="#F0E8D6" />
		<path d="M66 116c-5 34-6 70-6 108M94 116c5 34 6 70 6 108M64 160h32" stroke="#55698A" stroke-width="1.2" />
		<path d="M68 176c4 3 8 3 11 0M84 190c3 2 7 2 9 0M70 204c4 2 8 2 10 0" stroke="#C9BFA6" stroke-width="2.2" />
		<path d="M56 219h16v8H54zM88 219h16l2 8H88z" fill="#6E5642" />
		<!-- sleeves, and a book held to the chest -->
		<path d="M52 124c-9 10-12 24-10 38 8 6 20 6 28 0l-2-16z" fill="#7089AB" />
		<path d="M108 124c9 10 12 24 10 38-8 6-20 6-28 0l2-16z" fill="#7089AB" />
		<path d="M62 142l18 4 18-4v28l-18 4-18-4z" fill="#A9583F" />
		<path d="M80 146v28M67 150l8 2M85 152l8-2" stroke="#E9D9B4" stroke-width="1.1" />
		<circle cx="64" cy="163" r="5.5" fill="#EFCBA8" /><circle cx="96" cy="163" r="5.5" fill="#EFCBA8" />
		<!-- head, bald -->
		<path d="M58 84c0-15 9-24 22-24s22 9 22 24c0 14-9 25-22 25S58 98 58 84z" fill="#F0CDAC" />
		<path d="M58 88c-4-1-6 7-1 9M102 88c4-1 6 7 1 9" fill="#E8BF9B" />
		<path d="M59 80c-2 2-3 5-2 8M101 80c2 2 3 5 2 8" stroke="#EDEBE4" stroke-width="4" />
		<path d="M68 68c3-3 7-4 10-4" stroke="#fff" stroke-width="2" opacity=".7" />
		{@render eyes(80, 85, 8.5)}
		<circle cx="71.5" cy="85" r="6.8" fill="#fff" fill-opacity=".3" /><circle cx="88.5" cy="85" r="6.8" fill="#fff" fill-opacity=".3" />
		<path d="M78.3 85h3.4M64.7 84l-5-1M95.3 84l5-1" />
		<path d="M80 93c-4-2-15 0-18 7 5 3 13 3 18-1 5 4 13 4 18 1-3-7-14-9-18-7z" fill="#F6F4EE" />
		<path d="M67 76c2-2 5-2 7-1M86 75c2-1 5-1 7 1" stroke="#EDEBE4" stroke-width="3" />
	{:else if id === 'dalia'}
		{@render ground(34)}
		<!-- the cream habit -->
		<path d="M56 96c4-12 14-15 24-15s20 3 24 15c8 34 13 82 15 126-26 8-52 8-78 0 2-44 7-92 15-126z" fill="#EFE3CB" />
		<path d="M66 120c-4 34-7 70-8 104M94 120c4 34 7 70 8 104M80 140v87" stroke="#CDBD9B" stroke-width="1.2" />
		<path d="M60 132c13 5 27 5 40 0l2 10c-14 5-30 5-44 0z" fill="#C98B3C" />
		<path d="M88 140l5 44 7-3-4-42z" fill="#C98B3C" />
		<!-- arms -->
		<path d="M57 96c-9 12-12 30-9 48 6 4 12 3 16-2l-2-22z" fill="#E6D8BB" />
		<path d="M103 96c9 10 14 22 16 34 0 6-8 8-14 4l-8-16z" fill="#E6D8BB" />
		<circle cx="55" cy="148" r="5.5" fill="#D9A983" />
		<!-- the hand bell, raised a little -->
		<circle cx="116" cy="134" r="5.5" fill="#D9A983" />
		<path d="M117 128v-9" stroke-width="3" />
		<path d="M117 101c-8 0-9 7-10 13l-3 5h26l-3-5c-1-6-2-13-10-13z" fill="#C9A24E" transform="rotate(180 117 111)" />
		<path d="M108 103c5 2 13 2 18 0" stroke="#8E6B2C" stroke-width="1.1" />
		<path d="M133 101c2 3 2 7 0 10M138 98c3 5 3 11 0 16" stroke="#C98B3C" stroke-width="1.2" />
		<!-- head: curls under a kerchief -->
		<path d="M58 60c-7 6-8 18-2 24 6 3 10-1 10-6zM102 60c7 6 8 18 2 24-6 3-10-1-10-6z" fill="#8C4A2F" />
		<path d="M55 68c3 0 5 2 5 5M56 78c3-1 5 0 6 2M105 68c-3 0-5 2-5 5M104 78c-3-1-5 0-6 2" stroke="#5E2F1E" stroke-width="1.1" />
		<path d="M73 74v12c4 4 10 4 14 0V74z" fill="#C99470" />
		<path d="M62 57c0-13 7-20 18-20s18 7 18 20-8 23-18 23-18-10-18-23z" fill="#DBA982" />
		<path d="M62 56c2-6 6-9 9-9 6 3 14 2 18 0 4 1 8 4 9 9 4-16-4-27-18-27S58 40 62 56z" fill="#8C4A2F" />
		<path d="M59 50c-1-15 8-24 21-24s22 9 21 24c-12-9-30-9-42 0z" fill="#D9785A" />
		<path d="M64 42c10-6 22-6 32 0M99 44l9 9-6 4-4-8" fill="none" stroke="#A9502F" stroke-width="1.2" />
		{@render eyes(80, 59, 7.8)}
		<path d="M69 53c2-1.5 4.5-1.5 6 0M85 53c2-1.5 4.5-1.5 6 0M74 69c3 3.5 9 3.5 12 0" />
	{:else}
		{@render ground(38)}
		<!-- the pack, taller than he is, with pans hanging -->
		<path d="M46 60c0-22 68-22 68 0l4 96c-24 8-52 8-76 0z" fill="#A8835A" />
		<path d="M44 84c24 7 48 7 72 0M43 118c24 7 50 7 74 0" stroke="#6E4F31" stroke-width="3" />
		<path d="M52 40c4-18 14-26 28-27 14 1 24 9 28 27-18-8-38-8-56 0z" fill="#7F9A8A" />
		<path d="M52 40c4-7 8-10 14-11M108 40c-4-7-8-10-14-11" stroke="#54705F" stroke-width="1.1" />
		<circle cx="126" cy="104" r="11" fill="#8D8F98" /><path d="M126 93V80M121 104a5 5 0 0 1 5-5" stroke-width="2" />
		<path d="M28 96h20c0 8-4 12-10 12s-10-4-10-12zM38 96V84" fill="#B08D57" stroke-width="1.6" />
		<circle cx="124" cy="134" r="8" fill="#B08D57" /><path d="M124 126v-8" stroke-width="2" />
		<!-- legs -->
		<path d="M66 164 64 216h13l3-42 3 42h13l-2-52z" fill="#5F6E7C" />
		<path d="M61 210h17v16H56c0-6 3-7 5-8zM82 210h17v8c2 1 5 2 5 8H82z" fill="#7A5A3C" />
		<!-- shirt, and the vest of many patches -->
		<path d="M58 98c5-9 12-11 22-11s17 2 22 11l3 34-3 38c-14 4-30 4-44 0l-3-38z" fill="#F0E6D2" />
		<path d="M58 98c4-7 9-10 14-10l3 82c-6 0-12-1-17-2l-3-36zM102 98c-4-7-9-10-14-10l-3 82c6 0 12-1 17-2l3-36z" fill="#B5674A" />
		<path d="M60 118h9v10h-9zM91 140h9v10h-9z" fill="#D9B37A" stroke-width="1" />
		<path d="M61 146h8v9h-8zM92 112h8v9h-8z" fill="#7F9A8A" stroke-width="1" />
		<!-- arms: one hand on a strap, the other open -->
		<path d="M58 100c-9 8-13 22-11 36l10 2 5-20z" fill="#E8DCC4" />
		<path d="M102 100c9 8 13 22 11 36l-10 2-5-20z" fill="#E8DCC4" />
		<circle cx="52" cy="142" r="5.5" fill="#D9A983" /><circle cx="108" cy="142" r="5.5" fill="#D9A983" />
		<path d="M66 90 62 128M94 90l4 38" stroke="#6E4F31" stroke-width="3" />
		<!-- head, the straw hat -->
		<path d="M74 78v11c4 3 8 3 12 0V78z" fill="#C99470" />
		<path d="M64 63c0-10 6-17 16-17s16 7 16 17c0 12-7 21-16 21s-16-9-16-21z" fill="#DBA982" />
		<path d="M63 62c0 5 1 8 2 10M97 62c0 5-1 8-2 10" stroke="#4A3A30" stroke-width="3.2" />
		<path d="M44 55c8-7 20-9 36-9s28 2 36 9c-10 5-62 5-72 0z" fill="#E3C277" />
		<path d="M62 48c0-16 6-22 18-22s18 6 18 22c-10 4-26 4-36 0z" fill="#E9CD8A" />
		<path d="M62 45c10 4 26 4 36 0" stroke="#8C4A2F" stroke-width="3.4" />
		<path d="M54 54c4 2 10 3 16 3M106 54c-4 2-10 3-16 3M70 32c5 2 15 2 20 0" stroke="#B9954C" stroke-width="1.1" />
		{@render eyes(80, 64, 6.8)}
		<path d="M80 73c-3-2-7-1.5-10 1.5M80 73c3-2 7-1.5 10 1.5" stroke="#4A3A30" stroke-width="2" />
		<path d="M76 78.5c3 1.5 6 1 8-1" />
	{/if}
</svg>

<style>
	svg {
		display: block;
	}
</style>
