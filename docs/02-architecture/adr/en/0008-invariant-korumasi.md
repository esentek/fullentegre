# ADR-0008 — Invariant protection

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0007](0007-zengin-domain.md), [ADR-0009](0009-aggregate.md), [ADR-0024](0024-hata-yonetimi.md)

## Context

An **invariant** is something an object must always be true about. Examples: an
order has at least one line, stock does not go negative, money's currency is not
empty.

If the rich domain model ([ADR-0007](0007-zengin-domain.md)) is chosen, where
and how these rules are protected must be settled.

## Decision

Three mechanisms work together.

**1. Fields are closed to the outside.**

```go
type Order struct {
    id       OrderID
    sellerID SellerID
    lines    []OrderLine
    status   OrderStatus
}
```

A field starting with a lowercase letter is not visible outside the package.
Assignment from outside is impossible.

**2. The constructor validates and returns an error.**

```go
func NewOrder(id OrderID, sellerID SellerID, lines []OrderLine) (*Order, error) {
    if len(lines) == 0 {
        return nil, apperr.Invalid("order.no_lines", "sipariş en az bir kalem içermeli")
    }
    ...
}
```

No constructor silently produces an invalid object. The return type is always
`(T, error)`.

**3. State-changing methods return an error.**

```go
func (o *Order) Pack() error {
    if o.status != StatusNew {
        return apperr.Invalid("order.invalid_transition", "yalnız yeni sipariş paketlenebilir")
    }
    o.status = StatusPacked
    return nil
}
```

**There is a separate function for building from the database.**

```go
func RehydrateOrder(id OrderID, sellerID SellerID, lines []OrderLine,
                    status OrderStatus) *Order
```

This function does not validate and does not return an error. Its rationale:
persisted data was already written in a once-validated state. Trying to load it
through the constructor leads to two problems — old records become unloadable
because of a new rule, and because a state transition has to be done through a
method, loading a record in the `Paketlendi` state becomes impossible.

This function is called only from inside `infrastructure/`; its name states this
clearly so that it is not used by mistake in the `application/` layer.

## Why not the alternatives

### Taking validation out of the constructor into a separate `Validate()` method

Calling `o.Validate()` after the object is created. The constructor stays plain
and validation is done where wanted. The cost: a code path that forgets to call
it produces an invalid object and the compiler does not say so. Validation in
the constructor removes this risk: an invalid object never exists at all.

### Validating everything in the `application/` layer

Doing validation only with tags placed on command structs. The problem:
`domain/` types stay unprotected. By another path (a backfill job, bulk import,
swallowing from the marketplace) the same object can be created without
validation, because those paths do not go through the command struct.

Layer-based validation stands as a separate matter
([ADR-0025](0025-dogrulama.md)); that validation checks the shape of the HTTP
input, not the domain invariant. The two are not the same thing.

### Using panic

Constructors that panic instead of returning an error, in the form
`MustNewBarkod(...)`. Useful in test code and with constant values: it saves
writing the `if err != nil` line. It is not used in production code, because the
process must not go down over user input.

Constructors in the `Must...` form may be used only in test files.

## Consequences

**The good**

- An invalid domain object cannot be found in memory.
- The rule is in one place; when a new call path is opened it is applied
  automatically.
- Because the error is typed, the `api/` layer can produce the right HTTP code
  ([ADR-0024](0024-hata-yonetimi.md)).

**The cost**

- An `error` check is written at every constructor call; the code lengthens.
- Because the `Rehydrate...` function skips validation it creates an escape
  hatch. This function is called only from inside `infrastructure/`; the import
  test cannot enforce this directly, so it is left to code review.
