<script lang="ts">
	// Every creature of the road, drawn in code in 200×200: calm poses, thin ink, soft washes.
	// Like Heroi.svelte, these stand in until the painted figures are ready.
	let { id }: { id: string } = $props();

	interface Beast {
		coat: string;
		belly: string;
		ink?: string;
		tail: 'raposa' | 'lobo' | 'lince';
		ears: 'ponta' | 'tufo';
		eye?: string;
		lean?: boolean;
		mane?: boolean;
		spots?: boolean;
	}
	const beasts: Record<string, Beast> = {
		raposa_gatuna: { coat: '#C9703F', belly: '#F0E2C8', tail: 'raposa', ears: 'ponta' },
		lobo_de_cobre: { coat: '#B0703F', belly: '#D9A877', tail: 'lobo', ears: 'ponta', mane: true },
		lobo_claro: { coat: '#D8CDB8', belly: '#F2EBDC', tail: 'lobo', ears: 'ponta', mane: true },
		lobo_magro: { coat: '#7F8894', belly: '#B9C1C8', tail: 'lobo', ears: 'ponta', lean: true, eye: '#F2C14E' },
		uivante: { coat: '#A9BCCB', belly: '#E4ECF1', tail: 'lobo', ears: 'ponta', mane: true, eye: '#E8F4FA' },
		lince_das_neves: { coat: '#DDE1E2', belly: '#F6F7F6', tail: 'lince', ears: 'tufo', spots: true }
	};
	const beast = $derived(beasts[id]);
</script>

{#snippet ground(w: number, y = 184)}
	<ellipse cx="100" cy={y} rx={w} ry="7" fill="#3B3A45" opacity=".13" stroke="none" />
{/snippet}
{#snippet dots(x: number, y: number, gap: number, r = 2.4, color = '#3B3A45')}
	<g fill={color} stroke="none"><circle cx={x - gap} cy={y} {r} /><circle cx={x + gap} cy={y} {r} /></g>
{/snippet}
{#snippet snow()}
	<g fill="#fff" stroke="none" opacity=".9">
		<circle cx="24" cy="40" r="2.5" /><circle cx="46" cy="18" r="1.8" /><circle cx="176" cy="34" r="2.4" /><circle cx="160" cy="70" r="1.7" /><circle cx="18" cy="104" r="2" /><circle cx="184" cy="112" r="2.2" /><circle cx="34" cy="150" r="1.7" />
	</g>
{/snippet}

<svg viewBox="0 0 200 200" width="100%" height="100%" fill="none" stroke="#3B3A45" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
	{#if beast}
		{@render ground(70)}
		<!-- far legs, tail, body, near legs, head -->
		<g fill={beast.coat}>
			<path d="M92 124 94 180h10l3-54zM136 122c-2 20-4 38-2 58h11c0-22 5-38 5-58z" opacity=".75" />
			{#if beast.tail === 'raposa'}
				<path d="M160 104c24-10 38 10 28 42-2 8-8 12-14 8-8-6-4-22-18-34z" />
				<path d="M188 138c-1 11-7 20-14 16-3-2-4-6-5-11 7 3 14 1 19-5z" fill={beast.belly} />
			{:else if beast.tail === 'lobo'}
				<path d="M160 100c18 0 26 18 22 48-3 8-9 6-11-1-1-14-6-22-14-28z" />
			{:else}
				<path d="M162 100c8-4 14 0 13 8-2 5-8 6-13 4z" />
			{/if}
			{#if beast.lean}
				<path d="M58 98c16-10 50-8 82-10 20 0 28 12 26 30-4 6-10 8-16 8-18-16-40-12-58 4-20 2-36-10-34-32z" />
				<path d="M104 92c-3 8-3 16-1 24M116 91c-3 8-3 14-1 21M128 91c-2 7-2 13 0 19" stroke-width="1.2" />
			{:else}
				<path d="M58 96c16-10 50-10 82-8 20 1 28 12 26 32-2 12-34 18-60 17-28-1-50-12-48-41z" />
				<path d="M72 126c20 12 60 14 84 4-10 10-70 12-84-4z" fill={beast.belly} stroke="none" />
			{/if}
			<path d="M72 116 70 180h13l7-52zM148 110c8 20-6 40-2 70h13c-2-22 9-42 7-66z" />
			{#if beast.mane}
				<path d="M88 64c14 6 24 18 26 34-6-3-10-3-12-1 0 8-2 14-6 20-4-4-8-5-11-3-3 6-7 9-12 11-2-5-6-8-10-9l4-20z" />
			{/if}
			<path d="M62 62 58 34l17 22zM80 58l8-26 7 32z" />
			<path d="M88 62c-16-10-36-4-42 12L26 86c-4 4-2 10 4 11l22 2c8 8 20 10 30 7 14-8 16-32 6-44z" />
		</g>
		<path d="M26 88c2 6 14 11 27 11 6 5 14 8 22 8-2-8-12-14-24-13-10 0-18-2-25-6z" fill={beast.belly} stroke="none" />
		{#if beast.ears === 'tufo'}
			<path d="M58 34 54 22M88 32l4-13" stroke-width="2.6" />
			<path d="M60 100c-4 8-10 12-14 12M70 105c-2 8-6 14-10 16" />
		{/if}
		{#if beast.spots}
			<g fill="#9AA6AC" stroke="none"><circle cx="104" cy="100" r="3.5" /><circle cx="122" cy="106" r="3" /><circle cx="138" cy="98" r="3.5" /><circle cx="150" cy="110" r="3" /><circle cx="112" cy="116" r="2.5" /><circle cx="132" cy="118" r="2.5" /></g>
		{/if}
		<path d="M50 78c3-3 8-3 11 0-3 4-8 4-11 0z" fill={beast.eye ?? '#3B3A45'} />
		<circle cx="27" cy="88" r="3" fill="#3B3A45" stroke="none" />
		<path d="M31 95c8 0 14-1 20-5" stroke-width="1.2" />
		{#if id === 'uivante'}
			{@render snow()}
			<path d="M6 70c18-6 22 6 12 8M10 118c24-8 34 4 20 8M150 46c18-8 30 0 20 8M168 160c14-6 24 0 16 6" stroke="#8FA9BB" />
		{/if}
	{:else if id === 'espantalho_torto'}
		{@render ground(36)}
		<g transform="rotate(-6 100 184)">
			<path d="M97 60h7v124h-7z" fill="#8E6B40" />
			<path d="M34 96 168 78l1 6-134 18z" fill="#8E6B40" />
			<path d="M58 84c20-10 62-14 84-10l6 24-18 6 4 44c-18 8-46 10-66 4l2-44-16 4z" fill="#8FA0A8" />
			<path d="M84 108h12v12H84zM112 124h12v12h-12z" fill="#D9785A" stroke-width="1.2" />
			<path d="M66 152c-2 10-6 14-8 20M80 154c0 8-2 14-3 20M96 154l1 20M114 152c2 8 2 12 4 18M130 148c4 8 6 10 10 16M36 98l-14 4M36 94l-12-6M36 102l-10 10M168 78l12-6M170 82l14 1M168 86l10 9" stroke="#C9A24E" stroke-width="2.4" />
			<path d="M80 50c0-14 8-22 21-22s21 8 21 22-8 24-21 24-21-10-21-24z" fill="#E3CFA2" />
			<path d="M62 38c20 8 58 8 78-2-10-4-18-6-20-8l-6-22c-8-4-16-4-24 2l-6 22c-4 4-12 4-22 8z" fill="#7A5A3C" />
			<path d="M84 26c10 4 22 4 32 0" stroke="#B5524A" stroke-width="3" />
			<path d="M89 46l6 6M95 46l-6 6M108 46l6 6M114 46l-6 6M90 62c6 4 16 4 22-1M94 60v5M101 61v5M108 60v5" />
		</g>
	{:else if id === 'corvo_do_restolho'}
		{@render ground(34)}
		<path d="M92 140 90 180M106 140l3 40M90 180l-10 3M90 180l8 4M109 180l-8 4M109 180l11 2" stroke-width="2.4" />
		<path d="M66 74c-10 30 0 66 34 70 26 2 40-10 48-22l32 34c0-34-18-66-46-80-10-6-20-10-30-10z" fill="#5A5B6B" />
		<path d="M98 88c24 4 42 22 54 46-14 6-34 4-46-10-8-10-10-24-8-36z" fill="#6E7083" />
		<path d="M108 102l24 22M106 112l18 16" stroke-width="1.2" />
		<path d="M62 60c0-16 12-26 27-26s26 11 25 27c0 16-12 25-27 24S62 76 62 60z" fill="#5A5B6B" />
		<path d="M63 56 34 66c8 6 20 9 31 9z" fill="#C9A24E" />
		<circle cx="79" cy="56" r="4.5" fill="#F4EDE0" /><circle cx="78" cy="56" r="1.8" fill="#3B3A45" />
		<path d="M92 34l6-12M99 36l12-9" stroke-width="2.4" />
		<path d="M34 66c-10 8-12 20-10 32M24 98l-5-6M24 90l6-4" stroke="#C9A24E" stroke-width="2" />
	{:else if id === 'javali_ruivo'}
		{@render ground(72)}
		<path d="M78 134 80 180h12l2-44zM140 132l2 48h12l4-52z" fill="#7F4A2E" />
		<path d="M46 98c8-34 46-50 82-44 36 4 54 30 50 62-2 24-34 34-70 34-38 0-64-14-62-52z" fill="#A85F3A" />
		<path d="M64 62l-4-15 13 9 1-16 12 12 4-15 10 13 7-14 8 15 10-11 4 15 12-8 2 15 12-4-2 15" fill="#7F4A2E" />
		<path d="M62 134 60 180h13l5-40zM154 122c6 20-2 40 0 58h13c0-18 8-40 10-60z" fill="#A85F3A" />
		<path d="M94 78c-20-14-46-6-56 16l-16 12c-4 12 2 24 12 26l18 0c18 8 38 2 46-14 8-16 6-32-4-40z" fill="#B76C44" />
		<path d="M22 106c-4 12 2 24 12 26 6-4 8-22 0-30z" fill="#D9A083" />
		<circle cx="26" cy="116" r="1.8" fill="#3B3A45" /><circle cx="28" cy="124" r="1.8" fill="#3B3A45" />
		<path d="M42 130c-6-4-8-12-6-20 4 6 8 10 14 12z" fill="#F4EDE0" />
		<path d="M84 72l12-18 8 24z" fill="#7F4A2E" />
		<circle cx="60" cy="98" r="2.8" fill="#3B3A45" /><path d="M54 90l12 3" />
		<path d="M176 100c10 0 12 10 6 14" stroke-width="2.4" />
	{:else if id === 'salteador' || id === 'carvoeiro_renegado'}
		{@const coal = id !== 'salteador'}
		{@render ground(44)}
		<path d="M82 130 78 182h15l6-40 6 40h15l-4-52z" fill={coal ? '#4F4A4C' : '#6E6455'} />
		<path d="M68 76c8-10 56-10 64 0l6 60c-24 8-52 8-76 0z" fill={coal ? '#6B5650' : '#7F8D6B'} />
		<path d="M64 118c24 8 48 8 72 0v8c-24 8-48 8-72 0z" fill="#5E4A3A" />
		<path d="M70 78c-14 10-20 28-18 48l12-1 6-24zM130 78c14 8 22 20 24 36l-12 6-12-20z" fill={coal ? '#5C4843' : '#6F7D5B'} />
		<circle cx="58" cy="130" r="7" fill="#D9A983" /><circle cx="150" cy="120" r="7" fill="#D9A983" />
		{#if coal}
			<!-- a long ember, still lit -->
			<path d="M154 124 172 60l-7-3-19 62z" fill="#3B3A45" />
			<path d="M166 62c-6-14 2-20 4-32 10 10 14 22 6 34z" fill="#E07B39" /><path d="M169 58c-2-7 2-10 3-15 4 6 4 12 1 16z" fill="#F2C14E" stroke="none" />
			<path d="M82 90l8 12M116 92l-8 12M92 134l6 8" stroke="#3B3A45" opacity=".5" stroke-width="3" />
		{:else}
			<path d="M50 136 34 88c-4-12 10-16 14-6l12 52z" fill="#A8835A" />
			<path d="M40 88l6-2M43 98l6-2" stroke-width="1.2" />
			<path d="M88 78c6 14 18 14 24 0" fill="#B5524A" />
		{/if}
		<path d="M80 50c0-14 8-22 20-22s20 8 20 22c0 13-8 24-20 24S80 63 80 50z" fill="#E0B48D" />
		{#if coal}
			<path d="M78 46c2-18 10-24 22-24s20 6 22 24c-14-6-30-6-44 0z" fill="#3F3B40" />
			<path d="M82 58c2 16 8 24 18 24s16-8 18-24c-6 4-10 2-18 2s-12 2-18-2z" fill="#3F3B40" />
			<path d="M88 40l6 2M106 42l6-2" stroke="#E07B39" />
		{:else}
			<path d="M76 54c-4-22 8-34 24-34s28 12 24 34c-6-12-14-16-24-16s-18 4-24 16z" fill="#6F7D5B" />
			<path d="M81 56c4 14 10 18 19 18s15-4 19-18c-12 5-26 5-38 0z" fill="#B5524A" />
		{/if}
		{@render dots(100, 49, 7.5)}
		<path d="M88 43l8 2M112 43l-8 2" />
	{:else if id === 'ceifador_de_palha'}
		{@render ground(66)}
		<!-- a sheaf as tall as a house, with a scythe -->
		<path d="M64 88c-16 32-26 66-30 98 40 8 92 8 132 0-4-32-14-66-30-98z" fill="#DDB863" />
		<path d="M60 110c-8 24-14 50-18 74M78 104c-6 28-10 56-12 84M100 102v88M122 104c6 28 10 56 12 84M140 110c8 24 14 50 18 74" stroke="#A8822F" stroke-width="1.3" />
		<path d="M54 120c30 12 62 12 92 0l3 10c-32 12-66 12-98 0z" fill="#8E6B40" />
		<path d="M62 92c12-16 64-16 76 0 4 16-10 26-38 26S58 108 62 92z" fill="#C9A24E" />
		<path d="M66 98c-22 0-34 16-38 34l12 2c6-12 16-18 28-18zM134 98c18 0 30 10 36 24l-10 6c-8-8-18-12-28-12z" fill="#DDB863" />
		<path d="M28 132l-10 8M30 136l-6 12M36 136l0 12M168 122l12 0M166 128l10 8" stroke="#A8822F" stroke-width="2.4" />
		<path d="M170 122 150 18" stroke="#6E4F31" stroke-width="5" />
		<path d="M150 18C120-2 78 6 60 34c26-14 58-12 92-4z" fill="#C6CDD0" />
		<path d="M76 66c0-16 10-25 24-25s24 9 24 25c0 14-10 24-24 24S76 80 76 66z" fill="#E9D9B4" />
		<path d="M74 60c4-20 12-28 26-28s22 8 26 28l8-6-4-14 6-8-12-2-4-12-10 6-10-8-10 8-10-6-4 12-12 2 6 8-4 14z" fill="#C9A24E" />
		<path d="M86 62c4-4 8-4 11 0-3 4-8 4-11 0zM103 62c4-4 8-4 11 0-3 4-8 4-11 0z" fill="#3B3A45" />
		<path d="M88 77c8 4 16 4 24 0M94 76v5M100 77v5M106 76v5" />
	{:else if id === 'urso_sonolento'}
		{@render ground(72)}
		<path d="M34 176c-8-40 6-88 44-104 32-12 74-4 88 30 12 28 10 56 6 76-40 10-98 10-138-2z" fill="#8A6A4F" />
		<path d="M62 176c-4-28 6-56 34-60 28 2 40 30 36 62-22 5-48 5-70-2z" fill="#B08E6C" />
		<path d="M42 132c-14 8-22 24-18 42 10 8 22 6 30 0 2-14 2-28-2-40zM160 130c14 10 20 26 16 44-10 8-22 6-30 0-2-14-2-28 4-42z" fill="#79593F" />
		<path d="M30 176v5M37 178v5M44 177v5M156 177v5M163 178v5M170 176v5" stroke-width="2.2" />
		<circle cx="68" cy="44" r="13" fill="#8A6A4F" /><circle cx="68" cy="45" r="6" fill="#B08E6C" stroke="none" />
		<circle cx="128" cy="42" r="13" fill="#8A6A4F" /><circle cx="128" cy="43" r="6" fill="#B08E6C" stroke="none" />
		<path d="M54 74c0-26 18-40 44-40s46 14 46 40-20 40-46 40-44-14-44-40z" fill="#8F6F53" />
		<path d="M76 88c0-12 8-18 22-18s23 6 23 18-10 18-23 18-22-6-22-18z" fill="#C9AA86" />
		<path d="M91 80c4-3 10-3 14 0-1 6-4 8-7 8s-6-2-7-8z" fill="#3B3A45" />
		<path d="M98 88v6M90 98c5 3 11 3 16 0" />
		<path d="M68 68c4 4 10 4 14 0M114 67c4 4 10 4 14 0" stroke-width="2.2" />
		<path d="M150 40h10l-10 12h10M164 20h13l-13 15h13" stroke="#6B6A78" />
	{:else if id === 'cogumelo_andante'}
		{@render ground(40)}
		<path d="M82 166c-2 10-10 14-18 16h26zM118 166c2 10 10 14 18 16h-26z" fill="#D9CBB0" />
		<path d="M76 100c-4 30-8 54-2 70 16 8 36 8 52 0 6-16 2-40-2-70z" fill="#EFE3CB" />
		<path d="M26 100c2-46 36-72 74-72s72 26 74 72c-24 14-46 14-74 14s-52 0-74-14z" fill="#B8673A" />
		<path d="M26 100c24 14 46 14 74 14s50 0 74-14c-20-4-46-6-74-6s-54 2-74 6z" fill="#E3CFA2" />
		<path d="M60 99l4 12M80 97l2 15M100 96v17M120 97l-2 15M140 99l-4 12" stroke-width="1.2" />
		<g fill="#F0E2C8" stroke="none"><ellipse cx="70" cy="58" rx="11" ry="8" /><ellipse cx="112" cy="46" rx="9" ry="6" /><ellipse cx="140" cy="74" rx="10" ry="7" /><ellipse cx="98" cy="76" rx="7" ry="5" /><ellipse cx="48" cy="82" rx="6" ry="4" /></g>
		{@render dots(100, 134, 11, 2.8)}
		<path d="M94 146c4 2 8 2 12 0" />
		<path d="M74 136c-10 2-16 8-18 16M126 136c10 2 16 8 18 16" stroke-width="2.6" />
		<g fill="#8E9B6B" stroke="none" opacity=".6"><circle cx="24" cy="130" r="3" /><circle cx="36" cy="146" r="2" /><circle cx="172" cy="128" r="3" /><circle cx="162" cy="148" r="2" /><circle cx="180" cy="112" r="2" /></g>
	{:else if id === 'tecela_de_folhas'}
		{@render ground(60)}
		<path d="M150 6v40M42 14l108 32M150 46l40-22M150 46l36 20" stroke="#B9B2A4" stroke-width="1.1" />
		<g stroke-width="3"><path d="M76 112C48 92 32 106 22 146M80 122c-26-4-36 14-40 52M88 130c-14 10-20 28-18 50M124 112c28-20 44-6 54 34M120 122c26-4 36 14 40 52M112 130c14 10 20 28 18 50" /></g>
		<path d="M64 74c0-26 16-42 40-42s42 16 42 42-18 42-42 42-40-16-40-42z" fill="#B8673A" />
		<path d="M74 46c12 6 14 22 6 36-12-6-16-22-6-36zM104 34c12 10 12 26 2 38-12-10-12-26-2-38zM134 48c4 14-2 28-14 34-6-14 0-28 14-34zM86 84c14-2 26 6 30 20-14 4-26-4-30-20z" fill="#D9B37A" />
		<path d="M75 48l5 32M105 36v34M133 50l-12 30M88 86l26 17" stroke-width="1.1" />
		<path d="M80 122c0-14 8-20 20-20s20 6 20 20-8 22-20 22-20-8-20-22z" fill="#8C4A2F" />
		{@render dots(100, 122, 6, 3, '#F2C14E')}
		{@render dots(100, 114, 9, 1.9, '#F2C14E')}
		<path d="M94 140l-3 9M106 140l3 9" stroke-width="2.4" />
	{:else if id === 'velha_galhada'}
		{@render ground(72)}
		<!-- an old stag, moss on its back and a small wood for antlers -->
		<path d="M72 128 74 184h12l4-54zM138 124l4 60h12l2-60z" fill="#6E5642" />
		<path d="M52 104c12-16 54-16 90-14 24 0 34 14 32 34-4 18-38 24-68 22-34 0-58-16-54-42z" fill="#8A7358" />
		<path d="M66 92c20-10 66-10 92 0 6 6 2 12-4 10-6 8-12 6-16 0-6 8-14 8-18 0-6 8-14 8-18 0-6 8-14 8-18 0-8 4-20 0-18-10z" fill="#8E9B6B" />
		<path d="M58 124 56 184h14l8-52zM156 116c6 22-2 44 2 68h13c0-24 8-44 6-66z" fill="#8A7358" />
		<path d="M50 108c-6-20-4-36 6-50l24 8c-2 22 0 34 4 46z" fill="#9A8467" />
		<path d="M82 52c-12-10-32-8-38 6L26 76c-4 8 2 14 10 13l24-3c12-2 24-10 26-20z" fill="#9A8467" />
		<path d="M27 78c1 8 6 12 13 10-2-6-6-10-13-10z" fill="#3B3A45" />
		<path d="M78 54l22-6-14 16z" fill="#8A7358" />
		<g stroke="#5E4A3A" stroke-width="4"><path d="M66 50C62 30 46 26 38 8M60 34C50 32 40 34 32 28M72 48c6-20 26-22 38-40M84 30c10 0 20 4 30 0M96 22c0-8-2-12-6-18" /></g>
		<g fill="#B8673A" stroke-width="1.1"><path d="M36 6c-8 0-10 6-6 10 6 0 9-4 6-10zM30 26c-8 0-10 6-6 10 6 0 9-4 6-10zM112 6c8 0 10 6 6 10-6 0-9-4-6-10zM116 28c8 0 9 7 4 10-5 0-7-5-4-10zM88 2c-6 1-7 6-3 9 5-1 6-5 3-9zM50 14c-6 1-7 6-3 9 5-1 6-5 3-9z" /></g>
		<circle cx="52" cy="66" r="3" fill="#F2C14E" /><path d="M46 58c4-2 8-2 12 1" />
		<path d="M52 88c-2 12 2 22-2 32M60 88c0 10 4 16 2 26" stroke="#C9BFA6" stroke-width="2.6" />
	{:else if id === 'eco_da_bruma'}
		<path d="M20 170c30-14 60 6 90-4s50-6 74 4" stroke="#A9B6BC" stroke-width="3" opacity=".6" />
		<path d="M66 176c-10-30-4-60 2-88 4-30 14-50 32-50s28 20 32 50c6 28 12 58 2 88-8-10-14-10-20 0-6-10-14-10-20 0-8-10-20-10-28 0z" fill="#C3D0D3" fill-opacity=".75" stroke="#7F929A" />
		<path d="M76 92c-14 10-22 26-24 42M124 92c14 10 22 26 24 42" stroke="#7F929A" stroke-width="2.4" opacity=".7" />
		<path d="M86 68c4-6 8-6 11 0-3 5-8 5-11 0zM103 68c4-6 8-6 11 0-3 5-8 5-11 0z" fill="#51626B" stroke="none" />
		<path d="M94 86c4-4 8-4 12 0-2 8-10 8-12 0z" fill="#51626B" stroke="none" />
		<path d="M14 120c22-10 34 6 52 0M132 140c22-10 34 4 52-2M24 60c12-6 20 2 30-2" stroke="#A9B6BC" stroke-width="2.6" opacity=".7" />
	{:else if id === 'sapo_boi'}
		{@render ground(74, 180)}
		<path d="M20 148c-10-46 26-84 80-84s90 38 80 84c-4 24-36 32-80 32s-76-8-80-32z" fill="#7F9468" />
		<path d="M44 130c10-22 32-32 56-32s46 10 56 32c2 28-20 46-56 46s-58-18-56-46z" fill="#D9D2A4" />
		<path d="M30 176c-8-14-2-34 14-40 14 8 18 26 12 42zM170 176c8-14 2-34-14-40-14 8-18 26-12 42z" fill="#6F8459" />
		<circle cx="62" cy="58" r="20" fill="#7F9468" /><circle cx="138" cy="58" r="20" fill="#7F9468" />
		<circle cx="62" cy="58" r="12" fill="#F2DE9A" /><circle cx="138" cy="58" r="12" fill="#F2DE9A" />
		<path d="M53 58h18M129 58h18" stroke-width="5" />
		<path d="M38 104c34 20 90 20 124 0" stroke-width="2.2" />
		<g fill="#5F744B" stroke="none"><circle cx="34" cy="98" r="5" /><circle cx="100" cy="76" r="4" /><circle cx="84" cy="84" r="3" /><circle cx="118" cy="84" r="3.5" /><circle cx="166" cy="96" r="5" /><circle cx="28" cy="122" r="3.5" /></g>
		<path d="M10 182c12-6 18-22 14-40M18 184c4-8 4-18 0-26" stroke="#5F744B" stroke-width="2.4" />
	{:else if id === 'fogo_fatuo'}
		<circle cx="100" cy="106" r="74" fill="#BFE3DC" opacity=".25" stroke="none" />
		<circle cx="100" cy="112" r="52" fill="#BFE3DC" opacity=".38" stroke="none" />
		<path d="M100 26c6 28 44 46 44 88a44 44 0 0 1-88 0c0-20 10-30 20-42 2 8 6 12 12 14-4-22 2-42 12-60z" fill="#8FCFC4" stroke="#4F8F88" />
		<path d="M101 78c4 16 22 24 22 44a23 23 0 0 1-46 0c0-14 8-20 14-28 0 5 2 8 5 9-1-10 1-18 5-25z" fill="#EAF7F0" stroke="none" />
		{@render dots(100, 122, 8, 3)}
		<path d="M95 133c3 2 7 2 10 0" />
		<g fill="#8FCFC4" stroke="none"><circle cx="34" cy="76" r="4" /><circle cx="166" cy="70" r="5" /><circle cx="156" cy="156" r="3" /><circle cx="46" cy="160" r="3" /></g>
	{:else if id === 'cavaleiro_afogado'}
		{@render ground(52)}
		<path d="M80 134 76 182h18l6-38 6 38h18l-4-48z" fill="#7F929A" />
		<path d="M64 74c10-10 62-10 72 0l4 62c-26 8-54 8-80 0z" fill="#8FA3AA" />
		<path d="M100 70v72M66 96c22 6 46 6 68 0M64 118c24 6 48 6 72 0" stroke="#5F7279" stroke-width="1.2" />
		<path d="M50 80c4-10 22-12 26 0-2 12-20 16-26 0zM124 80c4-12 22-10 26 0-6 16-24 12-26 0z" fill="#A9BABF" />
		<path d="M140 88c10 10 14 28 12 44l-12 0-4-30z" fill="#7F929A" />
		<path d="M150 136 164 30l7-8 1 10-13 106z" fill="#A98A6B" /><path d="M160 70l5 1M157 92l5 1M154 112l5 1" stroke="#7A5A3C" stroke-width="2.4" />
		<path d="M140 134l24 4" stroke-width="4" />
		<path d="M28 92c12-6 32-6 44 0 2 36-6 54-22 64-16-10-24-28-22-64z" fill="#6F8459" />
		<path d="M32 104c10 6 24-4 38 4M32 122c10 6 22-4 34 2M40 96c4 14-2 30 6 46" stroke="#A9BE8C" stroke-width="2.6" />
		<path d="M78 48c0-18 8-28 22-28s22 10 22 28l-2 22c-12 8-28 8-40 0z" fill="#A9BABF" />
		<path d="M80 46h40v8H80z" fill="#3B3A45" /><path d="M100 22v50M90 60v8M110 60v8" stroke="#5F7279" />
		{@render dots(100, 50, 9, 2.3, '#BFE3DC')}
		<path d="M100 20c4-14 16-16 26-10-4 10-14 14-26 10z" fill="#6F8459" />
		<path d="M70 142c-2 10 2 16 0 24M126 142c2 8-2 14 0 22M92 72c-2 10 2 14 0 22" stroke="#8FB0A0" stroke-width="2.4" />
	{:else if id === 'garca_cinzenta'}
		{@render ground(40)}
		<path d="M96 128v52M114 126l2 54M96 180l-12 3M96 180l9 4M116 180l-10 4M116 180l12 2" stroke="#8E7B52" stroke-width="2.8" />
		<path d="M68 100c10-20 46-26 72-12 16 10 34 24 42 42-22-2-36 4-56 6-32 4-62-8-58-36z" fill="#A9B6BC" />
		<path d="M92 98c26-6 52 8 74 28-26-2-60 2-74-28z" fill="#7F8E97" />
		<path d="M108 106l40 16M104 114l28 10" stroke-width="1.1" />
		<path d="M74 108c-16-14-20-32-8-48 8-10 8-18 0-24l12-6c14 12 14 24 4 38-6 10 0 20 12 24z" fill="#D9E0E2" />
		<path d="M56 34c0-10 8-16 18-14s14 10 10 18-16 10-22 6z" fill="#D9E0E2" />
		<path d="M58 34 14 46c14 2 32 2 46-2z" fill="#D9A24E" />
		<path d="M74 20c12-6 26-2 36 8-12-2-22 0-30 4z" fill="#51626B" />
		<circle cx="66" cy="31" r="2.6" fill="#3B3A45" />
	{:else if id === 'barqueiro'}
		<path d="M10 172c26-14 40 6 66-4s46-8 66 2 32 4 48-2" stroke="#8FA9B3" stroke-width="3" opacity=".7" />
		<path d="M12 146c30 14 146 14 176 0-8 24-28 38-46 38H58c-18 0-38-14-46-38z" fill="#7A5F48" />
		<path d="M20 158c40 10 120 10 160 0" stroke="#4F3C2B" stroke-width="1.2" />
		<path d="M176 6 150 180" stroke="#6E4F31" stroke-width="5" /><path d="M150 160l-10 34 14 2 6-34z" fill="#8E6B40" />
		<path d="M66 156c-4-40 4-76 34-84 30 8 40 44 38 84-24 8-50 8-72 0z" fill="#51626B" />
		<path d="M82 98c-4 18-6 38-6 58M118 98c4 18 6 38 6 58" stroke="#37454D" stroke-width="1.3" />
		<path d="M128 96c14 0 26 6 36 16l-6 10c-10-6-20-8-30-6z" fill="#51626B" /><circle cx="162" cy="114" r="6.5" fill="#C9D3D0" />
		<path d="M70 72c-2-34 12-52 30-52s34 18 30 52c-8 14-50 14-60 0z" fill="#5F727B" />
		<path d="M80 66c0-20 8-30 20-30s22 10 20 30c-8 10-32 10-40 0z" fill="#2F383F" />
		{@render dots(100, 62, 8, 2.8, '#F2C14E')}
		<path d="M50 60v32M42 92h16l-2 22H44z" fill="#F2C14E" fill-opacity=".8" /><path d="M50 60c10-8 20 0 22 22" />
	{:else if id === 'gelido'}
		{@render ground(46)}
		{@render snow()}
		<path d="M78 130l-6 52h20l8-36 8 36h20l-6-52z" fill="#A9C6D6" />
		<path d="M62 70l38-14 38 14 6 40-22 34H78l-22-34z" fill="#C3DBE6" />
		<path d="M100 56v88M62 70l38 34 38-34M56 110l44-6 44 6M78 144l22-40 22 40" stroke="#7FA3B8" stroke-width="1.2" />
		<path d="M56 74 38 104l6 34 12-2 4-28 12-20zM144 74l18 26-2 24-12 2-4-18-14-18z" fill="#B3D0DE" />
		<path d="M156 128 146 20l8-14 8 14-2 108z" fill="#E4F1F7" /><path d="M154 10v112" stroke="#7FA3B8" stroke-width="1.1" />
		<path d="M80 44l8-24 6 10 6-20 6 20 6-10 8 24-6 20H86z" fill="#D3E6EF" />
		<path d="M86 42l10 4M114 42l-10 4" stroke-width="2.2" />
		{@render dots(100, 48, 7, 2.4, '#3F6A80')}
	{:else if id === 'rola_neve'}
		{@render ground(66, 182)}
		{@render snow()}
		<circle cx="100" cy="112" r="68" fill="#F2F6F8" />
		<path d="M46 88c14-24 36-36 62-34M60 154c20 16 52 18 74 4M150 72c10 12 14 24 14 38M42 122c4 10 8 16 14 22" stroke="#A9BECB" stroke-width="2.2" />
		<path d="M124 52l18-18M130 58l24-10M30 112l-14 2M34 128l-14 8" stroke="#7A5A3C" stroke-width="3" />
		<path d="M66 104c6-8 14-8 20 0-6 8-14 8-20 0zM106 102c6-8 14-8 20 0-6 8-14 8-20 0z" fill="#51626B" />
		<path d="M66 92l18 4M126 90l-18 4" stroke-width="2.6" />
		<path d="M76 130c12 10 30 10 42 0l-4 10c-10 6-24 6-34 0z" fill="#51626B" />
		<g fill="#8E9B6B" stroke-width="1.1"><path d="M136 134c8-2 14 2 14 10-8 2-14-2-14-10zM74 66c8-2 12 2 12 8-7 2-12-1-12-8z" /></g>
	{:else if id === 'gargula_de_gelo'}
		<ellipse cx="100" cy="190" rx="50" ry="6" fill="#3B3A45" opacity=".1" stroke="none" />
		{@render snow()}
		<path d="M82 84C58 44 28 40 6 58c10 6 12 14 10 24 10-2 18 2 22 10 8-4 16-2 20 6 8-4 16-2 22 4zM118 84c24-40 54-44 76-26-10 6-12 14-10 24-10-2-18 2-22 10-8-4-16-2-20 6-8-4-16-2-22 4z" fill="#8FB0C2" />
		<path d="M82 86 6 58M82 90 38 92M118 86l76-28M118 90l44 2" stroke="#5F8296" stroke-width="1.2" />
		<path d="M78 76c10-8 34-8 44 0l6 46c-10 16-46 16-56 0z" fill="#A9C6D6" />
		<path d="M82 124c-10 10-12 24-6 40l10-4 6-26zM118 124c10 10 12 24 6 40l-10-4-6-26z" fill="#97B7C7" />
		<path d="M76 164l-6 8M80 164v10M84 162l6 9M124 164l6 8M120 164v10M116 162l-6 9" stroke-width="2.4" />
		<path d="M78 48c-6-12-4-26 6-34 0 12 4 18 12 20h8c8-2 12-8 12-20 10 8 12 22 6 34-2 18-10 28-22 28s-20-10-22-28z" fill="#B9D3E0" />
		<path d="M86 48l10 5M114 48l-10 5" stroke-width="2.4" />
		{@render dots(100, 54, 7, 2.3, '#E07B39')}
		<path d="M90 66h20l-3 5-3-4-4 5-4-5-3 4z" fill="#fff" stroke-width="1.2" />
	{:else if id === 'monge_oco'}
		{@render ground(44)}
		<path d="M62 100c6-20 18-30 38-30s32 10 38 30c8 28 12 56 12 82-32 8-68 8-100 0 0-26 4-54 12-82z" fill="#A08A72" />
		<path d="M78 100c-6 26-8 54-8 84M122 100c6 26 8 54 8 84M100 116v70" stroke="#6E5B47" stroke-width="1.3" />
		<path d="M64 132c24 8 48 8 72 0l2 8c-26 8-50 8-76 0z" fill="#E9D9B4" />
		<path d="M74 62c-4-32 8-48 26-48s30 16 26 48c4 12-6 22-26 22S70 74 74 62z" fill="#8E7860" />
		<ellipse cx="100" cy="54" rx="17" ry="22" fill="#2F2D36" />
		<path d="M92 50c2 8 14 8 16 0" stroke="#6B6A78" stroke-width="1.2" opacity=".5" />
		<path d="M62 104c-12 12-16 32-12 48l14-2 6-26zM138 104c12 12 16 28 14 42l-14 2-6-26z" fill="#927C64" />
		<path d="M152 10v174" stroke="#6E4F31" stroke-width="4.5" /><path d="M152 12c-10 0-14 6-14 12h28c0-6-4-12-14-12z" fill="#B08D57" />
		<path d="M52 152v10M44 162h16l3 14H41z" fill="#8D8F98" />
	{:else if id === 'invernia'}
		{@render snow()}
		<!-- the Mantle: a winter as big as the tower, wearing the storm -->
		<path d="M100 14C60 30 38 66 28 108c-6 28-14 52-22 72 60 16 128 16 188 0-8-20-16-44-22-72-10-42-32-78-72-94z" fill="#A9BECF" />
		<path d="M100 14C76 40 62 84 58 126c-2 22-6 42-12 60 36 6 72 6 108 0-6-18-10-38-12-60-4-42-18-86-42-112z" fill="#CFDDE8" />
		<path d="M44 90c-10 26-16 54-26 88M156 90c10 26 16 54 26 88M78 110c-4 26-8 50-14 76M122 110c4 26 8 50 14 76M100 116v72" stroke="#7F9AB0" stroke-width="1.3" />
		<path d="M34 104C16 100 4 112 2 130c10-4 18-2 22 6 4-8 12-12 20-10zM166 104c18-4 30 8 32 26-10-4-18-2-22 6-4-8-12-12-20-10z" fill="#E4EEF4" />
		<path d="M4 130l-2 14M14 132l-1 14M24 136l1 12M196 130l2 14M186 132l1 14M176 136l-1 12" stroke-width="2.4" />
		<path d="M72 78c0-24 10-40 28-40s28 16 28 40-10 36-28 36-28-12-28-36z" fill="#EEF4F8" />
		<path d="M70 66 58 34l16 14 2-28 14 20 10-34 10 34 14-20 2 28 16-14-12 32c-16-18-44-18-60 0z" fill="#8FB0C8" />
		<path d="M82 78c5-6 11-6 15 0-4 5-11 5-15 0zM103 78c5-6 11-6 15 0-4 5-11 5-15 0z" fill="#3F5A78" stroke="none" />
		<path d="M92 99c5-2 11-2 16 0" />
		<path d="M82 88c-1 6-3 8-2 12M118 88c1 6 3 8 2 12" stroke="#8FB0C8" stroke-width="2" />
	{:else if id === 'coracao_da_invernia'}
		<circle cx="100" cy="104" r="84" fill="#CFE2EE" opacity=".4" stroke="none" />
		{@render snow()}
		<path d="M100 8l10 34 24-22-4 34 36-8-22 28 40 12-38 14 28 28-38-6 6 38-30-24-12 40-12-40-30 24 6-38-38 6 28-28-38-14 40-12-22-28 36 8-4-34 24 22z" fill="#A9C6DA" />
		<path d="M100 48l36 28 8 34-20 32-24 10-24-10-20-32 8-34z" fill="#E4F1F7" />
		<path d="M100 48v104M64 76l36 22 36-22M56 110l44-12 44 12M76 142l24-44 24 44" stroke="#7FA3B8" stroke-width="1.3" />
		<path d="M100 80c-12-12-28 2-20 18 4 8 12 14 20 22 8-8 16-14 20-22 8-16-8-30-20-18z" fill="#6F9FC4" />
		<path d="M100 88c-6-6-14 1-10 9 2 4 6 7 10 11z" fill="#CFE2EE" stroke="none" />
	{:else if id === 'ceifeira_de_geada'}
		{@render ground(50)}
		{@render snow()}
		<path d="M66 96c4-22 16-34 34-34s30 12 34 34c4 30 14 60 26 88-14-6-22-4-28 4-10-8-20-8-32 0-12-8-22-8-32 0-6-8-14-10-28-4 12-28 22-58 26-88z" fill="#B7C7D4" />
		<path d="M80 100c-2 30-8 58-16 84M120 100c2 30 8 58 16 84M100 108v78" stroke="#7F95A8" stroke-width="1.3" />
		<path d="M128 96c12 4 22 12 28 24l-10 8c-8-8-16-12-24-12z" fill="#A5B8C7" /><circle cx="153" cy="124" r="6" fill="#E4ECF1" />
		<path d="M160 186 146 26" stroke="#7A6A5C" stroke-width="4.5" />
		<path d="M146 26C116 4 74 10 52 42c28-14 62-14 96-4z" fill="#E4F1F7" /><path d="M66 34l-4 14M82 26l-2 14M100 22l0 14" stroke="#8FB0C8" stroke-width="1.8" />
		<path d="M76 58c-2-24 8-38 24-38s26 14 24 38c-4 16-44 16-48 0z" fill="#93A9BB" />
		<path d="M84 58c0-16 6-24 16-24s16 8 16 24c-4 12-28 12-32 0z" fill="#EEF4F8" />
		<path d="M90 54c3 2 6 2 8 0M102 54c3 2 6 2 8 0M96 65h8" stroke-width="2" />
	{:else if id === 'coruja_palida'}
		{@render ground(38)}
		<path d="M42 96C20 120 14 150 24 178c18-8 34-24 42-44zM158 96c22 24 28 54 18 82-18-8-34-24-42-44z" fill="#D3DADF" />
		<path d="M34 128c4 12 4 26 0 40M44 126c4 10 6 22 2 34M166 128c-4 12-4 26 0 40M156 126c-4 10-6 22-2 34" stroke="#9AA9B3" stroke-width="1.3" />
		<path d="M54 88c0-40 18-64 46-64s46 24 46 64c4 52-12 92-46 92s-50-40-46-92z" fill="#EEF1F1" />
		<path d="M80 118c4 5 8 5 12 0 4 5 8 5 12 0 4 5 8 5 12 0M74 134c4 5 9 5 13 0 4 5 9 5 13 0 4 5 9 5 13 0 4 5 9 5 13 0M80 150c4 5 8 5 12 0 4 5 8 5 12 0 4 5 8 5 12 0" stroke="#A9B6BC" stroke-width="1.5" />
		<path d="M100 98c-26 6-40-10-38-30 2-16 16-28 38-22 22-6 36 6 38 22 2 20-12 36-38 30z" fill="#FBFBF8" />
		<circle cx="82" cy="70" r="13" fill="#F2C14E" /><circle cx="118" cy="70" r="13" fill="#F2C14E" />
		<circle cx="82" cy="70" r="6.5" fill="#3B3A45" /><circle cx="118" cy="70" r="6.5" fill="#3B3A45" />
		<path d="M100 76l6 10-6 10-6-10z" fill="#B08D57" />
		<path d="M84 178l-8 7M88 179v8M92 179l5 7M116 178l8 7M112 179v8M108 179l-5 7" stroke="#8E7B52" stroke-width="2.8" />
	{:else}
		<!-- the Lady of Silence -->
		{@render ground(48)}
		{@render snow()}
		<path d="M72 92c6-14 16-20 28-20s22 6 28 20c8 34 20 64 34 92-40 10-84 10-124 0 14-28 26-58 34-92z" fill="#8E90AE" />
		<path d="M84 104c-4 30-12 56-22 82M116 104c4 30 12 56 22 82M100 108v80" stroke="#5F617F" stroke-width="1.3" />
		<path d="M74 92c-14 10-16 26-4 36l24-10-4-14zM126 92c10 4 16 14 12 26l-24-16z" fill="#A3A5C0" />
		<path d="M112 72c6-6 4-14 0-20" stroke="#EDE7EE" stroke-width="5" /><circle cx="110" cy="62" r="5" fill="#EDE7EE" />
		<path d="M66 60c-4-32 12-48 34-48s38 16 34 48c2 20-2 40-8 52-4-14-8-22-10-30H84c-2 8-6 16-10 30-6-12-10-32-8-52z" fill="#D9DBE8" />
		<path d="M82 52c0-16 7-24 18-24s18 8 18 24-7 26-18 26-18-10-18-26z" fill="#F4F0F2" />
		<path d="M88 52c3 2.5 6 2.5 8 0M104 52c3 2.5 6 2.5 8 0" stroke-width="2" />
		<path d="M97 66h6" stroke-width="1.5" /><path d="M110 58l-6 10" stroke="#EDE7EE" stroke-width="4" />
		<path d="M20 60c10-6 16 2 26-2M156 70c10-6 16 2 26-2M14 120c10-6 16 2 26-2" stroke="#A9ABC4" stroke-width="2" opacity=".7" />
	{/if}
</svg>

<style>
	svg {
		display: block;
	}
</style>
