# ADR-0042 — Resale item type

- **Status:** Accepted
- **Date:** 2026-12-12
- **Decision-maker:** Software developer and Claude
- **Decision type:** business requirement
- **Related:** [ADR-0041](0041-katalog-kalem-modeli.md), [ADR-0037](0037-kod-ve-belge-dili.md), [05-glossary](../../../01-domain-design/en/05-glossary/05-glossary.md)

## Context

[ADR-0041](0041-katalog-kalem-modeli.md) defined the item type with three values:
production component, fulfillment consumable, operating supply. The question the
type answers is not "what is the item" but **where the cost lands when it is
consumed.**

The same ADR also placed a good bought ready and sold directly into this list as
follows: "The sold finished good is also a production component in Catalog." Its
justification was correct — a thing being for sale arises not from its item but
from a listing being opened on a channel.

In practice it did not hold. Two concrete problems arose:

**1 · The cost question stays unanswered.** The reel's cost lands on top of the
product; the baby diaper's cost is directly the cost of the sold good. When both
say "production component," the type no longer says anything. The type's only job
was to answer this question.

**2 · The list cannot be read.** On the main Items page the reel, granule, baby
diaper and wet wipe stand side by side saying "production component." The user
cannot use the type filter at all.

On top of this, a new fact emerged on the business side: a good bought ready does
**not have to be sold directly.** It is possible to combine the baby diaper with
the wet wipe and sell it as a single product. That is, the resale good can at the
same time be a component of another product, and this shows that splitting it into
"component pool / resale pool" is wrong.

## Decision

### 1 · The type carries four values

| Type | Where the cost lands | Example |
|---|---|---|
| production component | on top of the product | reel, fabric, granule, button |
| **resale good** | **on the cost of the directly sold good** | baby diaper, wet wipe, soap |
| fulfillment consumable | on top of the order | shipping box, tape, label |
| operating supply | on top of the business | cutting blade, mold, machine oil |

This is the order on the screen. The code name is `resale_good`.

### 2 · The type restricts no other field

The resale good can have a bill of materials too. Sticking a label on an incoming
good, tying a string, or combining two goods, is a bill-of-materials line. No
screen box is hidden by type.

The reverse also holds: the production component may have no bill of materials at
all. A reel bought from outside has no bill of materials but goes into the
product.

### 3 · "Does it have a bill of materials" and "what is its type" are two separate questions

The presence of a bill of materials says whether the item **is produced.** The
type says **where the cost lands.** One does not determine the other.

For this reason the phrase "resale item" in `catalog/item-composition` was written
as "item with no bill of materials": the same word was describing two separate
things.

### 4 · A single item pool

Everything that enters the shop is an item and stands in a single pool. A good
bought ready does not go off into a separate pool. The four types stand in the
same list, on the same page; the type is only a filter, it does not divide the
pool.

### 5 · Existing records are not migrated

The migration changes no row's type. Resale goods that appear today as production
components stay that way; the user corrects them by hand.

## Why not the alternatives

### The name "merchandise"

The term of Turkey's uniform chart of accounts (153 Merchandise) and the most
correct from an accounting standpoint. Eliminated because the person reading the
screen is a warehouse worker, not an accountant. The other three types end in
"component"; an accounting term entering among them makes the list inconsistent
and has no equivalent in the user's daily language.

### Removing the type entirely instead of adding a fourth type

The type is the only answer to the question "where does the cost land." If
removed, the answer stands nowhere and product cost and business expense get mixed
into the same pool. Also, three types are used today and removing them would leave
the existing data meaningless.

### Turning the type into "capability flags" (purchasable · sellable · producible)

There is such a pattern in the ERP tradition and the same item can have multiple
capabilities. Eliminated because in this system the type is not a capability but a
**cost class** and an item's cost lands in a single place. When three flags are
turned on, where the cost lands still stays uncertain — the real question stays
unanswered, and three fields are added on top.

### Writing sellability into the type

ADR-0041 rejected this and that rejection **is in force.** The resale good does
not say "sellable," it says "its cost lands directly on the cost of the sold
good." Sellability continues to arise not from the item but from a listing being
opened on a channel.

### Automatically migrating the type of existing items

The rule "let the item with no bill of materials be resale" is wrong: a reel
bought from outside has no bill of materials but goes into the product. A guess
produces a cost classification the user never wanted and, to undo it, you have to
walk through by hand — the same work as correcting by hand, plus wrong data on top.

## Consequences

**Upside**

- The type again answers a single question and its answer separates into four
  values.
- A good bought ready and a part that goes into the product separate in the list;
  the type filter is useful.
- The single item pool is preserved. The resale good can be a component of another
  product; the obstacle of a two-pool design is removed.
- The product definition work can now be opened: the product record can read which
  of the four types it rests on.

**Cost**

- Existing data is not migrated. The cost of this decision will be paid later:
  today there was no item thought of as resale in the system, so no row came up to
  migrate. Items opened with the wrong type AFTER the fourth type was added have
  to be corrected by hand.
- Four radio buttons lengthen the item form. The explanations are not removed: if
  the distinguishing question is not written on the screen, the user guesses.
- The "resale good" type and the "item with no bill of materials" are two separate
  things and their names are close to each other. The distinction has to be
  written clearly in the spec and in the screen hint.

**Left to the code**

- The meaning of the item-group type filter was set up as "having at least one
  item of that type under it." If the user later wants the "all of them are of
  that type" behavior, a second mode is added to the filter.

## Clauses falling from ADR-0041

**Falling**

- The type list being **three values** → four values.
- "The sold finished good is also a **production component** in Catalog" → a
  resale good.

**Remaining in force**

- The item is a single record type; no "raw material / finished good" distinction.
- The type says not what the item is but where the cost lands.
- Sellability arises not from the item but from a listing being opened on a
  channel; the listing is `Listeleme`'s job.
- Nine contexts; `Stok` and `Üretim` are inside Catalog.
- The on-hand quantity is not stored, it is read from the sum of movements.
- The decision not to place a "product / raw material" **type field** on the item.
