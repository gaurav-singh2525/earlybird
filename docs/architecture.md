# Architecture

A short map of how Earlybird fits together. The full specification is
[`blueprint.md`](blueprint.md) (§4 architecture, §7 data model, §8–12 each stage); the reasons
behind the big choices are in [`adr/`](adr/README.md). This page is kept in step with the code:
the **Status** columns say what exists today.

## 1. Constraints that shape everything

| Constraint | Consequence for the design | Record |
| --- | --- | --- |
| **Costs ₹0 to run** | Free tiers only; no always-on server; batch work in scheduled GitHub Actions, serving on Cloudflare's edge | [ADR-0001](adr/0001-zero-cost-architecture.md) |
| **Official sources only** | Jobs come only from public ATS job-board APIs; every role links to the company's own posting | [ADR-0002](adr/0002-official-ats-apis-only.md) |
| **Privacy by design** | No accounts or passwords; only a Telegram chat ID and a filter are stored; resumes never leave the browser; only public job text goes to an LLM | blueprint §18 |
| **Deterministic first** | Rules do the extraction; an LLM fills gaps and must quote the job text verbatim | blueprint §9 |

## 2. Overview: two halves that meet in storage

The system has a **batch half** that does all the heavy work on a schedule, and a **serving
half** that only reads precomputed results. They never call each other directly; they meet in
R2 (files) and D1 (a small SQLite database).

```mermaid
flowchart LR
  subgraph BATCH["Batch: GitHub Actions (scheduled)"]
    POLL["poll (Go)<br/>fetch boards, diff, dedupe"]
    EXT["extract (Go rules + free LLM)"]
    PUB["publish (Go)<br/>snapshots, per-job JSON, RSS"]
    NOTIFY["notify (Go)<br/>channels + personal alerts"]
    ONB["onboard agent (Python)<br/>hourly, opens PRs"]
  end

  ATS["Public ATS APIs<br/>Greenhouse, Lever, Ashby,<br/>SmartRecruiters, Workable, Recruitee"] --> POLL
  POLL --> EXT --> PUB --> NOTIFY
  STATE[("R2 private<br/>poll state, extraction cache")] <--> POLL
  EXT -->|"public job text only"| LLM["Free LLM tier"]
  PUB --> R2PUB[("R2 public<br/>active.json, jobs/*.json, RSS")]
  NOTIFY -->|"Bot API"| TG["Telegram"]
  NOTIFY <--> D1[("D1<br/>subscriptions, notifications,<br/>requests")]
  ONB --> D1
  ONB -->|"pull request"| REPO["data/companies.yaml"]
  REPO --> POLL

  subgraph SERVE["Serving: Cloudflare"]
    PAGES["Pages<br/>static React app"]
    WORKER["Worker<br/>API, bot webhook,<br/>job pages, health cron"]
  end

  USER["Student"] --> PAGES
  PAGES -->|"fetch JSON"| R2PUB
  USER --> WORKER
  TG -->|"webhook"| WORKER
  WORKER --> D1
  WORKER --> R2PUB
```

## 3. Components

| Component | Runs on | Responsibility | Code | Status |
| --- | --- | --- | --- | --- |
| `earlybird` CLI | GitHub Actions | `poll`, `extract`, `publish`, `notify`, `validate-companies`, `validate-board`, `eval` | [`pipeline/`](../pipeline/) (Go) | `validate-companies` done; other subcommands stubbed |
| Poll workflow | GitHub Actions, every 15 min | `poll → extract → publish → notify` in one job with a time budget | `.github/workflows/poll.yml` | Planned (Phase 2) |
| Onboarding agent | GitHub Actions, hourly | Finds a requested company's job board; opens a PR with evidence | [`agent/`](../agent/) (Python) | Skeleton: slug guessing |
| Web app | Cloudflare Pages | Feed and filters, job tracker, alert builder, request form, application helper | [`web/`](../web/) (React, Vite) | Skeleton: app shell |
| Worker | Cloudflare Workers | REST API, Telegram webhook, server-rendered job/company pages, health cron | [`worker/`](../worker/) (TypeScript, Hono) | Skeleton: `/healthz` |
| D1 | Cloudflare | Subscriptions, notification log, company requests, channel post log | `worker/migrations/` | Planned (Phase 6) |
| R2 private | Cloudflare | Poll state, extraction cache | n/a | Planned (Phase 2) |
| R2 public | Cloudflare (CDN) | Active-jobs snapshot, per-job JSON, RSS, health file | n/a | Planned (Phase 5) |
| CI | GitHub Actions | Lint, test, build on every PR and push to `main` | [`ci.yml`](../.github/workflows/ci.yml) | Done |

## 4. Who reads and writes what

Each store has as few writers as possible, which keeps consistency simple.

| Data | Where | Written by | Read by |
| --- | --- | --- | --- |
| Company boards to poll | `data/companies.yaml` (git) | Humans and the onboarding agent, **only via reviewed PRs** | Pipeline |
| Poll state (per-board ETags, schedule, known jobs) | R2 private `state/state.json.gz` | Pipeline (one writer, ETag-checked) | Pipeline |
| Extraction cache | R2 private | Pipeline | Pipeline |
| Public job data | R2 public | Pipeline `publish` | Web app (browser), Worker |
| Subscriptions (chat ID + filter) | D1 | Worker (form + bot) | Pipeline `notify` |
| Sent-notification log | D1 | Pipeline `notify` | Pipeline `notify` (idempotency) |
| Company requests | D1 | Worker (request form) | Onboarding agent, Worker (status) |

## 5. One poll run

1. Load poll state from R2 private and remember its ETag.
2. Pick the boards that are due (hot every run, warm every 2 h, cold every 12 h, backoff on errors).
3. Fetch them with per-host rate limits and conditional requests; mark jobs new, changed or closed.
   A board that fails to fetch never closes its jobs.
4. Filter for relevance, then extract fields with rules (LLM fallback within a daily budget).
5. Publish only the changed objects to R2 public.
6. Notify matching subscribers and channels; each `(subscription, job)` is reserved in D1 before sending.
7. Save the state with a conditional write on the ETag from step 1, and write `meta/health.json`.

## 6. Concurrency and consistency

- **No overlapping runs:** the poll workflow uses a `concurrency` group without cancellation.
- **Optimistic locking on state:** the conditional write in step 7 fails if anyone else changed the
  state since step 1; the run then aborts without publishing.
- **Exactly-once alerts:** `INSERT OR IGNORE` on the `(subscription_id, job_id)` primary key before
  each send, so a crashed and retried run never double-sends. Channel posts work the same way.

## 7. How it degrades

| If… | Then… |
| --- | --- |
| A run starts late or is skipped | Data is a little older; the next run catches up. Freshness target is 30 min, not real time. |
| An ATS board errors | That board backs off; its jobs stay open until a successful fetch shows them gone. |
| The LLM quota runs out or the provider disappears | Rules-only extraction; jobs still publish and alerts still send. |
| The state write conflicts | The run aborts without publishing; the next run starts from the latest state. |
| Worker request limits get close | Job pages are cached at the edge and feed data comes from R2 via the CDN, not the Worker. |
| Runs stop entirely | The Worker's health cron alerts the admin chat when no run succeeded in 60 minutes. |

## 8. Decisions

- Big decisions: [`adr/`](adr/README.md).
- Small decisions (tool versions, conventions): the decisions table in [`progress.md`](progress.md).
