# ADR-0001 — ADR template and record discipline

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer

## Context

Where and how architectural decisions are recorded has to be settled. Without a
record, two problems are unavoidable.

**The rationale is lost.** When it is not known why a structure in the code is
the way it is, every change requires arguing it out from scratch. Knowing that
"the poller runs every 10 seconds" is not enough; why 10 seconds, why not a cron
library, which alternative was ruled out — if these are not written down, the
decision eventually looks arbitrary.

**An unwritten rule gets violated.** When an urgent business need arrives,
skipping the layers and writing straight to the table is the shortest path. If
there is no written place saying this breaks a rule, the violation goes
unnoticed and becomes permanent.

## Decision

Every architectural decision is kept in a separate file, in Nygard format:

```
docs/02-architecture/adr/NNNN-slug.md
```

Below the file title there are four mandatory fields:

| Field | Content |
|---|---|
| Status | Proposed / Accepted / Superseded by NNNN |
| Date | The day the decision was made |
| Decision-maker | The role that made the decision |
| Decision type | Business requirement or technical preference |
| Related | Links to other ADRs it depends on |

The body consists of four sections: **Context → Decision → Why not the alternatives → Consequences**.

Three rules:

1. **If a decision changes, the file is not deleted.** A new ADR is written and
   the old one's status becomes `Superseded by NNNN`. The old rationale stays
   readable.
2. **The "Why not the alternatives" section is mandatory.** The rejected option
   is written with its name and its concrete cost. A single line saying "it's
   bad" is not enough.
3. **The decision type is written down.** Some decisions come from the business
   itself (which marketplaces will be supported, where the backup goes); others
   are technical preferences (test strategy, CI pipeline). When a decision is
   reconsidered six months later, you need to know which kind it is: a business
   requirement is not up for debate, a technical preference is.

Numbers are chronological, not grouped by topic. A number is used only once.

## Why not the alternatives

### One big `decisions.md`

Keeping all decisions in a single file. Searching is easy but change tracking is
impossible: which line changed when and why gets lost in git history, because
the file changes in dozens of places in a single commit. Also, as the file
grows, when a decision is changed the old text is deleted and the history of the
rationale disappears.

### More detailed templates like MADR or Y-statements

MADR's "Decision Drivers", "Considered Options", and "Pros and Cons of the
Options" sections carry the same information as the four headings but with more
structure. In a one-person project, sections that go unfilled make the template
unreliable.

### Keeping no decision record

The second problem in the Context section. Without a record, the architecture
becomes whatever the code happens to be at the moment; there is no reference
left to say that a deviation is a deviation.

## Consequences

**The good**

- In code review there is a single place to answer "why is this like this".
- Decision changes stay visible; the `Superseded by` chain carries the project's
  history of thinking.
- An ADR folder on GitHub shows a technical reviewer of the project that the
  architecture was built through discussion.

**The cost**

- Opening a file for every decision. For small decisions it looks overly
  bureaucratic.
- 36 files are too many for a first read; the index file (`README.md`) exists
  for this reason.
