// Runs the real Worker against SQLite, with Google mocked.
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { DatabaseSync } from "node:sqlite";
import { test } from "node:test";
import worker from "../src/index.ts";
import { sha256 } from "../src/http.ts";

/** The part of the D1 API the Worker uses. */
function d1() {
  const db = new DatabaseSync(":memory:");
  for (const file of readdirSync(new URL("../migrations/", import.meta.url)).sort()) {
    db.exec(readFileSync(new URL("../migrations/" + file, import.meta.url), "utf8"));
  }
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

const setup = () => {
  const env = base();
  // b is a teammate the admin (a) has invited.
  env.DB.raw.exec("INSERT INTO invites (email, invited_at) VALUES ('b@example.com', 1)");
  return env;
};

const base = () => ({
  DB: d1() as any,
  GOOGLE_CLIENT_ID: "client",
  GOOGLE_CLIENT_SECRET: "secret",
  ADMIN_EMAIL: "A@example.com",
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

test("sign-in returns the current profile picture", async () => {
  const env = setup();
  const picture = async (claims: object) => {
    const code = new URL((await signIn(env, "a@example.com", claims)).headers.get("location")!).searchParams.get("code");
    return ((await (await post(env, "/auth/token", { code, verifier: VERIFIER })).json()) as { picture: string }).picture;
  };
  assert.equal(await picture({ picture: "https://lh3.googleusercontent.com/a/one" }), "https://lh3.googleusercontent.com/a/one");
  assert.equal(await picture({ picture: "https://lh3.googleusercontent.com/a/two" }), "https://lh3.googleusercontent.com/a/two");
  assert.equal(await picture({}), "");
});

test("refuses strangers, wrong verifiers, foreign redirects and bad identities", async () => {
  const env = setup();
  assert.equal((await signIn(env, "stranger@example.com")).status, 403);
  assert.equal((await signIn(env, "a@example.com", { aud: "someone-else" })).status, 502);
  assert.equal((await signIn(env, "a@example.com", { email_verified: false })).status, 502);
  assert.equal((await signIn({ ...env, ADMIN_EMAIL: "" }, "a@example.com")).status, 403);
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

test("devices that ask get the replaced versions, once", async () => {
  const env = setup();
  const laptop = await session(env, "a@example.com");
  const phone = await session(env, "a@example.com");
  const ask = async (historyAfter?: number, changes: unknown[] = []) =>
    (await (await post(env, "/v1/sync", { cursor: "", changes, historyAfter }, phone)).json()) as any;

  await sync(env, laptop, [entry(900, "typed on the laptop", 1000)]);
  const res = await ask(0, [entry(900, "typed again on the phone", 2000)]);
  assert.deepEqual(res.history.map((v: any) => [v.slotStart, v.text]), [[900, "typed on the laptop"]]);
  assert.deepEqual((await ask(res.historyCursor)).history, []);
  assert.equal((await ask()).history, undefined, "older apps are sent no history");
  assert.equal((await post(env, "/v1/sync", { historyAfter: -1 }, phone)).status, 400);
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

test("erasing removes only the caller's data, history included", async () => {
  const env = setup();
  const a = await session(env, "a@example.com");
  const b = await session(env, "b@example.com");
  await sync(env, a, [entry(900, "first", 1)]);
  const before = await sync(env, a, [entry(900, "second", 2)]);
  await sync(env, b, [entry(900, "keep", 1)]);
  assert.equal((await post(env, "/v1/erase", {})).status, 401);
  assert.equal((await post(env, "/v1/erase", {}, a)).status, 200);
  const count = (sql: string) => env.DB.raw.prepare(sql).all()[0].n;
  assert.equal(count("SELECT count(*) n FROM entries"), 1);
  assert.equal(count("SELECT count(*) n FROM entry_history"), 0);
  // Still signed in, and later edits arrive past the old cursor.
  await sync(env, a, [entry(1800, "new", 3)]);
  assert.equal((await sync(env, a, [], before.cursor)).changes.length, 1);
});

test("only the admin manages members, and removal signs them out", async () => {
  const env = setup();
  const admin = await session(env, "a@example.com");
  const mate = await session(env, "b@example.com");
  const list = async (bearer: string, body?: unknown) => {
    const res = body ? await post(env, "/v1/members", body, bearer) : await call(env, "/v1/members", { headers: { authorization: `Bearer ${bearer}` } });
    return { status: res.status, body: (await res.json()) as any };
  };
  assert.equal((await list(mate)).status, 403);
  assert.equal((await list(mate, { email: "friend@example.com" })).status, 403);
  assert.equal((await call(env, "/v1/members")).status, 401);
  assert.equal((await signIn(env, "c@example.com")).status, 403);

  const added = await list(admin, { email: " C@Example.com " });
  assert.deepEqual(added.body.members.map((m: any) => [m.email, m.joined]), [["b@example.com", 1], ["c@example.com", 0]]);
  assert.equal((await signIn(env, "c@example.com")).status, 302);
  assert.equal((await list(admin, { email: "nonsense" })).status, 400);
  assert.equal((await list(admin, { email: "a@example.com", remove: true })).status, 400);

  await sync(env, mate, [entry(900, "theirs", 1)]);
  await list(admin, { email: "b@example.com", remove: true });
  assert.equal((await post(env, "/v1/sync", {}, mate)).status, 401);
  assert.equal((await signIn(env, "b@example.com")).status, 403);
  assert.equal((await sync(env, admin)).changes.length, 0, "the admin does not see a member's entries");
});

test("settings: newest wins, per user, and erase removes them", async () => {
  const env = setup();
  const a = await session(env, "a@example.com");
  const b = await session(env, "b@example.com");
  const send = async (bearer: string, settings?: unknown) => {
    const res = await post(env, "/v1/sync", { changes: [], settings }, bearer);
    return { status: res.status, settings: ((await res.json()) as any).settings };
  };
  assert.equal((await send(a)).settings, null);
  assert.equal((await send(a, { data: '{"n":1}', updatedAt: 10 })).settings.data, '{"n":1}');
  assert.equal((await send(a, { data: '{"n":2}', updatedAt: 5 })).settings.data, '{"n":1}', "older loses");
  assert.equal((await send(a, { data: '{"n":3}', updatedAt: 20 })).settings.data, '{"n":3}');
  assert.equal((await send(b)).settings, null);
  assert.equal((await send(a, { data: "[1]", updatedAt: 30 })).status, 400);
  assert.equal((await send(a, { data: "x".repeat(9000), updatedAt: 30 })).status, 400);
  await post(env, "/v1/erase", {}, a);
  assert.equal((await send(a)).settings, null);
});
