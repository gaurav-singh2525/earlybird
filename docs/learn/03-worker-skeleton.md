# 03: The Cloudflare Worker skeleton

Chunk 1.3a. A Worker with `/healthz` and a standard error shape, tested inside the real
Workers runtime, plus the shared TypeScript tooling (pnpm workspace, ESLint, Prettier).

```
package.json, pnpm-workspace.yaml, pnpm-lock.yaml    pnpm workspace root (shared TS tooling)
eslint.config.js, .prettierrc.json, .prettierignore  lint + format rules for all TS packages
worker/
├── wrangler.toml            Worker config: name, entry file, compatibility date, (later) bindings
├── src/index.ts             Hono app: GET /healthz, JSON 404, JSON 500
├── src/cloudflare-env.d.ts  tells TypeScript what our Worker exports
├── test/index.test.ts       tests that run inside workerd
├── vitest.config.ts         wires Vitest to the Workers runtime
└── tsconfig.json
```

Try it: `make dev-worker`, then `curl localhost:8787/healthz`.

---

## 1. What a Worker actually is

A Worker is **a function that handles HTTP requests**, run by Cloudflare in data centres
around the world. You deploy code; Cloudflare runs it close to whoever sends the request.

**Under the hood: V8 isolates, not containers.**

| | Container / VM (e.g. a VPS, Lambda) | Worker (isolate) |
| --- | --- | --- |
| Unit | A whole OS process or VM per app | A sandbox *inside* one V8 engine process, shared by thousands of Workers |
| Cold start | Hundreds of ms to seconds | About a few milliseconds |
| Memory | Hundreds of MB | ~128 MB limit per isolate |
| APIs | Full OS, filesystem, any language | Web-standard JS APIs only (`fetch`, `Request`, `Response`, `crypto.subtle`, streams) |

V8 (Chrome's JavaScript engine) can run many **isolates**: separate heaps that can't
see each other's memory. Starting one is cheap, which is why Cloudflare can offer
a free tier of 100,000 requests/day: idle Workers cost them almost nothing.

The trade-off: **it's not Node.js.** No `fs`, no long-running processes, CPU time
limits per request. That suits us. The Worker only does short jobs: answer an API call,
handle a Telegram update, render one job page.

**The request lifecycle:** request arrives at the nearest Cloudflare location → runtime
finds (or starts) an isolate with our code → calls our exported `fetch(request, env, ctx)` →
we return a `Response`. There's no `app.listen(3000)`: Cloudflare owns the server, we only provide the handler.

## 2. Bindings: how a Worker reaches storage

A Node server connects to Postgres with a URL and password. A Worker instead receives
**bindings** in the `env` parameter: `env.DB` (D1), `env.PUBLIC` (R2), `env.TELEGRAM_BOT_TOKEN` (a secret).
They're declared in `wrangler.toml` and injected by the runtime.

Why that's better: no credentials in code, no connection pools, and the runtime enforces
that the Worker can only touch what it was given (least privilege again). We add them in
Phases 5–6; today `Env` is empty.

## 3. `wrangler.toml` and the compatibility date

Wrangler is Cloudflare's CLI: `wrangler dev` (local), `wrangler deploy`, `wrangler d1 …`, `wrangler secret put`.
It reads `wrangler.toml`.

**`compatibility_date = "2026-12-01"`** is the most interesting line. Cloudflare sometimes
fixes runtime behaviour in ways that could break existing code. Instead of breaking everyone,
each Worker says "behave like the platform did on this date". New behaviour only applies when
*you* bump the date. It's a version pin for the runtime itself.

We picked 2026-12-01 because the local runtime (`workerd 1.20261201.1`; its version *is* a date)
supports up to that date. A date newer than the local runtime would make local tests
lie about production.

## 4. Hono: the router

Hono maps routes to handlers: `app.get("/healthz", c => c.json({ok: true}))`.
The exported `app` *is* the Worker: Hono implements `fetch(request, env, ctx)`.

**Why Hono and not Express?** Express is built on Node's `http` module, which doesn't
exist in Workers. Hono is built on web standards (`Request`/`Response`), is tiny,
and runs unchanged on Workers, Deno, Bun and Node. It also types `c.env` from our `Env`,
so `c.env.DB` will be type-checked.

**The error contract (blueprint §16):** every error is `{ "error": { "code", "message" } }`.
`notFound` and `onError` enforce it globally, so no route can accidentally return an HTML
stack trace. `onError` logs the real error (visible via `wrangler tail`) but sends the client
only "Internal error". Leaking internals helps attackers.

## 5. Testing inside the real runtime

`@cloudflare/vitest-plugin` runs our tests **inside workerd**, the open-source runtime that
powers Workers (via Miniflare, the local simulator), configured from the same `wrangler.toml`.
In the test, `exports.default.fetch(url)` calls our Worker exactly as Cloudflare would.

Why not just run tests in Node? Node has APIs Workers lack (and vice versa). Code that
uses `fs` or `Buffer` would pass in Node and crash in production. Testing in the real
runtime removes that whole class of "works in tests, fails in prod" bugs. Later, the same
plugin gives each test fresh, isolated D1/R2 storage.

**A real-world lesson from this chunk:** the blueprint names `vitest-pool-workers` + Miniflare.
On install, pnpm reported that package as **deprecated: renamed to `@cloudflare/vitest-plugin`**.
We read the new package's type definitions to learn its API (`cloudflareTest({ wrangler: { configPath } })`)
instead of guessing. Blueprints age; verify against the actual package.

## 6. TypeScript setup

- `tsc --noEmit`: we use TypeScript **only as a checker**. Wrangler (via esbuild) strips types
  and bundles; `tsc` just proves the types are sound. That's the `lint-worker` target.
- `strict` + `noUncheckedIndexedAccess`: `arr[0]` is typed `T | undefined`, which forces us to
  handle missing values. That's important when parsing ATS JSON we don't control.
- **Declaration merging** (`cloudflare-env.d.ts`): `@cloudflare/workers-types` declares an empty
  `Cloudflare.GlobalProps` interface. We declare it again with `mainModule: typeof import("./index")`,
  and TypeScript merges both declarations, so `exports.default.fetch` is typed in tests.
- **TypeScript 6.0, not 7.** TS 7 (the new compiler rewritten in Go) is out, but `typescript-eslint`
  supports only up to 6.0. We pinned `~6.0.3`. "Latest of everything" doesn't always fit together;
  peer-dependency ranges tell you what does.

## 7. The pnpm workspace and supply-chain safety

`pnpm-workspace.yaml` lists the TS packages (`worker`, and `web` in 1.3b). One `pnpm install`
at the root installs everything, with **one lockfile**. Shared tools (TypeScript, ESLint,
Prettier) are root dev-dependencies, so worker and web can never drift to different versions.

**`allowBuilds`:** npm packages can run scripts on install, a classic supply-chain attack
vector (a compromised package runs code on your laptop and in CI). pnpm blocks all install
scripts unless explicitly allowed. We allowed exactly two, `esbuild` and `workerd`, which
need them to set up their native binaries. The allow-list is in git, so adding to it is a reviewable change.

## 8. Lint layers for TypeScript

| Check | Catches |
| --- | --- |
| Prettier `--check` | Formatting (TS's equivalent of gofmt) |
| ESLint + typescript-eslint | Likely bugs: unused variables, unsafe patterns |
| `tsc --noEmit` | Type errors |

We planted a misformatted file with an unused variable and confirmed both Prettier and ESLint
flagged it. A check you've never seen fail isn't proven to work.

`make lint` also caught a stray leading space in `pipeline/cmd/earlybird/main.go` that had
reached a commit. That's exactly why CI (chunk 1.4) will run the same `make lint`: it stops this before merge.

---

## Check yourself

1. Why can a Worker start in milliseconds when a container takes seconds? What do we give up for that?
2. Where does `env.DB` come from, and why is that safer than a connection string in code?
3. Cloudflare changes how `fetch` handles a header. Does our deployed Worker break? Why not?
4. Why does `app.listen()` not exist in our code?
5. Give an example of a bug that tests in Node would miss but tests in workerd would catch.
6. Why do we run `tsc` with `--noEmit`? Who actually turns our TS into JS?
7. What attack does pnpm's `allowBuilds` defend against?
