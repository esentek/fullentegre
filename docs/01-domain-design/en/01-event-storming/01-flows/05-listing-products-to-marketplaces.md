# Flow 5 — Listing one's own product to the sales channels

The process from a product being prepared to being put up for sale on the sales channels; including
approval, rejection, update and delisting. The channels are the marketplaces and the company's own
website.

This flow is the area where the marketplaces diverge most from one another. Each marketplace's
product life cycle, status set and what is editable differs. Exactly how each marketplace behaves is
not written here one by one; that detail will be handled when the marketplace boundary is worked on.

The behaviors described in this document come from the marketplaces worked with today, but the
measure is not four marketplaces: **what is described must remain valid even with fifty
marketplaces.**

---

## A · Who uploads the product

| Event | Who | Frequency |
|---|---|---|
| Product information sent to the sellers | us | rarely |
| Product uploaded to the seller's marketplaces | seller | rarely |

The product-upload work is done by the owner of each marketplace account themselves.

The sellers — both those whose panel we access and those we do not — upload the product themselves.
The company sends them only the main information: product images, price and product content. This
information goes via WhatsApp, and the photos, if needed, via email. They handle the rest on their
own marketplaces themselves.

In the company's own accounts, about four-fifths of the upload work is done by the boss, because they
have the content arranged the way they want. The operation does the rest.

## B · Preparing the product

| Event | Who | Frequency |
|---|---|---|
| Product images prepared | us | rarely |
| Product video prepared | us | rarely |
| User manual prepared | us | rarely |
| Prepared content gathered into a file | us | rarely |

These steps run entirely independently of the software and the integration. The product may be
resale, may consist of components, or may be a product the company manufactures itself; the
preparation stage is the same in all three.

The prepared image, text and manual are gathered into a file, but that file sits on the company's own
computer. It is not a shared or system-accessed place.

## C · Entering the marketplace

| Event | Who | Frequency |
|---|---|---|
| Logged into the marketplace panel | us | rarely |
| Product name, description, image entered | us | rarely |
| Barcode and code fields entered | us | rarely |
| Category selected | us | rarely |
| Marketplace returned the category's attribute list | marketplace | rarely |
| Attributes selected | us | rarely |
| Price entered | us | rarely |
| Product sent for approval | us | rarely |
| The same operation repeated from scratch on the other marketplace | us | rarely |

A product goes up for sale on at least two marketplaces. The same operation for the same product is
done from scratch on each marketplace. Category selection is also done separately on each
marketplace; according to the selected category the marketplace returns an attribute list, and that
list is filled in.

The barcode is not produced by the company, it is entered straight into the panel. The code fields
vary by marketplace: there are fields such as barcode, seller stock code, model code, variant, EAN
code. The barcode cannot be changed anywhere; the seller stock code can be changed on some
marketplaces and not on others.

The product title and description are generally kept the same across marketplaces. The price can
differ, because the commission the marketplace applies differs.

## D · Entering the website

| Event | Who | Frequency |
|---|---|---|
| Logged into the site panel | us | rarely |
| Product name, description, images entered | us | rarely |
| Stock code and barcode entered | us | rarely |
| Category selected | us | rarely |
| New category created | us | rarely |
| Brand selected | us | rarely |
| New brand added | us | rarely |
| Product attributes and extra attributes entered | us | rarely |
| Variants entered | us | rarely |
| Price, non-discounted and discounted price entered | us | rarely |
| Stock quantity entered | us | rarely |
| SEO information and personal tags entered | us | rarely |
| The display where the product will be listed selected | us | rarely |
| Product status selected | us | rarely |

On the site the category is not selected from a ready tree; the owner of the tree is the company. If
the category does not exist it is created, if the brand does not exist it is added. There is no
constraint like the mandatory attribute list the marketplace returns.

There is no approval process either. The moment the product status is selected, it is live.

Variants are used on the site; they are not used on the marketplaces, where each variant is opened as
a separate product.

There are fields the site wants that have no counterpart on the marketplaces: SEO information,
display selection, personal tag, and entering the non-discounted and discounted price separately.

The site has a bulk product upload capability; whether it is used today has not become clear.

## E · Approval

| Event | Who | Frequency |
|---|---|---|
| Product entered the approval process | marketplace | rarely |
| Marketplace reviewed the product | marketplace | rarely |
| Product approved | marketplace | rarely |
| Product put up for sale | marketplace | rarely |
| Product delisted on a violation finding | marketplace | rarely |
| Product stayed in the approval-process tab with a revision request | marketplace | rarely |
| Product revised and resubmitted for approval | us | rarely |
| Revised product put up for sale | marketplace | rarely |
| Product deactivated or delisted from the approval process | marketplace | rarely |
| A deactivated, delisted or approval-awaiting product was revised again and resubmitted for approval | us | rarely |
| Product entered the approval process again | marketplace | rarely |
| Product again not approved | marketplace | rarely |
| Product approved on one marketplace and not approved on the others | marketplace | rarely |
| Approval status tracked by navigating between panels | us | rarely |
| A delisted or deactivated product was in no way put up for sale | marketplace | rarely |
| A product that could in no way be put up for sale was added again as a product with a different barcode | us | rarely |

The approval process splits into two across marketplaces: some show that the product is in the
approval process, some do not show it at all — the product is sent and the result is awaited.

Non-approval is also not a single state. Two separate outcomes arise:

- **Revision needed.** The product stays in the approval process; correctable reasons such as the
  category being selected wrongly or a banned word in the description. It can be corrected and
  resubmitted.
- **Delisted.** The reasons vary. Some can be corrected and reopened, some can in no way be reopened;
  in situations like brand violation the product is closed entirely.

The path followed for products that can in no way be reopened is this: **the same product is created
from scratch with a different barcode and resubmitted.** This time the information is entered
correctly from the start. That is, the closed ad is not rescued, a new one is opened in its place.

The fate of the old ad varies by marketplace: on some it keeps staying in passive status, on some it
is deleted.

A product being approved on one marketplace and not approved on another is ordinary. Tracking is done
by navigating between panels; there is no single place showing which marketplace a product is in
which state on.

The approval time varies by marketplace: on some it concludes within the same day, on some it takes
two or three days.

## F · Update and delisting

| Event | Who | Frequency |
|---|---|---|
| Product information updated | us | rarely |
| Updated product sent for approval | us | rarely |
| Price and stock updated from the list row | us | very often |
| Product deactivated or moved to sold-out status because its stock ran out | marketplace | rarely |
| Product delisted on a violation finding | marketplace | rarely |
| Product taken off sale | us | rarely |
| Product deleted | us | rarely |
| Product archived | marketplace | rarely |

Every change made to product information puts the product back into approval.

The price and stock update is simpler work: it can also be done from the listed product row, without
entering the product detail. Even so, on some marketplaces this update does not go through directly
either and puts the product back into approval.

On the variant side the marketplaces support variants such as color and size, but the company has
chosen not to use this: **each variant is opened as a separate product.** This is not a requirement
but a preference — the sellers may have listed the same products with variants too. The same
product being listed without variants at the company and with variants at the seller has not caused a
problem to date.

Taking off sale and deleting behave differently by marketplace. On some marketplaces and for products
in some statuses the product is genuinely deleted, on some it is not, on some it stays in the archive.

---

## Hot spots

1. **The same work is done from scratch on each marketplace.** For a single product, the product
   name, description, image, code fields, category and attributes are re-entered on each marketplace.
   On the site the same work finishes in one go; this cost arises only on the marketplace side.

2. **The product life cycle is the area that diverges most among the marketplaces.** Status sets,
   whether approval is shown, what is editable, deletion and archiving behavior — all are different.
   Reducing them to a single common model is clearly hard in this flow.

3. **Approval tracking is done by navigating between panels.** Which marketplace a product is approved
   on, rejected on, awaiting revision on, does not appear on a single screen.

4. **Some closures cannot be undone.** Some delisted products can be corrected and reopened, some can
   in no way be reopened.

5. **Every update carries an approval risk.** Even a simple change to product information puts the
   product back into the approval process.

6. **The sellers' product uploading is not in the company's hands.** The company sends only the main
   information; how and when the listing is done stays with the seller. The information too goes not
   through the system but via WhatsApp and email.

7. **The product's main information sits on a single computer.** The image, text and manual are
   gathered into a file but that file is not in a shared place. Reaching the product's source
   information is tied to that machine.

8. **The closed ad is not rescued, a new one is opened.** For a product that cannot be reopened, the
   same product is created from scratch with a different barcode. This way the same physical product
   ends up with more than one barcode on the marketplace. The old ad does not disappear either: on
   some marketplaces it sits in passive status, on some it is deleted — so the same product's history
   stays in different places depending on the marketplace.

## Terms

| Term | Meaning |
|---|---|
| Barcode | The product's unchangeable identifier; entered into the panel by hand |
| Seller stock code | The code the seller gives themselves; changeable on some marketplaces |
| Category attribute list | The fields the marketplace wants filled in according to the selected category |
| Approval process | The stage in which the product is reviewed by the marketplace; not shown on some marketplaces |
| Revision | The non-approval state that requires the product to be corrected and resubmitted |
| Delisting | Taking the product off sale; some of it is reversible, some not |

## Open questions

No open question remained in this flow.
