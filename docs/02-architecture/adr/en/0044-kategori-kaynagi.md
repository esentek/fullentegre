# ADR-0044 — Category source and the category service

- **Status:** Accepted
- **Date:** 2026-12-12
- **Decision-maker:** Software developer and Claude
- **Decision type:** business requirement
- **Changed clauses:** 2, 3 and 4 →
  [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md). The marketplace category
  tree stopped being a separate module and a separate schema and entered inside
  Catalog; three repository ports took the place of the single `CategorySource`
  port. **The "the service is not a bounded context" part of clause 4 is in
  force** — the nine-context list did not change. Clauses 1, 5, 6, 7, 8 and 9 are
  in force as they stand: the source being selectable, the tree not being carried
  as a single piece, the product being bound only to a leaf category, the mapping
  being loaded data, the product carrying two category bindings, and the product
  not being left without a category while the source is unreachable.
- **Related:** [ADR-0043](0043-urun-kaydi.md), [ADR-0004](0004-modul-siniri.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0036](0036-guvenlik-tabani.md)

## Context

[ADR-0043](0043-urun-kaydi.md) defined the product category as a tree the
installation builds itself and wrote that this tree "will later be mapped to the
marketplace category." After the screen was written, two problems appeared.

**First: there is no answer to what the tree will be built according to.** Should
the user write "Baby Care" or "Baby Products" — the answer they give has no
equivalent anywhere. The user who builds their own tree is actually answering an
empty question.

**Second: the mapping is redone at every installation.** The marketplaces open a
listing only with a leaf category. A seller with four marketplaces selects, for
each product, first their own category, then Trendyol's, then Hepsiburada's, then
N11's. Five selections, all saying the same thing.

Building a category tree is a solved job: the marketplaces' trees resemble each
other because they all classify the same commerce. In that case there is only one
question to ask the user — **which leaf category is this product in?** The rest is
mapping, and if the mapping is done once it is not redone at every installation.

The constraints narrow the option:

- The category tree is tens of thousands of rows; it cannot be carried in a single
  request.
- Catalog cannot make a request directly to the marketplace; its question is
  "which category is this product in," not "what does Trendyol's tree look like."
- The mapping data will be produced once and used in many installations; producing
  it anew at every installation is both expensive and of uncertain result.

## Decision

### 1 · The category's source is selectable

The installation takes the category from one of two sources and only one is on at
a time:

- **Smart category service** — the tree comes from the marketplace, the other
  marketplaces' categories are mapped automatically, the tree cannot be edited.
- **System category** — the installation builds its own tree; the behavior
  described by [ADR-0043](0043-urun-kaydi.md) clause 4.

When adding a product the user selects a **single** category. The duality is not on
the screen but in the setting of which source is active.

### 2 · Catalog asks for the category only through an outbound port

Catalog does not touch the marketplace. Category tree, search and mapping
questions go to a single port defined in `application/`
([ADR-0006](0006-port-yerlesimi.md)). The implementer of the port stands in
`infrastructure/`.

Where the category comes from does not change Catalog's use cases.

### 3 · The port has two implementers

- **Local implementer** — calls the category service within the same binary.
- **Remote implementer** — makes an HTTP request to the same service on a remote
  server.

Which one is set up is read from configuration and determined in `main.go` and
`module.go`. Catalog's code is the same in both.

### 4 · The category service stands in its own schema, in its own module tree

The service builds its own tree under `modules/category/`
([ADR-0004](0004-modul-siniri.md)) and uses its own schema: `category.*`
([ADR-0016](0016-veritabani.md)).

**The service is not a bounded context.** The nine-context list
([ADR-0041](0041-katalog-kalem-modeli.md)) does not change. The service
represents not a business area but a **data source**: the marketplace category
tree, the mapping between trees and the ledger of changes in the tree. It has no
business rule of its own, no user of its own and no expert of its own.

The reason it stands in a separate schema is portability: when the service needs
to be moved to another server, the tables to be moved are clear.

### 5 · The tree is never carried as a single piece

The screen asks only for the level it is on; going down to a sub-category is a new
request. Search is done not in the installation but in the service, and the
results come back with their full path.

### 6 · The product is bound only to a leaf category

A category that has another category under it is not given to a product. The
marketplaces open a listing with a leaf category; letting an upper category be
selected means storing a selection that will be invalid at listing time.

The marketplace mapping is also shown only at the leaf category. There is no such
thing as a Hepsiburada equivalent of "Accessory"; there is one of "Evening Bag."

### 7 · Mapping data is not produced in the service, it is loaded

The service does not compute the mapping while running. The mapping is loaded as a
ready data set and the load is repeatable: when the same data is loaded a second
time, records do not multiply, changed mappings are updated.

### 8 · The product carries two category bindings, one is active

In the product, the system category and the smart category stand in separate
fields. The active source determines which one is asked and shown; it does not
delete the other.

Changing the mode is a reversible operation.

### 9 · If the source is unreachable the product is not left without a category

If the source does not respond, an empty list is not shown. The screen writes that
the problem is at the source and the product record is rejected.

## Why not the alternatives

### The user continuing to build their own tree

Today's behavior. Not eliminated — **it stands as the system category mode.** It
was not left as the only source because there is no answer to what the tree will
be built according to and the mapping work is repeated by hand at every
installation.

### Building our own tree and mapping it to the marketplace tree

The way [ADR-0043](0043-urun-kaydi.md) foresaw: the user builds their own tree, we
map it to the marketplace tree. Eliminated because the mapping would be done
**separately at every installation**: finding the marketplace equivalent of the
branch the user made up themselves would be a problem solved anew for each
installation. Using the marketplace tree directly removes that problem.

### Having AI do the mapping at every installation

Asking a model at that moment for the equivalents on the other marketplaces once
the user selects the category. Eliminated because the cost is multiplied per
installation and per product, the correctness of the answer is uncertain every
time, and the same question gets asked thousands of times. Producing the mapping
once and distributing it as data is both cheap and repeatable.

### Copying the tree to every installation

Downloading the whole tree to the installation with a nightly sync. It would
localize search and keep working while the source is closed. Eliminated because it
means a copy of tens of thousands of rows at every installation, a separate
freshness problem at every installation, and copying the mapping table too.
Keeping the source in a single place is simpler than keeping the copy in sync.

### Making the category service the tenth context

The service has its own tables, its own external fetcher and its own scheduled job;
it resembles a context. Eliminated because a context bounds a **business area**,
not a data source. The category service has no business rule: it keeps the tree as
is, gives the mapping as is. If it were counted as the tenth context,
[ADR-0002](0002-moduler-monolit.md)'s context list, the context map and the
glossary would describe something that is not a business area as a business area.

### Putting the service inside Catalog, in the `catalog` schema

It would save a migration folder and a `module.go`. Eliminated because the data
side of the sentence "the same code runs on another server" would have no
equivalent left: separating the service would mean moving tables.

### Adding the category fetch to the marketplace implementer in the order module

`modules/order/internal/infrastructure/marketplace/trendyol.go` already talks to
Trendyol. Eliminated because it would bind two modules together — the implementers
do not import each other — and that implementer works with seller credentials. The
category tree is seller-independent. The only thing in common is `pkg/httpclient`.

### Putting a single category field on the product and converting on mode change

It would save a column. Eliminated because the conversion is lossy: the
equivalents of two trees are not one-to-one and a wrongly mapped category settles
silently. Two fields make the mode change reversible.

## Consequences

**Upside**

- The user is not asked a question that has no answer: they do not build the tree,
  they select a leaf category.
- The mapping is produced once, not repeated at every installation.
- Catalog's code does not know where the category comes from; switching from local
  to remote changes a single file.
- The service is in its own schema; moving to another server is ready on the data
  side.
- The tree is not carried as a single piece; tens of thousands of rows never go in
  a single request.

**Cost**

- In smart mode, a product cannot be added while the source is closed. In local
  operation this risk is practically absent; in remote operation it exists and is
  accepted.
- The product carries two category fields. A single field appears on the screen,
  but there is a duality in the data model and when writing a report which field
  is read looks at the active mode.
- The mapping data ages. The marketplaces add categories; leaf categories without
  a mapping appear. The screen marks this, it does not hide it.
- A tree that is not a context stands under `modules/`. If misread, it may be
  thought to be the tenth context; this ADR's clause 4 writes that distinction.

**Left to the code**

- The frequency of the sync. Marketplace trees do not change often; the frequency
  does not change the behavior, it is only a setting.
- How the installation identifies itself in remote operation. It will be decided
  while the remote implementer is written; the port does not carry this
  information.
- How much of the level answers will be stored on the installation side in remote
  operation. Unnecessary in local operation.

## Clause falling from ADR-0043

**Falling**

- The second half of clause 4: the product category being a tree that "will later
  be mapped to the marketplace category." → In smart mode the tree is **not
  mapped**; it directly becomes the marketplace tree itself. The mapping is done
  not between the user's tree and the marketplace, but between the marketplaces.

**Remaining in force**

- The product is a separate record in Catalog.
- The product's stock is not stored, it is read from the ledger of the bound item.
- The product is bound to items by quantity.
- The product category is separate from the item group (`ItemGroup`) and carries
  no stock.
- Sellability does not arise from a field of the item.
- In system-category mode the whole of clause 4, except the mapping sentence,
  holds as it stands.
