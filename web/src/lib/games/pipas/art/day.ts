// The time of day follows the match: dawn when the kites are dealt, night when the last
// one goes up. Every color of the scene comes from here, for the sky's shader (sky.ts) and,
// as CSS variables, for the rooftops and panels in front of it.

type RGB = [number, number, number];

interface Stop {
	at: number;
	/** The sky from the top of the screen down to the horizon. */
	top: string;
	mid: string;
	low: string;
	/** What far things fade into. */
	haze: string;
	/** Clouds, where the sun reaches them and where it doesn't. */
	lit: string;
	shade: string;
	/** Around the sun (or the moon). */
	glow: string;
	/** The sun over the horizon: 0 at the left or right edge… 1; and its height, in widths of a phone. */
	sunX: number;
	sunY: number;
	stars: number;
	/** The rooftops: far ones, near ones, and how lit the windows are. */
	far: string;
	near: string;
	window: number;
}

const stops: Stop[] = [
	{ at: 0, top: '#5b93c6', mid: '#a9cbe0', low: '#ffdcb4', haze: '#ffe9d0', lit: '#fff3df', shade: '#a7a9d3', glow: '#fff0c8', sunX: 0.8, sunY: 0.5, stars: 0, far: '#8d7fae', near: '#56406f', window: 0.1 },
	{ at: 0.3, top: '#3f7dbb', mid: '#86b8da', low: '#ffe0a8', haze: '#ffe8c4', lit: '#ffeccb', shade: '#9aa0d0', glow: '#ffedb8', sunX: 0.66, sunY: 0.46, stars: 0, far: '#7d74ab', near: '#4e3b6c', window: 0 },
	{ at: 0.58, top: '#466aa9', mid: '#c3a2bd', low: '#ffbe73', haze: '#ffd09a', lit: '#ffd398', shade: '#9081bb', glow: '#ffd98c', sunX: 0.46, sunY: 0.27, stars: 0, far: '#73609b', near: '#463163', window: 0.25 },
	{ at: 0.8, top: '#343a80', mid: '#a0619b', low: '#ff8f5e', haze: '#f29a7a', lit: '#ffa985', shade: '#69559a', glow: '#ffb070', sunX: 0.32, sunY: 0.07, stars: 0.25, far: '#553f80', near: '#332450', window: 0.75 },
	{ at: 1, top: '#10153c', mid: '#2d3272', low: '#6a5a9c', haze: '#57528f', lit: '#aebcf2', shade: '#30306b', glow: '#cfd9ff', sunX: 0.74, sunY: 0.72, stars: 1, far: '#2b275c', near: '#1c1840', window: 1 }
];

const rgb = (hex: string): RGB => [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255) as RGB;
const mix = (a: RGB, b: RGB, t: number) => a.map((x, i) => Math.sqrt(x * x * (1 - t) + b[i] * b[i] * t)) as RGB;
export const css = (c: RGB) => `rgb(${c.map((x) => Math.round(x * 255)).join(' ')})`;

const colors = ['top', 'mid', 'low', 'haze', 'lit', 'shade', 'glow', 'far', 'near'] as const;
const numbers = ['sunX', 'sunY', 'stars', 'window'] as const;

export type Palette = Record<(typeof colors)[number], RGB> & Record<(typeof numbers)[number], number>;

/** Every color at a moment of the day, from 0 (dawn) to 1 (night). */
export function paletteAt(day: number): Palette {
	const d = Math.min(1, Math.max(0, day));
	const i = Math.max(1, stops.findIndex((s) => s.at >= d));
	const a = stops[i - 1];
	const b = stops[i];
	const t = (d - a.at) / (b.at - a.at);
	const out = {} as Palette;
	for (const k of colors) out[k] = mix(rgb(a[k]), rgb(b[k]), t);
	for (const k of numbers) out[k] = a[k] + (b[k] - a[k]) * t;
	// The sun sets before the moon comes up: they never cross the sky as one.
	if (d > 0.8) {
		const down = (d - 0.8) / 0.2;
		out.sunX = down < 0.5 ? stops[3].sunX : stops[4].sunX;
		out.sunY = down < 0.5 ? stops[3].sunY - down * 0.7 : -0.1 + (down - 0.5) * 2 * (stops[4].sunY + 0.1);
	}
	return out;
}

/** The palette as CSS variables, for everything drawn in front of the sky. */
export function cssVars(p: Palette): string {
	return (
		colors.map((k) => `--sky-${k}:${css(p[k])}`).join(';') + `;--window:${p.window.toFixed(3)};--stars:${p.stars.toFixed(3)}`
	);
}
