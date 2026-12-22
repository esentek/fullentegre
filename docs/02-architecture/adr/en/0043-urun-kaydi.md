# ADR-0043 — The product record is a separate record in Catalog

- **Status:** Accepted
- **Date:** 2026-12-12
- **Decision-maker:** Software developer and Claude
- **Decision type:** business requirement
- **Changed clause:** Clause 3 "The product is bound to items by quantity" fell →
  [ADR-0049](0049-kalem-bagi-varyantta.md). The item binding dropped from the
  product level to the variant level: the sold unit is the variant and marketplace
  stock is asked per barcode; while the bill of materials stayed on the product,
  all variants produced the same number. **This ADR's other decisions — the
  product being a separate record, its stock not being stored in clause 2, the
  category distinction in clause 4, sellability in clause 5 — are in force.**
- **Changed clause:** The product category being mapped to the marketplace
  category → [ADR-0044](0044-kategori-kaynagi.md). The expectation of clause 4
  below, "this is the one that will later be mapped to the marketplace category,"
  fell: when the smart category source is on, the tree is not mapped, it directly
  becomes the marketplace tree itself. **The rest of the clause — the product
  category being independent of `ItemGroup` and carrying no stock — is in force**
  and holds as the clause is in system-category mode. This ADR's other decisions
  (the product being a separate record, its stock not being stored, its binding to
  the item by quantity, sellability not arising from the item) did not change.
- **Related:** [ADR-0041](0041-katalog-kalem-modeli.md), [ADR-0042](0042-al-sat-kalem-turu.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0044](0044-kategori-kaynagi.md), [05-glossary](../../../01-domain-design/en/05-glossary/05-glossary.md)

## Context

[ADR-0041](0041-katalog-kalem-modeli.md) dropped the `Product` code name and put
`Item` in its place. Its justification was this: a thing being for sale arises not
from its item but from a listing being opened on a channel. The glossary wrote the
same thing: in conversation, `ürün` means an item that has had a listing opened —
not a separate record.

When Item Management was finished, a gap appeared. **The item record carries the
language of the warehouse:** stock code, unit, supplier, purchase cost, bill of
materials, low-stock threshold. The language of sales is different: sales title,
sales price, sales description, category, image. If these fields were placed on
the item, they would stay empty on most items — the blade, the granule and the
machine oil are not sold.

There is a second fact as well. **The same item can be sold as two separate
products:** the same reel can be listed on one channel as "35cm Bag Reel," on
another channel as "Industrial Reel XL," with two separate titles and two separate
prices. A column added to the item cannot carry this.

The third comes from the business itself. The business buying this application
today has two years of listings on the marketplace. Deleting those listings and
reopening them is out of the question; the product record needs to be able to
**bind** to the existing listing. An endpoint that a binding will be made to has to
have a record on our side as well.

## Decision

### 1 · The product is a separate record in Catalog

`Product` is an aggregate separate from `Item`. It stands inside the Catalog
context; no new context is opened.

Catalog now carries three columns: **stock · production · product.**

### 2 · The product's stock is not stored

The product record has no stock field and no separate movement ledger is opened
for the product. The product's stock is calculated from the ledger of the bound
items.

Two ledgers count the same physical good in two places; when an order comes in it
stays uncertain which one will drop and if both drop there is a double drop. On
the production side this trap was fallen into once and reverted.

### 3 · The product is bound to items by quantity

A product is bound to at least one item; the binding says "how many of that item
are in one unit of the product." Multiple products can be bound to one item and
those products share the same stock.

### 4 · The product category is a tree separate from the item group

`ProductCategory` is independent of `ItemGroup`. The item group groups the items
in the warehouse and carries the stock total; the product category classifies what
we sell and carries no stock.

### 5 · Sellability still does not arise from the item

No "sellable / not sellable" field is added to the item. An item being sellable is
read from the presence of a product record bound to it; which channel that product
is on sale on is `Listeleme`'s job.

## Why not the alternatives

### Adding sales columns to the item

The cheapest way: sales title, sales price and category columns in the `items`
table. Eliminated because most items are not sold and the table would grow with
half-empty columns. The real obstacle is this: the same item being sold as two
separate products cannot be expressed with a column — where would the second title
be written.

### Giving the product its own movement ledger

If the product record carried its own `product_movements` table, the product stock
would be read directly. Eliminated because the same good is counted in two ledgers
and the two will one day not agree. On top of that the cost is large: bulk
shipment, single receipt, reversal, correction, count difference and two reports —
all would be written a second time.

### Putting the product in a separate context

The product could have been put in `Listeleme` or a new context. Eliminated
because the product and the item **change together**: when a product is opened an
item is selected, the product's stock is read from the item's ledger, when the
item is deleted the product binding is an obstacle. If it were a separate context,
every screen drawing the product list would make an [ADR-0012](0012-gateway.md)
gateway call, and because [ADR-0016](0016-veritabani.md) forbids a `SELECT` to
another schema, the balance calculation would shuttle between two contexts. This is
the same reasoning ADR-0041 used when bringing `Stok` into Catalog.

### Using the item group as the product category

Both are trees, both carry a name. Eliminated because they answer different
questions. The reel stands in the `35cm Poşet Bobini` item group — stock is summed
from there. As a product, on the other hand, it is sold in the `Temizlik › Çöp
Poşeti` category. If merged, item-group totals would spread across sales categories
and both questions would stay unanswered.

### Treating the product as the same thing as the listing

ADR-0041 assumed this: product = an item that has had a listing opened. Eliminated
because the listing belongs to the channel — publication status, approval process
and category tree are the marketplace's. The product, on the other hand, is ours:
we do not want to write the title of a product that goes to four channels four
times. The product is channel-independent, the listing is per channel.

## Consequences

**Upside**

- The language of sales and the language of the warehouse are in separate records;
  both carry their own fields and neither stands half empty.
- The same item can be sold as two separate products.
- The single ledger is preserved: the product stock is read from the item's
  balance, no double count.
- The ledger machine (shipment, reversal, correction, reports) is not written a
  second time.
- An endpoint arose that an existing listing will be bound to; the old listings on
  the marketplace will be able to be bound to the system without being deleted.

**Cost**

- The word "category" now looks at three things: item group, item type, product
  category. It was separated in the glossary and its labels are separate on the
  screens; still, this is the place with the highest risk of confusion.
- The product stock is calculated in every list. Balances are read in bulk, no
  per-product query is opened; still, the product list is more expensive than the
  item list.
- In a product bound to multiple items the stock comes from the "most constrained
  item" and the user can read this as "my stock looks low."

**Left to the code**

- What happens if an item is to be deleted while it is bound to a product. Today's
  deletion passes three obstacles (movement · bill of materials · frozen
  production). The fourth is added as "bound to a product" and it **rejects**;
  whether it should be an approvable obstacle will be decided once seen on the
  screen.

## Clause falling from ADR-0041

**Falling**

- "The `Product` and `StockItem` code names fell; `Item` took the place of both.
  In conversation, `ürün` means an item that has had a listing opened — **not a
  separate record.**" → The product is a separate record. The falling of
  `StockItem` is **in force**: stock item and item are still the same thing.

**Remaining in force**

- The item is a single record type; no "raw material / finished good" distinction.
- Not placing a "product / raw material" **type field** on the item.
- Sellability arising not from a field of the item but from outside.
- The on-hand quantity is not stored, it is read from the sum of movements.
- Nine contexts; `Stok` and `Üretim` are inside Catalog.
- The type is a four-value field saying where the cost lands
  ([ADR-0042](0042-al-sat-kalem-turu.md)).
