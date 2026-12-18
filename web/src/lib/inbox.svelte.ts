// Pending friend requests (account service), and invites to rooms, Secret Santa groups and
// retrospectives (Games Night), kept fresh by the person's own socket: the account service tells Games Night about
// new requests. In the app, the home-screen widgets follow along.
import { accounts, api, type FriendRequest, type Inbox, type Invite, type RetroInvite, type SecretSantaInvite } from './api';
import { refreshWidget } from './native';
import { liveSocket, type LiveSocket } from './socket';

// version goes up on every refresh, so pages can reload what the inbox doesn't carry (like the friends list).
export const inbox = $state<Inbox & { version: number }>({ requests: 0, invites: [], santaInvites: [], retroInvites: [], version: 0 });

let socket: LiveSocket | null = null;

export async function refreshInbox(): Promise<void> {
	try {
		const [fresh, requests] = await Promise.all([
			api.get<{ invites: Invite[]; secret_santa_invites?: SecretSantaInvite[]; retro_invites?: RetroInvite[] }>('/inbox'),
			accounts.get<{ incoming: FriendRequest[] }>('/friend-requests').catch(() => null)
		]);
		if (requests) inbox.requests = requests.incoming.length;
		inbox.invites = fresh.invites;
		inbox.santaInvites = fresh.secret_santa_invites ?? [];
		inbox.retroInvites = fresh.retro_invites ?? [];
		inbox.version++;
		refreshWidget();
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
	inbox.santaInvites = [];
	inbox.retroInvites = [];
}
