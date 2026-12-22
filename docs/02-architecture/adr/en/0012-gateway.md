# ADR-0012 — Synchronous call between modules (gateway)

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0006](0006-port-yerlesimi.md), [ADR-0013](0013-event-bus.md), [ADR-0014](0014-outbox.md)

## Context

In some flows a module **has to wait** for another's response. In a retail sale,
if stock is not reduced the sale cannot be completed; the user wants to see the
result on the screen. This flow cannot be solved with an event, because an event
is asynchronous ([ADR-0013](0013-event-bus.md)) and returns no response.

The question: how will the synchronous call be made, where will the transaction
boundary be.

## Decision

A synchronous inter-module call is made through the gateway. Three rules:

**1. The calling module defines the interface.**

```
modules/siparis/internal/application/stock_reducer.go
    type StockReducer interface {
        Reduce(ctx context.Context, sellerID SellerID, barcode Barcode, quantity int) error
    }

modules/siparis/internal/infrastructure/stokgw/reducer.go
    // ROL: DRIVEN ADAPTER — application/stock_reducer.go'daki
    //      StockReducer outbound port'unu karşılar.
    // KALIP: Adapter (GoF, yapısal)

modules/stok/module.go
    // ROL: INBOUND PORT — Sipariş modülünün StockReducer arayüzünü karşılar.
    // KALIP: Facade (GoF, yapısal)
```

The Stock module does not import Order's interface; because it fulfills the
method signatures it conforms implicitly.

**2. The call is one-to-one.** The gateway makes a one-to-one call, it does not
broadcast. A call has a single receiver.

**3. Each module opens its own transaction.**

The transaction does **not cross** the module boundary. Order saves in its own
transaction, closes it, then calls Stock. Stock opens its own transaction.

```mermaid
sequenceDiagram
    participant S as Order
    participant K as Stock
    S->>S: open tx1 · save · close tx1
    S->>K: Reduce(sellerID, barcode, quantity)
    K->>K: open tx2 · reduce · close tx2
    K-->>S: error / nil
```

The result: if Stock fails, Order's record is not rolled back. This situation is
resolved by compensation — the Order record is marked "stock could not be
reduced" and shown to the user.

## Why not the alternatives

### Passing the transaction across the module boundary

Both modules' writes would be in a single transaction, either both happen or
neither. Technically possible — single database, single process.

The rationale for rejection: whoever opens that transaction is forced to know
the internal workings of both modules. An aggregate rule
([ADR-0009](0009-aggregate.md)) also breaks in this case. Also, if a module
later moves to a separate process, all these flows have to be rewritten; keeping
the boundary transaction-free from the start means not paying that cost.

### Solving everything with events

An event is asynchronous and returns no response
([ADR-0013](0013-event-bus.md)). In a retail sale the user has to see the "stock
insufficient" response immediately. This flow cannot be built with an event.

### Calling the module's repository directly

The least code. It eliminates the module boundary
([ADR-0004](0004-modul-siniri.md)) entirely; the `internal/` rule does not allow
it at the compiler level.

### A service locator or DI container

Resolving the gateways at runtime. Rejected for the reason in
[ADR-0015](0015-manuel-dependency-injection.md): wiring must be visible.

## Consequences

**The good**

- The module boundary is protected at both the compiler and transaction levels.
- The Order module does not import the Stock module; the dependency is visible
  only in `main.go`.
- If a module moves to a separate process, only the adapter changes.

**The cost**

- Partial failure is possible: Order was saved, stock could not be reduced. The
  compensation logic is written by hand.
- One interface, one adapter, and one wiring line are written per gateway.
- When the call chain lengthens (A → B → C), tracking the error trail becomes
  harder; the `apperr` wrapping ([ADR-0024](0024-hata-yonetimi.md)) is important
  for this reason.
