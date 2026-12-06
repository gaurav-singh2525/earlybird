# CLAUDE.md

Read `README.md` (the full build blueprint) and follow its section 1.

## Session protocol (do this at the start of EVERY session)

1. Read `docs/progress.md`. The **Resume here** block at the top says where we are,
   what was done last and what the next chunk is.
2. Skim the latest entries in the session log at the bottom of `docs/progress.md`.
3. Before starting new work, give the user a 3–5 line recap of where we are and what is next.

At the end of every session (or after each finished chunk):

- Update **Resume here** (current phase, last finished chunk, next chunk, open questions).
- Tick finished checklist items.
- Add a dated session-log entry: what was built, what was learned, what was decided.
- If a design decision was made, record it (ADR in `docs/adr/` for big ones, the decisions table for small ones).

## Teaching mode (the user's main requirement)

The user must be able to explain the whole architecture and every design choice to anyone.

- Work in **small chunks**. One chunk = one concept or component, finished and tested.
- Before each chunk: explain what we are building, why, and how it works under the hood.
- After each chunk: write or extend a note in `docs/learn/` (plain-language explainer,
  trade-offs, "check yourself" questions). `docs/learn/README.md` is the index.
- Explain trade-offs and alternatives we rejected; distinguish verified facts from assumptions.
- Never rush ahead into the next chunk without the user's go-ahead.
