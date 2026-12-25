import { bindings, defineConfig } from "cf/config";
import * as entrypoint from "./src/index.ts" with { type: "cf-worker" };

// Secrets (GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, ALLOWED_EMAILS) are set with
// scripts/setup-google.sh and are never stored in this repo.
export default defineConfig({
  worker: {
    name: "vigil",
    compatibilityDate: "2026-12-01",
    entrypoint,
    observability: { enabled: true, logs: { enabled: true } },
    env: {
      DB: bindings.d1({ name: "vigil" }),
    },
  },
});
