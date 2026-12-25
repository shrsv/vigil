import { useEffect, useState } from "react";
import { CalendarDays, ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Calendar } from "@/components/ui/calendar";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { toDate, toISO, Vigil, type DayView } from "@/lib/vigil";

type Props = {
  day: DayView;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onStep: (days: number) => void;
  onPick: (date: string) => void;
  onNow: () => void;
};

export function DayNav({ day, open, onOpenChange, onStep, onPick, onNow }: Props) {
  const [month, setMonth] = useState(() => toDate(day.date));
  const [recorded, setRecorded] = useState<Date[]>([]);

  useEffect(() => {
    if (open) setMonth(toDate(day.date));
  }, [open]);
  useEffect(() => {
    if (!open) return;
    Vigil.RecordedDays(toISO(month).slice(0, 7))
      .then((days) => setRecorded((days ?? []).map(toDate)))
      .catch(console.error);
  }, [open, month]);

  return (
    <div className="flex items-center gap-1">
      <Button size="icon-sm" variant="ghost" aria-label="Previous day" title="Previous day (h)" onClick={() => onStep(-1)}>
        <ChevronLeft />
      </Button>
      <Popover open={open} onOpenChange={onOpenChange}>
        <PopoverTrigger render={<Button variant="outline" size="sm" title="Pick a date (c)" />}>
          <CalendarDays />
          {day.title}
        </PopoverTrigger>
        <PopoverContent className="w-auto p-1" finalFocus={false}>
          <Calendar
            mode="single"
            autoFocus
            selected={toDate(day.date)}
            month={month}
            onMonthChange={setMonth}
            modifiers={{ recorded }}
            modifiersClassNames={{ recorded: "font-bold underline underline-offset-4 decoration-primary decoration-2" }}
            onSelect={(d) => d && onPick(toISO(d))}
          />
        </PopoverContent>
      </Popover>
      <Button size="icon-sm" variant="ghost" aria-label="Next day" title="Next day (l)" onClick={() => onStep(1)}>
        <ChevronRight />
      </Button>
      <Button size="sm" variant="ghost" title="Jump to now (t)" onClick={onNow}>
        Now
      </Button>
    </div>
  );
}
