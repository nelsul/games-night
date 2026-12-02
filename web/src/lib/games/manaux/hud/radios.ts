// Arrow keys move between the chips of a role="radiogroup", which is a single Tab stop,
// as the radio pattern expects.
export function radios(node: HTMLElement) {
	const items = () => [...node.querySelectorAll<HTMLButtonElement>('[role="radio"]')].filter((b) => !b.disabled);
	const sync = () => {
		const all = items();
		const on = all.find((b) => b.getAttribute('aria-checked') === 'true') ?? all[0];
		for (const b of all) b.tabIndex = b === on ? 0 : -1;
	};
	const keydown = (e: KeyboardEvent) => {
		const all = items();
		const k = all.indexOf(document.activeElement as HTMLButtonElement);
		const d = e.key === 'ArrowRight' || e.key === 'ArrowDown' ? 1 : e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? -1 : 0;
		if (k < 0 || !d) return;
		e.preventDefault();
		const next = all[(k + d + all.length) % all.length];
		next.focus();
		next.click();
	};
	const watch = new MutationObserver(sync);
	watch.observe(node, { subtree: true, childList: true, attributes: true, attributeFilter: ['aria-checked', 'disabled'] });
	sync();
	node.addEventListener('keydown', keydown);
	return {
		destroy() {
			watch.disconnect();
			node.removeEventListener('keydown', keydown);
		}
	};
}
