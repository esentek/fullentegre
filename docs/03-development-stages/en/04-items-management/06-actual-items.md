# Actual Items

- **Date:** 2026-12-12
- **Screen:** Items Management › Items › Actual Items
- **OpenSpec change:** `10-katalog-kalem-modeli` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

## What it does

It answers the question **"which items do I have, how many are there"**. This is where
the daily work starts: stock entry, stock issue and item correction all open from this
list.

## Filters

At the top there are five filters and they all work as they are typed.

| Filter | What it does |
|---|---|
| **SELLER** | Items belong to a seller; the list shows one seller's items. |
| **MAIN ITEM** | Shows only one group's contents. `All` is the default. |
| **SEARCH** | Searches in item name, stock code and barcode. |
| **TYPE** | Production component · Fulfillment consumable · Operating supply. |
| **Only items in the negative** | Items whose balance has dropped below zero. |

At the bottom there is pagination: `Per page: 20 / 50 / 100` and a counter of the form
`%2–%3 of %1 records · page %4 / %5`. The counter shows the filtered total, not the
whole list.

## Columns

| Column | What it shows |
|---|---|
| **MAIN ITEM** | The item's group. Empty if it has no group. |
| **ACTUAL ITEM NAME** | The item's name. Only this column takes the growing space. |
| **STOCK CODE** | The code this system produces. Unique within a seller. |
| **BARCODE** | The item's barcode. |
| **CURRENT QUANTITY** | On-hand quantity — the sum of movements. |
| **UNIT** | Piece, Kilogram, Meter… |
| **TYPE** | One of the three types. |
| **OPERATION** | `☰ Operations` menu. |

There is a reason only the name column takes the growing space: formerly the last
column stretched and the stock code and barcode were clipped as `A4100Lü1…`.

**A row with a negative balance appears flagged.** A negative balance is not an error,
it is the mark of an unentered inbound movement: goods arrived, the issue was written,
the receipt was not written. When the goods receipt document is written the mark goes
away on its own.

## Operations menu

At the end of the row there is a single `☰ Operations` button; when clicked, a
four-option menu opens.

| Option | Where it goes |
|---|---|
| **Update Item** | Item form — `07-update-item.md` |
| **Delete** | Delete confirmation |
| **Make Stock Entry** | Single-item entry page — `08-stock-in-and-out.md` |
| **Make Stock Issue** | Single-item issue page — same file |

Why a single menu: with four buttons side by side the row became unreadable and the
columns were clipped. The Operations menu reduces the row to a single button.

There is **no** row button leading to the Bulk Shipment Entry screen and deliberately
so: that screen is for the ten items that arrive in a single delivery, not for a single
item. It is reached from the menu.

## + New Item

The button above the list opens the `Add New Item` form. The seller selection comes
from the list, it is not asked again.

## Deletion

`Delete` passes through three barriers and the three are separate:

1. **If it has a movement**, confirmation is asked (`The history will be deleted
   too`). If confirmed, all of the item's movements go too. A confirmable barrier — the
   user may want to delete knowing the history will go.
2. **If it appears in another item's bill of materials**, it is refused. That row says
   what the parent item consumes; if the component is deleted, the bill of materials is
   left short. The screen says in which item it is used.
3. **If it is frozen as a component in a past production record**, it is refused. A
   barrier that does not lift even with the confirmation flag: what would go is
   **another** item's history. That record would start to mean "so much went from some
   unknown thing".

The item's **own** production records are not a barrier; they go together with the
item.

## Context and code

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `Item`, `ComponentLine`, `StockMovement` |
| Schema and tables | `catalog.items`, `catalog.item_groups`, `catalog.stock_movements`, `catalog.component_lines`, `catalog.production_records`, `catalog.production_components` |
| Mechanism | pagination · balance total from the ledger · delete barriers |
| Desktop | `itemlistpage` · `itemeditform` · `itemmovementpage` |

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) on-hand quantity is the sum of movements
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command / query separation
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership — the list gives only the owner seller's items
- [ADR-0038](../../../02-architecture/adr/en/0038-yetkilendirme-modeli.md) `panel.urun` permission
