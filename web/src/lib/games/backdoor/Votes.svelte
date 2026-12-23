<script lang="ts">
	// How a PR was voted, in two groups: who approved and who asked for changes.
	import type { RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';

	let {
		votes,
		people,
		name,
		names = true,
		center = false
	}: {
		votes: Record<string, boolean>;
		people: Record<string, RoomPlayer>;
		name: (id: string) => string;
		/** Write each name; without it, a short name under each face, for a big table in a small space. */
		names?: boolean;
		center?: boolean;
	} = $props();

	const groups = $derived(
		[true, false]
			.map((yes) => ({ yes, ids: Object.keys(votes).filter((id) => votes[id] === yes) }))
			.filter((g) => g.ids.length)
	);
	// The first name, plus an initial for whoever shares it with someone else here.
	const first = (id: string) => name(id).trim().split(/\s+/)[0];
	const short = $derived.by(() => {
		const all = Object.keys(votes);
		return Object.fromEntries(
			all.map((id) => {
				const rest = name(id).trim().split(/\s+/).slice(1);
				const shared = all.some((o) => o !== id && first(o) === first(id));
				return [id, shared && rest.length ? `${first(id)} ${rest[rest.length - 1][0]}.` : first(id)];
			})
		);
	});
	const person = (id: string) => people[id] ?? { id, name: '?', avatar_url: '' };
</script>

<span class="groups" class:center>
	{#each groups as g (g.yes)}
		<span class="group" class:yes={g.yes}>
			<span class="label">{g.yes ? 'Approve' : 'Request changes'} · {g.ids.length}</span>
			<span class="who">
				{#each g.ids as id (id)}
					{#if names}
						<span class="chip"><Avatar user={person(id)} size={22} /><span class="n">{name(id)}</span></span>
					{:else}
						<span class="face" title={name(id)}><Avatar user={person(id)} size={26} /><span class="under">{short[id]}</span></span>
					{/if}
				{/each}
			</span>
		</span>
	{/each}
</span>

<style>
	.groups {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.group {
		--tone: #ffa198;
		--fill: #2a1215;
		display: flex;
		flex-direction: column;
		gap: 5px;
	}
	.group.yes {
		--tone: #8bd5a0;
		--fill: #12261e;
	}
	.center .group {
		align-items: center;
	}
	.center .who {
		justify-content: center;
	}
	.label {
		font-size: 12px;
		font-weight: 700;
		color: var(--tone);
	}
	.who {
		display: flex;
		flex-wrap: wrap;
		gap: 5px;
	}
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-width: 0;
		max-width: 100%;
		padding: 3px 9px 3px 3px;
		border-radius: 999px;
		background: var(--fill);
		color: var(--tone);
		font-size: 12px;
	}
	.n {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		max-width: 130px;
	}
	.face {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		width: 50px;
	}
	.under {
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 11px;
		line-height: 1.2;
		color: var(--tone);
	}
</style>
