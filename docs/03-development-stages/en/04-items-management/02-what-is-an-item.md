# What is an item

- **Date:** 2026-12-12
- **Screen:** Items Management (glossary)
- **OpenSpec change:** `10-katalog-kalem-modeli` · `12-ana-kalem-icerigi` · `13-kalem-ekranlari`

This file does not describe the screens. It describes what the words used on the
screens mean. The later files use these words without defining them.

## Item

An **item** is everything that enters the warehouse and is counted. Bobbin, A4 paper,
granule, cargo box, packing tape, cutting blade — each is an item.

In the old system these were called "components" and kept separately: raw material in
one place, semi-finished goods in another, consumables in a third. In this system they
are all **a single record type**: `item`.

Why a single type: whether an item is a raw material or a semi-finished good is not a
field of the item itself, but a consequence of **where it stands**.

- If an item has no content and is used inside other items, it is a raw material.
- If an item has content, it is a semi-finished good.

Both can change later. "Granule" is a raw material today; if tomorrow we start mixing
it ourselves too, it gains content and becomes a semi-finished good. If they were kept
in separate tables, the record would have to be moved from one table to the other. In
a single type nothing is moved; only a content line is added.

## Main item and actual item

Items stand at two levels.

A **main item** is a group. Example: `A4 Paper`, `35cm Bag Bobbin`, `Cargo Box`. A
main item has no stock code, no barcode, no unit, no on-hand quantity. **A main item
is not something that is counted**, it is the heading for the ones under it.

An **actual item** is the thing that is counted. Example: `Navigator A4 80gr Ream`,
`Copy Master A4 Ream`, `Lügaz A4 Ream`. An actual item has a stock code, a barcode, a
unit and an on-hand quantity. The movement ledger is kept on actual items.

```
A4 Paper                      <- MAIN ITEM (group, not counted)
├── Navigator A4 80gr Ream    <- actual item, 12 reams
├── Copy Master A4 Ream       <- actual item, 5 reams
└── Lügaz A4 Ream             <- actual item, 0 reams
```

Why it was split in two: when both stood in a single list, `A4 Paper` and
`Navigator A4 80gr Ream` appeared side by side and it was not clear which one was
actually the counted thing. Now there are two separate pages: **Main Items** and
**Actual Items**.

A main item does not open on its own. When an actual item is saved, the name of the
main item is written; if there is no group by that name, it is created at that moment.
There is no separate "add group" screen.

## Unit

Every actual item has a **unit**: Piece, Kilogram, Meter, Ream, Liter. Quantity is
always kept in this unit.

**If the item has a movement, its unit is locked.** The reason: the ledger says "500"
and if the unit is changed from kilogram to piece, that 500 changes its meaning, but
the rows in the ledger do not change. The ledger silently becomes wrong.

If a unit not in the list is needed, it is created at that moment with the
`Add new unit` option inside the box.

## Type

Every actual item has a **type**. The type says where the item's cost will land:

| Type | What it means | Example |
|---|---|---|
| **Production component** | Item that goes inside the product. Its cost lands on the product. | bobbin, fabric, granule, button |
| **Fulfillment consumable** | Item consumed while preparing the order but not inside the product. Its cost lands on the order. | cargo box, tape, label |
| **Operating supply** | Item that makes production possible but goes inside no product. Its cost lands on the business. | cutting blade, mold, machine oil |

Type is not only for reporting: which item's price the cost enters comes from here.

## On-hand quantity is not a field

This system's most important rule is this: **the item's on-hand quantity is stored
nowhere.**

There is no column called `quantity` in the item record. On-hand quantity is read by
summing all the movements belonging to that item:

```
Opening       + 500 kg
Goods receipt + 100 kg
Scrap         -   3 kg
              ─────────
On-hand          597 kg
```

This is called the **ledger**. Why it is so:

- If there were a stored quantity column, that column and the movements might not
  agree. Once they disagree, it cannot be known which one is right.
- When read from the sum there is no such possibility. The single source of truth is
  the movements.

The natural consequence of this: **no movement is deleted or corrected.** An
incorrectly entered movement is closed with a reversing movement that cancels it. Both
rows stay in the ledger, their sum comes out zero, and the on-hand quantity corrects
itself.

## Item bill of materials

A **bill of materials** is the list of rows that says what an item is made of.

Example: the bill of materials of the item `Korbel Trash Bag` could be as follows.

```
To produce 1 piece of Korbel Trash Bag:
  0.25 sheet    A4 Paper          (main item — FIFO from the ones under it)
  0.30 kg       35cm Bag Bobbin   (actual item)
```

A bill of materials row can point to two things:

- **Actual item**: consumption is deducted directly from that item.
- **Main item**: consumption is deducted from the items under the group by **FIFO** —
  that is, from the oldest receipt first. When `A4 Paper` is written and Copy Master
  runs out, it moves to the next item.

### Bill of materials measure

What the number in the bill of materials is **the number of** is a separate choice.
There are three measures:

| Measure | What it means |
|---|---|
| **The item's own unit** | The number is directly in the item's unit. `0.30 kg` of bobbin. |
| **Total in terms of the main item** | The number is in terms of the result of the group's total formula. `0.25 sheet` — not reams, sheets. |
| **An attribute of the item** | The number is in terms of a numeric attribute of that item. Like `A4 Paper Count`. |

If there were no measure selection, the user would be forced to write `0.25 ream` and
would have to calculate for themselves how many sheets are in one ream. Because the
measure can be selected, the user writes the number they actually have in mind.

The measure list is **not written in the code**, it is filled from the item's own
attributes. In this system the measure is `A4 Paper Count`; in another company it will
be `Pairs per Box`.

## Production does not deduct components

This rule needs to be written separately because the opposite was done once and
reverted.

When stock is received for an item as **production**, that item's stock increases.
**The stock of the components in its bill of materials does not decrease.**

The reason: an item having a bill of materials does not mean we **produce** it on
every receipt. One day we produce the same bag ourselves, another day we buy it
ready-made from the supplier. "This was produced" cannot be inferred from the existence
of a bill of materials — that is why when the receipt is made it is explicitly asked
**Procurement or Production**.

Component consumption happens when an order arrives; the stock entry screen only adds
stock.

The bill of materials is still written to the ledger but **representatively**: the
information "how much component is counted as having gone into this production" freezes
on top of the record. On screen these rows are marked `(representative)` and do not
change the on-hand quantity.

## Shipment

A **shipment** is the record of goods that arrive in a single delivery. The supply
company brings ten items at once and there is a single delivery note in hand. Those ten
items stay in a single shipment record.

It can be entered two ways:

- **Single stock entry** — from a single item's row, for that item.
- **Bulk shipment** — from the Bulk Shipment Entry screen, ten items at once.

Every shipment gets a number starting with `SVK-`. All rows that come from the same
shipment carry **the same number** in reports; the only thing that connects the two
screens is this number.

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item model: single record type, main item / actual item separation, ledger
- [ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) terms in English, narration in Turkish
