// See https://svelte.dev/docs/kit/types#app.d.ts
declare global {
	namespace App {
		interface PageState {
			/** A tab opened from Início, which is the history entry just before (lib/tabs.ts). */
			fromHome?: boolean;
		}
	}
}

export {};
