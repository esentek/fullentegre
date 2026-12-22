# ADR-0052 — The variant identity is preserved on save

- **Status:** Accepted
- **Date:** 2026-12-14
- **Decision maker:** Software developer
- **Decision type:** technical
- **Changed clause:** None. This ADR closes the root of a data-loss bug and
  sits on top of the decisions of [ADR-0049](0049-kalem-bagi-varyantta.md) and
  [ADR-0051](0051-tekillik-kurallari.md).
- **Related:** [ADR-0049](0049-kalem-bagi-varyantta.md),
  [ADR-0051](0051-tekillik-kurallari.md)

## Context

The product update was **deleting and rewriting** the variants and generating a
new identity on each write. Three tables are bound to the variant identity with
`ON DELETE CASCADE`:

- `channel_publications` — marketplace-specific barcode and seller code (the
  forms with `_ty`, `_hb` appended), derived price and stock
- `channel_attribute_values` — marketplace attribute values such as Gender,
  Color, Size
- `product_items` — the variant's item bindings

The result: **even if the user corrects only the product title, all marketplace
information was deleted.** On the "Add to System and Marketplaces" path it was
not noticed because the screen immediately resent the channel setup; but "Add to
System Only" does not send it, and there the data vanished silently.

There was a second silent error. The screen sends the channel values **by
variant position** (in a new product the identity is not yet on the client) and
the server converts the position to an identity. If the position was not found
the identity stayed empty and the value counted as "common to all variants" —
wrong data was saved without any error.

## Decision

### 1 · A variant row is not deleted and rewritten, it is synchronized

The update runs in three steps:

1. Variants not in the list are deleted.
2. The position of the remaining ones is temporarily shifted.
3. All are written with their identity (`ON CONFLICT (id) DO UPDATE`).

Why the position is shifted: `(product_id, position)` is unique. When the user
swaps the places of two variants, in the intermediate step two rows carry the
same position and the constraint cuts. The shift is in the positive direction;
the constraint in the schema forbids the position from being less than one.

Item bindings are deleted and rewritten per variant: because the identity is
preserved, the old bindings do not fall away on their own.

### 2 · The identity is found in two ways

If the request carries the variant identity, that is used. If it does not, the
identity of the variant **whose barcode matches** is used. If neither exists, a
new identity is generated.

The barcode fallback is necessary: a client that does not send the identity
silently deletes that variant's marketplace information. The barcode is already
unique company-wide (ADR-0051 §2), so it is a safe second key.

### 3 · An unknown variant position is an error

When a channel value is to be written to an unknown position, the request is
rejected. Silently dropping to the product level meant saving wrong data without
it being visible anywhere.

### 4 · The screen sends the identity back

The product response carries each variant's identity; the product form stores it
and sends it back on save. In a new variant the field goes empty — the server
generates the identity.

## Consequences

- `ProductVariantInput` carries an `id` field.
- `buildVariants` takes the existing variants and selects the identity.
- The repository `Update` no longer does a bulk delete.
- The desktop reads the variant identity from the record and sends it back.
- Two end-to-end tests: the update preserves the channel rows, and the row of a
  removed variant falls.

## Why not the others

### Removing the CASCADE on the channel tables

If the channel row remained when the variant was deleted, the identity would not
need to be preserved.

Eliminated because then the deleted variant's channel rows would be left orphaned
and the question "which variant does this row belong to" would have no answer.
CASCADE is correct: the problem was the delete itself, not the delete's result.

### Reading the channel rows before the update and writing them back after

The repository could take the old rows into memory and write them to the new
identities.

Eliminated because the mapping still needs a key — which old row goes to which
new variant? That key is already the identity or the barcode; so preserving the
identity from the start is less work and fewer errors.

### Having the screen send the channel setup on every save too

If "Add to System Only" also sent the channel setup, the data would be written
back.

Eliminated because the user can save without ever opening the channel boxes; in
that case the screen has nothing to send and an empty send deletes what exists.
Moreover this would hide the data loss, not close its root.
