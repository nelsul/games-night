// The hub's tabs (TabBar) and how moving between them walks history.
//
// On a phone, and in the app, tabs work like an app's: Início is where back ends up. Going
// from Início to a tab is a step forward; going from tab to tab takes the tab's place, so back
// from any tab goes to Início, and back from Início leaves (Android's back button, or the
// browser's). On a computer, with the bar at the top, they are links like any other.
import { goto } from '$app/navigation';
import { page } from '$app/state';
import { isApp } from './native';

/** The pages the tab bar is for; on phones it only shows on these. */
export const tabPaths = ['/', '/salas', '/cotinha', '/amigos', '/perfil'];

/** The tab a page belongs to, for the top bar's highlight: pages reached from a tab sit under it. */
export function tabOf(path: string): string | null {
	if (tabPaths.includes(path)) return path;
	if (path.startsWith('/jogos/')) return '/';
	if (path === '/codigo' || path.startsWith('/amigo-oculto') || path.startsWith('/retrospectivas')) return '/salas';
	if (path === '/conquistas' || path === '/feedback' || path.startsWith('/admin/')) return '/perfil';
	return null;
}

function appLike(): boolean {
	return isApp() || !matchMedia('(min-width: 900px)').matches;
}

/**
 * A click on a link to a tab (the tab bar, or the avatar on Início): goes there as described
 * above. Clicks that open a new tab or window are left alone.
 */
export function openTab(e: MouseEvent, to: string): void {
	if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
	const from = page.url.pathname;
	// From a page that isn't a tab (the bar is there in the app's landscape layout): a plain link.
	if (to === from || !appLike() || (from !== '/' && !tabPaths.includes(from))) return;
	e.preventDefault();
	if (from === '/') {
		void goto(to, { state: { fromHome: true } });
	} else if (to === '/' && page.state.fromHome) {
		// Início is the entry just before: back to it, rather than a second Início on top.
		history.back();
	} else {
		void goto(to, { replaceState: true, state: { fromHome: page.state.fromHome } });
	}
}
