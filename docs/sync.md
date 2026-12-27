# Running a sync server

Sync is a Cloudflare Worker with a D1 database, in [`worker/`](../worker). Each
slot syncs on its own: the newest edit wins, and the version it replaced is kept
in the `entry_history` table.

## Once

1. Use Node 24 or later. Log in to Cloudflare: `cd worker && npm ci && npx cf auth login`.
2. Register a `workers.dev` subdomain in the Cloudflare dashboard (Workers & Pages),
   unless the account already has one.
3. Create the database and deploy:

   ```bash
   cd worker && npx cf d1 create --name vigil && cd .. && make worker-deploy
   ```

4. In the [Google Cloud console](https://console.cloud.google.com/auth/clients),
   create an OAuth client of type **Web application** with this redirect URI:

   ```
   https://vigil.<your-subdomain>.workers.dev/auth/google/callback
   ```

   Under **Audience**, publish the app, so that invited people need not also be
   listed as test users. Vigil asks only for name, email and profile picture, which needs no review
   by Google. The server's `/` and `/privacy` pages serve as its home page and
   privacy policy.

5. Save the values in `~/.config/vigil-release/`: `google-oauth.json` as
   `{"client_id": "…", "client_secret": "…"}`, and `admin-email` with your own
   Google address. Then run `make secrets-apply`.

`https://vigil.<your-subdomain>.workers.dev/health` should then list `google`.

The app offers the server set as `defaultServer` in [`sync.go`](../sync.go); any
other address can be typed in the account menu before signing in.

## Who can sign in

The admin (`ADMIN_EMAIL`), and whoever the admin adds under **Settings, Team** in
the app. Each person has a separate set of entries. Removing someone ends their
sessions; their entries stay in the database in case they are invited again.

## When the app syncs

While signed in, entries and settings sync right after a change, every minute
while the app runs, at start, after sign-in, when a window is opened and on
**Sync now**. The phone also syncs at each prompt. `POST /v1/erase` deletes the signed-in user's entries and their history.

## Secrets

Nothing secret is in this repo. `make secrets-status` shows what exists where,
`make secrets-push` copies the local files to GitHub variables on this repo (readable by collaborators only),
`make secrets-pull` restores them on another computer with `gh` alone, and
`make secrets-apply` hands the Worker its values.

## Later

`make worker-deploy` tests, applies new migrations and deploys.

Another sign-in method is one more entry in
[`worker/src/auth/providers.ts`](../worker/src/auth/providers.ts).
