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

4. In the [Google Cloud console](https://console.cloud.google.com/apis/credentials),
   create an OAuth client of type **Web application** with this redirect URI:

   ```
   https://vigil.<your-subdomain>.workers.dev/auth/google/callback
   ```

5. Run `scripts/setup-google.sh` and paste the client ID, client secret and the
   email addresses allowed to sign in. Nobody else can.

`https://vigil.<your-subdomain>.workers.dev/health` should then list `google`.
In Vigil, open Settings, enter the address under **Sync** and sign in.

## Later

`make worker-deploy` tests, applies new migrations and deploys.

Another sign-in method is one more entry in
[`worker/src/auth/providers.ts`](../worker/src/auth/providers.ts).
