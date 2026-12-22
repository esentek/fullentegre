# ADR-0018 — Outbox worker

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0013](0013-event-bus.md), [ADR-0014](0014-outbox.md), [ADR-0019](0019-idempotency.md)

## Context

There are rows in the outbox table waiting to be processed
([ADR-0014](0014-outbox.md)). A mechanism is needed that reads them and hands
them to the event bus ([ADR-0013](0013-event-bus.md)).

## Decision

**A goroutine and a `time.Ticker`.**

```go
func (w *Worker) Start(ctx context.Context) {
    go func() {
        ticker := time.NewTicker(w.interval)
        defer ticker.Stop()
        for {
            select {
            case <-ctx.Done():
                return
            case <-ticker.C:
                w.runOnce(ctx)
            }
        }
    }()
}
```

When `ctx` is cancelled the loop stops cleanly
([ADR-0027](0027-yasam-dongusu.md)). Each round is wrapped with `recover`; a
panic on one row does not bring the process down.

**What one round does:**

```
1  read the rows where processed_at IS NULL, in order
2  for each row, bus.Publish(event_name, body)
3  if Publish returned nil  ->  UPDATE ... SET processed_at = NOW()
   if it returned an error  ->  the row is not marked, it is retried next round
```

This structure guarantees that the event arrives **at least once**, not exactly
once. Therefore handlers must be idempotent
([ADR-0019](0019-idempotency.md)).

**ROL and KALIP:**

```go
// ROL:   DRIVING ADAPTER — uygulamayı kendi başına harekete geçirir,
//        dışarıdan bir istek beklemez.
// KALIP: -
```

The worker has no GoF pattern. What it does is poll the table and hand the row
it finds to the bus; it subscribes to nothing, nobody notifies it. The Observer
pattern belongs to the side that keeps the subscriber list and notifies, that
is, to the event bus ([ADR-0013](0013-event-bus.md)).

**A single transformation.** A domain event
([ADR-0010](0010-domain-olayi.md)) is a type that lives inside the module; when
it is written to the outbox it is transformed into an integration event. This
transformation is done **once**, at the outbox write. The worker does not do
this transformation again; it hands the row to the bus as it is.

Rationale: the domain event is the module's internal concept, the integration
event is the contract between modules. If the two are the same type, changing a
module's internal event structure breaks the other modules.

## Why not the others

### A goroutine per row

Parallel processing. Rejected for the same reasons as
[ADR-0013](0013-event-bus.md): loss of errors and loss of order.

### PostgreSQL `LISTEN` / `NOTIFY`

Waking the worker the moment a row is written to the outbox. The ticker's delay
disappears. The cost: `NOTIFY` is sent when the transaction commits but gives no
delivery guarantee — if the listener is not connected at that moment the
notification is lost. So the ticker is still needed; `NOTIFY` only shortens the
delay.

Since the delay is not a problem it was not added. It can be added later if
needed; the ticker stays as a fallback.

### A separate scheduler process (cron)

An external cron job poking the application over HTTP. Since the application is
a single process ([ADR-0002](0002-moduler-monolit.md)) this is pointless; it
also introduces a dependency on the operating system scheduler.

### A cron library (such as `robfig/cron`)

Lets you write minute/hour expressions. The outbox worker needs a fixed
interval; `time.Ticker` covers this with the standard library.

### `SELECT ... FOR UPDATE SKIP LOCKED`

For multiple workers sharing the same table. Since there is a single worker in a
single process, it is not needed. If a module is moved to a separate process it
becomes necessary.

## Consequences

**Upside**

- Standard library, no external dependency.
- Even if the application shuts down and starts again, an unprocessed row is not
  lost.
- An unprocessed row stays visible in the table; diagnosing a problem is easy.

**Cost**

- The event is delayed by as much as the ticker interval.
- A handler that keeps failing jams that row, and the events behind it wait. The
  worker must count the attempts and, after a certain threshold, mark the row as
  "failed" and log it; otherwise the queue stalls.
- Since an event arrives at least once, idempotency is mandatory
  ([ADR-0019](0019-idempotency.md)).

**Left to the code**

- The attempt-count threshold and how failed rows are made visible (log, a
  warning in the panel, or both). To be decided when the code is written.
