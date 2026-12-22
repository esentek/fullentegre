# Update Item

- **Date:** 2026-12-12
- **Screen:** Actual Items › Operations › Update Item
- **OpenSpec change:** `12-ana-kalem-icerigi` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

## What it does

An actual item's entire definition stands here. The page has two tabs:

- **Basic Information** — what the item is
- **Movement History** — the item's ledger

The second tab appears only on an existing item. When a new item is being opened there
is no ledger, and no tab either.

## ACTUAL ITEM INFORMATION

The main section on the Basic Information tab. The fields stand in three groups.

### Identity

| Field | What is written |
|---|---|
| **Actual item name** | The long name the supplier gives. `Navigator A4 80 gr Ream`. |
| **Stock code** | The code this system produces. Unique within a seller. |
| **Barcode** | The item's barcode. |
| **Unit** | Piece, Kilogram, Ream… Locked if there is a movement. |

### Purchasing

| Field | What is written |
|---|---|
| **Supplier name** | Selected from the list; if not there, created at that moment with `Add new supplier`. |
| **Supplier brand** | The same way, from the list or in place. |
| **Supplier barcode** | The code written on the goods' box. It does not take the place of the stock code and barcode; uniqueness is not sought because the same good can arrive with a different barcode from each supplier. |
| **Unit cost** | The unit price paid when purchasing. |
| **Production cost** | The unit price paid when having it produced. Separate from the purchase price: you buy the same item ready-made one day, have it produced another. |
| **Purchase link** | The supplier's product page. |
| **VAT rate** | This item's rate. |

The values in these fields are the **last used** values. When a stock entry is made,
the entered supplier, brand, barcode, cost, link and VAT are also written onto the item
— so that the boxes do not come in empty on the next entry. These values do not tell
the history; the history is told by the movements, and each movement has frozen its own
values on top of it.

### Quantity and threshold

| Field | What is written |
|---|---|
| **Initial quantity / Current Quantity** | If the item's only movement is the opening, it is `Initial quantity` and is editable. If an entry/issue has been placed on top, it becomes `Current Quantity`. |
| **Low stock threshold** | The threshold that gives a warning when fallen below. |
| **Description** | A free note. |

## What happens when you touch the on-hand quantity box

When the number in the box is changed and saved, the system **asks what you mean**.
There are two separate jobs and the two write to the ledger differently:

```
On-hand quantity changed
76  →  30 Piece

What does this change mean?

┌──────────────────────────┐  ┌──────────────────────┐
│  Correct Previous Entry  │  │  Enter New Count     │
└──────────────────────────┘  └──────────────────────┘
 "I wrote it wrong, it was    "I counted, it came to
  30 not 76"                    30"
 The quantity of the last     The difference is written
 entry is corrected, no new   to the movement history as
 row is added to the          a Count Adjustment; past
 movement history.            rows do not change.
```

Why it is asked: the two cases look the same on screen but are entirely different in the
ledger. If the system decided on its own, in one of them the ledger would be wrong. The
question appears on every change, no guess is made.

## Item attributes

The item's freely defined fields. Added with `+ Add Item Attribute Value`.

Every attribute carries a **name** and a **value**. The name is free: `color`,
`weight`, `length`, `micron`, `lot`, `expiry`, `size`, `A4 Paper Count`. No attribute
name is written in the code.

The value has three types:

| Value type | What it means |
|---|---|
| **Text** | Plain text. `blue`, `size L`. |
| **Number** | A numeric value. Can be selected as a bill of materials measure. |
| **System variable** | An attribute whose value is **computed** from other values. It carries a formula. |

Why a free field: this system does not belong to a single sector. The bag seller has
their `micron`, the textile seller their `size`, the food seller their `expiry`.
Opening all of them as columns is not possible.

### System variable and formula builder

When a system variable is selected a `Enter Formula` button appears and the formula
builder window opens.

The formula is **not written, it is built**: the user selects the variable from a list,
selects the operation from a button, opens and closes the parenthesis from a button.
This is why there is no syntax error, no misspelled variable name, and no mini-language
to learn.

What can be used in the formula:

- **Constant number** — `0.25`
- **A field of the form** — `Initial Quantity`, `VAT Rate`
- **A numeric attribute of the same item** — `A4 Paper Count`
- **A value of another item** — to say "a quarter of an A4 paper goes into this bag",
  the value of the A4 item needs to be read
- **The total of a main item**
- **The four operations and percentage**

Another item's value is stored **by identity**, the number is not copied. When that
item's quantity changes, the formula result changes on its own. If the user had copied
the number by hand, they would fall into error on every change.

## Item bill of materials

The rows that say what the item is made of. Added with `+ Add Component`.

In the component picker the items stand **grouped under their main items**. Both a whole
main item and a single actual item can be selected. Each row in the list shows its
`CURRENT STOCK`; the decision of which item to put on the document row is made by
looking at that.

A bill of materials row consists of three things:

```
┌──────────────────┬───────────┬──────┬──────────────────────────┐
│ A4 Paper         │ × times   │ 0.25 │ In Terms of              │
│ (component)      │ (op)      │(num) │ Main Item (measure)      │
└──────────────────┴───────────┴──────┴──────────────────────────┘
→ "to produce 1 piece, 0.25 sheet of A4 Paper"
```

The **operation** has five options: `× times`, `÷ divide`, `+ plus`, `− minus`, `%
percent`. The normal case is times; divide is used in situations like "420 kilos give
18,000 pieces".

The **measure** says what the number is the number of:

| Measure | Example |
|---|---|
| **The item's own unit (Kilogram)** | `0.30 kg` of bobbin |
| **Total in Terms of the Main Item** | `0.25 sheet` — not reams |
| **An attribute like `A4 Paper Count`** | in terms of that attribute |

The measure list comes from the server and is filled from the **item's own data**. No
measure name is written in the code.

If the component is a **main item**, the measure list shows only the attributes present
in all of the items under it. The reason: which one under the group will be consumed
becomes clear at production time via FIFO. If an attribute present in only one of them
is selected, when the other item's turn comes the measure cannot be read and production
fails.

The default measure is by the row's type: a main item row `Total in Terms of the Main
Item`, an actual item row `The item's own unit`.

Next to the row the component's quantity **in its own ledger** is also shown:
`In its own ledger: 597 Kilogram`. So that the two numbers are not confused when the
measure in the bill of materials is different.

## Total Quantity in Terms of the Main Item

This is a special **system variable** of the item. Its name is fixed:
`Total in Terms of the Main Item`.

What it does: it converts the item's quantity in its own unit to the common
denomination of its main item.

```
Copy Master A4 Ream      5 reams
  A4 Count attribute   100 (sheets/ream)

  Total in Terms of the Main Item = Initial Quantity × A4 Count
                                  = 5 × 100
                                  = 500 sheets
```

It is read in three places:

1. The `TOTAL` column of the **Main Items** page — the formula results of the items
   under it are summed.
2. As a **bill of materials measure** — this is the denomination needed to say
   `0.25 sheet`.
3. In the **component picker** and **production detail** windows — comparison in the
   common denomination.

If no formula has been set up the value is **empty**, not zero. A single item's faulty
formula does not bring down the whole screen; only that row's value stays empty.

## Movement History tab

The item's ledger. There are two direction tabs: **Opening and Inbound** · **Outbound**.
The two stand apart because when they mixed in the same table it could not be read which
row increased the balance.

Columns: `Movement` · `Item name` · `Stock code` · `Barcode` · `Unit` · `Quantity` ·
`Supplier brand` · `VAT rate` · `Date` · `Detail` · `Operations`.

Each row has three buttons:

| Button | What it does |
|---|---|
| **Detail** | Opens the movement's frozen information in a window: that day's supplier, brand, price, VAT. The item's current values stand in a separate section, apart from the frozen ones. |
| **Edit** | Writes the reversing movement **and** the correct one together. Means "there should have been a movement but it was entered wrong". |
| **Undo** | Writes only the reversing movement. Means "the movement should never have happened". |

On the opening row there is no `Undo`: the opening is the ledger's starting point, it
cannot be undone and cannot be corrected. Its correction is made from the quantity box
on the Basic Information tab.

### Show undone

There is a box and its **default is off**. The reason: a correction makes three rows —
the actual movement, its reverse, and the correct one. In daily work the user wants to
see only the living movement.

Closed rows are not deleted, only hidden. The balance calculation also does not change:
a closed movement and its reverse zero each other out.

### (representative) rows

Production consumption rows are marked `(representative)`. These rows are written to the
ledger but **do not reduce the on-hand quantity**.

Why they exist: the answer to the question "how much is this item counted as having been
used in what we produced". The `Representative Quantity from Production` button next to
the box opens the detail of this — how much was counted as having gone into the
production of which item, and how much is representatively left afterward.

## Context and code

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (supplier and brand, via gateway) |
| Aggregate | `Item`, `ComponentLine`, `StockMovement`, `ProductionRecord` |
| Value object | `Quantity`, `Money`, `ComponentBasis`, `Attribute`, `Token` |
| Schema and tables | `catalog.items`, `catalog.item_attributes`, `catalog.component_lines`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components` |
| Mechanism | formula resolution · frozen fields · reversing movement · count adjustment · bill of materials measure |
| Desktop | `itemeditform` · `itemrowform` · `formulabuilder` · `componentpickerdialog` · `movementdetaildialog` · `representativeusedialog` · `dialogs` |

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item model, ledger, bill of materials
- [ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) command / query separation
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership
- [ADR-0025](../../../02-architecture/adr/en/0025-dogrulama.md) validation in one place
- [ADR-0012](../../../02-architecture/adr/en/0012-gateway.md) supplier and brand list via gateway
- [ADR-0005](../../../02-architecture/adr/en/0005-katmanlar.md) formula resolution inside `domain/`, no third party
