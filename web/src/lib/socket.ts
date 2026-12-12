// A WebSocket that keeps itself open. Messages are full snapshots or "refetch" pokes,
// so after a reconnect (phone locked, app in the background, network change) the
// page simply catches up.

const LEFT = 4000; // the server closed us on purpose (we left the room): don't come back
// Back after this long in the background, a socket that still says it's open is probably dead:
// the server pings every 25 s and drops whoever doesn't answer, and a sleeping phone doesn't.
const STALE_AFTER = 20_000;
// A socket this young is fresh: forcing a reconnect would only churn.
const FRESH = 1500;

export interface LiveSocket {
	close(): void;
}

const sockets = new Set<{ reconnect: () => void; suspend: () => void }>();

// In the app, sockets close while the app is in the background, so the server knows right away
// that the person isn't looking: the "sua vez" push and the room's online dots depend on it.
// (A suspended app's socket would otherwise look open until the server's ping times out.)
let paused = false;

/**
 * Reopens every live socket now (the app is back in the foreground). A socket can say it's open
 * and be dead (the phone slept, the network changed) with nothing to tell, since pings never
 * reach JavaScript. Each connect brings a full snapshot, so nothing is lost.
 */
export function reconnectSockets(): void {
	paused = false;
	for (const s of sockets) s.reconnect();
}

/** Closes every live socket until reconnectSockets (the app went to the background). */
export function pauseSockets(): void {
	paused = true;
	for (const s of sockets) s.suspend();
}

export function liveSocket(
	path: string,
	handlers: {
		onMessage: (msg: { type: string; [k: string]: unknown }) => void;
		onStatus?: (connected: boolean) => void;
		/**
		 * The server closed the socket because I left (left true: it doesn't reconnect), or a
		 * connection closed before it opened (left false: it keeps trying). A refused connection
		 * (403, 404) looks like no network to a WebSocket, so the page asks the API which it was.
		 */
		onLost?: (left: boolean) => void;
	}
): LiveSocket {
	let ws: WebSocket | null = null;
	let closed = false;
	let retry = 0;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let openedAt = 0;
	let hiddenAt = 0;

	function connect() {
		if (closed || paused) return;
		const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
		const sock = new WebSocket(`${proto}//${location.host}${path}`);
		ws = sock;
		openedAt = Date.now();
		let opened = false;
		sock.onopen = () => {
			opened = true;
			retry = 0;
			handlers.onStatus?.(true);
		};
		sock.onmessage = (ev) => {
			try {
				handlers.onMessage(JSON.parse(ev.data));
			} catch {
				/* ignore malformed messages */
			}
		};
		sock.onclose = (ev) => {
			if (ws !== sock) return; // replaced by a reconnect
			handlers.onStatus?.(false);
			ws = null;
			if (closed || paused) return;
			if (ev.code === LEFT) return handlers.onLost?.(true);
			if (!opened) handlers.onLost?.(false);
			const delay = Math.min(10_000, 500 * 2 ** retry++);
			timer = setTimeout(connect, delay);
		};
	}

	/** Closes the current socket quietly: no status change for a replaced one, no retry. */
	function drop() {
		clearTimeout(timer);
		const old = ws;
		ws = null;
		if (old) {
			old.onopen = old.onmessage = old.onclose = null;
			try {
				old.close(1000);
			} catch {
				/* already gone */
			}
		}
	}

	/** Drops the current socket, even one that still looks open, and connects again right away. */
	function reconnect() {
		if (closed || (ws && Date.now() - openedAt < FRESH)) return;
		retry = 0;
		drop();
		connect();
	}

	function suspend() {
		if (closed) return;
		const was = ws !== null;
		drop();
		if (was) handlers.onStatus?.(false);
	}

	// Safari suspends sockets in the background; reconnect right away when the page is back,
	// and replace a socket that sat through a long sleep even if it still looks open.
	function onVisibility() {
		if (document.visibilityState === 'hidden') {
			hiddenAt = Date.now();
			return;
		}
		paused = false;
		if (!ws || (hiddenAt && Date.now() - hiddenAt > STALE_AFTER)) reconnect();
		hiddenAt = 0;
	}
	// Back online after a drop: the old connection belongs to the old network.
	function onOnline() {
		reconnect();
	}
	document.addEventListener('visibilitychange', onVisibility);
	window.addEventListener('online', onOnline);
	const entry = { reconnect, suspend };
	sockets.add(entry);
	connect();

	return {
		close() {
			closed = true;
			clearTimeout(timer);
			sockets.delete(entry);
			document.removeEventListener('visibilitychange', onVisibility);
			window.removeEventListener('online', onOnline);
			ws?.close(1000);
		}
	};
}
