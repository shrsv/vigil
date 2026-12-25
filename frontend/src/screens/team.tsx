import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Vigil } from "@/lib/vigil";
import type { Members } from "../../bindings/github.com/shrsv/vigil/internal/cloud";

/** The invite list. It appears only for the server's admin. */
export function Team() {
  const [team, setTeam] = useState<Members | null>(null);
  const [email, setEmail] = useState("");
  const [removing, setRemoving] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    // Errors stay quiet here: the Sync section already reports a server that cannot be reached.
    const load = () => Vigil.Members().then(setTeam).catch(console.error);
    load();
    return Events.On("sync", load);
  }, []);
  if (!team?.admin) return null;

  const run = (action: PromiseLike<Members>, done: string) => {
    setMessage("");
    action.then(
      (next) => {
        setTeam(next);
        setRemoving("");
        setMessage(done);
      },
      (e) => setMessage(String(e.message ?? e)),
    );
  };
  const invite = () => {
    const address = email.trim();
    if (!address) return;
    run(Vigil.Invite(address), `${address} can now sign in.`);
    setEmail("");
  };
  const members = team.members ?? [];

  return (
    <Card>
      <CardHeader>
        <CardTitle>Team</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        <p className="text-muted-foreground">
          People you invite can sign in with that Google address and sync their own entries. Only you see this list.
          Send them the download link: github.com/shrsv/vigil/releases/latest
        </p>
        <div className="flex gap-2">
          <Input
            type="email"
            aria-label="Email address to invite"
            placeholder="teammate@gmail.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            onKeyDown={(e) => {
              if (e.key !== "Enter") return;
              e.preventDefault(); // not the settings form
              invite();
            }}
          />
          <Button type="button" variant="outline" disabled={!email.trim()} onClick={invite}>Invite</Button>
        </div>
        {members.length === 0 ? (
          <p className="text-muted-foreground">Nobody invited yet.</p>
        ) : (
          <ul className="divide-y rounded-lg border">
            {members.map((m) => (
              <li key={m.email} className="flex items-center gap-2 px-3 py-1.5">
                <span className="min-w-0 flex-1 truncate">{m.email}</span>
                <span className="text-muted-foreground text-xs">
                  {m.lastSeen ? `Seen ${new Date(m.lastSeen).toLocaleDateString()}` : m.joined ? "Signed out" : "Not signed in yet"}
                </span>
                {removing === m.email ? (
                  <Button type="button" size="xs" variant="destructive" onClick={() => run(Vigil.RemoveMember(m.email), `${m.email} was removed and signed out.`)}>
                    Remove
                  </Button>
                ) : (
                  <Button type="button" size="icon-xs" variant="ghost" aria-label={`Remove ${m.email}`} onClick={() => setRemoving(m.email)}>
                    <X />
                  </Button>
                )}
              </li>
            ))}
          </ul>
        )}
        {message && <p role="status">{message}</p>}
      </CardContent>
    </Card>
  );
}
