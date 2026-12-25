// Who may use this server. One admin (the ADMIN_EMAIL secret) invites everyone
// else; nobody can read another person's entries through this API.
import { fail, json, type Env } from "./http.ts";

export const adminEmail = (env: Env) => (env.ADMIN_EMAIL ?? "").trim().toLowerCase();

export async function allowed(env: Env, email: string) {
  if (email === adminEmail(env)) return true;
  return Boolean(await env.DB.prepare("SELECT 1 FROM invites WHERE email = ?1").bind(email).first());
}

async function isAdmin(env: Env, userId: string) {
  const user = await env.DB.prepare("SELECT email FROM users WHERE id = ?1").bind(userId).first<{ email: string }>();
  return Boolean(user) && user!.email === adminEmail(env);
}

export async function members(env: Env, req: Request, userId: string) {
  if (!(await isAdmin(env, userId))) return fail(403, "only the admin can manage who has access");

  if (req.method === "POST") {
    const body = (await req.json().catch(() => null)) as { email?: unknown; remove?: unknown } | null;
    const email = typeof body?.email === "string" ? body.email.trim().toLowerCase() : "";
    if (email.length > 254 || !/^[^\s@,]+@[^\s@,]+\.[^\s@,]+$/.test(email)) return fail(400, "enter a valid email address");
    if (email === adminEmail(env)) return fail(400, "that is the admin's own address");
    if (body!.remove === true) {
      // Signs them out everywhere. Their entries are kept in case they return.
      await env.DB.batch([
        env.DB.prepare("DELETE FROM invites WHERE email = ?1").bind(email),
        env.DB.prepare("DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE email = ?1)").bind(email),
      ]);
    } else {
      await env.DB.prepare("INSERT OR IGNORE INTO invites (email, invited_at) VALUES (?1, ?2)").bind(email, Date.now()).run();
    }
  }

  const { results } = await env.DB.prepare(
    `SELECT i.email, i.invited_at AS invitedAt,
       COALESCE((SELECT max(s.last_seen) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = i.email), 0) AS lastSeen,
       EXISTS (SELECT 1 FROM users u WHERE u.email = i.email) AS joined
     FROM invites i ORDER BY i.email`,
  ).all();
  return json({ members: results });
}
