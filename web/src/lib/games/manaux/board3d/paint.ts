// What the 3D board shows as pictures: the 40 spaces, the plaques on the map, the dice
// faces, the pawns' figures and soft shadows, painted on canvases that become textures.
// Each space is painted again only when what it shows changes (Scene.svelte keeps a key
// per space). The look follows the CSS board (board/Board.svelte) closely.
import { ART } from '../art/art';
import { charSvg } from '../art/chars';
import { PIPS } from '../dice';
import { decks, money, type MatchView } from '../types';
import { SERIF, WORDMARK_CSS } from '../wordmark';
import { CORNER, EDGE, FRAME, RING, rect, type Rect } from '../board/geometry';

export const SANS = "Inter, system-ui, -apple-system, 'Segoe UI', sans-serif";
export const DISPLAY = "'Bricolage Grotesque', Inter, system-ui, sans-serif";

export function canvas(w: number, h: number) {
	const c = document.createElement('canvas');
	c.width = Math.max(1, Math.round(w));
	c.height = Math.max(1, Math.round(h));
	return c;
}

// ---------- pictures from SVG strings ----------

const images = new Map<string, HTMLImageElement>();
const loading = new Map<string, Promise<HTMLImageElement | null>>();

/** An SVG string at a size, with currentColor set: the image's source. */
const svgSrc = (svg: string, w: number, h: number, ink: string) =>
	svg
		.replace(/<svg([^>]*?)\swidth="[^"]*"/, '<svg$1')
		.replace(/<svg([^>]*?)\sheight="[^"]*"/, '<svg$1')
		.replace('<svg ', `<svg xmlns="http://www.w3.org/2000/svg" width="${Math.round(w)}" height="${Math.round(h)}" `)
		.replaceAll('currentColor', ink);

/** An SVG string at a size, as an image (cached). Resolves to null if it can't load. */
export function svgImage(svg: string, w: number, h: number, ink = '#0b1311'): Promise<HTMLImageElement | null> {
	const key = svgSrc(svg, w, h, ink);
	const done = images.get(key);
	if (done) return Promise.resolve(done);
	let p = loading.get(key);
	if (!p) {
		p = new Promise((resolve) => {
			const img = new Image();
			img.onload = () => {
				images.set(key, img);
				resolve(img);
			};
			img.onerror = () => resolve(null);
			img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(key);
		});
		loading.set(key, p);
	}
	return p;
}

/** The image svgImage loaded, or null while it hasn't. */
const got = (svg: string, w: number, h: number, ink = '#0b1311') => images.get(svgSrc(svg, w, h, ink)) ?? null;

/** Waits for the board's fonts (they come from Google), at most a moment. True when
 * they all came in time. */
export async function fontsReady() {
	if (!document.fonts?.load) return true;
	const wait = Promise.all([
		document.fonts.load(`800 14px Inter`),
		document.fonts.load(`700 13px Inter`),
		document.fonts.load(`800 15px 'Bricolage Grotesque'`),
		serifReady()
	]).then(
		() => true,
		() => false
	);
	return Promise.race([wait, new Promise<boolean>((r) => setTimeout(() => r(false), 2500))]);
}

let serif: Promise<boolean> | undefined;
/** Loads the wordmark's serif for the title plaque: its stylesheet (the one Title.svelte
 * links, added if the page doesn't have it yet), then both faces, only the letters of
 * "Banco MANAUX". True once they're in; false when they can't come (offline), and the
 * plaque keeps the fallback serif. Asked once per page. */
export function serifReady(): Promise<boolean> {
	serif ??= (async () => {
		if (!document.fonts?.load) return false;
		let link = document.querySelector<HTMLLinkElement>(`link[rel="stylesheet"][href="${WORDMARK_CSS}"]`);
		if (!link) {
			link = document.createElement('link');
			link.rel = 'stylesheet';
			link.href = WORDMARK_CSS;
			document.head.append(link);
		}
		// Until the stylesheet is in, the page knows no such font and load() finds nothing.
		if (!link.sheet) {
			const l = link;
			await new Promise((r) => {
				l.addEventListener('load', r, { once: true });
				l.addEventListener('error', r, { once: true });
				setTimeout(r, 10000);
			});
		}
		try {
			const found = await Promise.all([
				document.fonts.load(`900 11px 'Bodoni Moda'`, 'MANAUX'),
				document.fonts.load(`italic 700 11px 'Bodoni Moda'`, 'Banco')
			]);
			return found.every((faces) => faces.length > 0);
		} catch {
			return false;
		}
	})();
	return serif;
}

// ---------- small drawing helpers ----------

type Ctx = CanvasRenderingContext2D;

function roundRect(ctx: Ctx, x: number, y: number, w: number, h: number, r: number) {
	ctx.beginPath();
	ctx.roundRect(x, y, w, h, r);
}

/** Words broken into lines no wider than w. */
function wrap(ctx: Ctx, text: string, w: number): string[] {
	const lines: string[] = [];
	let line = '';
	for (const word of text.split(' ')) {
		const next = line ? `${line} ${word}` : word;
		if (line && ctx.measureText(next).width > w) {
			lines.push(line);
			line = word;
		} else line = next;
	}
	if (line) lines.push(line);
	return lines;
}

/** Text with letter spacing, centered on x (canvas letterSpacing isn't everywhere yet). */
function spaced(ctx: Ctx, text: string, x: number, y: number, gap: number) {
	const widths = [...text].map((ch) => ctx.measureText(ch).width);
	const total = widths.reduce((a, b) => a + b, 0) + gap * (widths.length - 1);
	let at = x - total / 2;
	ctx.textAlign = 'left';
	[...text].forEach((ch, k) => {
		ctx.fillText(ch, at, y);
		at += widths[k] + gap;
	});
	ctx.textAlign = 'center';
}

/** a mixed into b by k (0..1), like CSS color-mix in srgb. */
export function mix(a: string, b: string, k: number) {
	const p = (c: string) => [1, 3, 5].map((n) => parseInt(c.slice(n, n + 2), 16));
	const [x, y] = [p(a), p(b)];
	return `rgb(${x.map((v, n) => Math.round(v * k + y[n] * (1 - k))).join(',')})`;
}

// ---------- the spaces ----------

/** The four strips of the ring, each one side's corner and nine spaces (a pinwheel). */
export interface Strip {
	x: number;
	y: number;
	w: number;
	h: number;
	cells: number[];
}
const far = FRAME + RING - CORNER;
const LONG = CORNER + 9 * EDGE;
export const STRIPS: Strip[] = [
	{ x: FRAME + CORNER, y: far, w: LONG, h: CORNER, cells: [0, 1, 2, 3, 4, 5, 6, 7, 8, 9] },
	{ x: FRAME, y: FRAME + CORNER, w: CORNER, h: LONG, cells: [10, 11, 12, 13, 14, 15, 16, 17, 18, 19] },
	{ x: FRAME, y: FRAME, w: LONG, h: CORNER, cells: [20, 21, 22, 23, 24, 25, 26, 27, 28, 29] },
	{ x: far, y: FRAME, w: CORNER, h: LONG, cells: [30, 31, 32, 33, 34, 35, 36, 37, 38, 39] }
];

/** Everything a space shows. Its key changes exactly when it must be painted again. */
export interface Look {
	name: string;
	kind: string;
	band: string; // group color, for neighborhoods
	group: string;
	river: boolean;
	sub: string;
	own: string; // owner's seat color, '' when the bank has it
	char: string; // owner's character
	mort: boolean;
	built: boolean; // something stands on it, next to the color band
	embargo: boolean;
	icon: string;
	iconColor: string;
	corner: string;
	cornerSub: string;
}
export const lookKey = (l: Look) => JSON.stringify(l);

const cornerArt: Record<string, string> = { start: 'start', jail: 'jam', pot: 'igarape', gojail: 'bus' };
const extraIcons: Record<string, string> = {
	plane: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M2 16l20-6-2-2-8 2-5-6H5l3 7-4 1-2-2H1l1 4z"/><path d="M3 21h18"/></svg>`,
	tax: `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10l9-6 9 6"/><path d="M5 10v9h14v-9"/><path d="M9 19v-5h6v5"/><path d="M15 7h2"/></svg>`
};
const iconSvg = (name: string) => extraIcons[name] ?? ART.icon[name] ?? '';

/** What space i shows now (as the CSS board's cells do). */
export function lookOf(match: MatchView, i: number, colors: Record<string, string>): Look {
	const sp = match.board[i];
	const owner = match.owner[i];
	const r = rect(i);
	let icon = 'tag';
	let iconColor = '#f2c230';
	if (sp.kind === 'boat') [icon, iconColor] = [sp.name === 'Aeroporto' ? 'plane' : 'boat', '#8fd3e8'];
	else if (sp.kind === 'inst') [icon, iconColor] = ['chip', '#39d0b8'];
	else if (sp.kind === 'card') [icon, iconColor] = [decks[sp.deck!].icon, decks[sp.deck!].color];
	else if (sp.kind === 'tax') [icon, iconColor] = ['tax', '#e8c9b8'];
	let sub = money(sp.price ?? 0);
	if (sp.kind === 'card') sub = 'Tire uma carta';
	else if (sp.kind === 'tax') sub = '10% de tudo';
	else if (sp.kind === 'zf') sub = 'Construa pela metade';
	else if (owner)
		sub = match.mortgaged[i] ? 'Hipotecado' : sp.kind === 'inst' ? `${money(match.rent[i] * 1000)} × dados` : `Aluguel ${money(match.rent[i])}`;
	const subs: Record<string, string> = {
		start: 'Passou? Receba R$ 200 mil',
		jail: 'Ou só de passagem',
		pot: `Fundo: ${money(match.pot)}`,
		gojail: 'Vá para a Djalma'
	};
	return {
		name: sp.name,
		kind: sp.kind,
		band: sp.kind === 'prop' ? match.groups[sp.group].color : '',
		group: sp.kind === 'prop' ? match.groups[sp.group].name : '',
		river: !!sp.river && sp.kind === 'prop',
		sub: r.side === 'corner' ? '' : sub,
		own: owner ? (colors[owner] ?? '#f2c230') : '',
		char: owner ? (match.players.find((p) => p.id === owner)?.char ?? '') : '',
		mort: !!match.mortgaged[i],
		built: sp.kind === 'prop' && match.level[i] > 0,
		embargo: !!match.embargo && sp.kind === 'prop' && sp.group === match.embargo.group,
		icon: r.side === 'corner' || sp.kind === 'prop' ? '' : icon,
		iconColor,
		corner: cornerArt[sp.kind] ?? '',
		cornerSub: subs[sp.kind] ?? ''
	};
}

/** The pictures a space needs, loaded before it's painted (in px of the strip). */
export function picturesFor(l: Look, r: Rect, s: number): Promise<unknown>[] {
	const out: Promise<unknown>[] = [];
	if (l.corner) out.push(svgImage(ART.corner[l.corner], r.w * s, r.h * s));
	if (l.icon) out.push(svgImage(iconSvg(l.icon), 30 * s, 30 * s));
	if (l.kind === 'prop') out.push(svgImage(ART.skyline, (r.w - 2) * s, 30 * s, '#1b2420'));
	if (l.char) out.push(svgImage(charSvg(l.char, 22), 22 * s, 27.5 * s));
	return out;
}

/** Paints space i on its strip's canvas, at s canvas pixels per board pixel. Its
 * pictures must be loaded (picturesFor). */
export function paintSpace(ctx: Ctx, strip: Strip, i: number, l: Look, s: number) {
	const r = rect(i);
	ctx.save();
	ctx.scale(s, s);
	ctx.translate(r.x - strip.x, r.y - strip.y);
	// The wood shows in the gaps between spaces.
	ctx.fillStyle = '#4a3424';
	ctx.fillRect(0, 0, r.w, r.h);
	const w = r.w - 2;
	const h = r.h - 2;
	ctx.translate(1, 1);
	roundRect(ctx, 0, 0, w, h, 2);
	ctx.clip();
	const base = l.own ? mix(l.own, '#f1ead9', 0.42) : '#f1ead9';
	ctx.fillStyle = base;
	ctx.fillRect(0, 0, w, h);
	ctx.textAlign = 'center';
	ctx.textBaseline = 'alphabetic';

	if (r.side === 'corner') paintCorner(ctx, l, w, h, s);
	else if (l.kind === 'prop') paintProp(ctx, r.side, l, w, h, s);
	else paintSpecial(ctx, r.side, l, w, h, s);

	if (l.embargo) {
		ctx.save();
		ctx.translate(w / 2, h / 2);
		ctx.rotate((-18 * Math.PI) / 180);
		ctx.font = `800 10px ${SANS}`;
		const tw = ctx.measureText('EMBARGO').width + 12 + 6;
		ctx.fillStyle = '#e23d3d';
		roundRect(ctx, -tw / 2, -9, tw, 17, 3);
		ctx.fill();
		ctx.fillStyle = '#fff';
		spaced(ctx, 'EMBARGO', 0, 4, 1);
		ctx.restore();
	}
	ctx.restore();
}

function paintCorner(ctx: Ctx, l: Look, w: number, h: number, s: number) {
	const art = l.corner ? got(ART.corner[l.corner], (w + 2) * s, (h + 2) * s) : null;
	if (art) ctx.drawImage(art, 0, 0, w, h);
	// The plate: name and what the corner does.
	ctx.font = `800 15px ${DISPLAY}`;
	const lines = wrap(ctx, l.name.toUpperCase(), w - 32);
	ctx.font = `400 11px ${SANS}`;
	const subs = wrap(ctx, l.cornerSub, w - 32);
	const ph = 12 + lines.length * 15.3 + 2 + subs.length * 13;
	const py = h - 8 - ph;
	ctx.fillStyle = '#0b1311';
	roundRect(ctx, 8, py, w - 16, ph, 6);
	ctx.fill();
	ctx.fillStyle = '#f4efe6';
	ctx.font = `800 15px ${DISPLAY}`;
	lines.forEach((t, k) => ctx.fillText(t, w / 2, py + 6 + 12.5 + k * 15.3));
	ctx.fillStyle = '#d8d0bf';
	ctx.font = `400 11px ${SANS}`;
	subs.forEach((t, k) => ctx.fillText(t, w / 2, py + 6 + lines.length * 15.3 + 2 + 10 + k * 13));
}

/** The name, maybe "≈ beira-rio", and the price or the owner's plate, top to bottom in
 * a box (x, y, w, h), like the CSS column with space between (tight: with none). */
function paintText(ctx: Ctx, l: Look, x: number, y: number, w: number, h: number, s: number, pad: [number, number, number], plate: Plate, tight = false) {
	const [top, side, bottom] = pad;
	const iw = w - 2 * side;
	ctx.font = `800 14px ${SANS}`;
	const names = wrap(ctx, l.name, iw);
	ctx.fillStyle = '#1b2420';
	names.forEach((t, k) => ctx.fillText(t, x + w / 2, y + top + 11.5 + k * 15.1, iw));
	const nameEnd = y + top + names.length * 15.1;
	const plateH = l.own ? platePaint(ctx, l, x + side, 0, iw, s, plate, false) : 0;
	const end = tight ? nameEnd + (l.river ? 16 : 4) + plateH : y + h - bottom;
	if (!l.own) {
		ctx.font = `700 13px ${SANS}`;
		ctx.fillStyle = '#4a5650';
		const subs = wrap(ctx, l.sub, iw);
		subs.forEach((t, k) => ctx.fillText(t, x + w / 2, end - 4 - (subs.length - 1 - k) * 15));
	} else platePaint(ctx, l, x + side, end, iw, s, plate, true);
	if (l.river) {
		const restTop = l.own ? end - plateH : end - 18;
		ctx.font = `800 10px ${SANS}`;
		ctx.fillStyle = '#1f6f8b';
		ctx.fillText('≈ beira-rio', x + w / 2, (nameEnd + restTop) / 2 + 4);
	}
}

/** How the owner's plate is laid out: the character over the rent, beside it (spaces on the
 * left and right are wide and short), or left out where something is built and the space is
 * narrow (the color and the roof still tell whose it is). */
type Plate = 'over' | 'beside' | 'none';

/** The owner's plate (their color, character and what it charges), ending at y. Returns
 * its height; paints only when draw is set. */
function platePaint(ctx: Ctx, l: Look, x: number, bottom: number, w: number, s: number, plate: Plate, draw: boolean) {
	const beside = plate === 'beside';
	const pic = beside ? 26 : 0; // the character's column
	ctx.font = `800 ${beside ? 11.5 : 12}px ${SANS}`;
	const lines = wrap(ctx, l.sub, w - 8 - pic);
	const text = lines.length * 13.2;
	const h = beside ? Math.max(27.5, text) + 7 : 3 + (plate === 'over' ? 28.5 : 0) + text + 5;
	if (!draw) return h;
	const y = bottom - h;
	ctx.fillStyle = l.own;
	roundRect(ctx, x, y, w, h, 8);
	ctx.fill();
	ctx.fillStyle = 'rgba(0,0,0,0.18)';
	ctx.fillRect(x + 4, bottom - 2, w - 8, 2);
	const img = l.char ? got(charSvg(l.char, 22), 22 * s, 27.5 * s) : null;
	ctx.fillStyle = '#0b1311';
	if (beside) {
		const tw = Math.min(w - 8 - pic, Math.max(...lines.map((t) => ctx.measureText(t).width)));
		const left = x + (w - pic - tw) / 2;
		if (img) ctx.drawImage(img, left, y + (h - 1 - 27.5) / 2, 22, 27.5);
		lines.forEach((t, k) => ctx.fillText(t, left + pic + tw / 2, y + (h - 1 - text) / 2 + 10.5 + k * 13.2, w - 8 - pic));
		return h;
	}
	if (img && plate === 'over') ctx.drawImage(img, x + w / 2 - 11, y + 3, 22, 27.5);
	const from = y + 3 + (plate === 'over' ? 28.5 : 0) + 10.5;
	lines.forEach((t, k) => ctx.fillText(t, x + w / 2, from + k * 13.2, w - 8));
	return h;
}

function paintProp(ctx: Ctx, side: string, l: Look, w: number, h: number, s: number) {
	const sky = got(ART.skyline, w * s, 30 * s, '#1b2420');
	if (sky) {
		ctx.globalAlpha = 0.07;
		ctx.drawImage(sky, 0, h - 30, w, 30);
		ctx.globalAlpha = 1;
	}
	const across = side === 'bottom' || side === 'top';
	const band = across ? { x: 0, y: side === 'top' ? h - 26 : 0, w, h: 26 } : { x: side === 'left' ? w - 24 : 0, y: 0, w: 24, h };
	ctx.fillStyle = l.band;
	ctx.fillRect(band.x, band.y, band.w, band.h);
	ctx.fillStyle = '#0b1311';
	ctx.save();
	ctx.translate(band.x + band.w / 2, band.y + band.h / 2);
	if (!across) ctx.rotate(Math.PI / 2);
	ctx.font = `800 ${across ? 10 : 9}px ${SANS}`;
	spaced(ctx, l.group.toUpperCase(), 0, across ? 3.6 : 3.2, across ? 1.2 : 1.08);
	ctx.restore();
	const box = across ? { x: 0, y: side === 'top' ? 0 : 26, w, h: h - 26 } : { x: side === 'left' ? 0 : 24, y: 0, w: w - 24, h };
	if (l.mort) stripes(ctx, box.x, box.y, box.w, box.h);
	// What is built stands next to the band: the writing keeps clear of it.
	if (l.built && !across) {
		box.w -= 41;
		if (side === 'right') box.x += 41;
	}
	// On the far side it rises over the space: there the rent goes right under the name.
	const far = l.built && side === 'top';
	const pad: [number, number, number] = !across ? [6, l.built ? 5 : 8, 10] : [l.built && !far ? 44 : 8, 5, 12];
	paintText(ctx, l, box.x, box.y, box.w, box.h, s, pad, !across ? 'beside' : l.built ? 'none' : 'over', far);
}

function paintSpecial(ctx: Ctx, side: string, l: Look, w: number, h: number, s: number) {
	ctx.fillStyle = l.own ? mix(l.own, '#e7dfcc', 0.42) : '#e7dfcc';
	ctx.fillRect(0, 0, w, h);
	if (l.mort) stripes(ctx, 0, 0, w, h);
	const icon = got(iconSvg(l.icon), 30 * s, 30 * s);
	const badge = (x: number, y: number, d: number) => {
		ctx.fillStyle = l.iconColor;
		ctx.beginPath();
		ctx.arc(x, y, d / 2, 0, Math.PI * 2);
		ctx.fill();
		const p = (d * 30) / 42;
		if (icon) ctx.drawImage(icon, x - p / 2, y - p / 2, p, p);
	};
	ctx.font = `800 14px ${SANS}`;
	// Owned, on the left or right: the icon beside the name, or the rent wouldn't fit.
	if (l.own && (side === 'left' || side === 'right')) {
		const d = 34;
		const names = wrap(ctx, l.name, w - 10 - d - 6);
		const nw = Math.max(...names.map((t) => ctx.measureText(t).width));
		const plateH = platePaint(ctx, l, 5, 0, w - 10, s, 'beside', false);
		const y = (h - (d + 5 + plateH)) / 2;
		const left = (w - d - 6 - nw) / 2;
		badge(left + d / 2, y + d / 2, d);
		ctx.fillStyle = '#1b2420';
		ctx.font = `800 14px ${SANS}`;
		names.forEach((t, k) => ctx.fillText(t, left + d + 6 + nw / 2, y + d / 2 + 4.5 + (k - (names.length - 1) / 2) * 15.1));
		platePaint(ctx, l, 5, y + d + 5 + plateH, w - 10, s, 'beside', true);
		return;
	}
	const names = wrap(ctx, l.name, w - 10);
	ctx.font = `700 13px ${SANS}`;
	const subs = wrap(ctx, l.sub, w - 10);
	const plateH = l.own ? platePaint(ctx, l, 5, 0, w - 10, s, 'over', false) : subs.length * 15;
	const total = 42 + 5 + names.length * 15.1 + 5 + plateH;
	let y = (h - total) / 2;
	badge(w / 2, y + 21, 42);
	y += 42 + 5;
	ctx.fillStyle = '#1b2420';
	ctx.font = `800 14px ${SANS}`;
	names.forEach((t, k) => ctx.fillText(t, w / 2, y + 11.5 + k * 15.1));
	y += names.length * 15.1 + 5;
	if (l.own) platePaint(ctx, l, 5, y + plateH, w - 10, s, 'over', true);
	else {
		ctx.fillStyle = '#4a5650';
		ctx.font = `700 13px ${SANS}`;
		subs.forEach((t, k) => ctx.fillText(t, w / 2, y + 11 + k * 15));
	}
}

/** A mortgaged space: diagonal stripes, a little darker. */
function stripes(ctx: Ctx, x: number, y: number, w: number, h: number) {
	ctx.save();
	ctx.beginPath();
	ctx.rect(x, y, w, h);
	ctx.clip();
	ctx.fillStyle = '#e3dccb';
	ctx.fillRect(x, y, w, h);
	ctx.strokeStyle = '#d6cfbd';
	ctx.lineWidth = 8 / Math.SQRT2;
	for (let k = -h; k < w + h; k += 16 / Math.SQRT2) {
		ctx.beginPath();
		ctx.moveTo(x + k, y);
		ctx.lineTo(x + k + h, y + h);
		ctx.stroke();
	}
	ctx.fillStyle = 'rgba(40,30,20,0.12)';
	ctx.fillRect(x, y, w, h);
	ctx.restore();
}

// ---------- the plaques on the map ----------

/** The title plaque (map units 624 × 116), as the CSS board shows it: a fine double frame
 * like a note's border, the stacked wordmark of Title.svelte at 48 px (its proportions, in
 * em of that size, are copied here) and the round under it. */
export function paintTitle(c: HTMLCanvasElement, s: number, round: number, max: number, inflation: number) {
	const ctx = c.getContext('2d')!;
	ctx.setTransform(s, 0, 0, s, 0, 0);
	ctx.clearRect(0, 0, 624, 116);
	plaque(ctx, 624, 116);
	ctx.strokeStyle = 'rgba(242,194,48,0.4)';
	ctx.lineWidth = 1;
	roundRect(ctx, 4.5, 4.5, 615, 107, 7.5);
	ctx.stroke();
	roundRect(ctx, 6.5, 6.5, 611, 103, 5.5);
	ctx.stroke();

	const F = 48;
	const line = `Rodada ${round} de ${max}${inflation > 100 ? ` · IPCA +${inflation - 100}%` : ''}`;
	// The column: "Banco" (0.4em), MANAUX (0.9em), the waves (0.16em, 0.08em under), gaps of
	// 0.02em, then 4 px and the round (16 px): centered in the plaque, inside its border.
	const top = 2 + (112 - (1.58 * F + 4 + 16)) / 2;
	const ls = 0.03 * F;
	const W = serifWidth(ctx, 900, false, 'MANAUX', F) + 6 * ls;
	const left = (624 - W) / 2;
	ctx.textAlign = 'left';
	ctx.textBaseline = 'alphabetic';

	// "Banco" in gold italic, between two double rules as wide as MANAUX.
	const bs = 0.4 * F;
	const bw = serifWidth(ctx, 700, true, 'Banco', bs);
	ctx.fillStyle = '#f2c230';
	serifText(ctx, 700, true, 'Banco', bs, (624 - bw) / 2, top + baseline(ctx, `italic 700 1000px ${SERIF}`, bs, bs), 0);
	ctx.globalAlpha = 0.75;
	const rule = (x0: number, x1: number) => {
		const y = top + (bs - 0.36 * bs) / 2;
		ctx.fillRect(x0, y, x1 - x0, 0.06 * bs);
		ctx.fillRect(x0, y + 0.3 * bs, x1 - x0, 0.06 * bs);
	};
	rule(left, (624 - bw) / 2 - 0.3 * bs);
	rule((624 + bw) / 2 + 0.3 * bs, left + W);
	ctx.globalAlpha = 1;

	// MANAUX in cream over its gold second plate.
	const mt = top + 0.42 * F;
	const by = mt + baseline(ctx, `900 1000px ${SERIF}`, F, 0.9 * F);
	ctx.fillStyle = '#9a7417';
	serifText(ctx, 900, false, 'MANAUX', F, left + 0.035 * F, by + 0.035 * F, ls);
	ctx.fillStyle = '#f4efe6';
	serifText(ctx, 900, false, 'MANAUX', F, left, by, ls);

	// The guilloche: two waves crossing, gold and river blue, tiles of 0.64em centered.
	const wt = top + 1.42 * F;
	const wh = 0.16 * F;
	const tile = 0.64 * F;
	const u = wh / 10; // the tile's own units: 40 × 10
	ctx.save();
	ctx.beginPath();
	ctx.rect(left, wt, W, wh);
	ctx.clip();
	ctx.lineWidth = 1.6 * u;
	const from = 312 - tile / 2 - Math.ceil((W / 2 - tile / 2) / tile) * tile;
	for (const [ink, dy] of [['#f2c230', -6], ['#8fd3e8', 6]] as const) {
		ctx.strokeStyle = ink;
		ctx.beginPath();
		for (let x = from; x < left + W; x += tile) {
			ctx.moveTo(x, wt + 5 * u);
			ctx.bezierCurveTo(x + 10 * u, wt + (5 + dy) * u, x + 10 * u, wt + (5 + dy) * u, x + 20 * u, wt + 5 * u);
			ctx.bezierCurveTo(x + 30 * u, wt + (5 - dy) * u, x + 30 * u, wt + (5 - dy) * u, x + 40 * u, wt + 5 * u);
		}
		ctx.stroke();
	}
	ctx.restore();

	const ry = top + 1.58 * F + 4 + baseline(ctx, `600 1000px ${SANS}`, 16, 16);
	ctx.textAlign = 'center';
	ctx.font = `600 16px ${SANS}`;
	ctx.fillStyle = '#b7c2bb';
	ctx.fillText(line, 312, ry);
}

/** Where the baseline sits in a CSS line box lh tall, for a font at px: the font's ascent and
 * descent centered in it, as CSS does. */
function baseline(ctx: Ctx, font1000: string, px: number, lh: number) {
	ctx.font = font1000;
	const m = ctx.measureText('M');
	const a = (m.fontBoundingBoxAscent || 900) / 1000;
	const d = (m.fontBoundingBoxDescent || 250) / 1000;
	return (lh - (a + d) * px) / 2 + a * px;
}

// The wordmark's serif is drawn at 11 px and scaled up: canvas text sets the font's optical
// size from its px, and Title.svelte asks for the small-print cut (opsz 11) at every size.
const OPSZ = 11;
const serifFont = (weight: number, italic: boolean) => `${italic ? 'italic ' : ''}${weight} ${OPSZ}px ${SERIF}`;

/** The width of a word in the wordmark's serif at px. */
function serifWidth(ctx: Ctx, weight: number, italic: boolean, text: string, px: number) {
	ctx.font = serifFont(weight, italic);
	return (ctx.measureText(text).width * px) / OPSZ;
}

/** A word in the wordmark's serif at px, from x on baseline y, with letter spacing ls (in
 * px, after each letter, kerning kept). */
function serifText(ctx: Ctx, weight: number, italic: boolean, text: string, px: number, x: number, y: number, ls: number) {
	const k = px / OPSZ;
	ctx.save();
	ctx.translate(x, y);
	ctx.scale(k, k);
	ctx.font = serifFont(weight, italic);
	if (!ls) ctx.fillText(text, 0, 0);
	else for (let i = 0; i < text.length; i++) ctx.fillText(text[i], ctx.measureText(text.slice(0, i)).width + (i * ls) / k, 0);
	ctx.restore();
}

/** The river gauge (230 × 74): cheia or vazante, and when it turns. */
export function paintGauge(c: HTMLCanvasElement, s: number, cheia: boolean, riverIn: number) {
	const ctx = c.getContext('2d')!;
	ctx.setTransform(s, 0, 0, s, 0, 0);
	ctx.clearRect(0, 0, 230, 74);
	plaque(ctx, 230, 74);
	ctx.textBaseline = 'alphabetic';
	ctx.textAlign = 'left';
	ctx.font = `800 12px ${SANS}`;
	ctx.fillStyle = '#8fd3e8';
	let at = 14;
	for (const ch of 'RIO') {
		ctx.fillText(ch, at, 24);
		at += ctx.measureText(ch).width + 1.2;
	}
	ctx.textAlign = 'right';
	ctx.font = `800 15px ${SANS}`;
	ctx.fillStyle = '#f4efe6';
	ctx.fillText(cheia ? 'Cheia' : 'Vazante', 216, 25);
	const bw = (230 - 28 - 8) / 3;
	for (let k = 0; k < 3; k++) {
		ctx.fillStyle = k < riverIn ? (cheia ? '#3a9fc4' : '#c9a26b') : '#26342f';
		roundRect(ctx, 14 + k * (bw + 4), 33, bw, 10, 3);
		ctx.fill();
	}
	ctx.textAlign = 'left';
	ctx.font = `400 11px ${SANS}`;
	ctx.fillStyle = '#b7c2bb';
	ctx.fillText(`Vira em ${riverIn} ${riverIn === 1 ? 'rodada' : 'rodadas'}`, 14, 62);
}

function plaque(ctx: Ctx, w: number, h: number) {
	ctx.fillStyle = 'rgba(11,19,17,0.92)';
	roundRect(ctx, 1, 1, w - 2, h - 2, 12);
	ctx.fill();
	ctx.strokeStyle = '#6b4c33';
	ctx.lineWidth = 2;
	ctx.stroke();
}

/** A deck's top (78 × 104): its color, icon and name. */
export async function paintDeckTop(d: string, s: number) {
	const c = canvas(78 * s, 104 * s);
	const ctx = c.getContext('2d')!;
	ctx.scale(s, s);
	ctx.fillStyle = decks[d].color;
	ctx.fillRect(0, 0, 78, 104);
	ctx.strokeStyle = 'rgba(255,255,255,0.45)';
	ctx.lineWidth = 3;
	roundRect(ctx, 1.5, 1.5, 75, 101, 4);
	ctx.stroke();
	const icon = await svgImage(ART.icon[decks[d].icon], 26 * s, 26 * s);
	ctx.font = `800 13px ${DISPLAY}`;
	const lines = wrap(ctx, decks[d].name, 66);
	const total = 26 + 4 + lines.length * 13.6;
	let y = (104 - total) / 2;
	if (icon) ctx.drawImage(icon, 26, y, 26, 26);
	y += 30;
	ctx.fillStyle = '#0b1311';
	ctx.textAlign = 'center';
	lines.forEach((t, k) => ctx.fillText(t, 39, y + 11 + k * 13.6));
	return c;
}

/** The side of a deck: the edges of the stacked cards. */
export function paintCardEdges() {
	const c = canvas(64, 64);
	const ctx = c.getContext('2d')!;
	for (let y = 0; y < 64; y += 3) {
		ctx.fillStyle = '#f4efe6';
		ctx.fillRect(0, y, 64, 2);
		ctx.fillStyle = '#cfc6b3';
		ctx.fillRect(0, y + 2, 64, 1);
	}
	return c;
}

// ---------- dice, pawns, shadows ----------

/** One die face with v pips. */
export function paintDieFace(v: number) {
	const n = 128;
	const c = canvas(n, n);
	const ctx = c.getContext('2d')!;
	ctx.fillStyle = '#fbf7ee';
	ctx.fillRect(0, 0, n, n);
	ctx.strokeStyle = '#e4dccb';
	ctx.lineWidth = 6;
	roundRect(ctx, 3, 3, n - 6, n - 6, 18);
	ctx.stroke();
	ctx.fillStyle = '#1d1d1d';
	const pos = [0.267, 0.5, 0.733];
	for (const p of PIPS[v] ?? []) {
		ctx.beginPath();
		ctx.arc(pos[p % 3] * n, pos[Math.floor(p / 3)] * n, n * 0.095, 0, Math.PI * 2);
		ctx.fill();
	}
	return c;
}

/** A character standing on the board, with a thin white outline (as the CSS pawn's
 * drop shadow). The picture is 40 × 50 board px plus the outline. */
export async function paintFigure(char: string) {
	const s = 4;
	const pad = 3;
	const img = await svgImage(charSvg(char, 40), 40 * s, 50 * s);
	const c = canvas((40 + 2 * pad) * s, (50 + 2 * pad) * s);
	const ctx = c.getContext('2d')!;
	if (!img) return c;
	// The outline: the figure in white, nudged around.
	const white = canvas(c.width, c.height);
	const w = white.getContext('2d')!;
	w.drawImage(img, pad * s, pad * s, 40 * s, 50 * s);
	w.globalCompositeOperation = 'source-in';
	w.fillStyle = '#ffffff';
	w.fillRect(0, 0, c.width, c.height);
	for (let k = 0; k < 12; k++) {
		const a = (k / 12) * Math.PI * 2;
		ctx.drawImage(white, Math.cos(a) * 1.6 * s, Math.sin(a) * 1.6 * s);
	}
	ctx.drawImage(img, pad * s, pad * s, 40 * s, 50 * s);
	return c;
}
export const FIGURE = { w: 46, h: 56, pad: 3 };

/** The ring under a pawn, in its seat color, with a soft shadow (48 × 48 board px). */
export function paintBase(color: string) {
	const s = 4;
	const c = canvas(48 * s, 48 * s);
	const ctx = c.getContext('2d')!;
	ctx.scale(s, s);
	const g = ctx.createRadialGradient(24, 25, 12, 24, 25, 24);
	g.addColorStop(0, 'rgba(0,0,0,0.45)');
	g.addColorStop(1, 'rgba(0,0,0,0)');
	ctx.fillStyle = g;
	ctx.fillRect(0, 0, 48, 48);
	ctx.fillStyle = 'rgba(0,0,0,0.35)';
	ctx.beginPath();
	ctx.arc(24, 24, 18, 0, Math.PI * 2);
	ctx.fill();
	ctx.strokeStyle = color;
	ctx.lineWidth = 4;
	ctx.beginPath();
	ctx.arc(24, 24, 18, 0, Math.PI * 2);
	ctx.stroke();
	ctx.strokeStyle = 'rgba(255,255,255,0.35)';
	ctx.lineWidth = 1;
	ctx.beginPath();
	ctx.arc(24, 24, 19.5, Math.PI * 1.1, Math.PI * 1.75);
	ctx.stroke();
	return c;
}

/** A soft round shadow, for anything that stands on the board. */
export function paintBlob() {
	const n = 64;
	const c = canvas(n, n);
	const ctx = c.getContext('2d')!;
	const g = ctx.createRadialGradient(n / 2, n / 2, 0, n / 2, n / 2, n / 2);
	g.addColorStop(0, 'rgba(0,0,0,0.55)');
	g.addColorStop(0.55, 'rgba(0,0,0,0.3)');
	g.addColorStop(1, 'rgba(0,0,0,0)');
	ctx.fillStyle = g;
	ctx.fillRect(0, 0, n, n);
	return c;
}

/** Wood for the slab: dark planks with grain. */
export function paintWood(w: number, h: number, base: string, along: 'x' | 'y') {
	const c = canvas(w, h);
	const ctx = c.getContext('2d')!;
	ctx.fillStyle = base;
	ctx.fillRect(0, 0, w, h);
	let seed = 11;
	const rnd = () => (seed = (seed * 16807) % 2147483647) / 2147483647;
	const L = along === 'x' ? w : h;
	const A = along === 'x' ? h : w;
	for (let k = 0; k < A; k += 1 + rnd() * 3) {
		ctx.fillStyle = `rgba(${rnd() < 0.5 ? '0,0,0' : '255,230,200'},${0.03 + rnd() * 0.06})`;
		const t = 0.6 + rnd() * 1.4;
		if (along === 'x') ctx.fillRect(0, k, L, t);
		else ctx.fillRect(k, 0, t, L);
	}
	// Plank joints.
	ctx.fillStyle = 'rgba(0,0,0,0.18)';
	for (let k = 0; k < A; k += A / 6) {
		if (along === 'x') ctx.fillRect(0, k, L, 1.5);
		else ctx.fillRect(k, 0, 1.5, L);
	}
	return c;
}
