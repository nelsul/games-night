<script lang="ts">
	// The statuses on someone, as small marks with their strength.
	import Glifo from '../art/Glifo.svelte';
	import { statusDef } from '../dados';
	import type { Status } from '../types';
	let { list, size = 15, words = false, max = 99 }: { list: Status[]; size?: number; words?: boolean; /** The rest is only counted. */ max?: number } = $props();
</script>

{#if words}
	<ul>
		{#each list as s (s.id)}
			{@const d = statusDef(s.id)}
			<li>
				<span class="st" class:good={!d.bad}><Glifo nome={s.id} size={18} /></span>
				<span><b>{d.name}{s.n ? ` ${s.n}` : ''}</b> {d.text}{s.turns > 0 && s.turns < 50 ? ` Mais ${s.turns === 1 ? '1 turno' : `${s.turns} turnos`}.` : ''}</span>
			</li>
		{/each}
	</ul>
{:else if list.length}
	<span class="row">
		{#each list.slice(0, max) as s (s.id)}
			{@const d = statusDef(s.id)}
			<span class="st" class:good={!d.bad} role="img" aria-label="{d.name}{s.n ? ` ${s.n}` : ''}"><Glifo nome={s.id} {size} />{#if s.n}<i>{s.n}</i>{/if}</span>
		{/each}
		{#if list.length > max}<span class="st"><i>+{list.length - max}</i></span>{/if}
	</span>
{/if}

<style>
	.row {
		display: inline-flex;
		flex-wrap: wrap;
		gap: 2px;
	}
	.st {
		display: inline-flex;
		align-items: center;
		color: #8a3d35;
		background: #f7e1d8;
		border-radius: 4px;
		box-shadow: 0 0 0 1px rgba(32, 20, 15, 0.55);
		padding: 1px 2px;
	}
	.st.good {
		color: #2f5d47;
		background: #dcebdf;
	}
	i {
		font: 800 12.5px/1 var(--sans);
		padding-right: 2px;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 16px;
	}
	li {
		display: flex;
		gap: 8px;
		align-items: flex-start;
	}
</style>
