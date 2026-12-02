// Art for the Tigrinho (an original tiger cub mascot, in three moods) and the Cofrinho CDB
// (a pink piggy bank), as SVG strings.

const O = 'stroke="#0b1311" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"';

export type Mood = 'idle' | 'happy' | 'sad';

/** The tiger cub's face (viewBox 0 0 120 110). */
export function tiger(mood: Mood): string {
	const eyes =
		mood === 'happy'
			? `<path d="M38 52 q8 -9 16 0 M66 52 q8 -9 16 0" fill="none" ${O}/>`
			: mood === 'sad'
				? `<path d="M38 50 l16 4 M82 50 l-16 4" fill="none" ${O}/><circle cx="46" cy="58" r="4" fill="#0b1311"/><circle cx="74" cy="58" r="4" fill="#0b1311"/><path d="M42 64 q-2 8 2 10 q4 -2 2 -10 Z" fill="#8fd3e8" stroke="#0b1311" stroke-width="1.5"/>`
				: `<circle cx="46" cy="54" r="6" fill="#0b1311"/><circle cx="74" cy="54" r="6" fill="#0b1311"/><circle cx="48" cy="52" r="2" fill="#fff"/><circle cx="76" cy="52" r="2" fill="#fff"/>`;
	const mouth =
		mood === 'happy'
			? `<path d="M48 78 q12 14 24 0 Z" fill="#c23a2e" ${O}/>`
			: mood === 'sad'
				? `<path d="M50 84 q10 -8 20 0" fill="none" ${O}/>`
				: `<path d="M50 78 q5 5 10 0 q5 5 10 0" fill="none" ${O}/>`;
	return `<svg viewBox="0 0 120 110" aria-hidden="true">
		<g ${O}>
			<path d="M20 34 L16 8 L42 22 Z" fill="#ff8a1f"/><path d="M100 34 L104 8 L78 22 Z" fill="#ff8a1f"/>
			<ellipse cx="60" cy="60" rx="46" ry="42" fill="#ff8a1f"/>
		</g>
		<path d="M24 20 L22 12 L32 18 Z M96 20 L98 12 L88 18 Z" fill="#ffc6d0"/>
		<g fill="#0b1311">
			<path d="M52 20 L56 34 L60 20 Z"/><path d="M62 20 L64 30 L68 20 Z"/><path d="M42 24 L48 34 L50 22 Z"/>
			<path d="M15 56 L30 58 L15 64 Z"/><path d="M105 56 L90 58 L105 64 Z"/><path d="M18 70 L30 68 L20 76 Z"/><path d="M102 70 L90 68 L100 76 Z"/>
		</g>
		<ellipse cx="60" cy="76" rx="26" ry="20" fill="#fff4e0" ${O}/>
		<path d="M54 66 L66 66 L60 73 Z" fill="#ff7a9a" stroke="#0b1311" stroke-width="2" stroke-linejoin="round"/>
		${eyes}${mouth}
		<path d="M30 74 l-14 -2 M30 80 l-14 4 M90 74 l14 -2 M90 80 l14 4" stroke="#0b1311" stroke-width="1.5" stroke-linecap="round"/>
	</svg>`;
}

/** The Cofrinho CDB: a pink piggy bank (viewBox 0 0 140 110). */
export const piggy = `<svg viewBox="0 0 140 110" aria-hidden="true">
	<g stroke="#0b1311" stroke-width="3" stroke-linejoin="round" stroke-linecap="round">
		<rect x="34" y="82" width="14" height="20" rx="4" fill="#f58fb0"/><rect x="86" y="82" width="14" height="20" rx="4" fill="#f58fb0"/>
		<path d="M18 56 q-10 -4 -8 6" fill="none"/>
		<ellipse cx="66" cy="60" rx="50" ry="36" fill="#ffadc6"/>
		<path d="M44 30 L48 12 L64 26 Z" fill="#f58fb0"/>
		<ellipse cx="114" cy="62" rx="12" ry="14" fill="#f58fb0"/>
		<rect x="54" y="26" width="26" height="6" rx="3" fill="#0b1311"/>
	</g>
	<circle cx="110" cy="58" r="2.5" fill="#0b1311"/><circle cx="117" cy="66" r="2.5" fill="#0b1311"/>
	<circle cx="90" cy="48" r="4" fill="#0b1311"/>
	<rect x="40" y="52" width="40" height="20" rx="5" fill="#fff4e0" stroke="#0b1311" stroke-width="2"/>
	<text x="60" y="67" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="13" fill="#b0306a">CDB</text>
	<path d="M30 46 q8 -10 20 -12" fill="none" stroke="#fff" stroke-width="4" stroke-linecap="round" opacity="0.6"/>
</svg>`;

/** A gold coin (viewBox 0 0 40 40). */
export const coin = `<svg viewBox="0 0 40 40" aria-hidden="true"><circle cx="20" cy="20" r="17" fill="#f2c230" stroke="#0b1311" stroke-width="3"/><circle cx="20" cy="20" r="11" fill="none" stroke="#c99a10" stroke-width="2"/><text x="20" y="26" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="16" fill="#7a5a00">$</text></svg>`;
