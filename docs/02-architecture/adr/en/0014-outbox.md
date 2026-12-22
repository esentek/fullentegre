# ADR-0014 — Outbox and the transaction boundary

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0010](0010-domain-olayi.md), [ADR-0013](0013-event-bus.md), [ADR-0018](0018-outbox-iscisi.md), [ADR-0019](0019-idempotency.md)

## Context

An order was saved and the `OrderPlaced` event was produced. There are two jobs:
the aggregate will be written to the table, the event will be delivered to the
other modules.

If these are done separately, two failure scenarios arise:

```
save    ->  OK      publish ->  BLEW UP    the event was lost, stock not reduced
publish ->  OK      save    ->  BLEW UP    stock reduced, no order
```

No matter how carefully it is written, atomic writes across two separate systems
(the database and the in-memory bus) are not possible.

## Decision

**Outbox pattern.** Instead of being sent to a message system, the event is
written as a row **to the same database, in the same transaction**.

```go
err := txm.Run(ctx, func(tx pgx.Tx) error {
    if err := repo.Save(ctx, tx, order); err != nil {
        return err
    }
    for _, event := range order.PopEvents() {
        if err := outbox.Write(ctx, tx, event); err != nil {
            return err
        }
    }
    return nil
})
```

If the transaction is rolled back, both are rolled back. An order with no event,
or an event with no order — these situations become impossible.

**Transaction management is in the `application/` layer, explicitly.**

```go
txm.Run(ctx, func(tx pgx.Tx) error { ... })
```

In closure form. Inside `txm.Run` there is a `defer tx.Rollback(ctx)`; if the
function returns an error the rollback is automatic.

**The transaction does not cross the module boundary**
([ADR-0012](0012-gateway.md)).

**The repository does not know the outbox.** `repo.Kaydet` only writes the
aggregate. The outbox write is a separate call, in the `application/` layer. The
rationale: the repository's responsibility is one — aggregate persistence.

The outbox table is in each module's own schema
([ADR-0016](0016-veritabani.md)):

```sql
CREATE TABLE orders.outbox (
    id           UUID        PRIMARY KEY,
    event_name   TEXT        NOT NULL,
    body         JSONB       NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);
```

## Why not the alternatives

### Save, then publish (no outbox)

The least code, the least structure. The two failure scenarios are above and
both are seen in practice — especially with accumulating values (customer spend
total, stock counter) a flow that stops halfway silently corrupts the data.

### Change data capture

Reading PostgreSQL's logical replication stream and deriving events from the
tables. It is done with ready-made tools and no outbox table is needed.

The rationale for rejection: a separate process, separate configuration, and
because the events are derived from table changes they carry no business
meaning. To extract the `OrderPacked` event from the row `UPDATE siparisler SET
status='packed'` requires writing interpretation code.

### Two-phase commit (2PC)

A distributed transaction between the database and the message system. In a
single process, with an in-memory bus, it is meaningless; also, managing a
prepared transaction on the PostgreSQL side brings operational overhead.

### Wrapping the transaction in a hidden decorator

The handler does not see the transaction at all; a decorator layer opens and
closes it. It looks clean and forgetting it becomes impossible.

The rationale for rejection is the same as [ADR-0011](0011-mediator-yok.md):
because there is no decorator pipeline, there is no place to wrap. Also, a
visible `txm.Run` call shows the reader directly where the transaction boundary
begins and ends.

## Consequences

**The good**

- Inconsistency between the aggregate and the event is impossible.
- If the application closes before the event is published, the row stays in the
  outbox; it is processed at startup.
- No external infrastructure; a single database is enough.

**The cost**

- The event does not arrive immediately; it is delayed by the worker's cycle
  time ([ADR-0018](0018-outbox-iscisi.md)).
- The outbox table grows; processed rows need to be cleaned up.
- The event arrives **at least once**, not exactly once. Handlers must be
  idempotent ([ADR-0019](0019-idempotency.md)).
