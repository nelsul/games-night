# Games Night apps (iOS and Android)

A Capacitor 9 shell around the live site. The WebView opens https://gamesnight.nelsul.com (`server.url`), so sign-in, `/api`, sockets and uploads are the site's own, and every site deploy reaches the apps at once. Native code adds only what a browser can't do: push, haptics, widgets, the match on the lock screen (a Live Activity on iOS, a live notification on Android), shortcuts, deep links, the system share sheet, and the system browser over the app for Cotinha.

**Recent systems only: iOS 26 and Android 16**, as in Albums. Older phones use the site, which does everything the app does, so the apps use the newest system features without fallbacks.

The site finds out it runs in the app with `Capacitor.isNativePlatform()` and calls the native side only there (`web/src/lib/native.ts`, `web/src/lib/app-shell.ts`).

| Path | What |
|---|---|
| `capacitor.config.ts` | App id, `server.url` (`GN_APP_URL` overrides it), the offline page, plugin settings |
| `offline.html` | The page shown with no connection. Every sync writes it into `www/` (git-ignored) with the site's address inside |
| `www/` | What the app carries itself: `index.html` and the written `offline.html` |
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
- **Push:** `xcrun simctl push booted com.nelsul.gamesnight payload.json` with the server's shape, e.g. `{"aps": {"alert": {"title": "Banco Manaux", "body": "Sua vez no Banco Manaux!"}, "sound": "default", "thread-id": "sala-WJT2"}, "path": "/sala/WJT2"}` (the title is the game, the body the game's glance, the thread `sala-<code>`). The site has to have asked for permission first. Tapping it gives the site `pushNotificationActionPerformed` with `notification.data.path`. `simctl` can't send Live Activity pushes ("Failed to allocate UNNotificationRequest"); `AppTests` checks that the server's content-state decodes instead.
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

Push on Android needs Firebase at both ends, and isn't set up yet: a `google-services.json` in `android/app/` (git-ignored) at build time, and the project's service account as the server's `FCM_SERVICE_ACCOUNT` secret. Without the file the app runs without push; without the secret the server sends no Android pushes.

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
// Native games (iOS only; Android has no such methods, which the site reads as "no native games"):
nativeGame(options: { game: string }): Promise<{ available: boolean; version: number }>;
playNative(options: { game: string; config: object }): Promise<{ result: object }>;  // opens the stage; resolves when it closes
addListener('nativeGameEvent', fn: (e: { game: string; event: object }) => void);    // what the open stage reports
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

## Native games

A **native game** is a game whose match the app draws itself (CONTRIBUTING.md › Native games). The app knows no game by name: the site asks for one by its id, and the app looks up the class named `GNNativeGame_<id>` (`ios/App/App/NativeGames.swift`).

- **A game's folder** is `ios/App/App/Games/<id>/`. XcodeGen picks up whatever is in it; `Core/` and `Tests/` also build into `AppTests`, and `Tests/` stays out of the app (`ios/project.yml`).
- **The stage** is the game's own view controller, shown over the web view (`.overFullScreen`), which stays in the window so its socket keeps running. One stage at a time. The stage calls `finish` once, also when the person leaves early; the site gets the answer after the stage has gone.
- **`config`, events and the result** are the game's own JSON: the app passes them through unread.
- **A stage alone, with no site or server** (debug builds only):

  ```sh
  xcrun simctl launch booted com.nelsul.gamesnight -nativeGame <id> -nativeGameConfig '{"stage":3}'
  ```

  What it emits and answers goes to the log.
- **120 Hz:** `CADisableMinimumFrameDurationOnPhone` is set, so a stage can draw at the screen's full rate.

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
- **The offline page** comes from the app (`capacitor://localhost`), so it can't learn the site's address from its own location, and Android serves only that one file. `capacitor.config.ts` writes `www/offline.html` from `offline.html` on every sync, with the address in it, so "Tentar de novo" opens the site the build opens (a dev build's too).
- **The launch screen** stays until the site has drawn its first page (`siteShown` in `web/src/lib/app-shell.ts`) or the offline page shows, at most 5 s (`SplashScreen` in `capacitor.config.ts`): no blank dark screen in between.
- **Back:** a swipe from the left edge is a back, as Android's back button: an open sheet only closes (and the page under it never goes), else the site's history goes back, never from the home page. It uses the App plugin's edge gesture (`toggleEdgeGestureHandler`), turned off while a match the person plays in is on screen, so a game's drag from the edge stays the game's and a match is never left by accident.
- **Notifications** are asked for in the site's own words first (`web/src/lib/notify-ask.svelte.ts`): in a room's lobby, "Avisar quando for sua vez?", and only after "Ativar avisos" does the system ask. "Agora não" waits a month. Live Activities need no permission.
- **Links to other sites** (a creator's GitHub) open over the app in Safari's sheet (SFSafariViewController; a Custom Tab on Android), as Cotinha does: `externalLink` in `web/src/lib/app-shell.ts`.
- **The look** of the widgets and the Live Activity follows the site: `#141414`, the brand red `#E5383B`, condensed heavy type in place of Bebas Neue (`GamesNightWidgets/Theme.swift`).

<table>
  <tr>
    <td><img src="../docs/screenshots/app/ios-atalhos.jpg" alt="Spotlight: Games Night with its shortcuts Minha partida, Entrar com código and Amigo oculto" width="180"></td>
    <td><img src="../docs/screenshots/app/ios-controle.jpg" alt="Control Center with the Minha partida control at 2x1: Banco Manaux, Sua vez!, over the app's Início" width="180"></td>
    <td><img src="../docs/screenshots/app/ios-tingido.jpg" alt="A tinted dark home screen: the tinted GN icon and both widgets with outlined tags (room code, invites, SUA VEZ!), with the match in the Dynamic Island" width="180"></td>
    <td><img src="../docs/screenshots/app/ios-widgets.jpg" alt="iPhone home screen: the Partida widget (room, an invite, Banco Manaux, SUA VEZ!), the Amigo oculto widget (Faltam 12 dias) and the GN icon" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Atalhos</b><br>Spotlight, Siri, Shortcuts</td>
    <td align="center"><b>Controle</b><br>"Minha partida"</td>
    <td align="center"><b>Tela tingida</b><br>icon and widgets</td>
    <td align="center"><b>Widgets</b><br>Partida and Amigo oculto</td>
  </tr>
  <tr>
    <td><img src="../docs/screenshots/app/ios-push-sua-vez.jpg" alt="iPhone lock screen: the Sua vez no Banco Manaux notification under the match's Live Activity and the Games Night widgets" width="180"></td>
    <td><img src="../docs/screenshots/app/ios-fim-de-jogo.jpg" alt="iPhone lock screen: the Live Activity's final state, FIM DE JOGO, Boto venceu!" width="180"></td>
    <td><img src="../docs/screenshots/app/ios-perfil-graficos.jpg" alt="The app's Perfil tab: the Conquistas card and Nos jogos with Sons, Vibração and the Gráficos choice Automático / Leves / Caprichados, above the 5-tab bar" width="180"></td>
    <td><img src="../docs/screenshots/app/android-atalhos.jpg" alt="Android launcher: long-pressing the GN icon shows Entrar com código, Amigo oculto, Partida: Banco Manaux and Natal da Família" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Push</b><br>"Sua vez", as production sends it</td>
    <td align="center"><b>Fim de jogo</b><br>Stays 15 minutes</td>
    <td align="center"><b>Gráficos</b><br>A profile setting</td>
    <td align="center"><b>Android</b><br>Long-press shortcuts</td>
  </tr>
</table>

<img src="../docs/screenshots/app/ios-ilha-dinamica.jpg" alt="The match in the Dynamic Island: compact (GN, Sua vez) and expanded by a long press (Banco Manaux, SUA VEZ, Rodada 4 de 12, Vez do Boto, leader, river, cash and place)" width="372">

## The Cotinha tab

The tab bar has a **Cotinha** tab, the middle of its five ([nelsul/cotinha](https://github.com/nelsul/cotinha), the bill-splitting app that shares the nelsul.com login): the site's own page, `/cotinha`, on the web and in the apps. On the web its links open Cotinha in a new tab; in the apps:

- The page calls `GET /api/cotinha`. The hub asks Cotinha's API as the person (their session cookie, on the shared Docker network: `COTINHA_URL=http://cotinha:8080`) and keeps only what the tab shows: the balance, up to 3 payments to confirm, 6 people and 4 open cotinhas.
- Every tap opens that page of the full Cotinha (`COTINHA_PUBLIC_URL`, https://cotinha.nelsul.com by default) over the app with `@capacitor/browser`: Safari's sheet on iOS, a Custom Tab on Android. That browser has Safari's or Chrome's own login, so someone who uses Cotinha there is already in; the tab reloads when the sheet closes.
- The look is Games Night's (cards, Bebas Neue headings, the tab bar) with Cotinha's logo, wordmark, lime and orange.
- Cotinha's notifications (a new cotinha with you, a payment to confirm, yours confirmed or refused) come through the hub: Cotinha posts them to `POST /internal/cotinha/push` on the internal network with the shared accounts token, the hub queues them like its own (Android channel `cotinha`), and a tap opens `/cotinha?abrir=<page>`, which opens that page of the full Cotinha over the app.
- Locally: run Cotinha's API from its repo on :8080 (its `dev.sh`, with its `docker-compose.dev.yml`) and start this API with `COTINHA_URL=http://127.0.0.1:8080`.

<img src="../docs/screenshots/app/ios-cotinha.jpg" alt="The Cotinha tab in the iOS app: Cotinha's logo, the balance, a payment to confirm, people and open cotinhas" width="220"> <img src="../docs/screenshots/app/ios-push-cotinha.jpg" alt="iPhone lock screen: a Cotinha notification, Pagamento para conferir, Davi diz que te pagou R$ 30,00. Toque para conferir." width="220">

## TestFlight (iOS)

Follow the owner's TestFlight notes (the same steps as Albums). The commands, from `mobile/`:

```bash
# Production: no GN_APP_URL. Check: grep '"url"' ios/App/App/capacitor.config.json
# First raise CURRENT_PROJECT_VERSION in ios/project.yml: each upload needs a new build number (0.1.1 (2) is on TestFlight and 0.2.0 is 3, so the next is 4), and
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

### Done (first TestFlight build, 0.1.0 (1), December 2026)

The App IDs `com.nelsul.gamesnight` and `com.nelsul.gamesnight.widgets` with Push and Associated Domains, the App Group `group.com.nelsul.gamesnight` on both, the App Store Connect app "Games Night by Nelsul" with an internal TestFlight group, and the team's APNs key as `APNS_KEY`, `APNS_KEY_ID` and `APNS_TEAM_ID` in the repo's "production" environment: pushes, Live Activity updates and push-to-start reach iPhones in production.

### Each new build

Raise the build number, archive and upload as above, then install it from TestFlight on a real iPhone: send a push, start a match and lock the phone, add the widgets. Then lock a second iPhone signed in as another player and start a match: its Live Activity should appear by itself (push-to-start) and keep updating.

**Then tell the apps** (as in Albums and Cotinha): once the build is processed, set `ios` in `api/release.json` to its version and build, and merge (it deploys). Every older build then shows, at the top of the home page, "Tem versão nova do Games Night" with "Abrir TestFlight" (`web/src/lib/components/UpdateCard.svelte`, `checkUpdate` in `web/src/lib/native.ts`, `GET /api/app/release`): TestFlight's own address first, its web page when the phone doesn't have TestFlight. "Depois" hides it until the app opens again. To see it on the local stack, start the API with a higher build in `APP_RELEASE` (the same JSON).

### Still to do (only the owner)

- **Universal links:** the `APPLE_TEAM_ID` variable (not a secret) in the "production" environment, so `/.well-known/apple-app-site-association` serves them. Until then, `https://gamesnight.nelsul.com/…` links open the site, not the app.
- **Android pushes:** a Firebase project, its `google-services.json` in the build, and its service account as the `FCM_SERVICE_ACCOUNT` secret on the server (`android/README.md` › Push).
- **Android release key:** `keystore.properties` and its keystore, then the certificate's SHA-256 in the `ANDROID_CERT_SHA256` variable so App Links verify.

App Review note: an app that only loads a website can be refused (guideline 4.2). Internal TestFlight skips review; before the App Store, the native parts (widgets, Live Activities, push) are what make the case.
