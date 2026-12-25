# Running a sync server

Sync is a Cloudflare Worker with a D1 database, in [`worker/`](../worker). Each
slot syncs on its own: the newest edit wins, and the version it replaced is kept
in the `entry_history` table.

## Once

1. Install the [`cf` CLI](https://developers.cloudflare.com/cf/) and run `cf auth login`.
2. Register a `workers.dev` subdomain in the Cloudflare dashboard (Workers & Pages),
   unless the account already has one.
3. Create the database and deploy:

   ```bash
   cd worker && npm ci && cf d1 create --name vigil && cd .. && make worker-deploy
   ```

4. In the [Google Cloud console](https://console.cloud.google.com/auth/clients),
   create an OAuth client of type **Web application** with this redirect URI:

   ```
   https://vigil.<your-subdomain>.workers.dev/auth/google/callback
   ```

   While the app is in testing, add each person as a test user.

5. Save the values in `~/.config/vigil-release/`: `google-oauth.json` as
   `{"client_id": "…", "client_secret": "…"}`, and `allowed-emails` with the
   addresses allowed to sign in (nobody else can). Then run `make secrets-apply`.

`https://vigil.<your-subdomain>.workers.dev/health` should then list `google`.

The app offers the server set as `defaultServer` in [`sync.go`](../sync.go); any
other address can be typed under **Settings, Sync**.

## Secrets

Nothing secret is in this repo. `make secrets-status` shows what exists where,
`make secrets-push` copies the local files to GitHub variables on this repo (readable by collaborators only),
`make secrets-pull` restores them on another computer with `gh` alone, and
`make secrets-apply` hands the Worker its values.

## Later

`make worker-deploy` tests, applies new migrations and deploys.

Another sign-in method is one more entry in
[`worker/src/auth/providers.ts`](../worker/src/auth/providers.ts).
