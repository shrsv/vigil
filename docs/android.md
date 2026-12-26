# Vigil for Android

## Context

Vigil runs on Windows and Linux. The goal is an Android app that prompts at the end of each
slot, records the answer and syncs, with updates that need no app store.

**Decided with you**
- Package ID `com.cachedthoughts.vigil` (published under your personal name).
- **Windows and Linux must not break.**
- I test on an emulator myself for most of it; you then install the APK and report back.
- Audience: you and a few invitees.
- Google verification: free **limited distribution** account (no government ID, 50 devices),
  created with browser control.
- Updates: built into Vigil from v1, from GitHub releases.
- Notification: **Yes / Kind of / No**; tapping the body opens quick entry.
- v1: prompts, answers, day view and editing, sign-in, sync, settings, self-update.
  Not in v1: export, team screen, widgets, wording editor. Phone and PC both prompt.
- Your phone class (Xiaomi/OnePlus/Oppo/Vivo) kills background apps aggressively.

**Assumed**: arm64 release APK (x86_64 only for the emulator), `minSdk` 26, `targetSdk` 36.

## Keeping desktop safe

- Android code goes in new files with an `android` build tag. Shared files change only where a
  split is needed, and desktop behaviour stays the same.
- Desktop identifiers do not change: the single-instance ID stays `com.hexmos.vigil`.
- Desktop `manifest.json`, asset names and installers stay as they are.
- Frontend changes are gated on `Status.Platform == "android"` or on narrow widths below the
  desktop minimum (420 px).
- The Worker and `/v1` API stay compatible with older apps.
- In `release.yml`, a failed Android job must not block the desktop release.
- **Gate at the end of every milestone:** `gofmt`, `go vet`, `make test`, `make worker-test`,
  `make build-windows`, `make installer`, `make appimage` with its smoke run, and server-mode
  screenshots of the desktop UI in light and dark, compared with ones taken before the work.

## Distribution facts

- Enforced since 30 Sep 2026 in Brazil, Indonesia, Singapore and Thailand; worldwide in 2027,
  no month given. It does not block installing the APK today.
- Limited account: Google account with 2-step verification and a payments profile (legal name
  and address). Each phone is authorised by QR or link.
- **Not documented:** whether self-updates work on authorised devices. Confirm on your phone.
- Fallbacks: the phone's one-time "advanced flow" (developer mode, restart, one-day wait), or
  ADB. Upgrading to the $25 full account stays possible.

Sources: developer.android.com/developer-verification, `/guides/faq`, `/guides/limited-distribution`.

## Why it is not just a recompile

Wails v3.2.0 builds an APK from `build/android/`, but:

| Problem | Fix |
|---|---|
| `android` also matches the `linux` build tag, so D-Bus, X11 and keyring code compiles in | Add `!android` tags |
| Wails' notification service has only the D-Bus version there | Do not register it; write a native layer |
| Go timers stop when Android suspends or kills the app | OS alarms, not `schedule()` |
| Go's `time.Local` is always UTC on Android | Set it from Java's `TimeZone` before anything runs |
| `Browser.OpenURL` uses `xdg-open` | `application.Android.OpenURL` |
| Updater replaces its own binary | Use it to download and verify only |
| Only one window; no tray or hotkey | Quick entry is a view in the main window |
| `os.TempDir()` is not writable | Set `TMPDIR` to the app cache dir |

## Design

**Go decides, Java is a thin shell.** A headless JNI export in the main package
(`android_native.go`, `//export`), callable when the UI is not running:
`handle(filesDir, cacheDir, timezone, event, payload) -> JSON`, returning notifications to post
or cancel and the next alarm time. It opens the same `filesDir/.config/Vigil/vigil.db`
(`store.Open` already uses WAL and a busy timeout).

**Java** (`build/android/app/src/main/java/com/wails/app/`):
- `AlarmReceiver`: one exact alarm for the next slot end (`setExactAndAllowWhileIdle`,
  `USE_EXACT_ALARM`), re-armed each time.
- `ActionReceiver`: writes Yes / Kind of / No without opening the app, then syncs.
- `SystemReceiver`: re-arm on boot, app update and time change; restart on zone change.
- `Installer`: `PackageInstaller` session for updates.
- No foreground service and no permanent notification.

**Go logic**
- `internal/scheduler`: pure functions for "next alarm time" and "what to show on alarm"
  (prompt, summary or nothing), with tests. Reuse `domain.Pending`, `domain.Covering`,
  `domain.Render`, `domain.Values`.
- On alarm, sync with a short timeout first, so a slot filled on the PC does not prompt. Each
  sync cancels notifications for slots now filled.
- Split `background.go`, `tray.go`, `service.go` and `main.go` by build tag behind a small
  "prompter" interface.

**Sign-in.** The Worker already accepts `redirect=vigil://auth` (`worker/src/auth/flow.ts`), and
Google OAuth runs on the Worker, so no Android OAuth client is needed. Split `cloud.SignIn` into
begin (save state and PKCE verifier) and finish (exchange the code); desktop keeps its loopback
listener on top of the two. Add a `vigil://auth` intent filter. If the browser refuses the
automatic redirect, the Worker shows an "Open Vigil" link. The token stays in app-private
storage with `allowBackup="false"`.

**Updates**
- Separate `manifest-android.json`, signed with the existing updater key, platform `android`.
  `wails3 updater manifest` does not recognise `.apk` and would otherwise match every platform,
  including desktop.
- Reuse `Updater.Check` and `DownloadAndInstall` (download and signature check), then pass
  `DownloadedPath()` to `Installer`. Never call `Restart`.
- The first update asks for confirmation; later ones can be silent on Android 12+, subject to
  the phone maker. Check on app open and daily (WorkManager).

**Signing.** Create the release keystore at the start, so the first APK you install can be
upgraded in place. Keep it in `~/.config/vigil-release/`, add it (base64) and its password to
`scripts/secrets.sh`, and keep an offline copy. Losing it means uninstall and reinstall.

**Build and release**
- `build.gradle`: `applicationId com.cachedthoughts.vigil` (keep `namespace com.wails.app`,
  which the JNI names depend on); version from `VERSION`; no silent debug-key release builds.
- `AndroidManifest.xml`: drop camera, location, biometric and foreground service entries.
- `release.yml`: `android` job (JDK 21, NDK r29) producing `vigil-android-arm64.apk` and its
  manifest; `publish` includes them when the job succeeds.
- `Makefile`: `make apk`, which also copies the APK to your Windows Downloads folder.

**UI** (`frontend/`): phone layout and safe areas; hide shortcut, tray and autostart settings;
back closes quick entry; `PendingOpen()` on load so a tap that cold-starts the app lands on the
right slot. Check light and dark.

**Field diagnostics**, since your feedback is the only real-phone test:
- A settings section showing notification, exact alarm and battery status, with buttons to the
  right system pages (including the maker's autostart page).
- A log of each alarm (due time, fired time, result) with "Share diagnostics". It holds no
  entry text.

## Testing on my own

- **Emulator in WSL** (headless, driven by `adb`: install, taps, screenshots, logcat). It needs
  one command from you, because sudo asks for a password:
  `sudo modprobe kvm_amd && sudo usermod -aG kvm $USER`. WSL has 7 GB RAM and may need more.
- If that fails: an emulator on Windows, driven with `adb.exe` from WSL.

| What | How |
|---|---|
| Notifications, buttons | Debug-only "fire alarm now"; open the shade, screenshot, tap; read the database |
| Doze, reboot, app swiped away | `dumpsys deviceidle force-idle`, `dumpsys alarm`, reboot; leave running for hours |
| Time zone | IST and one other zone; compare slot labels with desktop |
| Sign-in and sync | Local Worker with `adb reverse`, desktop build and emulator on one account |
| Update | Install N, publish N+1 to a local manifest, confirm upgrade and data kept |

The emulator cannot show maker-specific killing, or real Google sign-in without your login.
Those two are yours to check.

## Developer Console account

Use the **`browser-control` binary** (`/usr/bin/browser-control`, v0.8.3). It runs Playwright
code against your existing browser through its extension, so your Google sign-in is reused.

1. `browser-control doctor`, then `browser-control execute` to start the relay. You click the
   extension's toolbar button on the tab to use, and I adopt it with `session adopt`.
2. Inspect, act, verify on each page (`snapshot()`, then check the result).
3. `handoff()` for you: sign-in, 2-step verification, and the payments profile with your name
   and address. No credentials or address ever go into the code I execute (it is journaled).
4. I fill the other forms and register `com.cachedthoughts.vigil` with the key's SHA-256,
   including the proof APK upload. I stop for your yes before accepting terms or submitting.

## Milestones

1. **M0, spike:** toolchain, emulator, keystore; APK with build-tag fixes; SQLite (`modernc`),
   time zone and a bare alarm work. If SQLite fails, stop and report.
2. **M1:** day view, editing and settings in a phone layout.
3. **M2:** sign-in and sync.
4. **M3:** alarms, notifications, action buttons, quick entry, diagnostics.
5. **First APK to you** (copied to Downloads). You report prompts missed over a few days. If
   alarms are being killed, try `setAlarmClock`.
6. **M4:** self-update and CI.
7. **M5:** Developer Console account, register, authorise your phone; confirm install **and
   self-update** work; then invite others.

Releases happen only when you say. I will ask whether the first Android release is a minor bump.
