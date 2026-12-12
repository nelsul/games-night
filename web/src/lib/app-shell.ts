// The site's side of the Games Night app, wired once from the root layout and loaded only inside
// the app: links that open the app (universal/app links, widgets) and notification taps open
// their page, Android's back button walks back, going to the background closes the sockets and
// coming back reconnects and refreshes, and signing in sets up push. See $lib/native for the plugins themselves.
import { goto } from '$app/navigation';
import { background } from './api';
import { refreshInbox } from './inbox.svelte';
import { safePath } from './invite-links';
import { endLiveMatches, matchToken, resumeLiveMatch } from './live-match';
import { appInfo, appPlatform, appPlugin, clearWidget, gamesNight, isApp, preloadHaptics, pushPlugin, refreshWidget, widgetSignedIn } from './native';
import { session } from './session.svelte';
import { pauseSockets, reconnectSockets } from './socket';

const APP_ID = 'com.nelsul.gamesnight';
const SITE = 'gamesnight.nelsul.com';
// Push permission is asked once per install; after that, only the system settings change it.
const ASKED = 'gn-push-asked';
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

// ---- Android's back button ----

function openSheets(): number {
	return document.querySelectorAll('[aria-modal="true"], dialog[open]').length;
}

/**
 * An open sheet closes the way Escape closes it; true if one did. Sheets leave the page only after
 * their fade (about 150 ms), so this waits up to 400 ms for the count to drop: checked too soon,
 * one back press would close the sheet and leave the page as well.
 */
async function closeSheet(): Promise<boolean> {
	const before = openSheets();
	if (!before) return false;
	const el = document.activeElement instanceof HTMLElement ? document.activeElement : document.body;
	const handled = !el.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
	for (let waited = 0; waited < 400; waited += 25) {
		await new Promise((r) => setTimeout(r, 25));
		if (openSheets() < before) return true;
	}
	// A sheet that took the Escape but is still fading counts as closed.
	return handled;
}

// With a listener, the back button no longer walks the WebView's history by itself.
async function back(canGoBack: boolean): Promise<void> {
	if (await closeSheet()) return;
	if (canGoBack && location.pathname !== '/') history.back();
	else (await appPlugin())?.p.minimizeApp().catch(() => {});
}

// ---- Foreground ----

function resumed(): void {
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

async function setUpPush(): Promise<void> {
	const info = await appInfo();
	const push = info?.push ? await pushPlugin() : null;
	if (!push) return;
	try {
		let { receive } = await push.p.checkPermissions();
		if (receive === 'prompt' || receive === 'prompt-with-rationale') {
			if (getItem(ASKED)) return;
			setItem(ASKED, '1');
			({ receive } = await push.p.requestPermissions());
		}
		if (receive === 'granted') await push.p.register();
	} catch {
		/* no pushes on this phone */
	}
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
			await app.p.addListener('pause', pauseSockets);
			await app.p.addListener('resume', resumed);
			if (appPlatform() === 'android') await app.p.addListener('backButton', (e) => void back(e.canGoBack));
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
}

let signedIn: string | null = null;

/**
 * Someone is signed in and past the login and welcome screens (once per person per launch):
 * the widgets get their data, a lock-screen view left from before is brought up to date or
 * ended, and a moment later push is set up, asking for permission the first time.
 */
export function appSignedIn(userId: string): void {
	if (!isApp() || signedIn === userId) return;
	signedIn = userId;
	widgetSignedIn();
	// A cold start never gets 'resume', and the app may have been killed mid-match.
	void resumeLiveMatch();
	setTimeout(() => {
		if (signedIn === userId) void setUpPush();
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
