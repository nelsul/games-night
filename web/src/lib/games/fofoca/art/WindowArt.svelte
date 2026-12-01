<script lang="ts">
	// A window of the building at night, with whoever is behind it: a neighbor of one of
	// the groups (a silhouette in the group's light), nobody (a drawn curtain), the
	// síndico (red light and a mustache), or the Fonte (a phone and a speech bubble).
	let { kind, size = 88 }: { kind: 'team0' | 'team1' | 'nobody' | 'sindico' | 'fonte'; size?: number } = $props();
	const light = $derived(
		{ team0: '#ff5fa2', team1: '#2ed3c0', nobody: '#3a3350', sindico: '#ff4b3e', fonte: '#ffd166' }[kind]
	);
</script>

<svg viewBox="0 0 100 100" width={size} height={size} aria-hidden="true">
	<rect x="8" y="6" width="84" height="88" rx="8" fill="#2a2240" />
	<rect x="16" y="14" width="68" height="72" rx="4" fill={light} opacity={kind === 'nobody' ? 1 : 0.9} />
	{#if kind === 'nobody'}
		<path d="M16 14h34v72c-8-14-14-40-34-50z" fill="#5a4f78" />
		<path d="M84 14H50v72c8-14 14-40 34-50z" fill="#4c4268" />
	{:else}
		<circle cx="50" cy="46" r="13" fill="#1b1530" />
		<path d="M26 86c2-18 12-26 24-26s22 8 24 26z" fill="#1b1530" />
		{#if kind === 'sindico'}
			<path d="M40 52c4 4 8 4 10 1 2 3 6 3 10-1-3 6-7 7-10 4-3 3-7 2-10-4z" fill={light} />
			<rect x="38" y="30" width="24" height="5" rx="2" fill="#1b1530" />
		{:else if kind === 'fonte'}
			<rect x="58" y="44" width="10" height="17" rx="2" fill="#fff" stroke="#1b1530" stroke-width="2" />
			<path d="M60 20h22a5 5 0 0 1 5 5v8a5 5 0 0 1-5 5h-12l-6 5v-5h-4a5 5 0 0 1-5-5v-8a5 5 0 0 1 5-5z" fill="#fff" />
			<circle cx="64" cy="29" r="2" fill="#1b1530" /><circle cx="71" cy="29" r="2" fill="#1b1530" /><circle cx="78" cy="29" r="2" fill="#1b1530" />
		{/if}
	{/if}
	<path d="M50 14v72M16 50h68" stroke="#2a2240" stroke-width="3" />
	<rect x="12" y="86" width="76" height="6" rx="2" fill="#463a66" />
</svg>
