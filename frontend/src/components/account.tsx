import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { UserRound } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { SyncHelp } from "@/components/sync-help";
import { Vigil } from "@/lib/vigil";
import type { Status } from "../../bindings/github.com/shrsv/vigil/internal/cloud";

/** Sign-in and sync state, shared by the account menu and Settings. */
function useSync() {
  const [sync, setSync] = useState<Status | null>(null);
  const [message, setMessage] = useState("");

  useEffect(() => {
    const load = () => Vigil.SyncStatus().then(setSync).catch((e) => setMessage(String(e.message ?? e)));
    load();
    return Events.On("sync", load);
  }, []);

  const run = (action: PromiseLike<unknown>) => {
    setMessage("");
    const reload = () => Vigil.SyncStatus().then(setSync);
    action.then(reload, (e) => {
      setMessage(String(e.message ?? e));
      reload();
    });
  };
  return { sync, setSync, run, error: message || sync?.error };
}

function Avatar({ email, picture, className = "size-8" }: { email?: string; picture?: string; className?: string }) {
  if (email && picture) return <img src={picture} alt="" className={`shrink-0 rounded-full object-cover ${className}`} />;
  return (
    <span
      className={`flex shrink-0 items-center justify-center rounded-full font-semibold uppercase ${className} ${
        email ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground border"
      }`}
    >
      {email ? email[0] : <UserRound className="size-1/2" />}
    </span>
  );
}

/** Who is signed in, with sign-in, sync and sign-out. */
export function SyncPanel() {
  const { sync, setSync, run, error } = useSync();
  const [server, setServer] = useState<string | null>(null);
  if (!sync) return null;
  const address = server ?? sync.server;

  return (
    <div className="space-y-3 text-sm">
      {sync.signedIn ? (
        <div className="flex items-center gap-3">
          <Avatar email={sync.email} picture={sync.picture} className="size-10 text-base" />
          <div className="min-w-0">
            <p className="truncate font-medium">{sync.email}</p>
            <p className="text-muted-foreground text-xs">
              {sync.lastSync ? `Synced ${new Date(sync.lastSync * 1000).toLocaleString()}` : "Not synced yet"}
            </p>
          </div>
        </div>
      ) : (
        <p className="text-muted-foreground">Sign in to back up your entries and see the same ones on every device.</p>
      )}

      <label className="block space-y-1">
        <span className="text-muted-foreground text-xs">Sync server</span>
        <Input
          type="url"
          className="text-xs read-only:text-muted-foreground"
          readOnly={sync.signedIn}
          value={address}
          placeholder="https://vigil.example.workers.dev"
          onChange={(e) => setServer(e.target.value)}
          // Enter must not submit a surrounding settings form.
          onKeyDown={(e) => e.key === "Enter" && e.preventDefault()}
        />
      </label>

      <div className="flex gap-2">
        {sync.signedIn ? (
          <>
            <Button type="button" variant="outline" onClick={() => run(Vigil.SyncNow())}>Sync now</Button>
            <Button type="button" variant="ghost" onClick={() => run(Vigil.SignOut())}>Sign out</Button>
          </>
        ) : (
          <Button
            type="button"
            disabled={!address || sync.signingIn}
            onClick={() => {
              setSync({ ...sync, signingIn: true });
              run(Vigil.SignIn(address));
            }}
          >
            {sync.signingIn ? "Waiting for your browser…" : "Sign in with Google"}
          </Button>
        )}
      </div>
      <SyncHelp />
      {error && <p className="text-destructive" role="alert">{error}</p>}
    </div>
  );
}

/** The avatar at the top right of the window. */
export function AccountMenu() {
  const { sync } = useSync();
  const label = sync?.signedIn ? `Account: ${sync.email}` : "Sign in to sync";
  return (
    <Popover>
      <PopoverTrigger
        aria-label={label}
        title={label}
        className="focus-visible:ring-ring cursor-pointer rounded-full outline-none focus-visible:ring-2"
      >
        <Avatar email={sync?.signedIn ? sync.email : undefined} picture={sync?.picture} />
      </PopoverTrigger>
      <PopoverContent data-own-keys align="end" className="w-80 p-4">
        <SyncPanel />
      </PopoverContent>
    </Popover>
  );
}
