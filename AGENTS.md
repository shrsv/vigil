# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Records what you did in every slot of the day, and whether you used it
consciously. Windows first, with a Linux AppImage and an Android app (see `docs/android.md`).

## Layout

- `main.go`, `service.go`, `background.go`, `tray.go`: the Wails v3 app.
- `internal/`: platform-independent logic (`domain`, `store`, `scheduler`, `cloud`, `export`, `icon`).
  OS-specific code goes in `internal/platform/` only. The UI calls Go services, never OS features.
- `frontend/`: React, Tailwind v4, shadcn/ui.
- `worker/`: Cloudflare Worker and D1 (sign-in and sync). Use the `cf` CLI, not wrangler.
- `*_android.go`, `bridge_android.*`, `phone.go`, `internal/mobile/`, `build/android/`: the phone app.
- `assets/brand/`: logo sources. `scripts/render-brand.js` makes the PNGs.

## Architecture

- **UI and Go.** The exported methods of `Vigil` (`service.go`, `sync.go`, `updates.go`,
  `exporting.go`) are the whole UI API. Wails generates `frontend/bindings/` from them.
  That folder and `frontend/dist` are gitignored build output.
- **Events.** Go emits `changed` (entries, settings or update state), `settings` (settings
  arrived by sync), `sync`, `open:main` and `open:quick`. Call `v.changed()` after you write entries.
  It reloads the UI and refreshes the tray.
- **Windows.** One React bundle serves both: `/` is the main window, `/?view=quick` is Quick
  Entry. Closing a window only hides it. The app stays in the tray.
- **Slots and entries.** Slots are computed from the settings and never stored. An entry keeps
  its own duration, so after a slot length change one entry can span several slots. Use
  `domain.Covering` to match them, not equal start times. Entry starts are Unix seconds.
  `updated_at` is Unix milliseconds.
- **Scheduler.** `schedule()` polls every 5 seconds and passes the wall clock to
  `scheduler.Step`, so suspend and lock are safe. Keep `time.Now().Round(0)` there and in
  `syncLoop`: it drops the monotonic reading, so time asleep counts.
- **Sync.** Local writes go to SQLite first and set `dirty`. `internal/cloud` pushes dirty rows
  and pulls by cursor. The newest `updated_at` wins for each slot. The Worker keeps the losing
  version in `entry_history`, and sends it to apps that ask (`historyAfter`). Settings sync as one JSON document with its own stamp.
- **Compatibility.** Older apps keep syncing, so D1 migrations and the `/v1` API must stay
  compatible with them. To change a settings default, extend `Settings.Upgrade`. If you add a
  setting, set it in `DefaultSettings`, because old saved copies do not have it.

## Android

- A phone cannot keep a timer running. Alarms, notification buttons and restarts each become
  one `mobile.Core.Handle` event, which returns a Plan that Java carries out. Decide in Go;
  keep Java a thin shell.
- `android` also matches the `linux` build tag: Linux-only files need `!android`.
- Back ends the screen but not the process, and Wails then calls `main` again. `alreadyRunning`
  stops the second run; without it the app exits.
- A page without window focus gets no focus events, and cannot open the keyboard itself.
- `make apk` builds the signed release (and copies it to Windows Downloads); `make apk-emulator`
  builds the test one. The emulator build uses a patched Go (see `scripts/release/android.sh`):
  never ship it. x86_64 builds do not start, because of SQLite's system calls.
- Test on the Windows emulator (AVD `vigil`, `-no-window`), driven with Windows `adb.exe`.
  `dumpsys deviceidle force-idle` checks prompts in Doze. It is slow: allow 30 s for a start.
- Updates: a release carries `manifest-android.json`. The phone downloads and checks the APK
  itself (`internal/update`; the Wails updater cannot write on Android) and `VigilInstaller`
  installs it. CI builds the APK only if the `VIGIL_ANDROID_*` Actions secrets exist.

## Commands

`make secrets-status`, `make setup`, `make test`, `make build-windows`, `make installer`, `make worker-test`, `make worker-deploy`.

`make test` covers `internal/` only. The root package embeds `frontend/dist`, so `go vet .`
and `go build .` fail until a frontend build exists.

```bash
go test ./internal/domain -run TestAllSlots        # one Go test
cd worker && node --test --test-name-pattern='<name>' test/*.test.ts   # one Worker test
gofmt -l *.go internal && go vet . ./internal/...  # the release workflow requires both clean
wails3 task run:server                             # bindings, frontend, then the server build
```

The Worker needs Node 24 or later. `versions.env` pins Node and Wails, `go.mod` pins Go.

## Checking UI changes

Build with `-tags server` (`wails3 task run:server`) and drive it in a headless browser.
It opens the real database in `~/.config/Vigil`, so set `XDG_CONFIG_HOME` to a scratch folder.
Check **both light and dark** themes: component variants such as `dark:bg-*` can silently override state colours.

## Code review (lrc / LiveReview)

This repo has LiveReview git hooks. By default `git commit` opens a **blocking
browser review** that would hang an agent session.

- Default for non-trivial changes: `git add`, then `lrc review --agent-mode`.
  Fix anything real (`--force` reruns on the same tree; one or two passes is
  enough). A completed review writes an attestation, so the next commit proceeds.
- Only when the user asks to skip, or for docs-only changes: `lrc review --staged --skip`.
- Manual approval, when the user asks: `lrc review --staged --vouch`.

Run `git commit` as its own command, not chained onto another. The attestation
is tied to the exact staged tree, so re-staging (including `--amend`) needs a new
review. If a review fails, no attestation is written; do not leave a plain commit
waiting on the browser. If the backend is reported not ready, run the `lrc`
plugin's `scripts/ensure-lrc.sh`.

## Versions and releases

`VERSION` is the single source of truth (plain semver, no `v`).

- **Release only when the user says to.** To try a change, run `make installer`
  and copy `dist/vigil-setup-windows-amd64.exe` to the Windows Downloads folder.
- **Default to a patch bump** for fixes and small features.
- **Ask before a minor or major bump.**
- `make bump-patch`, write the notes, `make tag-release`, `git push --follow-tags`.
- Only a `v*` tag starts a build. Pushing to `main` runs nothing.
- Watch the run (`gh run watch`); a release is not done until it is published.

### Write a real release description every time

`docs/releases/vX.Y.Z.md` becomes the GitHub release page and the in-app update
notes. Write 3 to 6 bullets for a user: what is new or fixed, and anything they
need to know (breaking changes, new steps, known issues). Not a commit list.

## Public repo

No keys, databases, exports or email addresses in it. Secrets live in
`~/.config/vigil-release/`; `make secrets-status|push|pull|apply` manages them
(`scripts/secrets.sh`). The sync server is `vigil.cachedthoughts.workers.dev`.
Only its admin (`ADMIN_EMAIL`) can invite people; the Google app is published.
