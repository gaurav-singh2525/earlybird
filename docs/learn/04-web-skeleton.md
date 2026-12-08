# 04: The web app skeleton (React + Vite)

Chunk 1.3b. A React app that renders, builds to static files, and has one component test.
Routing, data fetching and styling (React Router, TanStack Query, Tailwind) come in Phase 5.

```
web/
├── index.html           the one HTML page; loads /src/main.tsx as an ES module
├── src/main.tsx         finds <div id="root"> and mounts React into it
├── src/App.tsx          the app shell (heading + tagline for now)
├── src/App.test.tsx     component test (Testing Library, jsdom)
├── src/test-setup.ts    jest-dom matchers + cleanup between tests
├── vite.config.ts       one config for dev server, build and tests
└── tsconfig.json
```

Try it: `make dev-web` (opens on http://localhost:5173), `make build-web` (writes `web/dist/`).

---

## 1. The big decision: a static single-page app (SPA)

Our site is **static files** (`index.html`, one JS bundle, CSS) on Cloudflare Pages.
The browser downloads them once, then React renders everything on the client,
including filtering the job feed over `active.json.gz` (blueprint §13).

| Option | How it works | Why (not) for us |
| --- | --- | --- |
| **Static SPA** (chosen) | Server sends files; browser renders | Free hosting on a CDN, no server, scales for free. Filtering a few thousand jobs on the client is fast. |
| Server-side rendering everywhere (Next.js etc.) | A server renders HTML per request | Needs a running server (cost, ops). Overkill when the data changes every 15 min, not per user. |
| Static site generator | Pre-render every page at build time | Thousands of job pages rebuilt every 15 min: slow and wasteful. |

**The one gap SPAs have:** when someone shares `/jobs/ab12cd` on WhatsApp, WhatsApp's crawler fetches
the URL and reads the `<meta property="og:…">` tags in the **first HTML response**.
Crawlers don't run JavaScript, so an SPA would show them an empty shell. That's why
the **Worker server-renders `/jobs/:id` and `/companies/:id`** (blueprint §13.1). It's a hybrid:
static for the app, server rendering only where it pays.

## 2. What Vite does (and why it's fast)

Vite has two modes that work very differently:

**Dev (`vite`):** no bundling. Modern browsers understand ES modules (`import x from "./y"`),
so Vite serves each source file on request, translating TSX to JS on the fly.
Change one file → only that module is re-sent → **Hot Module Replacement** swaps it
without a page reload, keeping React state. Older bundlers (webpack) rebuilt a bundle
on every change, which got slow as apps grew.

**Build (`vite build`):** bundles everything for production with **Rolldown** (a Rust bundler,
new in Vite 8): tree-shaking (drop unused code), minification, content-hashed filenames
like `index-D7kecIKQ.js`.

**Why hashed filenames matter:** the file name changes when the content changes, so the CDN
can cache assets **forever** (`Cache-Control: immutable`). A new deploy produces new names;
`index.html` (short cache) points at them. Fast repeat visits with no stale-code risk.

Our current bundle: **68.6 kB gzipped**, almost all React itself. The blueprint's budget is
first paint under 1.5 s on a mid-range Android phone on 4G, so bundle size is something we'll watch.

## 3. React in four lines (`main.tsx`)

```tsx
const root = document.getElementById("root");   // the empty <div> in index.html
if (!root) throw new Error(...);                  // fail loudly, not silently
createRoot(root).render(<StrictMode><App /></StrictMode>);
```

- **Components are functions** that return a description of UI (JSX). React compares the new
  description with the previous one and updates only the changed DOM nodes.
- **`StrictMode`** (dev only) deliberately renders components twice and runs effects twice
  to expose bugs from impure code (e.g. a render that mutates a global). Zero cost in production.
- The `if (!root)` check is there because `getElementById` can return `null`. With `strict` TypeScript
  we must handle that instead of assuming.

## 4. Testing components: jsdom + Testing Library

- **Vitest** runs the test (same runner as the Worker, so one tool to learn).
- **jsdom** is a JavaScript implementation of the browser DOM, running inside Node, so components
  can render without a real browser. Fast, but not a real browser: no layout, no real CSS.
  Real-browser checks come later with Playwright (`make e2e`).
- **Testing Library** philosophy: *test what the user sees, not implementation details.*
  We query `getByRole("heading", { level: 1, name: "Earlybird" })`, the same way a screen
  reader finds it. If a refactor keeps the page identical, the test still passes; if the heading
  stops being a real `<h1>`, it fails. This also nudges us toward the blueprint's accessibility target (≥ 90).
- **Cleanup:** Testing Library unmounts rendered components after each test *only* if Vitest's
  global `afterEach` exists. We keep globals off (explicit imports are easier to follow), so
  `test-setup.ts` registers `afterEach(cleanup)` itself. Without it, tests would leak DOM into each other.

We proved the test can fail: checking for a "Latebird" heading gives
`Unable to find an accessible element with the role "heading"`.

## 5. Lint additions

- `eslint-plugin-react-hooks` enforces the **Rules of Hooks**. React identifies each `useState`
  by **call order**, so a hook inside an `if` would shift the order between renders and mix up state.
  Verified: a planted conditional `useState` is reported as `rules-of-hooks`.
- The plugin is a **root** dev-dependency because `eslint.config.js` lives at the root, and
  pnpm only lets a package import what *it* declares (no "phantom dependencies").
- We moved from `tseslint.config()` to ESLint's own `defineConfig()` after the editor flagged the
  former as deprecated.

## 6. Node version: `engines` and `.nvmrc`

`jsdom@31` declares `engines: node ^24.15 || >=26`. This machine has Node 24.12, so pnpm warned.
`engines` means "the versions the author tests on", not "will definitely crash elsewhere".
Everything passes on 24.12 today, but we shouldn't rely on that.

`.nvmrc` (`24`) records the Node major version for the project. `nvm use` picks it up locally, and the CI
setup (chunk 1.4) will read the same file, so CI always gets the latest 24.x.

## 7. Env variables in the browser

`vite/client` types give `import.meta.env.VITE_*`. Vite **inlines** these values into the bundle
at build time, so anyone can read them in the browser. Only public settings (data URL, API URL,
bot username) may be `VITE_*`; never secrets (note 01).

---

## Check yourself

1. Why can't WhatsApp show a preview for an SPA-only job page, and how does Earlybird solve it?
2. Why is Vite's dev server fast even for a large app? What does it do differently in `build`?
3. Why do production asset names contain a hash, and what caching does that enable?
4. Why does React forbid calling `useState` inside an `if`?
5. Why query by role instead of by CSS class or test ID?
6. What does jsdom *not* do that a real browser does? Name a bug it would miss.
7. Is `VITE_API_BASE_URL` secret? What happens to it at build time?
