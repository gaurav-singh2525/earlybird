// Runs inside the real Workers runtime (workerd), via @cloudflare/vitest-plugin.
// `exports.default` is our Worker's default export, called like Cloudflare would.
import { exports } from "cloudflare:workers";
import { describe, expect, it } from "vitest";

const BASE = "https://earlybird.test";

describe("worker", () => {
  it("GET /healthz returns ok", async () => {
    const res = await exports.default.fetch(`${BASE}/healthz`);
    expect(res.status).toBe(200);
    expect(res.headers.get("content-type")).toContain("application/json");
    expect(await res.json()).toEqual({ ok: true });
  });

  it("unknown route returns the standard error shape", async () => {
    const res = await exports.default.fetch(`${BASE}/nope`);
    expect(res.status).toBe(404);
    expect(await res.json()).toEqual({
      error: { code: "not_found", message: "No route for this path" },
    });
  });
});
