import { useEffect, useState } from "react";
import { Events } from "@wailsio/runtime";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Vigil } from "@/lib/vigil";
import type { Phone as Health } from "../../bindings/github.com/shrsv/vigil";

/** Makers whose phones stop apps unless told otherwise. */
const STRICT = /xiaomi|redmi|poco|oneplus|oppo|realme|vivo|iqoo|huawei|honor/i;

const time = (ms: number) => new Date(ms).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });

/** What could keep prompts from arriving on this phone, and how to fix it. */
export function Phone() {
  const [health, setHealth] = useState<Health | null>(null);

  useEffect(() => {
    const load = () => Vigil.Phone().then(setHealth).catch(console.error);
    load();
    // Coming back from a system page is what usually changes the answers.
    return Events.On("changed", load);
  }, []);

  if (!health) return null;
  const alarms = (health.alarms ?? []).slice(-8).reverse();
  const checks = [
    { name: "notifications", label: "Notifications", ok: health.notifications, fix: "Allow" },
    { name: "alarms", label: "Exact alarms", ok: health.exactAlarms, fix: "Allow" },
    { name: "battery", label: "No battery limits", ok: health.unrestricted, fix: "Allow" },
  ];

  return (
    <Card>
      <CardHeader>
        <CardTitle>On-time prompts</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        {checks.map((c) => (
          <div key={c.name} className="flex min-h-9 items-center justify-between gap-3">
            <span>
              <span className={c.ok ? "text-emerald-600" : "text-destructive"}>{c.ok ? "✓" : "✗"}</span> {c.label}
            </span>
            {!c.ok && (
              <Button type="button" variant="outline" size="sm" onClick={() => Vigil.OpenPhoneSetting(c.name)}>
                {c.fix}
              </Button>
            )}
          </div>
        ))}
        {STRICT.test(health.maker) && (
          <div className="flex items-center justify-between gap-3">
            <span>{health.maker} phones also need Vigil allowed to start by itself.</span>
            <Button type="button" variant="outline" size="sm" onClick={() => Vigil.OpenPhoneSetting("autostart")}>
              Open
            </Button>
          </div>
        )}
        <p className="text-muted-foreground">
          {health.nextAlarm ? `Next prompt at ${time(health.nextAlarm)}.` : "No prompt is scheduled."}
        </p>
        {alarms.length > 0 && (
          <details>
            <summary className="cursor-pointer">Recent alarms</summary>
            <ul className="text-muted-foreground mt-2 space-y-1 text-xs tabular-nums">
              {alarms.map((a) => (
                <li key={a.fired}>
                  {time(a.fired)}: {a.result}
                  {a.due > 0 && a.fired - a.due > 60_000 && ` (${Math.round((a.fired - a.due) / 60_000)} min late)`}
                </li>
              ))}
            </ul>
          </details>
        )}
      </CardContent>
    </Card>
  );
}
