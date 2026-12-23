import { reducedMotion } from '$lib/feel.svelte';

/** How long the dock and the board take to settle after the dock changes size, in ms. */
export const GLIDE = 220;

/** An element anchored at the bottom that grows and shrinks: its top edge slides to the new
 * place instead of jumping there. With 'parent', one that sits at the bottom of a parent
 * that does. Only a transform moves, so the board isn't laid out again on every frame. */
export function glide(node: HTMLElement, by: 'self' | 'parent' = 'self') {
	const box = by === 'parent' ? (node.parentElement ?? node) : node;
	let last = 0;
	let anim: Animation | undefined;
	const ro = new ResizeObserver(() => {
		const h = box.offsetHeight;
		const grew = by === 'parent' ? last - h : h - last;
		const first = last === 0;
		last = h;
		if (first || reducedMotion || Math.abs(grew) < 4) return;
		// Changed again on the way: it goes on from where it is.
		const at = anim?.playState === 'running' ? new DOMMatrix(getComputedStyle(node).transform).m42 : 0;
		anim?.cancel();
		anim = node.animate([{ transform: `translateY(${grew + at}px)` }, { transform: 'none' }], { duration: GLIDE, easing: 'ease-out' });
	});
	ro.observe(box);
	return {
		destroy() {
			ro.disconnect();
			anim?.cancel();
		}
	};
}
