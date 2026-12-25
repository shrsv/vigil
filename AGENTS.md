# Agent instructions for Vigil

Records what you did in every slot of the day, and whether you used it
consciously. Windows desktop first; Android and Linux later.

## Layout

- `main.go`, `service.go`, `background.go`, `tray.go`: the Wails v3 app.
- `internal/`: platform-independent logic (`domain`, `store`, `scheduler`, `sync`, `icon`).
  OS-specific code goes in `internal/platform/` only. The UI calls Go services, never OS features.
- `frontend/`: React, Tailwind v4, shadcn/ui.
- `worker/`: Cloudflare Worker and D1 (sign-in and sync). Use the `cf` CLI, not wrangler.
- `assets/brand/`: logo sources. `scripts/render-brand.js` makes the PNGs.

## Commands

`make secrets-status`, `make setup`, `make test`, `make build-windows`, `make installer`, `make worker-test`, `make worker-deploy`.

## Checking UI changes

Build with `-tags server` and drive it in a headless browser. Check **both light
and dark** themes: component variants such as `dark:bg-*` can silently override state colours.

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
