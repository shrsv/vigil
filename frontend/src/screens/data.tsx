import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Vigil } from "@/lib/vigil";

const WORD = "DELETE";

const DELETIONS = {
  local: {
    button: "Delete data on this computer…",
    explain: "Removes every entry on this computer and signs you out. Settings are kept. Synced entries stay in the cloud and come back if you sign in again; unsynced ones are gone for good.",
    done: "Entries on this computer were deleted.",
    run: (word: string) => Vigil.DeleteData(word),
  },
  cloud: {
    button: "Delete data in the cloud…",
    explain: "Removes every entry and old version on the sync server. This computer keeps its entries and only sends the ones you change afterwards. Other computers keep theirs too, and would upload them again if they sign in again.",
    done: "Your data in the cloud was deleted.",
    run: (word: string) => Vigil.DeleteCloudData(word),
  },
};

type Where = keyof typeof DELETIONS;

/** Export and deletion of entries. */
export function Data() {
  const [asking, setAsking] = useState<Where | null>(null);
  const [typed, setTyped] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [signedIn, setSignedIn] = useState(false);

  useEffect(() => {
    const load = () => Vigil.SyncStatus().then((s) => setSignedIn(s.signedIn)).catch(console.error);
    load();
    return Events.On("sync", load);
  }, []);

  const ask = (where: Where | null) => {
    setAsking(where);
    setTyped("");
    setMessage("");
  };
  const fail = (e: any) => setMessage(String(e.message ?? e));
  const erase = () => {
    if (!asking || typed !== WORD || busy) return;
    const deletion = DELETIONS[asking];
    setBusy(true);
    deletion
      .run(typed)
      .then(() => {
        ask(null);
        setMessage(deletion.done);
      }, fail)
      .finally(() => setBusy(false));
  };
  const save = (format: string) => {
    setMessage("");
    Vigil.Export(format).then((path) => path && setMessage(`Saved to ${path}`), fail);
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle>Data</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        <p className="text-muted-foreground">Export every recorded day, with one sheet or file per day.</p>
        <div className="flex gap-2">
          <Button type="button" variant="outline" onClick={() => save("xlsx")}>Export to Excel</Button>
          <Button type="button" variant="outline" onClick={() => save("zip")}>Export CSV files (zip)</Button>
        </div>

        <hr />

        {asking ? (
          <div className="border-destructive/40 space-y-3 rounded-lg border p-3">
            <p>{DELETIONS[asking].explain}</p>
            <label className="block space-y-1">
              <span>
                Type <b>{WORD}</b> to confirm.
              </span>
              <Input
                autoFocus
                autoComplete="off"
                spellCheck={false}
                value={typed}
                onChange={(e) => setTyped(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key !== "Enter") return;
                  e.preventDefault(); // not the settings form
                  erase();
                }}
              />
            </label>
            <div className="flex gap-2">
              <Button type="button" variant="destructive" disabled={typed !== WORD || busy} onClick={erase}>
                {asking === "cloud" ? "Delete cloud data" : "Delete data"}
              </Button>
              <Button type="button" variant="ghost" onClick={() => ask(null)}>Cancel</Button>
            </div>
          </div>
        ) : (
          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" variant="destructive" onClick={() => ask("local")}>{DELETIONS.local.button}</Button>
            <Button type="button" variant="destructive" disabled={!signedIn} onClick={() => ask("cloud")}>
              {DELETIONS.cloud.button}
            </Button>
            {!signedIn && <span className="text-muted-foreground text-xs">Sign in to delete cloud data.</span>}
          </div>
        )}
        {message && <p role="status" className="break-all">{message}</p>}
      </CardContent>
    </Card>
  );
}
