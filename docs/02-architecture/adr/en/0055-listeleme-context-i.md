# ADR-0055 — Listing in its own module

- **Status:** Accepted
- **Date:** 2026-12-15
- **Decision maker:** Software developer
- **Decision type:** technical
- **Changed clause:** Drops no decision. On the contrary, **it applies to the
  code what ADR-0041 already said**: *"the listing is `Listing`'s job"* and
  *"price, channel, listing status are in `Listing`"*. ADR-0041's item model,
  unit rule and Catalog carrying the three subdomains (Catalog management ·
  Stock · Production) remain in force as they are.
- **Related:** [ADR-0004](0004-modul-siniri.md),
  [ADR-0005](0005-katmanlar.md), [ADR-0006](0006-port-yerlesimi.md),
  [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md),
  [ADR-0041](0041-katalog-kalem-modeli.md),
  [ADR-0044](0044-kategori-kaynagi.md), [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md),
  [ADR-0053](0053-urun-gonderimi.md),
  [ADR-0054](0054-gonderim-kanala-gore-degisir.md)

## Context

The domain design counted `Listing` (`Listing`) as one of nine bounded contexts
and drew its boundary with two event groups: *"the product is listed on sales
channels"* (29 events) and *"the product lives on the marketplace"* (31 events).
The rationale for the distinction is also written:

| Criterion | Catalog | Listing |
|---|---|---|
| Language | channel-independent **recipe** | **channel record** with a status |
| Owner of the data | the recipe is in our record | the status is in the channel's record, we cannot write there |
| Business rule | we determine the content | the approval regime differs on each marketplace |
| Changing together | — | **none**: updating the recipe does not update the listing |

ADR-0041 drew the same boundary a second time: *"Something being for sale arises
not from its item but from a listing being opened on a channel; the listing is
`Listing`'s job."*

Despite this, change 19 (adding a product and preparing for the channel) and
change 20 (product dispatch and listing management) wrote this whole job inside
`modules/catalog/`. Channel targets, channel values, transfer templates, the
attribute schema, the dispatch queue and the listing status — all in Catalog's
schema and code.

This was contrary to this ADR and was not noticed while being written.

## Decision

`Listing` sits in its own module: `modules/listing/`.

### 1 · The boundary

**Staying in Catalog** — the product's existence with us:

- the product recipe: title, description, brand, category, system code
- the variant: barcode, seller code, label, item binding
- the item ledger, stock, production, recipe
- the marketplace category tree and mapping (ADR-0044/0045 deliberately put it in
  Catalog; this ADR does not touch it)
- product images: the file itself and its conversion to a public address

**Passing to Listing** — the product's existence and living on the channel:

- channel targets (which product goes to which marketplace with which seller)
- channel values (the barcode, price, stock, VAT going to that channel and the
  overridden markers)
- transfer templates
- the channel category attribute schema and the filled values
- the dispatch queue, tracking key, item results
- the listing's identifier in the marketplace, its **raw status** and rejection
  text
- channel field rules and status permission matrices

**The distinguishing question:** *would this data exist even if the marketplace
did not?* The barcode existed, the `_TY`-appended barcode did not. Stock existed,
"stock reported to Trendyol" did not.

### 2 · The two modules do not see inside each other

Listing reads Catalog and Account Connections from their **public faces**; it
does the translation between them in its own `infrastructure/gateway/` folder
(ADR-0012, ADR-0016). `internal/` is mutually invisible; `modules/arch_test.go`
enforces this.

Catalog exposes a single method for this job: **the product recipe for a
listing** — with its variants and **resolved image addresses**.

The address being resolved on the Catalog side is deliberate: the image is
Catalog's data, the local file is the true source, and the public address is
single-use (change 19 · decision 9). Listing never touches that file.

### 3 · No event publishing

No event bus or inter-module outbox is set up between Listing and Catalog.

The rationale is in the domain design's own table: **changing together is none.**
Updating the recipe does not update the listing on its own; a resend is needed
and the user starts it. Automatic propagation is not a desired behavior — on an
approved marketplace product changing the title is bound to a separate service,
and one does not accept a content update at all (ADR-0054).

Listing's **own internal** dispatch queue is already an outbox: the job is
written in the same database transaction as the listing rows (ADR-0053 §3).
Because it publishes nothing outward, no bus is needed.

Event publishing will be needed in the **Order → Catalog** direction (stock being
deducted when an order arrives, ADR-0050 §3). That is a separate decision.

### 4 · Data is moved, not deleted

The tables are **moved** from the `catalog` schema to the `listing` schema; they
are not recreated and the old ones discarded. Targets, templates and attribute
values entered during setup remain, and re-entering them would be making work for
the user.

## Options

**Leaving it in Catalog and changing ADR-0041.** Eliminated. That clause of
ADR-0041 does not stand alone; it is the code counterpart of the context
distinction in the domain design. To change it, the distinction itself would have
to be refuted, yet all five criteria of the distinction still hold — especially
"changing together is none".

**A separate service (separate binary).** Eliminated. ADR-0003 (Go and Fiber)
says single binary; the modular monolith draws the boundary with the module, not
the process. A separate service would bring network calls and the distributed
transaction problem — with no counterpart gain.

**Moving only change 20, leaving the channel setup in Catalog.** Eliminated. The
channel setup and the dispatch look at the same data: without the targets and
channel values the dispatch body cannot be built. A cut through the middle of the
boundary would mean two modules writing to the same table.

## Outcome

- `modules/listing/` was opened; the tree in ADR-0004 was applied as is.
- The `listing` schema and seven tables were moved there.
- Nothing about sending to the marketplace remained in Catalog.
- Listing reads Catalog and Account Connections from the gateway.
- The channel adapters (four marketplaces × four capabilities) are in Listing's
  `infrastructure/channel/` folder.

### The cost

Saving a product now writes to two modules: the recipe to Catalog, the channel
setup to Listing. The two are **not in a single database transaction** — if the
product is written and the channel setup cannot be written, the product is left
without a channel. This was accepted: the screen already has two separate buttons
("Add to System Only" and "Add to System and Marketplaces") and a channel-less
product is a valid state — it is used to take into the system a product that
already exists on the channel. If the setup is left half done, the screen writes
it from scratch when saved again.
