import { useCallback, useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import { Vigil } from "../../bindings/github.com/shrsv/vigil";
import type { DayView, SlotView, Status } from "../../bindings/github.com/shrsv/vigil";

export { Vigil };
export type { DayView, SlotView, Status };

// The outline button sets its own dark and hover backgrounds, so each pressed
// colour is stated for those variants too.
export const CHOICES = [
  { value: "yes", label: "Yes", on: "aria-pressed:bg-emerald-600 aria-pressed:text-white aria-pressed:hover:bg-emerald-600 aria-pressed:hover:text-white dark:aria-pressed:bg-emerald-600 dark:aria-pressed:text-white dark:aria-pressed:hover:bg-emerald-600 dark:aria-pressed:hover:text-white" },
  { value: "kind_of", label: "Kind of", on: "aria-pressed:bg-amber-500 aria-pressed:text-black aria-pressed:hover:bg-amber-500 aria-pressed:hover:text-black dark:aria-pressed:bg-amber-500 dark:aria-pressed:text-black dark:aria-pressed:hover:bg-amber-500 dark:aria-pressed:hover:text-black" },
  { value: "no", label: "No", on: "aria-pressed:bg-rose-600 aria-pressed:text-white aria-pressed:hover:bg-rose-600 aria-pressed:hover:text-white dark:aria-pressed:bg-rose-600 dark:aria-pressed:text-white dark:aria-pressed:hover:bg-rose-600 dark:aria-pressed:hover:text-white" },
];

const DOLLARS = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", maximumFractionDigits: 0 });
export const dollars = (n: number) => DOLLARS.format(n);

export const toDate = (iso: string) => {
  const [y, m, d] = iso.split("-").map(Number);
  return new Date(y, m - 1, d);
};
export const toISO = (d: Date) =>
  `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;

/** App version and update state. */
export function useStatus() {
  const [status, setStatus] = useState<Status | null>(null);
  useEffect(() => {
    const load = () => Vigil.Status().then(setStatus).catch(console.error);
    load();
    return Events.On("changed", load);
  }, []);
  return status;
}

/** One day's slots ("" is today), reloaded whenever the Go side reports a change. */
export function useDay(date: string) {
  const [day, setDay] = useState<DayView | null>(null);
  const [error, setError] = useState("");
  const latest = useRef(0);

  const reload = useCallback(() => {
    const request = ++latest.current;
    Vigil.Day(date)
      .then((d) => {
        if (request !== latest.current) return; // a newer day was asked for
        setDay(d);
        setError("");
      })
      .catch((e) => setError(String(e.message ?? e)));
  }, [date]);

  useEffect(() => {
    reload();
    const off = Events.On("changed", reload);
    // Which slot is running changes without any event.
    const timer = setInterval(reload, 15_000);
    return () => {
      off();
      clearInterval(timer);
    };
  }, [reload]);

  /** Shows an edit at once, then stores it, and reports whether that worked. Empty values leave a field alone when filling. */
  const save = useCallback(
    (starts: number[], change: { text?: string; conscious?: string }) => {
      setDay((d) => d && { ...d, slots: (d.slots ?? []).map((s) => (starts.includes(s.start) ? { ...s, ...change } : s)) });
      // Fill skips empty values, so clearing an answer goes slot by slot.
      const clearing = change.conscious === "";
      // Both at once, so that a longer entry is cleared as one.
      const wiping = change.text === "" && clearing;
      const request = wiping
        ? Promise.all(starts.map((start) => Vigil.Clear(start)))
        : starts.length === 1 || clearing
          ? Promise.all(
              starts.flatMap((start) => [
                change.text === undefined ? null : Vigil.SetText(start, change.text),
                change.conscious === undefined ? null : Vigil.SetConscious(start, change.conscious),
              ]),
            )
          : Vigil.Fill(starts, change.text ?? "", change.conscious ?? "");
      return Promise.resolve(request).then(
        () => {
          reload();
          return true;
        },
        (e) => {
          setError(`Not saved: ${e.message ?? e}`);
          return false;
        },
      );
    },
    [reload],
  );

  return { day, error, save };
}
