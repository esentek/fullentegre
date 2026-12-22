# ADR-0011 — No mediator or command bus

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Changed clause:** The shape and package of the handler bundle →
  [ADR-0040](0040-use-case-yerlesimi.md). The `Application` struct below now
  sits inside `api/server.go` as `Handlers{Commands, Queries}`, and the handlers
  are split into the `application/command/` and `application/query/` packages.
  **This ADR's decision — no mediator or command bus is used, the handler is
  called directly — remains in force.**
- **Related:** [ADR-0003](0003-go-ve-fiber.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0015](0015-manuel-dependency-injection.md), [ADR-0040](0040-use-case-yerlesimi.md)

## Context

There is a common pattern in modular monolith architecture: each module has a
single entry point, the calling side knows no handler, it hands over a command
object, and a mediator finds the right handler.

```
ExecuteCommand<TResult>(ICommand<TResult> command)
```

This pattern is supported by mature libraries in the C# and Java worlds, and on
top of it common behaviors such as logging, validation, and transaction
management are added as a decorator pipeline.

The question: can the same structure be built in Go, and should it be.

## Decision

No mediator or command bus is used. The handlers are collected in an
`Application` struct and called directly.

```go
type Application struct {
    FetchOrders *FetchOrdersHandler
    PackOrder   *PackOrderHandler
    CancelOrder *CancelOrderHandler
}
```

The `api/` layer reads the handler it needs from a field:

```go
h.app.PackOrder.Handle(ctx, cmd)
```

Route registration is the module's own job; `RegisterRoutes` in `module.go` does
it ([ADR-0015](0015-manuel-dependency-injection.md)).

## Why not the alternatives

### A type-safe mediator — cannot be written in Go

In Go, **methods cannot take type parameters.** The following code does not
compile:

```go
func (m *Mediator) Send[T any](ctx context.Context, cmd Command[T]) (T, error)
//                      ^^^^^^ method must have no type parameters
```

Functions can take type parameters, methods cannot. Because a mediator is an
object, `Send` has to be a method; so there is no Go equivalent of C#'s
`ExecuteCommand<TResult>` signature.

Writing the mediator as a function is technically possible but brings no gain:
the function still has to use a type switch over `any` or reflection to find the
right handler, and compile-time safety is lost there. The only benefit left is
"a single entry point", which the `Application` struct already provides.

### The problem the mediator solves does not exist in Go

In C# and Java the unit of import is the **class**. If a controller uses fifty
handlers it writes fifty `using` lines and binds to those fifty classes at
compile time. The mediator reduces this dependency to a single interface; the
real value of the pattern is here.

In Go the unit of import is the **package**. If fifty handlers are in the same
`application` package they see each other without importing each other; the
`api/` layer reaches all of them with a single `application` import line. There
is no problem to solve.

### The decorator pipeline (logging, validation, transaction)

This is the most valuable part of the pattern. In Go a decorator can be built
with a function — because a **function** can take a type parameter:

```go
func WithLogging[I, O any](h Handler[I, O], log *slog.Logger) Handler[I, O]
```

So it is technically possible. The reason it is not built: none of the three
common behaviors needed in this project needs this pipeline.

```
logging       in one place in the api/ layer ([ADR-0024](0024-hata-yonetimi.md))
validation    in the api/ DTO, a single call in pkg/httpserver ([ADR-0025](0025-dogrulama.md))
transaction   explicitly inside application/: txm.Run(...) ([ADR-0014](0014-outbox.md))
```

The third is a deliberate choice: a visible `txm.Run` call instead of a hidden
wrapper shows the reader directly where the transaction boundary begins and
ends.

### A bus for event publishing — this is a separate matter

There is no bus for commands but there is one for **events**
([ADR-0013](0013-event-bus.md)). The difference: a command has a single
receiver and one return value, so a direct call is simpler and type-safe. An
event has more than one receiver and no return value, so matching by name
(`map[string][]Handler`) is appropriate.

## Consequences

**The good**

- The call chain is readable; the question "which code does this request go to"
  is answered by jumping to the definition.
- Type safety is complete. A wrong command type is a compile error.
- No reflection, no performance cost.

**The cost**

- The `Application` struct takes one more field with every new use case; the
  file lengthens.
- Each handler is wired by hand in `main.go`
  ([ADR-0015](0015-manuel-dependency-injection.md)). There is no automatic
  registration; a forgotten handler does not produce a compile error, only the
  route does not work.
- If a common behavior across all commands is wanted (for example, logging every
  command) there is no single place; you have to touch all fifty handlers one by
  one.
