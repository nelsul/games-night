<!-- The ground, as symbols: thin drawings whose colors are the season's (Mapa.svelte sets
     --chao, --mato, --agua and --sombra, so changing season is changing four variables). -->
<defs>
	<g id="nv-campo" fill="none" stroke="var(--sombra)" stroke-width="1.3" stroke-linecap="round">
		<path d="M-14 6c1-4 0-6-2-8M-10 7c0-5 1-7 2-9M8-6c1-4 0-6-2-8M12-5c0-5 1-7 2-9M2 14c1-3 0-5-1-7" />
	</g>
	<g id="nv-floresta" stroke="var(--traco)" stroke-width="1.1" stroke-linejoin="round" stroke-linecap="round">
		<path d="M-12 12V2M10 14V4M0 2v-8" fill="none" />
		<path d="M-21 3c-3-7 2-13 8-12 3-6 12-3 11 3 4 4 1 10-4 10-5 2-11 2-15-1z" fill="var(--mato)" />
		<path d="M1 5C-1-2 4-7 10-6c4-5 12-1 10 5 3 4 0 9-5 8-5 2-11 1-14-2z" fill="var(--mato)" />
		<path d="M-10-7c-2-7 3-12 9-11 5-5 12-1 10 5 3 4 0 8-5 8-5 2-11 1-14-2z" fill="var(--mato)" />
		<path d="M-16-1c2 2 5 2 7 0M6 0c2 2 5 2 7 0M-5-12c2 2 5 2 7 0" fill="none" opacity=".6" />
	</g>
	<g id="nv-pinhal" stroke="var(--traco)" stroke-width="1.1" stroke-linejoin="round" stroke-linecap="round">
		<path d="M-12 12-20 8l5-6h-3l6-10 6 10h-3l5 6zM10 14 2 10l5-6H4l6-10 6 10h-3l5 6zM0 0-7-4l4-5h-2l5-9 5 9H3l4 5z" fill="var(--mato)" />
	</g>
	<g id="nv-charco" fill="none" stroke-linecap="round">
		<path d="M-18 6c6-4 12 3 18 0s10-3 14 0M-12 13c5-3 10 2 16-1" stroke="var(--agua)" stroke-width="3" />
		<path d="M-9 3c0-7-1-11-4-15M-6 3c0-8 1-12 3-16M10 1c0-6-1-9-3-12M13 1c0-7 1-10 3-13" stroke="var(--traco)" stroke-width="1.2" />
		<path d="M-13-12l-1-4M-3-13l1-4M7-11l-1-4M16-12l1-4" stroke="#7a5a3c" stroke-width="2.6" />
	</g>
	<g id="nv-encosta" stroke="var(--traco)" stroke-width="1.2" stroke-linejoin="round" stroke-linecap="round">
		<path d="M-22 12c5-14 8-20 12-20s7 8 10 14c3-10 6-14 10-14s8 8 12 20z" fill="var(--sombra)" fill-opacity=".55" />
		<path d="M-12-2c0 4-2 6-3 10M9-2c1 4 3 6 4 10" fill="none" opacity=".6" />
	</g>
	<g id="nv-neve_funda" fill="none" stroke-linecap="round">
		<path d="M-20 8c5-9 12-10 18-3 5-8 13-8 20 1" stroke="var(--sombra)" stroke-width="1.6" />
		<path d="M-12-8c4-5 9-5 13 0 3-4 7-4 11 0" stroke="var(--sombra)" stroke-width="1.4" />
		<circle cx="-14" cy="-2" r="1" fill="var(--sombra)" /><circle cx="6" cy="14" r="1" fill="var(--sombra)" /><circle cx="14" cy="-14" r="1" fill="var(--sombra)" />
	</g>
	<g id="nv-agua" fill="none" stroke="#fff" stroke-width="1.6" stroke-linecap="round" opacity=".75">
		<path d="M-17-6c4-4 8 3 12 0s7-3 10 0M-8 6c4-4 8 3 12 0s7-3 10 0M-16 15c3-3 6 2 9 0" />
	</g>
	<g id="nv-penhasco" stroke="var(--traco)" stroke-width="1.3" stroke-linejoin="round" stroke-linecap="round">
		<path d="M-23 13-12-14l7 9 7-15 9 14 5-6 8 25z" fill="var(--rocha)" />
		<path d="M-12-14l2 14-4 8M2-20l1 18 5 9M16-12l-1 12" fill="none" opacity=".65" />
		<path d="M-12-14l7 9-4 3-5-4zM2-20l9 14-5 2-4-5-3 2z" fill="var(--topo)" stroke="none" />
	</g>
</defs>
