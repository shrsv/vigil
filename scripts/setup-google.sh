#!/usr/bin/env bash
# Gives the deployed Worker its Google sign-in secrets. Run it yourself: the
# values are read from your terminal and go straight to Cloudflare.
set -euo pipefail
cd "$(dirname "$0")/../worker"

read -rp "Google OAuth client ID: " id
read -rsp "Google OAuth client secret (hidden): " secret; echo
read -rp "Email addresses allowed to sign in (comma separated): " emails
[[ -n "$id" && -n "$secret" && -n "$emails" ]] || { echo "all three are needed" >&2; exit 1; }

# A private temporary file keeps the values out of the process list.
file=$(mktemp)
trap 'rm -f "$file"' EXIT
ID="$id" SECRET="$secret" EMAILS="$emails" node -e '
  const s = (text) => text.trim();
  process.stdout.write(`GOOGLE_CLIENT_ID=${s(process.env.ID)}\nGOOGLE_CLIENT_SECRET=${s(process.env.SECRET)}\nALLOWED_EMAILS=${s(process.env.EMAILS)}\n`);
' >"$file"
npx cf deploy --secrets-file "$file"
