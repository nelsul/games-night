// The Cotinha tab (GET /api/cotinha): a short view of the person's Cotinha, the
// bill-splitting app that shares Games Night's login. The full Cotinha opens over the app, or in
// a new tab on the web.
import { openExternal } from './native';

export interface CotinhaView {
	/** The full Cotinha, for its links. */
	url: string;
	toReceiveCents: number;
	toPayCents: number;
	toConfirm: { id: string; payer: string; amountCents: number }[];
	moreToConfirm: number;
	people: CotinhaPerson[];
	morePeople: number;
	open: CotinhaOpen[];
	moreOpen: number;
}

export interface CotinhaPerson {
	/** Cotinha's own id, for its links. */
	id: string;
	name: string;
	handle: string;
	avatarUrl: string;
	/** > 0: they owe me; < 0: I owe them. */
	netCents: number;
	note: string;
}

export interface CotinhaOpen {
	id: string;
	title: string;
	/** I paid it, and others owe me. */
	mine: boolean;
	creditor: string;
	totalCents: number;
	outstandingCents: number;
	people: number;
	photoUrl: string;
}

const brl = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' });

/** Cents as Cotinha writes them: "R$ 12,50". */
export function money(cents: number): string {
	return brl.format(cents / 100);
}

/** A page of the full Cotinha (like /pagar/<id>): over the app, or in a new tab. */
export function openCotinha(view: CotinhaView, path = '/'): Promise<void> {
	return openExternal(view.url + path);
}
