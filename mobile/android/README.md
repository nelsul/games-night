# Games Night for Android

The Capacitor shell's Android app. Its WebView opens the site (`server.url` in `mobile/capacitor.config.ts`), so login, the API, sockets and uploads are the site's own. The native code adds what the site can't do in a browser:

- **`GamesNight` plugin** (`GamesNightPlugin.kt`): the same JS API as the iOS one.
  - `info`
  - `setWidgetData`
  - `startMatch` / `updateMatch` / `endMatch`
- **Live match** (`LiveMatch.kt`): an Android 16 Live Update, meaning a promoted ongoing notification.
  - It has a `ProgressStyle` bar, a turn timer and a "Sua vez" chip in the status bar.
- **Widgets**: "Amigo oculto" (`SantaWidget.kt`) and "Partida" (`MatchWidget.kt`), both classic `AppWidgetProvider` + `RemoteViews`. They draw from the snapshot in `Widgets.kt`. The picker shows previews the app generates from sample data (`WidgetPreviews.kt`).
- **Launcher shortcuts** (`Shortcuts.kt`, `res/xml/shortcuts.xml`): long-press the icon.
- **Predictive back** (`PredictiveBack.kt`, `res/raw/predictive_back.js`): Android's back-to-home animation where the site has nothing to go back to.
- **Deep links**: https://gamesnight.nelsul.com/{convite,sala,amigo-oculto}/… (App Links, `autoVerify`) and `gamesnight://`. The App plugin hands both to the web as `appUrlOpen`.
- **Push**: `@capacitor/push-notifications` (FCM). The app creates the notification channels at start (`Notifications.kt`).

Text people read is pt-BR. Code and docs are English.

**Android 16 is the floor** (`minSdkVersion = 36`, compile and target 37, in `variables.gradle`), as in Albums: older phones use the site. Code checks versions only to tell 16.0 (36) from 16 QPR2 (36.1), e.g. for `setRequestPromotedOngoing`.

## Build and run

```sh
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
cd mobile
GN_APP_URL=http://localhost:5175 npx cap sync android   # or no GN_APP_URL for the live site
cd android && ./gradlew assembleDebug testDebugUnitTest lintDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
adb reverse tcp:5175 tcp:5175 && adb reverse tcp:8092 tcp:8092   # the emulator reaches the Mac's dev servers
```

- `GN_APP_URL=http://…` makes the Capacitor CLI allow cleartext: it adds `network_security_config.xml` and the manifest reference.
- A sync without it removes both. **Sync without `GN_APP_URL` before committing**, so the committed manifest doesn't allow plain HTTP.
- Release: `./gradlew assembleRelease` (minified). It is signed with `keystore.properties` when that file exists, otherwise with this Mac's debug key, as Albums does. See **Release** below.
- Lint writes text, HTML and XML reports but no SARIF (`app/build.gradle`): its SARIF writer crashes on a warning it repeats inside the generated `capacitor.build.gradle`.

`keystore.properties` and the keystore are git-ignored:

```properties
storeFile=games-night-release.jks
storePassword=…
keyAlias=games-night
keyPassword=…
```

The App Links only verify when the server's `ANDROID_CERT_SHA256` lists the certificate the APK is signed with. To print it:

```sh
apksigner verify --print-certs app/build/outputs/apk/release/app-release.apk
```

## Release

No store: people install the APK, and the app tells them when a newer one exists (as in Albums and Cotinha). `GET /api/app/release` (`api/release.json`) names the newest build, and an older app shows "Tem versão nova do Games Night" at the top of the home page with "Baixar", which hands the APK's address to the browser; opened, it installs over the one there (the same signing key, or Android refuses it). "Depois" hides it until the app opens again.

Games Night has no bucket: the API serves the APK from `APPS_DIR` (`/app/apps`), a Docker volume (`apps` in `docker-compose.yml`) that deploys leave alone.

1. Raise `versionCode` and `versionName` in `app/build.gradle`, sync without `GN_APP_URL`, and `./gradlew assembleRelease`.
2. Put the APK in the volume from the server, with the API's `put-app`:

   ```bash
   V=0.1.0   # the version built
   cp app/build/outputs/apk/release/app-release.apk /tmp/GamesNight-$V-android.apk
   scp /tmp/GamesNight-$V-android.apk <server>:/tmp/
   ssh <server> "cd ~/apps/games-night && docker compose run --rm --no-deps -v /tmp/GamesNight-$V-android.apk:/tmp/GamesNight-$V-android.apk:ro app /app/games-night put-app /tmp/GamesNight-$V-android.apk && rm /tmp/GamesNight-$V-android.apk"
   curl -s -o /dev/null -w '%{http_code} %{size_download}\n' https://gamesnight.nelsul.com/api/app/android/GamesNight-$V-android.apk   # 200 and its size
   ```

3. Set `android` in `api/release.json` to that version, build and `https://gamesnight.nelsul.com/api/app/android/GamesNight-<version>-android.apk`, and merge (it deploys).

To see the notice on the local stack, start the API with a higher build in `APP_RELEASE` (the same JSON).

## Push (Firebase)

Not set up yet: Android pushes are off in production (iOS pushes are on).

1. Create a Firebase project and add the Android app `com.nelsul.gamesnight`.
2. Put its `google-services.json` in `mobile/android/app/` (git-ignored).
3. The Google services plugin applies itself when that file exists (`app/build.gradle`), and `info().push` turns true.
4. On the server: the project's service account JSON (Firebase console › Project settings › Service accounts › Generate new private key) as the `FCM_SERVICE_ACCOUNT` secret in the repo's "production" environment, then deploy. Without it the server sends no Android pushes (`api/push.go`).

Without the file, Firebase never starts:

- `info().push` is false, and the web doesn't register.
- If something calls `PushNotifications.register()` anyway, `PushWithoutFirebase` answers with a `registrationError`. The stock plugin would crash the app there.

Channels, by the ids the server's FCM messages name:

| Channel id | Name | Importance | Used for |
|---|---|---|---|
| `jogo` | Partidas | high | Your turn, a match starting |
| `convites` | Convites e amigo oculto | default | Invites; also FCM's default channel |
| `cotinha` | Cotinha | default | Cotinha's news: a cotinha with you, a payment to confirm, yours confirmed or refused |
| `partida-ao-vivo` | Partida ao vivo | low | The live match |

The small icon is `drawable/ic_notification`, the GN in one color.

## Behavior worth knowing

**Live match**
- It needs the notification permission (iOS shows Live Activities without asking), and `startMatch` never asks for it: without it, it returns `started: false`. The site asks in its own words first, in a room's lobby ("Avisar quando for sua vez?", `web/src/lib/notify-ask.svelte.ts`), and only after "Ativar avisos" does the system ask, through the push plugin. Never over a match's board.
- On my turn the title starts with "Sua vez" ("Sua vez · Rodada 9 de 20"), and the status bar chip says it too.
- A game without a glance on the server (no `games.Glancer`) has nothing to follow but "Partida em andamento": that view stays a plain ongoing notification ("Sala WJT2"), not promoted to the chip or the top of the lock screen.
- A match the host stops (back to the lobby) just goes; one that ends shows its final state.
- Android 16.0 gets the promotion request through the notification extra; `setRequestPromotedOngoing` only exists from 16 QPR2 (36.1).
- Swiping the live match away ends it, as on iOS. Later `updateMatch` calls for that room stay quiet until the next `startMatch`.
- `endMatch` with a state shows that final state for 30 minutes. The notification is no longer ongoing then, so it can be swiped away.
- On Android it only updates while the app runs. Live Activity pushes are iOS only.

**Widgets**
- Days left come from `exchangeOn` and today's date at draw time: "Faltam N dias", "Falta 1 dia", "Hoje!", and nothing after the day.
- `WidgetClock` redraws them just after local midnight, using a non-waking alarm with a 10-minute window. It also redraws when the clock or the time zone changes.
- A match snapshot older than 12 hours isn't shown: the app hasn't been opened to say whether the match is over.
- Tapping opens `gamesnight://amigo-oculto/<id>`, `gamesnight://sala/<room>`, or `gamesnight://` (the home page).
- The picker's previews are generated (`setWidgetPreview`): the widgets' own drawing code with sample data ("Natal da turma", "Faltam 12 dias"; "Banco Manaux", "Rodada 7 de 20", "Sua vez"). The system allows about two calls an hour per widget and drops generated previews when the app is updated, so the app publishes them once per installed build (version code and install time, in prefs) and tries again on the next start if refused. The layouts' sample texts (`previewLayout`) are the fallback.

**Shortcuts**
- Static, in `res/xml/shortcuts.xml`: "Entrar com código" (`/codigo`) and "Amigo oculto" (`/amigo-oculto`).
- Dynamic, rebuilt with the widgets (each `setWidgetData`, app start, midnight): "Partida: <game>" (`/sala/<room>`; "Sala: <game>" in the lobby) while there is a fresh match, and the next Secret Santa by name (`/amigo-oculto/<id>`) until its exchange day. `Shortcuts.plan` decides them; the empty snapshot of a sign-out removes both. Unchanged plans aren't published again, since background changes count against a daily limit.
- Each opens `gamesnight://<path>` in `MainActivity`, as the widgets do, with the shortcut's id as an extra so `MainActivity` can call `reportShortcutUsed`.
- Android starts static shortcuts with `CLEAR_TASK`, so one opened while the app runs reloads the site, then opens the page. Dynamic ones reach the running app (`appUrlOpen`) without a reload.

**Back**
- The App plugin's back callback hands every back to the site (`web/src/lib/app-shell.ts`: with a sheet open, only close it, never leaving the page under it; else `history.back()` unless on the home page, else minimize). While it is on, Android can't preview the gesture.
- So `PredictiveBack` keeps it on only while the site would stay: an open sheet (`[aria-modal="true"], dialog[open], [role="dialog"], [role="alertdialog"]` on screen, as `web/src/lib/sheets.ts`), or WebView history to go back to away from `/`. `res/raw/predictive_back.js` runs at the start of every page and reports the sheet, the home page and each new history entry as `gnBack` messages; `WebView.canGoBack()` is read natively, since it is the value the site gets. Chromium skips history entries added without a user gesture (a deep link's `goto`), so the Navigation API's `canGoBack` can't stand in for it.
- The rest of the time Android takes the back: the back-to-home animation, and the app goes to the background.
- `adb logcat -s GamesNight` shows each change ("back handled by the site: …").

**In the background**
- Going to the background closes the site's sockets, so the server sees the person as away ("sua vez" pushes). Android also pauses the app under its own sheets: the share sheet, a permission prompt, the browser sheet. Then the sockets stay open up to 30 s (`paused` in `web/src/lib/app-shell.ts`), so the lobby doesn't show "Reconectando…" behind the share sheet.

## Testing

- Unit tests: `./gradlew testDebugUnitTest` (countdown, dates, deep links, stale matches, the shortcuts' plan, the live match's texts).
- Debug builds can pin a widget without the picker:
  `adb shell am start -n com.nelsul.gamesnight/.PinWidgetActivity --es widget santa` (or `match`).
- The WebView is inspectable in debug builds, through chrome://inspect or the DevTools protocol:
  `adb forward tcp:9333 localabstract:webview_devtools_remote_$(adb shell pidof com.nelsul.gamesnight)`.
  From there, `Capacitor.nativePromise('GamesNight', 'info', {})` calls the plugin.
- Deep link test:
  `adb shell am start -a android.intent.action.VIEW -d "gamesnight://sala/WJT2" com.nelsul.gamesnight`.
- Shortcuts: `adb shell dumpsys shortcut` (search for the package) lists them; long-press the icon in the app drawer (`adb shell input keyevent 284` opens it). Without a signed-in site, `Capacitor.nativePromise('GamesNight', 'setWidgetData', {data: …})` from DevTools saves a snapshot.
- Back: hold an edge swipe halfway to see the preview, e.g. `adb shell "input motionevent DOWN 2 1300; input motionevent MOVE 320 1310"`, take a screenshot, then `input motionevent UP 360 1310`.

## Icon

The launcher icon is the site's `web/static/favicon.svg`, split into adaptive layers:

- the letters in `icon/foreground.svg`;
- the dark gradient in `icon/background.svg`;
- a one-color vector for themed icons in `drawable/ic_launcher_monochrome.xml`.

`icon/render.sh` redraws the PNGs at every density with headless Chrome.
