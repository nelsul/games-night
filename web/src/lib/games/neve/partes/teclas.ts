// Arrow keys inside a group of choices (role="radiogroup" or "tablist"): they move to the next
// one and choose it, as people who use a keyboard expect.
export function arrows(node: HTMLElement) {
	const onkey = (e: KeyboardEvent) => {
		const by = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
		if (!by) return;
		const all = [...node.querySelectorAll<HTMLButtonElement>('button:not(:disabled)')];
		const i = all.indexOf(document.activeElement as HTMLButtonElement);
		if (i < 0) return;
		e.preventDefault();
		const to = all[(i + by + all.length) % all.length];
		to.focus();
		to.click();
	};
	node.addEventListener('keydown', onkey);
	return { destroy: () => node.removeEventListener('keydown', onkey) };
}
