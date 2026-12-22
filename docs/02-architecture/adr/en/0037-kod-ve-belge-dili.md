# ADR-0037 — Code language and document language

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Decision type:** business requirement
- **Changed clause:** Context name table and schema examples →
  [ADR-0041](0041-katalog-kalem-modeli.md). The `Stok` / `Inventory` /
  `inventory` row falls; instead of `catalog.products` there is `catalog.items`.
  The old names remain in the table and examples below; the body is not
  corrected. **This ADR's decision — identifiers in English, comments and
  documents in Turkish, a business term is first written to the glossary — is in
  force.**
- **Related:** [ADR-0005](0005-katmanlar.md), [ADR-0007](0007-zengin-domain.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Context

Two languages are used together in the project. The business itself runs in
Turkish — the domain expert speaks Turkish, the business terms are Turkish
(`fason kalem`, `fiyat sapması`, `hedef fiyat`). The ecosystem the code lives in,
on the other hand, is English.

If no rule is written, mixed code results: in the same file `siparis.Paketle()`
and `repo.FindByID()` stand side by side, the `StokDusurucu` interface is
satisfied by `Repository`. This mixture both breaks readability and requires
remembering, every single time, which language a term was written in.

## Decision

The rule is a single sentence: **everything that goes into the code is English,
everything that explains the code is Turkish.**

| What | Language |
|---|---|
| Bounded context name | English |
| Module folder, package name | English |
| Type, aggregate, value object, domain event | English |
| Function, method, variable, constant | English |
| Database schema, table, column | English |
| Ubiquitous language terms — as they appear in code | English |
| Comment lines in the code | **Turkish** |
| `ROL` / `KALIP` in the file header | **Turkish** |
| ADR and `docs/01-domain-design/` documents | **Turkish** |
| Log messages | Turkish |
| Error messages returned to the user | Turkish |

### Bounded context names

The English name of the ten contexts was determined in
[03-bounded-contexts](../../../01-domain-design/en/03-bounded-contexts/03-bounded-contexts.md);
here the module folder and database schema equivalents of those names are fixed:

| Turkish | Context name | Folder and schema |
|---|---|---|
| Hesap bağlantıları | `Sales Platform Accounts` | `accounts` |
| Katalog | `Catalog` | `catalog` |
| Listeleme | `Listing` | `listing` |
| Sipariş | `Order Management` | `order` · schema `orders` |
| Stok | `Inventory` | `inventory` |
| Kargo | `Shipping` | `shipping` |
| Stoksuz tedarik | `Dropshipping` | `dropshipping` |
| İş ortakları | `Business Partners` | `partners` |
| Faturalandırma | `Invoicing` | `invoicing` |
| Kimlik | `Identity & Access` | `identity` |

The difference between the two columns is intentional. The **context name** is
the full name used in documents and in conversation; it can be more than one
word. The **folder and schema name** is a single word, because Go package names
are lowercase and a single word — `ordermanagement` or `salesplatformaccounts`
is not readable. Type names shorten inside the package: `order.Order`,
`partners.Customer`.

The only exception is order: the Go package is `order`, the database schema is
`orders`. `ORDER` is a reserved word in PostgreSQL; if the schema name is `order`
it has to be written in quotes in every query (`"order".orders`). By writing the
schema in the plural, this quoting requirement disappears.

Example:

```go
// ROL:     DRIVEN ADAPTER
//          application/order_repository.go'daki Repository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package postgres

// Save, siparişi ve kalemlerini tek transaction'da yazar.
// Kalemler aggregate root ile birlikte gelir; ayrı repository yok.
func (r *OrderRepository) Save(ctx context.Context, o *order.Order) error {
```

Identifiers in English, explanation in Turkish.

### Database

The schema name, table name and column name are **English**. Because there is one
schema per module ([ADR-0016](0016-veritabani.md)), the schema names too pass
into English together with the module names:

```sql
orders.orders           orders.order_lines      orders.outbox
inventory.stocks        inventory.processed_events
catalog.products        catalog.product_history
listing.listings        listing.listing_history
partners.customers      shipping.shipments      invoicing.invoices
```

Columns are the same:

```sql
CREATE TABLE listing.listing_history (
    id            UUID        PRIMARY KEY,
    listing_id    UUID        NOT NULL,
    occurred_at   TIMESTAMPTZ NOT NULL,
    actor         TEXT        NOT NULL,   -- kullanıcı adı ya da pazaryeri adı
    action        TEXT        NOT NULL,   -- sabit liste, ADR-0020
    old_value     TEXT,
    new_value     TEXT
);
```

Migration file names are also English: `0001_orders.up.sql`.

Comments inside `SELECT` and the explanation at the top of the migration file
stay Turkish.

**The equivalents of business terms are kept in the glossary.**
`docs/01-domain-design/tr/05-sozluk/` maps the Turkish business term to the
English code name. A term's English equivalent is not chosen by itself in the
code; it is first written to the glossary.

```
  fason kalem      ->  SubcontractedItem
  fiyat sapması    ->  PriceDrift
  hedef fiyat      ->  TargetPrice
  gözlenen fiyat   ->  ObservedPrice
```

**The English copy of the documents is made later.** The English translation of
the 37 ADRs will be placed under `docs/02-architecture/adr/en/`. The Turkish
version remains the actual source; the translation is derived from it, not the
other way around.

## Why not the alternatives

### Everything in Turkish (including identifiers)

`type Siparis`, `siparis.Paketle()`, `StokDusurucu`. The business language and
the code language become exactly the same; the domain expert can read the code
and there is no translation loss. The most consistent choice from a ubiquitous
language standpoint.

Rejected for two reasons. First, the mixture is inevitable: the standard library
and all dependencies are English, so `siparis.Paketle()` and `context.Context`
stand on the same line and hybrid names such as `SiparisRepository.FindByID` are
produced. Second, Turkish characters — names such as `ürün`, `fiyat_değişti`
cause problems in some tools and terminals; written without the characters
(`urun`, `fiyat_degisti`) they stop being Turkish anyway.

### Everything in English (including comments and documents)

A monolingual project; the most comfortable for an international reader. The
reason for rejection: the developer's native language is Turkish and the ADRs are
also written for learning purposes. Writing the justification of a decision in a
second language produces loss both while writing and while reading six months
later. The English copy will be kept in a separate folder.

### Writing the comments in English too

The whole of the code is read in a single language. The reason for rejection is
the same as above: the job of a comment is to explain, and explanation is written
most comfortably in the native language. Because the identifier is English, the
structure of the code still stays universal; even if the comment is not read, the
code is understood.

## Consequences

**Upside**

- The code is monolingual; no hybrid names.
- The Turkish character problem never arises.
- Explanations are in the native language, which means they are actually written
  and read.
- Because the glossary is mandatory, a business term's code equivalent is in a
  single place.

**Cost**

- For every new business term an English equivalent must be found and some do not
  fit well; the glossary therefore becomes a place of debate.
- Someone who reads English does not understand the comments and the ADRs.
  `docs/02-architecture/adr/en/` will close this gap but keeping two versions in
  sync creates work.
- Turkish log and error messages will have to change if the project later needs
  to be made multilingual.

**Left to the code**

- Keeping log messages in Turkish means that a tool reading the log (for example,
  someone writing an alert rule) binds to Turkish text. Whether a fixed event
  code should be used instead will be evaluated while the code is being written.
