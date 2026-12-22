# ADR-0007 — Rich domain model

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0008](0008-invariant-korumasi.md), [ADR-0009](0009-aggregate.md), [ADR-0025](0025-dogrulama.md)

## Context

One of two ends must be chosen.

```
ANEMIC MODEL    domain types only carry data
                all rules sit in the service layer

RICH MODEL      the rule sits next to the data, as behavior
```

This application's domain is rule-heavy: stock does not go negative, a delivered
order is not cancelled, a subcontracted item consumes its own bill of materials,
a return adds stock back. Where these rules will live determines the rest of the
architecture.

## Decision

Rich domain model. The business rule lives inside `domain/`, in aggregate and
value object methods.

Three concrete consequences:

1. **Fields are closed to the outside.** No field can be assigned from outside
   the struct.
2. **The constructor validates.** `New...()` returns an `error` in an invalid
   state ([ADR-0008](0008-invariant-korumasi.md)).
3. **State change happens through a method.** Like `o.Paketlendi()`; you cannot
   write `o.Durum = "paketlendi"` from outside.

Concepts like money, barcode, and order identifier are not `string` or
`float64` but their own value object types: `Para`, `Barkod`, `OrderID`. These
types are also used in `application/` commands ([ADR-0025](0025-dogrulama.md)).

The application layer does not write rules, it **calls** them. Orchestration
belongs to it: load from the repository, call the domain method, save, publish
the event.

## Why not the alternatives

### Anemic model, rules in the service layer

The most common approach and fast in the short term. It has two problems.

**The rule gets copied.** The same computation is written in more than one
service; when one is fixed the other falls behind. Price calculation is a clear
example: the bulk-upload path and the single-product update path have to apply
the same rule twice.

**An invalid object can be created.** A record with negative stock can sit in
memory; the rule is applied only "if it passes through that service". When a new
call path is opened (bulk import, a backfill job), the rule is skipped.

### Using domain types directly as HTTP and database types

A single type, less code: adding `json` and database tags to the domain struct
and using the same type everywhere.

A value object like `Para` cannot be written directly to JSON; also, when an API
field name changes, the domain is forced to change. This is why a separate DTO
is kept ([ADR-0025](0025-dogrulama.md)).

### Event sourcing

Building aggregate state from an event history; the most extreme form of the
rich model.

Unnecessary for this project. The history shown to the user is already kept as
business data ([ADR-0020](0020-urun-ve-ilan-gecmisi.md)), but the application's
state is not rebuilt from events. A large complexity with no return: a
projection for every query, event versioning, snapshot management.

## Consequences

**The good**

- An invalid object cannot be created; the rule is in one place.
- Testing the business rule requires no database; thousands of them run within
  seconds ([ADR-0029](0029-test-stratejisi.md)).
- One file is enough to read a rule; there is no need to scan through services.

**The cost**

- Constructor, validation, and conversion code is written for every value
  object.
- A separate path is needed to build an object from the database; because the
  constructor validates, it cannot take persisted data directly
  ([ADR-0008](0008-invariant-korumasi.md)).
- Between `domain/` and `application/` the question "which one does this rule
  belong to" keeps coming up and requires reasoning each time.
