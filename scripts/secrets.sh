#!/usr/bin/env bash
# Vigil's secrets live in ~/.config/vigil-release. This script backs them up,
# restores them, and hands each service the ones it needs.
#
#   push     copy them to GitHub variables, and set the release signing secret
#   pull     restore them on this computer
#   apply    give the Cloudflare Worker its sign-in secrets
#   status   show what exists where (names only, never values)
#
# The backup is GitHub *variables* on the Vigil repo, because Actions secrets can
# never be read back. The public cannot read variables; collaborators can, so
# push refuses to run if anyone but the owner has access. Never print `vars.*`
# from a workflow: build logs are public.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."

DIR=${VIGIL_SECRETS_DIR:-$HOME/.config/vigil-release}
REPO=${VIGIL_REPO:-shrsv/vigil}
# local file : variable name
ITEMS=(
  updater.key:VIGIL_UPDATE_KEY
  updater.key.pub:VIGIL_UPDATE_KEY_PUB
  google-oauth.json:GOOGLE_OAUTH_JSON
  admin-email:ADMIN_EMAIL
  android.keystore.b64:VIGIL_ANDROID_KEYSTORE
  android.password:VIGIL_ANDROID_PASSWORD
)

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

need_files() {
  for item in "${ITEMS[@]}"; do
    [[ -s "$DIR/${item%:*}" ]] || { echo "missing $DIR/${item%:*} (try: make secrets-pull)" >&2; exit 1; }
  done
}

push() {
  need_files
  # Two steps, so that a failed lookup stops here instead of reading as "nobody".
  logins=$(gh api --paginate "repos/$REPO/collaborators" -q '.[].login')
  others=$(grep -vx "${REPO%/*}" <<<"$logins" || true)
  [[ -z $others ]] || { echo "others can read $REPO's variables: $others; refusing" >&2; exit 1; }
  for item in "${ITEMS[@]}"; do
    gh variable set "${item#*:}" --repo "$REPO" <"$DIR/${item%:*}"
  done
  gh secret set VIGIL_UPDATE_KEY --repo "$REPO" <"$DIR/updater.key"
  echo "backed up to $REPO variables and set its Actions secret"
}

pull() {
  # Fetch everything before touching local files, so a failure changes nothing.
  for item in "${ITEMS[@]}"; do
    gh variable get "${item#*:}" --repo "$REPO" >"$tmp/${item%:*}"
  done
  mkdir -p "$DIR"
  for item in "${ITEMS[@]}"; do
    install -m 600 "$tmp/${item%:*}" "$DIR/${item%:*}"
  done
  echo "restored to $DIR"
}

apply() {
  need_files
  node -e '
    const fs = require("fs"), dir = process.argv[1];
    const google = JSON.parse(fs.readFileSync(dir + "/google-oauth.json"));
    const admin = fs.readFileSync(dir + "/admin-email", "utf8").trim();
    process.stdout.write(`GOOGLE_CLIENT_ID=${google.client_id}\nGOOGLE_CLIENT_SECRET=${google.client_secret}\nADMIN_EMAIL=${admin}\n`);
  ' "$DIR" >"$tmp/worker.env"
  (cd worker && npx cf deploy --secrets-file "$tmp/worker.env")
}

status() {
  echo "local ($DIR):"
  for item in "${ITEMS[@]}"; do
    [[ -s "$DIR/${item%:*}" ]] && echo "  ${item%:*}" || echo "  ${item%:*}  (missing)"
  done
  echo "backup (variables on $REPO):"
  gh variable list --repo "$REPO" --json name -q '.[] | "  " + .name'
  echo "GitHub Actions ($REPO):"
  gh secret list --repo "$REPO" | awk '{print "  " $1}'
  echo "sign-in offered by the server:"
  curl -fsS https://vigil.cachedthoughts.workers.dev/health | sed 's/^/  /'
  echo
}

case ${1:-} in
  push | pull | apply | status) "$1" ;;
  *) echo "usage: $0 push|pull|apply|status" >&2; exit 2 ;;
esac
