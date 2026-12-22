# Basic product management design

- **Date:** 2026-12-12
- **Screen:** Product Management (Categories · Add Product · Products)
- **OpenSpec change:** `16-urun-yonetimi-temelleri`

## What was requested

Items Management was finished but **what we sell** was written nowhere. The basic
design of product management was requested: `Product Management` in the menu as a
sibling of `Items Management`, with Categories · Add Product (Single / Bulk) · Products
under it.

A rule was set from the start: **the products on the marketplace were there before us
too.** The business that buys this application today has two-year-old listings on
Trendyol; deleting those listings and reopening them is out of the question. That is,
product management cannot be a one-way "send from us to the channel" screen.

## What is a product, how it differs from an item

The two are separate records and speak a separate language.

| | Item | Product |
|---|---|---|
| Record of what | The thing that enters the shop | The thing we sell |
| Its language | Warehouse: stock code, unit, supplier, purchase cost, bill of materials | Sales: sales title, sale price, category |
| Its stock | **Has** — the sum of movements | **None** — read from the bound item |
| Do all of them have a product | No: blade, granule, sample are not sold | Every product has at least one item |

```
  PRODUCT       "Sleepy Wet Wipe 30-pack Spring Scent"   89.90 TL
    |            sales title, description, category, barcode
    |  link: 1 piece product = 1 piece item
    v
  ITEM          "Diaper size 2"   BEZ-2   Piece
    |            stock code, unit, supplier, purchase cost
    v
  LEDGER        +60  +20  = 80
```

When a product's stock is asked, the ledger of the bound item is looked at. **A second
ledger was not opened** and this is deliberate: if the same physical good were counted
in two places, when an order arrived it would stay ambiguous which one would be
deducted.

**More than one product** can be bound to one item — the same good can be sold under two
separate names and the two share the same stock.

## Three "category" concepts must not be confused

This is where this change carries the most risk of confusion.

| Term | In code | What it groups | Does it carry stock |
|---|---|---|---|
| **main item** | `ItemGroup` | Items in the warehouse. "A4 Paper" with three brands of ream under it | **Yes** |
| **item type** | `ItemType` | Nothing. Says where the cost lands; four values | No |
| **product category** | `ProductCategory` | The products we sell. "Cleaning › Trash Bag" | No |

The same bobbin stands in the `35cm Bag Bobbin` main item, its type is `production
component`, and as a product it is sold in the `Cleaning › Trash Bag` category. The three
are independent.

What will later be mapped to the marketplace category is the **product category**.

## Pages

```
  Kalem ve Urun Yonetimi
    > Kalemler Yonetimi          (exists)
    > Urun Yonetimi              (new)
        Kategoriler
        Urun Ekle
            Tekil Urun Ekle
            Coklu Urun Ekle          <- pending
        Urunler
            Ana Urunler
            Satici / Pazaryeri Urunleri   <- pending
```

**Categories** — the product category tree. Add, update, delete. A new category goes
under the one selected in the tree; the user first shows in the tree where they will add
it. The delete confirmation writes how many products **will be left without a category**
— the products are not deleted.

**Single Add Product** — two cards: general information (sales title, category, brand,
sale price, VAT, barcode, description) and bound items. Binding an item reuses the picker
from the bill of materials screen. At the bottom a single button strip: `Cancel` · `Add
to System Only`.

**Main Products** — seller strip + filter card (product category, search). Columns:
product · product category · bound item · stock · sale price · operation. The stock
column's hint says where it comes from, and if it is bound to more than one item, which
item constrains it.

**Bulk Add Product** and **Seller / Marketplace Products** — they open but do not work;
they write what is missing. An empty list would be read as "I have no listings", whereas
the listings stand on the marketplace and cannot yet be pulled.

## What was done

- **Three new tables:** `catalog.product_categories`, `catalog.products`,
  `catalog.product_items`. `items` and `stock_movements` did not change.
- **A product's stock is computed:** from the balance of the bound items,
  `floor(balance ÷ link quantity)`. If bound to more than one item, the **most
  constraining item** determines it and its name is written to the screen.
- **The category tree** is built with its own `parent_id`. An indirect cycle is refused;
  the subtree is read with a recursive query.
- **A fourth barrier to deleting an item:** if an item is bound to a product it cannot
  be deleted and which product it is bound to is written. The confirmation flag does not
  lift this barrier — what would go is the basis of another record.
- **When a product is deleted the item and its ledger stay.** What is deleted is the
  sales face.
- **When a category is deleted the products are left without a category**, subcategories
  rise to the root. They are not silently moved to the parent category.

## What was left out of scope

All of them are tied to the Listing module and that module is not yet written:

- Dispatch to the marketplace (there is no `Add to System and Marketplaces` button)
- Pulling an existing listing and binding it to a product (matching)
- Variant (color/size)
- Product images
- Product Addition Report
- Product category ↔ marketplace category mapping

## Context and code

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `Product`, `ProductCategory` |
| Value object | `ProductItemLink`, `Money`, `Quantity` |
| Schema and tables | `catalog.products`, `catalog.product_categories`, `catalog.product_items` |
| Mechanism | migration · stock computed from the bound item · recursive tree query · the fourth delete barrier |
| Backend | `domain/product.go` · `domain/product_category.go` · `application/command/*_product*.go` · `application/query/list_products_handler.go` · `postgres/product_repository.go` · `postgres/product_category_repository.go` |
| Desktop | `productcategorypage` · `productlistpage` · `producteditform` · `pendingpage` |

## Applied decisions

- [ADR-0043](../../../02-architecture/adr/en/0043-urun-kaydi.md) product record —
  written together with this change
- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item
  model; the "a product is not a separate record" item was moved to ADR-0043
- [ADR-0042](../../../02-architecture/adr/en/0042-al-sat-kalem-turu.md) resale
  item type — the item a product rests on is usually of this type
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command
  / query separation, one use case per file
- [ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) schema
  in English, narration in Turkish
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record
  ownership — no product query works by identity alone
- [ADR-0035](../../../02-architecture/adr/en/0035-api-sozlesmesi.md) nine new
  endpoints in `openapi.yaml`
- [ADR-0029](../../../02-architecture/adr/en/0029-test-stratejisi.md) five tests
  with real PostgreSQL
- [ADR-0025](../../../02-architecture/adr/en/0025-dogrulama.md) validation in one
  place
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) three migrations
- [ADR-0016](../../../02-architecture/adr/en/0016-veritabani.md) product in the
  same schema; if it were a separate context the balance calculation would go
  through a gateway

## Verification

| What | Result |
|---|---|
| Migration | `schema_migrations_catalog` = 17, dirty = false; the three tables are in place |
| Go tests | `./modules/catalog/... ./cmd/server/...` exit 0 |
| Screen tests | 38 passed, 0 failed (5 new product tests) |
| Live end-to-end | 29 checks, all passed |

Verified in the live test: the category tree is built and the same name under the same
parent is refused · an indirect cycle returns 409 · a product is opened and bound to an
item · a product without a title and without a link is refused · a product's stock comes
from the item's ledger · when an entry is made for the item the product stock goes from
60 to 80 · in a set bound to two items the most constraining item determines it and its
name is returned · an item bound to a product cannot be deleted · when a product is
deleted the item's balance does not change · when a category is deleted the product is
left without a category.

## Left open

- **Deleting an item while it is bound to a product** is refused for now. Whether it
  should be a confirmable barrier will be decided once it is seen on screen
  (ADR-0043 "left to the code").
- **The marketplace side is pending.** Two pages open but do not work; both are tied to
  the Listing module.

---

## 2026-12-15 · The Listing module was opened

**OpenSpec change:** `20-urun-gonderimi-ve-ilan-yonetimi`

**What was requested:** The "the Listing module is not yet written" note above is no
longer valid. The module was opened.

**What was done:** `modules/listing/` was opened and the channel side of change 19 and
change 20 was moved there: channel targets, channel values, transfer templates,
attribute schema, dispatch queue and the listing's status on the marketplace. Catalog
continues to hold the product's existence in our system, the stock, the production and
the category tree. The two modules do not see inside each other; Listing reads the
product from Catalog's outward-facing face.

This work was a correction: ADR-0041 had already given the listing to `Listeleme`, the
code did not conform to it.

**Context and code:** `Listeleme` · `listing.channel_publications` ·
`listing.product_dispatches` · `listing.transfer_templates`

**Decisions:** [ADR-0055](../../../02-architecture/adr/en/0055-listeleme-context-i.md)
Listing in its own module
