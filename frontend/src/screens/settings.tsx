import { useEffect, useState, type ReactNode } from "react";
import { Events } from "@wailsio/runtime";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { dollars, toDate, Vigil, type Status } from "@/lib/vigil";
import { loadTheme, showTheme } from "@/lib/theme";
import { SyncPanel } from "@/components/account";
import { Data } from "@/screens/data";
import { Phone } from "@/screens/phone";
import { Team } from "@/screens/team";
import { NotificationWording } from "@/screens/notification-wording";
import type { PriceChange, Settings as Values, TraySettings } from "../../bindings/github.com/shrsv/vigil/internal/domain";

const SHORTCUTS = [
  { value: "rctrl", label: "Right Ctrl twice" },
  { value: "lctrl", label: "Left Ctrl twice" },
  { value: "ctrl", label: "Either Ctrl twice" },
  { value: "shift", label: "Shift twice" },
  { value: "none", label: "Off" },
];
const LENGTHS = [5, 10, 15, 20, 30, 60].map((n) => ({ value: String(n), label: `${n} minutes` }));
const ANIMATIONS = [
  { value: "blink", label: "Blink" },
  { value: "pulse", label: "Pulse (smooth fade)" },
  { value: "still", label: "Colour change only" },
];
const THEMES = [
  { value: "system", label: "Same as the system" },
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
];
const COLORS = [
  ["idleColor", "All caught up"],
  ["pendingColor", "Slots pending"],
  ["alertColor", "New slot alert"],
] as const;

// The default notification title, and the one DollarSlots offers instead.
const TITLE = "{start}–{end}: what did you do? ({success} success so far today)";
const DOLLAR_TITLE = "{start}–{end}: what did you do? ({invested_dollars} invested, {lost_dollars} lost today)";

const PAGES = [
  ["schedule", "Schedule"],
  ["alerts", "Alerts"],
  ["general", "General"],
  ["account", "Account"],
] as const;

const toClock = (min: number) => `${String(Math.floor(min / 60)).padStart(2, "0")}:${String(min % 60).padStart(2, "0")}`;
const toMinutes = (clock: string) => {
  const [h, m] = clock.split(":").map(Number);
  return h * 60 + m;
};

const shortcutHint = (linux: boolean, failed?: boolean) => {
  if (!failed) return "Try it after saving. Ctrl+Alt+Space also works.";
  if (!linux) return "Double-tap is not available on this system. Use Ctrl+Alt+Space.";
  return "Double-tap needs an X11 session. Add a keyboard shortcut in your desktop's settings that runs ~/.local/share/vigil/Vigil.AppImage --quick. Ctrl+Alt+Space also works on some desktops.";
};

export function Settings({ status, onUnsaved }: { status: Status | null; onUnsaved: (unsaved: boolean) => void }) {
  const [values, setValues] = useState<Values | null>(null);
  const [saved, setSaved] = useState<Values | null>(null);
  const [autostart, setAutostart] = useState(false);
  const [message, setMessage] = useState("");

  const linux = status?.platform === "linux";
  // A phone has no tray, shortcut or start at login, and not yet the rest.
  const phone = status?.platform === "android";

  useEffect(() => {
    const load = () =>
      Vigil.Settings()
        .then((s) => {
          setValues(s);
          setSaved(s);
        })
        .catch((e) => setMessage(String(e)));
    load();
    // Another computer's change arrived, so the form would otherwise save stale values over it.
    const off = Events.On("settings", () => {
      load();
      setMessage("Updated from another computer.");
    });
    Vigil.Autostart().then(setAutostart).catch(() => {});
    return () => {
      off();
      loadTheme(); // drops a preview that was not saved
    };
  }, []);

  const unsaved = !!values && JSON.stringify(values) !== JSON.stringify(saved);
  useEffect(() => onUnsaved(unsaved), [unsaved]);

  if (!values) return <p className="text-muted-foreground">{message || "Loading…"}</p>;
  const set = (patch: Partial<Values>) => {
    setValues({ ...values, ...patch });
    setMessage("");
  };
  const setTray = (patch: Partial<TraySettings>) => set({ tray: { ...values.tray, ...patch } });
  const run = (action: PromiseLike<unknown>, done: string) =>
    action.then(
      () => setMessage(done),
      (e) => setMessage(String(e.message ?? e)),
    );

  const checkForUpdates = (
    <Button
      type="button"
      variant="outline"
      onClick={() => {
        setMessage("Checking…");
        Vigil.CheckForUpdate().then(
          (found) => setMessage(found ? `Version ${found} is ready.` : "You have the latest version."),
          (e) => setMessage(String(e.message ?? e)),
        );
      }}
    >
      Check for updates
    </Button>
  );

  return (
    <form
      className="mx-auto flex min-h-full max-w-xl flex-col [&>[data-slot=tabs]]:flex-1 [&>[data-slot=tabs]]:pb-4"
      onSubmit={(e) => {
        e.preventDefault();
        // Saving may add to the price history.
        run(
          Vigil.SaveSettings(values)
            .then(() => Vigil.Settings())
            .then((s) => {
              setValues(s);
              setSaved(s);
            }),
          "Saved.",
        );
      }}
    >
      <Tabs defaultValue="schedule" className="gap-3" onValueChange={() => setMessage("")}>
        <div className="bg-background sticky top-0 z-10 py-2">
          <TabsList className="w-full android:!h-11">
            {PAGES.map(([value, label]) => (
              <TabsTrigger key={value} value={value}>{label}</TabsTrigger>
            ))}
          </TabsList>
        </div>
        <TabsContent value="schedule" className="space-y-4">
        <Section title="Schedule">
          <Field label="Slot length">
            <Pick items={LENGTHS} value={String(values.slotMinutes)} onChange={(v) => set({ slotMinutes: Number(v) })} />
          </Field>
          <Field label="Day starts" hint="Notifications and pending counts cover these hours. Any slot can still be filled in.">
            <Input type="time" required value={toClock(values.dayStartMin)} onChange={(e) => set({ dayStartMin: toMinutes(e.target.value) })} />
          </Field>
          <Field label="Day ends" hint="00:00 means midnight at the end of the day.">
            <Input type="time" required value={toClock(values.dayEndMin % 1440)} onChange={(e) => set({ dayEndMin: toMinutes(e.target.value) || 1440 })} />
          </Field>
          <Field label="Daily goal" hint={values.dollarSlots ? "Yes slots you aim for each day." : "Yes slots you aim for each day. The day's percentages are out of this."}>
            <Input type="number" min={1} value={values.targetSlots} onChange={(e) => set({ targetSlots: Number(e.target.value) })} />
          </Field>
        </Section>

        <Section title="DollarSlots">
          <Field label="Use DollarSlots" hint="Shows each day as money: a Yes slot is invested, a No slot is lost.">
            <Switch
              checked={values.dollarSlots}
              onCheckedChange={(on: boolean) => {
                // Wording the user has changed is left alone.
                const [from, to] = on ? [TITLE, DOLLAR_TITLE] : [DOLLAR_TITLE, TITLE];
                set({ dollarSlots: on, notifyTitle: values.notifyTitle === from ? to : values.notifyTitle });
              }}
            />
          </Field>
          {values.dollarSlots && (
            <Field label="Dollars per slot" hint={`USD, for a ${values.slotMinutes} minute slot. A new price applies from today; earlier days keep theirs.`}>
              <Input type="number" required min={1} max={1000000} step={1} value={values.slotDollars || ""} onChange={(e) => set({ slotDollars: Math.trunc(Number(e.target.value)) })} />
            </Field>
          )}
          {values.dollarSlots && (values.priceHistory?.length ?? 0) > 1 && <PriceHistory changes={values.priceHistory ?? []} />}
        </Section>
        </TabsContent>
        <TabsContent value="alerts" className="space-y-4">
        {phone && <Phone />}

        <Section title="Notifications">
          <Field label="Show notifications">
            <Switch checked={values.notifications} onCheckedChange={(v: boolean) => set({ notifications: v })} />
          </Field>
          <Field label="Sound">
            <Switch checked={values.sound} onCheckedChange={(v: boolean) => set({ sound: v })} />
          </Field>
          {!linux && !phone && (
            <Field label="Reply box hint">
              <Input value={values.replyPlaceholder} onChange={(e) => set({ replyPlaceholder: e.target.value })} />
            </Field>
          )}
          {!phone && <NotificationWording values={values} set={set} />}
          <Button type="button" variant="outline" onClick={() => run(Vigil.TestNotification(values), "Sample sent. Its buttons record nothing.")}>
            Test notification
          </Button>
        </Section>

        {!phone && <Section title="Tray icon">
          <Field label="Animation">
            <Pick items={ANIMATIONS} value={values.tray.animation} onChange={(v) => setTray({ animation: v })} />
          </Field>
          <Field label="Speed (ms)" hint="Time per blink or pulse step. Smaller is faster.">
            <Input type="number" min={100} max={3000} step={100} value={values.tray.speedMs} onChange={(e) => setTray({ speedMs: Number(e.target.value) })} />
          </Field>
          <Field label="Lasts (seconds)" hint="0 keeps going until you open Vigil.">
            <Input type="number" min={0} max={600} value={values.tray.seconds} onChange={(e) => setTray({ seconds: Number(e.target.value) })} />
          </Field>
          {COLORS.map(([key, label]) => (
            <Field key={key} label={label}>
              <span className="flex items-center gap-2">
                <input type="color" className="h-8 w-14 cursor-pointer rounded border bg-transparent" value={values.tray[key]} onChange={(e) => setTray({ [key]: e.target.value })} />
                <code className="text-muted-foreground text-xs">{values.tray[key]}</code>
              </span>
            </Field>
          ))}
          <Field label="Show pending count" hint="The number replaces the V while slots are pending.">
            <Switch checked={values.tray.showCount} onCheckedChange={(v: boolean) => setTray({ showCount: v })} />
          </Field>
          <Button type="button" variant="outline" onClick={() => run(Vigil.TestTray(values), linux ? "Watch the tray icon." : "Watch the tray icon (it may be under the ^ arrow).")}>
            Test tray icon
          </Button>
        </Section>}
        </TabsContent>
        <TabsContent value="general" className="space-y-4">
        <Section title="Appearance">
          <Field label="Theme" hint="Shown at once. Save to keep it.">
            <Pick
              items={THEMES}
              value={values.theme}
              onChange={(v) => {
                set({ theme: v });
                showTheme(v);
              }}
            />
          </Field>
        </Section>

        {!phone && <Section title="General">
          <Field label="Quick Entry shortcut" hint={shortcutHint(linux, status?.hotkeyFailed)}>
            <Pick items={SHORTCUTS} value={values.hotkey} onChange={(v) => set({ hotkey: v })} />
          </Field>
          <Field label="Start at login">
            <Switch checked={autostart} onCheckedChange={(on: boolean) => run(Vigil.SetAutostart(on).then(() => setAutostart(on)), "")} />
          </Field>
          <Field label="Install updates" hint="Restarts into a new version while Vigil's windows are closed.">
            <Switch checked={values.autoUpdate} onCheckedChange={(v: boolean) => set({ autoUpdate: v })} />
          </Field>
          {checkForUpdates}
        </Section>}

        {phone && <Section title="Updates">{checkForUpdates}</Section>}

        <p className="text-muted-foreground text-center text-xs">Version {status?.version}</p>
        </TabsContent>
        <TabsContent value="account" className="space-y-4">
        <Section title="Sync">
          <SyncPanel />
        </Section>

        {!phone && <Team />}

        {!phone && <Data />}
        </TabsContent>
      </Tabs>

      {(unsaved || message) && (
        <div className={`sticky bottom-0 flex flex-wrap items-center gap-2 border-t py-3 ${unsaved ? "bg-accent -mx-3 px-3" : "bg-background"}`}>
          <span role="status" className="mr-auto min-w-0 text-sm font-medium">{message || "Unsaved changes"}</span>
          {unsaved && (
            <>
              <Button
                type="button"
                variant="ghost"
                onClick={() => {
                  setValues(saved);
                  setMessage("");
                  loadTheme();
                }}
              >
                Discard
              </Button>
              <Button type="submit">Save changes</Button>
            </>
          )}
        </div>
      )}
    </form>
  );
}

/** How the price of a slot has changed, newest first. */
function PriceHistory({ changes }: { changes: PriceChange[] }) {
  const date = (iso: string) => toDate(iso).toLocaleDateString([], { day: "numeric", month: "short", year: "numeric" });
  return (
    <details className="text-sm">
      <summary className="cursor-pointer font-medium">Price history</summary>
      <ul className="text-muted-foreground mt-2 space-y-1 tabular-nums">
        {changes
          .map((c, i) => (
            <li key={c.from}>
              {i === 0 ? `Before ${date(changes[1].from)}` : `From ${date(c.from)}`}: {dollars(c.dollars)}
            </li>
          ))
          .reverse()}
      </ul>
    </details>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">{children}</CardContent>
    </Card>
  );
}

function Field({ label, hint, children }: { label: string; hint?: string; children: ReactNode }) {
  return (
    <label className="grid grid-cols-[10rem_1fr] items-center gap-x-3 gap-y-1 text-sm">
      <span className="font-medium">{label}</span>
      <span>{children}</span>
      {hint && <span className="text-muted-foreground col-start-2 text-xs">{hint}</span>}
    </label>
  );
}

function Pick({ items, value, onChange }: { items: { value: string; label: string }[]; value: string; onChange: (v: string) => void }) {
  return (
    <Select items={items} value={value} onValueChange={(v) => v && onChange(v as string)}>
      <SelectTrigger className="w-full">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {items.map((i) => (
          <SelectItem key={i.value} value={i.value}>{i.label}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
