# ADR-0047 — Every marketplace's category tree is pulled too

- **Status:** Accepted
- **Date:** 2026-12-13
- **Decision maker:** Software developer
- **Decision type:** architectural
- **Changed clauses:** The [ADR-0044](0044-kategori-kaynagi.md) §5 rule
  "the tree is not carried as a single piece" remains in force and expands:
  it now applies to four trees. The **decision in clause 1 that the source
  marketplace is Trendyol does not change** — the user still selects only
  from the Trendyol tree. All five clauses of
  [ADR-0046](0046-kosullu-kategori-eslesmesi.md) remain in force.
- **Related:** [ADR-0044](0044-kategori-kaynagi.md), [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md), [ADR-0046](0046-kosullu-kategori-eslesmesi.md), [ADR-0023](0023-senkronizasyon.md), [ADR-0036](0036-guvenlik-tabani.md)

## Context

### Today only one tree is pulled

[ADR-0044](0044-kategori-kaynagi.md) §1 made Trendyol the **selection tree**:
the user selects the category from Trendyol's tree, and the counterparts in the
other marketplaces come from the mapping. The pull was set up accordingly — only
the Trendyol tree is pulled and sits in the `catalog.marketplace_categories`
table.

The categories of the target marketplaces sit with us **only as text inside the
mapping row**: identifier, name, path. That is, a photograph of that category,
not a live link.

### The photograph goes stale

Marketplaces change their category trees. A category is deleted, its name
changes, a new one is opened. It happens on all four marketplaces and its effect
differs:

**Deletion on the source side.** If Trendyol removes a leaf category, all
mappings bound to that category are left hanging. The user sees a category on
screen that no longer exists and can select it.

**Deletion on the target side.** If Hepsiburada removes "Men's Hat", our mapping
row keeps carrying that identifier. A green chip shows on screen, the user
selects the category, and the error appears **when the listing is opened**. The
place where the error is seen is days away from where its cause is.

On the Trendyol side this problem is solved: the tree is pulled once a day,
changes are written to the ledger, and a banner appears on screen. For the other
three marketplaces none of that mechanism exists.

### Mapping wants the tree too

The mapping data is loaded ready ([ADR-0044](0044-kategori-kaynagi.md) §7) but
there are categories left incomplete. To complete the gap, one must be able to
browse the target marketplace's tree; while only the identifiers of the mapped
ones are at hand, the question "which category is this counterpart in
Hepsiburada" cannot be asked.

### Four marketplaces, four distinct jobs

The pull paths do not resemble one another:

| Marketplace | Access | Shape |
|---|---|---|
| Trendyol | public | single request, nested tree |
| Hepsiburada | requires credentials | paged flat list |
| Pazarama | requires credentials (token) | single request, flat list |
| n11 | requires credentials | single request, nested tree |

The ones other than Trendyol require seller credentials. Because the category
tree is the same for every seller, which seller's credentials it is pulled with
does not change the result.

## Decision

### 1 · All four marketplaces' trees are pulled and stored

`catalog.marketplace_categories` holds all four trees at once. The table's key
is already `(marketplace, external_id)`; the schema does not change.

**TRENDYOL REMAINS THE SELECTION TREE.** The user selects the category only from
it ([ADR-0044](0044-kategori-kaynagi.md) §1 in force). The job of the other
three trees is not to let one select but to **validate and to be a basis for
mapping**.

### 2 · A pull requiring credentials is done with the credentials of a connected account

The Hepsiburada, n11 and Pazarama trees are pulled with the credentials of
**any active connection** bound to that marketplace.

**WHICH SELLER IT IS DOES NOT CHANGE THE RESULT**: the category tree is the
marketplace's own tree and does not differ by seller. Keeping a separate tree
per seller would mean multiplying the same data by the number of sellers.

This does not violate [ADR-0036](0036-guvenlik-tabani.md)'s record ownership
rule: the tree is not a seller's record, it is installation-wide reference data.
Record ownership applies to records that **belong** to a seller.

### 3 · The tree of a marketplace with no connection is not pulled, and this is visible

If a marketplace has no active connection at all, its tree cannot be pulled.
This situation is **not passed over silently**: for that marketplace the
information "no connection, could not pull" is stored and written on screen.

If it were passed over silently the user would assume the tree is up to date. An
empty tree and a tree that could not be pulled must not look the same — the same
distinction exists for the mapping too in
[ADR-0046](0046-kosullu-kategori-eslesmesi.md) §5.

### 4 · A mapping whose target has been deleted counts as BROKEN, it is not deleted

If a mapping's target category no longer exists in the target marketplace's
tree, that mapping is **broken**.

A broken mapping is **not stored, it is computed**: the mapping row's target
identifier is looked up in the target tree. If it were stored it would have to be
correct from two sources, and when the tree changes and the flag is not updated
the table would lie. The same rationale holds for the `default` state in
[ADR-0046](0046-kosullu-kategori-eslesmesi.md) §5.

**THE MAPPING IS NOT DELETED.** The target may come back; deleting would mean
irreversibly losing a mapping built by hand. A broken mapping appears on screen
with its own state.

**BROKEN DETECTION IS DONE ONLY FOR A MARKETPLACE WHOSE TREE HAS BEEN PULLED.**
When the tree is empty the answer to "does it exist in the target tree" is always
no; all mappings of that marketplace would appear deleted. What should be said
there is not "deleted" but **"unknown"**: the tree has not been pulled yet (§3).
The mappings of a marketplace not pulled appear with their own stored state, and
the screen separately writes that that marketplace's tree has not been pulled.

### 5 · The change ledger is read per marketplace

The ledger already carries a marketplace column; the schema does not change. The
changes of all four marketplaces are written to the same ledger and read by
filtering by marketplace.

A separate ledger was not opened: the shape of the change is the same across all
four marketplaces (added, deleted, name changed) and a single ledger holds the
"last point I saw" mark as a single number.

### 6 · The pull order does not take one down with another

If one marketplace's tree cannot be pulled, the others' pull does not stop. Each
marketplace carries its own result: the number of categories pulled, the number
of changes found, or why it could not be pulled.

A collective failure would mean that in one marketplace's temporary outage all
trees stay stale.

### 7 · All trees are pulled every night

The pull is done **only in the night window** (02:00–06:00) and is **once a
day** for all four of the interval.

**WHY NIGHT.** The category tree is data used during the day: the user browses
the tree and looks at the mapping while adding a product. The pull rewrites the
tree from scratch; a run during the day changes the browsed list out from under
the user. In the night window nobody is at the screen. The same window suits the
marketplace too: the hours when request load is lowest.

A marketplace whose calendar is undefined also counts as night. The default
being day would mean that a marketplace that was forgotten to be added to the
calendar rewrites its tree while the user is at the screen.

**WHY ALL FOUR ONCE A DAY.** None of the pulls is expensive; each gives the whole
tree in one or a few requests:

| Marketplace | Request | Categories |
|---|---|---|
| Trendyol | 1 | 3866 |
| Hepsiburada | 3 (paged) | 4785 |
| Pazarama | 1 | 4272 |
| n11 | 1 | 4351 |

The pull time and result are stored; the question "is its day up" is answered by
looking at it. If it were not stored the application would pull all trees again
on every startup.

**FOR n11 ONCE A WEEK WAS SAID FIRST; THAT DECISION RESTED ON A WRONG
ASSUMPTION.** When this ADR was first written it was thought that the n11 tree
could only be extracted via the SOAP `CategoryService`, walked category by
category: `GetTopLevelCategories` gave the roots, `GetSubCategories` the children
of a single category, and one round made 668 calls. The only rationale for the
once-a-week decision was those 668 calls.

The assumption was wrong on two counts. First, n11 **shut down the product and
category SOAP services on 25 January 2025**; that path no longer works and in
production returned "category not found". Second, the supported REST endpoint
gives the whole tree in a single request: `GET /cdn/categories`, credentials in
the `appKey` and `appSecret` headers. The response is a nested tree and a node
whose `subCategories` field is null is a leaf category.

Because the rationale fell, the decision fell too: **n11 is now pulled every
night like the other three.** A once-a-day pull means a target category deleted
within a day appears as broken the next day; at a weekly interval that category
would keep appearing sound for six more days.

**THE NIGHT RULE DID NOT CHANGE.** All four are pulled only in the night window;
its rationale is not the number of calls, but not changing data out from under
the screen.

## Why not the others

### Continuing to pull only the Trendyol tree

The cheapest path: writing nothing. It was not kept, because deletions on the
target side are not visible and the error appears when the listing is opened,
days after its cause.

### Continuing to carry target categories in the mapping row

Today's state. The name and path in the row are a **photograph**; they do not say
what is in the target marketplace. To refresh the photograph one must pull the
tree anyway, so not pulling the tree is no saving.

### Binding the mapping to the target tree with a foreign key

A database constraint would delete the mapping too when the target is deleted.
That is not wanted: a broken mapping must **be visible**, not disappear. Besides,
the target tree is a marketplace's data; making it an integrity constraint of our
own table would be allowing an outside system to delete our rows.

### Keeping a separate tree per seller

It comes to mind because the credentials belong to a seller. It was not kept: the
tree is the marketplace's own tree and does not differ by seller. Keeping it per
seller would multiply the same 3866 rows by the number of sellers.

### Writing the broken mapping into the table as a flag

It would be cheap to read. It was not written: a flag creates a second source of
truth independent of the tree, and when the tree changes and the flag is not
updated the table lies. The cost of computing is one join.
