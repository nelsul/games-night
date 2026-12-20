<script lang="ts">
	// Stroke icons used across the hub. Decorative unless a label is given.
	type Name =
		| 'home'
		| 'rooms'
		| 'search'
		| 'play'
		| 'plus'
		| 'back'
		| 'close'
		| 'qr'
		| 'share'
		| 'download'
		| 'book'
		| 'logout'
		| 'camera'
		| 'check'
		| 'door'
		| 'friends'
		| 'userplus'
		| 'trash'
		| 'rotate'
		| 'flip'
		| 'chat'
		| 'send'
		| 'sound'
		| 'mute'
		| 'smile'
		| 'bug'
		| 'bulb'
		| 'mask'
		| 'inbox'
		| 'next'
		| 'gift'
		| 'image'
		| 'video'
		| 'edit'
		| 'eye'
		| 'eyeoff'
		| 'calendar'
		| 'arrow'
		| 'trophy'
		| 'medal'
		| 'wrench'
		| 'lock'
		| 'star'
		| 'chart';
	let { name, size = 24, label }: { name: Name; size?: number; label?: string } = $props();
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill={name === 'play' || name === 'home' ? 'currentColor' : 'none'}
	stroke={name === 'play' || name === 'home' ? 'none' : 'currentColor'}
	stroke-width="2"
	stroke-linecap="round"
	stroke-linejoin="round"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
>
	{#if name === 'home'}<path d="M3 11l9-8 9 8v10h-6v-6H9v6H3z" />
	{:else if name === 'rooms'}<circle cx="9" cy="8" r="3.5" /><path d="M2.5 20c0-3.6 2.9-6 6.5-6s6.5 2.4 6.5 6" /><circle cx="17" cy="9" r="2.5" /><path d="M17 14c2.8 0 4.5 2 4.5 5" />
	{:else if name === 'search'}<circle cx="11" cy="11" r="7" /><path d="M20 20l-3.5-3.5" />
	{:else if name === 'play'}<path d="M7 4l13 8-13 8z" />
	{:else if name === 'plus'}<path d="M12 5v14M5 12h14" />
	{:else if name === 'back'}<path d="M15 18l-6-6 6-6" />
	{:else if name === 'close'}<path d="M6 6l12 12M18 6L6 18" />
	{:else if name === 'qr'}<rect x="3" y="3" width="7" height="7" /><rect x="14" y="3" width="7" height="7" /><rect x="3" y="14" width="7" height="7" /><path d="M14 14h3v3h-3zM18 18h3v3" />
	{:else if name === 'share'}<path d="M4 12v7a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-7M16 6l-4-4-4 4M12 2v13" />
	{:else if name === 'download'}<path d="M12 3v12M7 10l5 5 5-5M5 20h14" />
	{:else if name === 'book'}<path d="M4 19V5a2 2 0 0 1 2-2h12v16H6a2 2 0 0 0-2 2zM8 7h6" />
	{:else if name === 'logout'}<path d="M15 4h3a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-3M10 17l-5-5 5-5M5 12h11" />
	{:else if name === 'camera'}<path d="M4 8h3l2-3h6l2 3h3v11H4z" /><circle cx="12" cy="13" r="3.5" />
	{:else if name === 'check'}<path d="M5 12l5 5L20 7" />
	{:else if name === 'friends'}<circle cx="12" cy="8" r="4" /><path d="M4 21c0-4.4 3.6-7 8-7s8 2.6 8 7" />
	{:else if name === 'userplus'}<circle cx="10" cy="8" r="4" /><path d="M3 21c0-4 3.1-7 7-7 1.8 0 3.4.6 4.6 1.6M19 14v6M16 17h6" />
	{:else if name === 'trash'}<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3" />
	{:else if name === 'rotate'}<path d="M20 11a8 8 0 1 0-2.3 5.7M20 4v7h-7" />
	{:else if name === 'flip'}<path d="M12 3v18M8 7l-5 10h5zM16 7l5 10h-5z" />
	{:else if name === 'chat'}<path d="M4 5h16v11H9l-5 4z" />
	{:else if name === 'send'}<path d="M4 12l16-8-6 16-3-7z" />
	{:else if name === 'sound'}<path d="M4 9h4l5-4v14l-5-4H4zM16 9a4 4 0 0 1 0 6M18.5 6.5a7.5 7.5 0 0 1 0 11" />
	{:else if name === 'mute'}<path d="M4 9h4l5-4v14l-5-4H4zM16 9l5 6M21 9l-5 6" />
	{:else if name === 'smile'}<circle cx="12" cy="12" r="9" /><path d="M8 14c1 1.5 2.4 2.2 4 2.2s3-.7 4-2.2M9 9.5h.01M15 9.5h.01" />
	{:else if name === 'bug'}<path d="M8 8a4 4 0 0 1 8 0M7 9h10v5a5 5 0 0 1-10 0zM12 11v8M3 13h4M17 13h4M4 7l3 2M20 7l-3 2M4 20l3-3M20 20l-3-3" />
	{:else if name === 'bulb'}<path d="M9 18h6M10 21h4M12 3a6 6 0 0 0-4 10.5c.7.7 1 1.5 1 2.5h6c0-1 .3-1.8 1-2.5A6 6 0 0 0 12 3z" />
	{:else if name === 'mask'}<path d="M3 7c3-1.5 6-1.5 9 0 3-1.5 6-1.5 9 0v4c0 4-3 7-6 7-1.5 0-2.3-1-3-2-.7 1-1.5 2-3 2-3 0-6-3-6-7z" /><path d="M7 11h2M15 11h2" />
	{:else if name === 'inbox'}<path d="M3 13l3-8h12l3 8v6H3zM3 13h5l1 2h6l1-2h5" />
	{:else if name === 'next'}<path d="M9 18l6-6-6-6" />
	{:else if name === 'door'}<path d="M6 21V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v17M3 21h18M14 12h.01" />
	{:else if name === 'gift'}<rect x="3" y="8" width="18" height="4" rx="1" /><path d="M5 12v9h14v-9M12 8v13M12 8C10.5 4.5 7 3.5 7 5.6 7 7.2 9.5 8 12 8zM12 8c1.5-3.5 5-4.5 5-2.4C17 7.2 14.5 8 12 8z" />
	{:else if name === 'image'}<rect x="3" y="4" width="18" height="16" rx="2" /><circle cx="9" cy="10" r="2" /><path d="M21 16l-5-5-9 9" />
	{:else if name === 'video'}<rect x="3" y="6" width="13" height="12" rx="2" /><path d="M16 10l5-3v10l-5-3z" />
	{:else if name === 'edit'}<path d="M4 20h4L19 9l-4-4L4 16zM13 7l4 4" />
	{:else if name === 'eye'}<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" />
	{:else if name === 'eyeoff'}<path d="M3 3l18 18M10.6 5.1A10 10 0 0 1 12 5c6.5 0 10 7 10 7a17 17 0 0 1-3.2 4.1M6.6 6.6C3.9 8.4 2 12 2 12s3.5 7 10 7a9.7 9.7 0 0 0 5.4-1.6M9.9 9.9a3 3 0 0 0 4.2 4.2" />
	{:else if name === 'calendar'}<rect x="3" y="5" width="18" height="16" rx="2" /><path d="M3 10h18M8 3v4M16 3v4" />
	{:else if name === 'arrow'}<path d="M4 12h15M13 6l6 6-6 6" />
	{:else if name === 'trophy'}<path d="M7 4h10v5a5 5 0 0 1-10 0zM7 6H4v1a3 3 0 0 0 3 3M17 6h3v1a3 3 0 0 1-3 3M12 14v4M8 21h8l-1-3H9z" />
	{:else if name === 'medal'}<circle cx="12" cy="15" r="6" /><path d="M8 10.6L6 3h4l2 6M16 10.6L18 3h-4l-2 6M11 13.5l1-1v5" />
	{:else if name === 'wrench'}<path d="M14.7 6.3a4 4 0 0 0 5 5L21 10a6 6 0 0 1-7.6 7.6L7 21a2.1 2.1 0 0 1-3-3l6.4-6.4A6 6 0 0 1 18 4l-1.3 1.3a4 4 0 0 0-2 1z" />
	{:else if name === 'lock'}<rect x="5" y="11" width="14" height="10" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3M12 15v2" />
	{:else if name === 'chart'}<path d="M3 21h18M6 21v-8M11 21V5M16 21v-11M21 21v-5" />
	{:else if name === 'star'}<path d="M12 3l2.7 5.6 6.1.8-4.5 4.2 1.1 6-5.4-3-5.4 3 1.1-6L3.2 9.4l6.1-.8z" />
	{/if}
</svg>
