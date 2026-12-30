<p align="center">
  <img src="assets/brand/png/vigil-256.png" width="128" alt="Vigil: a flame rising from a V">
</p>

<h1 align="center">Vigil</h1>

<p align="center"><b>Know where your day went, and how much of it you chose.</b></p>

<p align="center">
  <a href="https://github.com/shrsv/vigil/releases/latest"><b>Download for Windows, Linux and Android</b></a>
</p>

---

## The problem

You sit down in the morning with a plan. By evening you have been busy all day and
cannot say what you did with half of it. Time trackers count which window was open,
which is not the same as knowing whether you *meant* to be there. Writing it up at
night means guessing.

## What Vigil does

Vigil asks you one small question at the end of every 15 minutes: **what did you
do?** You answer in a line, and mark whether you used that time consciously:
**Yes**, **Kind of**, or **No**.

It takes a few seconds, and you do not have to stop what you are doing to open an
app. By evening you have an honest record of the day, written while you still
remembered it.

![Quick Entry: today's slots with what you did and whether you used them consciously](docs/images/quick-entry.png)

## How a day with Vigil feels

- **A notification taps you** as each slot ends. Type your answer right in it and
  press Yes, Kind of or No. Done.
- **Missed a few?** Tap **Right Ctrl twice** from anywhere. Your day appears with
  the current slot already selected. Fill the gaps and press Esc.
- **In a meeting for an hour?** Select the four slots with Shift+arrows and fill
  them at once.
- **Working late?** All 24 hours are there to fill in. Your working hours only
  decide when Vigil asks.
- **Stepped away?** Vigil stays quiet while your screen is locked, then sends one
  summary when you return.
- **A glance at the tray** tells you whether you are caught up, and how many slots
  are waiting.
- **Look back** at any day with the calendar.
- **Take it with you.** Copy slots as a Markdown table, CSV or PNG image, or export every day
  to Excel, one sheet per day.
- **A nudge with numbers.** Notifications say how the day is going, for example
  "33% success so far today". You choose the wording from 22 variables.

![The day view in dark mode](docs/images/day-dark.png)

## Get started

### Windows

Open PowerShell and paste:

```powershell
irm https://raw.githubusercontent.com/shrsv/vigil/main/scripts/install.ps1 | iex
```

Or download `vigil-setup-windows-amd64.exe` from the
[latest release](https://github.com/shrsv/vigil/releases/latest) and run it. No
administrator rights are needed.

Then open **Settings** once to set your working hours (09:00 to 21:00 by
default), and try **Test notification**.

### Linux (new, lightly tested)

```bash
curl -fsSL https://raw.githubusercontent.com/shrsv/vigil/main/scripts/install.sh | sh
```

This puts the AppImage in `~/.local/share/vigil`, with an app menu entry and a
desktop icon. Add `-s -- --autostart` after `sh` to start Vigil at login, or
switch on **Start at login** in Settings. `-s -- --uninstall` removes it.

It needs an x86_64 desktop from Ubuntu 22.04, Debian 12 or later, and FUSE
(`sudo apt install fuse3`). Differences from Windows:

- "Tap Right Ctrl twice" needs an X11 session. On Wayland (such as Pop!_OS 24.04),
  make a keyboard shortcut in your desktop's settings that runs
  `~/.local/share/vigil/Vigil.AppImage --quick`. `Ctrl+Alt+Space` works there only
  if the desktop allows apps to have shortcuts.
- Notifications have no reply box. **Write…** opens Quick Entry on that slot,
  ready to type.
- On GNOME the tray icon needs the AppIndicator extension (Ubuntu includes it).
  Without it, open Vigil from the app menu.
- Your sign-in token is encrypted with a key in the desktop's keyring. On a desktop
  without one, it is kept in the local database, readable only by your user.

### Android (new)

On your phone, download `vigil-android-arm64.apk` from the
[latest release](https://github.com/shrsv/vigil/releases/latest) and open it.
Android asks you to allow installs from your browser first. Then allow
notifications, and check **Settings, On-time prompts**.

<img src="docs/images/android.png" width="640" alt="Vigil on Android: the day view, and a notification asking what you did, with Yes, Kind of and No buttons">

## How sync works

Sync is optional. Sign in with Google from the avatar at the top right, and your
entries and settings are the same on every device.

- **Your device comes first.** An entry is saved there before anything is sent, so
  Vigil works offline and catches up when the connection is back.
- **It is quick.** An entry is sent right after you make it, and a running Vigil
  looks for changes every minute. It also syncs when you open it from the tray,
  the shortcut or a notification.
- **On a phone**, it syncs when you open or return to Vigil, at each prompt and
  after you answer a notification. A slot you already filled on the computer does
  not prompt again, as long as the phone can reach the server.
- **You can see it.** The day view says when it last synced, how many entries are
  still waiting, or that it failed. Press that label to sync now.
- **Nothing is lost.** If two devices change the same slot, the later change wins.
  The history icon on the slot shows the other version, and **Use** brings it
  back.

```
computer  <-->  sync server (your entries, under your account)  <-->  phone
```

The built-in server is by invitation. You can also
[run your own](docs/sync.md), a small Cloudflare Worker.

## Use it with your team

Each person has their own account and their own entries. You never see each
other's.

1. Sign in from the avatar at the top right.
2. If you run the server, open **Settings, Team** and add a teammate's Google
   address.
3. They install Vigil and sign in with that address.

Removing someone signs them out at once. See [how sync works](docs/sync.md).

## DollarSlots

Optional, and off until you turn it on in **Settings → DollarSlots**. Give a slot a price
($50 unless you change it), and each day shows what you invested (Yes), what you lost (No)
and what was only Kind of, in slots and in dollars. The answer column then reads
"Consciously invested?".

Each day keeps the last price set on it, so changing the price never rewrites earlier days,
and Settings lists how it has changed. Days from before you turned DollarSlots on take the
first price. A DollarSlot is one recorded slot, even if you change the slot length later.

## Keyboard

| Key | Does |
|---|---|
| `j` / `k`, `↓` / `↑` | Next / previous slot |
| `Enter` | Write in the slot; press again to save and stay there |
| `1` `2` `3` | Yes / Kind of / No; press again to clear (`Alt`+number while writing) |
| `0` | Clear the slot: text and answer |
| `Shift` + `↓` / `↑`, or `Shift`+click | Select a range |
| `Ctrl`+click | Add or remove one slot |
| `Ctrl+A` | Select the whole day, to copy it |
| `h` / `l`, `←` / `→` | Previous / next day |
| `t` | Jump to now |
| `c` | Calendar |
| `V`, then `j` `k` | Vim-style selection; `y` copies |
| `Ctrl+C` | Copy the selected slots as a table, CSV or picture |
| `u` or `Ctrl+Z` | Undo |
| `Ctrl+R`, `Ctrl+Y` or `Ctrl+Shift+Z` | Redo |
| `?` | All shortcuts |
| `Esc` | Stop writing, then hide |

Clicking anywhere outside Quick Entry also puts it away in the tray.

## Questions

**Where is my data?**
On your computer, in `%APPDATA%\Vigil\vigil.db` (Linux: `~/.config/Vigil`). No account is needed. Entries
leave your computer only if you sign in to sync, and then only to the sync server
you chose. Vigil also fetches its own updates from GitHub.

**Why does it watch the keyboard?**
"Right Ctrl twice" needs to watch the keyboard, because Windows and Linux have no
ordinary shortcut for tapping one key. Vigil only checks for two quick taps of that key and
records nothing you type. You can change the key or switch it off in Settings.
`Ctrl+Alt+Space` also opens Quick Entry. From there, **Open Vigil** (`o`) and the
gear (`,`) take you to the full window and its settings. The code is in
[`internal/platform`](internal/platform).

**Discord shows its overlay on Vigil.**
Discord's game list has a game called "Vigil" at `Vigil\vigil.exe`, so from
version 0.0.7 the Windows app is `vigil-app.exe`. An installed copy renames
itself when it first runs the newer version.

**Windows says "Windows protected your PC".**
The installer is not code-signed yet. Choose **More info**, then **Run anyway**.

**I don't see the tray icon.**
Windows hides new icons under the `^` arrow. Drag Vigil's flame onto the taskbar
to keep it visible.

**Can I make it quieter?**
Yes. Choose the slot length (5 to 60 minutes), your working hours, the wording,
the sound and how the tray icon behaves. The tray menu can pause it for an hour.

**Is there a dark mode?**
Yes. Vigil follows your system, or choose Light or Dark under **Settings,
Appearance**.

**How do I update?**
You don't have to do anything. Vigil downloads new versions in the background and
restarts into them while its windows are closed. You can turn that off in
Settings and use **Restart to update** instead. On Android, press **Update**
when Vigil offers a new version; the first time, Android asks you to let Vigil
install apps.

**How do I remove it?**
Uninstall from Windows Settings. Your entries stay in `%APPDATA%\Vigil` until you
delete that folder.

**Can I sync between computers and phones?**
Yes. See [How sync works](#how-sync-works).

**What can the person who runs the server see?**
The app shows each person only their own entries. Whoever controls the server's
database is technically able to read what is stored in it.

**How do I delete my data?**
Settings, Data. You can delete the entries on this computer or the copy in the
cloud; each asks you to type DELETE.

**Phone?**
Android, above. There is no iPhone app.

## For developers

Go and [Wails v3](https://wails.io), with React, Tailwind and shadcn/ui.

```bash
make setup          # pinned tools (Linux or WSL)
make test
make build-windows  # bin/vigil.exe
make appimage       # dist-linux/ (needs Docker)
make installer      # dist/
```

Releasing: `make bump-patch`, write `docs/releases/vX.Y.Z.md`, `make tag-release`,
then `git push --follow-tags`. GitHub Actions builds, signs and publishes. See
[AGENTS.md](AGENTS.md). Logo sources are in [`assets/brand`](assets/brand).
