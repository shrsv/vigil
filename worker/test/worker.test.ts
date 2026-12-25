// Runs the real Worker against SQLite, with Google mocked.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { DatabaseSync } from "node:sqlite";
import { test } from "node:test";
import worker from "../src/index.ts";
import { sha256 } from "../src/http.ts";

/** The part of the D1 API the Worker uses. */
function d1() {
  const db = new DatabaseSync(":memory:");
  db.exec(readFileSync(new URL("../migrations/0001_init.sql", import.meta.url), "utf8"));
  const statement = (sql: string, args: any[] = []) => ({
    bind: (...a: any[]) => statement(sql, a),
    first: async () => db.prepare(sql).all(...args)[0] ?? null,
    all: async () => ({ results: db.prepare(sql).all(...args) }),
    run: async () => db.prepare(sql).run(...args),
  });
  return {
    raw: db,
    prepare: (sql: string) => statement(sql),
    async batch(statements: ReturnType<typeof statement>[]) {
      db.exec("BEGIN");
      for (const s of statements) await s.run();
      db.exec("COMMIT");
    },
  };
}

const setup = () => ({
  DB: d1() as any,
  GOOGLE_CLIENT_ID: "client",
  GOOGLE_CLIENT_SECRET: "secret",
  ALLOWED_EMAILS: "a@example.com, b@example.com",
});

const call = (env: any, path: string, init?: RequestInit) => worker.fetch(new Request("https://vigil.test" + path, init), env);
const post = (env: any, path: string, body: unknown, bearer?: string) =>
  call(env, path, { method: "POST", body: JSON.stringify(body), headers: bearer ? { authorization: `Bearer ${bearer}` } : {} });

const VERIFIER = "v".repeat(43);

async function signIn(env: any, email: string, claims: object = {}) {
  const real = globalThis.fetch;
  globalThis.fetch = (async () =>
    Response.json({
      id_token: "h." + Buffer.from(JSON.stringify({
        iss: "https://accounts.google.com", aud: "client", exp: Date.now() / 1000 + 60,
        sub: "sub-" + email, email, email_verified: true, ...claims,
      })).toString("base64url") + ".s",
    })) as typeof fetch;
  try {
    const query = new URLSearchParams({ redirect: "http://127.0.0.1:5000/cb", state: "xyz", challenge: await sha256(VERIFIER) });
    const toGoogle = await call(env, "/auth/google/start?" + query);
    const state = new URL(toGoogle.headers.get("location")!).searchParams.get("state")!;
    return await call(env, `/auth/google/callback?code=g&state=${state}`);
  } finally {
    globalThis.fetch = real;
  }
}

async function session(env: any, email: string) {
  const back = new URL((await signIn(env, email)).headers.get("location")!);
  assert.equal(back.searchParams.get("state"), "xyz");
  const res = await post(env, "/auth/token", { code: back.searchParams.get("code"), verifier: VERIFIER });
  return ((await res.json()) as { token: string }).token;
}

const entry = (slotStart: number, text: string, updatedAt: number, conscious = "") => ({ slotStart, durationMin: 15, text, conscious, updatedAt });
const sync = async (env: any, bearer: string, changes: unknown[] = [], cursor = "") =>
  (await (await post(env, "/v1/sync", { cursor, changes }, bearer)).json()) as any;

test("sign-in gives a working token and the code works once", async () => {
  const env = setup();
  const back = new URL((await signIn(env, "a@example.com")).headers.get("location")!);
  const body = { code: back.searchParams.get("code"), verifier: VERIFIER };
  assert.equal((await post(env, "/auth/token", body)).status, 200);
  assert.equal((await post(env, "/auth/token", body)).status, 400);
});

test("refuses strangers, wrong verifiers, foreign redirects and bad identities", async () => {
  const env = setup();
  assert.equal((await signIn(env, "stranger@example.com")).status, 403);
  assert.equal((await signIn(env, "a@example.com", { aud: "someone-else" })).status, 502);
  assert.equal((await signIn(env, "a@example.com", { email_verified: false })).status, 502);
  assert.equal((await signIn({ ...env, ALLOWED_EMAILS: "" }, "a@example.com")).status, 403);
  const code = new URL((await signIn(env, "a@example.com")).headers.get("location")!).searchParams.get("code");
  assert.equal((await post(env, "/auth/token", { code, verifier: "w".repeat(43) })).status, 400);
  const evil = new URLSearchParams({ redirect: "https://evil.example/cb", state: "s", challenge: "c".repeat(43) });
  assert.equal((await call(env, "/auth/google/start?" + evil)).status, 400);
  assert.equal((await post(env, "/v1/sync", { changes: [] })).status, 401);
  assert.equal((await post(env, "/v1/sync", { changes: [] }, "made-up")).status, 401);
  assert.equal((await call({ ...env, GOOGLE_CLIENT_ID: undefined }, "/auth/google/start")).status, 503);
});

test("two devices converge and the losing edit is kept", async () => {
  const env = setup();
  const laptop = await session(env, "a@example.com");
  const phone = await session(env, "a@example.com");

  const first = await sync(env, laptop, [entry(900, "from laptop", 1000, "yes")]);
  const pulled = await sync(env, phone);
  assert.equal(pulled.changes[0].text, "from laptop");

  await sync(env, phone, [entry(900, "newer on phone", 3000, "no")], pulled.cursor);
  const late = await sync(env, laptop, [entry(900, "older laptop edit", 2000)], first.cursor);
  assert.ok(late.changes.every((c: any) => c.text === "newer on phone"), "the loser is told the winner");

  const lost = env.DB.raw.prepare("SELECT text FROM entry_history ORDER BY id").all().map((r: any) => r.text);
  assert.deepEqual(lost, ["from laptop", "older laptop edit"]);
  assert.equal((await sync(env, laptop, [], late.cursor)).changes.length, 0);
});

test("large histories arrive in pages", async () => {
  const env = setup();
  const t = await session(env, "a@example.com");
  const batch = (from: number) => Array.from({ length: 400 }, (_, i) => entry(from + i, "x", 1));
  await sync(env, t, batch(1));
  await sync(env, t, batch(1000));
  const seen = new Set<number>();
  let cursor = "", more = true;
  while (more) {
    const res = await sync(env, t, [], cursor);
    res.changes.forEach((c: any) => seen.add(c.slotStart));
    ({ cursor, more } = res);
  }
  assert.equal(seen.size, 800);
});

test("users cannot see each other's entries, and sign-out ends the session", async () => {
  const env = setup();
  const a = await session(env, "a@example.com");
  const b = await session(env, "b@example.com");
  await sync(env, a, [entry(900, "private", 1)]);
  assert.equal((await sync(env, b)).changes.length, 0);
  await post(env, "/auth/logout", {}, a);
  assert.equal((await post(env, "/v1/sync", {}, a)).status, 401);
});
