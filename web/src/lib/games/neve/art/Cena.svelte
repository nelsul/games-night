<script lang="ts">
	// The places of the journey, painted in code: a wide sky, soft hills one behind the other
	// and something small to look at. A painted image listed in figuras.json ("cena/<id>")
	// takes a drawing's place.
	import figuras from './figuras.json';

	/** `winter`: after the First Snow. A scene painted for it ("cena/<id>_neve") takes over; without
	 *  one, the light goes cold. */
	let { id, label = '', winter = false }: { id: string; label?: string; winter?: boolean } = $props();
	const uid = $props.id();

	const all = figuras as Record<string, { src: string; foco?: number }>;
	const snowed = $derived(winter ? all[`cena/${id}_neve`] : undefined);
	const img = $derived(snowed ?? all[`cena/${id}`]);
	/** A picture that didn't come: the drawing shows, and it is asked for once more. */
	let failed = $state<string[]>([]);
	const again = new Set<string>();
	function lost(src: string) {
		failed = [...failed, src];
		if (again.has(src)) return;
		again.add(src);
		setTimeout(() => (failed = failed.filter((f) => f !== src)), 4000);
	}

	interface Mood {
		sky: [string, string];
		far: string;
		mid: string;
		near: string;
		front: string;
		tree: 'copa' | 'cobre' | 'junco' | 'pinho';
	}
	const moods: Record<string, Mood> = {
		trigal: { sky: ['#a9cbdd', '#f8e6c1'], far: '#a7bcbb', mid: '#c8c083', near: '#ddbd69', front: '#c79c48', tree: 'copa' },
		bosque: { sky: ['#c5d2d3', '#f6dcb4'], far: '#b9a493', mid: '#c98a56', near: '#b0673c', front: '#7f4a31', tree: 'cobre' },
		charneca: { sky: ['#b4c1c7', '#e6e5d8'], far: '#a5b3b5', mid: '#93a39a', near: '#7b8f86', front: '#5d736c', tree: 'junco' },
		serra: { sky: ['#93aec5', '#f0e6da'], far: '#a4b7c8', mid: '#c9d6df', near: '#e6edf1', front: '#f6f9fa', tree: 'pinho' }
	};
	// Which light each scene has, and what stands in it.
	const scenes: Record<string, [string, string]> = {
		'combate/0': ['trigal', 'campo'], 'combate/1': ['bosque', 'campo'], 'combate/2': ['charneca', 'campo'], 'combate/3': ['serra', 'campo'], 'combate/torre': ['serra', 'torre'],
		trigal_de_baixo: ['trigal', 'vila'], carvoaria: ['bosque', 'vila'], porto_bruma: ['charneca', 'vila'], refugio_do_passo: ['serra', 'vila'],
		banco_do_mirante: ['trigal', 'banco'], forno_de_pedra: ['trigal', 'forno'], arvore_de_hilda: ['bosque', 'arvore'], marcas_na_porta: ['bosque', 'porta'],
		canoa_emborcada: ['charneca', 'canoa'], sino_pequeno: ['charneca', 'sininho'], abrigo_dos_cinco: ['serra', 'abrigo'], pedra_do_nuno: ['serra', 'pedras'],
		celeiro_abandonado: ['trigal', 'celeiro'], gruta_das_raizes: ['bosque', 'gruta'], torre_torta: ['charneca', 'torta'], mina_do_sino_rachado: ['serra', 'mina'],
		'fim/sino': ['trigal', 'badalo'], 'fim/estrada': ['serra', 'estrada'], poster: ['trigal', 'poster']
	};
	const mood = $derived(moods[scenes[id]?.[0] ?? 'trigal']);
	const what = $derived(scenes[id]?.[1] ?? 'campo');
	const cold = $derived(mood === moods.serra);

	/** A soft ridge through these heights, closed at the bottom. */
	function ridge(ys: number[]): string {
		const step = 780 / (ys.length - 1);
		let d = `M0 ${ys[0]}`;
		for (let i = 1; i < ys.length; i++) d += ` C${(i - 0.5) * step} ${ys[i - 1]} ${(i - 0.5) * step} ${ys[i]} ${i * step} ${ys[i]}`;
		return `${d} V520 H0z`;
	}
</script>

{#snippet tree(x: number, y: number, s: number)}
	<g transform="translate({x} {y}) scale({s})">
		{#if mood.tree === 'pinho'}
			<path d="M0 0v-14" stroke-width="5" />
			<path d="M-30-10c10-10 18-18 22-28h-12c10-10 16-18 18-28h-9c6-8 9-16 11-26 2 10 5 18 11 26h-9c2 10 8 18 18 28H8c4 10 12 18 22 28z" fill="#5c7470" />
			<path d="M-24-14c10-4 16-10 20-18M-14-42c7-4 10-9 12-16M12-64c-4 0-8-4-10-10" stroke="#f4f8f9" stroke-width="5" />
		{:else if mood.tree === 'junco'}
			<path d="M-12 0c0-30-4-50-14-66M-2 0c0-36 2-60-2-84M8 0c2-30 6-50 16-64M-7 0c-1-24-10-36-22-44" stroke="#53665c" />
			<path d="M-28-68l3-14M-5-86l1-16M25-66l5-14" stroke="#7a5a3c" stroke-width="7" />
		{:else}
			<path d="M-3 0c1-20 0-34-2-48M4 0c0-18 2-32 6-44" stroke="#6e5642" stroke-width="5" />
			<path d="M-34-52c-10-18 4-36 20-36 4-18 32-22 40-6 18-2 28 18 18 34-8 16-26 18-38 12-14 8-34 6-40-4z" fill={mood.tree === 'cobre' ? '#c0703f' : '#8e9b6b'} />
			<path d="M-20-60c6 6 14 6 20 2M8-78c6 4 14 4 18 0" stroke-width="1.6" opacity=".6" />
		{/if}
	</g>
{/snippet}

{#snippet house(x: number, y: number, s: number, roof: string, lit = true)}
	<g transform="translate({x} {y}) scale({s})">
		<path d="M-38 0v-40h76V0z" fill={cold ? '#b9a893' : '#efe3cb'} />
		<path d="M-48-38 0-78l48 40z" fill={roof} />
		{#if cold}<path d="M-48-38 0-78l48 40c-10 4-14-2-22 2-8-6-16 2-26-4-8 6-18-2-26 4-8-4-14 2-22-2z" fill="#f6f9fa" />{/if}
		<path d="M18-66v-18h12v28" fill="#a9968a" />
		<path d="M-8 0v-24h16V0z" fill="#7a5a3c" />
		<path d="M-28-30h12v12h-12zM16-30h12v12H16z" fill={lit ? '#f7d77e' : '#8f9aa0'} />
	</g>
{/snippet}

{#snippet walker(x: number, y: number, s: number, coat: string)}
	<!-- One of the company, small, seen from behind. -->
	<g transform="translate({x} {y}) scale({s})">
		<path d="M-6 0v-12M6 0v-12" stroke-width="5" />
		<path d="M-13-10c0-20 4-32 13-32s13 12 13 32z" fill={coat} />
		<circle cx="0" cy="-48" r="8" fill="#7a5a3c" />
	</g>
{/snippet}

{#snippet company(x: number, y: number, s: number)}
	{@render walker(x - 26 * s, y + 4, s, '#8e9b6b')}
	{@render walker(x, y, s * 0.94, '#7e95b5')}
	{@render walker(x + 25 * s, y + 5, s, '#b5674a')}
{/snippet}

{#snippet tower(x: number, y: number, s: number, lean = 0)}
	<g transform="translate({x} {y}) rotate({lean}) scale({s})">
		<path d="M-34 0-27-170h54L34 0z" fill="#cdc4b6" />
		<path d="M-29-120h58M-31-70h62M-10-70v-50M12-120v-46M-16 0v-70M14 0v-70" stroke-width="1.6" opacity=".55" />
		<path d="M-34-170h68v-14h-68z" fill="#b8ad9c" />
		<path d="M-28-184v-50h12c0-16 32-16 32 0h12v50z" fill="#d9d0c1" />
		<path d="M-16-184v-32c0-20 32-20 32 0v32z" fill="#6f7f92" />
		<path d="M0-226v8M-11-192c2-10 1-24 11-26 10 2 9 16 11 26z" fill="#b08d57" />
		<path d="M-38-232 0-286l38 54z" fill="#7a8796" />
		{#if cold}<path d="M-38-232 0-286l38 54c-8 4-14-2-20 2-8-6-14 2-20-2-6 4-14-2-18 2-8-4-12 2-20-2z" fill="#f6f9fa" />{/if}
		<path d="M-8 0v-30c0-10 16-10 16 0V0z" fill="#5e4a3a" />
	</g>
{/snippet}

{#snippet bigBell(x: number, y: number, s: number)}
	<g transform="translate({x} {y}) scale({s})">
		<path d="M0-108v24" stroke-width="6" />
		<path d="M0-86c42 0 46 44 52 84l22 28H-74l22-28c6-40 10-84 52-84z" fill="#b08d57" />
		<path d="M-50 2c32 8 68 8 100 0M-44-34c28 6 60 6 88 0" stroke="#7d6134" stroke-width="2" />
		<path d="M-26-60c-8 18-12 34-14 54" stroke="#e3cf9f" stroke-width="5" />
		<circle cx="0" cy="38" r="13" fill="#8f7040" />
	</g>
{/snippet}

<span class="cena" role={label ? 'img' : undefined} aria-label={label || undefined} aria-hidden={label ? undefined : 'true'}>
	{#if img && !failed.includes(img.src)}
		<img style:object-position={img.foco === undefined ? undefined : `${img.foco}% 50%`} class:bleak={winter && !snowed && scenes[id]?.[0] !== 'serra'} src={img.src} alt="" draggable="false" onerror={() => lost(img.src)} />
	{:else}
		<svg viewBox="0 0 780 520" width="100%" height="100%" preserveAspectRatio={what === 'badalo' || what === 'porta' ? 'xMidYMid slice' : 'xMidYMax slice'} fill="none" stroke="#3b3a45" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
			<defs>
				<linearGradient id="s{uid}" x1="0" y1="0" x2="0" y2="1">
					<stop offset="0" stop-color={mood.sky[0]} />
					<stop offset=".72" stop-color={mood.sky[1]} />
				</linearGradient>
				<radialGradient id="l{uid}">
					<stop offset="0" stop-color="#fff6dc" stop-opacity=".95" />
					<stop offset=".28" stop-color="#fff0c8" stop-opacity=".55" />
					<stop offset="1" stop-color="#fff0c8" stop-opacity="0" />
				</radialGradient>
				<linearGradient id="m{uid}" x1="0" y1="0" x2="0" y2="1">
					<stop offset="0" stop-color="#f1f1ea" stop-opacity="0" />
					<stop offset=".5" stop-color="#f1f1ea" stop-opacity=".75" />
					<stop offset="1" stop-color="#f1f1ea" stop-opacity="0" />
				</linearGradient>
			</defs>
			<g stroke="none">
				<rect width="780" height="520" fill="url(#s{uid})" />
				<circle cx="560" cy="170" r="190" fill="url(#l{uid})" />
				<g fill="#fff" opacity=".5">
					<path d="M60 96c20-22 50-18 62-2 22-12 52-2 56 16 24 0 34 16 20 22H46c-22-8-8-34 14-36z" />
					<path d="M420 62c14-14 36-12 44 0 18-8 38 0 40 12 18 2 22 12 12 16H410c-14-6-6-24 10-28z" opacity=".8" />
					<path d="M620 238c12-10 30-8 38 0 16-6 32 0 34 10 14 2 18 8 10 12h-92c-12-6-4-20 10-22z" opacity=".7" />
				</g>
				<path d={ridge(what === 'poster' || what === 'estrada' ? [330, 268, 236, 190, 226, 262, 214, 284, 330] : [312, 270, 296, 236, 284, 250, 298, 268, 300])} fill={mood.far} opacity=".8" />
				{#if cold || what === 'poster'}
					<path d="M262 214l30-24 34 18-14 8-16-8-14 12zM560 236l26-22 28 20-14 4-12-8-12 10z" fill="#f6f9fa" opacity=".85" />
				{/if}
				<path d={ridge([352, 330, 350, 318, 336, 356, 326, 344, 338])} fill={mood.mid} />
			</g>

			{#if what !== 'badalo' && what !== 'poster' && what !== 'porta' && what !== 'gruta'}
				{@render tree(92, 356, 0.7)}{@render tree(150, 350, 0.52)}{@render tree(688, 350, 0.62)}{@render tree(738, 356, 0.8)}
			{/if}
			<path d={ridge([392, 404, 384, 398, 412, 394, 402, 388, 400])} fill={mood.near} stroke="none" />
			{#if mood === moods.charneca}
				<g stroke="none"><rect y="286" width="780" height="80" fill="url(#m{uid})" /><rect y="356" width="780" height="54" fill="url(#m{uid})" /></g>
				<path d="M60 440h90M210 462h120M470 444h110M620 470h100" stroke="#c9d6d8" stroke-width="4" opacity=".7" />
			{/if}

			{#if what === 'vila'}
				{@const roof = mood === moods.trigal ? '#b8673a' : mood === moods.bosque ? '#8c4a2f' : mood === moods.charneca ? '#5f727b' : '#7a8796'}
				{@render house(250, 402, 1.02, roof)}{@render house(520, 398, 0.92, roof)}{@render house(172, 420, 0.8, roof)}
				{@render house(388, 408, 1.3, roof)}{@render house(612, 418, 1.02, roof)}
				{#if mood === moods.charneca}
					<path d="M40 470h300M70 470v36M150 470v36M230 470v36M310 470v36" stroke="#6e5642" stroke-width="7" />
					<path d="M430 474c30 14 110 14 140 0-6 18-20 26-34 26h-72c-14 0-28-8-34-26z" fill="#7a5a3c" />
				{:else if mood === moods.bosque}
					<path d="M150 440c0-34 30-50 44-50s44 16 44 50z" fill="#5e4a3a" /><path d="M194 390c-8-20 10-30 2-52 14-8 6-26 20-36" stroke="#d9d6cf" stroke-width="12" opacity=".7" />
				{:else if mood === moods.trigal}
					<path d="M668 420v-110l22-16 22 16v110z" fill="#e6d8bb" /><path d="M690 306l-54-44M690 306l46-54M690 306l54 42M690 306l-46 54" stroke-width="5" />
				{/if}
				<path d="M388 408c-10 40-60 70-80 112h170c-20-42-60-70-68-112z" fill="#e9dcbc" stroke="none" opacity=".75" />
			{:else if what === 'torre'}
				{@render tower(390, 412, 1.24)}
			{:else if what === 'torta'}
				{@render tower(420, 452, 0.74, 9)}
			{:else if what === 'banco'}
				<path d="M276 430l228-14v14l-228 14z" fill="#a8835a" /><path d="M300 440v48M480 430v52M322 440l-4 34M462 432l6 40" stroke="#7a5a3c" stroke-width="9" />
				<path d="M280 380l220-20v12L280 392z" fill="#b8935f" /><path d="M296 432v-48M486 418v-54" stroke="#7a5a3c" stroke-width="7" />
				{@render tree(600, 430, 1.7)}
			{:else if what === 'forno'}
				<path d="M286 470c0-96 40-132 104-132s104 36 104 132z" fill="#c4b6a2" /><path d="M344 470c0-46 16-62 46-62s46 16 46 62z" fill="#4c3a34" />
				<path d="M362 470c0-22 10-34 20-44 0 10 6 12 10 14 4-8 4-14 0-22 18 8 26 32 26 52z" fill="#e07b39" stroke="none" />
				<path d="M304 410c30-8 40-4 60-2M416 404c30-4 44 0 62 8M320 376c20-6 34-4 44-4M420 372c16-2 28 2 38 8M300 446h36M444 446h40" stroke-width="1.8" opacity=".6" />
				<path d="M560 470v-60h110v60z" fill="#a8835a" /><path d="M572 408c0-14 26-18 34-6 10-10 36-6 34 8z" fill="#d9b37a" />
			{:else if what === 'arvore'}
				<g transform="translate(148 184) scale(.62)"><path d="M370 480c10-70 6-120-14-170M420 480c-12-60-4-110 22-160M392 330c0-30 4-50 10-66" stroke="#6e5642" stroke-width="22" />
				<path d="M214 290c-30-60 20-120 84-104 20-70 140-80 172-14 76-22 132 52 92 112-20 46-96 52-134 24-40 30-104 22-126-8-34 18-76 14-88-10z" fill="#c0703f" />
				<path d="M268 262c20 18 48 16 66 2M372 216c22 14 50 10 66-6M448 268c22 16 52 12 70-6" stroke-width="2" opacity=".6" />
				</g>
				<g fill="#d9935a" stroke-width="1.4"><path d="M210 420c10-6 18-2 18 6-8 4-16 2-18-6zM560 440c10-6 18-2 18 6-8 4-16 2-18-6zM500 380c8-6 16-2 16 6-8 4-14 0-16-6zM300 470c10-6 18-2 18 6-8 4-16 2-18-6z" /></g>
			{:else if what === 'porta'}
				<g stroke="none"><rect width="780" height="520" fill="#6e5140" opacity=".88" /></g>
				<path d="M250 40h280v480H250z" fill="#f3d9a6" /><path d="M250 330c60-20 200-30 280 0v190H250z" fill="#c98a56" stroke="none" />{@render tree(440, 400, 1.2)}
				<path d="M210 20h40v500h-40zM530 20h40v500h-40zM200 0h380v40H200z" fill="#8e6b40" />
				<g stroke="#f4ede0" stroke-width="4"><path d="M534 180h22M534 214h24M534 238h20M534 262h22M534 312h22M534 322h24" /></g>
				<path d="M120 60v440M60 80v420M660 60v440M720 80v420" stroke-width="2" opacity=".35" />
			{:else if what === 'canoa'}
				<path d="M190 456c40-92 380-92 420 0-60 22-360 22-420 0z" fill="#8e6b40" /><path d="M214 448c60-56 330-58 372 0M400 388v72" stroke="#5e4a3a" stroke-width="2.4" /><path d="M150 480c120 22 380 22 500 0" stroke="#c9d6d8" stroke-width="5" />
				{@render tree(660, 470, 1.2)}{@render tree(140, 460, 1)}
			{:else if what === 'sininho'}
				<path d="M390 480V190h86" stroke="#6e5642" stroke-width="13" /><path d="M396 250l50-54" stroke="#6e5642" stroke-width="8" />
				<path d="M466 194v18" stroke-width="4" /><path d="M466 212c22 0 24 22 27 42l10 14h-74l10-14c3-20 5-42 27-42z" fill="#b08d57" /><path d="M466 270v70c8 10-6 14 2 26" stroke="#b5524a" stroke-width="5" />
				{@render tree(600, 470, 1.3)}{@render tree(190, 470, 1.1)}
			{:else if what === 'abrigo'}
				<path d="M220 470V350h340v120z" fill="#a89584" /><path d="M190 356 390 230l200 126z" fill="#7a5a3c" /><path d="M190 356 390 230l200 126c-30 10-50-6-80 4-30-14-60 6-90-4-40 12-60-8-100 4-40-14-70 6-130-4z" fill="#f6f9fa" />
				<path d="M350 470v-76h70v76z" fill="#5e4a3a" /><path d="M260 380h50v40h-50z" fill="#f7d77e" /><path d="M470 380h50v40h-50z" fill="#f7d77e" />
				<path d="M500 262c-10-20 14-30 4-54" stroke="#e9e6e0" stroke-width="12" opacity=".7" />
			{:else if what === 'pedras'}
				<path d="M300 470c0-34 40-42 90-42s90 8 90 42z" fill="#8f98a0" /><path d="M326 430c0-26 30-34 64-34s64 8 62 34z" fill="#a7aeb4" /><path d="M348 398c0-22 20-28 42-28s42 6 40 28z" fill="#959ea6" /><path d="M364 372c0-18 12-22 26-22s26 4 26 22z" fill="#b3b9be" />
				<path d="M330 356c30-50 100-50 130 0" stroke="#7a5a3c" stroke-width="7" /><path d="M300 470c20-8 40 2 60-4 30 8 60-6 120 4z" fill="#f6f9fa" stroke="none" />
				{@render tree(600, 440, 1.3)}
			{:else if what === 'celeiro'}
				<path d="M240 470V320l140-84 140 84v150z" fill="#a9583f" /><path d="M224 330 380 232l156 98" stroke="#6e5642" stroke-width="12" /><path d="M330 470V370h100v100z" fill="#3f3036" /><path d="M330 370l100 100M430 370 330 470" stroke="#8c4a2f" stroke-width="3" opacity=".6" /><path d="M356 290h48v36h-48z" fill="#3f3036" />
				<path d="M280 340v130M480 340v130" stroke-width="1.6" opacity=".5" />
			{:else if what === 'gruta'}
				<path d="M90 520c-20-200 90-370 300-370s320 170 300 370z" fill="#6e5140" /><path d="M210 520c-10-130 50-230 180-230s190 100 180 230z" fill="#2f2830" />
				<path d="M200 520c10-120 20-200 110-290M590 520c-10-120-30-210-120-300M330 300c10 60-20 90-10 150M430 296c-6 70 24 100 10 170M390 288c0 40 10 60 4 100" stroke="#8a6a4f" stroke-width="13" /><path d="M300 470l12-18 12 18-12 12zM450 440l10-14 10 14-10 10z" fill="#e07b39" />
				{@render tree(80, 440, 1.7)}{@render tree(710, 440, 1.7)}
			{:else if what === 'mina'}
				<path d="M120 520c0-180 110-300 270-300s280 120 280 300z" fill="#9fb0bf" /><path d="M150 420c40-120 130-196 240-196s210 80 250 190c-60-20-80 14-120-10-60 24-90-14-130 6-60-24-90 14-130-4-50 20-70-6-110 14z" fill="#f6f9fa" stroke="none" />
				<path d="M310 520V370h170v150z" fill="#2f2b34" /><path d="M296 376h198M316 520V376M474 520V376" stroke="#7a5a3c" stroke-width="15" /><path d="M350 520l20-70M440 520l-20-70M344 500h100M356 476h76" stroke="#8d8f98" stroke-width="4" />
			{:else if what === 'badalo'}
				<path d="M150 520V130c0-120 480-120 480 0v390" stroke="#cdc4b6" stroke-width="52" /><path d="M124 520V130M176 520V140c0-90 428-90 428 0v380M656 520V130" stroke-width="2.6" />
				{@render bigBell(390, 250, 1.36)}
				<path d="M214 210c-16 30-16 70 0 100M184 190c-24 44-24 96 0 140M566 210c16 30 16 70 0 100M596 190c24 44 24 96 0 140" stroke="#e9c878" stroke-width="5" opacity=".8" />
				{@render company(390, 488, 1.1)}
			{:else if what === 'poster'}
				{@render tower(588, 214, 0.2)}
				<path d="M380 520c-30-60 120-70 90-110-24-30-90-30-60-60 20-18 90-20 130-60" stroke="#efe0b6" stroke-width="22" fill="none" opacity=".9" />
				{@render tree(120, 430, 1.7)}{@render tree(40, 460, 2)}{@render tree(694, 420, 1.1)}
				<g stroke="#a8822f" stroke-width="2.2" opacity=".8"><path d="M200 470c4-14 2-24-2-34M224 476c4-14 2-26 0-36M248 470c2-14 4-24 2-34M560 470c4-14 2-24-2-34M584 476c4-14 2-26 0-36M612 468c2-14 4-24 2-34M650 476c4-14 2-26 0-36" /></g>
				{@render company(404, 462, 0.86)}
			{:else if what === 'estrada'}
				{@render tower(640, 300, 0.3)}
				<path d="M340 520c30-60-80-80-20-120 40-30 130-26 210-64" stroke="#d4dee6" stroke-width="26" fill="none" />
				{@render tree(150, 440, 1.5)}{@render tree(70, 470, 1.9)}{@render tree(700, 450, 1.3)}
				<path d="M352 484l10 3M340 470l10 3M356 458l9 2" stroke="#8fa3b5" stroke-width="6" />
			{:else}
				{@render tree(66, 430, 1.35)}{@render tree(716, 428, 1.3)}
				{#if mood === moods.trigal}
					<g stroke="#a8822f" stroke-width="2.2" opacity=".7"><path d="M180 420c4-12 2-20-2-28M206 424c4-12 2-22 0-30M232 418c2-12 4-20 2-28M560 420c4-12 2-20-2-28M588 424c4-12 2-22 0-30M616 418c2-12 4-20 2-28" /></g>
				{/if}
			{/if}

			{#if !['porta', 'gruta', 'badalo', 'poster', 'estrada', 'vila'].includes(what)}
				<path d={ridge([486, 476, 488, 480, 490, 478, 486, 480, 488])} fill={mood.front} stroke="none" />
			{/if}
			{#if cold}
				<g fill="#fff" stroke="none" opacity=".9">
					{#each [[60, 90], [140, 200], [230, 60], [300, 160], [360, 90], [450, 210], [520, 70], [640, 130], [710, 60], [730, 260], [90, 300], [260, 290], [590, 300], [420, 330]] as [x, y] (x)}<circle cx={x} cy={y} r={3 + (x % 3)} />{/each}
				</g>
			{/if}
		</svg>
	{/if}
</span>

<style>
	.cena,
	img {
		display: block;
		width: 100%;
		height: 100%;
	}
	img {
		object-fit: cover;
	}
	/* Autumn under the snow, until there is a winter picture. */
	.bleak {
		filter: saturate(0.42) brightness(1.1) hue-rotate(-8deg);
	}
	svg {
		display: block;
	}
</style>
