import { useCallback, useState } from "react";
import { Events } from "@wailsio/runtime";
import { Vigil, type DayView, type SlotView } from "@/lib/vigil";

export type Change = { text?: string; conscious?: string };
/** One edit: the fields it altered in each slot, before and after. */
type Step = { date: string; slots: { start: number; before: Change; after: Change }[] };

const LIMIT = 200;

// Kept outside the component, so that a visit to the settings tab loses nothing.
let undone: Step[] = [];
let done: Step[] = [];
// Saves and undos run one after another, so each sees the result of the last.
let queue: Promise<unknown> = Promise.resolve();

// Undo must not bring back what the user chose to delete.
Events.On("erased", () => {
  undone = [];
  done = [];
});

const FIELDS = ["text", "conscious"] as const;

/** What a change alters. Filling several slots leaves alone a field whose new
 *  value is empty, unless the answer is being cleared; see save in useDay. */
function step(day: DayView, starts: number[], change: Change): Step {
  const fill = starts.length > 1 && change.conscious !== "";
  const slots: Step["slots"] = [];
  for (const slot of day.slots ?? []) {
    if (!starts.includes(slot.start)) continue;
    const before: Change = {}, after: Change = {};
    for (const field of FIELDS) {
      const value = change[field];
      if (value === undefined || value === slot[field] || (fill && value === "")) continue;
      before[field] = slot[field];
      after[field] = value;
    }
    if (Object.keys(after).length) slots.push({ start: slot.start, before, after });
  }
  return { date: day.date, slots };
}

const holds = (slot: SlotView | undefined, values: Change) =>
  slot !== undefined && FIELDS.every((f) => values[f] === undefined || values[f] === slot[f]);

type Result = { date: string; start: number; skipped: number };

/** Adds undo and redo to the day's save function. */
export function useHistory(day: DayView | null, save: (starts: number[], change: Change) => Promise<boolean>) {
  const [, refresh] = useState(0);

  const edit = (starts: number[], change: Change) => {
    const made = day && step(day, starts, change);
    const saved = save(starts, change);
    queue = queue.then(() => saved);
    if (!made?.slots.length) return;
    done = [...done, made].slice(-LIMIT);
    undone = [];
    refresh((n) => n + 1);
    saved.then((ok) => {
      if (ok) return;
      done = done.filter((s) => s !== made); // it never happened
      refresh((n) => n + 1);
    });
  };

  /** Takes back the last edit, or makes it again. A slot that has changed since,
   *  from a notification or another computer, is left as it is. */
  const travel = useCallback((back: boolean): Promise<Result | null> => {
    const run = async () => {
      const last = (back ? done : undone).at(-1);
      if (!last) return null;
      const now = (await Vigil.Day(last.date)).slots ?? [];
      const ready = last.slots.filter((s) => holds(now.find((n) => n.start === s.start), back ? s.after : s.before));
      for (const { start, before, after } of ready) {
        const to = back ? before : after;
        if (to.text !== undefined) await Vigil.SetText(start, to.text);
        if (to.conscious !== undefined) await Vigil.SetConscious(start, to.conscious);
      }
      if (back) {
        done = done.filter((s) => s !== last);
        if (ready.length) undone = [...undone, { ...last, slots: ready }];
      } else {
        undone = undone.filter((s) => s !== last);
        if (ready.length) done = [...done, { ...last, slots: ready }];
      }
      refresh((n) => n + 1);
      return { date: last.date, start: last.slots[0].start, skipped: last.slots.length - ready.length };
    };
    const result = queue.then(run);
    queue = result.catch(() => {});
    return result;
  }, []);

  return { edit, travel, canUndo: done.length > 0, canRedo: undone.length > 0 };
}
