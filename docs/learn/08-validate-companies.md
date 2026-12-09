# 08: `companies.yaml` and `validate-companies`

Chunk 1.6. The list of job boards to poll now has a schema, a validator, and a CI gate. It's the
first real logic in the Go CLI.

```
data/companies.yaml                       the list (header only for now; chunk 1.8 seeds it)
pipeline/internal/companies/
├── companies.go                          Company type, Parse, Validate, Problem
└── companies_test.go                     table-driven: 10 valid files, 38 problem cases
pipeline/cmd/earlybird/
├── validate_companies.go                 the subcommand: read file, print problems, exit code
├── validate_companies_test.go            exact-output tests
└── testdata/companies_{valid,invalid}.yaml
```

Try it: `make lint-data`, or add a broken entry to `data/companies.yaml` and run it again.

---

## 1. Why a YAML file in git, not a database table

The board list is small (thousands of rows), changes slowly, and **every change must be reviewed**:
a wrong board means polling someone else's jobs under the wrong company name. Git gives us all of that
for free:

- **Review:** every addition is a pull request with a diff a human approves.
- **History and blame:** who added a board, when, and in which PR.
- **CI:** the validator runs on the PR before anything merges.
- **Zero cost** (ADR-0001): no database needed for this.

The poller reads the file at the start of each run. Runtime facts (last poll, ETag, failures) are
**not** in this file. They live in the poll state in R2. Configuration that humans edit is kept
separate from state that machines write.

## 2. Parse, then Validate

| Step | Question | Examples of problems |
| --- | --- | --- |
| `Parse(data)` | Is this a well-formed list of entries? | YAML syntax, top level isn't a list, unknown key, duplicate key, a list where a string belongs |
| `Validate(list, today)` | Is each entry correct, and is the list consistent? | Bad id format, URL as domain, unsupported ATS, duplicate board, future date |

Two design rules:

- **Report everything, not the first error.** Both return a `[]Problem`, not an `error`. When the
  onboarding agent's PR adds 30 boards with 4 mistakes, one CI run shows all 4. Stopping at the first error would mean
  four fix-push-wait cycles.
- **`today` is a parameter.** `Validate` never reads the clock, so "is in the future" tests are
  deterministic forever. The CLI passes `time.Now().UTC()`; tests pass a fixed date. This is
  dependency injection in its simplest form: pass the thing in instead of reaching out for it.

The CLI prints `path:line: message`, the format compilers use. Editors (VS Code's terminal) and CI logs
turn it into a clickable link. `make lint-data` runs the binary from the repo root so the path reads
`data/companies.yaml`.

## 3. YAML traps, and how the code avoids them

YAML is friendly to write and full of surprises to parse.

**Implicit typing.** Unquoted values get guessed types: `0123` may be read as a number, `2026-12-20` as a
timestamp, `yes`/`no` as booleans in YAML 1.1 (the "Norway problem": the country code `NO` became
`false`). Our fix: **every field is a Go `string`**, so the library keeps the raw text, and we check
formats ourselves. We verified this behaviour with a probe before relying on it: `0123` stays
`"0123"`, `yes` stays `"yes"`, the date stays `"2026-12-20"`.

**Silent typos.** By default, unknown keys are ignored: `bord: acme` would decode into a company with an
empty `board` and a confusing "board: required" error, or worse, a typo in an optional field would
disappear without a trace. We reject unknown keys explicitly and list the allowed ones.

**Line numbers.** Decoding straight into structs loses positions. We decode into a `yaml.Node` tree
first (every node knows its line), then decode each entry separately. That gives a line number for every
problem, and one bad entry doesn't stop the others from being checked.

**Duplicate keys.** `id:` twice in one entry is caught by the library's decoder; we turn its
message into a `Problem` with the line it reports.

Known limitation: field-level problems from `Validate` point at the **entry's first line**, not
the field's own line. Each entry is 8 lines and the message names the field, so this is good enough. Storing
a line per field would complicate the type for little gain.

## 4. The rules and why each exists

| Rule | Why |
| --- | --- |
| `id` is a lowercase slug, unique | It appears in URLs (`/companies/acme-labs`) and job IDs. |
| `domain` is a bare hostname, no `www.` | The onboarding agent matches companies by domain ("a domain match always wins", blueprint §14.3). `acme.com` and `www.acme.com` must not look like two companies. |
| `board` uses an **allowlist** of characters | The board is pasted into a URL (`.../boards/{board}/jobs`). A `/`, `?` or `#` would change *which* URL we call, which is a classic injection bug. An allowlist (only these characters) is safer than a denylist (everything except these), because you can't forget a dangerous character you never allowed. |
| Recruitee/Workable boards are DNS labels | Their board is a **subdomain** (`{board}.recruitee.com`), so it must follow DNS rules. |
| `(ats, board)` unique, case-insensitive | Polling one board twice would double every job and every alert. `Acme` vs `acme` is almost certainly the same board, so we flag it. A false positive costs a reviewer 10 seconds. A false negative costs duplicate alerts to users. |
| `domain` **not** unique | One company can have two boards (say an India board on Lever and a global one on Greenhouse) under two ids. |
| `verified_at` not in the future, with 1 day of slack | CI runs in UTC. A maintainer in India (UTC+5:30) writing today's date after midnight IST is still "tomorrow" for UTC. |

Not checked here: **is the board reachable?** That needs the ATS adapters (Phase 2) and network
calls. A schema check should be fast, offline and deterministic. `validate-board` will do the
live check.

## 5. Choosing a dependency: `go.yaml.in/yaml/v3`

The blueprint named `gopkg.in/yaml.v3`. Before adding it we checked: its repository
(`go-yaml/yaml`) is **archived**, last release v3.0.1 in 2022. The YAML organisation maintains the
continuation as `go.yaml.in/yaml/v3` (v3.0.6, October 2026) with the **same API**; only the import path
changed. A `v4.0.0` also exists, but v3 is the API the blueprint was written against. The blueprint
was updated in the same change.

Habit: before adding a dependency, check that it's maintained (archived? last release?), and prefer
the standard library when it's enough. Go's stdlib has no YAML, so we need one.

`go mod tidy` also added a few lines to `go.sum`. Those are **checksums** of modules in the
build graph (including test-only ones), which Go uses to verify downloads. They add no code to the
binary.

## 6. Testing approach

- **A builder helper:** `entry(map[string]string{"board": "acme/../x"})` renders a valid entry with one
  field changed. Each test case then states only what's different, so 38 cases stay readable.
- **Every problem must be expected:** the test fails on *extra* problems too, which catches rules
  that fire when they shouldn't (false positives).
- **Exact output for the CLI:** the invalid-file test compares the full stderr byte for byte, so
  any change to the message format is a deliberate, reviewed test update.
- **Mutation check:** after the tests passed, we broke three rules on purpose (case-sensitive board
  dedupe, no unknown-key check, no timezone slack) and confirmed a test failed for each. A test
  that passes whether the code is right or wrong is worth nothing.

## 7. Wiring

- `make lint-data` builds the CLI and validates `data/companies.yaml`. It's part of `make lint`.
- CI: the Go job now also runs for changes under `data/`, and runs `make lint-data`.

---

## Check yourself

1. Why does `Validate` take `today` as a parameter instead of calling `time.Now()`?
2. What would go wrong if `Company.Board` were declared as an `int` for Greenhouse boards like `0123`?
3. Why reject unknown keys? Give a concrete bad outcome of ignoring them.
4. Why is the board checked with an allowlist of characters? What attack or bug does it prevent?
5. Why is `(ats, board)` unique but `domain` not?
6. A maintainer in Bengaluru commits `verified_at: 2026-12-10` at 01:00 IST on Dec 10. Does CI pass? Why?
7. Why is "board reachable" not part of this command?
8. How do you know the tests would catch a broken rule?
