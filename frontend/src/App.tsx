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
  const [tab, setTab] = useState("day");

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

  return (
    <main className="mx-auto flex h-screen max-w-4xl flex-col">
      {status?.updateReady && (
        <div className="bg-accent m-2 flex items-center justify-between rounded-lg p-3 text-sm">
          <span>Version {status.updateReady} is ready.</span>
          <Button size="sm" onClick={() => Vigil.RestartToUpdate()}>Restart to update</Button>
        </div>
      )}
      <Tabs value={tab} onValueChange={(v) => setTab(String(v))} className="min-h-0 flex-1">
        <header className="flex items-center gap-2 px-3 pt-3">
          <img src="/logo.svg" alt="" className="size-8" />
          <span className="mr-auto text-lg font-semibold tracking-tight">Vigil</span>
          <TabsList>
            <TabsTrigger value="day">Day</TabsTrigger>
            <TabsTrigger value="settings">Settings</TabsTrigger>
          </TabsList>
          <AccountMenu />
        </header>
        <TabsContent value="day" className="flex min-h-0 flex-col">
          <DayBoard quick={false} />
        </TabsContent>
        <TabsContent value="settings" className="min-h-0 overflow-y-auto px-3">
          <Settings status={status} />
        </TabsContent>
      </Tabs>
    </main>
  );
}
