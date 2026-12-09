# 06: The CI workflow (GitHub Actions)

Chunk 1.4. Every pull request and every push to `main` now lints, tests and builds the parts
of the monorepo it touches, on a fresh GitHub machine. The workflow is one file:
`.github/workflows/ci.yml`.

```
                 ┌────────────────────────┐
  PR / push ───► │ changes                │  which components were touched?
                 └──┬──────────┬───────┬──┘
                    ▼          ▼       ▼
                   go         ts     agent        (in parallel; skipped if untouched)
                    └──────────┼───────┘
                               ▼
                            ci-ok                 one result for branch protection
```

Try it: open any PR and look at the "Checks" tab, or run the same commands locally with
`make lint test build` (CI calls the same targets).

---

## 1. What CI is for

On a laptop, "it works" can mean "it works with my global tools, my stale cache, and the file
I forgot to commit". A CI runner is a **fresh virtual machine** created for each job and thrown
away afterwards. If the check passes there, it passes from the repository alone. That is the
real meaning of "green".

Vocabulary:

| Term | Meaning |
| --- | --- |
| **Workflow** | A YAML file in `.github/workflows/`. Ours is `ci.yml`. |
| **Event / trigger** | What starts it: `pull_request`, `push`, `schedule`, `workflow_dispatch` (manual button). |
| **Job** | A group of steps that runs on **one** fresh VM. Jobs run in parallel unless linked by `needs`. |
| **Step** | One shell command (`run:`) or one reusable **action** (`uses:`). Steps in a job share the disk. |
| **Action** | Someone's packaged code, for example `actions/setup-go`, which installs Go. |
| **Runner** | The VM. `ubuntu-24.04` is GitHub-hosted, free and unlimited for public repos. |

Jobs do **not** share files. That's why each job starts with its own `actions/checkout` and
why outputs from `changes` travel through `outputs:` rather than files.

## 2. The Makefile stays the source of truth

Every job does two things: install a toolchain, then call `make <target>`. CI never repeats the
commands (`gofmt -l`, `ruff check`, …). If we change how linting works, we change the Makefile
once and the laptop and CI change together. A CI file that re-implements commands drifts
from local runs, and then you get "passes locally, fails in CI" with no obvious reason.

Each check is a **separate step** (`make lint-go`, then `make test-go`, …) rather than one
`make lint test`, so the UI shows exactly which one failed.

## 3. Path filters: run only what changed

A PR that only touches `agent/` does not need to type-check the React app. The `changes` job asks
git which files the PR touched:

```bash
git diff --name-only HEAD^1 HEAD
```

For a `pull_request` event, GitHub checks out a **merge commit**: "the PR as if merged into
main". Its first parent (`HEAD^1`) is main, so the diff is exactly the PR's changes. That's
why checkout uses `fetch-depth: 2` (the default of 1 would not have the parent).

Each component gets a regex. `Makefile` and `ci.yml` count as **shared**: changing them can
break every component, so they turn everything on. The patterns are anchored (`^pipeline/`),
so a file like `mypipeline/x.go` does not count. Docs-only PRs skip all three jobs.

**Pushes to main always run everything**, for two reasons:
- the README badge should describe all of main, not just the last commit's corner;
- caches (next section) saved on `main` are readable by every PR branch, but a cache saved on a
  PR branch is only visible to that branch. Full runs on main keep the shared caches warm.

**Rejected alternative:** the popular `dorny/paths-filter` action. It works well, but it is third-party
code running with our token for something 10 lines of shell can do. Fewer dependencies means less
supply-chain risk (section 5).

**Rejected alternative:** workflow-level `on: pull_request: paths: [...]`. When the filter skips
the **whole workflow**, no check is reported at all. If that check is required by branch
protection, the PR waits forever for a check that never comes. Job-level skips plus a gate job
(section 4) avoid this.

## 4. The gate job: `ci-ok`

Branch protection ("require these checks to pass before merging") wants a fixed list of check
names. Our component jobs sometimes **skip**, and a skipped job is not a pass.
So we add one job that always runs (`if: always()`), looks at every needed job's result, and:

- passes if each one is `success` or `skipped`;
- fails on `failure` or `cancelled`.

Only `CI result` needs to be marked as required. Adding a fourth component later only touches
`needs:`, not the repository settings.

## 5. Security choices

CI runs code from pull requests, **including PRs from strangers' forks**, and it can hold a token.
Each choice below closes one hole:

| Choice | Threat it blocks |
| --- | --- |
| `permissions: contents: read` | A compromised step can't push code, edit releases or comment. GitHub's default token can be broader. |
| `pull_request`, not `pull_request_target` | `pull_request_target` runs with **secrets** and a write token in the base repo's context. Combined with checking out PR code, it lets a fork run arbitrary code with your secrets. With `pull_request`, fork PRs get no secrets and a read-only token. |
| Actions pinned to a **commit SHA** | A tag like `v7` is a movable pointer. If an action's maintainer account is hijacked, the attacker can move the tag to malicious code, as happened to `tj-actions/changed-files` in March 2025: its tags were repointed to code that printed CI secrets into public build logs. A SHA can't be moved. The `# v7.0.1` comment says which release it is. |
| `persist-credentials: false` | By default checkout leaves the token in `.git/config` for later steps, including any third-party tool you run. We never push from CI, so we don't keep it. |
| `timeout-minutes` on every job | The default is **6 hours**. A hung test would burn runner time and block the queue. |
| `--frozen-lockfile` / `--locked` | CI installs exactly what the lockfiles say, or fails. It never silently resolves new versions. |

The trade-off with SHA pinning: updates are manual. Later we can let Dependabot open PRs that bump
the SHA and comment together.

## 6. Caching

A fresh VM has no downloaded dependencies. Re-downloading every Go module, npm package and
Python wheel on every run is slow. Each setup action can save a directory at the end of a job and
restore it at the start of the next, keyed on a **hash of the lockfile**:

| Job | What's cached | Key (when it changes, the cache is rebuilt) |
| --- | --- | --- |
| go | module downloads + build cache (`setup-go`) | `pipeline/go.sum` |
| ts | the pnpm content-addressed store (`pnpm/action-setup`, `cache: true`) | `pnpm-lock.yaml` |
| agent | uv's package cache (`setup-uv`) | `agent/uv.lock` |

Caching is **only a speed-up**, never correctness. A cache miss just means a slower run, because the
lockfile still decides what gets installed. Never cache `node_modules/` or `.venv/` directly: they can
contain machine-specific build outputs, and the stores rebuild them in seconds.

## 7. Versions: one source each

| Tool | Version comes from |
| --- | --- |
| Go | `go` directive in `pipeline/go.mod` (`go-version-file`) |
| Node | `.nvmrc` (`node-version-file`), so CI gets the newest 24.x |
| pnpm | `packageManager` in `package.json` (read by `pnpm/action-setup`) |
| Python | `agent/.python-version` (uv downloads it) |
| uv | pinned in `ci.yml` to match the maintainer's machine (`0.13.13`) |

Note: `go 1.26.0` in `go.mod` makes CI use exactly Go 1.26.0, while the laptop runs 1.26.3. Both
are Go 1.26, so this doesn't matter today. Pinning a newer patch is a separate change (add a `toolchain`
line to `go.mod`).

## 8. `concurrency`

```yaml
concurrency:
  group: ci-${{ github.ref }}
  cancel-in-progress: ${{ github.event_name == 'pull_request' }}
```

If you push three commits to a PR in a minute, only the newest run matters, so the older ones are
cancelled. Runs on `main` are never cancelled: each merged commit gets its own verdict.

## 9. How this was checked

- `actionlint` (a workflow linter, also runs `shellcheck` on `run:` scripts): 0 errors.
- The path-filter logic was run against sample file lists (Go-only, docs-only, lockfile, shared
  Makefile, `mypipeline/` false positive, empty diff).
- Every `make` target the jobs call passes locally in CI order.
- First real runs on GitHub: PR #1 (5 jobs green, 1m08s) and the push to `main` (58s, caches saved).

## 10. Branch protection: making CI binding

A green check is only advice until the repository **enforces** it. `main` has a **ruleset**
(Settings → Rules; the newer form of "branch protection rules"):

| Rule | Effect |
| --- | --- |
| Require a pull request, 0 approvals | Nothing reaches `main` without a PR (so without CI). 0 approvals because GitHub forbids approving your own PR; raise it when there are co-maintainers. |
| Require status check `CI result`, source GitHub Actions | The gate must pass. Fixing the source means another app or token can't post a fake "success" with the same name. |
| Require branches to be up to date | CI must have tested the PR on top of the **current** `main`. Two PRs that each pass alone can still break each other. |
| Require linear history, squash/rebase only | No merge commits: one commit per chunk on `main`. |
| Block force pushes, restrict deletions | History on `main` can't be rewritten or removed. |
| Bypass: admin, for pull requests only | Emergency exit (e.g. Actions outage) that needs a deliberate click on a PR; still no direct pushes. |

Consequence: every change, even a docs typo, goes through branch → PR → green → squash-merge.

---

## Check yourself

1. Why does every job start with `actions/checkout`, even though `changes` already checked out the code?
2. A PR only edits `docs/progress.md`. Which jobs run, and what does `CI result` report?
3. Why does `changes` use `fetch-depth: 2`, and what is `HEAD^1` in a PR run?
4. What goes wrong if you put `paths:` on the `pull_request` trigger and mark the check as required?
5. Why pin `actions/checkout` to a SHA instead of `@v7`? What's the cost?
6. What could an attacker do with `pull_request_target` + checking out the PR's code?
7. If the pnpm cache is deleted, does CI fail? Why not?
8. Why does CI call `make test-go` instead of `go test -race ./...` directly?
9. Why is `CI result` the only required check, and why is its source locked to GitHub Actions?
10. Two PRs both pass CI and are merged one after the other, and `main` breaks. Which rule prevents this?
