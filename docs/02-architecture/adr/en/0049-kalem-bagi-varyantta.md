# ADR-0049 — The item binding sits on the variant, the variant has a label

- **Status:** Accepted
- **Date:** 2026-12-14
- **Decision maker:** Software developer and Claude
- **Decision type:** business requirement
- **Changed clause:** Clause 2 "The variant's stock is computed, not written"
  fell → [ADR-0050](0050-varyant-stogu-elle-girilir.md). The number sent to
  the marketplace is not the goods in the warehouse but the quantity opened
  for sale on that channel; the user enters it himself. **The other clauses
  of this ADR — the item binding being on the variant, the variant's label,
  the position not abandoning naming — remain in force.**
- **Changed clause:** [ADR-0043](0043-urun-kaydi.md) §3 "The product is bound
  to items with its quantity" fell; the binding drops from the product level
  to the variant level. ADR-0043's other decisions — the product being a
  separate record, its **stock not being stored**, the product category being
  independent of `ItemGroup`, sellability not arising from the item — remain
  in force.
- **Related:** [ADR-0041](0041-katalog-kalem-modeli.md),
  [ADR-0043](0043-urun-kaydi.md), [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md),
  [05-glossary](../../../01-domain-design/en/05-glossary/05-glossary.md)

## Context

ADR-0043 placed the item binding on the **product** when it opened the product
record: "how many of that item are in one unit of the product". At that time the
variant record did not yet exist.

After the variant arrived, the model stayed like this:

```
Product  ──  title · category · brand · image
  ├── Variant  ──  barcode · seller code · price
  └── Item binding  ──  item + quantity
```

The sold unit is the variant: the barcode is on it, the seller code is on it, the
price is on it. The marketplace also asks for stock **per barcode**. But because
the recipe sits on the product, all variants of a product look at the same items
and all produce the same stock number.

Concrete form: "Size 38 Blue Slipper" and "Size 40 Red Slipper" are two variants
of the same product. In the warehouse these are two separate items, on two
separate shelves, in two separate quantities. In today's model both look at the
same recipe; when one runs out the other looks out of stock too, or both look in
stock. Whichever it is, the wrong number goes to the marketplace.

The second gap is smaller but looks at the same place. `product_variant.go` took
the variant's name from its **position** ("Variant 1", "Variant 2") and its
rationale was this: the color of the same variant sits under a different
attribute identifier in each marketplace, and trying to produce a common name
would show all three wrong. The rationale is still correct for the attribute. But
the user needs a text by which he can tell the variant apart with his own eyes:
which of three boxes standing side by side on screen is which goods is not
understood from the order.

## Decision

### 1 · The item binding sits on the variant

The `ProductItem` binding drops from the product to the variant. A **variant** is
bound to at least one item with its quantity; the binding says "how many of that
item are deducted when one unit of this variant goes out".

At the product level the item binding **does not remain**. In a single-variant
product too, item selection is done inside the variant box.

More than one variant can be bound to one item, and those variants share the
same stock — this sentence of ADR-0043 §3 holds for the variant instead of the
product.

### 2 · The variant's stock is computed, not written

The variant record has no stock field. The variant's stock is computed from the
ledger of the bound items; if the item has its own recipe, the deduction
continues from there.

The stock number sent to the marketplace is the result of this computation.
Manual stock entry is done on the item side (the movement ledger in Item
Management); stock is not written on the product form, only read.

This clause is the same as ADR-0043 §2 and has not changed: two ledgers count the
same physical goods in two places, and when an order arrives which of them is
deducted stays unclear.

### 3 · The variant has a label

`ProductVariant` carries a free-text `Label` field. For the user to tell the
variant apart with his own eyes: "Size 38 / Blue".

The label is **sent to no marketplace** and is matched to no attribute
identifier. The distinction that goes to the marketplace is the attribute values
selected in that channel's own form; the label lives only on our screen.

The label can be empty. If empty, the screen still writes the position
("Variant 2").

### 4 · The variant position does not abandon naming

ADR-0043's rationale "the variant is named by its position, not its attribute"
remains in force **for the attribute**: the variant's color or size is not
written to a common field, it sits in each channel's own form. The label is not
an exception to this rule; it is not an attribute, it is the user's own note.

## Consequences

- The `catalog.product_items` table carries `variant_id` instead of
  `product_id`.
- A `label` column comes to the `catalog.product_variants` table.
- In the product save request the `items` array leaves the product level and
  enters inside each variant.
- The "bound item" column on the product list screen is read from the union of
  the variants' items.
- The binding that blocks item deletion is now a variant binding.
- The variant's stock is computed every time it is read; it is not stored.

## Why not the others

### Let the binding stay on the product, let the variant override if needed

The product level would be the "common recipe", and the variant that differs
would write its own items. In a single-variant product the form would stay as it
is today.

Eliminated because stock is read from two places. The answer to "why is this
variant's stock like this" is sought in two tables, and the override rule itself
must be written, tested and explained. Its gain is only a form convenience; its
cost is binding the correctness of the number to two rules.

### Giving the variant its own stock field

If the variant record carried a `stock` column, the number going to the
marketplace would be read directly and no computation would ever be done.

Eliminated because ADR-0043 §2 already rejected this: the same goods are counted
in two ledgers. Moreover if the variant stock were written by hand, the order
deduction would have to deduct both at once or choose one; one day the two will
not agree.

### Deriving the label from the channel attribute

The variant's name could be produced from the attribute values selected on that
variant ("Size: 38, Color: Blue" → "38 / Blue").

Eliminated because attributes do not arrive without the category being selected
and differ per channel. The user must tell the variants apart before even
selecting the category. Moreover three separate names would be produced across
three channels and which one would be written on screen would require a new
decision.
