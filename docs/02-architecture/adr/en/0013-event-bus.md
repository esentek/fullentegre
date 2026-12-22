# ADR-0013 — Event bus

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0010](0010-domain-olayi.md), [ADR-0014](0014-outbox.md), [ADR-0018](0018-outbox-iscisi.md)

## Context

A domain event was produced ([ADR-0010](0010-domain-olayi.md)) and written to
the outbox ([ADR-0014](0014-outbox.md)). The outbox worker will read it and
distribute it to the relevant modules. The mechanism that does the distribution
is the event bus.

What has to be decided: will the bus run synchronously or asynchronously, who
feeds it, how are errors handled.

## Decision

**The bus is always asynchronous.** The code that produces an event does not
wait for the result of the code that processes it. A synchronous need is solved
with the gateway ([ADR-0012](0012-gateway.md)) — the bus has no synchronous
mode.

**Only the outbox worker feeds the bus.** The `application/` layer does not
publish directly to the bus; it writes a row to the outbox, and the worker takes
it and hands it to the bus.

```mermaid
flowchart LR
    A[application] -->|same tx| B[(outbox table)]
    B --> C[outbox worker]
    C --> D[event bus]
    D --> E[Stock handler]
    D --> F[Business partners handler]
```

The rationale is this. The aggregate's save and the event's write to the outbox
happen **in the same transaction** ([ADR-0014](0014-outbox.md)); the two become
persistent together or are rolled back together.

If the `application/` layer publishes directly to the bus, this guarantee is
lost, because the bus runs in memory and is not part of the database
transaction:

```
  1  open tx
  2  save the order                   (inside tx, not yet persistent)
  3  bus.Publish(OrderPlaced) <- IN MEMORY, does not know the tx
                                        the Stock module REDUCED the stock
  4  tx could not be committed, rolled back
  ------------------------------------------------------------------
  result: the order DOES NOT EXIST, but the stock was REDUCED
```

Step 3 cannot be rolled back. The moment the event is published the other side
has done its job, and the rollback in step 4 does not affect it.

In the outbox, step 3 is an `INSERT`, that is, inside the transaction. If rolled
back, the event never existed. Having only the outbox worker feed the bus
guarantees that the bus engages only after the transaction is persistent.

**Its structure in its simplest form.**

```go
// ROL:   COMPOSITION
// KALIP: Observer (GoF, davranışsal) — abone listesini tutar ve olay
//        geldiğinde hepsine haber verir; olay üretenle tüketeni ayırır.

type Bus struct {
    handlers map[string][]Handler
}

func (b *Bus) Publish(ctx context.Context, eventName string, body []byte) error {
    for _, h := range b.handlers[eventName] {
        if err := h.Handle(ctx, body); err != nil {
            return err
        }
    }
    return nil
}
```

A plain loop. **No goroutine is opened** for the handlers; they are called in
sequence.

The Observer pattern is in this project only here: the subscriber list
(`handlers`) and the notification (`Publish`) are both on the bus. The outbox
worker ([ADR-0018](0018-outbox-iscisi.md)) is the side that feeds the bus, not
part of the pattern.

**`Publish` returns an error.** The returned error goes to the outbox worker;
the worker decides whether or not to mark that row "processed" based on it
([ADR-0018](0018-outbox-iscisi.md)). The error is not swallowed.

## Why not the alternatives

### Opening a goroutine per handler

Natural at first glance: events are independent, they can be processed in
parallel. Two problems arise.

The first is lost errors. An error inside a goroutine does not reach `Publish`'s
return value; the outbox worker thinks the row succeeded, marks it "processed",
and the event is silently lost.

The second is lost ordering. If two events belonging to the same aggregate
(`OrderPlaced`, `OrderPacked`) are processed in parallel, the second can finish
before the first.

### The `application/` layer publishing directly to the bus

The least code and the fastest: the event arrives immediately, no delay. When
the transaction is rolled back the event stays published; stock is reduced but
the order is not saved. The outbox exists precisely to solve this problem
([ADR-0014](0014-outbox.md)).

### A ready-made message queue (RabbitMQ, NATS, Kafka)

Putting an abstraction behind the bus to make switching to a broker possible
later. In an application running in a single process, on a single office
computer, setting up, operating, and backing up a broker brings nothing in
return. The abstraction itself is not free either: for a flexibility that goes
unused, an extra layer is read today.

If a module moves to a separate process this decision is reconsidered; at that
point that boundary will also need an inbox
([ADR-0019](0019-idempotency.md) trigger note).

### An interface by event type (type-safe subscription)

In the form `Subscribe[T Event](h func(T) error)`. Because methods in Go cannot
take type parameters ([ADR-0011](0011-mediator-yok.md)), a bus method cannot
offer this. Even if written as a function, because the handler list would sit in
a `map` as `any`, type safety is lost. Matching by name is the clear and honest
solution.

## Consequences

**The good**

- Errors are not lost; an unprocessed event waits in the outbox and is retried.
- The events of the same aggregate are processed in the order they were
  produced.
- No external dependency; the bus is about 40 lines.

**The cost**

- Because handlers run in sequence, a slow handler holds up the ones after it.
- If a handler keeps returning errors, that outbox row is retried over and over
  and the events behind it wait. The worker has to notice this
  ([ADR-0018](0018-outbox-iscisi.md)).
- Because the event name is a string, a typo is not caught at compile time;
  event names are defined as constants.
