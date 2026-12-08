# 00: The big picture

Goal of this note: after reading it you can explain Earlybird to anyone in 30 seconds,
in 5 minutes, or in a whiteboard interview. Later notes go deeper into each part.

---

## 1. The 30-second version

> Most startups post jobs through hiring software (Greenhouse, Lever, Ashby…) that exposes
> a free, public JSON API. Earlybird checks thousands of these every 15 minutes, keeps only
> internships and fresher roles open to India, pulls out batch/stipend/location with proof,
> and pushes matches to students on a website and on Telegram. It costs ₹0 to run because
> it uses only free tiers and has no server that is always on.

---

## 2. The key insight: why this is possible at all

Companies use an **ATS** (applicant tracking system) to manage hiring. When you open
`company.com/careers`, the job list on that page usually comes from the ATS's public API:

```
https://boards-api.greenhouse.io/v1/boards/{board}/jobs?content=true
```

These endpoints are **public by design** (no login, no key), because the company *wants*
the jobs to be seen. So we are not scraping: we read the same official data the careers page reads.
That is why the blueprint forbids LinkedIn/Naukri (login-protected, against their terms)
and allows only ATS APIs.

---

## 3. The life of one job (follow this trace; it explains every component)

```
10:00  Acme posts "Backend Engineering Intern" on its Ashby board.
10:07  GitHub Actions cron fires the poll workflow (runs every ~15 min, may start late).
       ① poll     Go CLI loads yesterday's memory (state.json.gz) from the R2 private bucket.
                  Fetches Acme's board. Compares with state: a job ID it has never seen → "new".
       ② relevance  Title contains "Intern" and location "Bengaluru" → relevant.
       ③ extract  Rules (regex) find: internship, batch 2027/2028, ₹40,000/month.
                  "remote" is unclear → one call to a free LLM, which must return a
                  quote that appears word for word in the description, or it is thrown away.
       ④ publish  Writes active.json.gz (all open jobs) + jobs/ab12cd34.json to the
                  R2 public bucket, served through Cloudflare's CDN.
       ⑤ notify   Reads subscriptions from D1. Priya's filter matches.
                  INSERT OR IGNORE (priya, ab12cd34) into notifications → row inserted → send.
                  Telegram Bot API delivers the message. Also posts to @earlybird_internships_in.
       Saves new state back to R2 (only if nobody else changed it meanwhile: ETag check).
10:19  Priya taps the link → Cloudflare Worker renders /jobs/ab12cd34 as HTML
       (so the WhatsApp preview works when she shares it) → she taps
       "Apply on company site" → Ashby's own application page.
```

Nothing ran between 10:00 and 10:07 and nothing runs after 10:19 except the
Worker answering requests. **There is no server we pay for.**

---

## 4. The components and why each one exists

| Component | What it is | Why this, and not the obvious alternative |
| --- | --- | --- |
| **GitHub Actions** | CI service that can also run jobs on a cron schedule | Gives free compute + a scheduler for public repos. A VPS would cost money and must be kept alive. Trade-offs: scheduled runs can be delayed, schedules pause after 60 days without repo activity (hence `keepalive.yml`), and the repo must be public, so every secret must live in GitHub Secrets. |
| **Go CLI (`earlybird`)** | One binary with subcommands `poll`, `extract`, `publish`, `notify`, … | Starts fast, compiles to one static binary, goroutines make "fetch 16 boards at once with per-host limits" easy, and the stdlib HTTP client is solid. |
| **R2 private bucket** | Object storage (S3-compatible) | GitHub runners are **ephemeral**: every run starts on a blank machine. The pipeline needs memory between runs (which jobs it has seen, ETags, LLM budget). One gzipped JSON file is the cheapest possible "database" for data only the pipeline touches. |
| **R2 public bucket** | Same storage, public, behind Cloudflare's CDN | The website's data is just files. Serving files from a CDN needs no server and survives traffic spikes. R2 has no egress (download) fees. |
| **D1** | Cloudflare's hosted SQLite | User data (filters, chat IDs, "already sent" log) is written by **two** writers (the Worker on webhook events and the notifier in Actions) and needs constraints (`PRIMARY KEY`, `UNIQUE`) and queries. A single JSON file in R2 cannot do that safely. |
| **Cloudflare Worker** | A small function that runs on Cloudflare's edge for every request | Three things need a live HTTPS endpoint: (1) Telegram's webhook calls us whenever a user messages the bot, (2) form POSTs (subscribe, request a company), (3) job pages rendered as HTML, because WhatsApp/Telegram link-preview crawlers do **not** run JavaScript, so a pure React app would show an empty preview. |
| **Cloudflare Pages** | Static site hosting | The React app is just HTML/JS/CSS files. Filtering runs in the browser over `active.json.gz`, so no backend is needed for browsing. |
| **Telegram bot + channels** | Push notifications | Free, instant push to phones without building a mobile app. Deep links (`t.me/bot?start=<token>`) let us link a filter to a chat **without accounts or passwords**. |
| **Free LLM tier** | e.g. Gemma / Flash-Lite via Google AI Studio | Only for fields regex cannot decide. Rate-limited and optional: if it disappears, the product still works with rules-only extraction. |
| **Python + LangGraph agent** | Onboarding agent that finds a company's job board | Agent tooling is strongest in Python. It runs hourly, never edits data directly: it opens a pull request a human merges. |

---

## 5. Concepts you will meet (each gets its own deep-dive note later)

| Concept | One-line idea | Where it appears |
| --- | --- | --- |
| Polling vs webhooks | ATSs do not tell us when jobs change, so we ask regularly. Telegram *does* tell us (webhook). | Phase 2, 6 |
| Conditional HTTP requests (ETag, `If-None-Match`) | "Give me the board only if it changed since version X" → server replies `304 Not Modified`, saving bandwidth. | Phase 2 |
| Optimistic concurrency | Save state only if its ETag is still the one we read; otherwise someone else wrote it, so abort. No locks needed. | Phase 2 (`state`) |
| Stateless compute + external state | Runners forget everything; R2 and D1 remember. | Everywhere |
| Adaptive scheduling + exponential backoff | Busy boards every 15 min, quiet ones every 12 h, failing ones wait 15 min × 2ⁿ. Fits the time budget and is polite. | Phase 2 |
| Idempotency | Doing something twice has the same effect as once. `INSERT OR IGNORE` with a primary key on `(subscription_id, job_id)` means a retried run cannot send the same alert twice. | Phase 6 |
| Token-bucket rate limiting | Each destination has a bucket of tokens that refills at the allowed rate; no token, no send. | Phase 2, 6 |
| Deterministic first, AI second | Regex rules are free, fast, testable. The LLM fills gaps and must prove its answer with a verbatim quote (stops hallucinations). | Phase 4 |
| Evaluation | A labelled set of real jobs measures extraction accuracy; CI fails if accuracy drops. | Phase 4 |
| Edge caching / `Cache-Control` | Tell the CDN how long it may serve a file without asking R2 again. Keeps us inside free request limits. | Phase 5 |
| Server-side rendering for previews | Crawlers read `<meta property="og:...">` tags from the first HTML response. | Phase 5 |
| Privacy by design | Store only what we must (a chat ID and a filter); resumes never leave the browser. | Phase 6, 8 |

A preview of a puzzle we will solve in Phase 6: if the notifier inserts the
"reserved" row and then **crashes before sending**, a rerun sees the row exists and skips it,
so the alert is lost. That is why the table has `sent_at` (null = reserved but not sent):
the rerun must also pick up reserved-but-unsent rows. Think about it until then.

---

## 6. Why it costs ₹0 (and what breaks first)

| Service | Free because | Limit that bites first | Planned degradation |
| --- | --- | --- | --- |
| GitHub Actions | Public repo | Run time (9 min polling budget per run) | Poll fewer cold boards per run |
| Workers | Free plan | Requests per day | Cache job pages at the edge; feed data never goes through the Worker |
| D1 | Free plan | Rows read/written per day | Read subscriptions once per run; batch writes; purge old rows |
| R2 | Free storage + no egress fees | Operations count | Upload only changed objects |
| LLM | Free tier | Calls per day | Per-run/day caps, cache by content hash, rules-only fallback |
| Telegram | Free API | Messages per second | Token buckets, per-user caps |

(Exact limits change. We verify and record them in `docs/setup/limits.md` in Phase 9.)

---

## 7. The 5-minute whiteboard version

Draw two boxes side by side:

- **Left box: "batch world" (GitHub Actions, every 15 min).**
  poll → extract → publish → notify. Reads/writes R2 (state + public data) and D1 (subscriptions).
- **Right box: "request world" (Cloudflare, always on but serverless).**
  Pages serves the app, the CDN serves the data files, the Worker handles forms,
  Telegram webhooks and job pages, reading D1 and R2.

The two worlds never talk directly. They share **only storage** (R2 and D1).
That separation is the core architectural idea: the expensive, slow work happens
in cheap batches; the user-facing side only serves precomputed files.

---

## Check yourself

1. Why can't the pipeline just keep its state in memory or on the runner's disk?
2. Why do we need D1 if R2 can already store JSON?
3. Why does `/jobs/:id` need the Worker when the rest of the site is a static React app?
4. What happens to Acme's open jobs if Acme's board returns HTTP 500 during a run? (Hint: blueprint §8.3)
5. The LLM says "remote: hybrid" with quote "3 days in office", but that text is not in the description. What do we do?
6. Two poll runs somehow overlap. Which two mechanisms stop them from corrupting state?
7. Name the one place user data could leak to a third party, and the rule that prevents it.
