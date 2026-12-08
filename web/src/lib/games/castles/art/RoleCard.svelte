<script lang="ts">
	// A character card face, drawn as if by hand: an ink sketch of the person on old paper,
	// with a watercolor wash that slips a little outside the lines, and the character's
	// shield in the top-right and bottom-left corners. size is the card's height.
	import RoleArt from './RoleArt.svelte';
	import { roleInfo, type Role } from '../types';

	let { role, size = 96, dim = false }: { role: Role; size?: number; dim?: boolean } = $props();

	const uid = $props.id();
	const w = $derived(Math.round(size * (100 / 140)));
	const corner = $derived(Math.max(8, Math.round(w * 0.24)));
	const c = $derived(roleInfo[role].color);
	const ink = '#3b2616';
	const skin = '#efc9a0';
	const steel = '#b9c0c6';
	const gold = '#d9a441';
	const cream = '#f7efdc';
	const seeds: Record<Role, number> = { baron: 3, mercenary: 7, knight: 11, herald: 5, guardian: 9 };
</script>

{#snippet person()}
	{#if role === 'baron'}
		<path d="M22 127C22 105 32 93 50 93s28 12 28 34z" fill={c} />
		<path d="M38 105q12 12 24 0" fill="none" stroke={gold} stroke-width="2.2" />
		<circle cx="50" cy="112" r="3.2" fill={gold} />
		<path d="M29 100c6-9 36-9 42 0-6 7-36 7-42 0z" fill={cream} />
		<path d="M32 99l3 3M38 96l2 4M45 95l1 4M55 95l-1 4M62 96l-2 4M68 99l-3 3" fill="none" />
		<ellipse cx="50" cy="71" rx="14.5" ry="16.5" fill={skin} />
		<path d="M42 85q8 7 16 0" fill="none" />
		<circle cx="41" cy="77" r="2.6" fill="#e59a86" class="solid" stroke="none" />
		<circle cx="59" cy="77" r="2.6" fill="#e59a86" class="solid" stroke="none" />
		<path d="M43 69q2-2.4 4 0M53 69q2-2.4 4 0" fill="none" />
		<path d="M42 79c4-4 7-2 8-1 1-1 4-3 8 1-4 2.6-7 1.6-8 .6-1 1-4 2-8-.6z" fill={ink} class="solid" />
		<path d="M33 61c1-13 33-13 34 0-7-4-27-4-34 0z" fill={c} />
		<path d="M34 61c8-3 24-3 32 0" fill="none" />
		<path d="M61 52c4-9 11-15 19-18-4 6-9 12-15 20z" fill={cream} />
	{:else if role === 'mercenary'}
		<path d="M22 127C22 105 32 93 50 93s28 12 28 34z" fill="#5b4a40" />
		<path d="M29 98C25 72 33 46 50 44s25 28 21 54c-7-6-35-6-42 0z" fill={c} />
		<ellipse cx="50" cy="73" rx="11" ry="13.5" fill={skin} />
		<path d="M38.5 68c2-11 21-11 23 0-6-4.5-17-4.5-23 0z" fill={ink} class="solid" opacity="0.55" />
		<path d="M43 71l5 1.4M52 72.4l5-1.4" fill="none" stroke-width="2.4" />
		<path d="M38 77c5 6 19 6 24 0l.5 10c-6 5-19 5-25 0z" fill="#6b4a3a" />
		<path d="M42 82l16 0M44 86h12" fill="none" />
		<path d="M33 88l-4 12M67 88l4 12" fill="none" />
		<path d="M66 113L80 92l2.4 2L69 115z" fill="#d6dadd" />
		<path d="M61.5 110.5l10 6.5" fill="none" stroke-width="3" />
		<path d="M65 117l-4 7" fill="none" stroke-width="3.4" />
	{:else if role === 'knight'}
		<path d="M22 127C22 105 32 93 50 93s28 12 28 34z" fill={steel} />
		<path d="M40 127l2-27h16l2 27z" fill={c} />
		<path d="M50 104v18M44 110h12" fill="none" stroke-width="2.2" />
		<path d="M23 113c0-14 11-19 19-15-4 6-8 12-19 15zM77 113c0-14-11-19-19-15 4 6 8 12 19 15z" fill={steel} />
		<path d="M27 108l5-3M73 108l-5-3" fill="none" />
		<path d="M35 87V64c0-15 30-15 30 0v23c-5 4-25 4-30 0z" fill={steel} />
		<path d="M50 51v36" fill="none" />
		<path d="M38.5 71h23" fill="none" stroke-width="3.4" />
		<circle cx="44" cy="79" r="1.2" fill={ink} class="solid" />
		<circle cx="50" cy="79" r="1.2" fill={ink} class="solid" />
		<circle cx="56" cy="79" r="1.2" fill={ink} class="solid" />
		<path d="M50 52c-2-12 6-22 19-24-6 6-8 14-10 24z" fill={c} />
		<path d="M55 47c2-6 5-10 10-13" fill="none" />
	{:else if role === 'herald'}
		<path d="M22 127C22 105 32 93 50 93s28 12 28 34z" fill={c} />
		<path d="M41 94l9 11 9-11" fill={cream} />
		<path d="M30 110l6 4M70 110l-6 4" fill="none" />
		<ellipse cx="51" cy="71" rx="13" ry="15.5" fill={skin} />
		<path d="M45 68q2-2.4 4 0M55 68q2-2.4 4 0" fill="none" />
		<path d="M35 63c3-13 27-15 31-4l-30 6z" fill={c} />
		<path d="M60 55c6-14 16-22 26-28-6 10-14 20-24 30z" fill={cream} />
		<path d="M63 54c6-8 13-15 20-22" fill="none" />
		<path d="M48 79L22 73" fill="none" stroke={gold} stroke-width="3.4" />
		<path d="M22 66l-11-5v25l11-5z" fill={gold} />
		<path d="M24 74l11 3-1 15-5-4-6 4z" fill={c} />
		<path d="M25 80l9 2" fill="none" stroke={cream} stroke-width="1.6" />
	{:else}
		<path d="M28 127V40" fill="none" stroke="#7a5230" stroke-width="2.8" />
		<path d="M28 31l-3.6 10h7.2z" fill="#d6dadd" />
		<path d="M22 127C22 105 32 93 50 93s28 12 28 34z" fill={c} />
		<path d="M37 72c-2 10 0 22-3 33M63 72c2 10 0 22 3 33" fill="none" stroke="#7a4a26" stroke-width="4.4" />
		<path d="M34 80l3 1M35 88l3 1M35 96l3 1M66 80l-3 1M65 88l-3 1M65 96l-3 1" fill="none" stroke-width="1.2" />
		<ellipse cx="50" cy="72" rx="12.5" ry="15" fill={skin} />
		<path d="M36 75c-2-23 30-23 28 0-3-11-25-11-28 0z" fill="#7a4a26" />
		<path d="M38 64q12-5 24 0" fill="none" stroke={gold} stroke-width="2" />
		<path d="M44 71q2-2 4 0M52 71q2-2 4 0" fill="none" />
		<path d="M47 80.5q3 2 6 0" fill="none" stroke="#b8433a" stroke-width="1.8" />
		<path d="M56 97h24v21c0 6-12 10-12 10s-12-4-12-10z" fill="#6b5a8e" />
		<path d="M68 101v22M60 110h16" fill="none" stroke={cream} stroke-width="2" />
	{/if}
{/snippet}

<span class="rc" class:dim style="width: {w}px; height: {size}px">
	<svg viewBox="0 0 100 140" width={w} height={size} role="img" aria-label={roleInfo[role].name}>
		<defs>
			<filter id="sk-{uid}" x="-5%" y="-5%" width="110%" height="110%">
				<feTurbulence type="fractalNoise" baseFrequency="0.035" numOctaves="2" seed={seeds[role]} />
				<feDisplacementMap in="SourceGraphic" scale="2.6" xChannelSelector="R" yChannelSelector="G" />
			</filter>
			<radialGradient id="pp-{uid}" cx="45%" cy="40%" r="75%">
				<stop offset="0" stop-color="#f6ead0" />
				<stop offset="0.75" stop-color="#ead8b0" />
				<stop offset="1" stop-color="#d9c08e" />
			</radialGradient>
		</defs>
		<rect x="1" y="1" width="98" height="138" rx="8" fill="url(#pp-{uid})" />
		<g filter="url(#sk-{uid})">
			<rect x="5" y="5" width="90" height="130" rx="5" fill="none" stroke={ink} stroke-width="1" opacity="0.55" />
			<g class="wash" transform="translate(1.6 1.2)" opacity="0.85">{@render person()}</g>
			<g class="ink" stroke={ink} stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">{@render person()}</g>
			<path d="M30 128l4-4M36 128l4-4M60 128l4-4M66 128l4-4" stroke={ink} stroke-width="0.9" opacity="0.5" />
		</g>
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
	.wash :global(*) {
		stroke: none;
	}
	.ink :global(:not(.solid)) {
		fill: none;
	}
</style>
