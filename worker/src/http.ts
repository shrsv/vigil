export type Env = {
  DB: D1Database;
  GOOGLE_CLIENT_ID?: string;
  GOOGLE_CLIENT_SECRET?: string;
  /** Always allowed, and the only one who can invite others. */
  ADMIN_EMAIL?: string;
};

export const json = (body: unknown, status = 200) =>
  Response.json(body, { status, headers: { "cache-control": "no-store" } });

export const fail = (status: number, message: string) => json({ error: message }, status);

const respond = (status: number, title: string, body: string) =>
  new Response(
    `<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>${title}</title>` +
      `<main style="font:17px/1.5 system-ui;margin:3rem auto;max-width:36rem;padding:0 1rem"><h1>${title}</h1>${body}</main>`,
    { status, headers: { "content-type": "text/html; charset=utf-8", "cache-control": "no-store" } },
  );

/** A page of fixed HTML written here, never of anything a request carried. */
export const pageHTML = respond;

/** A small page for the steps that happen in the user's browser. */
export const page = (status: number, message: string) => respond(status, "Vigil", `<p>${escape(message)}</p>`);

const escape = (s: string) => s.replace(/[&<>"]/g, (c) => `&#${c.charCodeAt(0)};`);

const base64url = (bytes: Uint8Array) =>
  btoa(String.fromCharCode(...bytes)).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");

export const randomToken = () => base64url(crypto.getRandomValues(new Uint8Array(32)));

export const sha256 = async (s: string) =>
  base64url(new Uint8Array(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s))));
