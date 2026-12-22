# ADR-0006 — Port placement

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0005](0005-katmanlar.md), [ADR-0012](0012-gateway.md)

## Context

Hexagonal architecture defines two kinds of port.

```
INBOUND PORT    the entry interface into the application — the outside world calls it
OUTBOUND PORT   the interface the application needs from outside —
                the application calls it, infrastructure fulfills it
```

The question is which folder each sits in. The location of the repository
interface in particular is contested: classic DDD sources point to the domain
layer, layered-architecture sources to the application layer.

## Decision

**Outbound port → `application/`**, repository included.

```
application/order_repository.go      type Repository interface { ... }
application/stock_reducer.go         type StockReducer interface { ... }
```

The rationale is Go's idiom: an interface is defined on the side that **uses**
it. `application/` needs the repository, so it defines the interface.
`infrastructure/` fits by fulfilling the method signatures without importing the
interface — Go has no `implements` keyword, conformance is implicit.

**Inbound port → a single generic interface inside `pkg/httpserver/`.**

```go
type Handler[I any, O any] interface {
    Handle(ctx context.Context, in I) (O, error)
}
```

A separate inbound port interface per use case is **not defined**. The concrete
handler structs inside `application/` fulfill this generic interface.

**Gateway interface → in the calling module's `application/`.**

If the Order module wants the Stock module to reduce stock, the Order module
defines the interface:

```
modules/siparis/application/stock_reducer.go     ← interface here (outbound port)
modules/siparis/infrastructure/stokgw/            ← adapter here
modules/stok/module.go                            ← where Stock fulfills it (inbound port)
```

The same interface in two roles: an outbound port for the caller, an inbound
port for the callee.

**`domain/` stays interface-free.** It defines no interface and imports no
interface.

## Why not the alternatives

### The repository interface inside `domain/`

The classic DDD layout. In this layout `domain/` knows that persistence exists;
names like `Save` and `FindByID` carry a storage concept.

The practical rationale is more decisive: `domain/` imports nothing
([ADR-0005](0005-katmanlar.md)). If the interface sits there, a `context.Context`
parameter enters the domain; even though `context` is standard library,
cancellation and timeout are an infrastructure concern. Also, when pagination,
sorting, and filter parameters enter the repository signature, these too leak
into the domain.

### A separate `ports/` package

Collecting all interfaces in a single folder. Easy to find, but it sits apart
from the code that uses them; reading one use case requires going back and forth
between two folders. Also the folder name carries an architectural term, and
[ADR-0005](0005-katmanlar.md) is against this.

### Putting the inbound port interface inside `api/`

This was the first layout considered and it was reverted. It goes against the
direction of the call: the inbound port is fulfilled by the concrete handler,
the handler is inside `application/`, so having the interface sit inside `api/`
inverts the dependency — `application/` is forced to import `api/` to see the
interface that defines it, and the layer rule breaks.

### An inbound port interface per use case

Single-method interfaces like `FetchOrdersUseCase`. This means one interface,
one struct, and one wiring line per handler. In Go, an interface with a single
implementer is usually unnecessary; the generic `Handler[I,O]` does the same job
with a single definition, and the shared wrapper inside `pkg/httpserver/`
applies it to all endpoints.

## Consequences

**The good**

- The **outbound port** sits next to the file that uses it, inside
  `application/`; one folder is enough to read a use case. (The inbound port is
  outside this clause — it is inside `pkg/httpserver/`, because it is single and
  shared.)
- `infrastructure/` imports the interface **not at all**: in Go a type provides
  an interface as long as it fulfills the interface's method signatures (implicit
  conformance — duck typing checked at compile time). The result: `application/`
  compiles and can be tested on its own; if the adapter changes or is deleted,
  `application/` files are not touched.
- Thanks to the generic `Handler[I,O]`, no interface is written for each new
  endpoint.

**The cost**

- The same repository interface may be defined similarly in two modules; no
  sharing, duplication instead. This is the cost of the module boundary.
- The generic `Handler[I,O]` fits only request/response-shaped endpoints;
  endpoints like streaming or file download do not fit this pattern and are
  written separately.

**Left to the code**

- The `pkg/transaction` manager is currently injected as a concrete type, with
  no port behind it. In Go both are common; it will be decided while the code is
  written.
