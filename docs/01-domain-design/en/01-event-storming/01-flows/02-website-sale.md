# Flow 2 — Website sale

The process from an order coming through the company's own website to its reaching the customer or
closing with a cancellation/return. The site runs on a ready e-commerce platform, while the shipping
side runs through an intermediary shipping provider.

This flow diverges significantly from the marketplace sale; the differences are gathered separately
at the end of the file.

---

## A · The arrival and seeing of the order

The website round is done in the second half of the day: first all sellers' all marketplace orders
are seen and prepared, then the site panel is moved to.

| Event | Who | Frequency |
|---|---|---|
| Customer placed an order from the site | customer | very often |
| Order created on the site | site | very often |
| Site showed a notification | site | very often |
| Site deducted its stock on its own | site | very often |
| The site's order list was opened | us | very often |
| Those in "approved" status on the site were counted as new orders | us | very often |
| Order detail opened | us | very often |
| Customer information read | us | very often |
| Order label printed | us | rarely |

The order list contains the order number, order note, name, order status, payment type and device
information.

The order drops in **approved** status. The platform supports an "awaiting approval" status too but
the system is set to approved. The other statuses: preparing, in sourcing, handed to carrier,
delivered, cancelled, awaiting payment, and three customizable statuses.

There is no status tab on the panel. The order status is selected by hand from a field in the order
detail. The order should be pulled from approved to preparing, but because the panel is not handy for
this, in practice it is not done; new and prepared orders sit in the same status.

Customer information is not masked: address, phone, email and, if entered, national ID number appear
as they are.

The "print order label" option is not a shipping label; it is a document printed to convey order
information to the customer.

The platform supports bank transfer and cash on delivery, neither of which is used at the moment.
Which status the order drops in is also determined from a setting; "awaiting payment" can be selected
but is not preferred. There are definitions that affect the amount, such as coupon, discount and
installment.

Physical preparation runs the same as for marketplace orders; there is no separate arrangement.

## B · Shipping

| Event | Who | Frequency |
|---|---|---|
| Moved from the site panel to the shipping provider | us | very often |
| Connected site selected, orders listed | us | very often |
| A shipping-provider shipment was created from the listed orders | us | very often |
| The carriers' prices were requested from the shipping provider | us | very often |
| Carriers returned prices | shipping provider | very often |
| Carrier selected | us | very often |
| Shipping label created | shipping provider | very often |
| Label printed | us | very often |
| Label stuck on the package | us | very often |
| Shipping fee deducted from the balance | shipping provider | very often |

The shipping provider is reached from the "applications" section of the site panel. On the shipping
provider's side, when the connected site is selected, the orders that dropped to the site are listed.
The shipment is created from that list; then the carriers' prices are requested in bulk and the price
five or six carriers gave for that package comes back. Once a carrier is selected the label is
created.

For a shipment created from the list, no product and desi information is entered; the order
information comes ready from the site.

**A shipping label cannot be obtained from the site panel.** Whichever way is chosen, going to the
shipping provider is mandatory.

For the shipping fee a balance is topped up in advance at the shipping provider; when the carrier is
selected it is deducted from that balance. The company has no agreement with the carriers or with the
intermediary shipping provider — a membership was taken out and it is used by topping up a balance.

The shipping fee is not paid by the customer, the company covers it. This is a sales policy and is
determined from the site settings.

The cargo can also be handed over in person (like taking it straight to the cargo branch), but this
is not the usual way.

There is no dispatch deadline here, and no one issuing a penalty. What drives dispatching the order
the same day is customer expectation.

## C · Package split

| Event | Who | Frequency |
|---|---|---|
| The order was seen as needing to be split | us | rarely |
| A cargo code was obtained for the order coming from the site, counted as one package | us | rarely |
| A new shipment was created by hand at the shipping provider | us | rarely |
| Customer address copied by hand | us | rarely |
| Product and desi information entered at the shipping provider | us | rarely |
| Second cargo code obtained | shipping provider | rarely |
| Remaining products sent with the second package | us | rarely |
| The second package did not appear on the site | site | rarely |

There is no package-split operation on the site. The split is done entirely by hand: a cargo code is
obtained from the shipping-provider counterpart of the order coming from the site and that is counted
as one package, and for the remaining products a shipment is created from scratch on the shipping
provider.

In the shipment created from scratch, no information comes from the site: the customer's address, and
the product and desi information, are all entered by hand. In the first shipment created from the
list, none of these is needed.

The split reason is usually that the package contains products coming out from different places or
that the customer asked for a split.

The cargo tracking of the incoming order splits in two. The first package appears both on the site
and at the shipping provider; the second package, created by hand, sits only at the shipping provider
and never drops to the site. To learn the status of a single order, two separate panels must be
looked at.

## D · Delivery information

| Event | Who | Frequency |
|---|---|---|
| Website orders handed to the carrier | us | very often |
| Carrier reported the status to the shipping provider | carrier | very often |
| Shipping provider reflected the status to the site | shipping provider | very often |
| Order status updated on the site | site | very often |
| Package delivered to the customer | carrier | very often |

The site gets the cargo status not directly from the carrier but from the shipping provider. Because
there is one more intermediary in the chain, the information comes delayed: after the package is
handed to the carrier the status does not immediately become handed-to-carrier, and the delivery
information is not reliably reflected either.

## E · Cancellation and return

| Event | Who | Frequency |
|---|---|---|
| Customer cancelled the order from the site | customer | rarely |
| Cancellation notification dropped to the site | site | rarely |
| Cancellation approved | us | rarely |
| Site added its stock back on its own | site | rarely |
| Money refunded to the customer | us | rarely |
| Cargo code sent to the customer for the return | us | rarely |
| Customer handed the product to the carrier | customer | rarely |
| Customer requested a cancellation by phone | customer | rarely |

The customer enters the site with the order number or their membership and cancels the order; the
notification drops to the site and is approved. The refund is done through the bank's virtual POS.

There is no separate process for returns. A cargo code is sent to the customer and they are asked to
ship the product with that code; it is not sent to the cargo door.

When the cancellation comes from the site, the site adds its stock back on its own. If the customer
requests a cancellation by phone, or the product comes back from outside the site, the site does not
learn of it; the stock is not updated.

## F · Invoice

| Event | Who | Frequency |
|---|---|---|
| Invoice issued | invoicing integration | very often |

The site is connected to the same invoicing integration (Bizim Hesap) as the marketplaces. As soon
as the order drops the invoice is issued automatically; there is no operation done by hand.

## G · Stock

| Event | Who | Frequency |
|---|---|---|
| Stock quantity entered | us | rarely |
| Site deducted its stock on its own | site | very often |
| Site stock updated by hand | us | very often |
| The sold product's stock outflow was written nowhere | us | very often |

The site's stock is entirely independent of the marketplaces. A number is entered into the site on
its own and the site decreases this number only with its own sales.

When there is a sale on the marketplace, the site does not know of it. When a product runs out or
drops, the site stock is reduced by hand.

## H · Customer

| Event | Who | Frequency |
|---|---|---|
| Customer became a member of the website | customer | rarely |
| Customer's past orders viewed | us | rarely |
| Contacted the customer by phone | us | rarely |

There is membership on the site. The record of a customer who has shopped before can be entered and
all the information they gave reached.

Phone contact is established when there is something unclear in an order, when the package needs to be
split, or when an unusual situation arises.

---

## Differences from the marketplace sale

| Topic | Marketplace | Website |
|---|---|---|
| Order statuses | There are status tabs, the flow runs through statuses | No status tab, the status is a field selected by hand |
| Customer information | Masked, phone usually does not come | Every piece of information the customer entered is open |
| Cargo code | The marketplace produces it | The intermediary shipping provider produces it, the carrier is chosen by looking at the price |
| Carrier selection | The marketplace assigns it, we try to change it | We choose from the start |
| Label | Can be obtained in bulk from the panel | Cannot be obtained from the panel, going to the shipping provider is mandatory |
| Package split | Exists in the panel, split packages are tracked in the same place | Not in the panel, done by hand, the second package appears only at the shipping provider |
| Delivery information | Comes from the marketplace | Via the shipping provider, intermediated and delayed |
| Invoice | Same invoicing integration, automatic | Same invoicing integration, automatic |
| Dispatch deadline | Exists, penalty if exceeded | None |
| Return | The marketplace's return process runs | No process, a cargo code is sent to the customer |

## Hot spots

1. **The split order's tracking scatters across two panels.** The first package appears both on the
   site and at the shipping provider, the second package created by hand only at the shipping
   provider. To see where the whole order is, two separate panels must be looked at.

2. **Stock lives in two separate places.** The site's stock is independent of the marketplaces. A
   product sold on the marketplace can keep being sold on the site; the correction is done by hand.

3. **Prepared and unprepared are not separated.** The order should be pulled to preparing status but
   because the panel is not handy for this it is not done. A different-cause form of the same problem
   on the marketplace side.

4. **The cargo status passes through two intermediaries.** Carrier, shipping provider, site. Each step
   adds delay; even the handed-to-carrier information is not reflected instantly.

5. **The panel is abandoned for the shipping label.** The order is in one place, the label in another.

## Terms

| Term | Meaning |
|---|---|
| Carrier | The carrier that physically transports the package. The company has no direct agreement with any |
| Shipping provider | A cargo provider that hosts several carriers within it; for a shipment it gathers all their prices, lets the most suitable be chosen, and produces the label. The company has no agreement with this either — there is a membership, a balance is topped up |
| Connected site | The shipping provider's definition of the e-commerce site it pulls orders from |
| Shipment | The shipping-provider counterpart of a package |
| Bulk price fetch | Asking several carriers' prices for a shipment at once |
| Balance | The amount topped up in advance at the shipping provider, from which the shipping fee is deducted |
| Order label | Not a shipping label; a document printed to convey order information to the customer |
| Order status | The stage the order is at on the site; not a tab, a field selected by hand |
| Invoicing integration | The external application that issues the invoice for both marketplace and site orders (Bizim Hesap) |

## Open questions

- How are coupon, discount and installment defined, and in what order do they affect the amount?
- If bank transfer and cash on delivery are opened in the future, who will control the money, at which step?
