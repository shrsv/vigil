import type { Env } from "../http.ts";

/** Who a provider says is signing in. The email must be verified. The picture
 *  is an address, or "" if there is none. */
export type Identity = { subject: string; email: string; name: string; picture: string };

/** A way of signing in. Add one here and the rest of the flow works unchanged. */
export type Provider = {
  configured(env: Env): boolean;
  authorizeURL(env: Env, callback: string, state: string): string;
  identify(env: Env, callback: string, code: string): Promise<Identity>;
};

const google: Provider = {
  configured: (env) => Boolean(env.GOOGLE_CLIENT_ID && env.GOOGLE_CLIENT_SECRET),

  authorizeURL(env, callback, state) {
    const url = new URL("https://accounts.google.com/o/oauth2/v2/auth");
    url.search = new URLSearchParams({
      client_id: env.GOOGLE_CLIENT_ID!,
      redirect_uri: callback,
      response_type: "code",
      scope: "openid email profile",
      prompt: "select_account",
      state,
    }).toString();
    return url.toString();
  },

  async identify(env, callback, code) {
    const res = await fetch("https://oauth2.googleapis.com/token", {
      method: "POST",
      body: new URLSearchParams({
        client_id: env.GOOGLE_CLIENT_ID!,
        client_secret: env.GOOGLE_CLIENT_SECRET!,
        redirect_uri: callback,
        grant_type: "authorization_code",
        code,
      }),
    });
    if (!res.ok) throw new Error(`Google token exchange failed (${res.status})`);
    const { id_token } = (await res.json()) as { id_token?: string };
    // The token came straight from Google over TLS, which OpenID Connect
    // accepts in place of checking its signature. The claims are still checked.
    const part = id_token?.split(".")[1];
    if (!part) throw new Error("Google sent no identity");
    const bytes = Uint8Array.from(atob(part.replace(/-/g, "+").replace(/_/g, "/")), (c) => c.charCodeAt(0));
    const claims = JSON.parse(new TextDecoder().decode(bytes));
    const issuerOK = claims.iss === "https://accounts.google.com" || claims.iss === "accounts.google.com";
    if (!issuerOK || claims.aud !== env.GOOGLE_CLIENT_ID || claims.exp * 1000 < Date.now()) {
      throw new Error("Google identity was not issued for Vigil");
    }
    if (!claims.sub || !claims.email || claims.email_verified !== true) {
      throw new Error("The Google account has no verified email address");
    }
    return {
      subject: String(claims.sub),
      email: String(claims.email).toLowerCase(),
      name: String(claims.name ?? ""),
      picture: typeof claims.picture === "string" && claims.picture.length <= 2000 ? claims.picture : "",
    };
  },
};

export const providers: Record<string, Provider> = { google };
