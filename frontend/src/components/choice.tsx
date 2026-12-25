import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { CHOICES } from "@/lib/vigil";

export function Choice({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return (
    <ToggleGroup
      variant="outline"
      size="sm"
      spacing={0}
      aria-label="Consciously used?"
      value={value ? [value] : []}
      onValueChange={(v: string[]) => onChange(v[0] ?? "")}
    >
      {CHOICES.map((c, i) => (
        <ToggleGroupItem key={c.value} value={c.value} className={c.on} tabIndex={-1} title={`Alt+${i + 1}`}>
          {c.label}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  );
}
