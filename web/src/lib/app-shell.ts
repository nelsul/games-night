// The site's side of the Games Night app, wired once from the root layout and loaded only inside
// the app: links that open the app (universal/app links, widgets) and notification taps open
// their page, links to other sites open over the app, Android's back button and iOS's edge swipe
// walk back, going to the background closes the sockets and coming back reconnects and
// refreshes, the launch screen stays until the first page is drawn, and signing in sets up push
// (asking for notifications in a lobby, $lib/notify-ask). See $lib/native for the plugins themselves.
import type { EdgeGestureListenerEvent } from '@capacitor/app';
import { mount } from 'svelte';
import { goto } from '$app/navigation';
import { background } from './api';
import { canGoBack } from './back';
import NotifyPrompt from './components/NotifyPrompt.svelte';
import { refreshInbox } from './inbox.svelte';
import { safePath } from './invite-links';
import { endLiveMatches, matchToken, onRoomScreen, resumeLiveMatch } from './live-match';
import {
	appInfo,
	appPlatform,
	appPlugin,
	clearWidget,
	gamesNight,
	hideSplash,
	isApp,
	openExternal,
	ownSheetOpen,
	preloadHaptics,
	pushPlugin,
	refreshWidget,
	widgetSignedIn
} from './native';
import { calmMoment, registerPush } from './notify-ask.svelte';
import { session } from './session.svelte';
import { openSheets } from './sheets';
import { pauseSockets, reconnectSockets } from './socket';

const APP_ID = 'com.nelsul.gamesnight';
const SITE = 'gamesnight.nelsul.com';
// This phone's push token, to drop it from the server on sign-out (even after a reload).
const TOKEN = 'gn-push-token';
// iOS: the token that starts a match's Live Activity by push, sent along with the push token.
const LIVE_START = 'gn-live-start';

function getItem(key: string): string | null {
	try {
		return localStorage.getItem(key);
	} catch {
		return null;
	}
}

function setItem(key: string, value: string | null): void {
	try {
		if (value === null) localStorage.removeItem(key);
		else localStorage.setItem(key, value);
	} catch {
		/* not kept */
	}
}

/**
 * The page a link that opened the app points to: https://gamesnight.nelsul.com/sala/WJT2 or
 * gamesnight://sala/WJT2 (widgets) → /sala/WJT2. Null for anything that isn't ours.
 */
export function linkPath(url: string): string | null {
	// The custom scheme by hand: older Android WebViews parse "scheme://host/path" URLs differently.
	const custom = /^gamesnight:(?:\/\/)?(.*)$/i.exec(url);
	if (custom) return safePath('/' + custom[1].replace(/^\/+/, ''));
	try {
		const u = new URL(url);
		const ours = (u.protocol === 'https:' && u.hostname === SITE) || u.origin === location.origin;
		return ours ? safePath(u.pathname + u.search + u.hash) : null;
	} catch {
		return null;
	}
}

/** Waits until the layout knows who is signed in, so its own redirect can't race ours. */
async function sessionLoaded(): Promise<void> {
	for (let i = 0; i < 100 && !session.loaded; i++) await new Promise((r) => setTimeout(r, 50));
}

async function open(path: string | null): Promise<void> {
	if (!path) return;
	await sessionLoaded();
	await goto(path).catch(() => {});
}

// ---- Back: Android's back button, iOS's edge swipe ----

/**
 * The top open sheet closes the way Escape closes it. The Escape goes to the focused element when
 * it is in that sheet, else to the sheet itself, so a game's overlay that never took focus still
 * hears it. Sheets leave the page only after their fade (about 150 ms): this waits up to 400 ms for
 * the count to drop, so the back is over only once the sheet is gone.
 */
async function closeSheet(): Promise<void> {
	const open = openSheets();
	const top = open.at(-1);
	if (!top) return;
	const focused = document.activeElement;
	const el = focused instanceof HTMLElement && top.contains(focused) ? focused : top;
	el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
	for (let waited = 0; waited < 400; waited += 25) {
		await new Promise((r) => setTimeout(r, 25));
		if (openSheets().length < open.length) return;
	}
}

/**
 * A back. With a sheet open it only ever closes the sheet: one that ignores Escape (some games'
 * overlays) stays, and the page under it never goes, so a back can't drop someone out of a match
 * with a sheet up. Else the site's history goes back, except from the home page, where Android
 * goes to the background. (With a listener, Android's back no longer walks the WebView's history.)
 */
async function back(canGoBack: boolean): Promise<void> {
	if (openSheets().length) return closeSheet();
	if (canGoBack && location.pathname !== '/') history.back();
	else if (appPlatform() === 'android') (await appPlugin())?.p.minimizeApp().catch(() => {});
}

// iOS: how much of the screen's width a swipe from the left edge must cover to count.
const SWIPE = 0.2;

/** iOS: a swipe from the left edge is a back, as Android's back button (Safari's own gesture). */
function edgeSwipe(e: EdgeGestureListenerEvent): void {
	if (e.phase !== 'commit' || e.swipeEdge !== 'left' || (e.progress ?? 0) < SWIPE) return;
	// The browser sheet (Cotinha, a link) is over the site: the swipe is its own.
	if (ownSheetOpen()) return;
	void back(canGoBack());
}

let swipeOn = false;

/**
 * iOS: the edge swipe is on everywhere but while a match I play in is on screen. There no swipe
 * is taken at all: a drag that starts at the edge belongs to the game, and the match is never left
 * by accident (the page's own back button still leaves it).
 */
async function swipeBack(on: boolean): Promise<void> {
	if (on === swipeOn) return;
	swipeOn = on;
	await (await appPlugin())?.p.toggleEdgeGestureHandler({ enabled: on }).catch(() => {});
}

// ---- Links to other sites ----

/**
 * A link to another site (a creator's GitHub, the code on GitHub) opens over the app in the
 * system's browser sheet, as Cotinha does, instead of switching out to Safari or Chrome. The
 * site's own links stay in the app.
 */
function externalLink(e: MouseEvent): void {
	if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
	const a = e.target instanceof Element ? e.target.closest('a[href]') : null;
	if (!(a instanceof HTMLAnchorElement) || a.hasAttribute('download')) return;
	let url: URL;
	try {
		url = new URL(a.href);
	} catch {
		return;
	}
	if ((url.protocol !== 'https:' && url.protocol !== 'http:') || url.origin === location.origin || url.hostname === SITE) return;
	e.preventDefault();
	void openExternal(url.href);
}

// ---- Background and foreground ----

// Android pauses the app under its own sheets too (the share sheet, a permission prompt, the
// browser sheet): the sockets then stay open a while, so the room doesn't show "Reconectando…"
// behind the share sheet, nor the person as away. Still away after this, they left for real (to
// share in a chat app, say). iOS pauses only when the app really goes to the background.
const SHEET_GRACE = 30_000;
let pauseTimer: ReturnType<typeof setTimeout> | undefined;

function paused(): void {
	clearTimeout(pauseTimer);
	if (appPlatform() === 'android' && ownSheetOpen()) pauseTimer = setTimeout(pauseSockets, SHEET_GRACE);
	else pauseSockets();
}

function resumed(): void {
	clearTimeout(pauseTimer);
	reconnectSockets();
	if (!session.me?.onboarded) return;
	void refreshInbox(); // pokes sent while asleep were lost; it refreshes the widgets too
	refreshWidget();
	void resumeLiveMatch();
}

// ---- Push ----

/**
 * A push token for this phone (new, or the same one again on each launch): it gets my pushes.
 * On iOS the Live Activity start token goes with it, so a match that begins shows up on the lock
 * screen with the app closed.
 */
async function registered(token: string): Promise<void> {
	if (!token) return;
	setItem(TOKEN, token);
	const info = await appInfo();
	if (!info || !session.me?.onboarded) return;
	// iOS: the start token, or '' to drop it when Live Activities are off (a start would then show nothing,
	// not even its notification); without one yet, the server keeps what it has.
	const start = getItem(LIVE_START);
	const liveStart = info.platform !== 'ios' ? undefined : !info.liveActivities ? '' : (start ?? undefined);
	await background('POST', '/me/devices', {
		token,
		platform: info.platform,
		app: APP_ID,
		sandbox: info.sandbox,
		...(liveStart !== undefined ? { liveStart } : {})
	});
}

/** iOS: a (new) Live Activity start token. Sent now if the phone already gets pushes, else with its push token. */
async function liveStartToken(token: string): Promise<void> {
	if (!token || token === getItem(LIVE_START)) return;
	setItem(LIVE_START, token);
	const push = getItem(TOKEN);
	if (push) await registered(push);
}

/** A token as a path segment: APNs tokens are hex and FCM's use [A-Za-z0-9_:-]; anything else is escaped. */
function tokenSegment(token: string): string {
	return token.replace(/[^A-Za-z0-9_:.-]/g, (c) => encodeURIComponent(c));
}

// ---- Wiring ----

async function listen(): Promise<void> {
	const app = await appPlugin();
	if (app) {
		try {
			await app.p.addListener('appUrlOpen', (e) => void open(linkPath(e.url)));
			// In the background the sockets close, so the server knows the person isn't looking
			// (that's when "sua vez" is pushed); on resume they reopen and everything catches up.
			await app.p.addListener('pause', paused);
			await app.p.addListener('resume', resumed);
			if (appPlatform() === 'android') await app.p.addListener('backButton', (e) => void back(e.canGoBack));
			if (appPlatform() === 'ios') await app.p.addListener('edgeGesture', edgeSwipe);
		} catch {
			/* without these the app still works as the site does */
		}
		if (appPlatform() === 'android') {
			try {
				// A cold start from a link: Android hands it over only here (iOS sends appUrlOpen).
				const url = (await app.p.getLaunchUrl())?.url;
				const path = url ? linkPath(url) : null;
				// Once: not again when the page reloads.
				if (url && path && sessionStorage.getItem('gn-launch') !== url) {
					sessionStorage.setItem('gn-launch', url);
					if (path !== location.pathname + location.search + location.hash) void open(path);
				}
			} catch {
				/* opens on the home page instead */
			}
		}
	}

	const info = await appInfo();
	const push = info?.push ? await pushPlugin() : null;
	if (push) {
		try {
			await push.p.addListener('registration', (t) => void registered(t.value));
			await push.p.addListener('pushNotificationActionPerformed', (a) => {
				const path = (a.notification?.data as { path?: unknown } | undefined)?.path;
				void open(typeof path === 'string' ? safePath(path) : null);
			});
		} catch {
			/* no notification taps */
		}
	}

	const gn = await gamesNight();
	if (gn) {
		try {
			// iOS: each Live Activity's push token, so the server can update it while the app sleeps.
			await gn.p.addListener('matchToken', async ({ room, token }) => {
				if (!/^[A-Za-z0-9]+$/.test(room ?? '') || !token) return;
				await matchToken(room, token, !!(await appInfo())?.sandbox);
			});
			await gn.p.addListener('liveStartToken', ({ token }) => void liveStartToken(token));
		} catch {
			/* the server just won't update it in the background */
		}
	}
}

let started = false;

/** Wires the app's events, once, as the site starts. */
export function startApp(): void {
	if (started || !isApp()) return;
	started = true;
	void preloadHaptics();
	void listen();
	document.addEventListener('click', externalLink);
	mount(NotifyPrompt, { target: document.body });
	onRoomScreen((s) => {
		if (appPlatform() === 'ios') void swipeBack(!s.playing);
		calmMoment(s.lobby);
	});
}

let shown = false;

/**
 * The root layout drew its first page (or the sign-in): the launch screen, kept up until now so no
 * blank screen shows between it and the site (capacitor.config.ts), can go.
 */
export function siteShown(): void {
	if (shown || !isApp()) return;
	shown = true;
	// A moment for the page to paint under it. Not requestAnimationFrame: Android draws nothing of
	// the app, the WebView included, while its launch screen is up.
	setTimeout(() => void hideSplash(), 50);
}

let signedIn: string | null = null;

/**
 * Someone is signed in and past the login and welcome screens (once per person per launch):
 * the widgets get their data, a lock-screen view left from before is brought up to date or
 * ended, and a moment later push is set up if notifications are allowed (never asked here: the
 * question comes in a lobby, $lib/notify-ask).
 */
export function appSignedIn(userId: string): void {
	if (!isApp() || signedIn === userId) return;
	signedIn = userId;
	widgetSignedIn();
	// A cold start never gets 'resume', and the app may have been killed mid-match.
	void resumeLiveMatch();
	setTimeout(() => {
		if (signedIn === userId) void registerPush();
	}, 1500);
}

/**
 * Before signing out, while the session still works: this phone stops getting the person's
 * pushes, and the widgets and lock screen forget them. Never holds the sign-out up for long.
 */
export async function appSignOut(): Promise<void> {
	if (!isApp()) return;
	signedIn = null;
	const token = getItem(TOKEN);
	const work = Promise.allSettled([
		token ? background('DELETE', `/me/devices/${tokenSegment(token)}`) : null,
		endLiveMatches(),
		clearWidget()
	]);
	await Promise.race([work, new Promise((r) => setTimeout(r, 3000))]);
	setItem(TOKEN, null);
}
