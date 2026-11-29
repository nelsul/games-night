// Pending friend requests (account service) and room invites (Games Night), kept fresh by the
// person's own socket: the account service tells Games Night about new requests.
import { accounts, api, type FriendRequest, type Inbox } from './api';
import { liveSocket, type LiveSocket } from './socket';

// version goes up on every refresh, so pages can reload what the inbox doesn't carry (like the friends list).
export const inbox = $state<Inbox & { version: number }>({ requests: 0, invites: [], version: 0 });

let socket: LiveSocket | null = null;

export async function refreshInbox(): Promise<void> {
	try {
		const [fresh, requests] = await Promise.all([
			api.get<Pick<Inbox, 'invites'>>('/inbox'),
			accounts.get<{ incoming: FriendRequest[] }>('/friend-requests').catch(() => null)
		]);
		if (requests) inbox.requests = requests.incoming.length;
		inbox.invites = fresh.invites;
		inbox.version++;
	} catch {
		/* keep what we had */
	}
}

export function startInbox(): void {
	if (socket) return;
	socket = liveSocket('/api/me/ws', {
		onMessage: (msg) => {
			if (msg.type === 'inbox') refreshInbox();
		}
	});
}

export function stopInbox(): void {
	socket?.close();
	socket = null;
	inbox.requests = 0;
	inbox.invites = [];
}
