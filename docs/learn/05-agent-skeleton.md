# 05: The Python agent skeleton (uv, pytest, ruff)

Chunk 1.3c. The onboarding agent's Python project exists, with its first real function
(`slug_candidates`) and table-driven tests. LangGraph and the actual agent arrive in Phase 7.
With this chunk all four parts of the monorepo (Go, Worker, web, agent) build, lint and test
through one `make lint` / `make test`.

```
agent/
├── pyproject.toml        project metadata, dependencies, ruff + pytest config (one file)
├── .python-version       "3.12": which interpreter uv uses
├── uv.lock               exact versions + hashes of every package (committed)
├── onboard/
│   ├── __init__.py       makes `onboard` a package
│   └── slugs.py          slug_candidates(), domain_root()
└── tests/test_slugs.py   parametrized pytest cases
```

Try it: `make test-agent`, or `cd agent && uv run python -c "from onboard.slugs import slug_candidates as s; print(s('Acme Labs','acme.co.in'))"`.

---

## 1. Why the agent is Python when everything else is Go/TS

The agent is the one component built around an LLM tool loop (blueprint §14). The mature
agent frameworks (LangGraph here) and HTML parsing libraries are Python-first.
Using the language the ecosystem is strongest in beats forcing Go.
The cost is one more toolchain, which `uv` keeps small.

The agent **never writes data directly**: it opens a pull request against `data/companies.yaml`
that a human merges. So the Python code is isolated from the Go pipeline. They share a YAML file, not code.

## 2. uv: what it replaces and why

The traditional Python workflow uses several tools:

| Job | Traditional | uv |
| --- | --- | --- |
| Install a Python version | pyenv / system packages | `uv python install 3.12` |
| Create a virtual env | `python -m venv .venv` | automatic |
| Install packages | `pip install -r requirements.txt` | `uv sync` |
| Pin exact versions | pip-tools / poetry | `uv.lock` (automatic) |
| Run a command in the env | `source .venv/bin/activate` | `uv run <cmd>` |

**What a virtual environment is:** a folder (`agent/.venv`) with its own `python` and its own
`site-packages`, so this project's packages never mix with the system Python or other projects.
Your system has Python 3.14; this venv uses uv's own 3.12.16. Neither touches the other.

**Why uv is fast:** written in Rust, resolves dependencies in parallel, and keeps a global cache
where packages are hard-linked into each venv instead of copied (the same idea as pnpm's store).

**`uv run`** checks the venv matches the lockfile (syncing if needed) and runs the command inside it.
No `activate` step, so there's no "forgot to activate the venv" bug.

## 3. `pyproject.toml`: one file for everything

The modern Python standard (PEP 621) puts project metadata, dependencies and tool configs
in one file, replacing `setup.py`, `requirements.txt`, `setup.cfg`, `pytest.ini` and `.flake8`.

- `requires-python = "==3.12.*"`: the agent only claims to support what we test.
- `[dependency-groups] dev`: pytest and ruff are needed to develop, not to run the agent.
- `[build-system]` + `uv_build` with `module-root = ""`: makes `onboard/` an installable package
  (installed in "editable" mode into the venv), so tests import `from onboard.slugs import …` exactly
  like production code. The blueprint puts it at `agent/onboard/`, not the `src/` layout uv defaults to,
  so we told the build backend where it lives.

## 4. The lockfile and `--locked`

`pyproject.toml` says what we *want* (`pytest>=9.2.0`); `uv.lock` records what we *got*
(pytest 9.2.0 plus every transitive dependency, with hashes). Same split as `package.json` ↔
`pnpm-lock.yaml` and `go.mod` ↔ `go.sum`.

The Makefile runs `uv run --locked`. If someone edits `pyproject.toml` and forgets to update the
lock, commands **fail** instead of silently re-resolving. We tested it: adding `httpx` without
re-locking gave `The lockfile at uv.lock needs to be updated, but --locked was provided`.
In CI this guarantees the tested versions are the committed versions.

## 5. ruff: one tool instead of four

ruff (also Rust) replaces flake8 (lint), isort (import order), pyupgrade (modern syntax)
and black (formatting), and is roughly 10–100× faster. Our rule sets:

| Code | From | Catches |
| --- | --- | --- |
| E, W | pycodestyle | style errors |
| F | pyflakes | unused imports/variables, undefined names |
| I | isort | unsorted imports |
| B | flake8-bugbear | likely bugs, e.g. mutable default arguments (`def f(x=[])`) |
| UP | pyupgrade | outdated syntax (e.g. `Optional[str]` → `str \| None`) |

`ruff format --check` is the gofmt/Prettier equivalent. Verified: a planted file produced
`I001` + two `F401` and "would be reformatted".

## 6. pytest and `parametrize`

`@pytest.mark.parametrize` is Python's version of Go's table-driven tests: one function,
many rows, each reported separately (10 cases from 2 functions). The cases document behaviour:
punctuation dropped, whitespace trimmed, URL paths ignored, no empty slugs.

pytest's **assertion rewriting** gives rich failures from a plain `assert`:
`At index 0 diff: 'acmelabs' != 'acme_labs'`. No `assertEqual` boilerplate.

## 7. The first real function: `slug_candidates`

Job boards are addressed by a slug (`boards.greenhouse.io/<slug>`). Given "Acme Labs" and
`https://www.acme.co.in`, we guess `["acmelabs", "acme-labs", "acme"]` (blueprint §14.3). Design points:

- **Guesses are cheap; validation is the truth.** A wrong guess costs one HTTP probe that
  `ValidateBoard` rejects. That's why a simple heuristic is fine, and why the two-label suffix
  list (`co.in`, `co.uk`, …) doesn't need to be complete. (The full answer is the Public Suffix
  List, an extra dependency we don't need yet.)
- **Order matters:** most likely first, so the probe loop can stop early.
- **`dict.fromkeys` to dedupe while keeping order:** a `set` would lose the order.
- **Pure function:** no network, no globals, so it's trivially testable and reusable by
  `scripts/seed_candidates.py` (chunk 1.8).

---

## Check yourself

1. What problem does a virtual environment solve? Where is ours, and which Python does it use?
2. What's the difference between `pyproject.toml` and `uv.lock`? Which one does a human edit?
3. What does `--locked` protect against in CI?
4. Why is it acceptable that `domain_root("careers.acme.com.br")` returns a wrong answer?
5. Why `dict.fromkeys(...)` instead of `set(...)` to remove duplicates?
6. Name the four older tools ruff replaces.
7. Why is the agent allowed to be Python when the pipeline is Go? What keeps the two decoupled?
