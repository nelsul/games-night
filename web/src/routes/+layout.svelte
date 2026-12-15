<script lang="ts">
	import '../app.css';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { loadMe, session } from '$lib/session.svelte';
	import { refreshInbox, startInbox, stopInbox } from '$lib/inbox.svelte';
	import TabBar from '$lib/components/TabBar.svelte';
	import ForcedDarkNotice from '$lib/components/ForcedDarkNotice.svelte';
	import RoomSwitchSheet from '$lib/components/RoomSwitchSheet.svelte';
	import RoomNote from '$lib/components/RoomNote.svelte';
	import { onMount, untrack } from 'svelte';
	import { tapFeedback } from '$lib/feel.svelte';
	import { arrive, nextPath, rememberBounce } from '$lib/invite-links';
	import { isApp } from '$lib/native';
	import { refreshMaintenance } from '$lib/maintenance.svelte';
	import { tabPaths } from '$lib/tabs';
	import { rememberFirstEntry } from '$lib/back';

	let { children } = $props();

	// The app's own wiring (deep links, push, widgets, the back button), loaded only in the app.
	const shell = isApp() ? import('$lib/app-shell').catch(() => null) : null;
	// In the app the site's chrome behaves like an app's (app.css: html.in-app).
	if (shell) document.documentElement.classList.add('in-app');
	onMount(() => {
		rememberFirstEntry();
		shell?.then((m) => m?.startApp());
	});

	// Signed in and past the login and welcome screens: the app sets up widgets and push.
	$effect(() => {
		const id = session.me?.onboarded ? session.me.id : null;
		const path = page.url.pathname;
		if (shell && id && path !== '/entrar' && path !== '/bem-vindo') shell.then((m) => m?.appSignedIn(id));
	});

	const publicPaths = ['/entrar'];
	// Invite links show who invited you to what before you have an account.
	const isPublic = (path: string) => publicPaths.includes(path) || path.startsWith('/convite/');
	// The tab bar: on phones only on the tabs themselves; on desktop, as the top bar, on every
	// signed-in page but rooms (a match takes the whole screen) and the sign-in steps.
	const shown = $derived(page.url.pathname);
	const tabs = $derived(tabPaths.includes(shown));
	const topBar = $derived(!tabs && !shown.startsWith('/sala/') && shown !== '/entrar' && shown !== '/bem-vindo');

	let ready = $state(false);

	// Which games are in maintenance: on opening, and each time the site comes back to the screen.
	onMount(() => {
		refreshMaintenance();
		const onShow = () => {
			if (document.visibilityState === 'visible') refreshMaintenance();
		};
		document.addEventListener('visibilitychange', onShow);
		return () => document.removeEventListener('visibilitychange', onShow);
	});

	// Every tap on a button or button-like link gets a light haptic tick and a soft click.
	onMount(() => {
		const onTap = (e: MouseEvent) => {
			const el = (e.target as Element | null)?.closest('button, a.btn, [role="switch"], [role="radio"], [role="tab"]');
			if (el && !(el as HTMLButtonElement).disabled) tapFeedback();
		};
		document.addEventListener('click', onTap, true);
		return () => document.removeEventListener('click', onTap, true);
	});

	// Friend requests and invites follow the person around the site while signed in.
	$effect(() => {
		if (session.me?.onboarded) {
			startInbox();
			refreshInbox();
		} else {
			stopInbox();
		}
	});

	// Runs on each navigation only, never when the session changes: the login and welcome
	// pages move on by themselves right after signing in, and a second redirect from here
	// would race theirs (and win, dropping the room the person was invited to).
	$effect(() => {
		const url = page.url;
		const path = url.pathname;
		untrack(() => guard(url, path));
	});

	function guard(url: URL, path: string) {
		(async () => {
			try {
				if (!session.loaded) await loadMe();
				const me = session.me;
				// Where to go after signing in: the page asked for, or the one already carried along.
				const carried = url.searchParams.get('next');
				const target = path === '/entrar' || path === '/bem-vindo' ? carried : path === '/' ? null : path + url.search;
				const next = target ? `?next=${encodeURIComponent(target)}` : '';
				if (!me && !isPublic(path)) {
					// Kept on the phone too, for the sign-in: it may take closing the browser to read the code.
					if (target) rememberBounce(target);
					await goto('/entrar' + next, { replaceState: true });
				} else if (me && !me.onboarded && path !== '/bem-vindo') {
					await goto('/bem-vindo' + next, { replaceState: true });
				} else if (me && me.onboarded && (path === '/entrar' || path === '/bem-vindo')) {
					const to = nextPath(carried) ?? '/';
					arrive(to);
					await goto(to, { replaceState: true });
				}
			} catch {
				// A next page goto refuses (another site): home instead of a blank screen.
				await goto('/', { replaceState: true }).catch(() => {});
			} finally {
				ready = true;
				// The app keeps its launch screen up until the first page is drawn.
				shell?.then((m) => m?.siteShown());
			}
		})();
	}
</script>

<div class="statusbar" aria-hidden="true"></div>
<ForcedDarkNotice />
{#if ready}
	<!-- Before the page: on desktop the bar sits at the top, in the flow. -->
	{#if session.me?.onboarded && (tabs || topBar)}
		<TabBar desktop={!tabs} />
	{/if}
	{@render children()}
	<RoomSwitchSheet />
	<RoomNote />
{/if}
