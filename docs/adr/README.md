# Architecture decision records

An ADR records one significant decision: the situation, what we chose, what we rejected and what
it costs us. Small decisions (tool versions, conventions) go in the decisions table in
[`../progress.md`](../progress.md) instead.

ADRs are **append-only**. An accepted ADR is not rewritten when we change our minds: a new ADR
supersedes it, and the old one's status changes to "Superseded by ADR-NNNN". The original
reasoning stays readable.

Any change that would add a paid service, an always-on server or a new data source beyond
ADR-0002 needs a new ADR and maintainer approval before code is written.

| # | Decision | Status |
| --- | --- | --- |
| [0001](0001-zero-cost-architecture.md) | Zero-cost architecture: free tiers only, no always-on server | Accepted |
| [0002](0002-official-ats-apis-only.md) | Job data only from official public ATS job-board APIs | Accepted |

## Template

Copy this into `NNNN-short-title.md` with the next number.

```markdown
# ADR-NNNN: Title

- **Status:** Proposed | Accepted | Superseded by ADR-NNNN
- **Date:** YYYY-MM-DD

## Context

The situation and the forces at play: requirements, constraints, what is uncertain.

## Decision

What we will do, stated plainly.

## Alternatives considered

Each serious option and why it lost.

## Consequences

What becomes easier and what becomes harder, including the costs we accept,
and how we will notice if the decision stops holding.
```
