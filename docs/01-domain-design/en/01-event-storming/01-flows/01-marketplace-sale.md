# Flow 1 — Marketplace sale

> [!NOTE]
> **Event names are identical in this folder and in [`02-timeline/`](../02-timeline/).** Every event
> dumped in the flows is placed at a time on the timeline; if the same work is written under two
> separate names in two flows, it appears as two separate events on the single surface and the
> matching breaks. For this reason an event name is not chosen loosely: a name used in one flow is
> used identically for the same work across all flows. When a name needs to change, it changes in
> both places together.

The process from a product being sold on the marketplace to the package reaching the customer or
closing with a return/cancellation. Described in its form today: there is no software in the middle,
everything is done from the panel and by hand.

---

## A · Access and the round

The day's work begins not with looking at orders but with logging into panels. Each seller's panels
sit in a separate browser; the round is repeated `seller × marketplace` times.

| Event | Who | Frequency |
|---|---|---|
| Marketplace login session dropped | marketplace | very often |
| Logged into the panel | us | very often |
| Verification code requested | marketplace | very often |
| Verification code entered | us | very often |
| Panel accessed | marketplace | very often |
| An overview of all sellers' all marketplaces was made | us | very often |
| The marketplace's order list was opened | us | very often |
| Orders awaiting approval were approved | us | rarely |
| Round completed | us | very often |
| Round restarted | us | very often |

The session dropping is not something we do. The marketplaces, citing security, close the session on
their own after a certain time, so every morning the login and verification step is done over again
for each account.

On each panel the order list is opened and new orders are seen. The orders of marketplaces awaiting
approval are also approved at this time.

The round does not end with one pass: by the time the last seller is reached, a new order may have
dropped for the first seller, so it needs to be looked over from the start.

## B · The birth of the order

Almost all the events in this section happen outside us. We see only the result.

| Event | Who | Frequency |
|---|---|---|
| Customer placed an order | customer | very often |
| Order created on the marketplace | marketplace | very often |
| On some marketplaces the order dropped into approval | marketplace | rarely |
| Some marketplaces' order was auto-approved | marketplace | rarely |
| Dispatch deadline started | marketplace | very often |
| On some marketplaces the cargo code was created | marketplace | very often |
| Marketplace stock deducted | marketplace | very often |
| Marketplace sent an order notification | marketplace | very often |
| Order seen | us | very often |

For orders of marketplaces such as N11 and Pazarama, approval is asked first; if approval is not
given, the order is cancelled. On the others the order exists the moment it drops, no approval is
asked.

The moment the cargo code is born also changes by marketplace: on some the code is created as the
order is created, on some when we say prepare the package.

The marketplace notification goes to the account's own email address. Because that mailbox is not
always with us, in practice the way of learning of an order is not the notification but the morning
round.

## C · The preparation decision

| Event | Who | Frequency |
|---|---|---|
| Any marketplace's order was opened | us | very often |
| Products in Yazan Teknoloji's shop were selected | us | very often |
| Carrier changed | us | rarely |
| Carrier change rejected | marketplace | rarely |
| A waiting period arose after the carrier change | marketplace | rarely |
| Customer requested a specific carrier | customer | rarely |
| Order taken into processing / package created / approved | us | very often |
| Some orders' packages were detected as needing to be split | us | rarely |
| Package split | us | rarely |
| A separate cargo code was created for each split package | marketplace | rarely |
| On some marketplaces the order was auto-packed by the marketplace | marketplace | very often |
| Customer question read | boss | rarely |

For preparation, a marketplace's order is opened and the products in the company's own shop are
selected from inside it; products the seller sells from elsewhere stay outside this flow.

Taking into processing, creating a package and approving are the different names of the same work on
the marketplaces. Whichever is done, the order becomes ready for dispatch; it is not a separate step.

Splitting a package has no fixed reason. The panel offers this option, the operation makes the
decision: the products may be coming out from different places, the customer may have asked for parts
to a different address or with a different carrier. What matters by design is not the reason for the
split but that an order is splittable.

The split packages stay under the same order number, but appear separately in the marketplace panel.

## D · Physical preparation

| Event | Who | Frequency |
|---|---|---|
| Shipping labels printed | us | very often |
| Labels grouped by hand on the table by product and quantity | us | very often |
| Started from the largest and easiest-to-prepare group | us | very often |
| Product taken off the shelf | us | very often |
| Product packed | us | very often |
| Label stuck on the package | us | very often |
| Group finished, moved to the next group | us | very often |

The grouping is done today on paper, around the table. The panels' grouping by barcode is not
enough: a product with the same content may be listed under different barcodes.

## E · Breaking down a prepared package

| Event | Who | Frequency |
|---|---|---|
| A prepared package was detected as needing to be broken down | us | rarely |
| A prepared package was broken down | us | rarely |
| Some marketplaces did not allow the package to be broken down | marketplace | rarely |
| The package's cargo code became invalid | marketplace | rarely |
| The label became invalid | marketplace | rarely |
| The carrier could not read the old label | carrier | rarely |
| Package re-prepared | us | rarely |
| New label printed | us | rarely |

A prepared package may need to be broken down. On some marketplaces this is no problem at all; some
marketplaces do not allow the package to be broken down; on some the cargo code changes when the
package is broken down and the label stuck on the package becomes invalid. In the last case the
problem is understood only when the carrier tries to scan the package.

## F · Shipping

| Event | Who | Frequency |
|---|---|---|
| Carrier arrived | carrier | very often |
| Shipping label scanned | carrier | very often |
| Package received | carrier | very often |
| Package entered transit | carrier | very often |
| The day's cargo went out | carrier | very often |
| A new order came after the carrier left | customer | very often |
| Order left to the next day because the dispatch deadline allowed | us | very often |
| Package taken to the cargo branch because the deadline expired during the day | us | rarely |
| Package delivered to the customer | carrier | very often |
| Delivery information received from the marketplace | marketplace | very often |

Cargo goes out twice a day. Which carrier comes to the door depends on the volume of work: if a
carrier is not given enough shipments in a day, that carrier does not come.

When a package is split, each package keeps its own order number while advancing with its own package
number and cargo number.

## G · Deviations

| Event | Who | Frequency |
|---|---|---|
| Dispatch deadline exceeded | marketplace | rarely |
| Penalty issued | marketplace | rarely |
| Customer cancelled the order | customer | rarely |
| Order cancelled because stock was not on hand | us | rarely |
| Cargo lost the package | carrier | rarely |
| Contacted the carrier by hand | us | rarely |
| Package could not be found | carrier | rarely |
| Marketplace refunded the money to the customer | marketplace | rarely |

## H · Return and missing item

The return side is handled not by the operation but by the person following the panel.

| Event | Who | Frequency |
|---|---|---|
| Customer created a return request | customer | rarely |
| Return request reviewed | boss | rarely |
| Return request accepted | boss | rarely |
| Return request rejected | boss | rarely |
| Customer handed the product to the carrier | customer | rarely |
| Return package reached us | carrier | rarely |
| Marketplace added the stock back on its own | marketplace | rarely |
| Customer created a missing-item request | customer | rarely |
| Shipping label created for the missing item | us | rarely |
| Missing item sent | us | rarely |

After a return or cancellation the marketplace adds the stock it deducted back on its own.

The missing-item request originates from us: one of the parts that should have gone into the package
went out missing. This is the only case in marketplace orders where we produce the cargo code.

## I · Invoice

| Event | Who | Frequency |
|---|---|---|
| Marketplace awaited the invoice | marketplace | very often |
| Invoice issued | invoicing integration | very often |
| Invoice sent to the marketplace | invoicing integration | very often |
| Micro-export shipment's shipping label not printed because its invoice was not issued | marketplace | rarely |

The invoice is not issued by hand. When the order drops, the invoicing integration (Bizim Hesap)
issues the invoice and sends it to the marketplace's API. The legal period is one week from the order
date, but in practice it is not waited for.

The only exception is micro export. There the shipping label cannot be printed before the invoice is
issued. In micro export, cancellation and return are not covered, out of scope.

## J · Stock

| Event | Who | Frequency |
|---|---|---|
| Marketplace stock updated by hand | us | very often |
| The sold product's stock outflow was written nowhere | us | very often |
| Low stock level reached | us | rarely |

Stock is not distributed among the marketplaces. However many are on hand, that number is written to
each marketplace, and as sales happen all of them are pulled down together. This is a deliberate
choice: distributing would restrict sales. In return, continuous and fast stock synchronization
becomes mandatory.

Low stock threshold: 3 units.

The sold product leaving the shelf is written nowhere. The number written to the panels tells the
quantity remaining on hand; there is no record of how that quantity was reached.

## K · Orders of sellers whose panel we cannot access

These sellers came to the company themselves: *"let us list your products, we'll send you the cargo
code, you ship it."* Neither their panels nor their APIs are with us.

| Event | Who | Frequency |
|---|---|---|
| A seller whose marketplace is not with us saw the order on their own panel | seller | very often |
| Seller sent the shipping label via WhatsApp | seller | very often |
| The label was printed out | us | very often |
| Product prepared and packed | us | very often |
| Package handed to the carrier | us | very often |
| Seller reported a delivery problem | seller | rarely |

The cargo code is given by the seller, we do not produce it. No delivery tracking is done for these
orders; if there is a problem the seller reports it, and then it is looked into.

The same sellers sometimes buy wholesale instead of ordering (*"send 100, we'll prepare them from
here."*). In that case the flow leaves here and moves to the wholesale sale flow.

---

## Variations

A summary of behaviors that change by marketplace. Not a rule; they cannot be the foundation of the
design.

| Varies | Observation |
|---|---|
| Order approval | Some ask for approval, and the order is cancelled if not approved; some never ask |
| The moment the cargo code is born | As soon as the order drops / once the package is prepared / once the order is approved |
| Packing requirement | On some, packing is required for the cargo code; on others it is not |
| Automatic packing | On some, a setting that can be turned on |
| Breaking down the package | Some allow it, some do not, on some the cargo code changes |
| Carrier change | Not every conversion is possible; whether it is possible is learned by trying |
| Waiting after a change | After the carrier is changed, no new operation is accepted for a few minutes |
| Label template | Some make their own template mandatory; on others our own label can be printed |
| Status set | The statuses shown on the panel and the statuses the API returns are not the same set |
| Technical surface | Different services of the same marketplace may return different information |
| Special order types | Types like pickup-point orders may not appear in the normal order list |
| Dispatch deadline | Each marketplace has its own period and cutoff time; it cannot be assumed fixed |

## Hot spots

1. **Prepared and unprepared get mixed up.** When some marketplaces auto-pack orders, the prepared
   packages appear in the same status as the newly arriving ones. Today it is separated by a date
   filter and by counting. When fifty orders arrive on top of a hundred, this method does not work.

2. **Pick grouping is done by hand.** Labels are physically separated on the table; the panel cannot
   provide this because a product with the same content may be under different barcodes.

3. **Breaking down a prepared package.** Some marketplaces do not allow it, on some the cargo code
   changes and the stuck label becomes invalid. This is understood only when the carrier cannot scan
   the package.

4. **An order arriving after the carrier left.** If the deadline expires during the day the package
   is taken to the cargo branch; if the deadline allows, the order is left to the next day.

5. **The session and verification round.** Repeated every morning for each account and it delays the
   start of the work.

6. **Cargo goes out two separate ways:** the marketplace's own agreement and the intermediary
   shipping provider. The company has no agreement with any carrier; it has become a member of the
   intermediary provider too, and uses it by topping up a balance. Every shipment other than a
   marketplace order goes out from the intermediary provider.

## Terms

The business's own words appearing in this flow. The glossary document will compile these; their
English counterparts in the code will be determined there.

| Term | Meaning |
|---|---|
| Round | Walking through each seller's each marketplace panel in turn |
| Dispatch deadline | The period the marketplace grants to hand the order to the carrier; exceeding it incurs a penalty |
| Package | The physical unit handed to the carrier; it gets its own cargo code |
| Package split | An order being split into more than one package |
| Cargo code | The tracking number for the package produced by the marketplace |
| Carrier | The carrier that physically transports the package. The company has no direct agreement with any; in marketplace orders the marketplace assigns the carrier |
| Taking into processing · packing · approving | The different names of the same work on the marketplaces; makes the order ready for dispatch |
| Automatic packing | The marketplace making the order ready for dispatch on its own |
| Pick grouping | Separating labels by product and quantity and preparing them in turn |
| Missing-item request | The request the customer opens when one of the parts that should have gone into the package went out missing |
| Low stock | Stock that has dropped below 3 units |
| Micro export | An order type going abroad; its label cannot be printed before an invoice is issued |
| Invoicing integration | The external application that issues the order's invoice and sends it to the marketplace (Bizim Hesap) |
| Seller | The party that lists our product in their own marketplace account; is also the company's customer |

## Open questions

- On marketplaces that ask for approval, how long does it take for the order to be cancelled if approval is not given?
- Which marketplaces allow cancellation after handing to the carrier?
- How does the exchange process work? Does it run separately from the return?
- Are partial return and partial cancellation possible? Can only one of the split packages be returned?
- The cargo loss and damaged-delivery process is tracked by whom, in what steps?
