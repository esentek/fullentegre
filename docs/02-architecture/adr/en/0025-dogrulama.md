# ADR-0025 — Input validation

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision owner:** Software developer
- **Related:** [ADR-0007](0007-zengin-domain.md), [ADR-0008](0008-invariant-korumasi.md), [ADR-0024](0024-hata-yonetimi.md)

## Context

There are two separate validations and confusing them is a common mistake.

```
SHAPE VALIDATION     "the seller_id field came in empty"
                     "quantity is not a number, text came in"
                     about the form of the HTTP input

BUSINESS RULE        "cannot reduce 10 when stock is 5"
                     "a delivered order cannot be cancelled"
                     about the domain itself
```

The second is inside `domain/`, in the aggregate methods
([ADR-0008](0008-invariant-korumasi.md)). This ADR decides where the first is
done.

The constraint: the `application/` layer is inside the hexagonal boundary and
must not see an infrastructure library ([ADR-0005](0005-katmanlar.md)). If the
validation library enters there, the rule is broken.

## Decision

**Shape validation in the DTO in the `api/` layer.**

```go
// api/ katmanı
type FetchOrdersRequest struct {
    SellerID      string `query:"seller_id"      validate:"required,uuid"`
    MarketplaceID string `query:"marketplace_id" validate:"required"`
}
```

The `go-playground/validator` call is inside `pkg/httpserver/`, in one place.
Each handler does not call `validate.Struct(...)` separately; because all
endpoints pass through there, skipping validation is impossible.

**The `application/` command works with domain types.**

```go
// application/ katmanı
type FetchOrdersCommand struct {
    SellerID      domain.SellerID
    MarketplaceID domain.MarketplaceID
}
```

No tags, no library. `application/` does not import the validator; the import
test ([ADR-0004](0004-modul-siniri.md)) enforces this.

**The DTO does the conversion.**

```go
func (r FetchOrdersRequest) ToCommand() (app.FetchOrdersCommand, error) {
    sellerID, err := domain.NewSellerID(r.SellerID)
    if err != nil {
        return app.FetchOrdersCommand{}, err
    }
    ...
}
```

**Three layers, three responsibilities:**

```
api/           is the shape correct      validate tag + library
application/   orchestration             takes domain types
domain/        is the business rule ok   constructor and method validation
```

The error type in all three layers is `apperr.Gecersiz`
([ADR-0024](0024-hata-yonetimi.md)); `api/` returns both as a 400 in the same
way.

## Why not the others

### Putting the tags on the `application/` command

Technically the layer rule is not violated: a tag is a string, `application/`
does not import the validator, and validation is still done inside
`pkg/httpserver/`. Fewer files, less conversion code.

The reason for rejecting it is value objects. The `Para` type cannot be read
directly from JSON — `{"fiyat": "120.50 TRY"}` is a string, not a `Para`. If the
command carries domain types it cannot be populated directly from the HTTP body,
so a DTO has to come in between. Since a DTO is needed anyway, keeping the tag
there means less moving around.

The second rationale is API versioning ([ADR-0035](0035-api-sozlesmesi.md)): if
a field name changes in `v2`, the `v2` DTO changes and the `application/` command
stays the same. If the tag is on the command, two API versions have to share the
same struct.

### Using the domain struct directly as the HTTP type

A single type, the least code: adding a `json` tag to the domain struct and
serializing it directly. Value objects such as `Para` and `OrderID`
([ADR-0007](0007-zengin-domain.md)) make this impossible. Also the domain
struct's fields are unexported ([ADR-0008](0008-invariant-korumasi.md)); the
JSON decoder does not populate them.

### Hand validation without a library

An `if r.SellerID == "" { return error }` chain. No reflection, no dependency,
the error message fully under control.

Discussed. The library rule covers only security and encryption
([ADR-0022](0022-kimlik-bilgisi.md)); validation is not in that scope. The code
the tags save is real: hundreds of conditions written by hand for ten modules ×
five fields per endpoint.

### Doing validation in a shared command pipeline

A wrapper layer that validates every command automatically. No such pipeline is
built in Go ([ADR-0011](0011-mediator-yok.md)). The single validation call
inside `pkg/httpserver/` provides the same effect.

## Consequences

**Upside**

- `application/` and `domain/` do not see the validation library.
- The validation call is in one place; it is not repeated in every handler and
  cannot be skipped.
- An API field-name change affects only the DTO.
- Value objects are created before crossing the domain boundary; `application/`
  never sees an invalid `Para`.

**Cost**

- A DTO and a `ToCommand()` are written for every endpoint. As the number of
  fields grows, the conversion code lengthens.
- The same field is defined in two places: `string` in the DTO, `SellerID` in
  the command.
- Tag-based validation uses reflection; error messages come in the library's
  format and a separate mapping is needed to put them into Turkish.
