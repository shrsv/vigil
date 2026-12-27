.PHONY: setup test build-windows installer appimage apk apk-emulator worker-test worker-deploy secrets-push secrets-pull secrets-apply secrets-status bump-patch bump-minor bump-major tag-release version

export PATH := $(PATH):$(shell go env GOPATH)/bin

setup:
	./scripts/setup-dev.sh

test:
	go test ./internal/...

worker-test:
	cd worker && npm ci && npm run typecheck && npm test

# Applies new D1 migrations, then deploys. Migrations must stay compatible with
# older apps, which keep syncing.
worker-deploy: worker-test
	cd worker && id="$$(npx cf d1 list | node -e 'let d = []; try { d = JSON.parse(require("fs").readFileSync(0)) } catch {} console.log((Array.isArray(d) && d.find((x) => x.name === "vigil")?.uuid) || "")')" && \
	if [ -z "$$id" ]; then echo "error: no D1 database named vigil. Log in to the Cloudflare account that runs the server: cd worker && npx cf auth login" >&2; exit 1; fi && \
	npx cf d1 migrations apply "$$id"
	cd worker && npx cf deploy

# See scripts/secrets.sh.
secrets-push:
	./scripts/secrets.sh push
secrets-pull:
	./scripts/secrets.sh pull
secrets-apply:
	./scripts/secrets.sh apply
secrets-status:
	./scripts/secrets.sh status

# Quick local build of the Windows exe (bin/vigil.exe), no release.
build-windows:
	wails3 build GOOS=windows

# Local test installer in dist/. Needs makensis.
installer:
	./scripts/release/package.sh

# The Linux AppImage in dist-linux/. Needs Docker.
appimage:
	./scripts/release/linux-docker.sh

# The signed APK in dist/, copied to the Windows Downloads folder under WSL.
apk:
	./scripts/release/android.sh
	@d=$$(ls -d /mnt/c/Users/$$(cmd.exe /c 'echo %USERNAME%' 2>/dev/null | tr -d '\r')/Downloads 2>/dev/null) && \
		cp dist/vigil-android-arm64.apk "$$d/" && echo "copied to $$d" || true

apk-emulator:
	./scripts/release/android.sh emulator

version:
	@cat VERSION

bump-patch:
	@awk -F'[.-]' '{printf "%d.%d.%d\n", $$1, $$2, $$3+1}' VERSION > VERSION.tmp && mv VERSION.tmp VERSION && cat VERSION

bump-minor:
	@awk -F'[.-]' '{printf "%d.%d.0\n", $$1, $$2+1}' VERSION > VERSION.tmp && mv VERSION.tmp VERSION && cat VERSION

bump-major:
	@awk -F'[.-]' '{printf "%d.0.0\n", $$1+1}' VERSION > VERSION.tmp && mv VERSION.tmp VERSION && cat VERSION

# Commit VERSION and its notes, then tag. Pushing the tag publishes a release.
tag-release:
	@V=$$(cat VERSION); N=docs/releases/v$$V.md; \
	test -s $$N || { echo "error: write $$N first" >&2; exit 1; }; \
	if git status --porcelain | grep -v -e ' VERSION$$' -e " $$N$$" | grep -q .; then \
		echo "error: commit other changes first" >&2; exit 1; fi; \
	if git rev-parse -q --verify "v$$V" >/dev/null; then echo "error: v$$V already tagged" >&2; exit 1; fi; \
	git add VERSION $$N && { git diff --cached --quiet || git commit -m "Release v$$V"; } && \
	git tag -a "v$$V" -m "v$$V" && echo "tagged v$$V (now: git push --follow-tags)"
