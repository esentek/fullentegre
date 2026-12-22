# ADR-0024 — Error handling

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer and Claude
- **Related:** [ADR-0008](0008-invariant-korumasi.md), [ADR-0026](0026-gozlemlenebilirlik.md), [ADR-0036](0036-guvenlik-tabani.md)

## Context

An error has three separate consumers and the three want different things:

```
user            a clear message like "insufficient stock"
api/ layer      the correct HTTP status code (is it 400, 404 or 500)
developer       which call chain the error came from
```

In Go an error is a value; the `error` interface offers only `Error() string`.
To meet these three needs extra structure is required.

## Decision

**A single shared error type, `pkg/apperr`.**

```go
type Kind int

const (
    KindUnknown Kind = iota
    KindInvalid        // kullanıcı girdisi hatalı     -> 400
    KindNotFound       // kayıt yok                    -> 404
    KindUnauthorized   // kimlik doğrulanamadı         -> 401
    KindForbidden      // kimlik var, yetki yok        -> 403
    KindConflict       // aynı kayıt zaten var         -> 409
    KindExternal       // pazaryeri / tedarikçi hatası -> 502
)

type Error struct {
    Kind    Kind
    Code    string   // "order.no_lines" — makine okur
    Message string   // "sipariş en az bir kalem içermeli" — insan okur
    wrapped error
}
```

Two fields for two consumers: `Kind` determines the HTTP code, `Code` is a fixed
string the client can branch on.

**Wrapping with `%w`.** The chain is preserved:

```go
if err := repo.Save(ctx, o); err != nil {
    return fmt.Errorf("sipariş kaydı (id %s): %w", o.ID(), err)
}
```

With `errors.As` the innermost `apperr.Error` is found and `Kind` is read.

**Logging only in the `api/` layer, once.**

```go
// api/ katmanında, tek yerde
func writeError(c fiber.Ctx, err error) error {
    var ae *apperr.Error
    if errors.As(err, &ae) {
        if ae.Kind == apperr.KindInvalid || ae.Kind == apperr.KindNotFound {
            log.Warn("istek reddedildi", "code", ae.Code, "yol", c.Path())
        } else {
            log.Error("işlem başarısız", "code", ae.Code, "hata", err)
        }
        return c.Status(httpStatus(ae.Kind)).JSON(response{Code: ae.Code, Message: ae.Message})
    }
    log.Error("beklenmeyen hata", "hata", err, "yol", c.Path())
    return c.Status(500).JSON(response{Code: "internal_error", Message: "beklenmeyen bir hata oluştu"})
}
```

The `domain/` and `application/` layers **do not log**. They return errors, and
the log is written once in the upper layer. Rationale: if every layer logs, the
same error appears three times and in the log file it becomes unclear which is
the actual event.

Background jobs (the outbox worker, the scheduler) do not pass through the `api/`
layer, so they log at the end of their own rounds; that is their top layer.

**Internal detail does not go to the user.** SQL text, file paths, stack traces
are not put into the response ([ADR-0036](0036-guvenlik-tabani.md), rule 15).
Internal detail is written to the log; the user gets `Code` and `Message`.

## Why not the others

### Sentinel errors (`var ErrStokYetersiz = errors.New(...)`)

Go's standard way; checked with `errors.Is` and readable.

The reason for rejecting it: to determine the HTTP code, the `api/` layer has to
recognize every sentinel error one by one. Ten modules × ten sentinel errors per
module = a hundred-line mapping table, and when a new error is added, updating
that table can be forgotten — and when it is, the user sees a 500 instead of a
400.

The `Kind` field makes this mapping single-place and mandatory: when writing a
new error, choosing a `Kind` is required.

### A separate error type per module

In the form `OrderError`, `StockError`. Keeps the module boundary on the error
side too. The cost: the `api/` layer has to recognize ten separate error types
and the `errors.As` call is repeated for each type. A single shared type removes
this repetition.

### Only three coarse kinds (unknown / authorization / invalid input)

Fewer kinds, fewer decisions. This project needs seven kinds: `KindNotFound` and
`KindConflict` must be separate (404 and 409 carry different meaning), and
`KindExternal` must be separate too, because a marketplace error is not
something the user can fix and needs to be shown differently in the interface.

### Carrying errors with panic/recover

Panicking on a business-rule violation and `recover`-ing it in the upper layer.
Shorter code. Not idiomatic in Go, and using the exception mechanism for an
expected situation (invalid input) puts a real programming error and a user
error on the same path.

`recover` is used only to protect goroutines (the outbox worker, the scheduler)
— not to carry errors ([ADR-0027](0027-yasam-dongusu.md)).

### Logging in every layer

Repository, handler and route logging separately. It guarantees the error will
not be lost. The cost: an order error produces three lines in the log file and
which is the root cause becomes unclear.

## Consequences

**Upside**

- The HTTP code mapping is in one place; when a new error is added, choosing a
  `Kind` is required.
- Because `Code` is fixed, the client (React, Flutter) can branch on it; even if
  the message text changes, the client does not break.
- In the log, one event is one line.
- Because the wrapping chain is preserved, where the error came from is visible
  in the log.

**Cost**

- `pkg/apperr` is a shared package; all modules import it. An exception to module
  independence, but without an error contract there is no communication between
  layers.
- `Code` strings are written by hand; a typo is not caught at compile time. They
  are defined as constants per module.
- Adding context with `fmt.Errorf` on every error return requires discipline; if
  it is not added, the chain carries no information.
