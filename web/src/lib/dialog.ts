// A Svelte action for sheets and full-screen viewers. While one is open:
// - focus moves into it (to the element itself, never straight onto a button that deletes
//   something; an element marked data-autofocus inside gets it instead, such as a text field),
//   Tab and Shift+Tab go round inside it, and Escape calls the given close function wherever
//   focus is;
// - the page behind doesn't scroll;
// - when it closes, focus goes back to whatever opened it, even if that was disabled meanwhile
//   (a "Criar sala" button busy behind the sheet), once it is enabled again;
// - a double tap does one thing: the second tap on the button that opened it, or closed it,
//   isn't a tap on whatever is under the finger by then.
// Dialogs opened on top of another one take over until they close. Pass { modal: false } for a
// panel beside the page (the room chat on desktop): Escape inside it closes it, and the page
// stays usable around it.
//
//   <div class="sheet-card" role="dialog" aria-modal="true" use:dialog={close}>
//   <div class="panel" role="dialog" use:dialog={{ close, modal: false }}>

export type DialogOptions = { close?: () => void; modal?: boolean };

const focusable =
	'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"]), [contenteditable="true"]';

// The modal dialogs open now, the newest last: only that one answers keys.
const open: HTMLElement[] = [];

// What had focus last, and what was pressed last: a button that opens a dialog is often
// disabled right away (focus then drops to the page), and Safari doesn't focus a clicked button.
let lastFocused: HTMLElement | null = null;
if (typeof document !== 'undefined') {
	document.addEventListener('focusin', (e) => {
		if (e.target instanceof HTMLElement) lastFocused = e.target;
	});
	document.addEventListener(
		'pointerdown',
		(e) => {
			const el = e.target instanceof Element ? e.target.closest(focusable) : null;
			if (el instanceof HTMLElement) lastFocused = el;
		},
		true
	);
}

// Double taps. A sheet slides in with its own buttons under the finger, and goes away over the
// page's ("Pronto" sits right on "Começar partida"). For a moment after one opens, or starts to
// leave, a tap in the same place as the one before is still that double tap: it's dropped. A tap
// anywhere else counts, and so do the keyboard and clicks made by code (their detail is 0).
const OPENED = 500;
const CLOSED = 400;
const SAME_PLACE = 48; // px between the two taps of a double tap, at most
let deafUntil = 0;
let lastTap: { x: number; y: number } | null = null;
let first: { x: number; y: number } | null = null; // the last tap before the sheet came or went

/**
 * What is under the finger is about to change: for ms, a tap in the same place as the last one
 * does nothing. Sheets say it by themselves; a screen that swaps whole can say it too.
 */
export function changed(ms: number) {
	first = lastTap;
	deafUntil = Math.max(deafUntil, performance.now() + ms);
}

if (typeof window !== 'undefined') {
	window.addEventListener(
		'click',
		(e) => {
			if (!e.detail) return;
			// Where the finger is on the screen: the keyboard moves the page under it.
			const at = { x: e.clientX, y: e.clientY - (window.visualViewport?.offsetTop ?? 0) };
			if (first && performance.now() < deafUntil && Math.hypot(at.x - first.x, at.y - first.y) < SAME_PLACE) {
				e.preventDefault();
				e.stopImmediatePropagation();
				// Still tapping: one more right after this one is dropped as well.
				deafUntil = Math.max(deafUntil, performance.now() + 350);
				return;
			}
			lastTap = at;
		},
		true
	);
}

function opener(): HTMLElement | null {
	const active = document.activeElement;
	if (active instanceof HTMLElement && active !== document.body) return active;
	return lastFocused?.isConnected ? lastFocused : null;
}

function tabbable(node: HTMLElement): HTMLElement[] {
	return [...node.querySelectorAll<HTMLElement>(focusable)].filter((el) => el.getClientRects().length > 0);
}

// The page behind modal dialogs stays put: one lock for however many are open.
let locks = 0;
let saved: { overflow: string; paddingRight: string } | null = null;

function lockScroll() {
	if (locks++ > 0) return;
	const root = document.documentElement;
	saved = { overflow: root.style.overflow, paddingRight: root.style.paddingRight };
	// Hiding a classic scrollbar would shift the page sideways: keep its room.
	const bar = window.innerWidth - root.clientWidth;
	if (bar > 0) root.style.paddingRight = `${bar}px`;
	root.style.overflow = 'hidden';
}

function unlockScroll() {
	if (--locks > 0 || !saved) return;
	const root = document.documentElement;
	root.style.overflow = saved.overflow;
	root.style.paddingRight = saved.paddingRight;
	saved = null;
}

// Back to the opener once the dialog is gone. Something else that took focus meanwhile (another
// dialog, a field) keeps it. An opener disabled while the dialog was open (busy) gets focus as
// soon as it is enabled again, for a moment.
function restore(el: HTMLElement | null, node: HTMLElement) {
	if (!el) return;
	let tries = 0;
	const go = () => {
		if (!el.isConnected) return;
		const now = document.activeElement;
		if (now && now !== document.body && now !== el && !node.contains(now)) return;
		if ((el as HTMLButtonElement).disabled) {
			if (++tries < 20) setTimeout(go, 50);
			return;
		}
		el.focus({ preventScroll: true });
	};
	go();
}

export function dialog(node: HTMLElement, param?: (() => void) | DialogOptions) {
	const read = (p?: (() => void) | DialogOptions) => (typeof p === 'function' ? { close: p, modal: true } : { close: p?.close, modal: p?.modal ?? true });
	let { close, modal } = read(param);
	const before = opener();

	if (!node.hasAttribute('tabindex')) node.setAttribute('tabindex', '-1');
	const first = node.querySelector<HTMLElement>('[data-autofocus]');
	(first ?? node).focus({ preventScroll: true });

	const top = () => open[open.length - 1] === node;

	function trap(e: KeyboardEvent) {
		const items = tabbable(node);
		if (!items.length) {
			e.preventDefault();
			node.focus({ preventScroll: true });
			return;
		}
		const at = document.activeElement;
		const i = at instanceof HTMLElement ? items.indexOf(at) : -1;
		const inside = at instanceof Node && node.contains(at);
		if (e.shiftKey && (i === 0 || !inside || at === node)) {
			e.preventDefault();
			items[items.length - 1].focus();
		} else if (!e.shiftKey && (i === items.length - 1 || !inside)) {
			e.preventDefault();
			items[0].focus();
		}
	}

	// Keys from inside the dialog.
	const onKey = (e: KeyboardEvent) => {
		if (e.key === 'Escape' && close && (!modal || top())) {
			e.stopPropagation();
			close();
		} else if (e.key === 'Tab' && modal && top()) {
			trap(e);
		}
	};
	// Keys from anywhere else (focus on the page behind, or nowhere): the top modal dialog still
	// answers them first.
	const onWindowKey = (e: KeyboardEvent) => {
		if (!modal || !top() || (e.target instanceof Node && node.contains(e.target))) return;
		if (e.key === 'Escape' && close) {
			e.stopPropagation();
			close();
		} else if (e.key === 'Tab') {
			trap(e);
		}
	};

	function enter() {
		open.push(node);
		lockScroll();
	}
	function leave() {
		const i = open.indexOf(node);
		if (i >= 0) open.splice(i, 1);
		unlockScroll();
	}

	// A sheet on its way out already lets taps through, well before it is destroyed. The event
	// doesn't bubble, and the transition may be on what is around the dialog: it's caught going down.
	let leaving = false;
	const onLeave = (e: Event) => {
		if (leaving || !(e.target instanceof Node && e.target.contains(node))) return;
		leaving = true;
		changed(CLOSED);
	};

	node.addEventListener('keydown', onKey);
	window.addEventListener('keydown', onWindowKey, true);
	document.addEventListener('outrostart', onLeave, true);
	changed(OPENED);
	if (modal) enter();

	return {
		update(next?: (() => void) | DialogOptions) {
			const was = modal;
			({ close, modal } = read(next));
			if (modal && !was) enter();
			else if (!modal && was) leave();
		},
		destroy() {
			node.removeEventListener('keydown', onKey);
			window.removeEventListener('keydown', onWindowKey, true);
			document.removeEventListener('outrostart', onLeave, true);
			if (!leaving) changed(CLOSED);
			if (modal) leave();
			restore(before, node);
		}
	};
}
