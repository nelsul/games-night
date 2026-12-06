<script lang="ts">
	// A castle: standing (towers and a flag) or fallen (broken walls and rubble).
	let { fallen = false, size = 40 }: { fallen?: boolean; size?: number } = $props();
</script>

<svg viewBox="0 0 48 48" width={size} height={size} aria-hidden="true" style="display: block">
	{#if !fallen}
		<path d="M24 4v8" stroke="#2a1d10" stroke-width="1.6" />
		<path d="M24 4l9 2.5-9 2.5z" fill="#c8453a" />
		<path d="M6 44V22h4v-4h4v4h4v-6h4v-4h4v4h4v6h4v-4h4v4h4v22z" fill="#8f8170" stroke="#2a1d10" stroke-width="2" stroke-linejoin="round" />
		<path d="M20 44v-9a4 4 0 0 1 8 0v9z" fill="#2a1d10" />
		<path d="M11 28h3M34 28h3M22 22h4" stroke="#2a1d10" stroke-width="2" stroke-linecap="round" />
	{:else}
		<path d="M6 44V30l4-3 2 4 3-6 3 5V44zM30 44V32l3-4 3 3 3-5 3 3v15z" fill="#5a5048" stroke="#2a1d10" stroke-width="2" stroke-linejoin="round" />
		<path d="M18 44l3-5 4 2 3-3 2 6z" fill="#6e6258" stroke="#2a1d10" stroke-width="1.6" stroke-linejoin="round" />
		<circle cx="15" cy="20" r="2" fill="#5a5048" opacity="0.5" />
		<circle cx="34" cy="17" r="2.5" fill="#5a5048" opacity="0.4" />
	{/if}
</svg>
