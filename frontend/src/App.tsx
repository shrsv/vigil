import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { AccountMenu } from "@/components/account";
import { DayBoard } from "@/components/day-board";
import { Settings } from "@/screens/settings";
import { useStatus, Vigil } from "@/lib/vigil";

export default function App() {
  if (new URLSearchParams(location.search).get("view") === "quick") {
    return (
      <main className="flex h-screen flex-col border">
        <DayBoard quick />
      </main>
    );
  }
  return <Main />;
}

function Main() {
  const status = useStatus();
  const [updateProblem, setUpdateProblem] = useState("");
  const [tab, setTab] = useState("day");
  // Settings stays around once opened, so that a look at the day loses no edits.
  const [visited, setVisited] = useState(false);
  const [unsaved, setUnsaved] = useState(false);
  useEffect(() => {
    if (tab === "settings") setVisited(true);
  }, [tab]);
  const phone = status?.platform === "android";
  const entry = usePhoneQuickEntry(phone);

  useEffect(() => Events.On("open:main", (e) => setTab([e.data].flat()[0] === "settings" ? "settings" : "day")), []);
  // The day board handles Esc itself; this covers the settings tab.
  useEffect(() => {
    if (tab !== "settings") return;
    const esc = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !document.querySelector('[data-slot="select-content"], [data-own-keys]')) Vigil.HideWindow(false);
    };
    window.addEventListener("keydown", esc, true);
    return () => window.removeEventListener("keydown", esc, true);
  }, [tab]);

  if (entry !== null) {
    return (
      <main className="flex h-dvh flex-col">
        <DayBoard quick startAt={entry} />
      </main>
    );
  }
  return (
    <main className="mx-auto flex h-dvh max-w-4xl flex-col">
      {status?.updateReady && (
        <div className="bg-accent m-2 flex items-center justify-between rounded-lg p-3 text-sm">
          <span role="status">{updateProblem || `Version ${status.updateReady} is ready.`}</span>
          <Button size="sm" onClick={() => Vigil.RestartToUpdate().then(() => setUpdateProblem(""), (e) => setUpdateProblem(String(e.message ?? e).replace(/^.*returned an error: /, "")))}>
            {status.platform === "android" ? "Update" : "Restart to update"}
          </Button>
        </div>
      )}
      <Tabs value={tab} onValueChange={(v) => setTab(String(v))} className="min-h-0 flex-1">
        <header className="flex items-center gap-2 px-3 pt-3">
          <img src="/logo.svg" alt="" className="size-8" />
          <span className="mr-auto text-lg font-semibold tracking-tight">Vigil</span>
          <TabsList>
            <TabsTrigger value="day">Day</TabsTrigger>
            <TabsTrigger value="settings">
              Settings
              {unsaved && <span className="size-2 rounded-full bg-amber-500" role="img" aria-label="unsaved changes" />}
            </TabsTrigger>
          </TabsList>
          <AccountMenu />
        </header>
        <TabsContent value="day" className="flex min-h-0 flex-col">
          <DayBoard quick={false} />
        </TabsContent>
        <TabsContent value="settings" keepMounted={visited} className="min-h-0 overflow-y-auto px-3">
          <Settings status={status} onUnsaved={setUnsaved} />
        </TabsContent>
      </Tabs>
    </main>
  );
}

/**
 * A phone has one window, so Quick Entry is a view over it: the slot to show it
 * on, or null. Going back closes it.
 */
function usePhoneQuickEntry(phone: boolean) {
  const [entry, setEntry] = useState<number | null>(null);
  useEffect(() => {
    document.documentElement.dataset.platform = phone ? "android" : "";
    if (!phone) return;
    // The system bars around the page take its theme.
    const root = document.documentElement;
    const bars = () => Vigil.SetBars(root.classList.contains("dark"));
    bars();
    const themed = new MutationObserver(bars);
    themed.observe(root, { attributeFilter: ["class"] });
    // Quick Entry is for typing, so the keyboard comes with its first field.
    // Watched for rather than listened to: a page that the phone has not yet
    // given focus reports none, as when a notification is starting the app.
    let watch = 0;
    const openKeyboard = () => {
      let tries = 0;
      clearInterval(watch);
      watch = window.setInterval(() => {
        const typing = document.activeElement?.matches("input, textarea");
        if (typing) Vigil.ShowKeyboard();
        if (typing || ++tries > 50) clearInterval(watch);
      }, 100);
    };
    const show = (start: number) => {
      openKeyboard();
      if (history.state !== "quick") history.pushState("quick", "");
      setEntry((open) => open ?? start);
    };
    // A tap on a notification may have started the app.
    Vigil.PendingOpen().then((start) => start >= 0 && show(start));
    const closed = () => {
      clearInterval(watch);
      setEntry(null);
    };
    window.addEventListener("popstate", closed);
    const offs = [
      Events.On("open:quick", (e) => show(Number([e.data].flat()[0]) || 0)),
      Events.On("close:quick", () => history.state === "quick" && history.back()),
    ];
    return () => {
      themed.disconnect();
      clearInterval(watch);
      window.removeEventListener("popstate", closed);
      offs.forEach((off) => off());
    };
  }, [phone]);
  return entry;
}
