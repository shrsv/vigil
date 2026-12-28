import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Vigil } from "@/lib/vigil";
import type { Variable } from "../../bindings/github.com/shrsv/vigil/internal/domain";
import type { Preview } from "../../bindings/github.com/shrsv/vigil";
import type { Settings } from "../../bindings/github.com/shrsv/vigil/internal/domain";

type Key = "notifyTitle" | "notifyBody" | "summaryTitle";

const FIELDS: { key: Key; label: string; placeholder?: string }[] = [
  { key: "notifyTitle", label: "Title" },
  { key: "notifyBody", label: "Second line", placeholder: "Optional" },
  { key: "summaryTitle", label: "Summary title" },
];

/** The notification texts, the variables they may use and what they look like now. */
export function NotificationWording({ values, set }: { values: Settings; set: (patch: Partial<Settings>) => void }) {
  const [variables, setVariables] = useState<Variable[]>([]);
  const [preview, setPreview] = useState<Preview | null>(null);
  const inputs = useRef<Partial<Record<Key, HTMLInputElement | null>>>({});
  const last = useRef<Key>("notifyTitle"); // where a clicked variable goes

  useEffect(() => {
    Vigil.Variables().then((v) => setVariables(v ?? [])).catch(console.error);
  }, []);
  useEffect(() => {
    Vigil.Preview(values).then(setPreview).catch(console.error);
  }, [values.notifyTitle, values.notifyBody, values.summaryTitle, values.slotMinutes, values.dayStartMin, values.dayEndMin, values.targetSlots, values.slotDollars]);

  const insert = (name: string) => {
    const key = last.current;
    const input = inputs.current[key];
    const text = values[key];
    const from = input?.selectionStart ?? text.length;
    const to = input?.selectionEnd ?? text.length;
    set({ [key]: `${text.slice(0, from)}{${name}}${text.slice(to)}` });
    requestAnimationFrame(() => {
      input?.focus();
      input?.setSelectionRange(from + name.length + 2, from + name.length + 2);
    });
  };

  return (
    <>
      {FIELDS.map((f) => (
        <label key={f.key} className="grid grid-cols-[10rem_1fr] items-center gap-x-3 text-sm">
          <span className="font-medium">{f.label}</span>
          <Input
            ref={(el: HTMLInputElement | null) => {
              inputs.current[f.key] = el;
            }}
            value={values[f.key]}
            placeholder={f.placeholder}
            onFocus={() => (last.current = f.key)}
            onChange={(e) => set({ [f.key]: e.target.value })}
          />
        </label>
      ))}

      <div className="space-y-1.5 text-sm">
        <p className="text-muted-foreground text-xs">Click a variable to add it to the text box you used last.</p>
        <div className="flex flex-wrap gap-1">
          {variables.map((v) => (
            <Button key={v.name} type="button" variant="outline" size="xs" title={v.help} className="font-mono" onClick={() => insert(v.name)}>
              {`{${v.name}}`}
            </Button>
          ))}
        </div>
        <details>
          <summary className="text-muted-foreground cursor-pointer text-xs">What they mean</summary>
          <dl className="mt-1 grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 text-xs">
            {variables.map((v) => (
              <div key={v.name} className="contents">
                <dt className="font-mono">{`{${v.name}}`}</dt>
                <dd className="text-muted-foreground">{v.help}</dd>
              </div>
            ))}
          </dl>
        </details>
      </div>

      {preview && (
        <div className="bg-muted/50 rounded-lg border p-3 text-sm" aria-label="Preview">
          <p className="text-muted-foreground mb-1 text-xs">With today's numbers</p>
          <p className="font-semibold">{preview.title}</p>
          {preview.body && <p>{preview.body}</p>}
          <p className="text-muted-foreground mt-2 text-xs">Summary: {preview.summary}</p>
        </div>
      )}
    </>
  );
}
