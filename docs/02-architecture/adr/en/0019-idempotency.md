# ADR-0019 — Idempotency

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer and Claude
- **Related:** [ADR-0014](0014-outbox.md), [ADR-0018](0018-outbox-iscisi.md), [ADR-0023](0023-senkronizasyon.md)

## Context

An **idempotent** operation is one that makes no difference whether it is done
once or five times.

The outbox worker ([ADR-0018](0018-outbox-iscisi.md)) delivers the event **at
least once**. The same event can be processed twice: `Publish` succeeded but the
application shut down before the row could be marked "processed".

The same problem exists when pulling data from a marketplace
([ADR-0023](0023-senkronizasyon.md)): because of the overlap margin, the same
order arrives in two consecutive rounds.

There are two kinds of work:

```
RELATIVE   quantity = quantity - 10  if processed twice it drops 20     BREAKS
ABSOLUTE   quantity = 90             if processed twice it is still 90   SAFE
           status = 'approved'       if processed twice still approved   SAFE
```

## Decision

**Default: absolute write.** The handler writes the computed final state. It
does not add or subtract. When it runs again it produces the same result; no
extra mechanism is needed.

For records coming from a marketplace this is done with
`ON CONFLICT ... DO UPDATE`:

```sql
INSERT INTO orders.packages (order_id, package_id, marketplace_status, tracking_number)
VALUES ($1, $2, $3, $4)
ON CONFLICT (order_id, package_id) DO UPDATE SET
    marketplace_status = EXCLUDED.marketplace_status,
    tracking_number    = EXCLUDED.tracking_number;
```

**When the work is relative: a ledger of processed events.** Handlers that add
or subtract — stock reduction, adding stock back after a return, a customer's
spending total, consuming a production bill of materials — cannot be expressed
with an absolute write. For these a ledger is kept in the receiving module's
schema:

```sql
CREATE TABLE inventory.processed_events (
    event_id     UUID        PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

Handler flow:

```go
err := txm.Run(ctx, func(tx pgx.Tx) error {
    if err := ledger.Write(ctx, tx, event.ID); err != nil {
        if apperr.IsConflict(err) {
            return nil        // zaten işlenmiş, sessizce çık
        }
        return err
    }
    return stock.Reduce(ctx, tx, event.Barcode, event.Quantity)
})
```

Three rules:

1. **The ledger row and the work are in the SAME transaction.** If they are
   separate, one can happen and the other not.
2. **On conflict, silently `return nil`.** No error is raised; the event is
   already processed, this is not a fault.
3. **The key is `event_id` by default.** If there is a second entry path (a
   backfill job, a bulk import) a business key is used and its rationale is
   written into the code.

This is a **rule**, not a list. No fixed list of "these three handlers have a
ledger" is kept; when a new handler is written the question to ask is: is this
work relative?

## Why not the others

### Inbox pattern (as a staging queue)

Writing the incoming event with its full body to an `inbox` table, and a
separate scheduled job reading and processing it later. A common pattern in the
literature.

It does two jobs at once.

**Durability** — not losing the event before it can be processed. Not needed in
this project: the event already comes from an outbox row in our own database
([ADR-0014](0014-outbox.md)) and is not lost. Writing a second copy to the same
database adds no protection.

**Duplicate detection** — this is the same job as the ledger in the decision.

So what is rejected is the staging queue and the second worker; what is accepted
is the ledger itself. The difference: the staging queue stores the whole event
and processes it later, the ledger stores only the identity and does the work
immediately in the same transaction.

The staging queue has a hidden cost: the event becomes durable twice (outbox and
inbox), is read by two workers, and in both stages the "processed" mark has to
be in the same transaction as the work. If one of these three points is skipped,
duplicate detection silently stops working — even if the pattern itself is
correct, its implementation is fragile.

### Keeping a ledger everywhere

A `processed_events` record for every handler. Consistent and reduces thinking.
The cost: one more `INSERT` on every event processed, and no benefit at all for
handlers that do an absolute write — `ON CONFLICT DO UPDATE` is already
protected.

### Keeping no ledger at all, forcing everything to be an absolute write

Expressing a stock reduction as "let the final stock be this". When two
concurrent sales happen, the last writer wins and the effect of one sale is
lost. The domain vision states that concurrency protection is not required, but
that does not mean data loss.

### Keeping the ledger in a transaction separate from the work

Doing the "has this event been processed?" check before the work, with a
separate query; and after doing the work, writing the ledger row separately. An
easy flow to read.

The reason for rejecting it is the race condition. When two events arrive at the
same time, both pass the check (both see "not processed"), both do the work, and
the accumulated value is double-counted. The check itself provides no
protection; the protection comes from the primary-key conflict, and that
conflict has to be in the same transaction as the work. Rule 1 is a rule for
exactly this reason.

## Consequences

**Upside**

- An event arriving twice does not corrupt data.
- Most handlers need no extra table; the ledger is only where needed.
- Because the ledger row and the work are in the same transaction there is no
  race condition.

**Cost**

- Deciding which work is relative has to be done for every new handler; it is
  not a mechanical rule, it requires judgment.
- The `processed_events` tables grow; old rows have to be cleaned up.
- An absolute write requires pulling more data in some flows (reading the
  current state first in order to compute the final state).

**Trigger**

- If a module is moved to a separate process, the durability guarantee is lost
  at that boundary and a real inbox (staging queue) becomes necessary.
