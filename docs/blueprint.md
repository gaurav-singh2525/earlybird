# Earlybird

> Roles you are actually eligible for, minutes after they open, straight from the company.
> A free, open-source job and internship radar for Indian CS students and early-career engineers.

`Earlybird` is a working name. Check domain, Telegram handle and GitHub org availability before public launch.

This document is the **complete build blueprint**. The repo's public overview is the top-level `README.md`. It is written so an AI coding agent (Claude Code) or a human engineer can build, test, deploy and launch the whole product phase by phase without other documents. Read the entire file before writing code.

**Hard constraint: the product must cost ₹0 to run.** It uses only free tiers (GitHub Actions on a public repo, Cloudflare Pages / Workers / D1 / R2, Telegram Bot API, a free LLM tier). Every design choice below follows from that constraint. If a change would require a paid service, it is out of scope unless a human approves it.

---

## Table of contents

1. [How to use this file (instructions for the coding agent)](#1-how-to-use-this-file-instructions-for-the-coding-agent)
2. [Product overview](#2-product-overview)
3. [What the finished product looks like](#3-what-the-finished-product-looks-like)
4. [Architecture](#4-architecture)
5. [Tech stack](#5-tech-stack)
6. [Repository layout](#6-repository-layout)
7. [Data model](#7-data-model)
8. [Ingestion: polling ATS job boards](#8-ingestion-polling-ats-job-boards)
9. [Relevance filter and extraction](#9-relevance-filter-and-extraction)
10. [Publishing data](#10-publishing-data)
11. [Matching and alerts](#11-matching-and-alerts)
12. [Telegram bot and public channels](#12-telegram-bot-and-public-channels)
13. [Website](#13-website)
14. [Company onboarding agent](#14-company-onboarding-agent)
15. [Application helper (on-device, optional)](#15-application-helper-on-device-optional)
16. [Cloudflare Worker API](#16-cloudflare-worker-api)
17. [Free-tier budget and guardrails](#17-free-tier-budget-and-guardrails)
18. [Security, privacy and ethics](#18-security-privacy-and-ethics)
19. [Monitoring](#19-monitoring)
20. [Testing and evaluation](#20-testing-and-evaluation)
21. [Configuration and secrets](#21-configuration-and-secrets)
22. [Local development](#22-local-development)
23. [Deployment](#23-deployment)
24. [Phase-by-phase build plan](#24-phase-by-phase-build-plan)
25. [Definition of done](#25-definition-of-done)
26. [Non-goals and guardrails](#26-non-goals-and-guardrails)
27. [Steps only a human can do](#27-steps-only-a-human-can-do)
28. [Open decisions and defaults](#28-open-decisions-and-defaults)
29. [Glossary](#29-glossary)

---

## 1. How to use this file (instructions for the coding agent)

1. **Build in phase order** (section 24). Do not start a phase until the previous phase's acceptance criteria pass.
2. **Track progress** in `docs/progress.md`: copy each phase checklist from section 24, tick items as you finish, and write a short "Phase N report" (what was built, how it was tested, known gaps, free-tier usage observed).
3. **Every phase ends green**: `make lint` and `make test` pass locally and in CI.
4. **Write tests with the code.** Every bug fix gets a regression test.
5. **Zero cost is a requirement, not a preference.** Never add a dependency on a paid service, paid API or always-on server. If you think one is needed, write an ADR in `docs/adr/` and stop for human approval.
6. **Respect free-tier limits** (section 17). Every component that calls a metered service has a budget and degrades gracefully when the budget runs out.
7. **Use only public, official data sources**: the public job-board APIs of applicant tracking systems (section 8). Never scrape LinkedIn, Naukri, Internshala, Indeed or any site that requires login.
8. **Never send user data to an LLM.** Only public job-posting text goes to the hosted LLM. Resumes stay in the user's browser.
9. **No auto-apply.** Earlybird links to official application pages. It never submits anything on a user's behalf.
10. **Secrets never go in the repo.** The repo is public (required for free Actions minutes). All secrets live in GitHub Actions secrets and Cloudflare secrets. Provide `.env.example` with placeholders.
11. **When a step needs a human** (accounts, tokens, bot creation, labeling, outreach; section 27), prepare everything you can (scripts, instructions in `docs/setup/`), then stop and ask.
12. **Keep coding-agent instruction files local.** Files such as `CLAUDE.md` / `CLAUDE.local.md` describe one maintainer's personal workflow and are gitignored, so they never load into a contributor's agent. Shared rules belong in this blueprint (and later `CONTRIBUTING.md`).
13. **Keep this blueprint the source of truth.** If the implementation forces a design change, update the relevant section in the same commit and record an ADR.

Suggested first prompt for the coding agent:

> Read docs/blueprint.md fully. Create `docs/progress.md` with the phase checklists from section 24. Then start Phase 1.

---

## 2. Product overview

### 2.1 Problem

Early-career hiring in India has moved off-campus. Fresher hiring in Indian IT has fallen sharply since FY22, and a growing share of entry-level openings are internships and contract roles. Students now hunt for roles themselves, daily.

Today they:

- follow 10–20 Telegram and WhatsApp job channels that repost roles hours or days late, with noise, ads and occasional scams;
- open each job description to find the line that matters ("2026/2027 batch only", "stipend ₹40k", "India-based candidates only");
- apply late, after roles are flooded.

Meanwhile, most funded startups and many tech companies publish their openings through applicant tracking systems (Greenhouse, Lever, Ashby, SmartRecruiters, Workable, Recruitee) that expose **public, keyless JSON job-board APIs** — the same endpoints their own career pages use.

### 2.2 Solution

Earlybird:

1. **Polls** thousands of company job boards through those public APIs every 15–30 minutes.
2. **Keeps only early-career roles** open to people in India (internships, new-grad, junior, 0–2 years, India-located or remote-eligible).
3. **Extracts** what students care about: role type, eligible graduation batches, experience, stipend or CTC, location, remote policy, skills — with a quote from the description as evidence. Rules first; a free LLM tier only for what rules cannot decide.
4. **Publishes** a clean, fast, searchable website and public Telegram channels per segment.
5. **Alerts** each user privately on Telegram when a new role matches their own filter.
6. **Grows coverage** through a company onboarding agent: users request a company, the agent finds and validates its job board, and opens a pull request that a maintainer merges.
7. **Helps apply** (optional): a fit check and resume-bullet suggestions that run on the user's own device, or a ready-made prompt they can paste into any assistant. Resumes never leave the browser.

### 2.3 Target users

- **Primary:** Indian CS/IT students from 2nd year onward and graduates with 0–2 years of experience looking for internships and first jobs, especially outside top-campus placements.
- **Secondary:** coding clubs and placement cells sharing a feed with their batch.

### 2.4 Core use cases

| ID | Use case | MVP |
| --- | --- | --- |
| UC1 | Browse and filter currently open early-career roles in India / remote-for-India | Yes |
| UC2 | Get a private Telegram alert within ~30 minutes when a matching role opens | Yes |
| UC3 | Follow public Telegram channels per segment (intern, fresher, remote) | Yes |
| UC4 | Open a role page that shows eligibility, stipend and location at a glance, with the official apply link | Yes |
| UC5 | Request a company that is not covered yet | Yes |
| UC6 | Track saved and applied roles (stored in the browser) | Yes |
| UC7 | Prepare an application: fit check and grounded bullets (on-device or prompt export) | Yes (Phase 8, optional if time is short) |
| UC8 | Email alerts, WhatsApp alerts, mobile apps | No |

### 2.5 Principles

1. **Free forever, open source.** MIT-licensed code, no ads, no paywall, no data selling.
2. **Correct over many.** A smaller set of verified, correctly labelled roles beats a huge noisy feed.
3. **Official sources only.** Every role links to the company's own posting.
4. **Privacy by design.** No accounts with passwords, no resumes on servers, minimal personal data (a Telegram chat ID and filters).
5. **Deterministic first.** Rules and code do the work; AI handles only what rules cannot.

---

## 3. What the finished product looks like

### 3.1 User journey (end state)

1. A student lands on `earlybird.example` from a shared job link or a Telegram channel.
2. The home page shows a fast feed of open roles with filter chips: role type (Internship / Full-time), batch (2026 / 2027 / 2028 / Any), location (Bengaluru, Hyderabad, Pune, Delhi NCR, Chennai, Mumbai, Remote-India, …), skills, minimum stipend, company.
3. Each card shows: company, title, role type badge, eligible batches, stipend/CTC, location/remote, posted time ("12 min ago"), and a "Verified from <ATS> board" label.
4. Clicking a card opens `/jobs/<id>`: extracted fields with evidence quotes ("Batch: 2026, 2027 — from: 'open to students graduating in 2026 or 2027'"), a short excerpt, official **Apply on company site** button, Save / Mark applied, Share, and **Prepare application**.
5. **Get alerts** builds a filter and shows a button **Open in Telegram**. The bot confirms: "You'll get roles matching: Internship, 2027 batch, Backend, India or Remote, ₹25k+/month."
6. When a matching role appears, the bot sends it within the next polling cycle, with buttons **Open role**, **Not relevant**, **Mute company**.
7. **Request a company** accepts a company name and website. A few hours later, the company appears in coverage (after the agent's pull request is merged) or the request page says why it could not be added (e.g. "uses an unsupported hiring system").
8. **Prepare application** (on a job page): the student loads their resume once (parsed locally). If Chrome's on-device AI is available, Earlybird shows a fit check and 3–5 suggested bullets, each citing a resume line. Otherwise it offers **Copy prompt**, a grounded prompt to paste into any AI assistant.
9. `/track` lists saved and applied roles stored in the browser, with export to CSV.

### 3.2 Public Telegram channels (end state)

- `@earlybird_internships_in` — internships in India or remote-for-India.
- `@earlybird_freshers_in` — full-time 0–2 years in India or remote-for-India.
- `@earlybird_remote_in` — remote roles open to India.

Post format:

```
🆕 Backend Engineering Intern — Acme
🎓 Batch: 2027, 2028   💰 ₹40,000/month   📍 Bengaluru (hybrid)
🛠 Go, PostgreSQL, Docker
⏱ Posted 9 min ago · Verified from Ashby board
🔗 Details & apply: https://earlybird.example/jobs/ab12cd
```

### 3.3 Repository end state

- Public GitHub repo, MIT license.
- `README.md` (public overview), `docs/blueprint.md` (this file), `docs/` (architecture, ADRs, setup guides, eval reports, privacy policy).
- Scheduled GitHub Actions workflows polling, extracting, publishing and notifying; status badges in the README.
- Website on Cloudflare Pages; Worker serving the API, bot webhook and job pages.
- `data/companies.yaml` with 1,500+ validated boards and a public coverage page.
- `evals/reports/latest.md` with extraction accuracy on a labelled set.

---

## 4. Architecture

### 4.1 Overview

No always-on server. Work happens in scheduled GitHub Actions runs; serving happens on Cloudflare's edge.

```mermaid
flowchart LR
  subgraph GHA["GitHub Actions (public repo, scheduled)"]
    POLL["poll job (Go)<br/>fetch boards, diff, dedupe"]
    EXT["extract (Go rules + free LLM)"]
    PUB["publish (Go)<br/>R2 snapshots, RSS"]
    NOTIFY["notify (Go)<br/>channels + personal alerts"]
    ONB["onboard agent (Python, LangGraph)<br/>hourly, opens PRs"]
  end

  ATS["Public ATS APIs<br/>Greenhouse, Lever, Ashby,<br/>SmartRecruiters, Workable, Recruitee"] --> POLL
  POLL --> EXT --> PUB --> NOTIFY
  STATE[("R2 private bucket<br/>state.json.gz, extraction cache")] <--> POLL
  PUB --> R2PUB[("R2 public bucket<br/>active.json, jobs/*.json, rss")]
  NOTIFY -->|"Bot API"| TG["Telegram<br/>public channels + private chats"]
  NOTIFY -->|"read subscriptions,<br/>write sent log"| D1[("Cloudflare D1<br/>subscriptions, requests,<br/>notifications")]
  EXT -->|"public job text only"| LLM["Free LLM tier"]
  ONB --> D1
  ONB -->|"pull request"| REPO["data/companies.yaml"]
  REPO --> POLL

  USER["Student browser"] --> PAGES["Cloudflare Pages<br/>static React app"]
  PAGES -->|"fetch"| R2PUB
  USER -->|"API, job pages"| WORKER["Cloudflare Worker<br/>API, bot webhook, SSR job pages,<br/>health cron"]
  WORKER --> D1
  WORKER --> R2PUB
  TG -->|"webhook"| WORKER
```

### 4.2 Components

| Component | Runs on | Responsibility |
| --- | --- | --- |
| `earlybird` CLI (Go) | GitHub Actions | `poll`, `extract`, `publish`, `notify`, `validate-board`, `eval` subcommands |
| Poll workflow | GitHub Actions, every 15 min | Runs `poll → extract → publish → notify` in one job with a time budget |
| Onboard workflow | GitHub Actions, hourly | Runs the Python onboarding agent over pending company requests; opens pull requests |
| Web app (React + Vite, static) | Cloudflare Pages | Feed, filters, tracker, alert builder, request form, application helper |
| Worker (TypeScript) | Cloudflare Workers | REST API, Telegram webhook, server-rendered job/company pages with link previews, health-check cron |
| D1 (SQLite) | Cloudflare | Subscriptions, notification log, company requests, channel post log |
| R2 public bucket | Cloudflare | Public job snapshots and per-job JSON, RSS feeds, health file |
| R2 private bucket | Cloudflare | Poll state, extraction cache |
| Telegram | Telegram | Public channels and the bot |
| Free LLM tier | e.g. Google AI Studio | Extraction fallback; onboarding agent reasoning |

### 4.3 Why this shape

- **GitHub Actions** gives free compute for public repos and a scheduler. Runs can start late; 15–30 minute freshness is acceptable.
- **R2** holds data between runs and serves public JSON through Cloudflare's CDN without a server.
- **D1** holds the small amount of user state (filters, chat IDs) the Worker and the notifier both need.
- **Worker** is needed for the Telegram webhook, form submissions, and server-rendered job pages with proper link previews when shared on WhatsApp.
- **Static web app** keeps hosting free and fast; filtering runs on the client over a compact snapshot.

### 4.4 Concurrency and consistency

- The poll workflow uses `concurrency: { group: poll, cancel-in-progress: false }` so runs never overlap.
- State is read at the start of a run and written at the end with a version check (`state.version` + R2 conditional put using ETag). If the write fails because another writer changed it, the run aborts without publishing.
- Notifications are idempotent: D1 `notifications` has primary key `(subscription_id, job_id)`; `INSERT OR IGNORE` before sending, so retries never double-send. Channel posts use `channel_posts (channel, job_id)` the same way.

---

## 5. Tech stack

Use latest stable versions and pin them in lockfiles.

| Area | Choice |
| --- | --- |
| Pipeline CLI | Go (1.22+), stdlib HTTP, `golang.org/x/sync/errgroup`, `go.yaml.in/yaml/v3` (maintained continuation of the archived `gopkg.in/yaml.v3`), AWS S3 SDK v2 (R2 is S3-compatible), `log/slog` |
| Onboarding agent | Python 3.12, `uv`, `langgraph`, `pydantic` v2, `httpx`, `selectolax` (HTML parsing) |
| Worker | TypeScript, Cloudflare Workers, Hono (router), D1 binding, R2 binding, Wrangler, Vitest + Miniflare |
| Web | React + TypeScript + Vite, React Router, TanStack Query, Tailwind CSS, `pdfjs-dist` (local resume parsing), IndexedDB via `idb` |
| LLM | Any OpenAI-compatible or Google AI Studio endpoint; default a free Gemma or Flash-Lite model; strict JSON output |
| CI/CD | GitHub Actions; Wrangler deploy; Cloudflare Pages Git integration |
| Testing | `go test -race`, Vitest, Playwright, `pytest` |

---

## 6. Repository layout

```
earlybird/
├── README.md                     # public overview; the build spec is docs/blueprint.md
├── LICENSE                       # MIT
├── Makefile
├── .env.example
├── .github/workflows/
│   ├── ci.yml                    # lint + tests on PRs
│   ├── poll.yml                  # every 15 min: poll → extract → publish → notify
│   ├── onboard.yml               # hourly: onboarding agent
│   ├── eval.yml                  # extraction eval on PRs touching extraction
│   ├── contract.yml              # daily: live ATS contract checks
│   ├── deploy-worker.yml
│   └── keepalive.yml             # weekly commit if repo idle (schedules pause after inactivity)
├── data/
│   ├── companies.yaml            # validated boards (PR-reviewed)
│   ├── cities.yaml               # Indian city names and aliases
│   ├── skills.yaml               # skill dictionary and aliases
│   └── blocklist.yaml            # companies/boards excluded on request
├── pipeline/                     # Go module
│   ├── cmd/earlybird/main.go
│   └── internal/
│       ├── ats/                  # greenhouse.go, lever.go, ashby.go, smartrecruiters.go, workable.go, recruitee.go
│       ├── model/                # Job, Board, Extracted, Filter types
│       ├── state/                # load/save state with ETag checks
│       ├── scheduler/            # which boards to poll this run
│       ├── dedupe/
│       ├── relevance/            # early-career + India prefilter
│       ├── extract/              # rules extractor
│       ├── llm/                  # LLM client, budget, JSON validation
│       ├── publish/              # R2 writer, snapshot builder, RSS
│       ├── match/                # filter evaluation
│       ├── telegram/             # Bot API client with rate limiting
│       ├── d1/                   # Cloudflare D1 HTTP API client
│       └── eval/                 # extraction accuracy evaluation
├── agent/                        # Python onboarding agent
│   ├── pyproject.toml
│   └── onboard/ (graph.py, tools.py, ats_detect.py, pr.py, llm.py)
├── worker/                       # Cloudflare Worker
│   ├── wrangler.toml
│   ├── src/ (index.ts, routes/, bot/, render/, db/)
│   └── migrations/               # D1 SQL migrations
├── web/                          # React app
├── evals/
│   ├── labeled/                  # hand-labelled jobs (JSONL)
│   └── reports/
└── docs/
    ├── blueprint.md              # this file
    ├── progress.md
    ├── adr/
    ├── architecture.md
    ├── privacy.md
    └── setup/ (cloudflare.md, telegram.md, llm.md, github.md)
```

---

## 7. Data model

### 7.1 `data/companies.yaml`

```yaml
- id: acme                     # lowercase slug, unique
  name: Acme Labs
  domain: acme.com
  ats: ashby                   # greenhouse | lever | ashby | smartrecruiters | workable | recruitee
  board: acme                  # board token / slug / company identifier for that ATS
  region_hint: india           # india | global | apac
  added_by: seed               # seed | agent | maintainer
  verified_at: 2026-12-20
```

### 7.2 Normalized job (Go `model.Job`)

```json
{
  "id": "ab12cd34",                         // first 8 hex of sha256(ats|board|ats_job_id)
  "company_id": "acme",
  "company_name": "Acme Labs",
  "ats": "ashby",
  "ats_job_id": "9f1c...",
  "title": "Backend Engineering Intern",
  "url": "https://jobs.ashbyhq.com/acme/9f1c...",   // official posting
  "apply_url": "https://jobs.ashbyhq.com/acme/9f1c.../application",
  "locations_raw": ["Bengaluru, India", "Remote"],
  "department": "Engineering",
  "posted_at": "2026-12-20T05:10:00Z",       // from ATS if available
  "first_seen_at": "2026-12-20T05:21:13Z",
  "last_seen_at": "2026-12-20T09:21:00Z",
  "status": "open",                          // open | closed
  "content_hash": "sha256 of normalized title+description+locations",
  "excerpt": "First 400 characters of plain-text description",
  "extracted": { ... see 7.3 ... },
  "dedupe_key": "acme|backend engineering intern|bengaluru"
}
```

Full descriptions are used for extraction during the run and cached privately by content hash; the public snapshot keeps only the excerpt and extracted fields.

### 7.3 Extracted fields

```json
{
  "role_type":        { "value": "internship", "confidence": 0.98, "source": "rules", "quote": "Backend Engineering Intern" },
  "batches":          { "value": [2027, 2028], "confidence": 0.9, "source": "rules", "quote": "graduating in 2027 or 2028" },
  "experience_years": { "value": {"min": 0, "max": 0}, "confidence": 0.9, "source": "rules", "quote": "" },
  "duration_months":  { "value": 6, "confidence": 0.85, "source": "llm", "quote": "6-month internship" },
  "pay":              { "value": {"amount": 40000, "currency": "INR", "period": "month", "kind": "stipend"}, "confidence": 0.95, "source": "rules", "quote": "₹40,000 per month" },
  "locations":        { "value": [{"city": "Bengaluru", "country": "IN"}], "confidence": 0.95, "source": "rules", "quote": "Bengaluru, India" },
  "remote":           { "value": "hybrid", "confidence": 0.8, "source": "llm", "quote": "3 days a week in office" },
  "india_eligible":   { "value": true, "confidence": 0.95, "source": "rules", "quote": "Bengaluru, India" },
  "skills":           { "value": ["go", "postgresql", "docker"], "confidence": 0.8, "source": "rules", "quote": "" },
  "seniority":        { "value": "intern", "confidence": 0.98, "source": "rules", "quote": "" }
}
```

Allowed values:

- `role_type`: `internship` | `full_time` | `contract` | `apprenticeship` | `unknown`
- `remote`: `onsite` | `hybrid` | `remote` | `unknown`
- `seniority`: `intern` | `new_grad` | `junior` | `mid_or_above` | `unknown`
- `pay.period`: `month` | `year` | `hour`; `pay.kind`: `stipend` | `ctc` | `base`
- Any field may be `null` with `confidence: 0` when unknown. **Never invent values.**

### 7.4 Poll state (R2 private: `state/state.json.gz`)

```json
{
  "version": 1734680000,
  "boards": {
    "ashby:acme": { "last_polled": "...", "next_poll_at": "...", "etag": "...", "body_hash": "...",
                    "consecutive_errors": 0, "hot": true, "open_job_ids": ["ab12cd34", "..."] }
  },
  "jobs": {
    "ab12cd34": { "content_hash": "...", "first_seen_at": "...", "status": "open",
                  "relevant": true, "extracted_hash": "..." }
  },
  "llm_queue": ["content_hash_1", "content_hash_2"]
}
```

Extraction cache: `state/extract/<content_hash>.json` (only for relevant jobs).

### 7.5 D1 schema (`worker/migrations/0001_init.sql`)

```sql
CREATE TABLE subscriptions (
  id TEXT PRIMARY KEY,                 -- random 16-byte id, base32
  link_token TEXT UNIQUE NOT NULL,     -- one-time token used in t.me deep link
  telegram_chat_id INTEGER UNIQUE,     -- null until linked
  filter_json TEXT NOT NULL,           -- validated Filter (section 11.1)
  mode TEXT NOT NULL DEFAULT 'instant' CHECK (mode IN ('instant','digest')),
  active INTEGER NOT NULL DEFAULT 1,
  muted_companies TEXT NOT NULL DEFAULT '[]',
  created_at TEXT NOT NULL,
  linked_at TEXT,
  last_notified_at TEXT,
  sent_today INTEGER NOT NULL DEFAULT 0,
  sent_today_date TEXT
);
CREATE INDEX idx_sub_active ON subscriptions(active);

CREATE TABLE notifications (
  subscription_id TEXT NOT NULL,
  job_id TEXT NOT NULL,
  sent_at TEXT,                        -- null = reserved, not yet sent
  feedback TEXT CHECK (feedback IN ('relevant','not_relevant')),
  PRIMARY KEY (subscription_id, job_id)
);

CREATE TABLE channel_posts (
  channel TEXT NOT NULL,
  job_id TEXT NOT NULL,
  message_id INTEGER,
  posted_at TEXT,
  PRIMARY KEY (channel, job_id)
);

CREATE TABLE company_requests (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  website TEXT,
  careers_url TEXT,
  requester_hash TEXT NOT NULL,        -- sha256(ip + daily salt), for rate limiting only
  status TEXT NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending','in_progress','pr_opened','added','unsupported','duplicate','rejected','failed')),
  result_json TEXT,
  pr_url TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX idx_req_status ON company_requests(status);

CREATE TABLE feedback_events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  job_id TEXT NOT NULL,
  kind TEXT NOT NULL,                  -- wrong_batch | wrong_pay | wrong_location | spam | expired | other
  note TEXT,
  created_at TEXT NOT NULL
);
```

No names, emails or phone numbers are stored. Telegram chat IDs are the only personal identifier.

---

## 8. Ingestion: polling ATS job boards

### 8.1 Adapters

Each adapter implements:

```go
type Adapter interface {
    Name() string
    FetchBoard(ctx context.Context, board string, prev BoardState) (Result, error) // Result: jobs + etag/hash + notModified
    ValidateBoard(ctx context.Context, board string) (BoardInfo, error)           // used by onboarding
}
```

Public endpoints (verify response shapes against live data and record fixtures in `pipeline/internal/ats/testdata/`):

| ATS | Endpoint |
| --- | --- |
| Greenhouse | `GET https://boards-api.greenhouse.io/v1/boards/{board}/jobs?content=true` |
| Lever | `GET https://api.lever.co/v0/postings/{company}?mode=json` (EU host: `api.eu.lever.co`) |
| Ashby | `GET https://api.ashbyhq.com/posting-api/job-board/{board}?includeCompensation=true` |
| SmartRecruiters | `GET https://api.smartrecruiters.com/v1/companies/{company}/postings` (paginated; fetch detail for relevant postings only) |
| Workable | Public account widget/jobs endpoint for `{subdomain}` (verify current endpoint) |
| Recruitee | `GET https://{company}.recruitee.com/api/offers/` |

Rules:

- Send `User-Agent: EarlybirdBot/1.0 (+https://earlybird.example/bot)`.
- Use conditional requests (`If-None-Match`, `If-Modified-Since`) where supported; otherwise compare body hash.
- Per-host concurrency limit (default 4) and minimum gap between requests to the same host (default 250 ms; Lever at least 1 s).
- Timeouts: 15 s per request; one retry on 5xx/timeouts with jitter.
- 404 on a board three runs in a row: mark board `dead`, stop polling, list it on the admin coverage report.

### 8.2 Scheduling within a run

- Run budget: **9 minutes** of wall time for polling (GitHub job timeout 20 minutes).
- Boards due: `next_poll_at <= now`, ordered by `next_poll_at`.
- Adaptive interval:
  - **hot** (a relevant job changed in the last 7 days): every run (~15 min)
  - **warm** (any change in last 30 days): every 2 hours
  - **cold**: every 12 hours
  - errors: exponential backoff (15 min × 2^n, max 24 h)
- Concurrency across boards: 16 goroutines, bounded by per-host limits.

### 8.3 Change detection and lifecycle

- New job ID on a board → `new`.
- Existing job with different `content_hash` → `changed` (re-extract if relevant).
- Job ID missing from a board that fetched successfully → `closed` (set `status=closed`, remove from active snapshot, keep per-job JSON 30 days with a "closed" banner).
- A board that failed to fetch never closes its jobs.

### 8.4 Dedupe

- `dedupe_key = company_id | normalized title | primary city`. Normalization: lowercase, strip punctuation, collapse whitespace, remove trailing location/team suffixes like "- Bengaluru", "(Remote)".
- Same `dedupe_key` open within 14 days of a previous one → treat as **repost**: keep original `first_seen_at`, do not re-alert.

---

## 9. Relevance filter and extraction

### 9.1 Relevance prefilter (rules, before anything else)

A job is **relevant** if both are true:

1. **Early-career:** title matches `(?i)\b(intern(ship)?|trainee|apprentice|graduate|new[- ]grad|fresher|junior|jr\.?|associate|entry[- ]level|engineer\s*(i|1)\b|sde\s*(i|1)\b|software engineer\s*(i|1)\b|campus|early career|university)\b`, **or** the description states experience of 0–2 years (`0-1`, `0–2 years`, `freshers`, `no prior experience`), **and** the title does not match `(?i)\b(senior|sr\.?|staff|principal|lead|manager|director|head|vp|architect)\b` (except "intern" titles).
2. **India-eligible:** a location matches an Indian city/state in `data/cities.yaml` or contains "India", **or** remote with India/APAC/"anywhere"/"worldwide" eligibility and no explicit exclusion ("US only", "must be authorized to work in the US", "EU only").

Only relevant jobs are extracted, published and alerted. Irrelevant jobs are tracked in state only by ID and hash.

### 9.2 Rules extractor (Go)

Table-driven, with unit tests per pattern. Examples:

- **role_type:** "intern"/"internship" → internship; "apprentice" → apprenticeship; "contract"/"C2H" → contract; otherwise full_time if early-career signals exist.
- **batches:** patterns such as `(?i)(20\d{2})\s*(?:/|,|&|and|or)\s*(20\d{2})\s*(?:batch|grad|graduates|passouts|passing)`, `(?i)(?:batch|class)\s*of\s*(20\d{2})`, `(?i)graduat(?:e|ing)\s*(?:in|by)\s*(20\d{2})`, `(?i)(20\d{2})\s*(?:batch|passouts|pass[- ]?outs)`, `(?i)(?:B\.?Tech|B\.?E|M\.?Tech|MCA)[^.\n]{0,40}(20\d{2})`. Keep years 2024–2031 only.
- **experience_years:** `(\d+)\s*(?:-|–|to)\s*(\d+)\s*(?:\+)?\s*years?`, "fresher(s)" → 0–0.
- **pay:** INR patterns (`₹`, `INR`, `Rs.?`, `LPA`, `lakhs? per annum`, `k/month`, `per month`); Ashby compensation fields when present (structured, preferred).
- **locations / india_eligible:** city dictionary with aliases (Bangalore → Bengaluru, Gurgaon → Gurugram, NCR, etc.).
- **remote:** "remote", "work from home", "hybrid", "x days in office".
- **skills:** dictionary match from `data/skills.yaml` with aliases (golang → go, postgres → postgresql, k8s → kubernetes).

Each match records the matched text as `quote` and a fixed confidence per pattern type.

### 9.3 LLM fallback (free tier only)

Call the LLM for a relevant job only if any of these are unknown or low confidence (< 0.7): `role_type`, `batches` (when the description mentions graduation/batch/year words), `pay`, `remote`, `india_eligible`.

- Input: title, locations, and the plain-text description truncated to ~6,000 characters, plus the rules' partial result.
- Output: strict JSON matching the schema in 7.3 for the missing fields only, each with a `quote` that must appear verbatim (case-insensitive, whitespace-normalized) in the description. **Quotes that do not appear are rejected and the field stays unknown.**
- Prompt rules: "Extract only what is explicitly stated. If not stated, return null. Do not infer batch years from experience. Return JSON only."
- Temperature 0.
- Budget per run: `LLM_MAX_CALLS_PER_RUN` (default 40) and a daily cap (`LLM_MAX_CALLS_PER_DAY`, default 1,500), tracked in state. When exceeded, jobs wait in `llm_queue` and are published with rules-only fields (marked "auto-extracted, partial").
- On HTTP 429 or quota errors: stop LLM calls for the rest of the run.
- Results cached by `content_hash`; never call the LLM twice for the same content.
- The LLM provider is configurable (`LLM_BASE_URL`, `LLM_MODEL`, `LLM_API_KEY`). Default: a free Gemma or Flash-Lite model via Google AI Studio. Only public job text is ever sent.

### 9.4 Extraction quality targets

Measured on `evals/labeled/` (section 20.3): role_type ≥ 97%, india_eligible ≥ 95%, batches exact-set match ≥ 90% (where labelled), pay ≥ 90%, remote ≥ 85%. Rules-only and rules+LLM are reported separately.

---

## 10. Publishing data

At the end of each run, `earlybird publish` writes to the R2 public bucket (served at `data.earlybird.example` through Cloudflare):

| Object | Content | Cache-Control |
| --- | --- | --- |
| `v1/active.json.gz` | All open relevant jobs in a compact array form (id, company, title, role_type, batches, pay, city list, remote, india_eligible, skills, posted_at/first_seen_at, url) | `max-age=300` |
| `v1/active.meta.json` | Version, generated_at, counts by segment, list of companies | `max-age=60` |
| `v1/jobs/{id}.json` | Full public record for one job (incl. extracted fields with quotes, excerpt, status) | `max-age=600` |
| `v1/companies/{company_id}.json` | Company info + open job IDs | `max-age=600` |
| `v1/coverage.json` | Boards tracked, by ATS, with health | `max-age=3600` |
| `rss/{segment}.xml` | RSS per segment: internships, freshers, remote | `max-age=300` |
| `meta/health.json` | Last run start/end, boards polled, jobs new/closed, LLM calls used, errors | `max-age=60` |

Keep `active.json.gz` under ~1.5 MB compressed; if it grows larger, split by segment.

---

## 11. Matching and alerts

### 11.1 Filter schema (shared TypeScript + Go definitions; JSON Schema in `docs/filter.schema.json`)

```json
{
  "role_types": ["internship"],                 // required, non-empty
  "batches": [2027],                            // optional; jobs with unknown batches match only if include_unknown_batch
  "include_unknown_batch": true,
  "locations": ["bengaluru", "remote_india"],   // city ids or "remote_india" or "any_india"
  "keywords_any": ["backend", "go", "python"],  // matches title or skills
  "keywords_none": ["sales", "marketing"],
  "min_monthly_inr": 25000,                     // optional; unknown pay passes only if include_unknown_pay
  "include_unknown_pay": true,
  "companies_include": [],
  "companies_exclude": []
}
```

Validation: max 20 keywords, max 30 companies, known city ids only.

### 11.2 Notify step

1. Collect jobs that became relevant and open in this run (new, or changed in a way that newly matches) and are not reposts.
2. Load active, linked subscriptions from D1 (paginate; cache in memory for the run).
3. For each (subscription, job): evaluate filter; skip muted companies; respect per-user caps (default max 15 instant alerts per day, max 5 per run; overflow goes to the next digest).
4. `INSERT OR IGNORE INTO notifications (subscription_id, job_id)` in batches; only rows actually inserted are sent.
5. Send via Telegram with rate limiting (section 12.3). On success set `sent_at`; on a permanent error (bot blocked by user) set `active=0`.
6. Digest mode users: at 08:30 IST, a separate scheduled step sends one message with up to 10 new matches since the last digest.
7. Public channels: post each new relevant job to the matching channel(s) once (`channel_posts` primary key), max 20 posts per channel per run, newest first.

---

## 12. Telegram bot and public channels

### 12.1 Linking flow (no accounts)

1. On the website, the user builds a filter and clicks **Get alerts**.
2. Web calls `POST /api/subscriptions` with the filter → Worker validates, stores the subscription with a random `link_token`, returns `https://t.me/<bot>?start=<link_token>`.
3. The user opens Telegram and taps Start. Telegram sends `/start <link_token>` to the Worker webhook.
4. Worker binds `telegram_chat_id` to the subscription (one subscription per chat in the MVP; a new link replaces the old filter after confirmation) and replies with a filter summary and buttons.

### 12.2 Bot commands and buttons

- `/start <token>` link; `/start` alone explains how to create a filter on the website.
- `/filter` shows the current filter and a link to edit it on the website (`/alerts?edit=<signed token>`).
- `/pause`, `/resume`, `/digest`, `/instant`, `/stop` (deletes the subscription and its notification log).
- Inline buttons on alerts: **Open role** (URL), **Not relevant** (callback → `notifications.feedback`), **Mute company** (callback → adds to `muted_companies`).
- Webhook security: Telegram `secret_token` header must match `TELEGRAM_WEBHOOK_SECRET`.

### 12.3 Rate limits

Respect Telegram's documented Bot API limits (check the official Bot FAQ; commonly about 30 messages per second in total, about 1 message per second per private chat, and about 20 messages per minute per group/channel). Implement a token bucket per destination plus a global bucket; handle HTTP 429 using `retry_after`.

### 12.4 Message format

Plain, scannable, with emoji markers as in section 3.2, under 1,000 characters, no external tracking links. Use HTML parse mode with proper escaping.

---

## 13. Website

### 13.1 Pages

| Route | Rendering | Content |
| --- | --- | --- |
| `/` | Static SPA | Feed with filter chips, search box, sort (newest / pay), "Updated N min ago" |
| `/jobs/:id` | **Worker-rendered HTML** (for link previews and search engines), hydrated by the SPA | Extracted fields with evidence quotes, excerpt, official apply button, save/applied, share, report a problem, Prepare application |
| `/companies/:id` | Worker-rendered | Company, ATS, open roles |
| `/alerts` | SPA | Filter builder, preview of matching open roles, Get alerts → Telegram link |
| `/track` | SPA | Saved / applied roles (IndexedDB), CSV export |
| `/request` | SPA | Request a company form; status lookup by request ID |
| `/coverage` | SPA | Companies tracked by ATS; most requested unsupported companies |
| `/about`, `/privacy`, `/bot` | Static | What it is, privacy policy, bot/crawler information and takedown contact |

### 13.2 Requirements

- Feed loads from `v1/active.json.gz` and filters on the client; first contentful paint under 1.5 s on a mid-range Android phone over 4G (test with Lighthouse mobile profile).
- Mobile-first layout; most users are on phones.
- Filter state in the URL (`/?type=internship&batch=2027&loc=bengaluru`) so filtered views are shareable.
- Job page `<head>` includes Open Graph and Twitter tags (title: "Backend Engineering Intern — Acme", description: "Batch 2027/2028 · ₹40k/month · Bengaluru · Posted 9 min ago").
- Accessibility: Lighthouse accessibility ≥ 90; keyboard navigable.
- No third-party trackers. Privacy-friendly analytics only via Cloudflare Web Analytics (free, cookieless) or none.
- "Report a problem" on each job posts to `POST /api/feedback` (wrong batch, wrong pay, expired, spam).

### 13.3 Visual style

Clean and dense, like a developer tool: white or near-black background, one accent colour, clear badges (Internship green, Full-time blue, Remote purple), monospace for timestamps. No stock illustrations.

---

## 14. Company onboarding agent

### 14.1 Purpose

Grow coverage safely from user requests without manual research, with a human approving every addition through a pull request.

### 14.2 Flow

1. `POST /api/company-requests {name, website?, careers_url?}` → Worker stores `pending` (rate limited per requester hash: 5/day).
2. `onboard.yml` runs hourly: picks up to 20 pending requests (`in_progress`), runs the agent for each, then writes results back to D1.
3. On success the agent opens (or appends to) a pull request editing `data/companies.yaml`, including evidence in the PR body: detected ATS, board slug, sample of 3 job titles and locations, validation output, relevance count.
4. A maintainer reviews and merges. A CI check validates `companies.yaml` (schema, duplicates, board reachable).
5. After merge, the next poll run includes the board; the request status becomes `added` (a merge-triggered workflow updates D1).

### 14.3 Agent design (LangGraph)

State:

```python
class OnboardState(TypedDict, total=False):
    request_id: str
    name: str
    website: str | None
    careers_url: str | None
    candidates: list[dict]       # {ats, board, evidence}
    validated: dict | None       # {ats, board, company_name_seen, jobs_sample, relevant_count}
    decision: str | None         # add | unsupported | duplicate | failed
    reason: str | None
    steps_left: int              # hard limit, default 12
```

Nodes:

| Node | Kind | Behaviour |
| --- | --- | --- |
| `normalize` | deterministic | Clean name/website; check `companies.yaml` and `blocklist.yaml` for duplicates or blocked domains → `duplicate`/`rejected` |
| `probe_known_slugs` | deterministic | Try slug variants (name lowercased, hyphenated, no spaces, domain root) against each ATS's public API via `ValidateBoard` |
| `discover_careers_page` | tool loop (LLM decides which links to follow) | Fetch website (and `careers_url` if given); collect links containing careers/jobs/join/hiring; LLM ranks candidates; fetch up to 4 pages; extract ATS signals (links to `boards.greenhouse.io`, `jobs.lever.co`, `jobs.ashbyhq.com`, `careers.smartrecruiters.com`, `apply.workable.com`, `*.recruitee.com`, embedded script URLs) |
| `validate` | deterministic | Call the ATS public API for each candidate; require ≥ 1 job and company name/domain consistency (LLM may judge fuzzy name matches, but a domain match always wins) |
| `decide` | LLM, structured output | Choose `add` with the best candidate or `unsupported` with a reason (e.g. "careers page uses Workday", "no public job board found") |
| `open_pr` | deterministic | Append to `companies.yaml` on a branch `onboard/<date>`; open or update a single daily PR via GitHub API |

Constraints:

- Read-only web access (GET only), same User-Agent and rate limits as ingestion; max 10 HTTP requests per request.
- The LLM sees only public web pages, never user data.
- `steps_left` prevents loops; on exhaustion → `failed` with reason.
- Idempotent: re-running a request yields the same PR line (dedupe on `ats:board`).
- Agent runs have no checkpoint store requirement (each request is short and idempotent; durable status lives in D1). Log every tool call to the workflow log for debugging.

### 14.4 Tests

Fake LLM + recorded HTML fixtures for: Greenhouse-embedded careers page, Lever link, Ashby iframe, Workday (unsupported), no careers page, duplicate company, name mismatch (should not add).

---

## 15. Application helper (on-device, optional)

### 15.1 Resume handling (local only)

- `/track` or the job page lets the user load a PDF resume. Parse with `pdfjs-dist` in the browser into sections and bullet items, each with a stable ID (`exp-1-b2`, `proj-3-b1`). The user can edit items.
- Stored in IndexedDB only. Never uploaded. A visible "Delete my resume data" button.

### 15.2 Fit check and bullets

Two modes, chosen automatically:

1. **On-device AI** if `window.LanguageModel` (Chrome built-in Prompt API with Gemini Nano) reports availability. Use structured output (JSON schema) to produce:
   - `matches`: requirement → resume item IDs
   - `gaps`: requirements with no supporting item
   - `bullets`: 3–5 suggestions, each with `item_ids` it is based on
2. **Prompt export** otherwise: build a grounded prompt containing the job's extracted requirements and the user's resume items with IDs, plus strict instructions ("only use facts from the items; cite item IDs"), and offer **Copy prompt**.

### 15.3 Claim check (both modes, client-side)

For on-device output: reject bullets that cite no items or unknown IDs, or that contain numbers or technology names not present in the cited items or the job text. Show only passing bullets, each with its source item visible. No server is involved.

### 15.4 Scope note

If time is short, ship prompt export only; on-device AI is an enhancement.

---

## 16. Cloudflare Worker API

Router: Hono. All responses JSON unless HTML route. Errors: `{ "error": { "code": "...", "message": "..." } }`.

| Method and path | Purpose | Limits |
| --- | --- | --- |
| `POST /api/subscriptions` | Validate filter, create subscription, return Telegram deep link | 10/hour per requester hash |
| `GET /api/subscriptions/:id?sig=` | Read filter for editing (signed link from bot) | |
| `PUT /api/subscriptions/:id?sig=` | Update filter | |
| `POST /api/company-requests` | Create request | 5/day per requester hash |
| `GET /api/company-requests/:id` | Status | |
| `POST /api/feedback` | Report a job problem | 30/day per requester hash |
| `POST /telegram/webhook` | Bot updates (verify secret header) | |
| `GET /jobs/:id` | Render job HTML from `v1/jobs/{id}.json` with OG tags; cache at edge 10 min | |
| `GET /companies/:id` | Render company HTML | |
| `GET /healthz` | Worker health | |
| Cron (every 30 min) | Read `meta/health.json`; if last successful run older than 60 min, message the admin chat | |

Requester hash: `sha256(cf-connecting-ip + daily salt)`; never stored raw. Signed edit links: HMAC-SHA256 of subscription ID + expiry with `LINK_SIGNING_SECRET`.

Use Cloudflare's free Turnstile on the request and subscription forms if abuse appears (optional, free).

---

## 17. Free-tier budget and guardrails

Free-tier terms change. Verify current limits before launch and record them in `docs/setup/limits.md`. Design so that hitting a limit degrades the product rather than breaking it.

| Service | Use | Guardrail |
| --- | --- | --- |
| GitHub Actions (public repo) | Poll every 15 min (~9–12 min per run), onboarding hourly, CI | Standard runners are free for public repos. Schedules can start late and pause after 60 days without repo activity: `keepalive.yml` makes a tiny commit weekly if needed. Job timeout 20 min. |
| Cloudflare Workers Free | API, webhook, job pages, health cron | 100,000 requests/day on the free plan: cache job pages at the edge; serve feed data from R2 via CDN, not through the Worker |
| Cloudflare D1 Free | Subscriptions, notifications, requests | Daily row read/write limits are enforced on the free plan: notifier reads subscriptions once per run with paging; batch writes; purge notification rows older than 30 days |
| Cloudflare R2 | State and public data | Upload only changed objects; use one snapshot per run; set Cache-Control |
| Cloudflare Pages | Static web app | Deploy on merges to `main` only |
| Telegram Bot API | Alerts and channels | Free; obey rate limits; caps per user |
| Free LLM tier | Extraction fallback, onboarding agent | Per-run and per-day call caps; stop on 429; cache by content hash; rules-only fallback |

If any free tier disappears, the product must still publish rules-only extracted roles and send alerts.

---

## 18. Security, privacy and ethics

- **Data minimization:** store only Telegram chat ID, filter and notification log. No emails, names, phone numbers, resumes or IP addresses (only salted daily hashes for rate limits).
- **Resume privacy:** resumes are parsed and stored only in the user's browser.
- **LLM privacy:** only public job text is sent to hosted LLMs.
- **Secrets:** GitHub Actions secrets and Cloudflare secrets only; public repo has `.env.example` with placeholders; secret scanning enabled in GitHub.
- **Webhook security:** Telegram secret token header; reject anything else.
- **Input validation:** strict JSON Schema validation for filters and requests in the Worker; length limits; HTML escaping in rendered pages and Telegram messages.
- **Abuse:** rate limits per requester hash; optional Turnstile; ability to deactivate subscriptions.
- **Ethical crawling:** only public ATS job-board APIs and, in the onboarding agent, public company web pages; identify with a User-Agent and info page; honour robots.txt for HTML fetches; polite rate limits; honour removal requests via `data/blocklist.yaml` within 48 hours.
- **Accuracy and trust:** official links only; show "auto-extracted" labels and evidence quotes; "Report a problem" on every job; remove closed roles promptly.
- **No scams:** never accept job submissions from users or third parties in the MVP; only ATS-sourced roles appear.
- **User control:** `/stop` deletes the subscription and its notification log; privacy page explains everything in plain language.

---

## 19. Monitoring

- `meta/health.json` written every run: start, end, duration, boards due/polled/failed, new/changed/closed jobs, relevant count, LLM calls used today, notifications sent, channel posts, errors.
- Worker cron checks freshness every 30 minutes and alerts the admin Telegram chat if no successful run in 60 minutes.
- GitHub Actions failure → workflow posts to the admin chat on failure.
- Weekly `docs/reports/weekly-<date>.md` (generated by a workflow): boards by health, extraction coverage, top requested companies, feedback counts, notification volume.
- Public status widget on `/about`: "Last updated N minutes ago · X companies · Y open roles".

---

## 20. Testing and evaluation

### 20.1 Test layers

| Layer | Scope | Command |
| --- | --- | --- |
| Go unit | Adapters on recorded fixtures, relevance rules, extractor patterns (table-driven), dedupe, scheduler, matcher, state ETag logic, Telegram rate limiter | `make test-go` (`go test -race ./...`) |
| Go integration | Full `poll → extract → publish → notify` against a local fake ATS server, MinIO (as R2 stand-in), a fake D1 HTTP server, fake Telegram server, fake LLM | `make test-integration` |
| Worker | Routes, validation, webhook handling, signed links, rendering with Miniflare (D1 + R2 bindings) | `make test-worker` |
| Web | Component tests; Playwright smoke: feed loads, filter in URL, alert builder produces link, job page renders, track saves to IndexedDB | `make test-web`, `make e2e` |
| Agent | Graph with fake LLM + recorded HTML for each scenario in 14.4; never adds on name mismatch | `make test-agent` |
| Contract (daily, live) | One known board per ATS returns the expected shape | `contract.yml` |
| Idempotency | Rerunning notify on the same run's output sends zero duplicates; crashed run then rerun sends each alert once | in integration suite |

### 20.2 Coverage targets

≥ 85% line coverage for `relevance`, `extract`, `match`, `dedupe`, `state`. Do not chase coverage elsewhere.

### 20.3 Extraction evaluation

- `evals/labeled/*.jsonl`: at least 300 relevant job descriptions with human labels for role_type, batches, experience, pay, remote, india_eligible. Store only what is needed (title, locations, description text) with source URL.
- `earlybird eval` computes per-field accuracy for rules-only and rules+LLM, writes `evals/reports/<date>.md` and `latest.md`.
- `eval.yml` runs rules-only eval on every PR touching `extract/` or `relevance/`; fails if any field drops > 2 points vs `evals/baseline.json`. LLM eval runs weekly (consumes free quota).
- Also measure relevance precision on a sample of 200 random polled jobs (how many published jobs are truly early-career and India-eligible); target ≥ 90%.

---

## 21. Configuration and secrets

GitHub Actions secrets / variables:

| Name | Purpose |
| --- | --- |
| `R2_ACCOUNT_ID`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY` | R2 S3-compatible API |
| `R2_STATE_BUCKET`, `R2_PUBLIC_BUCKET` | Bucket names |
| `CF_ACCOUNT_ID`, `CF_D1_DATABASE_ID`, `CF_API_TOKEN` | D1 HTTP API (scoped token: D1 edit only) |
| `TELEGRAM_BOT_TOKEN` | Bot API |
| `TELEGRAM_CHANNEL_INTERNSHIPS`, `TELEGRAM_CHANNEL_FRESHERS`, `TELEGRAM_CHANNEL_REMOTE`, `TELEGRAM_ADMIN_CHAT_ID` | Destinations |
| `LLM_BASE_URL`, `LLM_MODEL`, `LLM_API_KEY` | Free LLM tier |
| `LLM_MAX_CALLS_PER_RUN`, `LLM_MAX_CALLS_PER_DAY` | Budgets (40, 1500) |
| `GH_PR_TOKEN` | Fine-grained token for the onboarding agent to open PRs (contents + pull requests on this repo only) |

Cloudflare Worker secrets (via `wrangler secret put`): `TELEGRAM_BOT_TOKEN`, `TELEGRAM_WEBHOOK_SECRET`, `LINK_SIGNING_SECRET`, `HASH_SALT_SEED`, `TELEGRAM_ADMIN_CHAT_ID`. Bindings: `DB` (D1), `PUBLIC` (R2 public bucket).

Web build variables: `VITE_DATA_BASE_URL`, `VITE_API_BASE_URL`, `VITE_BOT_USERNAME`.

---

## 22. Local development

Requirements: Go, Python 3.12 + uv, Node LTS + pnpm, Docker (for MinIO and fakes), Wrangler. Works on a 16 GB laptop.

```
make setup            # install toolchains' deps
make dev-infra        # MinIO + fake ATS server + fake Telegram + fake LLM via docker compose
make seed-dev         # small companies.yaml + fixtures
make run-pipeline     # one local run of poll → extract → publish → notify against fakes
make dev-worker       # wrangler dev with local D1 and R2
make dev-web          # vite dev server pointing at local worker and MinIO
make lint
make test
make eval
```

`EARLYBIRD_ENV=dev` makes the CLI use local endpoints. A `--dry-run` flag on `notify` prints messages instead of sending.

---

## 23. Deployment

1. **Cloudflare (human, section 27):** create R2 buckets (`earlybird-state` private, `earlybird-public` public with custom domain `data.earlybird.example` or the r2.dev URL), D1 database, Worker, Pages project.
2. **D1:** `wrangler d1 migrations apply earlybird --remote`.
3. **Worker:** `deploy-worker.yml` runs `wrangler deploy` on merges to `main` touching `worker/`.
4. **Web:** Cloudflare Pages builds `web/` on merges to `main`.
5. **Telegram:** create bot with BotFather, set webhook to `https://api.earlybird.example/telegram/webhook` with secret token; create channels and add the bot as admin.
6. **Pipeline:** set GitHub secrets; enable `poll.yml` and `onboard.yml`.
7. **Domain (optional, the only possible cost):** a cheap domain on Cloudflare; otherwise use `*.pages.dev` and `*.workers.dev` subdomains for ₹0.
8. **Smoke test:** run `poll.yml` manually, check `meta/health.json`, open the site, create a filter, link the bot, receive a test alert (`earlybird notify --test-chat`).

---

## 24. Phase-by-phase build plan

Eight weeks at about 20 hours per week. Each phase lists goal, tasks, deliverables and acceptance criteria. Copy checklists into `docs/progress.md`.

### Phase 1 — Specification, seed data and repo (week 1)

**Goal:** a working repo skeleton, a seed company list, and labelled data before product code.

- [ ] Repo skeleton per section 6; MIT license; `.env.example`; CI running lint + empty tests for Go, TS, Python.
- [ ] `docs/architecture.md` summarizing section 4; ADR-0001 (zero-cost architecture), ADR-0002 (official ATS APIs only).
- [ ] Seed `data/companies.yaml`: script `scripts/seed_candidates.py` that takes a list of company names/domains (from public startup lists provided by the human) and probes ATS slugs via the public APIs; output candidates for human review. Target ≥ 500 validated boards this week.
- [ ] `data/cities.yaml`, `data/skills.yaml` first versions.
- [ ] HUMAN: talk to 15–20 students; summarize in `docs/research/interviews.md` (no personal data).
- [ ] HUMAN (with helper script): label the first 100 relevant job descriptions in `evals/labeled/`.

Acceptance: CI green; `companies.yaml` passes schema validation (`earlybird validate-companies`); 100 labelled jobs.

### Phase 2 — Ingestion core (week 2)

**Goal:** reliable polling and change detection for Greenhouse, Lever, Ashby.

- [ ] `ats` adapters for Greenhouse, Lever, Ashby with recorded fixtures and unit tests.
- [ ] `state` load/save with ETag conditional writes (R2 via S3 API; MinIO locally).
- [ ] `scheduler` (due boards, adaptive intervals, backoff) and run time budget.
- [ ] Change detection, lifecycle (new/changed/closed), dedupe and repost handling.
- [ ] `poll.yml` workflow running every 15 minutes with `concurrency` and job timeout; writes `meta/health.json` to R2.

Acceptance: workflow runs on schedule for 48 hours without overlapping or failing; health file shows boards polled; integration test proves a disappearing job is closed only after a successful fetch; median runtime under 10 minutes for 1,000 boards.

### Phase 3 — More sources and relevance (week 3)

**Goal:** full ATS coverage and only relevant roles kept.

- [ ] SmartRecruiters, Workable, Recruitee adapters (verify endpoints; fixtures).
- [ ] `contract.yml` daily live checks.
- [ ] Relevance prefilter (section 9.1) with table-driven tests; sample report of 200 polled jobs for manual precision check.
- [ ] Grow `companies.yaml` to ≥ 1,500 validated boards (human reviews batches produced by the seed script).

Acceptance: relevance precision ≥ 90% on the 200-job sample (human-checked); all six adapters pass fixtures and live contract checks.

### Phase 4 — Extraction and evaluation (week 4)

**Goal:** correct structured fields with evidence.

- [ ] Rules extractor (section 9.2) with tests per pattern.
- [ ] LLM fallback client with budgets, 429 handling, quote verification, cache by content hash (section 9.3).
- [ ] `earlybird eval` + `eval.yml` + baseline.
- [ ] Label up to 300 jobs total (human, with helper UI script `scripts/label.py` that pre-fills rules output for correction).

Acceptance: eval report meets targets in 9.4 (or documents the gap with a plan); zero accepted LLM fields with non-verbatim quotes in tests; LLM usage per run within budget.

### Phase 5 — Publishing and website (week 5)

**Goal:** a fast public site anyone can use.

- [ ] `publish` step writing all objects in section 10, uploading only changed objects.
- [ ] Web app: feed with filters (URL state), job page hydration, track page (IndexedDB), coverage page, about/privacy/bot pages.
- [ ] Worker: `/jobs/:id` and `/companies/:id` server-rendered with OG tags, edge caching; `/healthz`.
- [ ] Cloudflare Pages + Worker deployed (human creates accounts first).

Acceptance: Lighthouse mobile performance ≥ 85 and accessibility ≥ 90 on `/` and a job page; sharing a job link on WhatsApp shows a correct preview; site shows data less than 30 minutes old.

### Phase 6 — Telegram alerts and channels (week 6)

**Goal:** private alerts and public channels that never double-send.

- [ ] D1 migrations; Worker subscription API with validation and signed edit links.
- [ ] Telegram webhook: linking, commands, inline buttons (section 12).
- [ ] `notify` step: matching, caps, idempotent reservation, rate limiting, digest mode.
- [ ] Public channel posting with `channel_posts` idempotency.
- [ ] Alert builder page with live preview of matching open roles.
- [ ] Private beta: 30–50 users (human invites).

Acceptance: integration test — rerunning notify sends zero duplicates; a crash mid-send followed by rerun sends each alert exactly once; beta users receive alerts within 30 minutes of first sighting (measure from `first_seen_at` to `sent_at`); "Not relevant" feedback recorded.

### Phase 7 — Company onboarding agent (week 7, first half)

**Goal:** coverage grows from requests with human approval.

- [ ] Request API and `/request` page with status lookup.
- [ ] LangGraph agent (section 14) with tools, limits and tests on all fixture scenarios.
- [ ] `onboard.yml` hourly; daily PR with evidence; CI validation of `companies.yaml`; merge-triggered status update to `added`.

Acceptance: 10 real requests processed end to end; no PR adds a board whose company name/domain does not match; unsupported cases return clear reasons.

### Phase 8 — Application helper and polish (week 7, second half)

**Goal:** a useful, private application helper.

- [ ] Local resume parsing and editable items (IndexedDB).
- [ ] Prompt export with grounded prompt; on-device mode via Chrome Prompt API when available; client-side claim check (section 15).
- [ ] "Report a problem" flow and admin feedback report.
- [ ] Fix top issues from beta feedback.

Acceptance: resume data never appears in network requests (verified in Playwright by asserting no request body contains resume text); on-device mode hides itself when unavailable; claim check rejects fabricated numbers in unit tests.

### Phase 9 — Hardening and launch (week 8)

**Goal:** a stable public launch at ₹0.

- [ ] Monitoring per section 19 (health cron, failure alerts, weekly report).
- [ ] Free-tier guardrails verified (section 17); `docs/setup/limits.md` records current limits.
- [ ] Rate limits and optional Turnstile on forms; privacy page final; blocklist process documented.
- [ ] README badges; `docs/` complete; demo GIF/video in README.
- [ ] HUMAN: launch posts (Reddit r/developersIndia, LinkedIn, X, Peerlist, Product Hunt), college groups, coding clubs; respond to feedback daily.

Acceptance: 7 consecutive days of scheduled runs with ≥ 95% success; all CI green; public URLs live; at least 100 users with linked alerts (launch target, not a code criterion).

---

## 25. Definition of done

1. The site lists open, relevant early-career roles in India / remote-for-India from 1,500+ validated company boards, updated every 15–30 minutes.
2. Every role shows extracted eligibility, pay and location with evidence quotes and an official apply link.
3. Users can set a filter and receive private Telegram alerts with no duplicates; public channels post automatically.
4. Users can request companies; the agent opens evidence-backed PRs; merged companies are polled.
5. The application helper works privately (prompt export everywhere; on-device where supported).
6. Extraction accuracy targets are measured and published; relevance precision ≥ 90%.
7. Total running cost is ₹0 (optional domain excepted), with documented free-tier limits and graceful degradation.
8. All tests and CI pass; monitoring alerts the admin when runs stop.
9. Privacy policy published; no resumes or personal data beyond Telegram chat IDs stored server-side.

---

## 26. Non-goals and guardrails

Do **not** build:

- Auto-apply, form filling, or any submission on behalf of users.
- Scraping of LinkedIn, Naukri, Internshala, Indeed, Glassdoor, Telegram channels or any login-protected site.
- User-submitted job postings or a recruiter portal (scam risk).
- Email or WhatsApp alerts, SMS, mobile apps (post-MVP if ever).
- Paid features, ads, payments.
- Server-side resume storage or server-side LLM calls on user data.
- Always-on servers, databases outside Cloudflare free tier, Kubernetes, queues like Kafka/Redis.
- Workday, Keka, Darwinbox or custom career-page adapters in the MVP (record demand on `/coverage`; consider after launch).

If any of these seems necessary, write an ADR and stop for human approval.

---

## 27. Steps only a human can do

| Step | Phase | Prepared by the agent |
| --- | --- | --- |
| Student interviews | 1 | Interview guide `docs/research/guide.md` |
| Provide public company lists to seed from; review candidate boards | 1, 3 | `scripts/seed_candidates.py`, review CSV |
| Label job descriptions | 1, 4 | `scripts/label.py` with pre-filled rules output |
| Create Cloudflare account, R2 buckets, D1, Worker, Pages; API tokens | 2, 5 | `docs/setup/cloudflare.md` |
| Create Google AI Studio (or other free LLM) key | 4 | `docs/setup/llm.md` |
| Create Telegram bot (BotFather) and channels; add bot as admin | 6 | `docs/setup/telegram.md` |
| Create fine-grained GitHub token for PRs | 7 | `docs/setup/github.md` |
| Review and merge onboarding PRs | 7+ | PR template with evidence |
| Optional domain purchase | 9 | `docs/setup/domain.md` |
| Beta invites, launch posts, community outreach | 6, 9 | Launch checklist `docs/launch.md` |

---

## 28. Open decisions and defaults

| Decision | Default |
| --- | --- |
| Poll interval | Every 15 min (hot boards); 2 h warm; 12 h cold |
| LLM | Free Gemma or Flash-Lite model via Google AI Studio; 40 calls/run, 1,500/day caps |
| Public data host | R2 public bucket behind Cloudflare CDN |
| Web framework | React + Vite static SPA; Worker renders job/company pages for previews and SEO |
| Accounts | None; Telegram deep-link linking |
| Alert caps | 5 per run, 15 per day per user; digest at 08:30 IST |
| Retention | Notification rows 30 days; closed job JSON 30 days; requests 90 days |
| License | MIT |
| Segments | internships, freshers (0–2 years full-time), remote-India |

---

## 29. Glossary

- **ATS:** applicant tracking system (Greenhouse, Lever, Ashby, SmartRecruiters, Workable, Recruitee).
- **Board:** one company's public job board on an ATS.
- **Relevant job:** early-career and India-eligible (section 9.1).
- **Batch:** graduation year a role is open to (e.g. "2027 batch").
- **Run:** one execution of `poll.yml` (poll → extract → publish → notify).
- **Snapshot:** `v1/active.json.gz`, the compact list of all open relevant jobs.
- **Subscription:** a user's filter linked to a Telegram chat.
- **Repost:** a job with the same dedupe key seen within 14 days.
- **Evidence quote:** the exact text in the job description that supports an extracted value.
