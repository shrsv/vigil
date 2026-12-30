import { useEffect, useRef, useState } from "react";
import { Clipboard } from "@wailsio/runtime";
import { ChevronDown, Copy } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { FORMATS, formatSlots, type Format } from "@/lib/export";
import { drawSlots } from "@/lib/png";
import type { SlotView } from "@/lib/vigil";

const REMEMBERED = "vigil.copyFormat";
const SKIP_EMPTY = "vigil.copySkipEmpty";
const SHORT: Record<Format, string> = { markdown: "Markdown", csv: "CSV", png: "PNG" };

type Props = {
  date: string;
  slots: SlotView[]; // the selected ones
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDone: (message: string) => void;
  invested: boolean; // DollarSlots words the last column
  slotDollars: number;
};

/**
 * Copies the selected slots. The button repeats the last format used, and the
 * arrow beside it offers the others. In the menu that format has focus, so
 * Enter repeats it too.
 */
export function CopyMenu({ date, slots, open, onOpenChange, onDone, invested, slotDollars }: Props) {
  // Remembered, so that the button copies what the menu last did.
  const [skipEmpty, setSkipEmpty] = useState(() => localStorage.getItem(SKIP_EMPTY) === "true");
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
    <div className="flex">
      <Button
        variant="outline"
        size="sm"
        className="rounded-r-none"
        disabled={rows.length === 0}
        title={skipEmpty ? "Copy, skipping empty slots" : "Copy the selected slots"}
        onClick={() => copy(last)}
      >
        <Copy />
        Copy {slots.length > 1 ? `${slots.length} slots` : "slot"} as {SHORT[last]}
      </Button>
      <Popover open={open} onOpenChange={onOpenChange}>
        <PopoverTrigger
          render={<Button variant="outline" size="icon-sm" className="-ml-px rounded-l-none" aria-label="Other copy formats" title="Other formats (Ctrl+C)" />}
        >
          <ChevronDown />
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
            <input
              type="checkbox"
              checked={skipEmpty}
              onChange={(e) => {
                setSkipEmpty(e.target.checked);
                localStorage.setItem(SKIP_EMPTY, String(e.target.checked));
              }}
            />
            Skip empty slots
          </label>
          {rows.length === 0 && <p className="text-muted-foreground px-2 text-xs">The selected slots are empty.</p>}
        </PopoverContent>
      </Popover>
    </div>
  );
}
