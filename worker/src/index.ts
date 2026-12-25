import { authenticate, callback, logout, start, token } from "./auth/flow.ts";
import { providers } from "./auth/providers.ts";
import { fail, json, type Env } from "./http.ts";
import { members } from "./members.ts";
import { home, privacy } from "./pages.ts";
import { erase, sync } from "./sync.ts";

export default {
  async fetch(req: Request, env: Env): Promise<Response> {
    const url = new URL(req.url);
    const auth = url.pathname.match(/^\/auth\/([a-z]+)\/(start|callback)$/);

    if (req.method === "GET") {
      if (url.pathname === "/health") {
        const signIn = Object.entries(providers).filter(([, p]) => p.configured(env)).map(([name]) => name);
        return json({ ok: true, signIn });
      }
      if (auth) return auth[2] === "start" ? start(env, url, auth[1]) : callback(env, url, auth[1]);
      if (url.pathname === "/") return home();
      if (url.pathname === "/privacy") return privacy();
    }
    if (req.method === "POST") {
      if (url.pathname === "/auth/token") return token(env, req);
      if (url.pathname === "/auth/logout") return logout(env, req);
    }
    const signedIn: Record<string, (userId: string) => Promise<Response>> = {
      "POST /v1/sync": (userId) => sync(env, req, userId),
      "POST /v1/erase": (userId) => erase(env, userId),
      "GET /v1/members": (userId) => members(env, req, userId),
      "POST /v1/members": (userId) => members(env, req, userId),
    };
    const route = `${req.method} ${url.pathname}`;
    if (Object.hasOwn(signedIn, route)) {
      const userId = await authenticate(env, req);
      return userId ? signedIn[route](userId) : fail(401, "sign in again");
    }
    return fail(404, "not found");
  },
};
