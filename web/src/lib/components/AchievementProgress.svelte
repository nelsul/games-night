<script lang="ts">
	// How many achievements are unlocked: "3 de 10" and a gold bar.
	let { unlocked, total, label = 'Conquistas' }: { unlocked: number; total: number; label?: string } = $props();
	const pct = $derived(total ? Math.min(100, Math.round((unlocked / total) * 100)) : 0);
</script>

<div class="progress">
	<span class="count"><strong>{unlocked}</strong> de {total}</span>
	<span
		class="bar"
		role="progressbar"
		aria-label={label}
		aria-valuemin={0}
		aria-valuemax={total}
		aria-valuenow={unlocked}
		aria-valuetext="{unlocked} de {total}"
	>
		<span style="width: {pct}%"></span>
	</span>
</div>

<style>
	.progress {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.count {
		flex-shrink: 0;
		font-size: 14px;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	.count strong {
		color: var(--gold);
		font-size: 16px;
	}
	.bar {
		flex: 1;
		height: 6px;
		border-radius: 3px;
		background: var(--surface-2);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		border-radius: 3px;
		background: var(--gold);
		transition: width 0.4s ease;
	}
</style>
