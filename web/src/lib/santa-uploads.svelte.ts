// The queue of photos and videos going up to Secret Santa albums. It lives outside the page,
// so leaving the group's page (or coming back to it) doesn't lose track of what's sending.
// One file at a time: phones on mobile data do better with a single stream.
import { isAbort, isVideo, UploadError, uploadMedia } from './secret-santa';

export type UploadStatus = 'waiting' | 'sending' | 'done' | 'failed';

export interface Upload {
	key: number;
	groupId: string;
	name: string;
	video: boolean;
	/** 0 to 1, of this file's bytes. */
	progress: number;
	status: UploadStatus;
	error: string;
	file: File;
}

export const uploads = $state<{ list: Upload[]; /** Goes up after each file that went. */ sent: number }>({ list: [], sent: 0 });

let nextKey = 1;
let running = false;
let current: { key: number; controller: AbortController } | null = null;
interface WakeLock {
	released: boolean;
	release: () => Promise<void>;
}
let wakeLock: WakeLock | null = null;

/** The uploads of one group, in the order they were picked. */
export function groupUploads(groupId: string): Upload[] {
	return uploads.list.filter((u) => u.groupId === groupId);
}

export function addUploads(groupId: string, files: Iterable<File>): void {
	for (const file of files) {
		uploads.list.push({
			key: nextKey++,
			groupId,
			name: file.name || 'arquivo',
			video: isVideo(file),
			progress: 0,
			status: 'waiting',
			error: '',
			file
		});
	}
	pump();
}

export function retryUpload(key: number): void {
	const u = uploads.list.find((x) => x.key === key);
	if (!u || u.status !== 'failed') return;
	u.status = 'waiting';
	u.error = '';
	u.progress = 0;
	pump();
}

/** Stops a file: one waiting leaves the queue, the one sending is cancelled. */
export function cancelUpload(key: number): void {
	if (current?.key === key) current.controller.abort();
	else removeUpload(key);
}

export function removeUpload(key: number): void {
	uploads.list = uploads.list.filter((u) => u.key !== key);
}

// Closing the tab mid-upload loses it: ask first.
function onBeforeUnload(e: BeforeUnloadEvent) {
	e.preventDefault();
	e.returnValue = '';
}

// Keep the screen on while sending: a locked phone pauses the upload.
async function holdScreen() {
	try {
		const nav = navigator as Navigator & { wakeLock?: { request: (t: 'screen') => Promise<WakeLock> } };
		// The browser lets go of it when the page is hidden: ask again for the next file.
		if ((!wakeLock || wakeLock.released) && nav.wakeLock && document.visibilityState === 'visible') {
			wakeLock = await nav.wakeLock.request('screen');
		}
	} catch {
		/* not supported or not allowed: fine */
	}
}

function releaseScreen() {
	wakeLock?.release().catch(() => {});
	wakeLock = null;
}

async function pump() {
	if (running) return;
	running = true;
	window.addEventListener('beforeunload', onBeforeUnload);
	try {
		for (;;) {
			const u = uploads.list.find((x) => x.status === 'waiting');
			if (!u) break;
			// The proxy from the list, so changes show on the page.
			u.status = 'sending';
			u.progress = 0;
			await holdScreen();
			const controller = new AbortController();
			current = { key: u.key, controller };
			try {
				await uploadMedia(u.groupId, u.file, (p) => (u.progress = p), controller.signal);
				u.status = 'done';
				u.progress = 1;
				uploads.sent++;
			} catch (err) {
				if (isAbort(err)) {
					removeUpload(u.key);
				} else {
					u.status = 'failed';
					u.error = err instanceof UploadError ? err.message : `Não deu para enviar ${u.name}. Tente de novo.`;
				}
			} finally {
				current = null;
			}
		}
	} finally {
		running = false;
		window.removeEventListener('beforeunload', onBeforeUnload);
		releaseScreen();
	}
	// Once everything went, the finished ones leave the list after a moment, so the next
	// batch counts from 1 again. Failed ones stay until retried or dismissed.
	setTimeout(() => {
		if (running) return;
		uploads.list = uploads.list.filter((x) => x.status !== 'done');
	}, 4000);
}
