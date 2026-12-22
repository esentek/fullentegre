# ADR-0041 — Catalog item model and nine contexts

- **Status:** Accepted
- **Date:** 2026-12-06
- **Decision-maker:** Software developer and Claude
- **Decision type:** business requirement
- **Changed clause:** Item type list and the type of the sold finished good →
  [ADR-0042](0042-al-sat-kalem-turu.md). The "Three values" table below rose to
  four values (the fourth being **resale good**) and the sentence "The sold
  finished good is also a production component in Catalog" fell. **The rest of
  this ADR's decisions — single record type, the type being a cost class,
  sellability arising from the listing, nine contexts, the on-hand quantity being
  summed from movements, no type field placed on the item — are in force.**
- **Changed clause:** The falling of the `Product` code name →
  [ADR-0043](0043-urun-kaydi.md). The finding below that "product means an item
  that has had a listing opened — not a separate record" fell: the product is now
  a separate record in Catalog. **The falling of `StockItem` and not placing a
  "product / raw material" type field on the item are in force**; sellability
  still does not arise from a field of the item.
- **Related:** [ADR-0002](0002-moduler-monolit.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0020](0020-urun-ve-ilan-gecmisi.md), [ADR-0037](0037-kod-ve-belge-dili.md), [03-bounded-contexts](../../../01-domain-design/en/03-bounded-contexts/03-bounded-contexts.md)

## Context

[ADR-0002](0002-moduler-monolit.md) counts ten bounded contexts and `Stok` is one
of them. That list comes from the
[03-bounded-contexts](../../../01-domain-design/en/03-bounded-contexts/03-bounded-contexts.md)
step; there, `Üretim` had been taken into `Stok` with the fifth criterion
(changing together).

The open question is the boundary between `Katalog` and `Stok`. It needs to be
answered now, because the next job is the Catalog module and the location of the
boundary must be clear before the first table is written.

The boundary falls, in its current form, like this: the **entire description** of
a thing is in Catalog — its name, code, unit, bill of materials — but **how many
there are** of that thing is in another context. A single record gets two owners.

Because [ADR-0016](0016-veritabani.md) forbids a `SELECT` to another schema, its
cost is concrete: every screen that adds an item writes to two contexts, every
screen that shows an item makes an [ADR-0012](0012-gateway.md) gateway call.

When we ask the five criteria of this boundary:

| Criterion | Answer |
|---|---|
| Language | same — the thing counted is the very thing described |
| Responsibility | both are ours; it goes outside only in goods procurement and subcontracting |
| Owner of the data | both are in our record |
| Business rule | in both, we set the rule |
| Changing together | **yes** — when an item is opened its stock is born, when the bill of materials changes its consumption changes |

Four criteria do not require splitting, the fifth requires merging. This is the
same reasoning as `Üretim` entering `Stok`.

The second context comes from the business itself. The company makes bags today,
yesterday it made something else, tomorrow it will make something else. The reel
that is raw material today is a product in the bag-maker's hands. For this reason,
the model keeping "raw material" and "finished good" as separate record types
would be fixating on today's line of business.

## Decision

### 1 · Nine contexts

`Stok` is not a separate context. It is inside `Katalog`. `Üretim` too —
03-bounded-contexts had taken it into `Stok`, and `Stok` enters here.

```
  Hesap baglantilari · Katalog · Listeleme · Siparis · Kargo
  Stoksuz tedarik · Is ortaklari · Faturalandirma · Kimlik
```

The `inventory` schema is not opened. Catalog's schema is `catalog`.

### 2 · Item (`Item`) — single record type

Everything that enters the shop is an **item**: the sold good, the material going
into production, the shipping bag, the machine's cutting blade. All are records of
the same type.

The item **has no** field for "is it raw material or finished good." The reason is
above: the distinction changes by sector and turns over time. If the same record
goes back and forth between two types, history is broken.

An item has four parts:

```
  ITEM     name · stock code (unique) · unit · type
    |
    +-- ATTRIBUTES     key : value          (information that consumes nothing)
    +-- COMPONENT LINE  which item, how much, in which unit
    +-- MOVEMENT        receipt · issue · scrap · count difference
```

The `Product` code name falls; `Item` takes its place. `StockItem` also falls —
they were describing the same thing with two names.

### 3 · Type: where the cost lands

The type does not say **what** the item is. It says **where the cost lands** when
it is consumed. Three values:

| Type | What it means | Example |
|---|---|---|
| production component | goes into the product | reel, fabric, granule, button |
| fulfillment consumable | consumed while preparing the order, not inside the product | shipping box, tape, label |
| operating supply | makes production possible, goes into no product | cutting blade, mold, machine oil |

The distinguishing question is single: **does it go into the product.** The blade
does not go into the bag, the reel does.

The sold finished good is also a production component in Catalog. A thing being
for sale arises not from its item but from a **listing being opened** on a channel;
the listing is `Listeleme`'s job. An item that has no listing is a thing sitting
in the shop — a sample, a blade, a reel.

### 4 · Unit: the unit you consume, a single one

Stock is kept in a **single unit**. There is no second stock unit.

The rule: **the unit you can fully measure at every issue.** If you spend the reel
by the kilogram, the unit is kilogram; if you sell the bag by the piece, the unit
is piece.

A special unit is opened when the unit you consume differs from the unit you buy:

```
  perfume    bought: bottle      consumed: spray
             unit: spray · receipt: 1 bottle = 2000 sprays
```

The item's other measures are not lost, they stand as an **attribute**
(`grammage: 21 gr`). The amount it eats from another item, on the other hand, is
not an attribute but a component line.

### 5 · Component line: what, how much, in which unit

Each line is one item, one quantity, one unit. The quantity can be fractional, so
for "a quarter A4" no separate unit is opened: `0.25 piece A4`.

Recursive and with no depth limit. Because the same component can go into many
items, the structure is not a tree but a **directed acyclic graph** (DAG). The
only prohibition: an item cannot indirectly contain itself.

The direction of the calculation matters:

```
  wrong direction:  1 reel  -->  ? bags      every reel is different, no answer
  right direction:  1 bag   -->  0.021 kg    measurable, fixed
```

"How many bags come out of a reel" is not an entered number but an analysis
question calculated afterward from the movements.

### 6 · Attribute: information that consumes nothing

Key : value pairs, free. No fixed list; added according to the item. One without a
value can also be written.

```
  capacity  : 500 baby diapers
  grammage  : 21 gr
  folding   : 52
  scented   : (valueless)
```

The distinguishing rule — every new detail settles with this question:

```
  Does something get consumed?
     yes  -->  component line or movement
     no   -->  attribute
```

### 7 · Movement: on-hand quantity is the sum of movements

The on-hand quantity is not a number written by hand but the sum of movements.

Packaging, brand, date, supplier are information **not of the item but of the
movement.** For this reason "every reel is a different weight" and "an A4 ream is
sometimes 100, sometimes 250 sheets" is not a modeling problem:

| Item | Unit | Receipt line |
|---|---|---|
| reel | kg | 7 reels, 138.4 kg total |
| A4 paper | piece | 5 reams × 100 = 500 pieces |
| A4 paper | piece | 2 reams × 250 = 500 pieces |

"Ream" and "reel" are not separate items but the multiplier on the receipt line.

Where the cost lands is also said by the movement, not the item: if it is tied to
a production record, to the product; if tied to a package, to the order; if tied
to a machine, to the machine. The same tape can both assemble the product and
close the box; the item is not defined twice, two separate movements are written.

### 8 · Production: the operating of component lines

"I made 50 pieces" gives rise to a single **production record**: the components
drop, the produced item increases.

The production record **keeps a copy of that day's bill of materials.** Even if
the bill of materials changes six months later, the old records keep showing what
was actually consumed that day. This is the same pattern as `orders.orders`
keeping a customer snapshot.

The bill-of-materials quantity can start as an estimate. Once data accumulates,
the truth is derived from the movements:

```
  reel entered in a month     420 kg
  bags produced in a month    18,000 pieces
  actual consumption          0.0233 kg
```

The bill of materials is corrected, history is not broken — the copy stands.

### 9 · Separation seams

Catalog is a large context. In case `Üretim` later wants to separate, four seams
are preserved from the start:

1. **Production record** in its own table, together with the bill-of-materials copy.
2. **Movement** in its own table and carrying its reason (production · order ·
   machine · count).
3. **Component line** in a table separate from the item.
4. **The item table carries no field about sales** — price, channel, listing
   status are in `Listeleme`.

The separation threshold is measured by a single question: **has an intermediate
state arisen that the software must remember.**

Subcontracting today is a process in the world, a moment in the record: the goods
go out, come back processed, with nothing remembered in between. The day the
question "how many reels are currently at the worker's" has to be answered, an
intermediate state arises and `Üretim` demands its own boundary.

## Why not the alternatives

### Let `Stok` stay a separate context

The cost: an item's description in one context, its count in another. The screen
that adds an item writes to two contexts, the screen that shows an item calls a
gateway ([ADR-0016](0016-veritabani.md)'s prohibition of `SELECT` to another
schema). In return nothing is gained — the language of both sides is the same,
the data is ours, the rule is ours.

### A "product / raw material" type field on the item

The cost: the distinction changes by sector and turns over time. If the same
record passes between two types, history is broken. Sellability already arises
from the listing, not from the type.

### Two stock units (both kilo and meter)

The cost: two balances. One is measured, one is calculated from a ratio; because
the ratio is not fixed (the reel's thickness changes) the calculated balance lies
over time. The other measure stands as an attribute, not as a balance.

### `Üretim` as a separate context already

The cost: every step of production would have to write to Catalog — a gateway
([ADR-0012](0012-gateway.md)) or an event ([ADR-0013](0013-event-bus.md)). Today
there is no intermediate state to remember; there is nothing for the boundary to
protect, and there is a cost.

## Consequences

**Upside**

- An item is a single record, a single schema, a single screen.
- A new sector does not require a new record type. Fabric is kept by the meter,
  granule by the kilogram, perfume by the spray; what changes is the unit and the
  attribute names, not the structure.
- "How many bags come out of a reel" turns into an analysis question calculated
  afterward; it stops being a number that has to be entered.
- No separate concept has to be opened for a machine part, a sample, a consumable;
  the type and the absence of a listing describe all of them.

**Cost**

- `Katalog` is a wide context: item, attribute, component line, movement and
  production record are inside the same boundary.
- If production gets serious, the separation work is left to the future. The four
  seams are the insurance for this but they are not free.
- One clause of each of four ADRs falls: [ADR-0002](0002-moduler-monolit.md)
  (context count), [ADR-0016](0016-veritabani.md) (`inventory` schema),
  [ADR-0020](0020-urun-ve-ilan-gecmisi.md) (`catalog.product_history` name),
  [ADR-0037](0037-kod-ve-belge-dili.md) (term table).

**Left to the code**

- **Variant.** `varyant` / `Variant` stands in the glossary but its relationship
  to the item model has not been decided: is it a variant of the same item, or a
  separate item with a separate stock code. Both usages appear in the business. It
  will be decided while the Catalog module is written.
- The scale of the fractional quantity. The old schema uses `numeric(14,3)`;
  whether it is sufficient will be verified.
- Where the component cycle (an item indirectly containing itself) will be
  checked: the domain or the database.
- Whether the movement's reason field will be a fixed list or an open list.
