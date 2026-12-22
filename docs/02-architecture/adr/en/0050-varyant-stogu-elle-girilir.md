# ADR-0050 — The variant's stock is entered by hand

- **Status:** Accepted
- **Date:** 2026-12-14
- **Decision maker:** Software developer
- **Decision type:** business requirement
- **Changed clause:** [ADR-0049](0049-kalem-bagi-varyantta.md) §2
  "The variant's stock is computed, not written" fell. ADR-0049's other
  clauses — the item binding being on the variant, the variant's label, the
  variant position not abandoning naming — remain in force.
  [ADR-0043](0043-urun-kaydi.md) §2 "the product's stock is not stored" also
  remains in force **for the product record**: the stock field is not on the
  product but on the variant.
- **Related:** [ADR-0041](0041-katalog-kalem-modeli.md),
  [ADR-0043](0043-urun-kaydi.md), [ADR-0049](0049-kalem-bagi-varyantta.md)

## Context

ADR-0049 had the variant's stock computed from the ledger of the bound items and
made the box read-only. The rationale came from ADR-0043 §2: if the same physical
goods are counted in two ledgers, when an order arrives which of them is deducted
stays unclear.

The rationale is correct but reads the question wrong. **The number that goes to
the marketplace is not the goods in the warehouse but the quantity opened for
sale on that channel.** The two are deliberately different:

- The same goods are opened on three channels at once; showing the whole
  warehouse on each channel means overselling.
- A quantity is set aside for a campaign; it sits in the warehouse but is not
  opened for sale.
- Supply is on the way; it does not appear in the warehouse but is opened for
  sale.

The user enters this number himself and must enter it: without a number to send
to the marketplace, a listing is not opened.

## Decision

### 1 · The variant carries its own stock number

`ProductVariant` carries a `Stock` field. The user enters it, the system does not
compute it. The number sent to the marketplace is this.

It can be empty: stock can be entered later. While empty, no number is sent to
the marketplace. A negative value is rejected.

### 2 · The item ledger lives separately and the two numbers appear side by side

The number computed from the ledger of the bound items does not disappear; it is
also returned in the response as `item_stock` and appears row by row in the
variant's item table on screen.

**The two numbers stand side by side because the user manages the difference.**
The system does not derive one from the other, does not correct one for the
other, and does not reject the record when the two do not agree.

### 3 · The order deduction descends to both sides at once

When an order arrives:

1. That variant's stock is deducted.
2. The ledger of the items bound to the variant is deducted.
3. If those items have their own recipes, the deduction continues from there.

The three happen in a single operation; if one happens and the other does not,
the two sides diverge.

### 4 · Stock entry has two separate places and the two are not the same thing

- **The movement ledger in Item Management** writes the goods that enter the
  warehouse.
- **The variant stock on the product form** writes the quantity of that variant
  opened for sale.

The two do not update each other automatically.

## Consequences

- A `stock numeric(18,6)` column comes to the `catalog.product_variants` table;
  it can be empty.
- In the product save request each variant carries `stock`.
- In the product response `stock` (entered) and `item_stock` (computed) are
  returned as separate fields.
- The "Actual Stock" box on the product form becomes writable.
- When the order deduction is written, the three steps in clause 3 must happen in
  a single operation. **This job has not yet been written;** today stock is only
  entered and sent to the marketplace.

## Why not the others

### Continuing to compute the stock from the items

ADR-0049's decision. Eliminated because the quantity opened on the marketplace is
not the same thing as the goods in the warehouse, and the user needs to be able
to set up that difference. If the computed number were the single source,
setting aside for a campaign, splitting across three channels and opening goods
on the way for sale would not be possible.

### Opening a separate movement ledger for the variant

If the variant record carried its own `variant_movements` table, stock history
would be read per variant.

Eliminated because today the need is a single number. The cost of opening a
ledger is large: bulk shipment, single entry, reversing entry, correction, count
difference and two reports — all would be written a second time. When history is
needed it is opened as a separate decision.

### Removing the computed number entirely

If the number coming from the item ledger were not shown, the user would not know
by what to adjust the stock he entered. The two numbers stand side by side; which
one says what is written on screen.
