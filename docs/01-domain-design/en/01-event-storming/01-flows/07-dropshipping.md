# Flow 7 — Dropshipping

Selling a product in someone else's warehouse through our own marketplace accounts: from the product
arriving as XML to the order being passed to the supplier, and to the return.

This flow differs from the others in one place. The order side runs by hand today and can be dumped.
Putting non-dropshipping products on the marketplaces by hand is possible; putting dropshipping
products up, on the other hand, has no manually feasible counterpart: with an XML link in hand, the
only thing that can be done without software is to copy the products one by one and paste them into
the panel. With thousands of products and prices moving daily, there is no counterpart to this. That
is why section D has no events; only what happens outside, whatever we do, is written.

The source of this document is this: out of the three thousand products returned from the XML, five
were added to the system by hand and put up for sale on the marketplaces, and the process was learned
through these five products. How the order is passed to the supplier, how the cargo code is used, how
the return works is known from here. That is, the described process has been lived; what does not run
is not the process but its scale.

---

## A · Supplier and access

| Event | Who | Frequency |
|---|---|---|
| Supplier published its product catalog as XML | supplier | very often |
| A dealership agreement was made with the supplier | us | rarely |
| Supplier defined a dealer-specific XML link | supplier | rarely |
| XML link obtained | us | rarely |
| Periodic fee paid to the supplier | us | rarely |
| Working with the supplier was abandoned | us | rarely |

The dropshipping product comes from wholesaler firms that publish their catalog as XML. These firms
have their own websites and publish the XML there. Two suppliers have been worked with to date and
one was abandoned; the number may be in the dozens in the future.

Access is of two kinds. Some suppliers give everyone the same link; whoever becomes a dealer and pays
the fee uses that link. Others give a link defined only for that dealer. Neither requires a key or
password. The link is fixed — it is obtained once and the same address is used continuously.

The payment form varies by supplier: monthly, yearly or per package.

The supplier knows we sell; the sale is already made through the dealership.

## B · The content of the XML

| Event | Who | Frequency |
|---|---|---|
| A product list came from the XML | supplier | very often |

The fields that come are generally these: product name, description, image, barcode, stock code,
stock quantity, price, category, brand. The variant varies by supplier: some have a variant field but
it comes empty, some send with variants.

The tag names are different at each supplier. There is no common XML standard. If ten suppliers were
worked with, all ten structures would be separate from one another.

The price is not a single thing. One supplier sends a single VAT-inclusive price directly. Another
sends several prices: non-discounted price, listing price, discounted price, VAT-exclusive price.
Which field is which is understood from the field name; the company takes the listing price from
among these and sets its own price accordingly. Which field to take is determined separately for each
supplier.

The stock comes as a real quantity.

The category is the supplier's own category; it has nothing to do with the marketplace category.
Moreover it does not even come as a tree — there is one main category and one subcategory, with
hundreds of products under it.

The barcode field comes as the product's barcode and, because it is unique per product, is used in
place of an identifier. But the same product can come with a different barcode value at another
supplier.

The number of products in the file is generally between 1,500 and 3,000, and is sometimes 10,000. The
number is not fixed because the supplier is constantly adding and removing products.

## C · The XML changing

| Event | Who | Frequency |
|---|---|---|
| Supplier updated the XML | supplier | very often |
| A product's price changed | supplier | very often |
| A product's stock changed | supplier | very often |
| A new product added to the XML | supplier | very often |
| A product left the XML | supplier | very often |
| A product that left the XML came back | supplier | rarely |

According to the supplier, the XML is updated two or three times a day. It is not known for sure, and
the supplier gives no commitment either.

There is no way to know it changed without looking. There is no notification, no field saying "this
changed". The XML always shows the full current list.

Price and stock change the most; price moves daily. But everything can change: name, description,
image.

A product leaving the list carries no meaning on its own. The reason does not come — whether the stock
ran out, it was taken off sale, or it is temporary is unclear. A product that left sometimes comes
back later.

No discrepancy has arisen to date between the stock in the XML and the real stock the supplier has.

On the price side, timing makes a difference. If the price has changed between the moment the order
drops to the company and the moment it is passed to the supplier, the valid one is the current price;
a purchase cannot be made on the price of two days ago. The price sold to the customer is fixed, the
price paid to the supplier is volatile.

## D · Putting the product on the marketplaces

There are no events in this section. Apart from the trial made with five products, the listing side
does not run; that trial too was not a process but a manual entry made to learn the process.

Even so, there are two things that come from outside and remain valid whatever we do:

- **Coming from the supplier does not mean it is sellable.** Brand-owner firms reached out saying "you
  cannot sell this product", whereas the product had come from a legitimate XML supplier. Most likely
  the supplier does not know either.
- **The same product exists at more than one supplier.** Because the product name and description come
  differently, it cannot be matched; whether the same product has been listed twice is not known.

The approval, revision and delisting side works as in flow 5.

## E · When an order comes

| Event | Who | Frequency |
|---|---|---|
| Order created on the marketplace | marketplace | very often |
| Order created on the site | site | very often |
| On some marketplaces the cargo code was created | marketplace | very often |
| Cargo code created at the shipping provider | shipping provider | very often |
| Logged into the supplier's site | us | very often |
| Ordered products added to the cart | us | very often |
| Payment made to the supplier | us | very often |
| Cargo code entered at the supplier | us | very often |
| A separate cargo code obtained for each supplier | us | rarely |
| Payment email came | supplier | very often |
| Supplier prepared the package | supplier | very often |
| Supplier shipped the package with our cargo code | supplier | very often |

The order drops from the marketplace or the site; up to here it is the same as flows 1 and 2. The
divergence begins after the cargo code is obtained.

The cargo code is, if the order came from the marketplace, the marketplace's code; if it came from
the site, the code created through the shipping provider. For a dropshipping order coming from the
site, the path in flow 2 is followed: Yazan Teknoloji creates a shipment at the shipping provider,
enters the product and desi information, chooses the carrier from among the prices that come back,
and the fee is deducted from the balance.

Then a member login is made to the supplier's site, the products to be ordered are added to the cart,
payment is made by credit card and, as the last step, the cargo code is entered. The supplier
prepares and ships the package with that code. The ordering method is different at each supplier.

On the supplier's site no information about the customer is entered; the only thing entered is the
cargo code. The recipient and address information is carried inside the code, the supplier does not
see the customer.

If the same order contains products from two different suppliers, the package-split situation in flow
1 arises: a separate cargo code is obtained for each supplier and the order goes out as two separate
packages from two separate places. The extra shipping cost per order also arises from here.

No separate approval comes back. The only thing that comes is the payment email. Whether the product
has actually been shipped is understood only from the cargo movement.

The company appears as the sender on the package; the party that listed and sold the product is the
company. The customer also reaches the company.

Tracking is done from the marketplace or the shipping provider, because the cargo code is the
company's own code.

## F · Money

| Event | Who | Frequency |
|---|---|---|
| Periodic fee paid to the supplier | us | rarely |

There are two separate payments. One is the periodic fee paid for access — monthly, yearly or per
package. The other is the product cost paid on each order; it is paid by credit card as orders come
and appears within the order flow in section E.

## G · Return

| Event | Who | Frequency |
|---|---|---|
| Customer handed the product to the carrier | customer | rarely |
| Supplier did not accept the return | supplier | rarely |
| Supplier covered part of the return | supplier | rarely |
| Supplier paid the return amount to the company | supplier | rarely |
| Money refunded to the customer | us | rarely |
| The returned product stayed at the company | us | rarely |
| The product on hand was sent in a new order | us | rarely |

This is the most troublesome place in the flow and it varies from supplier to supplier. One supplier
absolutely does not accept returns, the product stays at the company. Some suppliers agree to cover
part of the return.

The supplier that accepts the return pays the amount to the company, and the company pays the
customer. That is, the money skips two stops. In the end the return cost mostly stays with the
company; even though the product never passed through the company's hands, the return comes to the
company.

The product staying at the company is not thrown away. When a new order comes for the same product,
the product on hand is sent without going to the supplier at all. That is, product stays on hand but
that product has no stock record anywhere.

## H · Marketplace and dispatch deadline

The marketplaces allow dropshipping, they place no separate constraint on it.

The dispatch deadline has not caused a problem to date because the company sets the period itself.
While one-day or same-day shipping is chosen for its own products, two days is chosen for dropshipping
products.

---

## Hot spots

1. **The XML change is not reported.** The supplier always publishes the full current list; there is
   no field or notification saying what changed.

2. **A product leaving the list is meaningless.** No reason comes; stock running out, being taken off
   sale and temporarily disappearing all look the same. A product that left can also come back.

3. **Every supplier's XML is different.** The tag names, the number and meaning of the price fields,
   the category structure vary by supplier. There is no common standard.

4. **The category is the hardest place.** The supplier's own category comes, it has nothing to do with
   the marketplace category and does not even come as a tree; hundreds of products sit under one main
   and one subcategory.

5. **The barcode is not the product's identity.** What the incoming value is the barcode of is not
   known, only that it is unique in that supplier's list. The same product comes with a different
   value at another supplier.

6. **Whether the same product has been listed from two suppliers at once is not known.** Because the
   name and description come differently, the matching does not hold.

7. **The supplier is not a guarantee of sellability.** For a product coming from a legitimate
   supplier, the brand-owner firm can object, and the supplier does not know of it either.

8. **Passing the order to the supplier is manual and runs differently at each supplier.** Each has its
   own site, its own cart, its own payment step.

9. **No approval comes back from the supplier.** Apart from the payment email there is no confirmation;
   whether the product has been shipped is understood from the cargo movement.

10. **The return risk is with the company.** Even though the product never passed through the company's
    hands, the return comes to the company; some suppliers do not accept returns at all.

11. **The sale price is fixed, the purchase price is volatile.** The price is fixed the moment the
    order drops, but the payment to the supplier is made later and the price at that moment is valid.
    The difference between the two stays with the company.

12. **The product on hand is off the books.** The returned product stays at the company and is sent
    from there in a new order, but its stock is not held. That is, the supplier is not gone to for that
    order and this has no counterpart anywhere.

## Terms

| Term | Meaning |
|---|---|
| XML supplier | A wholesaler firm that publishes its product catalog as XML |
| Dealership | A sales relationship established with the supplier, based on a periodic fee |
| Dealer-specific link | The XML address the supplier defines for that dealer alone |
| Supplier category | The supplier's own category name; unrelated to the marketplace category |
| Supplier barcode | The value that comes in the XML's barcode field, unique per product |
| Periodic fee | The monthly, yearly or per-package amount paid for access to the supplier |

## Open questions

- How will variants be handled in an XML that comes with variants? In flow 5 the company prefers to
  open variants as separate products; does this preference apply to a product coming with variants
  from the supplier?
- The stock of a product that was returned and stayed on hand is not held. Because this quantity does
  not appear anywhere, it has no relation to the stock the supplier reports. Will this be handled in
  this flow, or elsewhere?
- If a difference arises between the real stock the supplier has and the stock in the XML, when will
  this be understood? It has not arisen to date but the possibility remains.
