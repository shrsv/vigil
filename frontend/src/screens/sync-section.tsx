import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Vigil } from "@/lib/vigil";
import type { Status } from "../../bindings/github.com/shrsv/vigil/internal/cloud";

/** Sign-in and sync. It acts at once, independent of the settings Save button. */
export function SyncSection() {
  const [sync, setSync] = useState<Status | null>(null);
  const [server, setServer] = useState<string | null>(null);
  const [message, setMessage] = useState("");

  useEffect(() => {
    const load = () => Vigil.SyncStatus().then(setSync).catch((e) => setMessage(String(e.message ?? e)));
    load();
    return Events.On("sync", load);
  }, []);
  if (!sync) return null;

  const address = server ?? sync.server;
  const run = (action: PromiseLike<unknown>) => {
    setMessage("");
    action.then(
      () => Vigil.SyncStatus().then(setSync),
      (e) => {
        setMessage(String(e.message ?? e));
        Vigil.SyncStatus().then(setSync);
      },
    );
  };
  const signIn = () => {
    setSync({ ...sync, signingIn: true });
    run(Vigil.SignIn(address));
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Sync</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        {sync.signedIn ? (
          <>
            <p>
              Signed in as <span className="font-medium">{sync.email}</span>.{" "}
              <span className="text-muted-foreground">
                {sync.lastSync ? `Last synced ${new Date(sync.lastSync * 1000).toLocaleString()}.` : "Not synced yet."}
              </span>
            </p>
            <div className="flex gap-2">
              <Button type="button" variant="outline" onClick={() => run(Vigil.SyncNow())}>Sync now</Button>
              <Button type="button" variant="ghost" onClick={() => run(Vigil.SignOut())}>Sign out</Button>
            </div>
          </>
        ) : (
          <>
            <p className="text-muted-foreground">Sign in to keep your entries backed up and the same on every device.</p>
            <label className="grid grid-cols-[10rem_1fr] items-center gap-x-3">
              <span className="font-medium">Sync server</span>
              <Input
                type="url"
                value={address}
                placeholder="https://vigil.example.workers.dev"
                onChange={(e) => setServer(e.target.value)}
                // Enter must not submit the surrounding settings form.
                onKeyDown={(e) => e.key === "Enter" && e.preventDefault()}
              />
            </label>
            <Button type="button" variant="outline" disabled={!address || sync.signingIn} onClick={signIn}>
              {sync.signingIn ? "Waiting for your browser…" : "Sign in with Google"}
            </Button>
          </>
        )}
        {(message || sync.error) && <p className="text-destructive" role="alert">{message || sync.error}</p>}
      </CardContent>
    </Card>
  );
}
