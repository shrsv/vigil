import { dollars, toDate, type SlotView } from "@/lib/vigil";

// The picture is drawn by hand: a canvas needs no library and looks the same on
// every system. It follows the app's theme.

const THEMES = {
  light: { page: "#ececf1", card: "#ffffff", head: "#f7f7f9", stripe: "#fafafa", line: "#e4e4e7", text: "#18181b", muted: "#71717a", brand: "#4f46e5" },
  dark: { page: "#09090b", card: "#18181b", head: "#27272a", stripe: "#1f1f23", line: "#2e2e33", text: "#fafafa", muted: "#a1a1aa", brand: "#818cf8" },
};

const ANSWERS = [
  { value: "yes", label: "Yes", invested: "Invested", fill: "#059669", text: "#ffffff" },
  { value: "kind_of", label: "Kind of", invested: "Kind of", fill: "#f59e0b", text: "#000000" },
  { value: "no", label: "No", invested: "Lost", fill: "#e11d48", text: "#ffffff" },
];

const WIDTH = 800;
const PAD = 24;
const TIME = 104; // column widths
const ANSWER = 104;
const TEXT = WIDTH - 2 * PAD - TIME - ANSWER;
const LINE = 20;
const SCALE = 2; // sharp on high-density screens

const font = (size: number, weight = 400) => `${weight} ${size}px 'Geist Variable', sans-serif`;

/** Breaks text into lines that fit, splitting a word only if it must. */
function wrap(ctx: CanvasRenderingContext2D, text: string, width: number): string[] {
  const lines: string[] = [];
  for (const paragraph of text.split(/\r?\n/)) {
    let line = "";
    for (const word of paragraph.split(/\s+/).filter(Boolean)) {
      const joined = line ? `${line} ${word}` : word;
      if (ctx.measureText(joined).width <= width) {
        line = joined;
        continue;
      }
      if (line) lines.push(line);
      line = "";
      for (const char of word) {
        if (line && ctx.measureText(line + char).width > width) {
          lines.push(line);
          line = "";
        }
        line += char;
      }
    }
    lines.push(line);
  }
  return lines;
}

/** Draws the slots of one day as a PNG. slotDollars is set only with DollarSlots. */
export async function drawSlots(date: string, slots: SlotView[], slotDollars?: number): Promise<Blob> {
  await Promise.all([400, 600, 700].map((w) => document.fonts.load(font(14, w))));
  const theme = THEMES[document.documentElement.classList.contains("dark") ? "dark" : "light"];
  const invested = slotDollars !== undefined;
  const canvas = document.createElement("canvas");
  const ctx = canvas.getContext("2d")!;

  ctx.font = font(14);
  const rows = slots.map((s) => {
    const empty = !s.text && !s.conscious;
    const lines = wrap(ctx, s.text || (empty ? "No entry" : ""), TEXT - 16);
    return { slot: s, lines, height: Math.max(40, lines.length * LINE + 18) };
  });

  const header = 66;
  const tiles = 72;
  const headRow = 34;
  const table = headRow + rows.reduce((sum, r) => sum + r.height, 0);
  const height = PAD + header + tiles + 16 + table + (invested ? 24 : 0) + PAD;
  canvas.width = WIDTH * SCALE;
  canvas.height = height * SCALE;
  ctx.scale(SCALE, SCALE);
  ctx.textBaseline = "middle";

  const box = (x: number, y: number, w: number, h: number, radius: number, fill: string) => {
    ctx.beginPath();
    ctx.roundRect(x, y, w, h, radius);
    ctx.fillStyle = fill;
    ctx.fill();
  };
  const write = (text: string, x: number, y: number, color: string, style: string, align: CanvasTextAlign = "left") => {
    ctx.font = style;
    ctx.fillStyle = color;
    ctx.textAlign = align;
    ctx.fillText(text, x, y);
  };

  box(0, 0, WIDTH, height, 0, theme.page);

  const title = toDate(date).toLocaleDateString("en-US", { weekday: "long", day: "numeric", month: "long", year: "numeric" });
  write("VIGIL", PAD, PAD + 10, theme.brand, font(12, 700));
  write(title, PAD, PAD + 38, theme.text, font(24, 700));
  write(`${slots.length} ${slots.length === 1 ? "slot" : "slots"}`, WIDTH - PAD, PAD + 38, theme.muted, font(14), "right");

  // The totals are of the slots in the picture, not of the whole day.
  const tileWidth = (WIDTH - 2 * PAD - 2 * 12) / 3;
  ANSWERS.forEach((a, i) => {
    const count = slots.filter((s) => s.conscious === a.value).length;
    const x = PAD + i * (tileWidth + 12);
    const y = PAD + header;
    box(x, y, tileWidth, tiles, 12, theme.card);
    box(x + 14, y + 16, 5, tiles - 32, 3, a.fill);
    write((invested ? a.invested : a.label).toUpperCase(), x + 30, y + 22, theme.muted, font(11, 600));
    const percent = Math.round((count / Math.max(1, slots.length)) * 100);
    write(invested ? dollars(count * slotDollars) : String(count), x + 30, y + 48, theme.text, font(24, 700));
    write(invested ? `${count} of ${slots.length}` : `${percent}%`, x + tileWidth - 14, y + 50, theme.muted, font(13), "right");
  });

  let y = PAD + header + tiles + 16;
  ctx.save();
  ctx.beginPath();
  ctx.roundRect(PAD, y, WIDTH - 2 * PAD, table, 12);
  ctx.clip();
  box(PAD, y, WIDTH - 2 * PAD, table, 0, theme.card);

  box(PAD, y, WIDTH - 2 * PAD, headRow, 0, theme.head);
  write("TIME", PAD + 16, y + headRow / 2, theme.muted, font(11, 600));
  write("WHAT DID YOU DO?", PAD + TIME, y + headRow / 2, theme.muted, font(11, 600));
  write(invested ? "INVESTED?" : "CONSCIOUS?", WIDTH - PAD - ANSWER / 2, y + headRow / 2, theme.muted, font(11, 600), "center");
  y += headRow;

  rows.forEach(({ slot, lines, height: h }, i) => {
    if (i % 2) box(PAD, y, WIDTH - 2 * PAD, h, 0, theme.stripe);
    box(PAD, y, WIDTH - 2 * PAD, 1, 0, theme.line);
    const answer = ANSWERS.find((a) => a.value === slot.conscious);
    if (answer) box(PAD, y, 4, h, 0, answer.fill);
    const middle = y + h / 2;
    write(`${slot.label}-${slot.end}`, PAD + 16, middle, theme.muted, font(13));
    lines.forEach((text, n) => {
      const offset = (n - (lines.length - 1) / 2) * LINE;
      write(text, PAD + TIME, middle + offset, slot.text ? theme.text : theme.muted, font(14));
    });
    if (answer) {
      box(WIDTH - PAD - ANSWER / 2 - 38, middle - 12, 76, 24, 12, answer.fill);
      write(invested ? answer.invested : answer.label, WIDTH - PAD - ANSWER / 2, middle + 1, answer.text, font(12, 600), "center");
    }
    y += h;
  });
  ctx.restore();

  if (invested) write(`1 DollarSlot = ${dollars(slotDollars)}`, PAD, y + 20, theme.muted, font(12));

  return new Promise((resolve, reject) => canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("could not draw the picture"))), "image/png"));
}
