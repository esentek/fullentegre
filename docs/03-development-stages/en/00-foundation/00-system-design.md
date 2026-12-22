# System design

- **Date:** 2026-11-24
- **Screen:** —
- **OpenSpec change:** —

## What was requested

FullEntegre is to be designed and written from scratch. Before any code is
written, the business domain is to be analyzed, boundaries drawn, decisions
recorded with their rationale, and the code made to obey those decisions.

## What was done

### 1. Domain-Driven Design — strategic design

The first work was done under `docs/01-domain-design/`. The strategic part of
DDD:

- **Event storming** — the firm's business flows were drawn out: marketplace
  sales, web site sales, wholesale, retail, dropshipping, stock change, customer
  and supplier registration, production. 305 events across nine flow files.
- **Subdomain classification** — the business areas were identified and it was
  decided which are distinctive (core), which supporting, and which generic.
- **Bounded contexts** — ten bounded contexts were derived by applying five
  criteria (difference in language, handoff of responsibility, data ownership,
  difference in business rule, changing together) to the events.
- **Context map** — the relationships among the ten contexts were drawn: who
  gives data to whom, what the relationship type is (Customer–Supplier,
  Partnership, OHS, ACL, Conformist). The contact surfaces with external systems
  (marketplace, shipping, invoicing gateway) were identified.
- **Glossary** — the places where the same word means something different in
  different contexts were found, and the terms were recorded with their English
  equivalents.

No code was written at this stage. The output is entirely documents: the event
list, the context map, the glossary.

### 2. OpenSpec and Spec-Driven Development

After the domain design was finished, the development method was researched.
Many Spec-Driven Development approaches were surveyed and OpenSpec was chosen.

OpenSpec provides the following: every feature we develop is treated as a
**change**. A change contains a proposal (what and why), a spec (what it should
do), a design (how to do it), and tasks (step-by-step tasks). This structure is
called a "feature" in other methods.

**The relationship between DDD and OpenSpec:**

DDD and Spec-Driven Development are different things:

- **DDD** designs the problem and solution space — it determines context
  boundaries, relationships, and terms. It is done once, then updated.
- **OpenSpec** ensures that each feature is planned, tracked, and verified while
  development proceeds according to that design. It is repeated for every change.

First the system design was done with DDD. Then each feature is treated as an
OpenSpec change.

### 3. Deriving the ADRs

Architectural decisions (ADRs) were derived by looking at the domain design
documents and through question-and-answer with the developer. The ADRs turn the
code-related decisions of the domain design into binding rules.

For example:
- The "each context owns its own data" rule from the context map → ADR-0016
  (a separate PostgreSQL schema per module)
- The ACL need from the context map → ADR-0006 (hexagonal architecture,
  port/adapter)
- 10 bounded contexts → ADR-0004 (module boundary, one folder per context)

The ADRs already contain the domain design's context names, boundaries, and
relationships. When writing code the ADRs are read; there is no need to also
consult the domain design documents separately.

### 4. Feature development flow

While developing with the Spec-Driven Development method via OpenSpec, instead of
carrying the DDD context boundaries directly into OpenSpec, we proceed according
to business needs. Each feature is treated as an OpenSpec change.

A feature can touch more than one context. For example, the order panel covers
the Order context, the Stock context, and the Sales Platform Accounts context.
This is where the collaboration between DDD and OpenSpec comes in: when OpenSpec
plans a feature, the DDD strategic design decides which context boundaries that
feature will cross and which contexts it will touch. The relationship types in
the context map (Customer–Supplier, Partnership, ACL) determine how the modules
will talk to each other; OpenSpec then turns these decisions into concrete design
and tasks.

```
  Domain Design (one-time)
       |
       v
  ADRs (binding rules)
       |
       v
  OpenSpec changes (for each feature)
       |
       +-- proposal  : what and why
       +-- spec      : what it should do
       +-- design    : how to do it
       +-- tasks     : step-by-step tasks
       |
       v
  Code (obeying ADRs, following OpenSpec tasks)
```

## Flow summary

| Order | What was done | Where |
|---|---|---|
| 1 | Event storming, subdomains, bounded contexts, context map, glossary | `docs/01-domain-design/` |
| 2 | OpenSpec setup, development-method decision | `openspec/config.yaml` |
| 3 | 37 architecture decision records (ADR) | `docs/02-architecture/adr/tr/` |
| 4 | Each feature developed as an OpenSpec change | `openspec/changes/` |

## What's next

Writing the foundational documents and decision records.
→ [01-foundational-documents.md](01-foundational-documents.md)
