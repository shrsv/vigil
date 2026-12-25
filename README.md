<p align="center">
  <img src="assets/brand/png/vigil-256.png" width="128" alt="Vigil: a flame rising from a V">
</p>

<h1 align="center">Vigil</h1>

<p align="center"><b>Know where your day went, and how much of it you chose.</b></p>

<p align="center">
  <a href="https://github.com/shrsv/vigil/releases/latest"><b>Download for Windows</b></a>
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
- **Stepped away?** Vigil stays quiet while your screen is locked, then sends one
  summary when you return.
- **A glance at the tray** tells you whether you are caught up, and how many slots
  are waiting.
- **Look back** at any day with the calendar.

![The day view in dark mode](docs/images/day-dark.png)

## Get started

Open PowerShell and paste:

```powershell
irm https://raw.githubusercontent.com/shrsv/vigil/main/scripts/install.ps1 | iex
```

Or download `vigil-setup-windows-amd64.exe` from the
[latest release](https://github.com/shrsv/vigil/releases/latest) and run it. No
administrator rights are needed.

Then open **Settings** once to set your working hours (09:00 to 21:00 by
default), and try **Test notification**.

## Keyboard

| Key | Does |
|---|---|
| `j` / `k`, `↓` / `↑` | Next / previous slot |
| `Enter` | Write in the slot; press again to save and move down |
| `1` `2` `3` | Yes / Kind of / No; press again to clear (`Alt`+number while writing) |
| `Shift` + `↓` / `↑` | Select several slots |
| `h` / `l`, `←` / `→` | Previous / next day |
| `t` | Jump to now |
| `c` | Calendar |
| `?` | All shortcuts |
| `Esc` | Stop writing, then hide |

## Questions

**Where is my data?**
On your computer, in `%APPDATA%\Vigil\vigil.db`. No account is needed. Entries
leave your computer only if you sign in to sync, and then only to the sync server
you chose. Vigil also fetches its own updates from GitHub.

**Why does it watch the keyboard?**
"Right Ctrl twice" needs a keyboard hook, because Windows has no ordinary
shortcut for tapping one key. Vigil only checks for two quick taps of that key and
records nothing you type. You can change the key or switch it off in Settings.
`Ctrl+Alt+Space` also opens Quick Entry. The code is in
[`internal/platform`](internal/platform).

**Windows says "Windows protected your PC".**
The installer is not code-signed yet. Choose **More info**, then **Run anyway**.

**I don't see the tray icon.**
Windows hides new icons under the `^` arrow. Drag Vigil's flame onto the taskbar
to keep it visible.

**Can I make it quieter?**
Yes. Choose the slot length (5 to 60 minutes), your working hours, the wording,
the sound and how the tray icon behaves. The tray menu can pause it for an hour.

**How do I update?**
You don't have to do anything. Vigil downloads new versions in the background and
restarts into them while its windows are closed. You can turn that off in
Settings and use **Restart to update** instead.

**How do I remove it?**
Uninstall from Windows Settings. Your entries stay in `%APPDATA%\Vigil` until you
delete that folder.

**Can I sync between computers?**
Yes, with Google sign-in and a Vigil sync server. It is a small Cloudflare Worker
you can [run yourself](docs/sync.md). Enter its address under Settings, Sync.

**Phone? Linux?**
Not yet. Android is next, then Linux.

## For developers

Go and [Wails v3](https://wails.io), with React, Tailwind and shadcn/ui.

```bash
make setup          # pinned tools (Linux or WSL)
make test
make build-windows  # bin/vigil.exe
make installer      # dist/
```

Releasing: `make bump-patch`, write `docs/releases/vX.Y.Z.md`, `make tag-release`,
then `git push --follow-tags`. GitHub Actions builds, signs and publishes. See
[AGENTS.md](AGENTS.md). Logo sources are in [`assets/brand`](assets/brand).
