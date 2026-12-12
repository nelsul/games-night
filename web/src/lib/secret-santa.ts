// Secret Santa (amigo oculto): dates and status lines in pt-BR, and the upload of photos and
// videos of the exchange to the group's album at Albums.
//
// Dates: the API sends days as YYYY-MM-DD and does every date rule itself (today in
// America/Sao_Paulo, days_left, exchange_open). Here days are only written out, always in UTC
// so a day never shifts to the one before on a phone west of Greenwich.
import { api, ApiError, type SantaMedia, type SantaUploadStart, type SecretSantaSummary } from './api';
import { encodeCanvas, loadPhoto } from './image';

// ---- Dates ----

const UTC = 'UTC';
const fmtLong = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long', timeZone: UTC });
const fmtLongYear = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long', year: 'numeric', timeZone: UTC });
const fmtWeekday = new Intl.DateTimeFormat('pt-BR', { weekday: 'long', timeZone: UTC });
const fmtShort = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'short', timeZone: UTC });
const fmtNumeric = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: '2-digit', timeZone: UTC });
const fmtNumericYear = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: '2-digit', year: 'numeric', timeZone: UTC });

/** A YYYY-MM-DD day as a Date at midnight UTC. */
function utcDay(day: string): Date {
	const [y, m, d] = day.split('-').map(Number);
	return new Date(Date.UTC(y, (m || 1) - 1, d || 1));
}

/** The day n days after (or before, when negative) a YYYY-MM-DD day. */
export function addDays(day: string, n: number): string {
	const d = utcDay(day);
	d.setUTCDate(d.getUTCDate() + n);
	return d.toISOString().slice(0, 10);
}

/** Today in São Paulo by the phone's clock. Only a hint for date pickers: the API decides. */
export function phoneToday(): string {
	return new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Sao_Paulo' }).format(new Date());
}

/** "24 de dezembro, quinta" (with the year when it isn't this year's). */
export function longDay(day: string, today?: string): string {
	const d = utcDay(day);
	const sameYear = !today || today.slice(0, 4) === day.slice(0, 4);
	const weekday = fmtWeekday.format(d).replace('-feira', '');
	return `${(sameYear ? fmtLong : fmtLongYear).format(d)}, ${weekday}`;
}

/** "24 de dez." */
export function shortDay(day: string): string {
	return fmtShort.format(utcDay(day));
}

const fmtMonth = new Intl.DateTimeFormat('pt-BR', { month: 'short', timeZone: UTC });

/** "dez" */
export function shortMonth(day: string): string {
	return fmtMonth.format(utcDay(day)).replace('.', '');
}

/** "24/12" or, with the year, "24/12/2026". */
export function numericDay(day: string, withYear = false): string {
	return (withYear ? fmtNumericYear : fmtNumeric).format(utcDay(day));
}

/** "faltam 13 dias", "é amanhã", "é hoje", "foi ontem", "foi há 3 dias". */
export function countdown(daysLeft: number): string {
	if (daysLeft > 1) return `faltam ${daysLeft} dias`;
	if (daysLeft === 1) return 'é amanhã';
	if (daysLeft === 0) return 'é hoje';
	if (daysLeft === -1) return 'foi ontem';
	return `foi há ${-daysLeft} dias`;
}

/**
 * A group as named in a sentence ("…do amigo oculto “Firma”"), without saying amigo oculto
 * twice when the name already does ("…do Amigo oculto da galera").
 */
export function santaTitle(name: string): string {
	const plain = name.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
	return plain.startsWith('amigo oculto') || plain.startsWith('amigo secreto') ? name : `amigo oculto “${name}”`;
}

export function people(n: number): string {
	return `${n} ${n === 1 ? 'pessoa' : 'pessoas'}`;
}

const fmtMoney = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL', maximumFractionDigits: 0 });

/** "R$ 100" */
export function money(reais: number): string {
	return fmtMoney.format(reais);
}

/** The status line of a group in lists: where it stands and what comes next. */
export function statusLine(s: SecretSantaSummary): string {
	if (s.days_left < 0) return `Troca em ${numericDay(s.exchange_on, true)} · já passou`;
	if (!s.drawn) return `Esperando o sorteio · ${people(s.members)}`;
	if (s.days_left === 0) return 'Hoje é a troca!';
	return `Sorteio feito · ${countdown(s.days_left)}`;
}

/** The next group whose exchange hasn't passed (the API lists upcoming ones first). */
export function nextGroup(list: SecretSantaSummary[]): SecretSantaSummary | undefined {
	return list.find((s) => s.days_left >= 0);
}

// ---- Uploads ----
//
// Each file goes straight from the phone to the bucket (R2 in production), in parts, through
// signed URLs the hub gets from Albums: the hub never sees the bytes.
//   1. POST /secret-santas/{id}/media            → media id, part size and count
//   2. PUT  …/media/{mediaId}/preview            → a ~480 px JPEG of a photo (best effort)
//   3. POST …/media/{mediaId}/parts              → signed URLs, up to 100 at a time
//   4. PUT  <signed url>                          → each part's bytes; keep the ETag header
//   5. POST …/media/{mediaId}/complete           → the etags, in part order

/** Albums hands out at most this many part URLs per call. */
const PARTS_PER_CALL = 100;
/** Tries per part before giving up on the file. */
const TRIES = 3;
/** Signed URLs last an hour: ask again for a batch older than this. */
const URL_MAX_AGE_MS = 50 * 60 * 1000;
const PREVIEW_SIZE = 480;
const PREVIEW_MAX_BYTES = 512 * 1024;
/** Bigger photos aren't decoded for a preview: too much memory on a phone. */
const PREVIEW_MAX_SOURCE = 40 * 1024 * 1024;

const typesByExtension: Record<string, string> = {
	heic: 'image/heic',
	heif: 'image/heif',
	jpg: 'image/jpeg',
	jpeg: 'image/jpeg',
	png: 'image/png',
	webp: 'image/webp',
	avif: 'image/avif',
	dng: 'image/x-adobe-dng',
	mov: 'video/quicktime',
	mp4: 'video/mp4',
	m4v: 'video/mp4',
	'3gp': 'video/3gpp',
	webm: 'video/webm'
};

/** The file's content type, or one guessed from its extension when the browser gives none. */
export function mediaType(file: File): string {
	if (file.type) return file.type;
	const ext = file.name.split('.').pop()?.toLowerCase() ?? '';
	return typesByExtension[ext] ?? 'application/octet-stream';
}

export function isVideo(file: File): boolean {
	return mediaType(file).startsWith('video/');
}

/** Why a file didn't go, in pt-BR, ready to show. */
export class UploadError extends Error {}

/** A part that didn't go. retry is false when another try can't help (no ETag exposed). */
class PartError extends Error {
	constructor(public retry: boolean) {
		super('part failed');
	}
}

function aborted(): DOMException {
	return new DOMException('Upload cancelled', 'AbortError');
}

export function isAbort(err: unknown): boolean {
	return err instanceof DOMException && err.name === 'AbortError';
}

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** PUTs one part's bytes to its signed URL and resolves with the ETag response header. */
function putPart(url: string, body: Blob, onSent: (bytes: number) => void, signal?: AbortSignal): Promise<string> {
	return new Promise((resolve, reject) => {
		if (signal?.aborted) return reject(aborted());
		const xhr = new XMLHttpRequest();
		const abort = () => xhr.abort();
		signal?.addEventListener('abort', abort, { once: true });
		const settle = () => signal?.removeEventListener('abort', abort);
		xhr.open('PUT', url);
		xhr.upload.onprogress = (e) => onSent(e.loaded);
		xhr.onload = () => {
			settle();
			if (xhr.status < 200 || xhr.status >= 300) return reject(new PartError(true));
			// Readable only when the bucket's CORS exposes it; without it no try will do.
			const etag = xhr.getResponseHeader('ETag');
			if (!etag) return reject(new PartError(false));
			resolve(etag);
		};
		xhr.onerror = () => {
			settle();
			reject(new PartError(true));
		};
		xhr.ontimeout = xhr.onerror;
		xhr.onabort = () => {
			settle();
			reject(aborted());
		};
		// A Blob with no type: the request goes with no extra headers, as the signature expects.
		xhr.send(body);
	});
}

/** A ~480 px JPEG of a photo the browser can decode, up to 512 KB; null when it can't. */
async function makePreview(file: File): Promise<Blob | null> {
	if (file.size > PREVIEW_MAX_SOURCE || mediaType(file) === 'image/x-adobe-dng') return null;
	let img: HTMLImageElement | null = null;
	try {
		img = await loadPhoto(file);
		const w = img.naturalWidth;
		const h = img.naturalHeight;
		if (!w || !h) return null;
		const scale = Math.min(1, PREVIEW_SIZE / Math.max(w, h));
		const canvas = document.createElement('canvas');
		canvas.width = Math.max(1, Math.round(w * scale));
		canvas.height = Math.max(1, Math.round(h * scale));
		const ctx = canvas.getContext('2d');
		if (!ctx) return null;
		ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
		for (const quality of [0.8, 0.6, 0.4]) {
			const blob = await encodeCanvas(canvas, quality);
			if (blob.size <= PREVIEW_MAX_BYTES) return blob;
		}
		return null;
	} catch {
		return null;
	} finally {
		if (img) URL.revokeObjectURL(img.src);
	}
}

/**
 * Sends one photo or video to the group's album. onProgress gets the share of the file's
 * bytes sent so far (0 to 1). Rejects with an UploadError (a message to show) or, when the
 * signal aborts, an AbortError. A failed or cancelled upload is deleted at Albums, so it
 * doesn't linger in the album as an empty preview.
 */
export async function uploadMedia(
	groupId: string,
	file: File,
	onProgress: (fraction: number) => void,
	signal?: AbortSignal
): Promise<SantaMedia> {
	const name = file.name || 'o arquivo';
	const failed = () => new UploadError(`Não deu para enviar ${name}. Tente de novo.`);
	const base = `/secret-santas/${groupId}/media`;

	let start: SantaUploadStart;
	try {
		start = await api.post<SantaUploadStart>(base, { filename: file.name || 'arquivo', content_type: mediaType(file), size: file.size });
	} catch (err) {
		// The API's own words: a type Albums doesn't take, a file too big, photos not open…
		if (err instanceof ApiError && err.status >= 400 && err.status < 500) throw new UploadError(err.message);
		throw failed();
	}
	const mediaId = start.media.id;
	const media = `${base}/${mediaId}`;

	try {
		if (signal?.aborted) throw aborted();

		// Everyone sees the preview while the original goes up. Best effort.
		if (start.media.kind === 'photo') {
			const preview = await makePreview(file);
			if (preview) await api.put(`${media}/preview`, preview).catch(() => {});
		}

		const size = file.size;
		const report = (bytes: number) => onProgress(size > 0 ? Math.min(1, bytes / size) : 1);
		let urls = new Map<number, string>();
		let urlsAt = 0;

		const fetchUrls = async (from: number) => {
			const numbers: number[] = [];
			for (let n = from; n <= Math.min(start.part_count, from + PARTS_PER_CALL - 1); n++) numbers.push(n);
			const res = await api.post<{ parts: { number: number; url: string }[] }>(`${media}/parts`, { parts: numbers });
			urls = new Map(res.parts.map((p) => [p.number, p.url]));
			urlsAt = Date.now();
		};

		const etags: string[] = [];
		for (let n = 1; n <= start.part_count; n++) {
			const from = (n - 1) * start.part_size;
			const to = Math.min(size, from + start.part_size);
			// No content type on the slice: the PUT carries no headers but the bytes.
			const bytes = file.slice(from, to);
			let etag = '';
			for (let attempt = 1; ; attempt++) {
				if (signal?.aborted) throw aborted();
				try {
					// A fresh URL on a retry too, in case the old one expired.
					if (!urls.has(n) || attempt > 1 || Date.now() - urlsAt > URL_MAX_AGE_MS) await fetchUrls(n);
					const url = urls.get(n);
					if (!url) throw new PartError(true);
					etag = await putPart(url, bytes, (sent) => report(from + sent), signal);
					break;
				} catch (err) {
					if (isAbort(err)) throw err;
					report(from);
					const retry = err instanceof PartError ? err.retry : true;
					if (!retry || attempt >= TRIES) throw failed();
					await wait(attempt * 1000);
				}
			}
			etags.push(etag);
			report(to);
		}

		if (signal?.aborted) throw aborted();
		try {
			return await api.post<SantaMedia>(`${media}/complete`, { etags });
		} catch {
			throw failed();
		}
	} catch (err) {
		// Don't leave a half-sent item (with its preview) in the album.
		api.del(media).catch(() => {});
		if (isAbort(err) || err instanceof UploadError) throw err;
		throw failed();
	}
}
