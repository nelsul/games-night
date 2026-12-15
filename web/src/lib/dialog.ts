// A Svelte action for sheets and full-screen viewers. While one is open:
// - focus moves into it (to the element itself, never straight onto a button that deletes
//   something; an element marked data-autofocus inside gets it instead, such as a text field),
//   Tab and Shift+Tab go round inside it, and Escape calls the given close function wherever
//   focus is;
// - the page behind doesn't scroll;
// - when it closes, focus goes back to whatever opened it, even if that was disabled meanwhile
//   (a "Criar sala" button busy behind the sheet), once it is enabled again.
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

	node.addEventListener('keydown', onKey);
	window.addEventListener('keydown', onWindowKey, true);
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
			if (modal) leave();
			restore(before, node);
		}
	};
}
