# morning30 apps for iPhone, iPad, Android and Mac

The apps open morning30.com and use native features available on each device.
New programs, translations and fixes reach the apps when the site is deployed.
Changes to native features require a new app build.

Shared with the site:

- `assets/app-bridge.js` — tells the site it runs inside an app, shows the
  app-only "Reminder" row in Settings and hands the chosen time to the phone.
- Settings → Delete account removes the account. The public page `/delete-account` also provides a way to request deletion after uninstalling the app.
- `/privacy` and `/support` are the privacy and support URLs for both stores.
- `/.well-known/assetlinks.json` — set `ANDROID_CERT_SHA256` as a GitHub Actions variable (see the main README).
- Finished workouts: `assets/player.js` fires `m30:workout` (start, end, program
  title, kind strength/stretch); `app-bridge.js` hands it to the phone once
  (workouts shorter than a minute are skipped), which writes it to Apple Health
  or Health Connect. The apps only write workouts and never read health data.

## The phone app (`apps/flutter`)

`apps/flutter` is the offline phone app for Android and iOS (`com.morning30.app`,
`version: 1.1.0+4`): it keeps the programs, exercises, pictures and the user's
progress on the phone, runs workouts with no network, syncs optional accounts
via `/api/app/*`, and carries over sign-in and reminders from the earlier web
wrapper builds (`apps/android` and `apps/ios`).

Its content is not written by hand: `./dev.sh app-content` exports it from
the server's Go code (`cmd/appcontent`), and the app's tests compare the
sessions it builds with the server's. See `apps/flutter/README.md`.

## Android (`apps/android`)

A Trusted Web Activity (Chrome full screen) plus a small native part:

- `LauncherActivity` opens the site with `?app=android#reminder=HH:MM`. If Chrome
  does not answer within 8 seconds (it is being updated or has hung), the launch
  is tried again, and after 8 more seconds the site opens in a Chrome tab, so
  the logo never stays on screen for good;
- `ReminderActivity` receives the time from the site
  (`intent://reminder?…#Intent;scheme=morning30;…`) and shows a native
  confirmation before setting or disabling the alarm. Enabling also requires
  notification permission. Settings then shows the saved time. The notification
  uses translations bundled with the app;
- `ReminderReceiver` shows the notification and restores it after a reboot;
- `HealthActivity` receives a finished workout
  (`intent://health?start=…&end=…&kind=…&title=…`) and writes an
  `ExerciseSessionRecord` (calisthenics or stretching) to Health Connect,
  after the person confirms the session. Health Connect asks for write
  permission the first time. Chrome opens
  `intent://` links only right after a tap, so a workout that ends on a timer
  is sent on the next tap (the done screen's button);
- `PrivacyActivity` is what Health Connect opens from "privacy policy"
  (shows https://morning30.com/privacy).

Health Connect needs `minSdk 26`, `compileSdk 36` and Android Gradle plugin
8.10+. In Play Console fill in the Health Connect declaration: the app writes
Exercise only, for workout history in the user's health app.

The [Google Play release materials](android/play/README.md) include listings,
eight phone screenshots and a feature graphic for each of the app’s 28 languages,
along with reviewer instructions and form answers.

Build (JDK 17, Android SDK):

```bash
cd apps/android
JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home ./gradlew assembleDebug   # opens http://10.0.2.2:8080 (dev server)
JAVA_HOME=/opt/homebrew/opt/openjdk@17/libexec/openjdk.jdk/Contents/Home ./gradlew bundleRelease   # opens https://morning30.com
```

Use the upload key registered for this Play app. For a first release with no registered upload key, create one and keep it outside the repository.

```bash
keytool -genkeypair -v -keystore ~/morning30-upload.jks -alias upload -keyalg RSA -keysize 2048 -validity 10000
```

then write `apps/android/keystore.properties` (ignored by git):

```
storeFile=/Users/you/morning30-upload.jks
storePassword=…
keyAlias=upload
keyPassword=…
```

Upload `app/build/outputs/bundle/release/app-release.aab` to Google Play
Console. In Play Console → App integrity → App signing, copy the SHA-256
fingerprint under **App signing key certificate** into the GitHub Actions
variable `ANDROID_CERT_SHA256`. Run Deploy again and check the public
assetlinks.json before testing the Play-installed app. Include other Play
app-signing certificates only if they sign builds still distributed to users.

## iPhone and iPad (`apps/ios`)

A UIKit app around a WKWebView (`WebViewController`):

- injects `window.morning30App = {platform: "ios", reminder}` and receives the
  reminder through `webkit.messageHandlers.morning30`;
- schedules a daily local notification (`Reminders`);
- keeps the screen on during a workout (`/day/N`, `/start`);
- shows a "No internet connection" screen with a retry button;
- opens links to other sites in Safari; plays voice cues with the silent switch on;
- writes each finished workout to Apple Health (`Health.swift`, HealthKit
  entitlement in `project.yml`, usage texts in `Info.plist` and
  `*.lproj/InfoPlist.strings`); the permission sheet asks only to write
  Workouts. Enable HealthKit for the App ID used to sign the release.

Debug builds take `MORNING30_URL` (another dev server) and
`MORNING30_TEST_WORKOUT=1` (save a 15-minute test workout at launch), e.g.
`SIMCTL_CHILD_MORNING30_URL=http://localhost:8081/ xcrun simctl launch booted com.morning30.app`.

The Xcode project is generated from `project.yml`:

```bash
cd apps/ios && xcodegen generate
```

Debug builds open `http://localhost:8080`, release builds `https://morning30.com`.
To publish, open `Morning30.xcodeproj`, choose your team in Signing &
Capabilities, then use Product → Archive and Distribute App → App Store Connect.

## Mac

The [Mac distribution guide](macos/README.md) covers the direct download for Apple silicon and Intel Macs, including Developer ID signing and Apple notarization. For Mac App Store distribution on Apple silicon, the iPhone and iPad build can also be offered from its existing App Store Connect record. [Apple’s availability settings](https://developer.apple.com/help/app-store-connect/manage-your-apps-availability/manage-availability-of-iphone-and-ipad-apps-on-macs-with-apple-silicon/)

## Store listings

- [Google Play release checklist, copy and screenshots](android/play/README.md)
- [App Store Connect release checklist, copy and screenshots](ios/app-store/README.md)
- The app and website are operated by Dannie LT UAB (UAB DANNIE LT, company code 305698163). The registered address is Kalvarijų g. 125, LT-08221 Vilnius, Lithuania.
- User support, privacy and account deletion requests go to [info@dnn.cc](mailto:info@dnn.cc).
- [Privacy policy](https://morning30.com/privacy) · [Support](https://morning30.com/support) · [Account deletion](https://morning30.com/delete-account).
- Account details, guest or account identifiers, optional fitness profiles, workouts, preferences, custom programs and coach conversations are stored on the server to provide the user's program. Check the current policy when completing both stores' privacy forms.
- The optional AI coach sends conversation and program context to OpenRouter and its configured model provider after consent. Check the live providers and their data practices before submitting privacy declarations.
- With permission, adult workouts can be written to the phone's health store. The integration reads no records. Child profiles, known ages below 18 and children's programs are excluded from workout export and cloud coaching.
