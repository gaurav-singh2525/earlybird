import { Hono } from "hono";

/** Bindings the Worker receives from Cloudflare (D1, R2, secrets). Filled in Phases 5–6. */
export type Env = Record<string, never>;

/** Every API error uses this shape (README section 16). */
export function errorBody(code: string, message: string) {
  return { error: { code, message } };
}

const app = new Hono<{ Bindings: Env }>();

app.get("/healthz", (c) => c.json({ ok: true }));

app.notFound((c) => c.json(errorBody("not_found", "No route for this path"), 404));

app.onError((err, c) => {
  // Log details for `wrangler tail`; never leak internals to the client.
  console.error("unhandled error", err);
  return c.json(errorBody("internal", "Internal error"), 500);
});

export default app;
