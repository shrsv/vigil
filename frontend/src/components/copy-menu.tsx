import { useEffect, useRef, useState } from "react";
import { Clipboard } from "@wailsio/runtime";
import { Copy } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { FORMATS, formatSlots, type Format } from "@/lib/export";
import { drawSlots } from "@/lib/png";
import type { SlotView } from "@/lib/vigil";

const REMEMBERED = "vigil.copyFormat";

type Props = {
  date: string;
  slots: SlotView[]; // the selected ones
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDone: (message: string) => void;
  invested: boolean; // DollarSlots words the last column
  slotDollars: number;
};

/** Copies the selected slots. The last format used has focus, so Enter repeats it. */
export function CopyMenu({ date, slots, open, onOpenChange, onDone, invested, slotDollars }: Props) {
  const [skipEmpty, setSkipEmpty] = useState(false);
  const last = (localStorage.getItem(REMEMBERED) as Format) || "markdown";
  const preferred = useRef<HTMLButtonElement>(null);
  const rows = skipEmpty ? slots.filter((s) => s.text || s.conscious) : slots;

  useEffect(() => {
    if (!open) return;
    const frame = requestAnimationFrame(() => preferred.current?.focus());
    return () => cancelAnimationFrame(frame);
  }, [open]);

  const copy = (format: Format) => {
    localStorage.setItem(REMEMBERED, format);
    onOpenChange(false);
    // Wails copies only text. The picture is handed over as a promise because
    // the clipboard must be written to while the click is still being handled.
    const written =
      format === "png"
        ? navigator.clipboard.write([new ClipboardItem({ "image/png": drawSlots(date, rows, invested ? slotDollars : undefined) })])
        : Clipboard.SetText(formatSlots(format, date, rows, invested));
    written.then(
      () => onDone(`Copied ${rows.length} ${rows.length === 1 ? "slot" : "slots"}`),
      (e) => onDone(`Not copied: ${e.message ?? e}`),
    );
  };

  return (
    <Popover open={open} onOpenChange={onOpenChange}>
      <PopoverTrigger render={<Button variant="outline" size="sm" title="Copy the selected slots (Ctrl+C)" />}>
        <Copy />
        Copy {slots.length > 1 ? `${slots.length} slots` : "slot"}
      </PopoverTrigger>
      <PopoverContent data-own-keys side="top" align="end" className="w-56">
        {FORMATS.map((f) => (
          <Button
            key={f.value}
            ref={f.value === last ? preferred : undefined}
            variant="ghost"
            className="justify-start"
            disabled={rows.length === 0}
            onClick={() => copy(f.value)}
          >
            {f.label}
          </Button>
        ))}
        <label className="flex items-center gap-2 border-t px-2 pt-2">
          <input type="checkbox" checked={skipEmpty} onChange={(e) => setSkipEmpty(e.target.checked)} />
          Skip empty slots
        </label>
        {rows.length === 0 && <p className="text-muted-foreground px-2 text-xs">The selected slots are empty.</p>}
      </PopoverContent>
    </Popover>
  );
}
