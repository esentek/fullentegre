# ADR-0009 — Aggregate rules

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0008](0008-invariant-korumasi.md), [ADR-0014](0014-outbox.md), [ADR-0016](0016-veritabani.md)

## Context

An **aggregate** is a set of objects that must be consistent together. The
**aggregate root** is the only entry into that set from outside. An order and
its lines are one aggregate: a line does not live independently of the order,
and the order is responsible for the validity of its lines.

Three questions must be answered: where does the identity come from, how many
aggregates change in a transaction, what does the repository load.

## Decision

**1. The code produces the identity, not the database.**

```go
id := OrderID(uuid.NewString())
order, err := NewOrder(id, satici, kalemler)
```

`SERIAL` or `IDENTITY` is not used. The rationale: the object must have an
identity before it is written to the database. A domain event
([ADR-0010](0010-domain-olayi.md)) carries an identity, and the event is
produced before the save operation. If the identity came from the database,
writing the aggregate and the outbox row in the same transaction
([ADR-0014](0014-outbox.md)) would be split into two steps.

The second rationale: for records coming from the marketplace, idempotency
([ADR-0019](0019-idempotency.md)) works with a business key; the identity not
being a sequence number prevents collision with this key.

**2. One aggregate changes per transaction.**

Two aggregates are not updated in the same transaction. The first aggregate is
saved, the domain event is published, and the second aggregate processes that
event in its own transaction ([ADR-0013](0013-event-bus.md)).

The result: consistency between two aggregates is achieved **eventually**, not
immediately. That this is acceptable is written in the domain vision.

**3. The repository loads and saves only the root.**

```go
type Repository interface {
    Bul(ctx context.Context, satici SellerID, id OrderID) (*Order, error)
    Save(ctx context.Context, o *Order) error
}
```

There is no separate repository for `OrderLine`. Lines are loaded with the
order, saved with the order. A line is not queried on its own.

Every query takes a seller identity — no query is written that works with `id`
alone ([ADR-0036](0036-guvenlik-tabani.md), the record ownership rule).

## Why not the alternatives

### The database producing the identity (`SERIAL`)

The most common approach, the least code. The cost is above: the object stays
without an identity until it is saved, the outbox row drops to a second step,
and the identity becomes predictable (if `/siparis/41` exists, `/siparis/42`
does too — a serious hole without the record ownership rule).

### Updating more than one aggregate in a transaction

Provides immediate consistency and makes reasoning easier in some flows. But as
the transaction grows the lock duration lengthens and the two aggregates get
coupled; when the module boundary is crossed ([ADR-0012](0012-gateway.md)) this
is impossible anyway.

Fixing the rule as one aggregate makes the intra-module and inter-module flows
work the same way.

### A separate repository for the line

In the form `OrderLineRepository.FindByOrderID(...)`. It makes it possible to
query the line list independently of the order. The cost: because the line can
be loaded without the order, the order's invariant (at least one line) can be
bypassed.

For reporting needs, separate read queries are written; these do not load an
aggregate, they return a projection directly.

## Consequences

**The good**

- The object has an identity the moment it is born; the event and the outbox fit
  into a single transaction.
- The transaction is small; the lock duration is short.
- A line cannot be changed from outside the aggregate.

**The cost**

- A UUID is larger than a `SERIAL`; more expensive in terms of index size and
  readability.
- Eventual consistency makes the "I saved it but it's not on the other side yet"
  situation possible. The interface has to account for this.
- For reporting, separate read queries are written outside the aggregate.
