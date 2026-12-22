# 02 · Timeline

> Phase 2 · **Last updated:** 23 November 2026

In phase 1 nine flows were dumped separately. Each flow was consistent within itself but none saw the
others. This step's work is to move those nine dumps onto **a single surface**: to arrange the events
in time order, to match the places where the same event appears in more than one flow, and to make
visible the gaps no flow filled.

No decision is made here. Building clusters, choosing pivotal events and proposing boundaries are the
work of phase 3.

**Rules:**

- The event names were reviewed again on the single surface. The same work is written with the same
  word everywhere; actor, place and condition do not appear in the event name; one row is one event.
- If the same event comes through more than one path, it sits under a single name in more than one
  place. The repetition itself carries information.
- The `Who` column shows the party that produced the event: every row other than `us` is an event not
  under the company's control.

**305 events.**

---

## The line is not one, but two

When the events were tried to be arranged into a single sequence it did not fit. The reason is this:
there are **two times advancing at independent speeds** in the business.

**The product line** runs once per product and is long: the product emerges, is listed on the sales
channels, begins to live on the marketplace. It can take weeks.

**The order line** runs from the start for each order and is short: the order drops, is seen, is
prepared, goes out, closes. It takes hours and is repeated dozens of times a day.

The two lines intersect in two places — and most of the troubles in the dump sit right at those
intersections.

```mermaid
flowchart LR
  subgraph U["PRODUCT LINE · once per product"]
    direction TB
    UA["<b>product comes into being</b><br/>resale · component-based · manufactured from semi-finished good"]
    UB["<b>in dropshipping the product does not come into being</b><br/>notice of it arrives"]
    UC["<b>listed on the sales channels</b><br/>marketplace · sellers · website"]
    UD["<b>lives on the marketplace</b><br/>approval · revision · delisting · update"]
    UA --> UC
    UB --> UC
    UC --> UD
  end

  subgraph S["ORDER LINE · from the start on each order"]
    direction TB
    SA["<b>marketplace and website</b><br/>born · seen · prepared · goes out"]
    SB["<b>dropshipping · the seller's panel</b><br/>preparation is external"]
    SC["<b>wholesale · retail</b>"]
    SD["<b>invoice · deviations</b>"]
    SA --> SD
    SB --> SD
    SC --> SD
  end

  K1(["<b>INTERSECTION · STOCK</b><br/>neither inflow nor outflow is written anywhere"])
  K2(["<b>INTERSECTION · PARTIES</b><br/>the only record is external, in the invoicing integration"])

  UD --- K1
  SA --- K1
  UC --- K2
  SC --- K2
```

---

# Product line

## The product comes into being

For the company's own product. `Product type determined` is a branching point: after it come three
separate paths, not one after another but side by side. All three branches close with the same two
events.

### Common start

| Event | Who |
|---|---|
| Product idea emerged | us |
| R&D work done | us |

### Branch A · Resale

| Event | Who |
|---|---|
| Product type determined as resale | us |
| Product bought from the supplier | us |
| Supplier sent an invoice and document | supplier |
| Invoice recorded in the invoicing integration | invoicing integration |
| Product arrived at the shop, placed on the shelf | us |
| Product became ready for sale and was stocked | us |
| The product's stock inflow was written nowhere | us |

### Branch B · Component-based

| Event | Who |
|---|---|
| Product type determined as component-based | us |
| Components bought from the supplier | us |
| Supplier sent an invoice and document | supplier |
| Invoice recorded in the invoicing integration | invoicing integration |
| Components placed on the shelf | us |
| Component list kept in the head | us |
| The components' stock inflow was written nowhere | us |
| The components' stock outflow was written nowhere | us |
| Product became ready for sale and was stocked | us |
| The product's stock inflow was written nowhere | us |

### Branch C · Manufactured from a semi-finished good

| Event | Who |
|---|---|
| Product type determined as manufacturing from a semi-finished good | us |
| Semi-finished good bought from the supplier | us |
| Supplier sent an invoice and document | supplier |
| Invoice recorded in the invoicing integration | invoicing integration |
| The semi-finished good's stock inflow was written nowhere | us |
| Semi-finished good sent out to be processed | us |
| The semi-finished good's stock outflow was written nowhere | us |
| How many would come back was not known in advance | us |
| Semi-finished good processed | subcontractor |
| Scrap occurred in subcontracting | subcontractor |
| Processed product came back | subcontractor |
| The subcontracting work was recorded nowhere | us |
| Product became ready for sale and was stocked | us |
| The product's stock inflow was written nowhere | us |

**Note.** The stock outflow of the finished product is not here: the product goes out when an order
comes, so it belongs to the order line. The outflow of the component and the semi-finished good is
here, because both happen before the sale. `Product prepared for the order` is also not here —
preparation as orders come is on the order line.

## In dropshipping the product does not come into being, notice of it arrives

Not the counterpart of the previous block but what replaces it. The product is never at the company;
what enters the line is not the product but notice of the product. For this reason there is not a
single stock row in the block.

| Event | Who |
|---|---|
| Supplier published its product catalog as XML | supplier |
| A dealership agreement was made with the supplier | us |
| Periodic fee paid to the supplier | us |
| Supplier defined a dealer-specific XML link | supplier |
| XML link obtained | us |
| A product list came from the XML | supplier |
| Working with the supplier was abandoned | us |

## The product is listed on the sales channels

As the product enters this block it is already sellable; what happens here is its listing on the
sales channels. There are three branches and their lengths are not equal.

### Common · Content preparation

| Event | Who |
|---|---|
| Product images prepared | us |
| Product video prepared | us |
| User manual prepared | us |
| Prepared content gathered into a file | us |

### Branch A · The sellers list

| Event | Who |
|---|---|
| Product information sent to the sellers | us |
| Product uploaded to the seller's marketplaces | seller |

### Branch B · We list to our own accounts

| Event | Who |
|---|---|
| Logged into the marketplace panel | us |
| Product name, description, image entered | us |
| Barcode and code fields entered | us |
| Category selected | us |
| Marketplace returned the category's attribute list | marketplace |
| Attributes selected | us |
| Price entered | us |
| Product sent for approval | us |
| The same operation repeated from scratch on the other marketplace | us |

### Branch C · We list to the website

| Event | Who |
|---|---|
| Logged into the site panel | us |
| Product name, description, images entered | us |
| Stock code and barcode entered | us |
| Category selected | us |
| New category created | us |
| Brand selected | us |
| New brand added | us |
| Product attributes and extra attributes entered | us |
| Variants entered | us |
| Price, non-discounted and discounted price entered | us |
| Stock quantity entered | us |
| SEO information and personal tags entered | us |
| The display where the product will be listed selected | us |
| Product status selected | us |

**Note.** Branch A has two rows, because we do not see how and when the sellers upload the product;
not a lack of information but a lack of access. Branch C is long, because the site wants fields the
marketplace does not have: SEO, display, personal tag, the non-discounted/discounted price
distinction.

**Three sharp differences between the marketplace and the site:**

| Topic | Marketplace | Website |
|---|---|---|
| Category | Selected from a ready tree, the marketplace returns a mandatory attribute list | Created if absent; the company owns the tree. The brand too is added if absent |
| Approval | The product is sent for approval, can be rejected | No approval process; the moment the product status is selected, it is live |
| Variant | Not used, each variant is opened as a separate product | Used, because the structure is under the company's control |

The first row says this: the cost of category mapping exists **only on the marketplace side.** The
same product is listed in one go on the site, and from scratch for each marketplace on the
marketplace.

## The product lives on the marketplace

The approval and delisting side is generalized here. Some marketplaces show the approval process,
some do not show it at all; some of a closed product can be corrected and resubmitted, some can in no
way be put up for sale; the statuses used for taking off sale are also not the same. Exactly how each
marketplace behaves will be handled when the marketplace boundary is worked on.

### Common

| Event | Who |
|---|---|
| Product entered the approval process | marketplace |
| Marketplace reviewed the product | marketplace |
| Approval status tracked by navigating between panels | us |

### Branch 1 · Approved

| Event | Who |
|---|---|
| Product approved | marketplace |
| Product put up for sale | marketplace |
| Product delisted on a violation finding | marketplace |

### Branch 2 · Revision requested

| Event | Who |
|---|---|
| Product stayed in the approval-process tab with a revision request | marketplace |
| Product revised and resubmitted for approval | us |
| Revised product put up for sale | marketplace |

### Branch 3 · Deactivated or delisted

| Event | Who |
|---|---|
| Product deactivated or delisted from the approval process | marketplace |
| A deactivated, delisted or approval-awaiting product was revised again and resubmitted for approval | us |
| Product entered the approval process again | marketplace |
| Product approved | marketplace |
| Product again not approved | marketplace |
| A delisted or deactivated product was in no way put up for sale | marketplace |
| A product that could in no way be put up for sale was added again as a product with a different barcode | us |
| Product approved on one marketplace and not approved on the others | marketplace |

### Branch 4 · Product update

| Event | Who |
|---|---|
| Product information updated | us |
| Updated product sent for approval | us |
| Price and stock updated from the list row | us |

### Branch 5 · The product going passive

| Event | Who |
|---|---|
| Product deactivated or moved to sold-out status because its stock ran out | marketplace |
| Product archived | marketplace |
| Product delisted on a violation finding | marketplace |
| Product taken off sale | us |
| Product deleted | us |

### Branch 6 · The supplier's XML changes

| Event | Who |
|---|---|
| Supplier updated the XML | supplier |
| A product's price changed | supplier |
| A product's stock changed | supplier |
| A new product added to the XML | supplier |
| A product left the XML | supplier |
| A product that left the XML came back | supplier |

---

# Order line

## The order is born

| Event | Who |
|---|---|
| **marketplace** | |
| Customer placed an order | customer |
| Order created on the marketplace | marketplace |
| On some marketplaces the order dropped into approval | marketplace |
| Some marketplaces' order was auto-approved | marketplace |
| Dispatch deadline started | marketplace |
| On some marketplaces the cargo code was created | marketplace |
| Marketplace stock deducted | marketplace |
| Marketplace sent an order notification | marketplace |
| **website** | |
| Customer placed an order from the site | customer |
| Order created on the site | site |
| Site showed a notification | site |
| Site deducted its stock on its own | site |

## The order is seen — marketplace

| Event | Who |
|---|---|
| Marketplace login session dropped | marketplace |
| Logged into the panel | us |
| Verification code requested | marketplace |
| Verification code entered | us |
| Panel accessed | marketplace |
| The marketplace's order list was opened | us |
| An overview of all sellers' all marketplaces was made | us |
| Order seen | us |
| Orders awaiting approval were approved | us |
| Round completed | us |
| Round restarted | us |

## The preparation decision and the package taking shape — marketplace

| Event | Who |
|---|---|
| Any marketplace's order was opened | us |
| Products in Yazan Teknoloji's shop were selected | us |
| Customer question read | boss |
| Customer requested a specific carrier | customer |
| Carrier changed | us |
| Carrier change rejected | marketplace |
| A waiting period arose after the carrier change | marketplace |
| Order taken into processing / package created / approved | us |
| On some marketplaces the order was auto-packed by the marketplace | marketplace |
| Some orders' packages were detected as needing to be split | us |
| Package split | us |
| A separate cargo code was created for each split package | marketplace |

## Physical preparation

| Event | Who |
|---|---|
| Shipping labels printed | us |
| Labels grouped by hand on the table by product and quantity | us |
| Started from the largest and easiest-to-prepare group | us |
| Product taken off the shelf | us |
| Product packed | us |
| Label stuck on the package | us |
| Group finished, moved to the next group | us |

## An attempt to recognize the customer

| Event | Who |
|---|---|
| Some marketplaces showed the first-order information next to the order | marketplace |
| The customer's name felt familiar | us |
| A search by customer name was done on the panel | us |
| The same search was repeated on the other sellers' panels | us |
| The customer's history was looked at in the invoicing integration | us |
| The customer's past orders viewed | us |
| It was seen that the customer had bought before | us |
| It was seen that the customer had also bought from another marketplace | us |
| It was decided that the customer was buying for the first time | us |
| A gift was put in for a first-time customer | us |

## Breaking down a prepared package

| Event | Who |
|---|---|
| A prepared package was detected as needing to be broken down | us |
| A prepared package was broken down | us |
| Some marketplaces did not allow the package to be broken down | marketplace |
| The package's cargo code became invalid | marketplace |
| The label became invalid | marketplace |
| Package re-prepared | us |
| New label printed | us |
| The carrier could not read the old label | carrier |

## The website order is seen

| Event | Who |
|---|---|
| The site's order list was opened | us |
| Those in "approved" status on the site were counted as new orders | us |
| Order detail opened | us |
| Customer information read | us |
| Order label printed | us |

## The website shipment is prepared — through the shipping provider

| Event | Who |
|---|---|
| Moved from the site panel to the shipping provider | us |
| Connected site selected, orders listed | us |
| A shipping-provider shipment was created from the listed orders | us |
| The carriers' prices were requested from the shipping provider | us |
| Carriers returned prices | shipping provider |
| Carrier selected | us |
| Shipping label created | shipping provider |
| Label printed | us |
| Label stuck on the package | us |
| Shipping fee deducted from the balance | shipping provider |
| **package split — there is no such operation on the site, it is done by hand** | |
| The order was seen as needing to be split | us |
| A cargo code was obtained for the order coming from the site, counted as one package | us |
| A new shipment was created by hand at the shipping provider | us |
| Customer address copied by hand | us |
| Product and desi information entered at the shipping provider | us |
| Second cargo code obtained | shipping provider |
| Remaining products sent with the second package | us |
| The second package did not appear on the site | site |
| Contacted the customer by phone | us |

**Note.** The second half of the split package is born from scratch at the shipping provider: the
address, the product and the desi are all entered by hand. This is the reason for the row `The second
package did not appear on the site`.

## The shipment goes out

| Event | Who |
|---|---|
| **marketplace** | |
| Carrier arrived | carrier |
| Shipping label scanned | carrier |
| Package received | carrier |
| Package entered transit | carrier |
| The day's cargo went out | carrier |
| A new order came after the carrier left | customer |
| Order left to the next day because the dispatch deadline allowed | us |
| Package taken to the cargo branch because the deadline expired during the day | us |
| Package delivered to the customer | carrier |
| Delivery information received from the marketplace | marketplace |
| **website** | |
| Website orders handed to the carrier | us |
| Carrier reported the status to the shipping provider | carrier |
| Shipping provider reflected the status to the site | shipping provider |
| Order status updated on the site | site |

**Note.** On the marketplace side the delivery information comes directly from the marketplace; on the
site side the same information skips three stops: carrier → shipping provider → site.

## In dropshipping the preparation is external

If the order came from the marketplace the cargo code is the marketplace's, if from the site the
shipping provider's.

| Event | Who |
|---|---|
| Cargo code created at the shipping provider | shipping provider |
| Logged into the supplier's site | us |
| Ordered products added to the cart | us |
| Payment made to the supplier | us |
| Cargo code entered at the supplier | us |
| A separate cargo code obtained for each supplier | us |
| Payment email came | supplier |
| Supplier prepared the package | supplier |
| Supplier shipped the package with our cargo code | supplier |

## The order of sellers whose panel we cannot access

The cargo code is given by the seller, no delivery tracking is done.

| Event | Who |
|---|---|
| A seller whose marketplace is not with us saw the order on their own panel | seller |
| Seller sent the shipping label via WhatsApp | seller |
| The label was printed out | us |
| Product prepared and packed | us |
| Package handed to the carrier | us |
| Seller reported a delivery problem | seller |

## The wholesale order

| Event | Who |
|---|---|
| A customer wanting wholesale product called by phone | customer |
| A seller whose panel we access requested wholesale product | seller |
| A seller who sends barcodes requested wholesale product | seller |
| Wholesale order taken verbally | us |
| Price determined | us |
| Order not recorded anywhere separate | us |
| Current-account information requested from the customer | us |
| Current account recorded in the invoicing integration | us |
| Order lines written into the invoice | us |
| Invoice issued | invoicing integration |
| Current account tracked | boss |
| Customer came and took the product | customer |
| Product taken and dropped off by the company vehicle | us |
| Customer requested shipping | customer |
| Shipment created at the shipping provider | us |
| Product and desi information entered at the shipping provider | us |
| Shipping label created | shipping provider |
| Label printed | us |
| Label stuck on the package | us |
| Package handed to the carrier | us |

## The retail sale

| Event | Who |
|---|---|
| Customer came into the shop | customer |
| Product selected from the display or the shelf | customer |
| Price told verbally | us |
| Paid in cash | customer |
| Paid by card | customer |
| Product given to the customer | us |
| Sale not recorded anywhere | us |

## Invoice

| Event | Who |
|---|---|
| Marketplace awaited the invoice | marketplace |
| Invoice issued | invoicing integration |
| Invoice sent to the marketplace | invoicing integration |
| Micro-export shipment's shipping label not printed because its invoice was not issued | marketplace |

The invoice is not issued by hand: when the order drops the invoicing integration issues it and sends
it to the marketplace's API. The money coming to the company and the commission being deducted were
not dumped in any flow.

## Deviations — cancellation, return, loss, penalty

### Marketplace

| Event | Who |
|---|---|
| Dispatch deadline exceeded | marketplace |
| Penalty issued | marketplace |
| Customer cancelled the order | customer |
| Order cancelled because stock was not on hand | us |
| Cargo lost the package | carrier |
| Contacted the carrier by hand | us |
| Package could not be found | carrier |
| Marketplace refunded the money to the customer | marketplace |
| Customer created a return request | customer |
| Return request reviewed | boss |
| Return request accepted | boss |
| Return request rejected | boss |
| Customer handed the product to the carrier | customer |
| Return package reached us | carrier |
| Marketplace added the stock back on its own | marketplace |
| Customer created a missing-item request | customer |
| Shipping label created for the missing item | us |
| Missing item sent | us |

### Website

| Event | Who |
|---|---|
| Customer cancelled the order from the site | customer |
| Customer requested a cancellation by phone | customer |
| Cancellation notification dropped to the site | site |
| Cancellation approved | us |
| Site added its stock back on its own | site |
| Money refunded to the customer | us |
| Cargo code sent to the customer for the return | us |
| Customer handed the product to the carrier | customer |

### Dropshipping

| Event | Who |
|---|---|
| Customer handed the product to the carrier | customer |
| Supplier did not accept the return | supplier |
| Supplier covered part of the return | supplier |
| Supplier paid the return amount to the company | supplier |
| Money refunded to the customer | us |
| The returned product stayed at the company | us |
| The product on hand was sent in a new order | us |

**Note.** The refund runs from three separate parties across three channels: on the marketplace the
marketplace pays the customer directly, on the site the company pays, in dropshipping the supplier
pays the company and the company the customer. In wholesale and retail there is no return event at
all.

## The common close of the order line

Whichever channel it is sold from, the line ends in the same place.

| Event | Who |
|---|---|
| The sold product's stock outflow was written nowhere | us |

The three branches of the product line closed with `The product's stock inflow was written nowhere`;
the order line closes with the same form of the outflow. The product is not written when it enters,
nor when it leaves.

---

# Intersections

## Stock

The place where the two lines touch the most. There is not a single "stock became such" event in the
block: all eleven rows are either noticing, counting, writing to the panel, or not being done. Stock
itself appears in no event, because there is no stock being held.

| Event | Who |
|---|---|
| The product on the shelf was noticed to be getting low | us |
| A component was noticed getting low | us |
| Component ordered | us |
| Shelves counted | us |
| Quantity on hand found | us |
| Marketplace stock updated by hand | us |
| Site stock updated by hand | us |
| Forgot to deduct stock | us |
| No regular count was done | us |
| Scrap and loss not recorded | us |
| Low stock level reached | us |

## Parties

The block describes only a party being registered for the first time. The only record of all three
parties — seller, supplier, end customer — is opened externally, in the invoicing integration.

| Event | Who |
|---|---|
| A seller wanting dropshipping service reached the company and said they wanted to sell the company's products | seller |
| Access to some sellers' panel was provided | seller |
| Some sellers did not want to give panel information | seller |
| API information obtained from the seller's panel | us |
| A dropshipping seller was defined as a current account in the invoicing integration | us |
| A supplier the company sources products and materials from was defined in the invoicing integration | us |
| Legal name, tax number and address information entered | us |
| Customer became a member of the website | customer |
| Marketplace and website customer registered in the invoicing integration | invoicing integration |

**Note.** The "sellers whose panel we cannot access" level of the three access levels arises from the
event `Some sellers did not want to give panel information`.

## Outside the line: consumables and gift

Belonging to neither the product nor the order; it has its own small cycle.

| Event | Who |
|---|---|
| Shipping bag consumed | us |
| Packaging material consumed | us |
| Label paper consumed | us |
| Gift consumed | us |
| The material was noticed getting low | us |
| Material ordered | us |
| The consumable's stock was written nowhere | us |

---

# What the single surface shows

## 1 · The inflow and outflow of everything looks at the same gap

The same row came up in fifteen separate places:

| Row | Where | How many |
|---|---|---|
| The **stock inflow** of the product / components / semi-finished good was written nowhere | product comes into being · three branches | 6 |
| The **stock outflow** of the components / semi-finished good was written nowhere | product comes into being · component-based and semi-finished good branches | 2 |
| The sold product's **stock outflow** was written nowhere | the close of the order line | 1 |
| The consumable's stock was written nowhere | consumables and gift | 1 |
| The subcontracting work was recorded nowhere | product comes into being · semi-finished good branch | 1 |
| Order not recorded anywhere separate | wholesale | 1 |
| Sale not recorded anywhere | retail | 1 |
| No regular count was done · Scrap and loss not recorded · Forgot to deduct stock | stock | 3 |

In the scattered dump these looked like eight separate gaps. On the single surface there is a single
gap: **no movement's record is at the company.**

## 2 · The same event comes through more than one path

The repetition was not cleaned up; the same event occurring through more than one path is information
itself.

| Event | Where |
|---|---|
| Supplier sent an invoice and document · Invoice recorded in the invoicing integration | product comes into being · three branches |
| Product became ready for sale and was stocked | product comes into being · three branches |
| Category selected | listed · marketplace and website branches |
| Product approved | lives on the marketplace · approved and deactivated branches |
| Product delisted on a violation finding | lives on the marketplace · approved and going-passive branches |
| Invoice issued | wholesale and invoice |
| Shipping label created | website shipment and wholesale |
| Label printed · Label stuck on the package | physical preparation, website shipment and wholesale |
| Product and desi information entered at the shipping provider | website shipment and wholesale |
| Customer handed the product to the carrier | deviations · three channels |
| Money refunded to the customer | deviations · two channels |

## 3 · Dropshipping diverges in only three places

The birth of the order, its being seen and the preparation decision are the same as for the company's
own product. The divergence is in three blocks: **in dropshipping the product does not come into
being** (the product is never there, the XML arrives), **in dropshipping the preparation is external**
(the one packing is the supplier, not the company) and **deviations** (the return risk is shared with
the supplier, the returning product stays off the books). So the difference is not in the order but on
the product and preparation side.

## 4 · No channel walks the whole line

The 176 events of the order line split across the channels like this:

| Channel | Events | What is missing |
|---|---|---|
| Marketplace | 88 | — |
| Website | 40 | physical preparation not dumped separately |
| Dropshipping | 16 | no stock, no party record |
| Wholesale | 19 | the order being seen, preparation, deviations |
| Retail | 7 | invoice, current account, shipping, return, customer |
| Sellers whose panel we cannot access | 6 | the order being seen, delivery tracking |

Retail skips almost the whole line. In wholesale everything between the order and the invoice is empty,
because the order has no record.

## 5 · The gaps standing on the line

**Those that could not be dumped because the information is with other people at the company:**

| Gap | Where it should have been |
|---|---|
| The money coming to the company, the commission being deducted | invoice |
| The physical fate of a return of one's own product | deviations |
| Customer message and marketplace question | between the preparation decision and the deviations; there is a single row |
| Marketplace rating and performance | deviations; there is a penalty, no rating |
| The record of the goods receipt | product comes into being; `stock inflow was written nowhere` is the gap itself |

**Those seen while moving onto the single surface, known but not yet dumped:**

| Gap | Where it should have been |
|---|---|
| The life of the website product after it is listed — update, deactivation, deletion | lives on the marketplace; the block describes only the marketplace and the XML |
| The website invoice diverging from the marketplace invoice | invoice; sent to the marketplace, there is no place to send it on the site |
| The site package being delivered to the customer | the shipment goes out · website; the delivery event exists only on the marketplace side |

These three stem not from a lack of information but from having been skipped in the dump. They await
being added as events; they were left here as a record that event storming is a living work.
