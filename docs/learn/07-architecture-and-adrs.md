# 07: Architecture doc and ADRs (documenting decisions)

Chunk 1.5. No code: three documents that let a newcomer understand the system and the reasons
behind it without reading the 1,000-line blueprint.

```
docs/
├── architecture.md                      how it fits together now (with status per component)
└── adr/
    ├── README.md                        what an ADR is, index, template
    ├── 0001-zero-cost-architecture.md
    └── 0002-official-ats-apis-only.md
```

Note [00](00-big-picture.md) already explains the architecture itself. This note is about
**how a project records its design**, and how to defend our two biggest decisions.

---

## 1. Each document answers one question

| Document | Question | Changes |
| --- | --- | --- |
| `blueprint.md` | What should we build, and how do we know it's done? | Rarely; it's the spec |
| `architecture.md` | How do the parts fit together **today**, and where's the code? | Whenever a component becomes real |
| `adr/NNNN-*.md` | Why X and not Y, and what did choosing X cost? | Never edited; superseded by a new ADR |
| `progress.md` decisions table | Small choices (versions, conventions) | Appended |
| `learn/` | How does it work underneath, explained for teaching? | Per chunk |

Mixing these is what makes docs rot. A spec that also tries to be the current-state map goes stale
the day the code changes. A decision written into the architecture page loses its "why" the next time
someone edits the page. One question per document keeps each one maintainable.

## 2. What an ADR is (Architecture Decision Record)

An ADR is a short file about **one** decision, in a fixed shape (Michael Nygard's format, plus an
alternatives section):

- **Context:** the forces at play. Requirements, constraints, unknowns. Written so that someone who
  wasn't there understands the pressure.
- **Decision:** one plain statement.
- **Alternatives considered:** the serious options and why each lost. This is the most valuable
  section, because it answers the "why didn't you just…?" questions before anyone asks them.
- **Consequences:** what gets easier **and what gets harder**. An ADR that lists only benefits is
  a sales pitch. The costs are what future maintainers need to know.

Two properties make ADRs work:

1. **Append-only.** When we change our minds, we write a new ADR that supersedes the old one, and the old one
   is marked "Superseded by ADR-NNNN". The history of reasoning survives. Compare a wiki page edited
   in place: you can see the current answer but not why it changed.
2. **Written for the person who wants to undo the decision.** They'll usually be right that the
   decision has a cost. The ADR shows we knew, what we accepted in return, and what evidence would
   justify revisiting (ADR-0002 states its own revisit trigger).

**Big vs small:** write an ADR when undoing the decision would be expensive or would change the
product's promises (cost model, data sources, storage engine). Tool versions and conventions go in
the decisions table.

## 3. The architecture in five sentences

You should be able to say this to anyone:

1. Earlybird has a **batch half** and a **serving half** that never call each other.
2. Every 15 minutes a GitHub Actions run polls companies' public ATS job-board APIs, extracts
   fields, writes files to R2 and sends Telegram alerts.
3. The website is static files on Cloudflare Pages that fetch those R2 files directly from the CDN.
4. A small Cloudflare Worker handles the only truly dynamic parts: the Telegram webhook, forms, and
   job pages with link previews. A small SQLite database (D1) holds subscriptions.
5. Nothing runs all the time, so it costs ₹0. The price is freshness bounded by a schedule
   (about 30 minutes) and careful budgets around every free tier.

**Why "meet in storage" matters:** if GitHub Actions is down, the site still serves the last
snapshot. If the site is down, the pipeline keeps running. Each half can fail, be rerun or be
replaced without the other noticing. This is **decoupling through data**: the contract between the
halves is the file format in R2 (blueprint §10), not an API call.

## 4. Defending ADR-0001 (zero cost)

| Challenge | Answer |
| --- | --- |
| "A small VPS is simpler." | The code is simpler, but running it isn't: patching, backups, uptime, and a bill that must be paid forever by someone. Our load is a 10-minute burst every 15 minutes; a VM would mostly be paying for idle time. |
| "Free tiers can disappear." | True. That's why every metered call has a fallback (rules-only extraction), and why storage is portable: R2 speaks the S3 API, D1 is SQLite. |
| "15–30 minutes isn't real time." | Correct, and accepted: a role that opened 20 minutes ago is still very early. Polling more often would spend the run budget on boards that rarely change. |
| "What's the weakest point?" | State in a file instead of a database: we need optimistic locking (ETag conditional writes) where a DB would give us transactions. |

## 5. Defending ADR-0002 (official ATS APIs only)

| Challenge | Answer |
| --- | --- |
| "LinkedIn has far more jobs." | Their terms forbid automated collection, content needs login, and bot defences make it fragile. It would also import reposts and scams. Our promise is *official, correct* roles. |
| "Why not scrape careers pages?" | Every page is a bespoke, often JavaScript-rendered scraper that breaks silently on redesign. ATS APIs give one adapter per vendor covering every company on it. |
| "Isn't coverage too small?" | It's the main cost, and we measure it: `/coverage` shows requested-but-unsupported companies. ADR-0002 says when to revisit. |
| "What if an ATS changes its API?" | Recorded fixtures pin the expected shape in tests; a daily contract check hits the live API and fails loudly. |

## 6. A habit worth keeping

When you're tempted to say "obviously we should…", ask: *what would I have to give up?* If you
can't name a cost, you haven't understood the decision yet. Every ADR here has a "Harder" list for
that reason.

---

## Check yourself

1. Which document would you update when the Worker gains its first D1 query? Which one would you
   **not** edit if we later decided to add a paid database?
2. What does "append-only" mean for ADRs, and what problem does it solve?
3. Name two consequences of ADR-0001 that make the engineering harder, and the mitigation for each.
4. Explain "the two halves meet in storage". What keeps working when GitHub Actions is down?
5. Give the strongest argument for scraping LinkedIn, and the answer to it.
6. What evidence would justify a new ADR that adds a Workday adapter?
7. Why is the "Alternatives considered" section often more useful than the "Decision" section?
