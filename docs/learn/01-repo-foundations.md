# 01: Repo foundations (monorepo, secrets, Makefile, license)

Chunk 1.1. No product code yet, but these choices shape everything after.

---

## 1. One repo, four components (a "monorepo")

```
earlybird/
├── pipeline/   Go       batch work in GitHub Actions
├── worker/     TS       Cloudflare Worker (API, webhook, job pages)
├── web/        TS/React static site
├── agent/      Python   onboarding agent
├── data/                companies.yaml etc. (read by pipeline, edited by agent PRs)
└── docs/, evals/
```

**Why one repo and not four?**

- **Shared contracts change together.** The filter schema (blueprint §11.1) is used by
  the web app (builds it), the Worker (validates it) and the Go notifier (evaluates it).
  In one repo, one pull request changes all three at once and CI tests them together.
  With four repos you would need versioned packages and coordinated releases.
- **`data/companies.yaml` is the interface between the agent and the pipeline.**
  The agent opens a PR against it; the pipeline reads it. Same repo means
  "merge the PR" is the deploy.
- **Free Actions minutes are per public repo**, and one repo = one place for secrets.

Trade-off: CI must avoid running everything on every change. We'll use path filters
(`paths: ['worker/**']`) so a Worker change doesn't rebuild the Go pipeline.

Rejected alternative: polyrepo. Makes sense for large teams with independent release cycles; we have neither.

---

## 2. Where secrets live (the most important idea in this chunk)

The repo is **public**: anyone can read every file and every commit forever.
A secret committed once is leaked even if deleted in the next commit (it remains in git history).

| Place | Who reads it | What goes there |
| --- | --- | --- |
| `.env.example` (committed) | Everyone | Variable **names** with fake placeholder values. Documentation only. |
| `.env` (gitignored) | You, locally | Real or local-dev values for running the pipeline on your laptop |
| `worker/.dev.vars` (gitignored) | `wrangler dev` locally | The Worker's local secrets |
| GitHub Actions secrets | Workflows at run time | Production values for the pipeline and agent |
| Cloudflare secrets (`wrangler secret put`) | The deployed Worker | Production values for the Worker |

GitHub masks secrets in workflow logs, and secrets are **not** passed to workflows
triggered by pull requests from forks. That second rule matters for a public repo:
a stranger cannot open a PR that prints our tokens.

**Principle of least privilege:** each token can do only its one job.
`CF_API_TOKEN` can edit D1 only; `GH_PR_TOKEN` can open PRs on this repo only.
If one leaks, the damage stays small.

Note: Vite only exposes variables prefixed `VITE_` to browser code, and anything
exposed to the browser is public. So `VITE_*` values must never be secrets.

---

## 3. `.gitignore`: what it protects against

Three groups:

1. **Secrets** (`.env`, `.dev.vars`, keys). Stops accidental leaks. Note the
   `!.env.example` line: "ignore every `.env.*` except this one".
2. **Build output and dependencies** (`node_modules/`, `dist/`, `.venv/`, `bin/`).
   They can be rebuilt from lockfiles, they are large, and they differ per machine.
   The **lockfiles** (`go.sum`, `pnpm-lock.yaml`, `uv.lock`) *are* committed:
   they pin exact versions so CI and your laptop install the same code.
3. **Personal/editor files.** These aren't project state.

---

## 4. The Makefile: one entry point

`make lint` and `make test` are the commands both you and CI run. Each component
adds its own target (`test-go`, `test-worker`, …) and the top-level `test` calls all of them.

Why: CI then runs the exact commands you ran locally. "Works on my machine but
fails in CI" usually means the two ran different commands.

Why Make and not npm scripts or a custom script: Make exists on every Linux machine
and GitHub runner, doesn't belong to any one of our three languages, and `make help`
documents itself (the `## comment` after each target).

---

## 5. MIT license

Permissive: anyone may use, modify, or sell the code if they keep the copyright notice.
It suits the "free, open-source" goal and makes contributions easy.
(GPL would force derivatives to be open-source too; we chose MIT for adoption.)

---

## 6. Toolchain choices

| Tool | Role | Why |
| --- | --- | --- |
| `uv` | Python package + interpreter manager | Very fast, writes a lockfile, and installs its own Python 3.12 without touching the system Python (3.14 on this machine). |
| `pnpm` | Node package manager | Content-addressed store (each package version stored once on disk), strict about undeclared dependencies, good with monorepos. Enabled via `corepack`, which ships with Node. |
| Wrangler | Cloudflare CLI | Installed per project (`worker/package.json` dev dependency) so its version is pinned in the lockfile, not whatever is installed globally. |

---

## Check yourself

1. You committed a real `TELEGRAM_BOT_TOKEN`, noticed and deleted it in the next commit. Are you safe? What must you do?
2. Why commit `pnpm-lock.yaml` but not `node_modules/`?
3. Why is it safe that a stranger can open a PR against our public repo that edits a workflow?
4. Give one concrete reason the filter schema argues for a monorepo.
5. Could `VITE_API_BASE_URL` hold an API key? Why not?

<details><summary>Answer to 1</summary>
No. The token is still in git history and may already have been scraped (bots scan
public GitHub in near real time). Revoke/rotate the token immediately (BotFather → /revoke),
then store the new one only in secrets. Rewriting history is not enough on its own.
</details>
