# ADR-0002: Job data only from official public ATS job-board APIs

- **Status:** Accepted
- **Date:** 2026-12-09 (the decision dates from the blueprint; recorded here as an ADR)

## Context

Earlybird needs a steady, fresh and trustworthy supply of job postings. The candidate sources:

- **Job aggregators and portals** (LinkedIn, Naukri, Internshala, Indeed, Glassdoor). These have the
  most listings, but their terms of service forbid automated collection, much of the content
  is behind a login, they actively block bots, and their HTML changes without notice. Listings
  can also be reposts, stale or scams, and they link to the aggregator rather than the company.
- **Each company's own careers page.** It is the official source, but there are thousands of
  different layouts, often rendered by JavaScript. Every company would need its own scraper, and each one breaks
  whenever the page is redesigned.
- **Applicant tracking system (ATS) job-board APIs.** Many companies post jobs through an ATS such
  as Greenhouse or Lever. These vendors offer **public, unauthenticated JSON endpoints** that exist
  so companies can embed their job board on their own site. One adapter per vendor covers every
  company on that vendor, the data is structured, and it is the company's own posting, usually
  the first place a role appears.

The product promises "official sources only" and "correct over many" (blueprint §2.5).

## Decision

Job data comes **only** from the public job-board APIs of these ATS vendors: Greenhouse, Lever,
Ashby, SmartRecruiters, Workable and Recruitee (endpoints in blueprint §8.1). Every role links to
the company's own posting.

Polling is polite:

- an identifying `User-Agent` with a link to a page that explains the bot;
- conditional requests (`If-None-Match` / `If-Modified-Since`) or body hashing;
- per-host concurrency and rate limits, timeouts, one retry, and exponential backoff;
- companies listed in `data/blocklist.yaml` are not polled, and removal requests are honoured within 48 hours.

The onboarding agent may read a company's **public** web pages only to discover which ATS and
board it uses (honouring `robots.txt`). It never extracts jobs from them. A discovered board is
added only through a reviewed pull request, after it has been confirmed against the ATS API
(the agent's `validate` step, then the CI check on `companies.yaml`).

Never: scraping aggregators, portals, Telegram channels or anything behind a login, or accepting
user-submitted job postings.

## Alternatives considered

- **Scrape the big portals.** Most coverage, but it breaks their terms, requires handling logins and
  anti-bot systems, breaks often, and imports their noise and scams. Rejected on ethics, legal risk
  and reliability.
- **Per-company careers-page scrapers.** Official, but each scraper is fragile and hand-built, so the
  cost per company is high and breakages are silent. Rejected for the MVP; demand is recorded on
  `/coverage` so it can be reconsidered with evidence.
- **Paid job-data APIs.** Ruled out by ADR-0001.
- **User-submitted postings.** The easiest way to grow, but also the main way scams get in.
  Rejected.

## Consequences

Easier:

- The data is structured JSON from the source of truth; extraction starts from clean text.
- Six adapters cover every company on those six vendors.
- Every listing is verifiably the company's own, which is the product's core trust promise.
- The legal and ethical position is clear: we use endpoints published for public consumption, politely.

Harder (costs we accept):

- **Coverage gap.** Companies that use other systems (Workday, Keka, Darwinbox, custom portals) are
  not covered in the MVP, and these include many large Indian employers. This is the biggest product cost.
  We measure it rather than guess: requests for unsupported companies are recorded and shown on `/coverage`.
- **We must know each company's board slug.** Seeding (`scripts/seed_candidates.py`) and the
  onboarding agent exist to discover and validate slugs.
- **The vendors can change their APIs without notice.** Recorded fixtures pin the expected shapes in
  unit tests, and a daily live contract check (`contract.yml`) catches drift.
- **Some endpoints need verification** before use (Workable in particular, blueprint §8.1).

Revisit with a new ADR if coverage data shows a single unsupported ATS blocking a large share
of requested companies, and that ATS offers an official public job-board API.
