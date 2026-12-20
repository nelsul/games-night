<script lang="ts">
	// The hero, facing right, drawn in layers so the armor they wear shows: boots, body,
	// head and hands each take the look of the piece in that slot (the server names the
	// looks, api/games/poco/content.go). A hero with no piece somewhere keeps their own
	// clothes there.
	let {
		hero,
		head = '',
		body = '',
		hands = '',
		feet = '',
		size = 96,
		label = ''
	}: {
		hero: string;
		head?: string;
		body?: string;
		hands?: string;
		feet?: string;
		size?: number;
		label?: string;
	} = $props();

	const metals: Record<string, string> = { ferro: '#a7b0b8', couro: '#a8692c', bronze: '#c98a3c', verde: '#4fae5b', ouro: '#f0c040' };
	const tunic = $derived(hero === 'arqueira' ? '#3f8a4c' : hero === 'mago' ? '#5b4bb0' : '#b33a3a');
	const trim = $derived(hero === 'arqueira' ? '#2a5e33' : hero === 'mago' ? '#3c3180' : '#7a2323');
	const hair = $derived(hero === 'arqueira' ? '#b5542a' : hero === 'mago' ? '#e9e4da' : '#5b3a1e');
	const boots = $derived(metals[feet] ?? '#4a2f18');
	const gloves = $derived(metals[hands] ?? '');
	const robe = $derived(hero === 'mago');
</script>

<svg viewBox="0 0 96 120" width={size} height={size * 1.25} role="img" aria-label={label || 'Herói'}>
	<ellipse cx="46" cy="113" rx="26" ry="5" fill="#000" opacity="0.4" />

	<!-- Behind: cloak, quiver, the arm that holds the shield. -->
	{#if body === 'manto'}
		<path d="M30 52c-10 16-12 38-8 56h44c4-18 2-40-8-56z" fill="#1d2a5c" />
		<g fill="#f2d675"><circle cx="30" cy="80" r="1.6" /><circle cx="62" cy="92" r="1.6" /><circle cx="36" cy="100" r="1.3" /><circle cx="58" cy="70" r="1.3" /></g>
	{/if}
	{#if hero === 'arqueira'}
		<path d="M26 50l8-4 6 30-8 3z" fill="#7a4a22" />
		<path d="M27 47l-3-9M31 45l-1-10M35 44l2-9" stroke="#e9e4da" stroke-width="2" stroke-linecap="round" />
	{/if}
	{#if hero === 'cavaleiro'}
		<circle cx="30" cy="72" r="15" fill="#8a9299" stroke="#5c646b" stroke-width="3" />
		<path d="M30 60v24M18 72h24" stroke="#b33a3a" stroke-width="4" />
		<circle cx="30" cy="72" r="3.5" fill="#e8b84a" />
	{/if}

	<!-- Legs and boots. A robe hides the legs. -->
	{#if !robe}
		<path d="M38 82h9v22h-9zM50 82h9v22h-9z" fill="#3a3230" />
	{/if}
	<path d="M36 102h12v9H34zM50 102h12l2 9H50z" fill={boots} />
	{#if feet === 'ferro' || feet === 'ouro'}<path d="M36 104h12M50 104h12" stroke="#fff" stroke-opacity="0.5" stroke-width="1.5" />{/if}

	<!-- Body. -->
	{#if robe}
		<path d="M34 52h28l5 52H29z" fill={tunic} />
		<path d="M48 52v52" stroke={trim} stroke-width="3" />
	{:else}
		<path d="M34 52h28l2 32H32z" fill={tunic} />
	{/if}
	<path d="M33 76h30v5H33z" fill={trim} />
	<rect x="45" y="75" width="7" height="7" rx="1.5" fill="#e8b84a" />
	{#if body === 'malha'}
		<path d="M34 52h28l1.500 24h-31z" fill="#8d959c" />
		<g fill="#5c646b">{#each [56, 61, 66, 71] as y (y)}{#each [38, 43, 48, 53, 58] as x (x)}<circle cx={x + (y % 2 ? 2 : 0)} cy={y} r="1.1" />{/each}{/each}</g>
	{:else if body === 'espinhos'}
		<path d="M34 52h28l1.500 24h-31z" fill="#4a4550" />
		<path d="M32 54l-8-7 9 1zM64 54l8-7-9 1zM40 52l2-7 3 7zM52 52l3-7 2 7z" fill="#c9cdd2" />
		<path d="M40 62l8 5 8-5" fill="none" stroke="#2c2932" stroke-width="2.5" />
	{:else if body === 'placas'}
		<path d="M34 52h28l1.500 24h-31z" fill="#dfe5ea" />
		<path d="M34 52h28M48 52v24M36 64h24" stroke="#e8b84a" stroke-width="2.5" />
		<path d="M30 52h10v7H31zM56 52h10l-1 7h-9z" fill="#c2cad1" />
	{:else if body === 'escamas'}
		<path d="M34 52h28l1.500 24h-31z" fill="#b8402e" />
		<g fill="none" stroke="#ffb38a" stroke-width="1.6">{#each [58, 65, 72] as y (y)}{#each [37, 45, 53] as x (x)}<path d="M{x + (y === 65 ? 4 : 0)} {y}q3.5 5 7 0" />{/each}{/each}</g>
	{:else if body === 'manto'}
		<path d="M32 52h32l-4 9H36z" fill="#1d2a5c" />
		<circle cx="48" cy="57" r="2.6" fill="#f2d675" />
	{/if}

	<!-- Head. -->
	<circle cx="49" cy="36" r="15" fill="#f0c9a0" />
	<circle cx="56" cy="35" r="2.2" fill="#2a1c12" />
	<path d="M52 43q4 2 8 0" fill="none" stroke="#2a1c12" stroke-width="1.8" stroke-linecap="round" />
	{#if hero === 'mago'}
		<path d="M44 44c2 12 14 14 18 2-4 4-12 4-18-2z" fill={hair} />
	{/if}
	{#if head === 'ferro' || head === 'chifres'}
		<path d="M33 36c0-12 7-18 16-18s16 6 16 18l-6-3H39z" fill="#a7b0b8" />
		<path d="M33 34h32v4H33z" fill="#7d868e" />
		<path d="M58 34h4v10h-4z" fill="#7d868e" />
		{#if head === 'chifres'}
			<path d="M35 26c-8-2-12-10-9-17 2 7 6 10 12 11zM63 26c8-2 12-10 9-17-2 7-6 10-12 11z" fill="#efe6d0" />
		{/if}
	{:else if head === 'capuz'}
		<path d="M31 44c-3-16 5-27 18-27s20 9 17 22c-4-8-10-11-17-11-8 0-12 6-12 16z" fill="#4e6b3a" />
		<path d="M31 44c2 5 6 8 10 9l-4-9z" fill="#3b5229" />
	{:else if head === 'coroa'}
		<path d="M34 30c2-8 8-12 15-12s13 4 15 12c-9-4-21-4-30 0z" fill={hair} />
		<path d="M35 24l3-9 5 6 6-8 6 8 5-6 3 9z" fill="#b98a3c" stroke="#7a5a22" stroke-width="1.5" />
		<circle cx="49" cy="20" r="2" fill="#c8332b" />
	{:else if hero === 'mago'}
		<path d="M30 28h38l-5 4H35z" fill="#3c3180" />
		<path d="M36 28c4-14 8-22 15-27 0 10 4 18 11 27z" fill="#5b4bb0" />
		<circle cx="50" cy="14" r="2" fill="#f2d675" />
	{:else if hero === 'arqueira'}
		<path d="M34 34c0-10 7-16 15-16s14 4 15 12c-8-5-20-4-25 6z" fill={hair} />
		<path d="M35 30c-8 4-10 14-6 24 3-6 6-10 6-18z" fill={hair} />
	{:else}
		<path d="M34 32c1-9 7-14 15-14s14 5 15 12c-9-4-21-3-30 2z" fill={hair} />
	{/if}

	<!-- The front arm and what it holds. -->
	{#if hero === 'cavaleiro'}
		<path d="M70 66l14-34 4 2-12 35z" fill="#dfe5ea" stroke="#8a9299" stroke-width="1.5" />
		<path d="M64 62l14 8-2 4-14-8z" fill="#e8b84a" />
	{:else if hero === 'arqueira'}
		<path d="M72 40c12 12 12 36 0 48" fill="none" stroke="#7a4a22" stroke-width="4" stroke-linecap="round" />
		<path d="M72 40v48" stroke="#e9e4da" stroke-width="1.2" />
	{:else}
		<path d="M74 34v76" stroke="#7a4a22" stroke-width="4" stroke-linecap="round" />
		<circle cx="74" cy="30" r="7" fill="#7dd3fc" stroke="#e8b84a" stroke-width="2" />
		<circle cx="72" cy="28" r="2" fill="#fff" opacity="0.8" />
	{/if}
	<path d="M56 56l14 8-3 6-14-7z" fill={tunic} />
	<circle cx="70" cy="66" r="5" fill={gloves || '#f0c9a0'} />
	{#if gloves}<path d="M62 60l6 3-2 5-6-3z" fill={gloves} />{/if}
</svg>
