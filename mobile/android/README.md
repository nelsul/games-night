# Games Night for Android

The Capacitor shell's Android app. Its WebView opens the site (`server.url` in `mobile/capacitor.config.ts`), so login, the API, sockets and uploads are the site's own. The native code adds what the site can't do in a browser:

- **`GamesNight` plugin** (`GamesNightPlugin.kt`): the same JS API as the iOS one.
  - `info`
  - `setWidgetData`
  - `startMatch` / `updateMatch` / `endMatch`
- **Live match** (`LiveMatch.kt`): an Android 16 Live Update, meaning a promoted ongoing notification.
  - It has a `ProgressStyle` bar, a turn timer and a "Sua vez" chip in the status bar.
  - Before Android 16 it is a plain ongoing notification.
- **Widgets**: "Amigo oculto" (`SantaWidget.kt`) and "Partida" (`MatchWidget.kt`), both classic `AppWidgetProvider` + `RemoteViews`. They draw from the snapshot in `Widgets.kt`.
- **Deep links**: https://gamesnight.nelsul.com/{convite,sala,amigo-oculto}/… (App Links, `autoVerify`) and `gamesnight://`. The App plugin hands both to the web as `appUrlOpen`.
- **Push**: `@capacitor/push-notifications` (FCM). The app creates the notification channels at start (`Notifications.kt`).

Text people read is pt-BR. Code and docs are English.

## Build and run

```sh
export JAVA_HOME="/Applications/Android Studio.app/Contents/jbr/Contents/Home"
cd mobile
GN_APP_URL=http://localhost:5173 npx cap sync android   # or no GN_APP_URL for the live site
cd android && ./gradlew assembleDebug testDebugUnitTest
adb install -r app/build/outputs/apk/debug/app-debug.apk
adb reverse tcp:5173 tcp:5173 && adb reverse tcp:8092 tcp:8092   # the emulator reaches the Mac's dev servers
```

- `GN_APP_URL=http://…` makes the Capacitor CLI allow cleartext: it adds `network_security_config.xml` and the manifest reference.
- A sync without it removes both. **Sync without `GN_APP_URL` before committing**, so the committed manifest doesn't allow plain HTTP.
- Release: `./gradlew assembleRelease` (minified). It is signed with `keystore.properties` when that file exists, otherwise with this Mac's debug key, as Albums does.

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

## Push (Firebase)

1. Create a Firebase project and add the Android app `com.nelsul.gamesnight`.
2. Put its `google-services.json` in `mobile/android/app/` (git-ignored).
3. The Google services plugin applies itself when that file exists (`app/build.gradle`), and `info().push` turns true.

Without the file, Firebase never starts:

- `info().push` is false, and the web doesn't register.
- If something calls `PushNotifications.register()` anyway, `PushWithoutFirebase` answers with a `registrationError`. The stock plugin would crash the app there.

Channels, by the ids the server's FCM messages name:

| Channel id | Name | Importance | Used for |
|---|---|---|---|
| `jogo` | Partidas | high | Your turn, a match starting |
| `convites` | Convites e amigo oculto | default | Invites; also FCM's default channel |
| `partida-ao-vivo` | Partida ao vivo | low | The live match |

The small icon is `drawable/ic_notification`, the GN in one color.

## Behavior worth knowing

**Live match**
- `startMatch` asks for the notification permission the first time (Android 13+), since iOS shows Live Activities without asking. After a refusal it returns `started: false`.
- Swiping the live match away ends it, as on iOS. Later `updateMatch` calls for that room stay quiet until the next `startMatch`.
- `endMatch` with a state shows that final state for 30 minutes. The notification is no longer ongoing then, so it can be swiped away.
- On Android it only updates while the app runs. Live Activity pushes are iOS only.

**Widgets**
- Days left come from `exchangeOn` and today's date at draw time: "Faltam N dias", "Falta 1 dia", "Hoje!", and nothing after the day.
- `WidgetClock` redraws them just after local midnight, using a non-waking alarm with a 10-minute window. It also redraws when the clock or the time zone changes.
- A match snapshot older than 12 hours isn't shown: the app hasn't been opened to say whether the match is over.
- Tapping opens `gamesnight://amigo-oculto/<id>`, `gamesnight://sala/<room>`, or `gamesnight://` (the home page).

## Testing

- Unit tests: `./gradlew testDebugUnitTest` (countdown, dates, deep links, stale matches).
- Debug builds can pin a widget without the picker:
  `adb shell am start -n com.nelsul.gamesnight/.PinWidgetActivity --es widget santa` (or `match`).
- The WebView is inspectable in debug builds, through chrome://inspect or the DevTools protocol:
  `adb forward tcp:9333 localabstract:webview_devtools_remote_$(adb shell pidof com.nelsul.gamesnight)`.
  From there, `Capacitor.nativePromise('GamesNight', 'info', {})` calls the plugin.
- Deep link test:
  `adb shell am start -a android.intent.action.VIEW -d "gamesnight://sala/WJT2" com.nelsul.gamesnight`.

## Icon

The launcher icon is the site's `web/static/favicon.svg`, split into adaptive layers:

- the letters in `icon/foreground.svg`;
- the dark gradient in `icon/background.svg`;
- a one-color vector for themed icons in `drawable/ic_launcher_monochrome.xml`.

`icon/render.sh` redraws the PNGs at every density with headless Chrome.
