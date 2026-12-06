# 02: The Go CLI skeleton

Chunk 1.2. The `earlybird` binary exists, every subcommand is stubbed, and
`make lint` / `make test` check it.

```
pipeline/
├── go.mod                     module path, Go version, pinned tools/deps
├── go.sum                     checksums of every dependency (tamper protection)
└── cmd/earlybird/
    ├── main.go                wires the real OS (args, stdout, signals) to run()
    ├── commands.go            subcommand table, dispatch, exit codes, flag parsing
    └── main_test.go           table-driven tests of run()
```

Try it: `make build-go && pipeline/bin/earlybird help`

---

## 1. Why a module inside `pipeline/` and not at the repo root

`go.mod` lives in `pipeline/`, so the module is `github.com/gaurav-singh2525/earlybird/pipeline`.
The Go toolchain then only looks at `pipeline/`: it never walks into `web/node_modules`
or `agent/.venv`. Each language owns its folder and its own dependency file
(`go.mod`, `package.json`, `pyproject.toml`). That's the monorepo idea from note 01.

The module path matches the GitHub URL. That's a convention, not a requirement for us
(nobody will `go get` our pipeline), but it's standard and unique.

## 2. `cmd/` and `internal/`: Go's two layout conventions

- **`cmd/<name>/`** holds `package main` for each binary. Keep it thin: wiring only.
- **`internal/`** (coming in Phase 2) holds the real logic: `ats`, `state`, `extract`, …
  The Go **compiler enforces** that a package under `internal/` can only be imported by code
  inside the parent of `internal/`. So nothing outside `pipeline/` can depend on our
  internals, and we can change them freely. It's the language-level version of "private".

## 3. One binary, many subcommands (like `git` or `docker`)

```
earlybird poll | extract | publish | notify | validate-companies | validate-board | eval
```

**Why one binary instead of seven programs:** the steps share almost all their code
(config, R2 client, job model, logging). One build, one artifact for CI to cache,
and a consistent interface.

**How dispatch works** (`commands.go`):

1. `commands()` returns a **slice** of `{name, summary, run}`. A slice, not a map,
   because Go randomizes map iteration order and we want help listed in a fixed order.
2. `run()` takes `args[0]`, finds the matching command, and calls its `run` with the rest.
3. Each subcommand owns its **own `flag.FlagSet`**, so `notify --dry-run` (Phase 6)
   can never clash with flags on `poll`.

**Why the standard `flag` package and not Cobra?** Cobra adds shell completion,
nested commands and fancy help. We need seven flat commands that CI runs, not humans.
"Avoid unnecessary dependencies": the stdlib covers this in about 100 lines we fully understand.
If the CLI ever grows nested commands, revisiting this is cheap.

## 4. The testability trick: `run(ctx, args, stdout, stderr) int`

`main()` is three lines: build a context, call `run`, exit. All logic lives in `run`,
which takes its inputs and outputs **as parameters** instead of using the globals
`os.Args`, `os.Stdout` and `os.Exit`.

Why: a function that calls `os.Exit` would kill the test process. One that writes to
`os.Stdout` can't be checked. By passing `bytes.Buffer`s in tests, we call the CLI like
a normal function and assert on its exit code and output. This is **dependency injection**
in its simplest form: no framework, just parameters.

`flag.ContinueOnError` serves the same goal. The default (`ExitOnError`) would call
`os.Exit` itself on a bad flag. We make it return an error so `run` decides the exit code.

## 5. Exit codes are an API

| Code | Meaning | Example |
| --- | --- | --- |
| 0 | Success | `earlybird help` |
| 1 | Ran and failed | network down, stub not implemented |
| 2 | Called wrongly | unknown command, unknown flag |

GitHub Actions marks a step failed on **any** non-zero code, but the distinction helps
humans and scripts: 2 means "fix the workflow file", 1 means "something at run time broke".
Errors are classified with **sentinel errors** and `errors.Is`: we wrap
(`fmt.Errorf("%w: ...", errUsage)`) so context is added without losing the error's identity.

## 6. Signals and graceful shutdown (`main.go`)

When a workflow is cancelled or hits its timeout, GitHub Actions sends the process
**SIGINT**, waits a few seconds, then sends **SIGTERM**, and finally force-kills it.
`signal.NotifyContext` turns those signals into a cancelled `context.Context`.

Every long operation will take that `ctx` (HTTP requests, R2 uploads). When it's cancelled
they return early, and crucially the pipeline can **skip writing state** instead of
being killed halfway through a write. This prepares for the ETag-protected
state save in Phase 2.

Subtle detail: `os.Exit` does **not** run deferred functions, so `stop()` is called
explicitly before it instead of `defer stop()`.

## 7. Linting: three layers

| Check | Catches | Why |
| --- | --- | --- |
| `gofmt -l` | Unformatted code | Go has one official format; no style debates in review |
| `go vet` | Suspicious code the compiler allows (wrong `Printf` verbs, copied locks, …) | Ships with Go, near-zero false positives |
| `staticcheck` | Bugs, dead code, deprecated APIs, simplifications | The most respected third-party Go analyzer |

**How staticcheck is installed:** `go get -tool` (Go 1.24+) records it in `go.mod` as a
`tool` line, and `go tool staticcheck` runs that exact pinned version. No global install,
so every laptop and CI runner uses the same version. Its dependencies show up in `go.mod` as
`// indirect`, but they are **not** compiled into the `earlybird` binary.

Rejected: `golangci-lint` (runs many linters at once). It's powerful, but it's a separate
binary whose maintainers advise against installing it via `go tool` due to dependency
conflicts. Staticcheck + vet covers what matters now; we can add it later if needed.

We also proved the lint **fails** when it should (a misformatted temp file → exit 2).
A check you've never seen fail isn't proven to work.

## 8. Tests: table-driven, with the race detector

`main_test.go` lists cases as rows: `{args, wantCode, wantStdout, wantStderr}`.
Adding a case is one line, and `t.Run` gives each row its own name in the output.
This is the idiomatic Go testing style; we'll use it heavily for the regex extractors.

`go test -race` builds the code with the **race detector**, which instruments memory
accesses and reports two goroutines touching the same data without synchronization.
It needs cgo (a C compiler), which is why we checked for `gcc`. It matters from Phase 2
on, when 16 goroutines poll boards concurrently.

`go.sum` holds a cryptographic hash of every dependency. If someone tampers with a module
on the proxy, the build fails. It's committed for the same reason as other lockfiles.

---

## Check yourself

1. Why does `run` take `stdout` and `stderr` as parameters instead of using `fmt.Println`?
2. What would go wrong in a test if `newFlagSet` used `flag.ExitOnError`?
3. Why is `commands()` a slice and not a `map[string]command`?
4. `poll` is in the middle of saving state when the workflow times out. Walk through what happens, signal by signal.
5. Why `stop(); os.Exit(code)` and not `defer stop()`?
6. Someone in another repo tries to import `.../pipeline/internal/ats`. What happens?
7. Why is staticcheck in `go.mod` but not in the built binary?
