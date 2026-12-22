# ADR-0010 — Domain event

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0013](0013-event-bus.md), [ADR-0014](0014-outbox.md), [ADR-0018](0018-outbox-iscisi.md)

## Context

When an aggregate does something ("the order was packed"), other modules need to
be aware of it. The aggregate cannot call them directly — if it does, the module
boundary ([ADR-0004](0004-modul-siniri.md)) and the direction of dependency
([ADR-0005](0005-katmanlar.md)) break.

The solution is the domain event: the aggregate produces a record saying "this
happened" without knowing who reacts to it.

## Decision

The aggregate accumulates events inside itself, in a list closed to the outside:

```go
type Order struct {
    ...
    events []DomainEvent
}

func (o *Order) addEvent(e DomainEvent) {
    o.events = append(o.events, e)
}
```

`addEvent` starts with a lowercase letter; it cannot be called from outside the
package. An event is produced only inside the aggregate's own methods:

```go
func (o *Order) Pack() error {
    if o.status != StatusNew {
        return apperr.Invalid("order.invalid_transition", "...")
    }
    o.status = StatusPacked
    o.addEvent(OrderPacked{OrderID: o.id, OccurredAt: time.Now()})
    return nil
}
```

The only way to get the events is `PopEvents`:

```go
func (o *Order) PopEvents() []DomainEvent {
    e := o.events
    o.events = nil
    return e
}
```

**It takes and empties.** If called twice, the second call returns empty. The
rationale: the structure itself removes the risk of publishing the same event
twice.

**No interface is defined for the event.** `DomainEvent` is a single marker
interface (like `EventName() string`); no separate interface is written for each
event type. Events are plain structs.

Events are taken in the `application/` layer right after the repository save and
written to the outbox ([ADR-0014](0014-outbox.md)).

## Why not the alternatives

### Publishing the event directly to the event bus (from inside the aggregate)

The aggregate is forced to hold the bus; `domain/` sees an infrastructure object
and [ADR-0005](0005-katmanlar.md) breaks. Also a mock bus is needed for testing
the aggregate — which is not needed at all right now.

### Keeping the event list exposed (`Olaylar []DomainEvent`)

Less code. The cost: events can be added from outside and the list can be read
twice. The emptying behavior of `PopEvents` closes these two risks.

### An interface per event (an `OrderPackedEvent` interface)

That means an interface, an implementer, and a type check for each event. In Go,
an interface with a single implementer is usually unnecessary. Events carry data,
not behavior; so a struct is enough.

### Event sourcing

Building aggregate state from an event history. Here events are only a means of
communication; the source of state is the tables. The rationale is in
[ADR-0007](0007-zengin-domain.md).

## Consequences

**The good**

- `domain/` sees no infrastructure object.
- Publishing the same event twice is impossible by the structure.
- The aggregate test can check events directly: call the method, verify with
  `PopEvents()` that the right event was produced.

**The cost**

- If `PopEvents` is not called the event is silently lost. The `application/`
  layer has to make the call and there is no mechanism enforcing it; it is left
  to code review.
- Because the event types sit inside `domain/`, a separate conversion is needed
  when writing to the outbox ([ADR-0018](0018-outbox-iscisi.md)).
