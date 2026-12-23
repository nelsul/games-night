// Words on the windows, sized to fit. A window is only ~56px wide on a phone, and a phone's
// own text size setting (Android's font scale makes every px bigger) can push a word past
// it, so each word is measured in its own window and shrunk until it fits. A long word that
// would come out too small on one line goes on two instead, broken at a syllable.

import { tick } from 'svelte';

/** A word cut in two: the first line takes the head and a dash, the second the tail. */
export interface Split {
	head: string;
	tail: string;
	/** The dash is part of the word (guarda-chuva), so it shows on one line too. */
	hard: boolean;
}

const vowel = /[aeiouáàâãéêíóôõúü]/;
// Consonant pairs that start a syllable together: the digraphs ch, lh and nh, and a
// consonant before l or r (bra-ço, bi-ci-cle-ta).
const together = /^(ch|lh|nh|[bcdfgkptv][lr])$/;

// Where a word may break, as indexes of the letter that starts the next line. Portuguese
// splits before a lone consonant (ca-sa), between two that don't go together (car-ro,
// por-ta), and before a pair that does (li-vro). Vowels next to each other are never split:
// telling a hiatus from a diphthong needs more than spelling, and no break is safer than a
// wrong one.
function breaks(word: string): number[] {
	const s = word.toLowerCase();
	const at: number[] = [];
	for (let i = 0; i < s.length; i++) {
		if (!vowel.test(s[i])) continue;
		let next = i + 1;
		while (next < s.length && !vowel.test(s[next])) next++;
		if (next >= s.length) break;
		const run = s.slice(i + 1, next);
		if (run.length === 1) at.push(i + 1);
		else if (run.length > 1) at.push(together.test(run.slice(-2)) ? next - 2 : next - 1);
		i = next - 1;
	}
	// At least two letters on each line.
	return at.filter((k) => k >= 2 && k <= s.length - 2);
}

/** The best place to break a word in two lines (the most even), or null if it can't. */
export function split(word: string): Split | null {
	const dash = word.indexOf('-');
	if (dash > 0) return { head: word.slice(0, dash), tail: word.slice(dash + 1), hard: true };
	let best = -1;
	let longest = Infinity;
	for (const k of breaks(word)) {
		// The first line also carries the dash.
		const l = Math.max(k + 1, word.length - k);
		if (l < longest) {
			longest = l;
			best = k;
		}
	}
	return best < 0 ? null : { head: word.slice(0, best), tail: word.slice(best), hard: false };
}

// Below this a word is hard to read at a glance, or looks too small next to its
// neighbors (a share of the biggest size): two lines at a bigger size read better.
const FLOOR = 14;
const SHARE = 0.75;

/**
 * Sizes a word (.word in a window) to its window. The CSS gives the biggest size, as
 * calc(var(--fit) * …); this sets --fit to the most that fits, measured, and sets the class
 * "two" when the word reads better on two lines (its markup has the .tail to break before).
 * It measures again whenever the window changes size, the fonts finish loading, or the
 * parameter changes (pass anything that changes the word's look, like the word and whether
 * its window is open).
 */
export function fit(node: HTMLElement, _key: unknown) {
	const tile = node.parentElement as HTMLElement;

	const text = document.createRange();
	// How wide the letters themselves are, in the tile's own px (a tile being animated is
	// scaled). Not scrollWidth: it leaves out the padding on the right, so a word over its
	// label's edge would look like it fits.
	function width(): number {
		text.selectNodeContents(node);
		return text.getBoundingClientRect().width / (tile.getBoundingClientRect().width / tile.offsetWidth || 1);
	}

	// Shrinks the word from its biggest size until nothing overflows; gives the factor.
	function shrink(): number {
		let f = 1;
		node.style.setProperty('--fit', '1');
		const pad = getComputedStyle(tile);
		// An open window shows who lives there above the word (the element before it): the
		// word keeps under it.
		const art = node.previousElementSibling as HTMLElement | null;
		const above = Math.max(parseFloat(pad.paddingTop), art ? art.offsetTop + art.offsetHeight : 0);
		const room = tile.clientHeight - above - parseFloat(pad.paddingBottom);
		const own = getComputedStyle(node);
		const line =
			tile.clientWidth -
			parseFloat(pad.paddingLeft) -
			parseFloat(pad.paddingRight) -
			parseFloat(own.paddingLeft) -
			parseFloat(own.paddingRight);
		for (let i = 0; i < 8; i++) {
			const wide = width() / Math.max(1, line);
			const tall = node.offsetHeight / Math.max(1, room);
			const over = Math.max(wide, tall);
			if (over <= 1.001) break;
			f = Math.max(0.3, (f / over) * 0.98);
			node.style.setProperty('--fit', f.toFixed(3));
		}
		return f;
	}

	function measure() {
		if (!node.isConnected || !tile.clientWidth) return;
		node.classList.remove('two');
		const one = shrink();
		if (!node.querySelector('.tail')) return;
		const size = parseFloat(getComputedStyle(node).fontSize);
		if (size >= Math.max(FLOOR, (size / one) * SHARE)) return;
		node.classList.add('two');
		const two = shrink();
		if (two <= one) {
			node.classList.remove('two');
			node.style.setProperty('--fit', one.toFixed(3));
		}
	}

	const watch = new ResizeObserver(measure);
	watch.observe(tile);
	document.fonts?.ready.then(measure);
	return {
		// Once the change is all in: an opened window's word gets its label (and its padding)
		// in the same update.
		update: () => void tick().then(measure),
		destroy: () => watch.disconnect()
	};
}

/**
 * Sizes one line of text to the room it has: like fit, sets --fit to the most that shows the
 * whole of it. The CSS gives the biggest size and keeps the element from growing past its room.
 */
export function fitLine(node: HTMLElement, _key: unknown) {
	function measure() {
		if (!node.clientWidth) return;
		let f = 1;
		node.style.setProperty('--fit', '1');
		for (let i = 0; i < 4 && node.scrollWidth > node.clientWidth; i++) {
			f *= (node.clientWidth / node.scrollWidth) * 0.98;
			node.style.setProperty('--fit', f.toFixed(3));
		}
	}
	const watch = new ResizeObserver(measure);
	watch.observe(node.parentElement as HTMLElement);
	document.fonts?.ready.then(measure);
	return {
		update: measure,
		destroy: () => watch.disconnect()
	};
}
