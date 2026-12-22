# ADR-0046 — A category mapping can depend on the value of an attribute

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision maker:** Software developer
- **Decision type:** architectural
- **Changed clauses:** None. Extends [ADR-0044](0044-kategori-kaynagi.md) §7
  (the mapping being loaded data); drops none of its clauses.
  All four clauses of
  [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md) remain in force.
- **Related:** [ADR-0044](0044-kategori-kaynagi.md), [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md), [ADR-0016](0016-veritabani.md), [ADR-0036](0036-guvenlik-tabani.md), [ADR-0037](0037-kod-ve-belge-dili.md)

## Context

### How a category is chosen when adding a product

When a product is published to marketplaces through the system, category
selection normally runs like this: first the system category is chosen, then
each marketplace's category is chosen separately. The Trendyol category is
chosen, the Hepsiburada category is chosen, the n11 category is chosen, the
Pazarama category is chosen. Each one's leaf category is found by hand, one by
one.

Classic applications have a smarter solution: first the system category is
chosen, then the artificial intelligence in the background picks the
marketplace category that best fits that system category.

The method used here differs from both. Every Trendyol category has been taken
as the base category, and each marketplace's leaf category corresponding to
Trendyol has been designed in advance. This mapping was built in a system used
earlier; its data was carried over here. The user only selects the leaf
category from the Trendyol tree, and the other marketplaces' categories come
from the mapping ([ADR-0044](0044-kategori-kaynagi.md) §1).

### The mapping is not always one-to-one

The carried-over data covers all 3361 leaf categories. But not all of these
categories have a **single** target counterpart for the source leaf category.

In some categories the target marketplace splits what the source holds in a
single category into more than one category, according to the value of an
attribute. In the source tree "Hat" is a single leaf category; in the target
marketplace there are two separate leaf categories, "Men's Hat" and "Women's
Hat". Which one is correct depends on the product's Gender attribute.

This situation appears in 144 leaf categories and is driven by fifteen distinct
attributes: Gender, Form, Inner Material, Height, Size, Glove Type, Film Style,
Guitar Type, Paper Size, Capacity, Helmet Type, Weight, Season, Coat Type,
Bicycle Type.

There are three distinct sub-cases:

1. **The attribute value determines the target.** If the value is known, the
   correct leaf category is certain. 128 categories are like this.
2. **There is no counterpart in the target marketplace.** The source offers the
   "Unisex" value, the target marketplace holds no unisex leaf category. There
   is no correct answer here; the choice has to be left to the user.
3. **The source does not offer the distinction at all.** The target marketplace
   splits, but the source does not hold that information as an attribute.
   Example: the target marketplace splits a puzzle by piece count, but the
   source has no piece-count attribute. Eight categories are like this, and for
   each the person who built the mapping wrote a free-text warning.

### What the current table cannot hold

The key of the `catalog.category_mappings` table is
`(source marketplace, source category, target marketplace)`. This key gives a
source leaf category a **single** row per target marketplace. None of the three
situations above fits this key:

- Conditional mappings cannot be written, because there is no room for the
  attribute and value.
- The resolution state cannot be written, because there is no state field. A row
  with no target cannot be distinguished from a row whose target is certain.
- The warning text cannot be written.

When the data was loaded, these three groups were left out. There is one more
group that was not left out but is dangerous: the fifteen categories that have a
conditional rule but a single row in the source data. These entered the table
with their **default** values; because their rules could not be entered, the
system does not know that row is a default and cannot say it should change
according to the attribute. A listing being opened in the wrong category happens
silently on these rows.

## Decision

### 1 · A mapping can depend on the value of an attribute

The key of the mapping becomes
`(source marketplace, source category, target marketplace, attribute, attribute value)`.
The attribute and value fields may be left empty; a row that is empty is an
unconditional mapping.

The attribute identifier is the source marketplace's own attribute identifier,
not a name we made up. The value identifier is likewise the source's own value
identifier. No translation is done: the product form already works with those
identifiers, and inserting one more mapping in between would be a second source
of error.

### 2 · In a category that has a conditional rule, the unconditional row is only a default

A source leaf category can have both an unconditional row and conditional rows.
In that case the unconditional row counts as the **default**, not as a certain
answer.

When the attribute value is known, the conditional row wins. If the value is not
known, the default is shown and which attribute needs to be filled in is
written.

Distinguishing the default from a certain answer is the real reason for this
ADR. If they are not distinguished, the system shows the wrong category as if it
were right, and the error stays invisible until a listing is opened.

### 3 · Every mapping row carries a resolution state

The state is one of four values:

| State | Meaning |
|---|---|
| `resolved` | The target leaf category is certain |
| `default` | The target is a default; may change once the attribute is filled in |
| `unavailable` | There is no counterpart for this value in the target marketplace |
| `manual` | The target cannot be determined, the user will choose |

The target category of `unavailable` and `manual` rows may be empty. An empty
target does not mean "no mapping", it means "it is known that there is no
answer"; the two appear differently on screen.

### 4 · A leaf category can carry a free-text warning

One warning text is kept per source leaf category. The warning does not change
the mapping, it is written alongside it.

This text cannot be computed; it is information written by the person who built
the mapping and cannot be derived from anywhere else. In a category that has a
warning, the screen shows the warning even if the mapping is `resolved`.

### 5 · The mapping is not finalized until the attribute value arrives

If a category with a conditional mapping is selected when the product is being
saved, and the required attribute value has not arrived, the mapping is not
finalized. In that case the product record is not rejected; the mapping is
stored with the `default` state and the screen writes which attribute is
expected.

Rejecting would be the opposite of the
[ADR-0044](0044-kategori-kaynagi.md) §9 rule "if the source cannot be reached,
the product is not left without a category": there the problem is at the source,
here what is missing is a field the user has not yet entered. Instead of keeping
the user from saving the product, what is missing is stated.

### 6 · The migration sets up an empty table, the data comes from a file

The schema step only sets up the table and its columns. The mapping itself, the
resolution states and the warning texts do not sit inside the schema step; they
are loaded from a file as setup data ([ADR-0044](0044-kategori-kaynagi.md) §7).

The file format is defined in `modules/catalog/seed/README.md`. Loading is
repeatable: loading the same file a second time does not duplicate records.

## Why not the others

### Putting the conditional mapping in a separate table

In the source system the mapping and the conditional rule were in two separate
tables. Here they were combined into a single table because the two answer the
same question: "what is the counterpart of this source category in this
marketplace". With two tables, every query would have to join the two tables,
and the rule for which one wins would be buried inside the query too.

In a single table, the empty attribute field already separates the unconditional
row, and the ordering rule is a single line: first the row holding the value,
otherwise the unconditional row.

### Opening a column specific to Gender

Gender drives most of the situations, so opening a column called `gender` comes
to mind. It was not opened: the data carries fifteen distinct attributes and
Gender is only one of them. A Gender-specific column would either leave the
remaining fourteen attributes out, or require opening a new column for each of
them.

### Making the user write by hand which target category to use for the product

If the user chose the leaf category for each marketplace himself, conditional
mapping would not be needed at all. This is the first method described in this
ADR's opening context, and the method already abandoned: searching for a leaf
category in four separate trees for four marketplaces turns adding a product into
a job done by hand, one by one.

### Leaving the 136 missing categories empty

Leaving the categories whose mapping cannot be written empty would work without
changing the table. It was not left so, because these categories concentrate in
the clothing and footwear branches — that is, where the most listings are
opened. Leaving them empty would mean not using data that does have a mapping.

### Showing the default as if it were a certain answer

Fifteen categories already sit in the table with their default values, and the
system does not know they are defaults. Leaving it that way was the cheapest
path. It was not left so, because a silent wrong is worse than a visible gap: the
user sees the missing category on screen and selects it by hand, but cannot see
the wrong category.
