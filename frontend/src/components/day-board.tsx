import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import { AppWindow, History, Redo2, Settings, Undo2, X } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SyncBadge } from "@/components/account";
import { CopyMenu } from "@/components/copy-menu";
import { DayNav } from "@/components/day-nav";
import { CHOICES, dollars, toDate, toISO, useDay, Vigil, type DayView, type SlotView } from "@/lib/vigil";
import { useHistory } from "@/lib/history";

// On a phone the answers go under the text.
const COLUMNS =
  "grid grid-cols-[4.5rem_minmax(0,1fr)_11.5rem] items-center gap-x-3 px-3 android:grid-cols-[3.25rem_minmax(0,1fr)] android:gap-y-1";

const KEYS: [string, string][] = [
  ["j / k, ↓ / ↑", "Next / previous slot"],
  ["Enter or i", "Write in the slot"],
  ["Enter (writing)", "Save and stay on the slot"],
  ["Tab / Shift + Tab (writing)", "Save and write in the next / previous slot"],
  ["Esc", "Stop writing, then hide the window"],
  ["1 / 2 / 3", "Yes / Kind of / No, again to clear (Alt+number while writing)"],
  ["0", "Clear the slot: text and answer (u brings it back)"],
  ["Shift + ↓ / ↑ or click", "Select a range, then write or answer"],
  ["V, then j / k", "Vim-style line selection; y copies, Esc leaves"],
  ["Ctrl + click", "Add or remove one slot"],
  ["Ctrl + A", "Select the whole day, to copy it"],
  ["Ctrl + C", "Copy the selected slots as a table, CSV or picture"],
  ["Ctrl + D", "Copy the slot above"],
  ["y / p", "Copy / paste a slot"],
  ["u, Ctrl + Z", "Undo"],
  ["Ctrl + R, Ctrl + Y, Ctrl + Shift + Z", "Redo"],
  ["n / N", "Next / previous pending slot"],
  ["g / G", "First / last slot"],
  ["h / l, ← / →", "Previous / next day"],
  ["t", "Jump to now"],
  ["c", "Calendar"],
  ["o / ,", "From Quick Entry: open the full window / settings"],
  ["?", "This list"],
];

/** The slot to start on: the running one, else the latest that has ended. */
function homeSlot(day: DayView): number | undefined {
  const slots = day.slots ?? [];
  const current = slots.find((s) => s.current);
  if (current) return current.start;
  if (day.isToday) return slots[0]?.start;
  return (slots.find((s) => s.pending) ?? slots.find((s) => s.active) ?? slots[0])?.start;
}

/** When a version was written; the day too, unless it was today. */
function written(ms: number) {
  const d = new Date(ms);
  const time = d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  return d.toDateString() === new Date().toDateString() ? time : `${d.toLocaleDateString([], { day: "numeric", month: "short" })} ${time}`;
}

/** The day's slots as money: what was invested and what was lost. */
function DollarSlots({ day }: { day: DayView }) {
  const slots = (n: number) => `${n} ${n === 1 ? "DollarSlot" : "DollarSlots"}`;
  const tiles = [
    { label: "Invested", count: day.invested, color: "text-emerald-600 dark:text-emerald-400" },
    { label: "Lost", count: day.lost, color: "text-rose-600 dark:text-rose-400" },
    { label: "Kind of", count: day.unsure, color: "text-amber-600 dark:text-amber-400" },
  ];
  return (
    <section aria-label="DollarSlots" className="mx-2 mb-2">
      <dl className="grid grid-cols-3 gap-2">
        {tiles.map((t) => (
          <div key={t.label} className="rounded-xl border px-3 py-1.5">
            <dt className="text-muted-foreground text-xs font-semibold tracking-wide uppercase">{t.label}</dt>
            <dd className={`text-2xl font-bold tabular-nums android:text-xl ${t.color}`}>{dollars(t.count * day.slotDollars)}</dd>
            <dd className="text-muted-foreground text-xs">{slots(t.count)}</dd>
          </div>
        ))}
      </dl>
      <p className="text-muted-foreground mt-1 px-1 text-xs">
        Daily goal: {day.invested} of {day.target} slots invested ({dollars(day.invested * day.slotDollars)} of {dollars(day.target * day.slotDollars)}) · 1 DollarSlot = {dollars(day.slotDollars)}
      </p>
    </section>
  );
}

type Edit = { start: number; original: string; draft: string };

export function DayBoard({ quick, startAt }: { quick: boolean; startAt?: number }) {
  const [date, setDate] = useState(""); // "" follows today
  const { day, error, save: store } = useDay(date);
  const { edit: save, travel, canUndo, canRedo } = useHistory(day, store);
  const [cursor, setCursor] = useState<number>();
  const [anchor, setAnchor] = useState<number>();
  const [edit, setEditState] = useState<Edit | null>(null);
  // A hand-picked selection, or the whole day. Otherwise it is the range.
  const [picked, setPicked] = useState<number[] | null>(null);
  const [everything, setEverything] = useState(false);
  const [copying, setCopying] = useState(false);
  const [visual, setVisual] = useState(false); // vim line selection: moving extends
  const [notice, setNotice] = useState("");
  const [calendar, setCalendar] = useState(false);
  const [help, setHelp] = useState(false);
  const [earlier, setEarlier] = useState<number>(); // the slot whose history is shown
  const [homing, setHoming] = useState(1); // bumped to jump to "now"
  const [center, setCenter] = useState(0);
  const homed = useRef(0);
  const showAt = useRef(0); // the slot an undo changed on another day
  const writeAt = useRef(0); // the slot a notification asked to write in
  const rows = useRef(new Map<number, HTMLElement>());
  const editRef = useRef<Edit | null>(null);
  const yanked = useRef<{ text: string; conscious: string }>(null);

  const slots = day?.slots ?? [];
  const index = slots.findIndex((s) => s.start === cursor);
  const anchorIndex = slots.findIndex((s) => s.start === anchor);
  const range =
    anchorIndex < 0 || index < 0
      ? cursor === undefined
        ? []
        : [cursor]
      : slots.slice(Math.min(index, anchorIndex), Math.max(index, anchorIndex) + 1).map((s) => s.start);
  const selection = everything ? slots.map((s) => s.start) : (picked ?? range);
  const clearSelection = () => {
    setAnchor(undefined);
    setPicked(null);
    setEverything(false);
    setVisual(false);
  };
  const toggleVisual = () => {
    if (visual) return clearSelection();
    clearSelection();
    setVisual(true);
    setAnchor(cursor);
  };
  const selectAll = () => {
    setVisual(false);
    setAnchor(undefined);
    setPicked(null);
    setEverything(true);
  };

  useEffect(() => {
    if (!notice) return;
    const timer = setTimeout(() => setNotice(""), 2500);
    return () => clearTimeout(timer);
  }, [notice]);

  const setEdit = (next: Edit | null) => {
    editRef.current = next;
    setEditState(next);
  };
  // Reads the ref so that Enter followed by blur stores the text only once.
  const commit = () => {
    const e = editRef.current;
    if (!e) return;
    setEdit(null);
    if (e.draft !== e.original) save(!everything && selection.length > 1 ? selection : [e.start], { text: e.draft });
  };
  const startEdit = (slot?: SlotView) => {
    if (slot) setEdit({ start: slot.start, original: slot.text, draft: slot.text });
  };

  const move = (to: number, extend = false) => {
    const next = slots[Math.max(0, Math.min(slots.length - 1, to))];
    if (!next) return;
    if (!visual) clearSelection();
    if (extend && !visual) setAnchor(anchor ?? cursor);
    setCursor(next.start);
  };

  const goNow = () => {
    commit();
    setDate("");
    clearSelection();
    setCalendar(false);
    setHoming((n) => n + 1);
  };
  const goDate = (iso: string) => {
    commit();
    setCalendar(false);
    clearSelection();
    setDate(iso === toISO(new Date()) ? "" : iso);
    setHoming((n) => n + 1);
  };
  const stepDay = (by: number) => {
    if (!day) return;
    const d = toDate(day.date);
    d.setDate(d.getDate() + by);
    goDate(toISO(d));
  };

  /** Undoes, or redoes, one edit and shows where it was. */
  const goBack = (back: boolean) => {
    const name = back ? "undo" : "redo";
    travel(back).then(
      (result) => {
        if (!result) return setNotice(`Nothing to ${name}.`);
        if (result.skipped) setNotice(`Not everything: ${result.skipped} changed since, so left as is.`);
        else setNotice(back ? "Undone." : "Redone.");
        clearSelection();
        if (day && result.date !== day.date) {
          goDate(result.date);
          showAt.current = result.start;
        } else setCursor(result.start);
      },
      (e) => setNotice(`Could not ${name}: ${e.message ?? e}`),
    );
  };

  // Place the cursor once the day that was asked for has arrived.
  useEffect(() => {
    if (!day || homed.current === homing || (date ? day.date !== date : !day.isToday)) return;
    homed.current = homing;
    const asked = writeAt.current;
    writeAt.current = 0;
    // The slot length may have changed since, so take the slot that holds it.
    const slot = asked ? slots.filter((s) => s.start <= asked).at(-1) : undefined;
    setCursor(slot?.start ?? (showAt.current || homeSlot(day)));
    showAt.current = 0;
    if (slot) startEdit(slot);
    setCenter((n) => n + 1);
  }, [day, date, homing]);

  useLayoutEffect(() => {
    if (cursor !== undefined) rows.current.get(cursor)?.scrollIntoView({ block: "nearest" });
  }, [cursor]);
  // The phone's keyboard resizes the page, which can push the row out of sight.
  const cursorRef = useRef(cursor);
  cursorRef.current = cursor;
  useEffect(() => {
    if (document.documentElement.dataset.platform !== "android") return;
    const show = () => cursorRef.current !== undefined && rows.current.get(cursorRef.current)?.scrollIntoView({ block: "nearest" });
    window.addEventListener("resize", show);
    return () => window.removeEventListener("resize", show);
  }, []);
  useEffect(() => {
    if (!center) return;
    const frame = requestAnimationFrame(() => {
      if (cursor !== undefined) rows.current.get(cursor)?.scrollIntoView({ block: "center" });
    });
    return () => cancelAnimationFrame(frame);
  }, [center]);

  // Every time the window is opened, start again from now, or from the slot
  // that a notification was about.
  const open = (start: number) => {
    if (!start) return goNow();
    goDate(toISO(new Date(start * 1000)));
    writeAt.current = start;
  };
  const openRef = useRef(open);
  openRef.current = open;
  // The slot asked for before this board existed.
  useEffect(() => {
    if (startAt) openRef.current(startAt);
  }, []);
  useEffect(
    () =>
      Events.On(quick ? "open:quick" : "open:main", (e) => {
        window.focus();
        setHelp(false);
        openRef.current(quick ? Number([e.data].flat()[0]) || 0 : 0);
      }),
    [quick],
  );

  const onKey = (e: KeyboardEvent) => {
    // The account and copy menus handle their own keys.
    if (document.querySelector("[data-own-keys]")) return;
    if (!day || e.isComposing || calendar) return; // the calendar has its own keys
    const slot = slots[index];
    const stop = () => {
      e.preventDefault();
      e.stopPropagation();
    };
    // The three answers exclude each other; repeating the current one clears it.
    const answer = (value: string) => {
      if (selection.length === 0) return;
      if (everything) return setNotice("The whole day is selected for copying. Press Esc to answer slots.");
      const already = selection.every((start) => slots.find((s) => s.start === start)?.conscious === value);
      save(selection, { conscious: already ? "" : value });
    };
    const altDigit = e.altKey ? ["Digit1", "Digit2", "Digit3"].indexOf(e.code) : -1;

    if (altDigit >= 0) {
      stop();
      answer(CHOICES[altDigit].value);
      return;
    }
    const chord = (e.ctrlKey || e.metaKey) && !editRef.current ? e.key.toLowerCase() : "";
    if (chord === "a") {
      stop();
      selectAll();
      return;
    }
    if (chord === "z" || chord === "y" || (chord === "r" && !e.shiftKey)) {
      stop();
      goBack(chord === "z" && !e.shiftKey);
      return;
    }
    // Highlighted text is left to the usual copy.
    if (chord === "c" && !window.getSelection()?.toString()) {
      stop();
      if (selection.length) setCopying(true);
      return;
    }
    if (e.ctrlKey && e.key.toLowerCase() === "d") {
      stop();
      const above = slots[index - 1];
      if (!slot || !above) return;
      setEdit(null);
      save([slot.start], { text: above.text, conscious: above.conscious });
      return;
    }
    if (editRef.current) {
      if (e.key === "Escape") {
        stop();
        commit();
      } else if (e.key === "Enter" || e.key === "Tab") {
        stop();
        commit();
        if (e.key === "Tab") {
          const to = index + (e.shiftKey ? -1 : 1);
          move(to);
          startEdit(slots[to]);
        }
      }
      return;
    }
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    // Let Enter and Space work on a button reached with Tab.
    if ((e.key === "Enter" || e.key === " ") && (e.target as HTMLElement).closest("button:focus-visible,[role=tab]:focus-visible")) return;

    const pending = (from: number, step: number) => {
      for (let i = from + step; i >= 0 && i < slots.length; i += step) if (slots[i].pending) return move(i);
    };
    const actions: Record<string, () => void> = {
      j: () => move(index + 1),
      k: () => move(index - 1),
      J: () => move(index + 1, true),
      K: () => move(index - 1, true),
      ArrowDown: () => move(index + 1, e.shiftKey),
      ArrowUp: () => move(index - 1, e.shiftKey),
      PageDown: () => move(index + 8),
      PageUp: () => move(index - 8),
      g: () => move(0),
      G: () => move(slots.length - 1),
      Home: () => move(0),
      End: () => move(slots.length - 1),
      h: () => stepDay(-1),
      l: () => stepDay(1),
      ArrowLeft: () => stepDay(-1),
      ArrowRight: () => stepDay(1),
      t: goNow,
      c: () => setCalendar(true),
      n: () => pending(index, 1),
      N: () => pending(index, -1),
      Enter: () => startEdit(slot),
      i: () => startEdit(slot),
      a: () => startEdit(slot),
      "1": () => answer("yes"),
      "2": () => answer("kind_of"),
      "3": () => answer("no"),
      "0": () => {
        if (selection.length === 0) return;
        if (everything) return setNotice("The whole day is selected for copying. Press Esc to clear slots.");
        save(selection, { text: "", conscious: "" });
      },
      y: () => {
        if (visual) return setCopying(true); // as in vim, y takes the selection
        if (slot) yanked.current = { text: slot.text, conscious: slot.conscious };
      },
      p: () => {
        if (yanked.current && selection.length && !everything) save(selection, yanked.current);
      },
      u: () => goBack(true),
      V: toggleVisual,
      v: toggleVisual,
      "?": () => setHelp((v) => !v),
      o: () => {
        if (quick) Vigil.OpenMain("day");
      },
      ",": () => {
        if (quick) Vigil.OpenMain("settings");
      },
      Escape: () => {
        if (help) setHelp(false);
        else if (visual || selection.length > 1) clearSelection();
        else Vigil.HideWindow(quick);
      },
    };
    const action = actions[e.key];
    if (action) {
      stop();
      action();
    }
  };
  const keyRef = useRef(onKey);
  keyRef.current = onKey;
  useEffect(() => {
    // Capture phase, so that no focused control can swallow Esc or Enter.
    const listener = (e: KeyboardEvent) => keyRef.current(e);
    window.addEventListener("keydown", listener, true);
    return () => window.removeEventListener("keydown", listener, true);
  }, []);

  if (!day) return <p className="text-muted-foreground p-4">{error || "Loading…"}</p>;
  const percent = (n: number) => Math.round((n / day.target) * 100);

  return (
    <div className="relative flex min-h-0 flex-1 flex-col">
      {quick && (
        // The window has no frame, so this is its title bar.
        <div className="flex items-center gap-2 px-3 pt-2 [--wails-draggable:drag]">
          <img src="/logo.svg" alt="" className="size-6" />
          <span className="mr-auto text-sm font-semibold">Vigil</span>
          <div className="flex items-center [--wails-draggable:no-drag]">
            <Button size="sm" variant="ghost" className="android:hidden" title="Open the full window (o)" onClick={() => Vigil.OpenMain("day")}>
              <AppWindow />
              Open Vigil
            </Button>
            <Button size="icon-sm" variant="ghost" aria-label="Settings" title="Settings (,)" onClick={() => Vigil.OpenMain("settings")}>
              <Settings />
            </Button>
            <Button size="icon-sm" variant="ghost" aria-label="Close" title="Close (Esc)" onClick={() => Vigil.HideWindow(true)}>
              <X />
            </Button>
          </div>
        </div>
      )}
      <div className={`flex flex-wrap items-center gap-2 px-3 py-2 ${quick ? "[--wails-draggable:drag]" : ""}`}>
        <div className="mr-auto [--wails-draggable:no-drag]">
          <DayNav day={day} open={calendar} onOpenChange={setCalendar} onStep={stepDay} onPick={goDate} onNow={goNow} />
        </div>
        {!day.dollarSlots && (
          <>
            <Badge variant="outline">Yes {day.yes} · {percent(day.yes)}%</Badge>
            <Badge variant="outline">Kind of {day.kindOf} · {percent(day.kindOf)}%</Badge>
            <Badge variant="outline">No {day.no} · {percent(day.no)}%</Badge>
          </>
        )}
        <Badge>{day.pending} pending</Badge>
        <SyncBadge />
      </div>
      {day.dollarSlots && <DollarSlots day={day} />}
      {error && <p className="text-destructive px-3 pb-1 text-sm">{error}</p>}

      <div role="grid" aria-label={day.title} className="mx-2 min-h-0 flex-1 overflow-y-auto rounded-xl border">
        <div role="row" className={`${COLUMNS} bg-muted sticky top-0 z-10 border-b py-2 text-xs font-semibold tracking-wide uppercase`}>
          <span role="columnheader">Time</span>
          <span role="columnheader">What did you do?</span>
          <span role="columnheader" className="android:hidden">Consciously {day.dollarSlots ? "invested" : "used"}?</span>
        </div>
        {slots.map((slot) => {
          const here = slot.start === cursor;
          const editing = edit?.start === slot.start;
          return (
            <div
              key={slot.start}
              role="row"
              aria-selected={here}
              ref={(el) => {
                if (el) rows.current.set(slot.start, el);
                else rows.current.delete(slot.start);
              }}
              onClick={(e) => {
                if (editing) return;
                commit();
                if (e.ctrlKey || e.metaKey) {
                  const next = selection.includes(slot.start) ? selection.filter((s) => s !== slot.start) : [...selection, slot.start];
                  clearSelection();
                  setPicked(next);
                } else {
                  clearSelection();
                  if (e.shiftKey) setAnchor(anchor ?? cursor);
                }
                setCursor(slot.start);
              }}
              className={[
                COLUMNS,
                "min-h-11 scroll-mt-10 border-b border-l-4 py-1 select-none last:border-b-0",
                !slot.active ? "bg-muted/30" : "",
                slot.current ? "border-l-primary bg-primary/10" : "border-l-transparent",
                selection.includes(slot.start) && selection.length > 1 ? "!bg-primary/20" : "",
                here ? "ring-primary relative ring-2 ring-inset" : "",
                !slot.ended && !slot.current ? "opacity-50" : "",
              ].join(" ")}
            >
              <span role="gridcell" className={`text-sm tabular-nums select-none ${slot.pending ? "font-semibold" : "text-muted-foreground"}`}>
                {slot.end}
                {slot.current && <span className="text-primary block text-[10px] font-bold uppercase">now</span>}
              </span>
              <div role="gridcell" className="min-w-0">
                <div className="flex items-center gap-1">
                <div className="min-w-0 flex-1">
                {editing ? (
                  // Some phone keyboards submit a form rather than send Enter, and
                  // without this they move on to another field.
                  <form
                    onSubmit={(e) => {
                      e.preventDefault();
                      commit();
                    }}
                  >
                    <Input
                      autoFocus
                      enterKeyHint="done"
                      className="android:h-11"
                      value={edit.draft}
                      aria-label={`What did you do from ${slot.label} to ${slot.end}?`}
                      onChange={(e) => setEdit({ ...edit, draft: e.target.value })}
                      onBlur={commit}
                    />
                  </form>
                ) : (
                  <div
                    className="cursor-text truncate py-1 text-sm android:rounded-md android:border android:px-3 android:py-3"
                    title={slot.text}
                    onClick={(e) => {
                      if (e.shiftKey || e.ctrlKey || e.metaKey) return; // selecting
                      commit();
                      startEdit(slot);
                      setCursor(slot.start);
                      clearSelection();
                      e.stopPropagation();
                    }}
                  >
                    {slot.text || (
                      <span className="text-muted-foreground">
                        <span className="android:hidden">{here ? "Press Enter to write" : slot.pending ? "—" : ""}</span>
                        <span className="hidden android:inline">Tap to write</span>
                      </span>
                    )}
                  </div>
                )}
                </div>
                {!!slot.versions?.length && (
                  <Button
                    type="button"
                    size="icon-sm"
                    variant="ghost"
                    tabIndex={-1}
                    aria-label={`Earlier versions of ${slot.end}`}
                    aria-expanded={earlier === slot.start}
                    title="Earlier versions"
                    className="text-muted-foreground aria-expanded:bg-muted"
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={(e) => {
                      e.stopPropagation();
                      setEarlier(earlier === slot.start ? undefined : slot.start);
                    }}
                  >
                    <History />
                  </Button>
                )}
                </div>
              </div>
              <div role="gridcell" className="flex android:col-start-2 android:pb-1">
                {CHOICES.map((c, i) => (
                  <Button
                    key={c.value}
                    type="button"
                    variant="outline"
                    size="sm"
                    tabIndex={-1}
                    title={`${i + 1}`}
                    aria-pressed={slot.conscious === c.value}
                    className={`rounded-none first:rounded-l-md last:rounded-r-md android:h-9 android:flex-1 ${c.on}`}
                    onMouseDown={(e) => e.preventDefault()} // keep the text box focused
                    onClick={() => save([slot.start], { conscious: slot.conscious === c.value ? "" : c.value })}
                  >
                    {c.label}
                  </Button>
                ))}
              </div>
              {earlier === slot.start && !!slot.versions?.length && (
                <ul aria-label="Earlier versions" className="col-span-full mb-1 space-y-1 border-t pt-1 select-text" onClick={(e) => e.stopPropagation()}>
                  {slot.versions.map((v) => (
                    <li key={v.updatedAt + v.text + v.conscious} className="flex items-start gap-2 text-sm">
                      <span className="text-muted-foreground shrink-0 text-xs leading-5 tabular-nums">{written(v.updatedAt)}</span>
                      <span className="min-w-0 flex-1 break-words">{v.text || <span className="text-muted-foreground">No text</span>}</span>
                      <Badge variant="outline">{CHOICES.find((c) => c.value === v.conscious)?.label ?? "No answer"}</Badge>
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        className="h-5 px-2 text-xs"
                        title="Make this the current version. Undo brings back the other."
                        onClick={() => save([slot.start], { text: v.text, conscious: v.conscious })}
                      >
                        Use
                      </Button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          );
        })}
        {slots.length === 0 && <p className="text-muted-foreground p-6 text-center">No slots on this day.</p>}
      </div>

      <div className="flex items-center gap-2 px-3 py-1.5">
        <p className="text-muted-foreground mr-auto min-w-0 truncate text-xs android:[&:not(:has(b))]:invisible" role="status">
          {notice ? (
            <b className="font-normal">{notice}</b>
          ) :
            (edit
              ? "Enter save · Tab save and write next · Alt+1/2/3 answer"
              : visual
                ? `-- VISUAL -- ${selection.length} selected · j/k extend · y copy · Esc leave`
                : selection.length > 1
                ? `${selection.length} slots selected · Ctrl+C copy · Esc clear`
                : "j/k move · Enter write · 1/2/3 answer · 0 clear · h/l day · t now · ? all keys · Esc hide")}
        </p>
        <Button size="icon-sm" variant="ghost" aria-label="Undo" title="Undo (u or Ctrl+Z)" disabled={!canUndo} onClick={() => goBack(true)}>
          <Undo2 />
        </Button>
        <Button size="icon-sm" variant="ghost" aria-label="Redo" title="Redo (Ctrl+R or Ctrl+Y)" disabled={!canRedo} onClick={() => goBack(false)}>
          <Redo2 />
        </Button>
        <Button size="sm" variant="ghost" className="android:hidden" onClick={everything ? clearSelection : selectAll}>
          {everything ? "Clear" : "Select all"}
        </Button>
        <span className="contents android:hidden"><CopyMenu
          date={day.date}
          slots={slots.filter((s) => selection.includes(s.start))}
          open={copying}
          onOpenChange={setCopying}
          onDone={setNotice}
          invested={day.dollarSlots}
          slotDollars={day.slotDollars}
        /></span>
      </div>

      {help && (
        <div className="bg-background/95 absolute inset-0 z-20 overflow-auto p-6" onClick={() => setHelp(false)}>
          <dl className="mx-auto grid max-w-lg grid-cols-[auto_1fr] gap-x-6 gap-y-1.5 text-sm">
            {KEYS.map(([key, what]) => (
              <div key={key} className="contents">
                <dt className="font-mono font-semibold">{key}</dt>
                <dd>{what}</dd>
              </div>
            ))}
          </dl>
        </div>
      )}
    </div>
  );
}
