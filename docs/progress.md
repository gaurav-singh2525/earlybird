# Earlybird progress

This file is the memory of the project. Read the **Resume here** block first.

---

## Resume here

| | |
| --- | --- |
| **Started** | 2026-12-06 |
| **Target** | Core product in ~25 days (see the schedule below) |
| **Current phase** | Phase 1: specification, seed data and repo |
| **Last finished chunk** | 1.1: git init + repo skeleton (`docs/learn/01-repo-foundations.md`) |
| **Next chunk** | 1.2: Go module + `earlybird` CLI skeleton (subcommands stubbed), wire `make lint` / `make test` for Go |
| **Waiting on the user** | Push commit `e2764f5` (Claude's push is blocked by permissions); go-ahead for chunk 1.2 |

### Open questions

1. Claude cannot read or write `.env*` files (deny rule) and cannot `git push` (permission denied).
   The user pushes; Claude commits only after approval.

---

## Schedule (25 days, compressed from the README's 8 weeks)

The README plans ~160 hours. 25 days means ~6 h/day, so we split the work in two:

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
| 2026-12-06 | Python 3.12 via `uv` (system has 3.14); pnpm via corepack; Wrangler per-project | Matches README; pinned versions |
| 2026-12-06 | No Claude attribution in commits for now (user adds "assisted by Claude" later) | User preference |
| 2026-12-06 | Agent instructions live in `CLAUDE.local.md`, gitignored (`CLAUDE.md` removed from the repo in the 2nd commit; still in history of `e2764f5`) | User wants AI tooling private for now |
| 2026-12-06 | Empty component folders are not pre-created; each appears with real content in its chunk | Avoids placeholder noise |

---

## Phase checklists (from README section 24)

### Phase 1: specification, seed data and repo

Chunks:

- [x] 0. Context system: `CLAUDE.local.md` (local only), this file, `docs/learn/00-big-picture.md`
- [x] 1.1 git init, repo skeleton per section 6, MIT LICENSE, `.gitignore`, `.env.example`, Makefile
- [ ] 1.2 Go module + `earlybird` CLI skeleton (subcommands stubbed), `make lint` / `make test`
- [ ] 1.3 Worker, web and agent skeletons with empty tests (TS + Python toolchains)
- [ ] 1.4 CI workflow (`ci.yml`) running lint + tests for Go, TS, Python
- [ ] 1.5 `docs/architecture.md`, ADR-0001 (zero cost), ADR-0002 (official ATS APIs only)
- [ ] 1.6 `data/companies.yaml` schema + `earlybird validate-companies`
- [ ] 1.7 `data/cities.yaml`, `data/skills.yaml` first versions
- [ ] 1.8 `scripts/seed_candidates.py` (probe ATS slugs, output review CSV)
- [ ] 1.9 Interview guide `docs/research/guide.md` + labelling helper

README items:

- [ ] Repo skeleton per section 6; `CLAUDE.md`; MIT license; `.env.example`; CI running lint + empty tests for Go, TS, Python.
- [ ] `docs/architecture.md` summarizing section 4; ADR-0001 (zero-cost architecture), ADR-0002 (official ATS APIs only).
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
- Built the context system: `CLAUDE.md` (session + teaching protocol), this file, `docs/learn/`.
- Wrote `docs/learn/00-big-picture.md`: the whole architecture, the life of one job, why each tool.
- Toolchain on this machine: Go 1.26, Python 3.14, Node 24, Docker, make, git, gh present;
  `uv`, `pnpm`, `wrangler` missing.
- Next: answer the open questions, then chunk 1.1.

### 2026-12-06: session 1 (continued), chunk 1.1

- Repo answers: GitHub `gaurav-singh2525/earlybird` (public, empty); install uv + pnpm; Python 3.12.
- Installed uv 0.13.13, Python 3.12.16 (uv-managed), pnpm 12.26.0 (corepack).
- `git init -b main`, remote `origin` set. Added LICENSE (MIT), `.gitignore`, Makefile (`help`/`lint`/`test` stubs).
- `.env.example` blocked by a Claude Code `.env*` deny rule; content handed to the user to copy.
- Learned: monorepo rationale, secrets placement, lockfiles, Makefile as the single entry point (`docs/learn/01-repo-foundations.md`).
- First commit `e2764f5` (no attribution, per user). `.env.example` copied in by the user (42 lines, verified via git). Push left to the user.
- Moved `CLAUDE.md` → `CLAUDE.local.md` (gitignored) at the user's request. README still lists `CLAUDE.md` in sections 3.3/6; left unchanged pending user decision.
