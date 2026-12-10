# Earlybird progress

This file is the memory of the project. Read the **Resume here** block first.

---

## Resume here

| | |
| --- | --- |
| **Started** | 2026-12-06 |
| **Target** | Core product in ~25 days (see the schedule below) |
| **Current phase** | Phase 1: specification, seed data and repo |
| **Last finished chunk** | 1.6: `companies.yaml` schema + `earlybird validate-companies` (`docs/learn/08-validate-companies.md`); on branch `feat/validate-companies`, awaiting review |
| **Next chunk** | 1.7: `data/cities.yaml`, `data/skills.yaml` first versions (+ validation) |
| **Waiting on the user** | Review + commit approval for 1.6; push + PR + squash-merge; go-ahead for 1.7. Optional: `nvm install 24` |

### Open questions

1. Maintainer workflow: the coding agent commits only after approval, on a branch; the maintainer
   pushes, opens the PR and squash-merges. `.env*` files are edited by the maintainer only.
2. `keepalive.yml` (blueprint §6) plans a weekly commit to `main`, which the ruleset blocks.
   Decide when building it (e.g. re-enable workflows via the API instead of committing).

---

## Schedule (25 days, compressed from the blueprint's 8 weeks)

The blueprint plans ~160 hours. 25 days means ~6 h/day, so we split the work in two:

- **Code work** (what we build together), done in the order below.
- **Calendar or human work** that runs in parallel and cannot be compressed:
  48 h of scheduled runs, 7 days of runs before launch, labelling 300 jobs,
  reviewing 1,500 company boards, student interviews, beta users.

| Days | Phase | Notes |
| --- | --- | --- |
| 1–3 | 1. Repo, CI, data files, seed script | Human starts: company lists, labelling |
| 4–7 | 2. Ingestion core (Greenhouse, Lever, Ashby, state, scheduler, `poll.yml`) | Needs Cloudflare account (R2) by day 6 |
| 8–10 | 3. More adapters + relevance filter | |
| 11–13 | 4. Extraction + eval | Needs LLM key; ~100 labels |
| 14–17 | 5. Publish + website + Worker pages | |
| 18–21 | 6. Telegram alerts + channels | Needs bot + channels |
| 22–23 | 7. Onboarding agent | Stretch if behind |
| 24–25 | 9. Hardening; 8 as prompt-export only | |

If we fall behind, cut in this order: Phase 8 on-device AI → Phase 7 agent (keep manual PRs) → digest mode.

---

## Decisions (small ones; big ones get an ADR in `docs/adr/`)

| Date | Decision | Why |
| --- | --- | --- |
| 2026-12-06 | Progress and context live in this file + `docs/learn/` | Sessions may be days apart |
| 2026-12-06 | Repo: github.com/gaurav-singh2525/earlybird (public), branch `main` | Public = free Actions minutes |
| 2026-12-06 | Python 3.12 via `uv` (system has 3.14); pnpm via corepack; Wrangler per-project | Matches blueprint; pinned versions |
| 2026-12-06 | No AI co-author trailers in commits for now; attribution added later by the maintainer | Maintainer preference |
| 2026-12-06 | Coding-agent instruction files are local-only and gitignored (blueprint §1.12); `CLAUDE.md` removed in commit `31f5a5c` | A personal workflow must not load into contributors' agents |
| 2026-12-06 | Go CLI uses stdlib `flag` (one FlagSet per subcommand), not Cobra | 7 flat commands run by CI; avoid deps |
| 2026-12-06 | Go lint = gofmt + go vet + staticcheck (pinned via `go.mod` `tool` directive) | No global installs; same version everywhere |
| 2026-12-06 | Exit codes: 0 ok, 1 failure, 2 usage | Unix/`flag` convention |
| 2026-12-07 | pnpm workspace at repo root for TS packages; shared TypeScript/ESLint/Prettier versions | One lockfile, no version drift between worker and web |
| 2026-12-07 | Worker tests use `@cloudflare/vitest-plugin` (renamed from deprecated `vitest-pool-workers`) | Tests run in real workerd |
| 2026-12-07 | TypeScript pinned `~6.0.3` (not 7) | typescript-eslint supports TS < 6.1 |
| 2026-12-07 | `compatibility_date = 2026-12-01` | Newest date the local workerd supports |
| 2026-12-07 | pnpm `allowBuilds`: only esbuild, workerd | Install scripts are a supply-chain risk; explicit allow-list |
| 2026-12-07 | Web = static SPA (Vite 8, React 19); Worker SSR only for share-preview pages | Free CDN hosting; crawlers need HTML |
| 2026-12-07 | Web tests: Vitest + jsdom + Testing Library, no Vitest globals (explicit `afterEach(cleanup)`) | Same runner as Worker; explicit imports |
| 2026-12-07 | ESLint `defineConfig` from `eslint/config` (not deprecated `tseslint.config`) | Follow current API |
| 2026-12-07 | `.nvmrc` = 24 | One Node major for laptop and CI |
| 2026-12-08 | Agent: uv project, `uv_build` backend with `module-root = ""` (package at `agent/onboard/` per blueprint §6) | Tests import the package like production |
| 2026-12-08 | Makefile runs `uv run --locked` | Stale lockfile fails instead of silently re-resolving |
| 2026-12-08 | Ruff rules E, W, F, I, B, UP; line length 100 | One fast tool for lint + format |
| 2026-12-08 | First agent code is `slug_candidates` (blueprint §14.3), heuristic two-label suffix list | Probes are validated by real API calls; no PSL dependency yet |
| 2026-12-08 | Build spec moved to `docs/blueprint.md`; new public `README.md` for visitors | The spec opened with agent instructions; the repo front page should introduce the project |
| 2026-12-09 | CI = one `ci.yml`: `changes` job → `go` / `ts` / `agent` jobs calling `make` targets → `ci-ok` gate | Makefile stays the source of truth; one required check survives skipped jobs |
| 2026-12-09 | Path filter is a `git diff HEAD^1` shell step on PRs; pushes to main run everything | No third-party action holding the token; main keeps the shared caches warm |
| 2026-12-09 | Actions pinned to commit SHAs; `permissions: contents: read`; `persist-credentials: false`; per-job timeouts | Supply-chain safety (tag repointing), least privilege |
| 2026-12-09 | Runner pinned to `ubuntu-24.04`; uv pinned `0.13.13` in CI; Go from `go.mod`, Node from `.nvmrc`, pnpm from `packageManager` | One version source per tool; no surprise image upgrades |
| 2026-12-09 | `main` protected by ruleset: PR required (0 approvals), `CI result` required (GitHub Actions source, up to date), linear history, squash/rebase only, no force push/deletion; admin bypass for PRs only | Every change passes CI; solo maintainer can still merge; history never rewritten |
| 2026-12-09 | ADRs: Nygard format + "Alternatives considered", append-only (supersede, never rewrite); index + template in `docs/adr/README.md` | Keeps the reasoning history; answers "why not X?" up front |
| 2026-12-09 | `docs/architecture.md` is the current-state map (status column per component); blueprint stays the spec | One question per document, so neither goes stale |
| 2026-12-09 | YAML library `go.yaml.in/yaml/v3` v3.0.6, not `gopkg.in/yaml.v3` (blueprint §5 updated) | Original repo archived since 2022; same API, maintained by the YAML org |
| 2026-12-09 | `companies.yaml` rules: all fields strings; unknown keys rejected; `(ats, board)` unique case-insensitively; `domain` not unique; board charset allowlist (DNS label for Recruitee/Workable); `verified_at` ≤ today + 1 day | Avoid YAML implicit typing; catch typos; no double polling; board is part of a URL; IST vs UTC |
| 2026-12-09 | Validation reports all problems as `path:line: …`; board reachability deferred to `validate-board` (Phase 2) | One CI run shows everything; schema check stays offline and deterministic |
| 2026-12-06 | Empty component folders are not pre-created; each appears with real content in its chunk | Avoids placeholder noise |

---

## Phase checklists (from blueprint §24)

### Phase 1: specification, seed data and repo

Chunks:

- [x] 0. Context system: local agent instructions (gitignored), this file, `docs/learn/00-big-picture.md`
- [x] 1.1 git init, repo skeleton per section 6, MIT LICENSE, `.gitignore`, `.env.example`, Makefile
- [x] 1.2 Go module + `earlybird` CLI skeleton (subcommands stubbed), `make lint` / `make test`
- [x] 1.3a Worker skeleton: TypeScript + Hono + Wrangler + Vitest, `/healthz` route, one test
- [x] 1.3b Web skeleton: React + Vite + TypeScript, one component test
- [x] 1.3c Agent skeleton: Python 3.12 via uv, pytest, ruff, one test
- [x] 1.4 CI workflow (`ci.yml`) running lint + tests for Go, TS, Python
- [x] 1.5 `docs/architecture.md`, ADR-0001 (zero cost), ADR-0002 (official ATS APIs only)
- [x] 1.6 `data/companies.yaml` schema + `earlybird validate-companies`
- [ ] 1.7 `data/cities.yaml`, `data/skills.yaml` first versions
- [ ] 1.8 `scripts/seed_candidates.py` (probe ATS slugs, output review CSV)
- [ ] 1.9 Interview guide `docs/research/guide.md` + labelling helper

Blueprint items:

- [x] Repo skeleton per section 6; MIT license; `.env.example`; CI running lint + empty tests for Go, TS, Python.
- [x] `docs/architecture.md` summarizing section 4; ADR-0001 (zero-cost architecture), ADR-0002 (official ATS APIs only).
- [ ] Seed `data/companies.yaml` via `scripts/seed_candidates.py`. Target ≥ 500 validated boards.
- [ ] `data/cities.yaml`, `data/skills.yaml` first versions.
- [ ] HUMAN: talk to 15–20 students; summarize in `docs/research/interviews.md` (no personal data).
- [ ] HUMAN (with helper script): label the first 100 relevant job descriptions in `evals/labeled/`.

Acceptance: CI green; `companies.yaml` passes `earlybird validate-companies`; 100 labelled jobs.

### Phase 2: ingestion core

- [ ] `ats` adapters for Greenhouse, Lever, Ashby with recorded fixtures and unit tests.
- [ ] `state` load/save with ETag conditional writes (R2 via S3 API; MinIO locally).
- [ ] `scheduler` (due boards, adaptive intervals, backoff) and run time budget.
- [ ] Change detection, lifecycle (new/changed/closed), dedupe and repost handling.
- [ ] `poll.yml` every 15 minutes with `concurrency` and job timeout; writes `meta/health.json` to R2.

Acceptance: 48 h of scheduled runs without overlap or failure; health file shows boards polled; integration test proves a disappearing job is closed only after a successful fetch; median runtime < 10 min for 1,000 boards.

### Phase 3: more sources and relevance

- [ ] SmartRecruiters, Workable, Recruitee adapters (verify endpoints; fixtures).
- [ ] `contract.yml` daily live checks.
- [ ] Relevance prefilter (section 9.1) with table-driven tests; 200-job sample report.
- [ ] Grow `companies.yaml` to ≥ 1,500 validated boards.

Acceptance: relevance precision ≥ 90% on the 200-job sample; all six adapters pass fixtures and live contract checks.

### Phase 4: extraction and evaluation

- [ ] Rules extractor (section 9.2) with tests per pattern.
- [ ] LLM fallback client with budgets, 429 handling, quote verification, cache by content hash.
- [ ] `earlybird eval` + `eval.yml` + baseline.
- [ ] Label up to 300 jobs total (`scripts/label.py`).

Acceptance: eval meets section 9.4 targets (or documents the gap); zero accepted LLM fields with non-verbatim quotes; LLM usage within budget.

### Phase 5: publishing and website

- [ ] `publish` step writing all objects in section 10, uploading only changed objects.
- [ ] Web app: feed with filters (URL state), job page hydration, track page, coverage, about/privacy/bot.
- [ ] Worker: `/jobs/:id`, `/companies/:id` SSR with OG tags, edge caching; `/healthz`.
- [ ] Cloudflare Pages + Worker deployed.

Acceptance: Lighthouse mobile perf ≥ 85, a11y ≥ 90; WhatsApp preview correct; data < 30 min old.

### Phase 6: Telegram alerts and channels

- [ ] D1 migrations; subscription API with validation and signed edit links.
- [ ] Telegram webhook: linking, commands, inline buttons.
- [ ] `notify`: matching, caps, idempotent reservation, rate limiting, digest mode.
- [ ] Public channel posting with `channel_posts` idempotency.
- [ ] Alert builder page with live preview.
- [ ] Private beta: 30–50 users.

Acceptance: rerun sends zero duplicates; crash mid-send + rerun sends each alert exactly once; alerts within 30 min of `first_seen_at`; "Not relevant" recorded.

### Phase 7: company onboarding agent

- [ ] Request API and `/request` page with status lookup.
- [ ] LangGraph agent with tools, limits and tests on all fixture scenarios.
- [ ] `onboard.yml` hourly; daily PR with evidence; CI validation; merge-triggered status update.

Acceptance: 10 real requests end to end; no mismatched boards added; clear reasons for unsupported.

### Phase 8: application helper and polish

- [ ] Local resume parsing and editable items (IndexedDB).
- [ ] Prompt export; on-device mode when available; client-side claim check.
- [ ] "Report a problem" flow and admin feedback report.
- [ ] Fix top beta issues.

Acceptance: resume text never in network requests (Playwright); on-device mode hides when unavailable; claim check rejects fabricated numbers.

### Phase 9: hardening and launch

- [ ] Monitoring per section 19.
- [ ] Free-tier guardrails verified; `docs/setup/limits.md`.
- [ ] Rate limits, optional Turnstile, final privacy page, blocklist process.
- [ ] README badges; docs complete; demo GIF.
- [ ] HUMAN: launch posts and outreach.

Acceptance: 7 days of runs with ≥ 95% success; CI green; public URLs live; 100 users with alerts.

---

## Phase reports

(One per finished phase: what was built, how it was tested, known gaps, free-tier usage observed.)

---

## Session log

### 2026-12-06: session 1

- Read the README blueprint. The project folder was empty; copied `README.md` in.
- Built the context system: local agent instructions (session + teaching protocol), this file, `docs/learn/`.
- Wrote `docs/learn/00-big-picture.md`: the whole architecture, the life of one job, why each tool.
- Toolchain on this machine: Go 1.26, Python 3.14, Node 24, Docker, make, git, gh present;
  `uv`, `pnpm`, `wrangler` missing.
- Next: answer the open questions, then chunk 1.1.

### 2026-12-06: session 1 (continued), chunk 1.1

- Repo answers: GitHub `gaurav-singh2525/earlybird` (public, empty); install uv + pnpm; Python 3.12.
- Installed uv 0.13.13, Python 3.12.16 (uv-managed), pnpm 12.26.0 (corepack).
- `git init -b main`, remote `origin` set. Added LICENSE (MIT), `.gitignore`, Makefile (`help`/`lint`/`test` stubs).
- `.env.example` written by the maintainer (agent tooling does not touch `.env*` files).
- Learned: monorepo rationale, secrets placement, lockfiles, Makefile as the single entry point (`docs/learn/01-repo-foundations.md`).
- First commit `e2764f5` (no attribution, per user). `.env.example` copied in by the user (42 lines, verified via git). Push left to the user.
- Agent instructions moved to a gitignored local file so contributors' agents are not given this maintainer's workflow. blueprint §1.12, 3.3, 6 and 24 updated to match; tracked docs use neutral wording.

### 2026-12-06: session 1 (continued), chunk 1.2

- `pipeline/` Go module (`github.com/gaurav-singh2525/earlybird/pipeline`, go 1.26).
- `earlybird` CLI: 7 stubbed subcommands (poll, extract, publish, notify, validate-companies,
  validate-board, eval); dispatch in `cmd/earlybird/commands.go`; signal-aware context in `main.go`.
- Tests: table-driven `run()` tests, `go test -race` passes, 89% coverage (only `main()` untested).
- Makefile: `lint-go`, `test-go`, `build-go`, `fmt-go`; `make lint` / `make test` green.
  Verified lint fails on a misformatted file.
- Learned: cmd/ vs internal/, testable `run()`, exit codes, graceful shutdown, vet/staticcheck, race detector.
- Chunk 1.3 split into 1.3a (Worker), 1.3b (web), 1.3c (agent) at the user's request.
- All commits pushed (`origin/main` = `93f4903`). Session paused by the user; resume at chunk 1.3a.

### 2026-12-07: session 2, chunk 1.3a

- pnpm workspace root (`package.json`, `pnpm-workspace.yaml`), shared ESLint (flat config) + Prettier.
- `worker/`: Hono app with `GET /healthz`, JSON 404/500 in the blueprint §16 error shape; `wrangler.toml`
  (compat date 2026-12-01); Vitest tests run inside workerd (2 passing); `tsc --noEmit` clean.
- Verified: Prettier + ESLint catch a planted violation; `wrangler dev` serves `/healthz` and JSON 404.
- Found and fixed (gofmt) a stray leading space in `pipeline/cmd/earlybird/main.go` that had been committed.
- Makefile: `setup`, `lint-ts`, `fmt-ts`, `lint-worker`, `test-worker`, `dev-worker`; `make lint` / `make test` green.
- Learned: isolates vs containers, bindings, compatibility dates, Hono vs Express, testing in the real
  runtime, declaration merging, peer-dependency ranges, pnpm build-script allow-list.

### 2026-12-07: session 2 (continued), chunk 1.3b

- `web/`: Vite 8 + React 19 app shell (`App`), `main.tsx` mount, `index.html`; build = 68.6 kB gzip.
- Test: Testing Library role query in jsdom (passes; verified it fails on a wrong name).
- ESLint: react-hooks plugin for `web/**` (verified it flags a conditional `useState`); switched to
  ESLint `defineConfig`. Prettier now covers `web/`. Added `.nvmrc`.
- Makefile: `lint-web`, `test-web`, `build-web`, `dev-web`, `build` aggregate. lint/test/build green.
- Node 24.12 < jsdom's declared 24.15: works today; suggested the user upgrade Node 24.
- Learned: SPA vs SSR trade-off, Vite dev vs build, hashed assets, StrictMode, Testing Library philosophy, Rules of Hooks.
- All commits pushed (`origin/main` = `cfa07c5`). Session paused by the user; resume at chunk 1.3c.

### 2026-12-08: session 3, chunk 1.3c

- `agent/`: uv project (Python 3.12.16, `.python-version`, `uv.lock`), package `onboard/`.
- `onboard/slugs.py`: `slug_candidates(name, website)` and `domain_root(website)` (blueprint §14.3 slug probing).
- Tests: 10 parametrized pytest cases pass. Verified ruff flags planted I001/F401 + formatting,
  pytest reports a wrong expectation, and `--locked` rejects a stale lockfile.
- Makefile: `lint-agent`, `test-agent`, `fmt-agent`; `setup` also syncs the agent venv.
  `make lint` / `make test` / `make build` green across Go, Worker, web, agent.
- Learned: virtual envs, uv vs pip/venv/pyenv, pyproject vs lockfile, `--locked`, ruff rule sets, parametrize.
- Moved the build spec `README.md` → `docs/blueprint.md` (git mv, history kept); wrote a public `README.md`;
  rewrote all "README §N" references to "blueprint §N" (code comments, docs, local instructions).
- All commits pushed (`origin/main` = `77b0ffd`). Session paused by the user; resume at chunk 1.4.

### 2026-12-09: session 4, chunk 1.4

- `.github/workflows/ci.yml`: triggers on PR, push to main and manual runs; `changes` path-filter job, then
  `go` / `ts` / `agent` jobs (setup + cache + `make` targets), then a `ci-ok` gate for branch protection.
- Actions at latest releases, pinned by SHA: checkout v7.0.1, setup-go v7.1.0, setup-node v7.2.0,
  pnpm/action-setup v6.1.1 (its own `cache: true`), setup-uv v10.4.2. Inputs checked against each `action.yml`.
- Verified locally: actionlint 1.7.12 + shellcheck: 0 errors; filter logic on 11 sample change lists;
  every `make` target the jobs call passes in CI order. Not yet verified: a real run on GitHub.
- Learned: runners/jobs/steps, merge-commit diffs, required checks vs skipped jobs, `pull_request_target`
  risk, SHA pinning, lockfile-keyed caches, `concurrency`.
- PR #1 merged; CI green on the PR run (5 jobs, 1m08s) and on `main` (58s). Caches saved on `main`:
  Go 74 MB, pnpm 138 MB, uv 11 MB.
- Ruleset `main` created by the maintainer and read back via the API (matches the decision above).
  Repo settings: merge commits off, auto-delete merged branches on.
- README: CI badge (verified the badge URL serves "CI - passing"). Chunk 1.4 done.

### 2026-12-09: session 4 (continued), chunk 1.5

- `docs/architecture.md`: constraints → ADRs, batch/serving halves diagram, components with status,
  read/write ownership per store, one poll run, concurrency, degradation table.
- `docs/adr/`: README (rules, index, template), ADR-0001 zero-cost architecture, ADR-0002 official ATS
  APIs only. Both say what they cost; ADR-0002 states its revisit trigger. Claims checked against
  blueprint §4, §8, §14, §17, §18, §26.
- README links the architecture doc and ADRs. Relative links checked; Mermaid diagram not yet seen
  rendered (check the GitHub preview on the PR).
- Learned: documentation layering, ADR format and append-only rule, decoupling through data,
  defending each decision against its strongest objection.

### 2026-12-09: session 4 (continued), chunk 1.6

- `pipeline/internal/companies`: `Company`, `Parse` (yaml.Node tree → line numbers; unknown/duplicate keys,
  type errors), `Validate` (formats, enums, duplicates, future dates; `today` injected), `Problem`.
- `earlybird validate-companies [-file]`: prints `path:line: company "id": field: msg`, exit 1 on problems.
- `data/companies.yaml`: schema header, no entries yet (seeded in 1.8). `make lint-data` (part of `make lint`);
  CI Go job runs it and now also triggers on `data/`.
- Verified: probe of yaml/v3 typing behaviour before relying on it; 10 valid + 38 problem cases + exact CLI
  output tests; 3 deliberate mutations each caught; coverage 99% (`companies`), 92% (CLI);
  `make lint/test/build` green; actionlint clean.
- Learned: config in git vs DB, report-all validation, YAML implicit typing, allowlists for URL parts,
  checking a dependency is maintained, mutation checks.
