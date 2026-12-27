// Two-way sync. Per slot, the newest edit wins; the other version is kept in
// entry_history. The whole change list is passed to SQL as one JSON value, so a
// sync costs a handful of queries however many entries it carries.
import { fail, json, type Env } from "./http.ts";

type Change = { slotStart: number; durationMin: number; text: string; conscious: string; updatedAt: number };

export const MAX_CHANGES = 500;
const PAGE = 500;
const HISTORY_PAGE = 500;
const CLOCK_SKEW = 5 * 60_000;
const CONSCIOUS = new Set(["", "yes", "kind_of", "no"]);
const COLUMNS = "slot_start AS slotStart, duration_min AS durationMin, text, conscious, updated_at AS updatedAt";
const INCOMING = `(SELECT value ->> '$.slotStart' AS slot_start, value ->> '$.durationMin' AS duration_min,
  value ->> '$.text' AS text, value ->> '$.conscious' AS conscious, value ->> '$.updatedAt' AS updated_at
  FROM json_each(?2))`;

function parse(raw: unknown, now: number): Change[] | null {
  if (!Array.isArray(raw) || raw.length > MAX_CHANGES) return null;
  const bySlot = new Map<number, Change>();
  for (const c of raw as Change[]) {
    const ok =
      Number.isSafeInteger(c?.slotStart) && c.slotStart > 0 &&
      Number.isSafeInteger(c.durationMin) && c.durationMin > 0 && c.durationMin <= 1440 &&
      typeof c.text === "string" && c.text.length <= 4000 &&
      CONSCIOUS.has(c.conscious) && Number.isSafeInteger(c.updatedAt);
    if (!ok) return null;
    // A fast device clock must not be able to win every future conflict.
    bySlot.set(c.slotStart, { ...c, updatedAt: Math.min(c.updatedAt, now + CLOCK_SKEW) });
  }
  return [...bySlot.values()];
}

const MAX_SETTINGS = 8000;

type SettingsDoc = { data: string; updatedAt: number };

/** null when none was sent, undefined when what was sent is not acceptable. */
function parseSettings(raw: unknown, now: number): SettingsDoc | null | undefined {
  if (raw === undefined || raw === null) return null;
  const s = raw as SettingsDoc;
  if (typeof s.data !== "string" || s.data.length > MAX_SETTINGS || !Number.isSafeInteger(s.updatedAt)) return undefined;
  try {
    const value = JSON.parse(s.data);
    if (typeof value !== "object" || value === null || Array.isArray(value)) return undefined;
  } catch {
    return undefined;
  }
  return { data: s.data, updatedAt: Math.min(s.updatedAt, now + CLOCK_SKEW) };
}

export async function sync(env: Env, req: Request, userId: string) {
  const body = (await req.json().catch(() => null)) as
    { cursor?: unknown; changes?: unknown; settings?: unknown; historyAfter?: unknown } | null;
  const now = Date.now();
  const changes = parse(body?.changes ?? [], now);
  const cursor = typeof body?.cursor === "string" && body.cursor ? body.cursor : "0:0";
  const match = cursor.match(/^(\d+):(\d+)$/);
  const settings = parseSettings(body?.settings, now);
  // Apps from before version history send none, and get none.
  const after = body?.historyAfter;
  const wantsHistory = after !== undefined;
  if (!changes || !match || settings === undefined || (wantsHistory && !(Number.isSafeInteger(after) && (after as number) >= 0))) {
    return fail(400, "invalid sync request");
  }
  const [rev, slot] = [Number(match[1]), Number(match[2])];
  const incoming = JSON.stringify(changes);
  const db = env.DB;

  if (settings) {
    await db
      .prepare(`INSERT INTO settings (user_id, data, updated_at) VALUES (?1, ?2, ?3)
        ON CONFLICT (user_id) DO UPDATE SET data = excluded.data, updated_at = excluded.updated_at
        WHERE excluded.updated_at > settings.updated_at`)
      .bind(userId, settings.data, settings.updatedAt)
      .run();
  }

  if (changes.length > 0) {
    const differs = "(e.text <> c.text OR e.conscious <> c.conscious)";
    // One transaction: the revision number and the rows carrying it appear together.
    await db.batch([
      db.prepare("UPDATE users SET rev = rev + 1 WHERE id = ?1").bind(userId),
      // What is about to be overwritten.
      db.prepare(`INSERT INTO entry_history (user_id, slot_start, duration_min, text, conscious, updated_at, replaced_at)
        SELECT e.user_id, e.slot_start, e.duration_min, e.text, e.conscious, e.updated_at, ?3
        FROM entries e JOIN ${INCOMING} c ON c.slot_start = e.slot_start
        WHERE e.user_id = ?1 AND c.updated_at > e.updated_at AND ${differs}`).bind(userId, incoming, now),
      // Incoming edits that lose: not newer than what is stored.
      db.prepare(`INSERT INTO entry_history (user_id, slot_start, duration_min, text, conscious, updated_at, replaced_at)
        SELECT e.user_id, c.slot_start, c.duration_min, c.text, c.conscious, c.updated_at, ?3
        FROM entries e JOIN ${INCOMING} c ON c.slot_start = e.slot_start
        WHERE e.user_id = ?1 AND c.updated_at <= e.updated_at AND ${differs}`).bind(userId, incoming, now),
      db.prepare(`INSERT INTO entries (user_id, slot_start, duration_min, text, conscious, updated_at, rev)
        SELECT ?1, slot_start, duration_min, text, conscious, updated_at, (SELECT rev FROM users WHERE id = ?1)
        FROM ${INCOMING} WHERE true
        ON CONFLICT (user_id, slot_start) DO UPDATE SET
          duration_min = excluded.duration_min, text = excluded.text, conscious = excluded.conscious,
          updated_at = excluded.updated_at, rev = excluded.rev
        WHERE excluded.updated_at > entries.updated_at`).bind(userId, incoming),
    ]);
  }

  const { results } = await db
    .prepare(`SELECT ${COLUMNS}, rev FROM entries
      WHERE user_id = ?1 AND (rev > ?2 OR (rev = ?2 AND slot_start > ?3))
      ORDER BY rev, slot_start LIMIT ${PAGE + 1}`)
    .bind(userId, rev, slot)
    .all<Change & { rev: number }>();
  const more = results.length > PAGE;
  const rows = results.slice(0, PAGE);
  const last = rows.at(-1);

  // The stored version of everything sent, so a device that lost learns the winner.
  const current = changes.length
    ? (await db
        .prepare(`SELECT ${COLUMNS} FROM entries WHERE user_id = ?1
          AND slot_start IN (SELECT value ->> '$.slotStart' FROM json_each(?2))`)
        .bind(userId, incoming)
        .all<Change>()).results
    : [];

  const history = wantsHistory
    ? (await db
        .prepare(`SELECT id, ${COLUMNS}, replaced_at AS replacedAt FROM entry_history
          WHERE user_id = ?1 AND id > ?2 ORDER BY id LIMIT ${HISTORY_PAGE + 1}`)
        .bind(userId, after)
        .all<Change & { id: number; replacedAt: number }>()).results
    : [];
  const versions = history.slice(0, HISTORY_PAGE);

  return json({
    ...(wantsHistory && {
      history: versions.map(({ id: _, ...row }) => row),
      historyCursor: versions.at(-1)?.id ?? after,
    }),
    cursor: last ? `${last.rev}:${last.slotStart}` : cursor,
    changes: [...current, ...rows.map(({ rev: _, ...row }) => row)],
    more: more || history.length > HISTORY_PAGE,
    settings: await db.prepare("SELECT data, updated_at AS updatedAt FROM settings WHERE user_id = ?1").bind(userId).first<SettingsDoc>(),
  });
}

/** Deletes everything the user has stored. The account and sessions remain, and
 *  users.rev keeps counting so other devices' cursors stay valid. */
export async function erase(env: Env, userId: string) {
  await env.DB.batch([
    env.DB.prepare("DELETE FROM entries WHERE user_id = ?1").bind(userId),
    env.DB.prepare("DELETE FROM entry_history WHERE user_id = ?1").bind(userId),
    env.DB.prepare("DELETE FROM settings WHERE user_id = ?1").bind(userId),
  ]);
  return json({ ok: true });
}
