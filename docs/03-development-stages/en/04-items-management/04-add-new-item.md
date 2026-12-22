# Add New Item

- **Date:** 2026-12-12
- **Screen:** Items Management › Add New Item
- **OpenSpec change:** `10-katalog-kalem-modeli` · `12-ana-kalem-icerigi` · `13-kalem-ekranlari`

## What it does

Opens the definition of something that enters the warehouse. Quantity is not entered
here — here the question "what is this" is answered.

The screen is a **window**, not a page: it can be reopened from within itself. While
defining the bag you open the bobbin, while defining the bobbin you open the granule.
A path bar stands at the top (`A4 Paper › Navigator A4 Ream`) and when an inner window
is cancelled what you wrote in the form above is not lost.

## Three sections

The form passes through three sections from top to bottom.

### 1 · BASIC INFORMATION — main item

Here the **group** is defined, not the counted item.

| Field | What is written |
|---|---|
| **Main Item Name** | Whatever you call the thing you hold in the shop. `A4 Paper`, `35cm Bag Bobbin`. |
| **Type** | Production component · Fulfillment consumable · Operating supply. Three radio buttons and each one's explanation beside it. |

As the main item name is typed, **matching names are suggested**. If there is a group
by that name, the new item goes under it; if not, the group is created at the moment of
saving. There is no separate "add group" screen and deliberately so: a main item is not
something that is counted, saving it on its own would be meaningless.

Why type is here: type is a field of the item, but the items under a group are normally
of the same type. Here it is selected once and carries over to the rows beneath it.

### 2 · MAIN ITEM CONTENT — actual items

The counted items under the group stand here row by row.

When `+ Add Actual Item` is pressed, a **form** opens in place of the row — no window
opens, the page does not change. The reason: the user has written the main item's name
and type. If a window opened, that information would become invisible and the user
could not see on screen what they are adding an item into.

This form is described in detail in the `07-update-item.md` file; the same form
works both here and on the item update screen.

The box shows two levels at once and the two are subject to separate rules:

- **First level** (this group's own actual items) — editable. `Update` opens the same
  form below the row.
- **Lower levels** (the items in those items' bills of materials) — read-only. Editing
  from here would mean changing another item's bill of materials, and that item may be
  used in other products too. The `›` at the end of the row opens that item's own
  screen; the correction is made there.

### 3 · ACTUAL ITEM INFORMATION

This section appears **only when an existing item is being corrected**. It does not
appear when opening a new item, because there is not yet an actual item to correct.

Its content is identical to the row form in the second section. It has its own `Update
Item` and `Cancel` buttons and both are wired to the page's own save action — there are
not two separate save paths on the same screen, there are two doors to one job.

## Saving

Required fields: main item name, type, actual item name, stock code, unit.

If a field is missing, `Save` does not work and the missing field is flagged. When the
field is filled, the mark goes away on its own.

**The stock code is unique within a seller.** If the same code is entered a second
time, the record is refused. Uniqueness is not sought on barcode and supplier barcode:
the same good can arrive with a different barcode from each supplier.

## Initial quantity

The actual item form has an `Initial quantity` box. This box is not a field of the
item: if it is filled, an **opening movement** is written at the moment of saving and
the on-hand quantity becomes equal to that value.

If the box is left empty, no movement arises and the on-hand quantity appears as zero.

If the item has a movement other than the opening, the box is **locked** and now shows
the on-hand quantity. The reason: that number is no longer the opening's number but the
sum of all movements. If it were written into the opening row, the ledger would
silently become corrupt. While locked, the correction is made with `Edit` in the
movement history.

## An ⓘ next to every field

Next to the label of every field there is an `ⓘ` icon, and hovering over it shows an
explanation. The explanations teach the model:

- Why the unit cannot be changed while there is a movement
- Why initial quantity is not a field of the item
- Why the supplier barcode does not take the place of the stock code

## Context and code

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (supplier list, via gateway) |
| Aggregate | `Item`, `ItemGroup`, `ComponentLine` |
| Value object | `Quantity`, `Money`, `ItemType` |
| Schema and tables | `catalog.items`, `catalog.item_groups`, `catalog.item_attributes`, `catalog.component_lines`, `catalog.units`, `catalog.brands` |
| Desktop | `itemeditform` · `itemcontentbox` · `itemrowform` · `componentpickerdialog` · `formulabuilder` |

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item model, main item / actual item
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command / query separation
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
- [ADR-0025](../../../02-architecture/adr/en/0025-dogrulama.md) validation via `pkg/httpserver.Serve[I,O]`
- [ADR-0012](../../../02-architecture/adr/en/0012-gateway.md) supplier list via gateway
