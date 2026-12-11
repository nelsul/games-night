// A Svelte action for sheets and full-screen viewers: focus moves into the dialog when it
// opens (to the element itself, never straight onto a button that deletes something) and goes
// back to where it was when it closes. Escape calls the given close function.
export function dialog(node: HTMLElement, onclose?: () => void) {
	let close = onclose;
	const before = document.activeElement instanceof HTMLElement ? document.activeElement : null;
	if (!node.hasAttribute('tabindex')) node.setAttribute('tabindex', '-1');
	node.focus({ preventScroll: true });

	const onKey = (e: KeyboardEvent) => {
		if (e.key === 'Escape' && close) {
			e.stopPropagation();
			close();
		}
	};
	node.addEventListener('keydown', onKey);

	return {
		update(next?: () => void) {
			close = next;
		},
		destroy() {
			node.removeEventListener('keydown', onKey);
			if (before?.isConnected) before.focus({ preventScroll: true });
		}
	};
}
