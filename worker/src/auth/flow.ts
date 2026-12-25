// Sign-in for a native app: the app opens the browser at /start with a PKCE
// challenge, the provider returns to /callback, and the app receives a one-time
// code on its own loopback address, which it swaps for a session token.
import { fail, json, page, randomToken, sha256, type Env } from "../http.ts";
import { providers, type Identity } from "./providers.ts";
import { allowed } from "../members.ts";

const TEN_MINUTES = 10 * 60_000;
const SESSION_IDLE_LIMIT = 180 * 24 * 3600_000;

/** Codes are only ever sent to this computer (or, later, the Android app). */
function allowedRedirect(value: string) {
  try {
    const url = new URL(value);
    return (url.protocol === "http:" && url.hostname === "127.0.0.1") || value === "vigil://auth";
  } catch {
    return false;
  }
}

export async function start(env: Env, url: URL, name: string) {
  const provider = providers[name];
  if (!provider) return page(404, "Unknown sign-in method.");
  if (!provider.configured(env)) return page(503, "Sign-in has not been set up on the Vigil server yet.");
  const redirect = url.searchParams.get("redirect") ?? "";
  const state = url.searchParams.get("state") ?? "";
  const challenge = url.searchParams.get("challenge") ?? "";
  if (!allowedRedirect(redirect) || !state || state.length > 200 || !/^[A-Za-z0-9_-]{43}$/.test(challenge)) {
    return page(400, "This sign-in link is not valid. Start again from Vigil.");
  }
  const id = randomToken();
  await env.DB.batch([
    env.DB.prepare("DELETE FROM login_requests WHERE expires_at < ?1").bind(Date.now()),
    env.DB.prepare("INSERT INTO login_requests (id, redirect, app_state, challenge, expires_at) VALUES (?1, ?2, ?3, ?4, ?5)")
      .bind(id, redirect, state, challenge, Date.now() + TEN_MINUTES),
  ]);
  return Response.redirect(provider.authorizeURL(env, `${url.origin}/auth/${name}/callback`, id), 302);
}

export async function callback(env: Env, url: URL, name: string) {
  const provider = providers[name];
  if (!provider?.configured(env)) return page(404, "Unknown sign-in method.");
  const request = await env.DB.prepare("DELETE FROM login_requests WHERE id = ?1 AND expires_at >= ?2 RETURNING redirect, app_state, challenge")
    .bind(url.searchParams.get("state") ?? "", Date.now())
    .first<{ redirect: string; app_state: string; challenge: string }>();
  const code = url.searchParams.get("code");
  if (!request || !code) return page(400, "Sign-in expired or was cancelled. Start again from Vigil.");

  let identity: Identity;
  try {
    identity = await provider.identify(env, `${url.origin}/auth/${name}/callback`, code);
  } catch (e) {
    console.error("sign-in failed", e);
    return page(502, "Sign-in failed. Start again from Vigil.");
  }
  if (!(await allowed(env, identity.email))) {
    return page(403, `${identity.email} has not been invited to this Vigil server. Ask the person who runs it.`);
  }

  const userId = await findOrCreateUser(env, name, identity);
  const oneTime = randomToken();
  await env.DB.batch([
    env.DB.prepare("UPDATE users SET picture = ?2 WHERE id = ?1").bind(userId, identity.picture),
    env.DB.prepare("DELETE FROM login_codes WHERE expires_at < ?1").bind(Date.now()),
    env.DB.prepare("INSERT INTO login_codes (code_hash, user_id, challenge, expires_at) VALUES (?1, ?2, ?3, ?4)")
      .bind(await sha256(oneTime), userId, request.challenge, Date.now() + TEN_MINUTES),
  ]);
  const back = new URL(request.redirect);
  back.searchParams.set("code", oneTime);
  back.searchParams.set("state", request.app_state);
  return Response.redirect(back.toString(), 302);
}

async function findOrCreateUser(env: Env, provider: string, who: Identity) {
  const known = await env.DB.prepare("SELECT user_id FROM identities WHERE provider = ?1 AND subject = ?2")
    .bind(provider, who.subject)
    .first<{ user_id: string }>();
  if (known) return known.user_id;
  // A new method with the same verified email joins the existing account.
  await env.DB.prepare("INSERT INTO users (id, email, name, created_at) VALUES (?1, ?2, ?3, ?4) ON CONFLICT (email) DO NOTHING")
    .bind(crypto.randomUUID(), who.email, who.name, Date.now())
    .run();
  const user = await env.DB.prepare("SELECT id FROM users WHERE email = ?1").bind(who.email).first<{ id: string }>();
  await env.DB.prepare("INSERT OR IGNORE INTO identities (provider, subject, user_id) VALUES (?1, ?2, ?3)")
    .bind(provider, who.subject, user!.id)
    .run();
  return user!.id;
}

export async function token(env: Env, req: Request) {
  const body = (await req.json().catch(() => null)) as { code?: unknown; verifier?: unknown; device?: unknown } | null;
  if (typeof body?.code !== "string" || typeof body.verifier !== "string") return fail(400, "code and verifier are required");
  // Deleted on first use, whether or not the verifier matches.
  const row = await env.DB.prepare("DELETE FROM login_codes WHERE code_hash = ?1 AND expires_at >= ?2 RETURNING user_id, challenge")
    .bind(await sha256(body.code), Date.now())
    .first<{ user_id: string; challenge: string }>();
  if (!row || row.challenge !== (await sha256(body.verifier))) return fail(400, "sign-in code is not valid");

  const session = randomToken();
  await env.DB.prepare("INSERT INTO sessions (token_hash, user_id, device, created_at, last_seen) VALUES (?1, ?2, ?3, ?4, ?4)")
    .bind(await sha256(session), row.user_id, String(body.device ?? "").slice(0, 100), Date.now())
    .run();
  const user = await env.DB.prepare("SELECT email, picture FROM users WHERE id = ?1").bind(row.user_id).first<{ email: string; picture: string }>();
  return json({ token: session, email: user!.email, picture: user!.picture });
}

const bearer = (req: Request) => req.headers.get("authorization")?.match(/^Bearer (\S+)$/)?.[1];

/** The signed-in user's id, or null. */
export async function authenticate(env: Env, req: Request) {
  const value = bearer(req);
  if (!value) return null;
  const row = await env.DB.prepare("UPDATE sessions SET last_seen = ?2 WHERE token_hash = ?1 AND last_seen > ?3 RETURNING user_id")
    .bind(await sha256(value), Date.now(), Date.now() - SESSION_IDLE_LIMIT)
    .first<{ user_id: string }>();
  return row?.user_id ?? null;
}

export async function logout(env: Env, req: Request) {
  const value = bearer(req);
  if (value) await env.DB.prepare("DELETE FROM sessions WHERE token_hash = ?1").bind(await sha256(value)).run();
  return json({ ok: true });
}
