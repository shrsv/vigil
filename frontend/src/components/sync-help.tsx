import { Info } from "lucide-react";

const TOPICS: [string, string][] = [
  ["When it syncs", "Only while you are signed in: once per slot length (every 15 minutes by default), when Vigil starts and right after signing in."],
  ["Sync now", "Use it to see another computer's changes at once, or to send yours before switching computers or shutting down."],
  ["Offline", "Everything is saved on this computer first and sent at a later sync."],
  [
    "Two edits to one slot",
    "The later edit wins, and replaces the whole slot: text and answer together. The version it replaced is kept on the server, though Vigil cannot show it yet. Clearing a slot counts as an edit.",
  ],
  ["Signing in", "Entries on this computer and on the server are merged, slot by slot, by the same rule."],
  [
    "Signing out",
    "Entries stay on this computer and on the server, and nothing more is sent. This computer's entries only ever sync with the account they belong to. A sign-in unused for 180 days expires.",
  ],
  [
    "Deleting",
    "Settings, Data can delete this computer's entries or the cloud copy; neither touches the other. Uninstalling keeps your entries.",
  ],
  ["Settings", "They sync too, latest change wins. A computer that signs in takes the account's settings. Starting at login is set per computer."],
];

export function SyncHelp() {
  return (
    <details className="group">
      <summary className="text-muted-foreground hover:text-foreground flex cursor-pointer list-none items-center gap-1.5 text-xs">
        <Info className="size-3.5" />
        How sync works
      </summary>
      <dl className="mt-2 max-h-56 space-y-2 overflow-y-auto pr-1 text-xs">
        {TOPICS.map(([topic, text]) => (
          <div key={topic}>
            <dt className="font-semibold">{topic}</dt>
            <dd className="text-muted-foreground">{text}</dd>
          </div>
        ))}
      </dl>
    </details>
  );
}
