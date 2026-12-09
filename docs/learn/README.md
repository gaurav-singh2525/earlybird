# Learning notes

Plain-language explainers, one per concept or component, written as we build.
Read them in order; each ends with "check yourself" questions.

| # | Note | Covers |
| --- | --- | --- |
| 00 | [The big picture](00-big-picture.md) | The whole system, the life of one job, why each tool, cost model |
| 01 | [Repo foundations](01-repo-foundations.md) | Monorepo, where secrets live, .gitignore, Makefile, license, toolchain |
| 02 | [Go CLI skeleton](02-go-cli-skeleton.md) | Go modules, cmd/ vs internal/, subcommand dispatch, exit codes, signals, lint, race detector |
| 03 | [Worker skeleton](03-worker-skeleton.md) | V8 isolates, bindings, compatibility date, Hono, testing in workerd, pnpm workspace, supply-chain safety |
| 04 | [Web skeleton](04-web-skeleton.md) | SPA vs SSR, Vite dev/build, hashed assets, React basics, jsdom + Testing Library, Rules of Hooks, engines |
| 05 | [Agent skeleton](05-agent-skeleton.md) | Why Python, uv and virtual envs, pyproject, lockfile + --locked, ruff, pytest parametrize, slug guessing |
| 06 | [CI workflow](06-ci-workflow.md) | Runners/jobs/steps, Makefile as source of truth, path filters, gate job, token permissions, SHA pinning, caching, branch protection ruleset |
| 07 | [Architecture doc and ADRs](07-architecture-and-adrs.md) | Which doc answers which question, ADR format and append-only rule, the architecture in five sentences, defending the two big decisions |
| 08 | [validate-companies](08-validate-companies.md) | Config in git vs DB, Parse/Validate split, report-all errors, YAML typing traps, allowlist for URL parts, choosing a dependency, mutation check |
