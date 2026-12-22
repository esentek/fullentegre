# Flow 6 — Stock change

Where the product comes from, which states it passes through, and what is behind the stock number
written to the marketplace panel.

This document comes out of the company's own products, but the measure is not the company's product
range: the structure described must remain valid for every category sold on the marketplace, such as
textiles, baby products, auto accessories and cosmetics.

---

## A · Product types

| Event | Who | Frequency |
|---|---|---|
| Product idea emerged | us | rarely |
| R&D work done | us | rarely |
| Product type determined as resale | us | rarely |

The product the company sells comes from three separate ways, and stock behaves differently in all
three.

**Product manufactured from a semi-finished good.** After the product is decided, R&D is done, the
semi-finished goods that will produce the product are bought, those needing processing are sent
externally and come back processed. There is no manufacturing from raw material; being heavy
industrial work, it is out of scope for now.

**Product consisting of components.** When a product idea comes, what it will consist of is
considered. If two or more existing products are taken and **combined as is**, these are called
components. The components' own stock also becomes important.

**The boundary between the two types is not clear.** If the bought parts change form before being
combined — if they are brought to a different state by handwork or another process — what emerges is
actually a product manufactured from a semi-finished good. If only small interventions are made to
the parts, it stays a component-based product. Where this distinction begins and ends is not defined
today.

**Resale product.** Bought ready-made and sold as is. This is the type whose stock tracking is
easiest.

> **Note.** The dropshipping product is not placed alongside these three types. By the business
> owner's definition, a dropshipping product is a product whose stock is not held, so it has no
> counterpart on the stock side. Dropshipping is dumped separately [in flow 7](07-dropshipping.md).

## B · Component-based product

| Event | Who | Frequency |
|---|---|---|
| Product type determined as component-based | us | rarely |
| Components bought from the supplier | us | rarely |
| Supplier sent an invoice and document | supplier | rarely |
| Invoice recorded in the invoicing integration | invoicing integration | rarely |
| Components placed on the shelf | us | rarely |
| Component list kept in the head | us | very often |
| The components' stock inflow was written nowhere | us | very often |
| The components' stock outflow was written nowhere | us | very often |
| Product became ready for sale and was stocked | us | rarely |
| The product's stock inflow was written nowhere | us | rarely |
| A component was noticed getting low | us | rarely |
| Component ordered | us | rarely |

A product's component list — how many of which part — is not written anywhere, it is kept in the
head. The list's length is not fixed either: it can be two, three, four items.

**When the package is assembled depends on order density.** If twenty or thirty orders come a day,
the products are prepared in advance and kept ready. If one or two orders come a week, the product is
not kept ready, it sits on the shelf as components and is assembled as orders come.

The same component can be used in more than one product. Like a boot cover being in both the suitcase
boot cover and the stroller boot cover.

Component stock tracking is done from the shelf: each component sits somewhere, and when it is noticed
getting low by eye it is ordered.

## C · Subcontracting and semi-finished goods

| Event | Who | Frequency |
|---|---|---|
| Product type determined as manufacturing from a semi-finished good | us | rarely |
| Semi-finished good bought from the supplier | us | rarely |
| Supplier sent an invoice and document | supplier | rarely |
| Invoice recorded in the invoicing integration | invoicing integration | rarely |
| The semi-finished good's stock inflow was written nowhere | us | rarely |
| Semi-finished good sent out to be processed | us | rarely |
| The semi-finished good's stock outflow was written nowhere | us | rarely |
| Semi-finished good processed | subcontractor | rarely |
| Processed product came back | subcontractor | rarely |
| How many would come back was not known in advance | us | rarely |
| Scrap occurred in subcontracting | subcontractor | rarely |
| The subcontracting work was recorded nowhere | us | rarely |
| Product became ready for sale and was stocked | us | rarely |
| The product's stock inflow was written nowhere | us | rarely |

A semi-finished good is material that will turn into a product when processed. For example a flat
plastic bag open at both ends, or fabric. It is folded, dyed, cut, sewn externally — it gains added
value and becomes a new product.

The semi-finished good sent out leaves the shelf, but this outflow is written nowhere. How many will
come back is also not known in advance; especially with fabric, the quantity that comes out can
change due to cutting and scrap. No calculation is made of how many products will come out, and the
scrap rate is not known either; the party doing the work is only told to be careful.

The party doing the work is not a single trade. It can be a bag manufacturer, a producer and so on;
what they have in common is that the work is done externally.

There is no record at all between the subcontractor and the company. What was sent, when it was sent,
how much came back is not written down.

The time is variable: it can finish in a day, or take a week.

Whether the product stays for sale on the marketplaces while the semi-finished good is out depends on
whether product is on hand. If there is product on hand, the sale stays open; if not, it is not put
up for sale.

## D · Resale and goods receipt

| Event | Who | Frequency |
|---|---|---|
| Product bought from the supplier | us | rarely |
| Supplier sent an invoice and document | supplier | rarely |
| Invoice recorded in the invoicing integration | invoicing integration | rarely |
| Product arrived at the shop, placed on the shelf | us | rarely |
| The product's stock inflow was written nowhere | us | rarely |
| Product became ready for sale and was stocked | us | rarely |

At goods receipt no stock operation is done. The product comes, is placed on the shelf, that's it.
The only trace of the receipt is the invoice the supplier sent, and that invoice too sits in the
invoicing integration.

There is no tracking of the order given to the supplier either.

## E · What the stock written to the marketplace panel means

| Event | Who | Frequency |
|---|---|---|
| Marketplace stock updated by hand | us | very often |
| No regular count was done | us | very often |
| Scrap and loss not recorded | us | very often |

The number written to the marketplace panel represents, regardless of the product's type, its **final
sellable form to the customer**. The resale product, the product prepared from components and the
product coming from subcontracting all sit as a single number on the marketplace panel.

But the reality behind it can be in three different states:

- the product is sitting ready on the shelf
- the product does not exist, its components do, it will be prepared when an order comes
- neither product nor component exists, the semi-finished good is being processed externally

Which of these it is cannot be understood by looking at the marketplace panel.

No regular count is done. When scrap, loss or a defective product arises, no operation is done either.

## F · Materials not belonging to a product

There are items belonging not to a product but to the work itself, continuously consumed: shipping
bag, packing tape, tie, A4 paper, and the like.

| Event | Who | Frequency |
|---|---|---|
| Shipping bag consumed | us | very often |
| Packaging material consumed | us | very often |
| Label paper consumed | us | very often |
| Gift consumed | us | rarely |
| The material was noticed getting low | us | rarely |
| Material ordered | us | rarely |
| The consumable's stock was written nowhere | us | very often |

These items split into two:

- **Those belonging to a product.** Part of what is sold. The product box is like this: the
  manufactured bag is put into the box and shipped with the box, so the box is part of the product.
  These items behave the same way as the other items in a product's bill of materials.
- **Those belonging to the order.** Items consumed on every shipment, which cannot be said to be
  spent for which product: shipping bag, tape, label paper. They cannot be bound to a single product.

The gift belongs to neither. Whether it is put in and what will be put in is not bound to a rule; it
is decided according to the preference at the time (flow 9).

All of these items are also bought as resale; that is, on the sourcing side they are no different
from other products.

None of their stock is counted. All of them — shipping bag, tape, label paper and gift included — are
noticed getting low by eye, and then ordered.

---

## Hot spots

1. **The component list is not written down.** How many of which component in which product is only
   in the head. If the person doing the work changes, this information cannot be transferred.

2. **The subcontracting cycle has no record at all.** What went out, when it went out, how much came
   back and how much was scrap is not written down. The only thing showing where the goods are while
   out is remembering.

3. **Goods receipt does not create stock.** The receipt leaves a trace only in the invoice, and that
   too is not in the company's own system.

4. **No count and scrap record.** There is a constant drift between the number written to the
   marketplace panel and the real one on the shelf, and there is no regular operation that closes
   this drift.

5. **A single number hides three different realities.** The quantity written on the marketplace panel
   shows the ready product, the preparable component and the semi-finished good being processed
   externally as if they were the same thing. The sellable quantity is actually not a fixed number
   but a result computed by looking at the components.

6. **The same component affects more than one product at once.** A component goes into several
   products; when that component gets low, the sellable quantity of all affected products drops
   together. Today this link appears nowhere, which component touches which products is kept in the
   head.

7. **A material belonging to the order running out stops all channels.** When the shipping bag, tape
   or label paper runs out, no order can go out. Because these items are not bound to a single
   product, they cannot be noticed by looking at any product's stock.

8. **The boundary between a component-based product and a product manufactured from a semi-finished
   good is undefined.** If the parts change form before being combined, which type the work falls
   into has not been decided. This distinction must be valid not only for the company's own products
   but for every sector the system will serve: a shirt consists of fabric, buttons and a zipper; a
   watch consists of a case, a mechanism and a battery, and these may not fall into the same category.

## Terms

| Term | Meaning |
|---|---|
| Semi-finished good | Material that will turn into a product when processed; flat bag, fabric and the like |
| Subcontracting | The semi-finished good being processed externally; folding, dyeing, cutting, sewing |
| Scrap | The part lost during cutting and processing that cannot turn into a product |
| Component | An item that goes into a product as is; its own stock sits separately on the shelf |
| Resale product | A product bought ready-made and sold as is |
| Product packaging | Packaging that is part of what is sold; the product box and the like |
| Shipping packaging | Packaging consumed for the shipment that cannot be bound to a single product; the shipping bag and the like |
| Consumable | An item consumed in the operation that cannot be attributed to a product; tape, label paper |

## Open questions

No open question remained in this flow.
