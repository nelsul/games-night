<script lang="ts">
	// The creatures under the castle, drawn flat with big eyes. One file so they share a
	// look; each one is a handful of shapes. They look left, at the hero.
	let { id, size = 96, label = '' }: { id: string; size?: number; label?: string } = $props();
</script>

<svg viewBox="0 0 96 96" width={size} height={size} role="img" aria-label={label || 'Inimigo'}>
	<ellipse cx="48" cy="88" rx="30" ry="5" fill="#000" opacity="0.4" />
	{#if id === 'goblin'}
		<path d="M72 58l14-22 3 2-12 23z" fill="#c9cdd2" stroke="#7d868e" stroke-width="1.5" />
		<path d="M36 60h26l4 26H32z" fill="#7a5a36" />
		<path d="M34 72h30v4H34z" fill="#4a3520" />
		<path d="M22 40L4 30l14 18zM70 40l20-10-14 18z" fill="#6fae4a" />
		<ellipse cx="46" cy="42" rx="24" ry="20" fill="#7fbf55" />
		<circle cx="36" cy="38" r="6" fill="#ffe36b" /><circle cx="54" cy="38" r="6" fill="#ffe36b" />
		<circle cx="35" cy="39" r="2.4" fill="#1d2410" /><circle cx="53" cy="39" r="2.4" fill="#1d2410" />
		<path d="M32 50q14 10 28 0" fill="#2c4a1c" />
		<path d="M36 51l3 5 3-5M50 51l3 5 3-5" fill="#fff" />
	{:else if id === 'morcego'}
		<path d="M48 44L8 28l6 22 10-4 4 12 10-6zM48 44l40-16-6 22-10-4-4 12-10-6z" fill="#5d4a8a" />
		<path d="M36 26l4 12h-10zM60 26l-4 12h10z" fill="#7a63b0" />
		<ellipse cx="48" cy="50" rx="16" ry="18" fill="#7a63b0" />
		<circle cx="42" cy="46" r="4.5" fill="#ffe36b" /><circle cx="54" cy="46" r="4.5" fill="#ffe36b" />
		<circle cx="41" cy="46" r="1.8" fill="#1a1230" /><circle cx="53" cy="46" r="1.8" fill="#1a1230" />
		<path d="M43 57l2 5 3-5 3 5 2-5" fill="#fff" />
	{:else if id === 'ratazana'}
		<path d="M70 72c14 2 20-8 14-16" fill="none" stroke="#d99aa0" stroke-width="4" stroke-linecap="round" />
		<ellipse cx="48" cy="66" rx="28" ry="20" fill="#8d8f96" />
		<circle cx="26" cy="40" r="10" fill="#8d8f96" /><circle cx="26" cy="40" r="5.5" fill="#e3a6ad" />
		<circle cx="52" cy="38" r="10" fill="#8d8f96" /><circle cx="52" cy="38" r="5.5" fill="#e3a6ad" />
		<path d="M14 64c0-14 10-20 22-20s22 6 22 20c-8 8-36 8-44 0z" fill="#a3a5ac" />
		<circle cx="27" cy="58" r="3" fill="#1b1b1f" /><circle cx="45" cy="58" r="3" fill="#1b1b1f" />
		<circle cx="35" cy="67" r="3" fill="#e3a6ad" />
		<path d="M33 71h4v5h-4z" fill="#fff" />
	{:else if id === 'aranha'}
		<path d="M48 4v30" stroke="#e9e4da" stroke-width="1.5" />
		<g fill="none" stroke="#2a1c3c" stroke-width="4" stroke-linecap="round">
			<path d="M34 52L10 36M32 60L6 58M34 68L10 80M40 74L26 90" />
			<path d="M62 52l24-16M64 60l26-2M62 68l24 12M56 74l14 16" />
		</g>
		<ellipse cx="48" cy="62" rx="22" ry="20" fill="#46305f" />
		<path d="M48 50l6 10-6 12-6-12z" fill="#e0527a" />
		<circle cx="46" cy="40" r="13" fill="#5a3f7a" />
		<g fill="#ff5d6c"><circle cx="40" cy="39" r="3" /><circle cx="52" cy="39" r="3" /><circle cx="35" cy="45" r="2" /><circle cx="57" cy="45" r="2" /><circle cx="44" cy="46" r="1.6" /><circle cx="48" cy="46" r="1.6" /></g>
	{:else if id === 'ogro'}
		<path d="M14 40l8-30c6-6 14-2 12 6L24 46z" fill="#7a4a22" />
		<circle cx="22" cy="12" r="2" fill="#c9cdd2" /><circle cx="30" cy="20" r="2" fill="#c9cdd2" />
		<path d="M22 86c-6-22 4-44 28-44s34 22 28 44z" fill="#9aa85a" />
		<path d="M28 72h44l-2 14H30z" fill="#6b4a2a" />
		<ellipse cx="50" cy="34" rx="17" ry="15" fill="#a9b866" />
		<circle cx="43" cy="31" r="4.5" fill="#fff" /><circle cx="56" cy="31" r="4.5" fill="#fff" />
		<circle cx="42" cy="32" r="2" fill="#22280f" /><circle cx="55" cy="32" r="2" fill="#22280f" />
		<path d="M38 25l10 3M62 25l-9 3" stroke="#5c6a2c" stroke-width="3" stroke-linecap="round" />
		<path d="M40 42h20" stroke="#4a5522" stroke-width="3" stroke-linecap="round" />
		<path d="M42 42l2-7 3 7M54 42l3-7 2 7" fill="#fff" />
		<path d="M22 60c-6-4-8-12-4-18 6 2 10 8 8 16z" fill="#9aa85a" />
	{:else if id === 'armadura'}
		<path d="M10 70l8-44 4 1-6 44z" fill="#dfe5ea" stroke="#8a9299" stroke-width="1.5" />
		<path d="M8 62l14 4-1 4-14-4z" fill="#7d868e" />
		<path d="M32 50h32l4 26H28z" fill="#8d959c" />
		<path d="M48 50v26M30 62h36" stroke="#5c646b" stroke-width="2.5" />
		<path d="M24 50h14v8H24zM58 50h14v8H58z" fill="#a7b0b8" />
		<path d="M36 76h10v12H34zM50 76h10l2 12H50z" fill="#7d868e" />
		<path d="M32 44c0-16 6-24 16-24s16 8 16 24z" fill="#a7b0b8" />
		<path d="M34 34h28v8H34z" fill="#14181b" />
		<circle cx="42" cy="38" r="2.4" fill="#7dd3fc" /><circle cx="54" cy="38" r="2.4" fill="#7dd3fc" />
		<path d="M48 20c2-8 8-12 14-10-4 2-6 6-8 12z" fill="#c8332b" />
	{:else if id === 'lobo'}
		<path d="M70 56c12-4 18-14 16-24-6 6-12 8-20 10z" fill="#6f747c" />
		<path d="M30 52h38c8 0 12 8 10 18l-2 18h-8l-2-14H44l-2 14h-8l-2-16z" fill="#8a8f97" />
		<path d="M26 26l4-14 8 12zM44 24l8-12 2 14z" fill="#6f747c" />
		<path d="M6 50l14-22c8-6 24-6 32 2 6 8 4 22-6 28-8 4-16 4-22 0z" fill="#9ba0a8" />
		<path d="M6 50l16 2 8 8c-8 2-18 0-24-10z" fill="#e9e4da" />
		<circle cx="6" cy="50" r="3" fill="#1b1b1f" />
		<path d="M24 36l10 4-8 2z" fill="#ffe36b" /><circle cx="29" cy="39" r="1.6" fill="#1b1b1f" />
		<path d="M12 55l2 5 3-4 2 5 3-4 2 5" fill="#fff" />
	{:else if id === 'gosma'}
		<path d="M14 84c-4-24 6-52 34-52s38 28 34 52c-6 4-10-6-16 0s-12-4-18 0-12-6-18 0-12-4-16 0z" fill="#58b368" />
		<path d="M26 46c6-8 16-10 22-10" fill="none" stroke="#b6f0c0" stroke-width="4" stroke-linecap="round" />
		<circle cx="36" cy="58" r="7" fill="#fff" /><circle cx="56" cy="58" r="7" fill="#fff" />
		<circle cx="34" cy="59" r="3" fill="#143a1c" /><circle cx="54" cy="59" r="3" fill="#143a1c" />
		<ellipse cx="46" cy="72" rx="6" ry="4" fill="#1f5a2c" />
		<path d="M62 44l6 4-2 6-8-2z" fill="#99a19c" />
		<circle cx="18" cy="26" r="4" fill="#58b368" /><circle cx="10" cy="38" r="2.5" fill="#58b368" />
	{:else if id === 'gargula'}
		<path d="M48 46L16 14l2 34 12 6zM48 46l32-32-2 34-12 6z" fill="#6d737a" />
		<path d="M30 86c-4-20 4-38 18-38s22 18 18 38z" fill="#8a9097" />
		<path d="M34 86l-6 4h14zM62 86l6 4H54z" fill="#6d737a" />
		<path d="M36 26l-6-14 12 8zM60 26l6-14-12 8z" fill="#6d737a" />
		<ellipse cx="48" cy="38" rx="15" ry="14" fill="#9aa0a7" />
		<path d="M38 34l8 3-7 3zM58 34l-8 3 7 3z" fill="#ff5d6c" />
		<path d="M40 46h16l-3 5h-10z" fill="#3a3f45" />
		<path d="M42 46l2 4 2-4M50 46l2 4 2-4" fill="#fff" />
		<path d="M40 62c4 6 12 6 16 0" fill="none" stroke="#6d737a" stroke-width="3" />
	{:else if id === 'cavaleiro-negro'}
		<path d="M30 48c-10 12-12 28-8 40h52c4-12 2-28-8-40z" fill="#7a1f24" />
		<path d="M8 74l6-56 5 1-4 56z" fill="#c9cdd2" stroke="#7d868e" stroke-width="1.5" />
		<path d="M4 64l18 3-1 5-18-3z" fill="#e8b84a" />
		<path d="M32 50h32l4 28H28z" fill="#2a2a32" />
		<path d="M48 50v28M30 64h36" stroke="#4a4a56" stroke-width="2.5" />
		<path d="M22 48h16v10H22zM58 48h16v10H58z" fill="#3a3a44" />
		<path d="M36 78h10v10H34zM50 78h10l2 10H50z" fill="#1f1f26" />
		<path d="M31 44c0-18 7-26 17-26s17 8 17 26z" fill="#33333c" />
		<path d="M34 33h28v5H34z" fill="#0c0c10" />
		<path d="M36 35.5h24" stroke="#ff3b3b" stroke-width="2.5" stroke-linecap="round" />
		<path d="M48 18c0-10 8-16 18-14-6 4-8 10-10 16z" fill="#c8332b" />
	{:else if id === 'golem'}
		<path d="M26 44h44l6 30H20z" fill="#8b8478" />
		<path d="M6 46h16v28H8zM74 46h16l-2 28H74z" fill="#7a7368" />
		<path d="M4 72h20v12H6zM72 72h20l-2 12H72z" fill="#6b655b" />
		<path d="M28 74h16v14H26zM52 74h16l2 14H52z" fill="#7a7368" />
		<path d="M32 16h32l4 28H28z" fill="#9a9386" />
		<path d="M30 30h36M48 44v30M26 58h44" stroke="#5c574e" stroke-width="2.5" />
		<path d="M36 24h9v6h-9zM51 24h9v6h-9z" fill="#7dd3fc" />
		<path d="M44 52l4-5 4 5-4 5z" fill="#7dd3fc" />
		<path d="M38 36h20" stroke="#3a362f" stroke-width="3" stroke-linecap="round" />
	{:else if id === 'fantasma'}
		<path d="M20 86V46c0-18 12-28 28-28s28 10 28 28v40l-9-8-9 8-10-8-10 8-9-8z" fill="#e8f3f1" opacity="0.92" />
		<path d="M28 44c2-10 10-16 20-16" fill="none" stroke="#fff" stroke-width="4" stroke-linecap="round" />
		<ellipse cx="36" cy="48" rx="6" ry="9" fill="#12262a" /><ellipse cx="56" cy="48" rx="6" ry="9" fill="#12262a" />
		<ellipse cx="46" cy="66" rx="6" ry="8" fill="#12262a" />
		<path d="M10 60c4-6 8-6 12 0M74 62c4-6 8-6 12 0" fill="none" stroke="#e8f3f1" stroke-width="4" stroke-linecap="round" />
	{:else if id === 'esqueletos'}
		{#each [{ x: 44, y: 6, s: 0.8, o: 0.75 }, { x: 4, y: 12, s: 1, o: 1 }] as k (k.x)}
			<g transform="translate({k.x} {k.y}) scale({k.s})" opacity={k.o}>
				<path d="M4 62l6-40 3 1-5 40z" fill="#c9cdd2" />
				<path d="M22 34h20v6H22zM24 42h16v5H24zM26 49h12v5H26z" fill="#efe9d8" />
				<path d="M31 30v28" stroke="#cfc8b4" stroke-width="3" />
				<path d="M26 56l-2 18M38 56l2 18" stroke="#efe9d8" stroke-width="4" stroke-linecap="round" />
				<path d="M18 34l-6 16M46 34l6 14" stroke="#efe9d8" stroke-width="4" stroke-linecap="round" />
				<path d="M18 16c0-10 6-14 14-14s14 4 14 14c0 6-3 9-6 10v4H24v-4c-3-1-6-4-6-10z" fill="#f7f2e4" />
				<circle cx="26" cy="15" r="4" fill="#1b1b1f" /><circle cx="37" cy="15" r="4" fill="#1b1b1f" />
				<path d="M27 26v4M31 26v4M35 26v4" stroke="#1b1b1f" stroke-width="1.5" />
			</g>
		{/each}
	{:else if id === 'vampiro'}
		<path d="M14 88c-2-26 6-46 14-52l-6-18 18 12h16l18-12-6 18c8 6 16 26 14 52z" fill="#7a1f24" />
		<path d="M30 88c0-20 6-36 18-36s18 16 18 36z" fill="#1f1f26" />
		<path d="M42 52h12l-6 12z" fill="#f4f1ea" />
		<circle cx="48" cy="36" r="15" fill="#e6e2ee" />
		<path d="M33 34c0-12 7-18 15-18s15 6 15 18c-4-6-8-8-11-8l-4 6-4-6c-3 0-7 2-11 8z" fill="#17171d" />
		<path d="M38 36l8 2-7 3zM58 36l-8 2 7 3z" fill="#c8332b" />
		<path d="M42 45h12" stroke="#5a1a20" stroke-width="2" stroke-linecap="round" />
		<path d="M43 45l1.5 5 1.5-5M50 45l1.5 5 1.5-5" fill="#fff" />
	{:else}
		<!-- The dragon: head low and forward, wings up, smoke at the nose. -->
		<path d="M52 40L70 4l22 30-18 6 12 12-28 2z" fill="#8f2a22" />
		<path d="M70 4l4 36M92 34l-18 6" stroke="#5e1a15" stroke-width="2" />
		<path d="M40 88c-6-20 2-40 22-44 16-2 26 10 26 24 0 10-6 18-14 20z" fill="#c8402e" />
		<path d="M48 88c-2-12 2-24 12-28 8 6 10 18 6 28z" fill="#f2c27a" />
		<path d="M50 70h16M49 78h18" stroke="#c99a52" stroke-width="2" />
		<path d="M30 30l-6-16 14 10zM48 26l4-16 8 16z" fill="#f2e2b8" />
		<path d="M4 58l10-22c8-10 30-12 42-2 8 8 8 22-2 30-10 6-22 8-34 6z" fill="#d94a34" />
		<path d="M4 58l18 2 10 10c-12 0-22-4-28-12z" fill="#f2c27a" />
		<path d="M22 40l14 4-11 5z" fill="#ffe36b" /><path d="M29 41v7" stroke="#1b1b1f" stroke-width="2.5" />
		<circle cx="8" cy="54" r="2" fill="#3a0f0a" />
		<path d="M12 63l2 5 3-4 2 5 3-4 2 5 3-4" fill="#fff" />
		<g fill="#b9b9b9" opacity="0.7"><circle cx="4" cy="44" r="4" /><circle cx="10" cy="36" r="3" /><circle cx="3" cy="32" r="2" /></g>
	{/if}
</svg>
