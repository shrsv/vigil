import type { SlotView } from "@/lib/vigil";

export type Format = "markdown" | "csv" | "png";

export const FORMATS: { value: Format; label: string }[] = [
  { value: "markdown", label: "Markdown table" },
  { value: "csv", label: "CSV" },
  { value: "png", label: "PNG image" },
];

const ANSWERS: Record<string, string> = { yes: "Yes", kind_of: "Kind of", no: "No" };

export function formatSlots(format: Exclude<Format, "png">, date: string, slots: SlotView[], invested: boolean): string {
  const HEADER = ["Date", "Time", "What did you do?", `Consciously ${invested ? "invested" : "used"}?`];
  // Say so when nothing was recorded, so a gap is not mistaken for a blank.
  const rows = slots.map((s) => [date, `${s.label}-${s.end}`, s.text || s.conscious ? s.text : "No entry", ANSWERS[s.conscious] ?? ""]);
  if (format === "csv") {
    const cell = (v: string) => (/[",\r\n]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v);
    return [HEADER, ...rows].map((r) => r.map(cell).join(",")).join("\r\n") + "\r\n";
  }
  const cell = (v: string) => v.replace(/\\/g, "\\\\").replace(/\|/g, "\\|").replace(/\r?\n/g, " ");
  const line = (r: string[]) => `| ${r.map(cell).join(" | ")} |`;
  return [line(HEADER), line(HEADER.map(() => "---")), ...rows.map(line)].join("\n") + "\n";
}
