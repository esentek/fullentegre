# ADR-0015 — Manual dependency injection

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0006](0006-port-yerlesimi.md), [ADR-0011](0011-mediator-yok.md), [ADR-0012](0012-gateway.md)

## Context

Handlers need the repository, the repository needs the database pool, the
marketplace client needs the identity resolver. This chain has to be built
somewhere.

There are two approaches: a container resolving it at runtime, or the wiring
written by hand.

## Decision

Dependencies are wired by hand. No container is used.

**One factory function per module.**

```go
// modules/order/module.go
//
// ROL:   COMPOSITION
// KALIP: Facade (GoF, yapısal) — modülün dışa açık tek yüzü

func NewModule(
    pool *pgxpool.Pool,
    bus eventbus.Bus,
    ob outbox.Repository,
    stock app.StockReducer,
    shipping app.ShipmentCreator,
    log *slog.Logger,
) *Module
```

Each module builds its own internal objects in this function. It exposes only
the `Module` type and its methods to the outside.

**`main.go` is the composition root.**

```go
pool := ...
bus := eventbus.New()

stockModule := stock.NewModule(pool, bus, ..., log)
orderModule := order.NewModule(pool, bus, ...,
    stockgw.New(stockModule),       // gateway adapter
    shippinggw.New(shippingModule),
    log)
```

The wiring order is visible in the file; which module is bound to which is read
from one place.

**The module registers its own routes.**

```go
func (m *Module) RegisterRoutes(r fiber.Router) {
    api.Register(r, m.orders)
    api.RegisterPacking(r, m.packing)
}
```

`main.go` does not know which routes are registered; it only calls
`RegisterRoutes`.

## Why not the alternatives

### DI container (uber/dig, google/wire)

`dig` resolves at runtime with reflection. The cost: a missing dependency gives
an error at application startup, not at compile time. The wiring chain is not
visible in the code; to answer "where does this repository come from" you have
to read the container configuration.

`wire` generates code, that is, it resolves at compile time — this is better.
But the generated file is hard to read, and it requires setting up one more
tool. In a ten-module project, wiring by hand lengthens `main.go` by about 80
lines; those 80 lines are what `wire` saves.

### Service locator

In the form `container.Get[Repository]()`. The dependency is not visible in the
signature; to understand what a handler needs you have to read its body.
Contrary to the dependency inversion principle ([ADR-0005](0005-katmanlar.md)).

### Global variables

At the package level in the form `var DB *pgxpool.Pool`. Not testable: to put a
fake pool in a test you have to change the global variable, which makes running
tests in parallel impossible.

### Each module registering itself instead of `main.go` (`init()`)

Automatic registration with Go's `init()` function. There is no order guarantee
and the direction of dependency is not visible; also, because it works through
an import side effect (`_ "modules/stok"`), disabling a module turns into
deleting an import line.

## Consequences

**The good**

- A missing dependency is a compile error, not a runtime error.
- The wiring chain is read in one place, in `main.go`.
- Building a module inside a test is easy: fake objects are passed to the
  factory.

**The cost**

- `main.go` is long. With ten modules, the gateway adapters, and the pollers,
  about 150 lines.
- When a new dependency is added, the factory signature changes and the calling
  sites have to be updated. The compiler says so, but it is work.
- Factory signatures lengthen over time. The rule: if the parameter count
  exceeds six, that module's responsibility is reviewed — a long signature is
  usually a sign that the module is doing too much.
