// Little visual effects for CardVerse: bursts of sparks, a streak from an attacker to
// its target, a ring where a creature lands, and confetti. They are plain elements that
// animate themselves and remove themselves, so the table never has to know about them.
// Nothing here runs when the person asked for less motion.
import { reducedMotion } from '$lib/feel.svelte';

type Point = { x: number; y: number };

function layer(): HTMLElement {
	let el = document.getElementById('mv-fx');
	if (!el) {
		el = document.createElement('div');
		el.id = 'mv-fx';
		el.style.cssText = 'position:fixed;inset:0;pointer-events:none;z-index:400;overflow:hidden';
		document.body.appendChild(el);
	}
	return el;
}

/** The middle of an element on the screen. */
export function centerOf(el: Element | null): Point | null {
	if (!el) return null;
	const r = el.getBoundingClientRect();
	return { x: r.left + r.width / 2, y: r.top + r.height / 2 };
}

function spawn(css: string, keyframes: Keyframe[], options: KeyframeAnimationOptions): HTMLElement {
	const el = document.createElement('i');
	el.style.cssText = 'position:absolute;display:block;pointer-events:none;' + css;
	layer().appendChild(el);
	el.animate(keyframes, { fill: 'forwards', ...options }).onfinish = () => el.remove();
	return el;
}

/** Sparks flying out from a point. */
export function burst(at: Point | null, color = '#ffd24a', count = 12, distance = 54) {
	if (!at || reducedMotion) return;
	for (let i = 0; i < count; i++) {
		const angle = (Math.PI * 2 * i) / count + Math.random() * 0.5;
		const d = distance * (0.6 + Math.random() * 0.7);
		const s = 5 + Math.random() * 6;
		spawn(
			`left:${at.x - s / 2}px;top:${at.y - s / 2}px;width:${s}px;height:${s}px;background:${color};box-shadow:0 0 8px ${color};border-radius:${i % 2 ? '50%' : '2px'}`,
			[
				{ transform: 'translate(0,0) scale(1)', opacity: 1 },
				{ transform: `translate(${Math.cos(angle) * d}px,${Math.sin(angle) * d}px) scale(0.2)`, opacity: 0 }
			],
			{ duration: 420 + Math.random() * 220, easing: 'cubic-bezier(.2,.8,.3,1)' }
		);
	}
}

/** A ring that spreads out, for a creature landing or a spell going off. */
export function ring(at: Point | null, color = '#ffffff', size = 110) {
	if (!at || reducedMotion) return;
	spawn(
		`left:${at.x - size / 2}px;top:${at.y - size / 2}px;width:${size}px;height:${size}px;border-radius:50%;border:3px solid ${color};box-shadow:0 0 14px ${color}`,
		[
			{ transform: 'scale(0.2)', opacity: 0.9 },
			{ transform: 'scale(1.2)', opacity: 0 }
		],
		{ duration: 450, easing: 'ease-out' }
	);
}

/** A bright streak from one point to another, like a shot or a swipe. */
export function streak(from: Point | null, to: Point | null, color = '#ffd24a') {
	if (!from || !to || reducedMotion) return;
	const dx = to.x - from.x;
	const dy = to.y - from.y;
	const len = Math.hypot(dx, dy);
	const angle = (Math.atan2(dy, dx) * 180) / Math.PI;
	spawn(
		`left:${from.x}px;top:${from.y - 3}px;width:${len}px;height:6px;transform-origin:0 50%;transform:rotate(${angle}deg);border-radius:3px;background:linear-gradient(90deg,transparent,${color});box-shadow:0 0 12px ${color}`,
		[
			{ clipPath: 'inset(0 100% 0 0)', opacity: 1 },
			{ clipPath: 'inset(0 0 0 0)', opacity: 1, offset: 0.55 },
			{ clipPath: 'inset(0 0 0 100%)', opacity: 0 }
		],
		{ duration: 300, easing: 'ease-in' }
	);
}

/** Paper falling over the whole screen, for a win. */
export function confetti(count = 60) {
	if (reducedMotion) return;
	const colors = ['#ffd24a', '#3fe6ff', '#ff6b9a', '#7be8a0', '#c77dff'];
	const w = window.innerWidth;
	for (let i = 0; i < count; i++) {
		const x = Math.random() * w;
		const drift = (Math.random() - 0.5) * 160;
		spawn(
			`left:${x}px;top:-16px;width:${6 + Math.random() * 6}px;height:${10 + Math.random() * 8}px;background:${colors[i % colors.length]};border-radius:2px`,
			[
				{ transform: 'translate(0,0) rotate(0deg)', opacity: 1 },
				{ transform: `translate(${drift}px,${window.innerHeight + 40}px) rotate(${360 + Math.random() * 540}deg)`, opacity: 1 }
			],
			{ duration: 1800 + Math.random() * 1400, delay: Math.random() * 500, easing: 'cubic-bezier(.3,.1,.5,1)' }
		);
	}
}
