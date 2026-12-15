import type { CapacitorConfig } from '@capacitor/cli';
import { readFileSync, writeFileSync } from 'node:fs';

// The app is a native shell around the live site: the WebView opens gamesnight.nelsul.com
// (server.url), so login, API calls, sockets and uploads work exactly as in the browser, and
// every site deploy reaches the app at once. Native code adds what a browser can't do:
// haptics, push, widgets and Live Activities (see mobile/README.md).
//
// GN_APP_URL points a dev build at a local site, e.g. http://localhost:5175 (on Android, with
// `adb reverse tcp:5175 tcp:5175` and tcp:8092 for the dev accounts service).
const url = process.env.GN_APP_URL || 'https://gamesnight.nelsul.com';
const local = url.startsWith('http://');

// The offline page is served from the app itself (capacitor://localhost, https://localhost), so it
// can't learn the site's address from its own location, and Android serves that one file and
// nothing next to it. Every sync writes it into www/ from offline.html, with the address inside.
const offline = readFileSync('offline.html', 'utf8');
const marked = /^.*\/\/ GN_SERVER_URL$/m;
if (!marked.test(offline)) throw new Error('offline.html: the GN_SERVER_URL line is missing');
// As a JS string inside <script>: "<" escaped, so no address can close the tag.
const site = JSON.stringify(url.endsWith('/') ? url : url + '/').replace(/</g, '\\u003c');
writeFileSync('www/offline.html', offline.replace(marked, `\t\t\twindow.GN_SERVER_URL = ${site};`));

const config: CapacitorConfig = {
	appId: 'com.nelsul.gamesnight',
	appName: 'Games Night',
	webDir: 'www',
	// The site's background, behind the WebView until the first paint: no white flash.
	backgroundColor: '#141414',
	server: {
		url,
		cleartext: local,
		// Shown when the site can't load (no connection): a local page with a retry button.
		errorPath: 'offline.html'
	},
	ios: { path: 'ios' },
	// The iOS floor is 26 (mobile/ios/project.yml), and Package.swift can only say ".v26" from Swift tools 6.2.
	// It sets the manifest's version: Capacitor and its plugins keep compiling as Swift 5.
	experimental: { ios: { spm: { swiftToolsVersion: '6.2' } } },
	android: { path: 'android' },
	plugins: {
		// The launch screen stays until the site has drawn its first page (app-shell.ts siteShown, or the
		// offline page): no blank dark screen between the two. If neither says so, it goes after 5 s.
		SplashScreen: { launchAutoHide: true, launchShowDuration: 5000, backgroundColor: '#141414' },
		PushNotifications: { presentationOptions: ['badge', 'sound', 'banner', 'list'] },
		// A dark UI: light status bar text. The site sets viewport-fit=cover, so Android can lay it out
		// edge to edge from the first frame.
		SystemBars: { style: 'DARK', initialViewportFitValueHint: 'cover' }
	}
};

export default config;
