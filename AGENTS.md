# Vigil

Records what you did in every slot of the day. Go + Wails v3, React + shadcn/ui.

- OS-specific code goes in `internal/platform/` only. The UI calls Go services, never OS features.
- `make test`, `make build-windows`, `make installer`.
- `VERSION` is the single source of truth. Patch bumps by default; ask before minor or major.
- Release: `make bump-patch`, write `docs/releases/vX.Y.Z.md`, `make tag-release`, `git push --follow-tags`.
  GitHub Actions builds and publishes. Every release needs hand-written notes.
- The repo is public: no keys, databases, exports or email addresses in it.
- Commits run LiveReview hooks: after `git add`, run `lrc review --agent-mode`, then `git commit` on its own.
