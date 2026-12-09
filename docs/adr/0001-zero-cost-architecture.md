# ADR-0001: Zero-cost architecture

- **Status:** Accepted
- **Date:** 2026-12-09 (the constraint dates from the blueprint; recorded here as an ADR)

## Context

Earlybird is a free, open-source tool for Indian CS students. It has no revenue and no
sponsor, and it should never need one. A project like this usually dies in one of two ways: a recurring
bill outlives the maintainer's interest, or a single paid account (one person's card) becomes
a point of failure. Students are also the people least able to pay for a "pro" tier, so
charging users is not an option either.

What the product actually needs:

- **Periodic batch compute:** poll a few thousand job boards every 15–30 minutes, extract fields,
  publish files, send alerts. Runs of ~10 minutes, not continuous load.
- **Static serving at scale:** a feed and per-job pages that many people read, all derived from
  the same precomputed data.
- **A little dynamic behaviour:** a Telegram webhook, form submissions, link-preview pages.
- **A little user state:** chat IDs, filters, a sent-notification log, company requests.
- **Occasional language-model help:** extraction fallback and the onboarding agent.

None of these needs a server that is up all the time.

## Decision

Earlybird runs only on free tiers, with no always-on server:

| Need | Service |
| --- | --- |
| Scheduled batch compute and CI | GitHub Actions (the repository is public, which makes standard runners free) |
| Static website | Cloudflare Pages |
| Dynamic endpoints (API, Telegram webhook, job pages, health cron) | Cloudflare Workers |
| User state | Cloudflare D1 (SQLite) |
| Pipeline state and public job data | Cloudflare R2 (private and public buckets; public served through the CDN) |
| Alerts and channels | Telegram Bot API |
| Extraction fallback, onboarding agent | A free LLM tier, behind per-run and per-day budgets |

Rules that follow:

1. Every metered call has a budget, and the product **degrades instead of breaking** when a
   budget or a free tier runs out (for example, rules-only extraction without the LLM).
2. Free-tier limits are verified before launch and recorded in `docs/setup/limits.md`, because
   vendors change them.
3. Any paid service, paid API or always-on server needs a new ADR and maintainer approval first.

## Alternatives considered

- **A small always-on VM (VPS or cloud VM) running a database and a cron job.** It is the simplest
  mental model, but it brings a recurring bill, OS patching, backups and monitoring, and it is a
  single machine that can go down. The load is a burst every 15 minutes, so most of what we would pay for is idle time.
- **"Always free" VMs from big cloud providers.** No bill, but they still need a payment card on
  file, the same operations work as a VPS, and the provider's terms decide whether an idle
  instance survives. That is a fragile base for a project meant to outlive its maintainer's attention.
- **Serverless functions + managed database on another cloud's free tier.** Workable, but it
  spreads the system over more vendors and accounts, usually behind a card, for no capability we need.
- **Charging users or showing ads.** Contradicts the project's purpose (blueprint §2.5).

## Consequences

Easier:

- Running cost is ₹0, so the project survives periods without active maintenance.
- There are no servers to patch or keep alive. The serving half is static files plus a small Worker on a CDN.
- Anyone can fork and run their own copy on their own free accounts.

Harder (costs we accept):

- **Freshness is bounded by a cron schedule.** Scheduled Actions runs can start late, so the
  target is "within 30 minutes", not real time.
- **Each run has a time budget** (about 9 minutes of polling inside a 20-minute job timeout),
  which forces adaptive scheduling: hot boards every run, cold boards every 12 hours.
- **No database server for the pipeline.** State lives as a file in R2 and needs optimistic
  locking (ETag conditional writes) instead of transactions.
- **Every metered dependency needs a budget and a fallback**, which is extra code and tests.
- **We depend on vendors' free-tier terms.** Mitigations: R2 speaks the S3 API and D1 is SQLite,
  so data and code can move; limits are re-checked and documented.
- **Scheduled workflows pause after a period without repository activity**, so we need a
  keep-alive mechanism. It must also respect the branch ruleset on `main`, which blocks direct commits.
- **The repository must stay public**, so secrets live only in GitHub and Cloudflare secret
  stores, never in the repo.

How we will notice if this stops holding: `meta/health.json` and the Worker's freshness alert
show runs slowing or stopping; free-tier usage is reported in each phase report.
