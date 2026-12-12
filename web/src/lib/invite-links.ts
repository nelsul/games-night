// Invite links (/convite/{token}) and what the site keeps on the phone so that someone who
// arrives through one can sign up without losing it. localStorage holds:
//   - where the person was headed: an invite they chose to sign up from ("Criar conta" on
//     the invite page), or a room address they were sent away from while signed out (a QR).
//     Only these two; the newest wins. Any other page lives only in ?next=, and wins over
//     them unless it's just a tab page the site was reopened on.
//   - the e-mail a login code went to, while the code lasts.
// So closing the browser (to read the code in the mail app, say) and opening the site again,
// by the link, the restored tab or any page, picks up where it stopped.
//
// Only an invite chosen on this phone, by the same e-mail that then signs in, joins by itself
// after sign-up: a link someone else sends never makes a signed-in person join without a tap.

/** The address to share for an invite link. */
export function inviteURL(token: string): string {
	return `${location.origin}/convite/${token}`;
}

/** A path inside this site, or null for anything else (a full URL, "//host", "/\t/host"…). */
export function safePath(p: string | null | undefined): string | null {
	if (!p || !p.startsWith('/')) return null;
	try {
		const u = new URL(p, location.origin);
		const out = u.pathname + u.search + u.hash;
		// "/..//host" normalizes to "//host": still another site.
		return u.origin === location.origin && !out.startsWith('//') && !out.startsWith('/\\') ? out : null;
	} catch {
		return null;
	}
}

/** An invite page, /convite/{token}, with or without a query. */
export function isInvite(path: string): boolean {
	return path.startsWith('/convite/');
}

/** A room's address, /sala/{code}. */
export function isRoom(path: string): boolean {
	return /^\/sala\/[A-Za-z0-9]{4}(?:[?#/]|$)/.test(path);
}

/** A place someone is headed (an invite or a room), as opposed to any other page. */
function isDestination(path: string): boolean {
	return isInvite(path) || isRoom(path);
}

function load<T>(key: string): T | null {
	try {
		const v = JSON.parse(localStorage.getItem(key) ?? 'null');
		if (v && typeof v.at === 'number' && typeof v.ttl === 'number' && Date.now() - v.at < v.ttl) return v as T;
		localStorage.removeItem(key);
	} catch {
		/* storage off or garbled: nothing kept */
	}
	return null;
}

function save(key: string, value: object, ttl: number): void {
	try {
		localStorage.setItem(key, JSON.stringify({ ...value, at: Date.now(), ttl }));
	} catch {
		/* private mode with storage off: the ?next= in the address still works */
	}
}

function drop(key: string): void {
	try {
		localStorage.removeItem(key);
	} catch {
		/* nothing to drop */
	}
}

// ---- Where to go after signing in ----

const NEXT = 'gn.next';
// A day: enough to finish signing up later, short enough not to surprise anyone next week.
const INVITE_TTL = 24 * 60 * 60 * 1000;
// A room address someone was sent away from: long enough to read the code and pick a name.
const ROOM_TTL = 60 * 60 * 1000;
// The tab pages: opening the site on one of these says nothing about where the person meant to go.
const ROOTS = ['/', '/salas', '/amigos', '/perfil'];

interface Kept {
	path: string;
	/** For an invite: the e-mail a login code was asked for while signing up from it. */
	email?: string;
}

function kept(): Kept | null {
	const v = load<Kept>(NEXT);
	const path = safePath(v?.path);
	return v && path && isDestination(path) ? { path, email: typeof v.email === 'string' ? v.email : undefined } : null;
}

/** Keeps the invite someone chose to sign up from ("Criar conta" on its page). */
export function rememberInvite(path: string): void {
	const p = safePath(path);
	if (!p || !isInvite(p)) return;
	// Tapping it again (back from the code screen) keeps the e-mail already claimed.
	const k = kept();
	const same = k && isInvite(k.path) && k.path.split(/[?#]/)[0] === p.split(/[?#]/)[0];
	save(NEXT, { path: p, email: same ? k.email : undefined }, INVITE_TTL);
}

/**
 * Notes the e-mail a login code is being sent to on the invite being signed up from, so the
 * invite joins by itself only for that account.
 */
export function claimInvite(email: string): void {
	const k = kept();
	if (k && isInvite(k.path)) save(NEXT, { path: k.path, email: email.trim().toLowerCase() }, INVITE_TTL);
}

/**
 * Keeps a room address a signed-out person was sent away from (a QR, a shared /sala/ link),
 * for the sign-in that follows. Any other page stays only in ?next=; an invite is kept only
 * by choosing it (rememberInvite).
 */
export function rememberBounce(path: string): void {
	const p = safePath(path);
	if (p && isRoom(p)) save(NEXT, { path: p }, ROOM_TTL);
}

/** The invite or room kept on the phone, while it lasts. */
export function rememberedNext(): string | null {
	return kept()?.path ?? null;
}

export function forgetNext(): void {
	drop(NEXT);
}

/**
 * Where to go once signed in: the page in ?next=, unless there's none or it's just a tab page
 * the site was reopened on: then the invite or room kept on the phone comes first.
 */
export function nextPath(param: string | null): string | null {
	const p = safePath(param);
	if (p && !ROOTS.includes(p.split(/[?#]/)[0])) return p;
	return kept()?.path ?? p;
}

/**
 * Right after signing in as `email`: an invite claimed by another e-mail on this phone isn't
 * this person's, so it's dropped (a shared phone).
 */
export function signedInAs(email: string): void {
	const k = kept();
	if (k?.email && k.email !== email.trim().toLowerCase()) forgetNext();
}

/**
 * Called when signing in is over and the site goes to `to`. What's kept is done with, except
 * for an invite being gone to: the invite page itself uses it, to join without another tap.
 */
export function arrive(to: string): void {
	const k = kept();
	if (!k || !isInvite(to) || k.path.split(/[?#]/)[0] !== to.split(/[?#]/)[0]) forgetNext();
}

/** This phone signed up from this invite page (a /convite/{token} path), as this e-mail. */
export function signedUpFrom(invitePath: string, email: string | undefined): boolean {
	const k = kept();
	return (
		!!k &&
		!!k.email &&
		!!email &&
		k.email === email.trim().toLowerCase() &&
		isInvite(k.path) &&
		k.path.split(/[?#]/)[0] === invitePath
	);
}

// ---- A login code on its way ----

const CODE = 'gn.code';
// Codes last 10 minutes at the account service.
const CODE_TTL = 10 * 60 * 1000;

/** Keeps the e-mail a code was just sent to, so the code screen comes back after a restart. */
export function rememberCode(email: string): void {
	save(CODE, { email }, CODE_TTL);
}

/** The e-mail of a code sent less than 10 minutes ago, if any. */
export function pendingCode(): { email: string; at: number } | null {
	const v = load<{ email: string; at: number }>(CODE);
	return v && typeof v.email === 'string' ? v : null;
}

export function forgetCode(): void {
	drop(CODE);
}
