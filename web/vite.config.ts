import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [sveltekit()],
	build: {
		rollupOptions: {
			// @threlte/core's <T> builds a Proxy over all of three.js at import time, which keeps
			// every three.js class in the 3D boards' lazy chunk. No board uses <T>, so treating that
			// one file as side-effect free lets the unused classes drop (217 → 164 KB gzipped).
			treeshake: { moduleSideEffects: (id) => !id.includes('@threlte/core/dist/components/T/T.js') }
		}
	},
	server: {
		port: 5175,
		strictPort: true,
		proxy: { '/api': { target: 'http://127.0.0.1:8090', ws: true } }
	}
});
