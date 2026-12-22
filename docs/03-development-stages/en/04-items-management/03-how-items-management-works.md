# How Items Management works

- **Date:** 2026-12-12
- **Screen:** Items Management (overview)
- **OpenSpec change:** `10-katalog-kalem-modeli` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

This file describes how the six screens connect to each other. The detail of each
screen is in its own file.

## Place in the menu

```
📦 Kalem ve Ürün Yönetimi
   ▾ Kalemler Yönetimi
       ➕ Yeni Kalem Ekle
       ▾ Kalemler
           🗂 Ana Kalemler
           📋 Asıl Kalemler
       ▾ Stok Giriş Çıkışı
           🔁 Toplu Sevkiyat Girişi
           🏭 Üretim Raporu
           📥 Tedarik Raporu
```

There are three groups and that they stand apart is a decision:

- **Add New Item** is above both groups. Opening an item is neither a listing job nor
  a ledger job.
- **Items** is two lists: groups and counted items.
- **Stock In/Out** is all three around the same ledger. One writes to the ledger, two
  read the ledger.

`Add New Item` is a **window**, not a page. The reason: the item screen can be
reopened from within itself — while opening a bag you open the bobbin, while opening
the bobbin you open the granule. More than one instance needs to be able to exist at
the same time, and the page stack does not handle that.

## The order of work

Item management always runs in the same order.

```
1. ITEM IS DEFINED           Add New Item
        │                    what is "Navigator A4 80gr Ream", in which
        │                    group, what unit, what type
        v
2. APPEARS IN THE LIST       Main Items / Actual Items
        │                    groups and totals / counted
        │                    items and on-hand quantities
        v
3. STOCK IS ENTERED          one of two ways
        │                    single item -> the row's Operations menu
        │                    ten items   -> Bulk Shipment Entry
        v
4. WRITTEN TO THE LEDGER      Update Item > Movement History
        │                    every receipt and issue row by row
        v
5. READ IN THE REPORT         Production Report / Procurement Report
                             what we produced / what we bought, at what cost
```

Each step depends on the previous one. Stock cannot be entered without the item being
defined, there is no row in the ledger without stock being entered, there is no row in
the report without a row in the ledger.

## How an item is opened

An actual item is opened **together with its main item**. In the form the name of the
main item is written at the top, and below it the actual item is filled in as the
content of that main item.

If there is a main item by that name, the item goes under it. If not, the main item is
created at that moment. The user does not have to create the group first and then add
the item.

The form opens from three doors and the same form in all three:

- From the menu, `Add New Item`
- From the `Operations` menu of a row in the Actual Items list, `Update Item`
- While opening a new item from a bill of materials row with `+ Add Component`

## Stock is entered two ways

There are two screens that write to the same ledger, and they stand apart because they
are two separate jobs.

**Single stock entry.** From the `Operations` menu of a row in the Actual Items list,
`Make Stock Entry` or `Make Stock Issue`. The item comes in already selected; seller,
document kind and date are not asked again. The shortest path for a single item.

**Bulk shipment.** The `Bulk Shipment Entry` screen. Supplier, date and delivery-note
number are written once at the top, ten items are entered row by row below, and all are
written to a single shipment record with a single save.

Both write to the same ledger, produce the same shipment number and appear in the same
reports. In the report the `Shipment type` column says which one it came from: `Single
stock entry` or `Bulk shipment`.

## The reports read the ledger with two questions

The ledger is one, the questions are two:

- **Production Report** — "what we produced, what it cost". Only rows entered as
  `Production`.
- **Procurement Report** — "what we bought, at what cost". Only rows entered as
  `Procurement`.

A row does not appear in both. What distinguishes them is not the item's bill of
materials, but the **entry type** selected while making the entry.

The opening movement is in neither: opening is not a purchase, it is the ledger's
starting point.

## Nothing is deleted

This rule holds on all screens:

- **Movement** is not deleted. `Undo` writes a reversing movement, `Edit` writes the
  correct one together with a reversing movement. All rows stay in the ledger.
- **Shipment** is not deleted. `Undo` writes a second shipment carrying the reverse of
  its rows. The old shipment stays in place, the sum of the two comes out zero.
- **Item** can be deleted but is restricted. If it has a movement, confirmation is
  asked. If it appears in another item's bill of materials, it is refused. If it is
  frozen as a component in a past production record, it is refused — that record is
  another item's history.

Negative balance is allowed but is flagged. Confirmation is asked before saving. If it
were blocked, the user could not record work they actually did and would open a
fabricated goods receipt document; that document would permanently corrupt the ledger.

## Applied decisions

- [ADR-0041](../../../02-architecture/adr/en/0041-katalog-kalem-modeli.md) item model and ledger
- [ADR-0038](../../../02-architecture/adr/en/0038-yetkilendirme-modeli.md) `panel.urun` permission, `/catalog` prefix in the `guards` table
- [ADR-0032](../../../02-architecture/adr/en/0032-qt-masaustu.md) desktop client
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) record ownership — every screen works with the seller identity
