# Games Night apps (iOS and Android)

A Capacitor 9 shell around the live site. The WebView opens https://gamesnight.nelsul.com (`server.url`), so sign-in, `/api`, sockets and uploads are the site's own, and every site deploy reaches the apps at once. Native code adds only what a browser can't do: push, haptics, widgets, the match on the lock screen (a Live Activity on iOS, a live notification on Android), shortcuts and deep links.

**Recent systems only: iOS 26 and Android 16**, as in Albums. Older phones use the site, which does everything the app does, so the apps use the newest system features without fallbacks.

The site finds out it runs in the app with `Capacitor.isNativePlatform()` and calls the native side only there (`web/src/lib/native.ts`, `web/src/lib/app-shell.ts`).

| Path | What |
|---|---|
| `capacitor.config.ts` | App id, `server.url` (`GN_APP_URL` overrides it), the offline page, plugin settings |
| `www/` | What the app carries itself: `offline.html` (no connection) and `server.js`, written by every sync (git-ignored) |
| `ios/project.yml` | The iOS project, for XcodeGen. `App.xcodeproj` is generated and not in git |
| `ios/App/App/` | The app: SwiftUI entry, `AppDelegate`, `BridgeViewController` (in `CapacitorView.swift`), `GamesNightPlugin.swift` |
| `ios/GamesNightWidgets/` | The widget extension: "Amigo oculto", "Partida", and the match's Live Activity |
| `ios/Shared/` | Compiled into the app and the extension: the widget snapshot (`WidgetData`), the Live Activity's shape (`MatchAttributes`) and the intents Siri, Spotlight and the control run (`Intents.swift`) |
| `ios/AppTests/` | Tests of the JSON contract's Swift side, the intents' pages and the started activities' token report |
| `ios/icon/render.sh` | Redraws the dark and tinted app icons from the Android icon's letters |
| `ios/App/CapApp-SPM/` | Capacitor's Swift package (Capacitor and the npm plugins). Rewritten by `cap sync`; don't edit |
| `android/` | The Android app (Gradle) |

## Run it on a simulator or emulator, against the local site

Start the local stack first (root `AGENTS.md` → Test locally first): the API, `npm run dev` in `web/` (http://localhost:5175) and the dev accounts service (8092). Then, once:

```bash
brew install xcodegen
cd mobile && npm ci
```

`GN_APP_URL` points a dev build at another site. Without it the app opens production. It is read by `capacitor.config.ts` at sync time and baked into the build, so sync again before switching.

### iOS

```bash
cd mobile/ios/App && xcodegen generate     # after pulling, or after changing ios/project.yml
cd ../.. && GN_APP_URL=http://localhost:5175 npx cap sync ios
cd ios/App && xcodebuild -project App.xcodeproj -scheme App -destination 'generic/platform=iOS Simulator' build
xcrun simctl install booted <DerivedData>/Build/Products/Debug-iphonesimulator/App.app
xcrun simctl launch booted com.nelsul.gamesnight
```

Or open `ios/App/App.xcodeproj` in Xcode and run the `App` scheme.

- **Order matters:** generate the project before `cap sync ios`. The CLI reads the deployment target from `App.xcodeproj`, and on a fresh clone the sync fails without it. Generate from `ios/App/`: `ios/App/project.yml` only includes `../project.yml`, so `App.xcodeproj` lands where Capacitor looks for it. (`xcodegen generate --project App` from `ios/` gets the `public/` folder reference wrong.)
- **Signing:** simulator builds need no team. Xcode signs them ad hoc ("Sign to Run Locally") and embeds the entitlements, so the App Group, the widgets, Live Activities with push tokens, and a push token all work in the simulator. No `CODE_SIGN_IDENTITY` override is needed.
- **Signed in on the simulator:** the site's own login (codes are in `docker compose -f accounts.dev.yml logs accounts`), or the cookie of a test person (`nelsul_session=tok-ana`). Cookies belong to the host, not the port, so a page on any `localhost` port that sets it signs the app in on `localhost:5175` too. Never log those sessions out.
- **Push:** `xcrun simctl push booted com.nelsul.gamesnight payload.json` with the server's shape, e.g. `{"aps": {"alert": {"title": "Sua vez!", "body": "Banco Manaux · sala WJT2"}, "sound": "default", "thread-id": "WJT2"}, "path": "/sala/WJT2"}`. The site has to have asked for permission first. Tapping it gives the site `pushNotificationActionPerformed` with `notification.data.path`. `simctl` can't send Live Activity pushes ("Failed to allocate UNNotificationRequest"); `AppTests` checks that the server's content-state decodes instead.
- **Deep links:** `xcrun simctl openurl booted gamesnight://sala/WJT2`. iOS asks "Open in Games Night?" when the app isn't in front. Universal links (`https://gamesnight.nelsul.com/sala/…`) need the real domain's `apple-app-site-association` and a signed build.
- **Widgets:** long-press the home screen › Edit › Add Widget › Games Night; on the lock screen, long-press › Customize › Lock Screen › the widget slots. Until the site has saved a snapshot they show their empty state; the gallery shows a sample.
- **Tests:** `xcodebuild test -project App.xcodeproj -scheme App -destination 'platform=iOS Simulator,name=<a simulator>'`.

### Android

```bash
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
adb reverse tcp:5175 tcp:5175 && adb reverse tcp:8092 tcp:8092   # the emulator's localhost is itself
cd mobile && GN_APP_URL=http://localhost:5175 npx cap sync android
cd android && ./gradlew installDebug
```

Push on Android needs Firebase: a `google-services.json` in `android/app/` (git-ignored) at build time; without it the app runs without push.

- **Floor:** Android 16 (`minSdkVersion = 36`, compile and target 37, in `android/variables.gradle`).
- **Shortcuts:** long-press the app icon: "Entrar com código" and "Amigo oculto" always, plus the current match and the next Secret Santa from the widget snapshot. They open `gamesnight://` links, like the widgets.
- **Back:** a sheet closes first, then the site's history goes back, and at the root Android plays its predictive back-to-home animation. How: `android/README.md` › Back.
- **Tests:** `cd android && ./gradlew testDebugUnitTest lintDebug`. More (widgets, shortcuts, back) in `android/README.md` › Testing.

## The native side's API

The local plugin `GamesNight`, the same on both platforms (web: `registerPlugin('GamesNight')`):

```ts
info(): Promise<{ platform: 'ios' | 'android'; version: string; build: string; push: boolean; liveActivities: boolean; sandbox: boolean }>;
setWidgetData(options: { data: WidgetData }): Promise<void>;       // saves the snapshot, refreshes every widget
startMatch(options: { room: string; gameId: string; state: MatchState }): Promise<{ started: boolean }>;
updateMatch(options: { room: string; state: MatchState }): Promise<void>;
endMatch(options: { room?: string; state?: MatchState }): Promise<void>;  // all matches without room; a final state stays 15 minutes
addListener('matchToken', fn: (e: { room: string; token: string }) => void);  // iOS: each Live Activity push token, hex
addListener('liveStartToken', fn: (e: { token: string }) => void);  // iOS: the token that starts a Live Activity by push, hex
```

The site sends the start token with the phone's push token (`POST /api/me/devices {token, platform, app, sandbox, liveStart}`).

```jsonc
// WidgetData, from GET /api/me/widget
{ "updatedAt": "2026-12-11T22:10:00Z",
  "santa": { "id": "uuid", "name": "Natal da Família", "exchangeOn": "2026-12-24", "drawn": true },  // or null
  "match": { "room": "WJT2", "game": "Banco Manaux", "gameId": "manaux", "status": "playing", "yourTurn": true, "line": "Rodada 7 de 20 · Vez de Ana" },  // or null
  "inbox": 2 }
// MatchState, public to the whole table, at most 4 KB; endsAt is unix seconds
{ "game": "Banco Manaux", "title": "Rodada 7 de 20", "status": "Vez de Ana", "yourTurn": false,
  "rows": [{ "label": "Seu saldo", "value": "R$ 1,2 mi" }], "progress": 0.35, "endsAt": 1797048000, "over": false }
```

Widgets count the days to `exchangeOn` in the phone's calendar ("Faltam 12 dias", "Falta 1 dia", "Hoje!", nothing after the day) and refresh each midnight. They drop the match 12 hours after `updatedAt` (no `updatedAt`, no limit): only the app refreshes the snapshot, and the server drops rooms idle that long too. They never show who drew whom. A tap opens `gamesnight://amigo-oculto/<id>`, `gamesnight://sala/<room>` or `gamesnight://` (the start page), and the site turns those into paths.

## Things that matter (iOS)

- **The plugin is registered by hand** in `BridgeViewController.capacitorDidLoad()`: npm plugins are found by class name from `capacitor.config.json`, a plugin in the app isn't.
- **Push tokens:** `AppDelegate` forwards the APNs token (or the error) to Capacitor's notifications, which `@capacitor/push-notifications` waits for.
- **A push tapped while the app was closed:** iOS hands the tap over during launch, before the web view and Capacitor's notification delegate exist. `AppDelegate` holds it (`LaunchNotification`) and `BridgeViewController` passes it on, so the site still gets `pushNotificationActionPerformed` and opens the push's path.
- **Sandbox or production** (`info().sandbox`) follows the signing, as in Albums: builds installed from Xcode are signed for development and get sandbox tokens, Release included; TestFlight and the App Store get production ones. The server must push to the matching APNs host.
- **Live Activities:** started with `pushType: .token`; each token goes to the site as `matchToken` (kept until a listener takes it, and sent again after a relaunch), and the site stores it with `POST /api/rooms/{code}/activity`. The server then updates the activity with the topic `com.nelsul.gamesnight.push-type.liveactivity`. A build without push still shows the activity; it just updates only while the app is open. Each start or update from the app sets a stale date (an hour on, or the timer's end if later): an activity whose `end` never arrived then drops "SUA VEZ" and the timer and asks to open the app.
- **Cancelled navigations** (a second `location.href` before the first lands) don't open the offline page: Capacitor loads `errorPath` on every failed navigation, so `BridgeViewController` puts `CancelledNavigationFilter` in front of its navigation delegate.
- **A match that begins puts itself on the lock screen** (push-to-start): the site sends the phone's start token (`liveStartToken`), and when a host starts a match, players without the room open get the match's Live Activity on an iPhone, with the notification in it, instead of a plain notification. iOS wakes the app in the background with the new activity's own push token; `StartedActivities` (started at launch, before any web view or session exists) reports it with the key that came in the activity's attributes (`POST /api/live-activities {key, token}`), and the server keeps it up to date from then on. If APNs refuses the start, the phone gets the plain notification; with Live Activities turned off the site drops the start token (`liveStart: ""`), so those phones get plain notifications too. An activity whose match ended before it could report its token (the key is gone: 404) ends itself, and one that arrives while the app already shows that room's match gives way to it.
- **Siri, Spotlight, Shortcuts and the Action button:** "Minha partida", "Entrar com código" and "Amigo oculto" (`App/App/Shortcuts.swift`, intents in `Shared/Intents.swift`). They run in the app and hand their page to the site as an opened `gamesnight://` link (`AppPages`), held until the web view exists after a launch they caused.
- **"Minha partida" control** (Control Center, the lock screen, the Action button): the same intent, labelled from the widgets' snapshot (the game, "Sua vez!"), reloaded with it.
- **Tinted and clear home screens:** the widgets mark their headings accentable, and the filled tags ("SUA VEZ", the room's code, the inbox count) become outlines there, where a fill would hide its own text. The app icon has dark and tinted variants (`ios/icon/render.sh`).
- **Apple Watch and CarPlay:** the Live Activity has a small layout (`supplementalActivityFamilies([.small])`) for the Watch's Smart Stack and CarPlay.
- **iOS 26 is the floor.** `Package.swift` (written by `cap sync`) can only say `.v26` from Swift tools 6.2, so `capacitor.config.ts` sets `experimental.ios.spm.swiftToolsVersion`; Capacitor and its plugins still compile as Swift 5.
- **The splash plugin opens `LaunchScreen.storyboard` by name:** it has to stay (it is the dark launch screen with the GN mark).
- **The offline page** comes from the app (`capacitor://localhost`), so it can't learn the site's address from its own location. `capacitor.config.ts` writes `www/server.js` on every sync.
- **The look** of the widgets and the Live Activity follows the site: `#141414`, the brand red `#E5383B`, condensed heavy type in place of Bebas Neue (`GamesNightWidgets/Theme.swift`).

<table>
  <tr>
    <td><img src="../docs/screenshots/app/ios-atalhos.jpg" alt="Spotlight: Games Night with its shortcuts Minha partida, Entrar com código and Amigo oculto" width="180"></td>
    <td><img src="../docs/screenshots/app/ios-controle.jpg" alt="Control Center with the Minha partida control" width="180"></td>
    <td><img src="../docs/screenshots/app/ios-tingido.jpg" alt="A tinted home screen: the tinted GN icon and both widgets with outlined tags" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Atalhos</b><br>Spotlight, Siri, Shortcuts</td>
    <td align="center"><b>Controle</b><br>"Minha partida"</td>
    <td align="center"><b>Tela tingida</b><br>icon and widgets</td>
  </tr>
</table>

## The Cotinha tab

The tab bar has a fifth tab, **Cotinha** ([nelsul/cotinha](https://github.com/nelsul/cotinha), the bill-splitting app that shares the nelsul.com login): the site's own page, `/cotinha`, on the web and in the apps. On the web its links open Cotinha in a new tab; in the apps:

- The page calls `GET /api/cotinha`. The hub asks Cotinha's API as the person (their session cookie, on the shared Docker network: `COTINHA_URL=http://cotinha:8080`) and keeps only what the tab shows: the balance, up to 3 payments to confirm, 6 people and 4 open cotinhas.
- Every tap opens that page of the full Cotinha (`COTINHA_PUBLIC_URL`, https://cotinha.nelsul.com by default) over the app with `@capacitor/browser`: Safari's sheet on iOS, a Custom Tab on Android. That browser has Safari's or Chrome's own login, so someone who uses Cotinha there is already in; the tab reloads when the sheet closes.
- The look is Games Night's (cards, Bebas Neue headings, the tab bar) with Cotinha's logo, wordmark, lime and orange.
- Locally: run Cotinha's API from its repo on :8080 (its `dev.sh`, with its `docker-compose.dev.yml`) and start this API with `COTINHA_URL=http://127.0.0.1:8080`.

<img src="../docs/screenshots/app/ios-cotinha.jpg" alt="The Cotinha tab in the iOS app: Cotinha's logo, the balance, a payment to confirm, people and open cotinhas" width="220">

## TestFlight (iOS)

Follow `~/dev/hostinger/TESTFLIGHT.md` (the same as Albums). The commands, from `mobile/`:

```bash
# Production: no GN_APP_URL. Check: grep '"url"' ios/App/App/capacitor.config.json
# First raise CURRENT_PROJECT_VERSION in ios/project.yml: each upload needs a new build number, and
# xcodegen copies it into App.xcodeproj (raised later, generate again).
npx cap sync ios
cd ios/App && xcodegen generate
xcodebuild archive -project App.xcodeproj -scheme App -configuration Release \
  -destination 'generic/platform=iOS' -archivePath ../build/tf/App.xcarchive \
  -allowProvisioningUpdates DEVELOPMENT_TEAM=<TEAM_ID>
xcodebuild -exportArchive -archivePath ../build/tf/App.xcarchive \
  -exportOptionsPlist ../Config/ExportOptions.plist -exportPath ../build/tf/export -allowProvisioningUpdates
codesign -d --entitlements - --xml ../build/tf/App.xcarchive/Products/Applications/App.app | plutil -p -
```

`DEVELOPMENT_TEAM` can also live in `ios/Config/Local.xcconfig` (git-ignored). Never put it in git.

### Manual steps (only the owner can do these)

1. **App IDs:** `-allowProvisioningUpdates` registers `com.nelsul.gamesnight` and `com.nelsul.gamesnight.widgets` and turns on Push. Check that **Associated Domains** is on for the app's ID.
2. **App Group:** register `group.com.nelsul.gamesnight` (Identifiers › App Groups) and tick it on **both** App IDs, then archive again (TESTFLIGHT.md › Identifiers). Without it the archive fails, and the widgets would have no data.
3. **App Store Connect:** Apps › New App: a unique name (e.g. "Games Night by Nelsul"), Portuguese (Brazil), bundle ID `com.nelsul.gamesnight`, SKU `games-night`. Then an internal TestFlight group with automatic distribution.
4. **Server:** the team's existing APNs key as `APNS_KEY`, `APNS_KEY_ID`, `APNS_TEAM_ID` in the repo's "production" environment, and `APPLE_TEAM_ID` so `/.well-known/apple-app-site-association` serves the universal links. Then deploy.
5. **Install from TestFlight** on a real iPhone: send a push, start a match and lock the phone, add the widgets. Then lock a second iPhone signed in as another player and start a match: its Live Activity should appear by itself (push-to-start), and keep updating.

App Review note: an app that only loads a website can be refused (guideline 4.2). Internal TestFlight skips review; before the App Store, the native parts (widgets, Live Activities, push) are what make the case.
