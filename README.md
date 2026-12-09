# Earlybird

[![CI](https://github.com/gaurav-singh2525/earlybird/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/gaurav-singh2525/earlybird/actions/workflows/ci.yml?query=branch%3Amain)

> Roles you are actually eligible for, minutes after they open, straight from the company.

Earlybird is a free, open-source job and internship radar for Indian CS students and
early-career engineers. It watches company job boards directly, keeps only internships and
0–2 year roles open to people in India, and tells you about them on the web and on Telegram.

> **Status: early development.** The repository foundations are in place; the product is not
> live yet. Progress is tracked phase by phase in [`docs/progress.md`](docs/progress.md).

---

## What it will do

- **Watch official sources.** Poll the public job-board APIs of applicant tracking systems
  (Greenhouse, Lever, Ashby, SmartRecruiters, Workable, Recruitee) every 15–30 minutes.
  No scraping of LinkedIn, Naukri or any login-protected site.
- **Keep only roles you can apply to.** Internships, new-grad and junior roles located in India
  or remote-eligible for India.
- **Show what matters at a glance.** Eligible graduation batch, stipend or CTC, location and
  remote policy, each with a quote from the job description as evidence.
- **Alert you privately.** Set a filter on the website and get matching roles on Telegram,
  usually within 30 minutes of the role appearing. No account or password needed.
- **Grow coverage on request.** Ask for a company; an onboarding agent finds its job board and
  opens a pull request that a maintainer reviews.
- **Help you apply, privately.** Optional fit check and resume suggestions that run in your browser.
  Your resume never leaves your device.

Every role links to the company's own application page. Earlybird never applies on your behalf.

## Principles

- **Free to run, free to use.** Built entirely on free tiers (GitHub Actions, Cloudflare,
  Telegram). No ads, no paywall, no data selling.
- **Correct over many.** A smaller set of correctly labelled roles beats a noisy feed.
- **Privacy by design.** The only personal data stored is a Telegram chat ID and your filter.
- **Deterministic first.** Rules do the work; an LLM only fills gaps, and must quote the job
  description word for word to back up every value it extracts.

## How it works

```mermaid
flowchart LR
  ATS["Company job boards<br/>(public ATS APIs)"] --> PIPE["Pipeline (Go)<br/>poll → extract → publish → notify<br/>GitHub Actions, every 15 min"]
  PIPE --> R2[("Cloudflare R2<br/>job data")]
  PIPE --> D1[("Cloudflare D1<br/>alert subscriptions")]
  PIPE --> TG["Telegram<br/>alerts + channels"]
  R2 --> WEB["Website<br/>Cloudflare Pages"]
  WEB --> USER["Student"]
  TG --> USER
  USER --> WORKER["Cloudflare Worker<br/>API, bot, job pages"]
  WORKER --> D1
```

There is no always-on server. Scheduled GitHub Actions runs do the heavy work; Cloudflare
serves precomputed files and a small Worker handles forms, the Telegram bot and shareable job pages.

## Repository layout

| Path | What | Stack |
| --- | --- | --- |
| [`pipeline/`](pipeline/) | `earlybird` CLI: poll, extract, publish, notify | Go |
| [`worker/`](worker/) | API, Telegram webhook, server-rendered job pages | TypeScript, Hono, Cloudflare Workers |
| [`web/`](web/) | The website | React, Vite |
| [`agent/`](agent/) | Company onboarding agent | Python, uv |
| [`docs/`](docs/) | Blueprint, progress, decisions, learning notes | |

## Development

Prerequisites: Go 1.26+, Node 24 (see [`.nvmrc`](.nvmrc)) with pnpm via `corepack enable`,
and [uv](https://docs.astral.sh/uv/) for Python.

```bash
make setup     # install dependencies (pnpm workspace + agent virtualenv)
make lint      # lint every component
make test      # test every component
make build     # build the CLI and the website
make help      # list all targets
```

Per component: `make dev-web`, `make dev-worker`, `make build-go`.
Configuration variables are documented in [`.env.example`](.env.example). Never commit real values.

## Documentation

- [`docs/blueprint.md`](docs/blueprint.md): the full product and technical specification
  (architecture, data model, phases, acceptance criteria).
- [`docs/architecture.md`](docs/architecture.md): how the parts fit together, and what exists today.
- [`docs/adr/`](docs/adr/README.md): architecture decision records (why X and not Y).
- [`docs/progress.md`](docs/progress.md): current status, decisions and build log.
- [`docs/learn/`](docs/learn/README.md): plain-language explainers of each part of the system.

## Contributing

The project is in early development. If you'd like to help, please open an issue first to
discuss the change.

## License

[MIT](LICENSE)
