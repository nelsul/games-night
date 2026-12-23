// The Games Night app (mobile/): a native shell whose WebView opens this very site. Inside it,
// the site reaches what a browser can't do through Capacitor plugins: haptics, the share
// sheet, push, deep links, widgets and the lock-screen view of a match.
//
// In a browser none of this runs and none of it is downloaded: the shell injects
// window.Capacitor before the page loads, so isApp() needs no import, and every @capacitor
// module is imported dynamically, only inside the app. Every native call is wrapped: a plugin
// missing from an older app build (or failing) never breaks the site.

import type { PluginListenerHandle } from '@capacitor/core';
import { background } from './api';

// ---- The GamesNight plugin (mobile/, iOS Swift + Android Kotlin): see the mobile contract ----

/** What the home-screen widgets show (GET /api/me/widget builds it). */
export interface WidgetData {
	updatedAt: string;
	/** The soonest Secret Santa exchange, today or later, among my groups. */
	santa: { id: string; name: string; exchangeOn: string; drawn: boolean } | null;
	match: { room: string; game: string; gameId: string; status: 'lobby' | 'playing'; yourTurn: boolean; line: string } | null;
	/** Pending invites and friend requests. */
	inbox: number;
}

/** The lock-screen view of a match (GET /api/rooms/{code}/glance): public to the whole table. */
export interface MatchState {
	game: string;
	title: string;
	status: string;
	yourTurn: boolean;
	/** 0..4 rows. */
	rows: { label: string; value: string }[];
	/** 0..1 */
	progress: number | null;
	/** Unix seconds when the current timer ends. */
	endsAt: number | null;
	over: boolean;
}

export interface AppInfo {
	platform: 'ios' | 'android';
	version: string;
	build: string;
	/** This build can get pushes (Android: only when Firebase was set up). */
	push: boolean;
	liveActivities: boolean;
	/** iOS: the build uses the APNs sandbox. */
	sandbox: boolean;
}

export interface GamesNightPlugin {
	info(): Promise<AppInfo>;
	setWidgetData(options: { data: WidgetData }): Promise<void>;
	startMatch(options: { room: string; gameId: string; state: MatchState }): Promise<{ started: boolean }>;
	updateMatch(options: { room: string; state: MatchState }): Promise<void>;
	endMatch(options: { room?: string; state?: MatchState }): Promise<void>;
	addListener(event: 'matchToken', fn: (e: { room: string; token: string }) => void): Promise<PluginListenerHandle>;
	/** iOS: the token that lets the server start a match's Live Activity on this phone by push. */
	addListener(event: 'liveStartToken', fn: (e: { token: string }) => void): Promise<PluginListenerHandle>;
	/** Whether this build draws that game itself (a native game), and its native side's version. */
	nativeGame(options: { game: string }): Promise<{ available: boolean; version: number }>;
	/** Opens a native game's stage over the site; resolves with the game's own result when it closes. */
	playNative(options: { game: string; config: Record<string, unknown> }): Promise<{ result: Record<string, unknown> }>;
	/** What a native game's stage reports while it is open. */
	addListener(event: 'nativeGameEvent', fn: (e: { game: string; event: Record<string, unknown> }) => void): Promise<PluginListenerHandle>;
}

// ---- Where we are ----

interface CapacitorGlobal {
	isNativePlatform?: () => boolean;
	getPlatform?: () => string;
}

function capacitor(): CapacitorGlobal | undefined {
	return typeof window === 'undefined' ? undefined : (window as unknown as { Capacitor?: CapacitorGlobal }).Capacitor;
}

/** True inside the Games Night app. */
export function isApp(): boolean {
	try {
		return !!capacitor()?.isNativePlatform?.();
	} catch {
		return false;
	}
}

/** 'ios' or 'android' inside the app, null in a browser. */
export function appPlatform(): 'ios' | 'android' | null {
	if (!isApp()) return null;
	const p = capacitor()?.getPlatform?.();
	return p === 'ios' || p === 'android' ? p : null;
}

// ---- Loading plugins, only in the app ----

type Core = typeof import('@capacitor/core');
let core: Promise<Core | null> | undefined;

function loadCore(): Promise<Core | null> {
	return (core ??= isApp() ? import('@capacitor/core').catch(() => null) : Promise.resolve(null));
}

// A plugin proxy answers every property, `then` included, so a promise must never resolve to
// one directly (it would be taken for a promise): plugins travel in a box.
interface Box<T> {
	p: T;
}

/** A plugin loader: null in a browser, or when this app build doesn't have the plugin. */
function lazy<T>(name: string, load: (core: Core) => Promise<Box<T>>): () => Promise<Box<T> | null> {
	let box: Promise<Box<T> | null> | undefined;
	return () =>
		(box ??= (async () => {
			const c = await loadCore();
			if (!c?.Capacitor.isPluginAvailable(name)) return null;
			return await load(c);
		})().catch(() => null));
}

export const gamesNight = lazy('GamesNight', async ({ registerPlugin }) => ({ p: registerPlugin<GamesNightPlugin>('GamesNight') }));
export const appPlugin = lazy('App', async () => ({ p: (await import('@capacitor/app')).App }));
export const pushPlugin = lazy('PushNotifications', async () => ({ p: (await import('@capacitor/push-notifications')).PushNotifications }));
const sharePlugin = lazy('Share', async () => ({ p: (await import('@capacitor/share')).Share }));
const hapticsPlugin = lazy('Haptics', async () => ({ p: await import('@capacitor/haptics') }));
const browserPlugin = lazy('Browser', async () => ({ p: (await import('@capacitor/browser')).Browser }));
// Only hide() is used, so no npm package: the native plugin is in the app (mobile/package.json).
const splashPlugin = lazy('SplashScreen', async ({ registerPlugin }) => ({ p: registerPlugin<{ hide(): Promise<void> }>('SplashScreen') }));

// ---- The app's own sheets ----

// The share sheet, a system permission prompt or the browser sheet over the site. Android pauses
// the app under them (the share sheet and the prompt leave the page in sight), which isn't the
// person leaving it; iOS's edge swipe must not reach the page under them either.
let sheets = 0;
let browsing = false;
let browserWatched = false;

/** True while one of the app's own sheets covers the site. */
export function ownSheetOpen(): boolean {
	return sheets > 0 || browsing;
}

/** Runs work (a share sheet, a permission prompt) as one of the app's own sheets. */
export async function asOwnSheet<T>(work: () => Promise<T>): Promise<T> {
	sheets++;
	try {
		return await work();
	} finally {
		sheets--;
	}
}

/**
 * Another site's page (another nelsul.com app, a creator's GitHub): over the app, in the system's
 * browser sheet (Safari's on iOS, a Chrome Custom Tab on Android), so closing it comes back here.
 * A new tab on the web.
 */
export async function openExternal(url: string): Promise<void> {
	const browser = await browserPlugin();
	if (browser) {
		try {
			if (!browserWatched) {
				browserWatched = true;
				await browser.p.addListener('browserFinished', () => (browsing = false)).catch(() => {});
			}
			browsing = true;
			await browser.p.open({ url, presentationStyle: 'fullscreen', toolbarColor: '#141414' });
			return;
		} catch {
			browsing = false; /* falls back to a new window */
		}
	}
	window.open(url, '_blank', 'noopener');
}

/** The launch screen goes: the site has drawn its first page (or the offline page shows). */
export async function hideSplash(): Promise<void> {
	const splash = await splashPlugin();
	await splash?.p.hide().catch(() => {});
}

/** Calls the GamesNight plugin when the app has it. Undefined otherwise, or when the call fails. */
export async function withGamesNight<T>(fn: (gn: GamesNightPlugin) => Promise<T>): Promise<T | undefined> {
	const box = await gamesNight();
	if (!box) return undefined;
	try {
		return await fn(box.p);
	} catch {
		return undefined;
	}
}

let info: Promise<AppInfo | null> | undefined;

/** The app's build and what it can do; null in a browser. */
export function appInfo(): Promise<AppInfo | null> {
	return (info ??= withGamesNight((gn) => gn.info()).then((i) => {
		if (!i) info = undefined; // try again next time
		return i ?? null;
	}));
}

// ---- Native games ----

// A native game's match screen is drawn by the app itself (Metal on iOS), for what a web view
// can't draw well. Its room, its rules on the server and everything around the match are the
// site's as for any game: the game's own web code asks here whether the app has its stage,
// opens it, and takes what it reports to the server. mobile/README.md › Native games.

/**
 * The version of a game's native stage in this app, or null where there is none: a browser, the
 * Android app, or an app build from before the game.
 */
export async function nativeGame(game: string): Promise<number | null> {
	const found = await withGamesNight((gn) => gn.nativeGame({ game }));
	return found?.available ? found.version : null;
}

// The stage on screen, if any: the page behind it can't be seen, though it counts as visible.
let stage: Promise<void> | null = null;

/** Resolves when no native stage covers the page: at once, most of the time. */
export async function stageClosed(): Promise<void> {
	while (stage) await stage;
}

/**
 * Opens a game's native stage with the game's own config and waits for it to close. onEvent gets
 * what the stage reports meanwhile. Resolves with the stage's result, or null when it couldn't open.
 */
export async function playNative<R extends Record<string, unknown>>(
	game: string,
	config: Record<string, unknown>,
	onEvent?: (event: Record<string, unknown>) => void
): Promise<R | null> {
	const box = await gamesNight();
	if (!box) return null;
	let handle: PluginListenerHandle | undefined;
	let closed = () => {};
	stage = new Promise((resolve) => (closed = resolve));
	try {
		if (onEvent) handle = await box.p.addListener('nativeGameEvent', (e) => e.game === game && onEvent(e.event));
		// A plain copy: what's inside a $state is a Proxy, which crosses the bridge empty.
		const { result } = await box.p.playNative({ game, config: JSON.parse(JSON.stringify(config)) });
		return result as R;
	} catch {
		return null;
	} finally {
		stage = null;
		closed();
		handle?.remove().catch(() => {});
	}
}

// ---- Haptics ----

export type HapticKind = 'tap' | 'select' | 'success' | 'warning' | 'thud' | 'coin';

type HapticsModule = typeof import('@capacitor/haptics');
// undefined: not loaded yet; null: this app has no Haptics plugin.
let haptics: HapticsModule | null | undefined;
let hapticsLoad: Promise<void> | undefined;

/** Loads the Haptics plugin ahead of the first tap. */
export function preloadHaptics(): Promise<void> {
	return (hapticsLoad ??= hapticsPlugin().then((box) => {
		haptics = box?.p ?? null;
		// A selection tick needs a prepared generator on iOS: one stays ready for the app's life.
		haptics?.Haptics.selectionStart().catch(() => {});
	}));
}

function play({ Haptics, ImpactStyle, NotificationType }: HapticsModule, kind: HapticKind) {
	try {
		const done = kind === 'select'
			? Haptics.selectionChanged()
			: kind === 'success'
				? Haptics.notification({ type: NotificationType.Success })
				: kind === 'warning'
					? Haptics.notification({ type: NotificationType.Warning })
					: Haptics.impact({ style: kind === 'thud' ? ImpactStyle.Heavy : ImpactStyle.Light });
		done.catch(() => {});
	} catch {
		/* no haptic this time */
	}
}

/**
 * Plays a haptic with the phone's own engine, which works for events that arrive by themselves
 * too (a socket message), unlike the web's. False when that isn't possible here (a browser, an
 * app without the plugin): the caller then uses the web's way.
 */
export function nativeHaptic(kind: HapticKind): boolean {
	if (!isApp() || haptics === null) return false;
	if (haptics) play(haptics, kind);
	else preloadHaptics().then(() => haptics && play(haptics, kind));
	return true;
}

// ---- Share ----

export type Shared = 'shared' | 'cancelled' | 'failed' | 'unsupported';

/**
 * Opens the share sheet: the system's own in the app (Android's WebView has no navigator.share),
 * navigator.share in browsers that have it.
 */
export async function shareSheet(data: { title?: string; text?: string; url?: string }): Promise<Shared> {
	if (isApp()) {
		const box = await sharePlugin();
		if (box) {
			try {
				await asOwnSheet(() => box.p.share({ ...data, dialogTitle: 'Compartilhar' }));
				return 'shared';
			} catch {
				return 'cancelled'; // closing the sheet rejects, and it's by far the most common failure
			}
		}
	}
	// In a browser this runs right in the tap (no await before it): iOS refuses the sheet later.
	if (typeof navigator.share !== 'function') return 'unsupported';
	try {
		await navigator.share(data);
		return 'shared';
	} catch (err) {
		return (err as DOMException)?.name === 'AbortError' ? 'cancelled' : 'failed';
	}
}

// ---- Widgets ----

let widgetRun: Promise<void> | null = null;
let widgetAgain = false;
// Signed out (clearWidget, until widgetSignedIn): refreshes do nothing, and one already on its
// way is dropped by its generation, so the widgets never show the person who just left.
let widgetOff = false;
let widgetGen = 0;

async function sendWidget(): Promise<void> {
	const gen = widgetGen;
	const r = await background<WidgetData>('GET', '/me/widget');
	if (gen !== widgetGen) return; // signed out meanwhile
	if (r.status === 401) return emptyWidget();
	if (r.status !== 200 || !r.data || typeof r.data !== 'object') return;
	const data = r.data;
	await withGamesNight((gn) => gn.setWidgetData({ data }));
}

/**
 * Refreshes the home-screen widgets from the server. Calls that come while one is on its way
 * share a single follow-up, so a burst of pokes costs two fetches at most.
 */
export function refreshWidget(): void {
	if (!isApp() || widgetOff) return;
	if (widgetRun) {
		widgetAgain = true;
		return;
	}
	widgetRun = sendWidget()
		.catch(() => {})
		.finally(() => {
			widgetRun = null;
			if (widgetAgain) {
				widgetAgain = false;
				refreshWidget();
			}
		});
}

/** No group, no match, no invites. */
async function emptyWidget(): Promise<void> {
	const data: WidgetData = { updatedAt: new Date().toISOString(), santa: null, match: null, inbox: 0 };
	await withGamesNight((gn) => gn.setWidgetData({ data }));
}

/** Signing out: the widgets are emptied and stay so until someone signs in. */
export async function clearWidget(): Promise<void> {
	widgetOff = true;
	widgetGen++;
	await emptyWidget();
}

/** Someone signed in: the widgets follow them (again, after a sign-out). */
export function widgetSignedIn(): void {
	widgetOff = false;
	refreshWidget();
}

// ---- A newer version of the app ----

/** One app's newest build (GET /api/app/release, api/release.json). */
export interface AppRelease {
	version: string;
	build: number;
	/** The APK on Android, the app's page in TestFlight on iOS. */
	url: string;
}

/** A newer build than this app's, to tell people about. */
export interface Update extends AppRelease {
	platform: 'ios' | 'android';
}

let updateSkipped = false;

/**
 * The newest build of this app when it is newer than the one running, else null (also in a
 * browser, or when the server can't say). Neither app updates by itself: Android's is an APK handed
 * around, iOS's comes through TestFlight.
 */
export async function checkUpdate(): Promise<Update | null> {
	if (!isApp() || updateSkipped) return null;
	const info = await appInfo();
	if (!info) return null;
	try {
		const r = await fetch('/api/app/release', { cache: 'no-store' });
		if (!r.ok) return null;
		const releases = (await r.json()) as Record<'ios' | 'android', AppRelease>;
		const newest = releases[info.platform];
		const mine = Number(info.build);
		if (!newest || !Number.isFinite(mine) || !(newest.build > mine) || !/^https:\/\//.test(newest.url)) return null;
		return { ...newest, platform: info.platform };
	} catch {
		return null;
	}
}

/** "Depois": not again until the app opens again. */
export function skipUpdate(): void {
	updateSkipped = true;
}

/**
 * Gets the update. Android: the APK's address goes to the browser, which downloads it, and opening
 * it installs over this one. iOS: TestFlight's own address opens the TestFlight app; when nothing
 * takes it (no TestFlight on the phone), the web page opens over the app.
 */
export async function openUpdate(u: Update): Promise<void> {
	if (u.platform === 'android') return openExternal(u.url);
	let left = false;
	const away = () => (left = document.visibilityState === 'hidden' || left);
	document.addEventListener('visibilitychange', away);
	location.href = u.url.replace(/^https:/, 'itms-beta:');
	await new Promise((r) => setTimeout(r, 1500));
	document.removeEventListener('visibilitychange', away);
	if (!left) await openExternal(u.url);
}
