// Dice faces drawn as gradients: one element per face instead of one per pip.
export const PIPS: Record<number, number[]> = {
	1: [4],
	2: [0, 8],
	3: [0, 4, 8],
	4: [0, 2, 6, 8],
	5: [0, 2, 4, 6, 8],
	6: [0, 2, 3, 5, 6, 8]
};
const POS = [26.7, 50, 73.3];
/** A background-image with the pips of face v on a 3×3 grid; --pip sets their radius. */
export const pipBg = (v: number, ink = '#1d1d1d') =>
	(PIPS[v] ?? [])
		.map((n) => `radial-gradient(circle var(--pip, 3.6px) at ${POS[n % 3]}% ${POS[Math.floor(n / 3)]}%, ${ink} 80%, transparent 100%)`)
		.join(',');
