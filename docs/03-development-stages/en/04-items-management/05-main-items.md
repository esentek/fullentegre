# Main Items

- **Date:** 2026-12-12
- **Screen:** Items Management › Items › Main Items
- **OpenSpec change:** `12-ana-kalem-icerigi` · `13-kalem-ekranlari`

## What it does

It answers a single question: **"how much is there in total in this group"**.

The question "which items do I have" does not belong on this page but on the Actual
Items page. The two stand apart because a main item is not something that is counted.

## List

At the top there is a seller selection and a search box. The search works with a part
of the main item name.

| Column | What it shows |
|---|---|
| **MAIN ITEM** | The name of the group. It is on the left and takes the growing space. |
| **ITEM COUNT** | The number of actual items under it. |
| **TOTAL** | The total of the items under it **in terms of the main item**. |
| — | `Update` and `Delete` buttons. |

The numbers are right-aligned, the name on the left. The user recognizes the row by its
name and compares the numbers side by side.

### What the TOTAL column says

This column is **not the balance total** of the items under it. The result of each
item's own `Total Quantity in Terms of the Main Item` formula is summed.

Example:

```
A4 Paper
├── Copy Master A4 Ream    5 reams × 100 sheets = 500 sheets
└── Navigator A4 Ream     10 reams × 250 sheets = 2500 sheets
                                    ───────────────────────
TOTAL                                          3000 sheets
```

If the balances were summed, `15 reams` would come out and that number says nothing:
one is a 100-sheet ream, the other a 250-sheet ream. When the formula results are
summed, a single number in a common denomination comes out.

If no formula has been set up on any of its items, the column appears **empty**, not
zero. "Zero of them" and "unknown" are not the same thing.

## + New Main Item

This button does not save the group on its own. It opens the `Add New Item` form with
the main item name box coming in empty.

The reason: a main item is not something that is counted. A group with no item in it
answers no question. The group is born together with its first actual item.

## Update — main item correction page

The `Update` on the row opens a separate page. At the top the name and type of the
group, below it the list of actual items bound to it.

| Field | What it does |
|---|---|
| **MAIN ITEM NAME** | Corrects the name of the group. |
| **PRODUCTION TYPE** | The **common** type of the ones under it. |

The type box requires attention. Type is not a field of the group itself but of the
item. What is shown here is the common type of the ones under it, and changing it means
changing **all of them at once**.

If the items are of different types, the box says `— mixed (do not touch) —` and
touches no one as long as it is not touched.

The list below carries these columns: `ACTUAL ITEM` · `STOCK CODE` · `BARCODE` ·
`UNIT` · `CURRENT STOCK` · `IN TERMS OF MAIN ITEM`. In the last column, if no formula
has been set up it says `no formula`.

## Deletion

`Delete` deletes the group, **it does not delete the items under it.** The items are
left without a group and the main item column appears empty in the Actual Items list.

Rows that use the group in their bill of materials are also dropped. The reason: once
the record it points to is gone, that row would mean "so much goes from some unknown
thing".

## Context and code

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `ItemGroup`, `Item` |
| Schema and tables | `catalog.item_groups`, `catalog.items`, `catalog.item_attributes`, `catalog.component_lines` |
| Mechanism | formula resolution · pagination |
| Desktop | `itemgrouppage` · `itemgroupdetailpage` |

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) a main item is not an item, it is a group
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command / query separation
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
