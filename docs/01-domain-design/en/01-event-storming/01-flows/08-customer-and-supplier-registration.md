# Flow 8 — Customer and supplier registration

Where the parties of the business are registered today: sellers, wholesale customers, end customers
and suppliers.

This flow is short, because the company has no separate place used for this work. The parties' only
record sits in the invoicing integration. Because the invoicing integration is not an application
belonging to the company, its internal structure is not described here; only the behavior visible
from outside is written.

---

## A · The customer side

| Event | Who | Frequency |
|---|---|---|
| A seller wanting dropshipping service reached the company and said they wanted to sell the company's products | seller | rarely |
| A dropshipping seller was defined as a current account in the invoicing integration | us | rarely |
| Legal name, tax number and address information entered | us | rarely |
| Marketplace and website customer registered in the invoicing integration | invoicing integration | very often |
| Customer became a member of the website | customer | rarely |

Every party that buys product from the company is opened as a current account in the invoicing
integration. This covers the sellers whose panel we access, the sellers we do not, those doing
dropshipping, and those buying wholesale. The reason is the same for all: because the party issuing
the invoice is the company, the party needs to be defined there.

The definition is done by hand; legal name, tax number and address are entered.

End customers are not entered by hand. Because the marketplaces' and the site's APIs are connected to
the invoicing integration, as orders come the customer information drops there and the record is
formed there. On the site there is also membership; when a customer becomes a member the site's own
record is formed too, but that record and the record in the invoicing integration are not linked to
each other.

## B · The supplier side

| Event | Who | Frequency |
|---|---|---|
| A supplier the company sources products and materials from was defined in the invoicing integration | us | rarely |

The company is not only the selling party but also the buying party. Every item — resale product, raw
material, component, label, shipping bag — is bought from a supplier, and that supplier too sits in
the same invoicing integration.

The supplier record is formed in two ways: sometimes the company defines it itself, sometimes the
record drops on its own when the supplier issues an invoice.

On the customer side this second way does not exist. When a wholesale customer requests product,
because the party issuing the invoice is the company, the company has to open the record.

## C · The seller's marketplace account and API

| Event | Who | Frequency |
|---|---|---|
| Access to some sellers' panel was provided | seller | rarely |
| Some sellers did not want to give panel information | seller | rarely |
| API information obtained from the seller's panel | us | rarely |

The API information of sellers whose panel we access sits in the settings of the seller's own
marketplace panel. Because there is panel access, the settings are accessed too. On the company's
side there is no place where this information is gathered.

Access is not established with every seller. Some sellers do not want to give panel information; those
sellers' orders are not seen from the panel at all, the label comes via WhatsApp. The "sellers whose
panel we cannot access" level of the vision's three access levels arises from here.

---

## D · The company itself

The company is not only the record-keeping party, it is itself a party too. The company has a legal
name, tax number, address and contact information — just like a customer and a supplier. This
information is used in two places:

- As the issuing party on the invoice (every invoice has a seller's information)
- As the owner of the company's own marketplace API connections

The company is a `BusinessPartner` record and its role is `Owner`. What distinguishes it from the
other parties: in each installation there can be only one owner and this record cannot be deleted.

---

## Hot spots

1. **The parties' only record is external.** Seller, wholesale customer, end customer and supplier —
   all sit in the invoicing integration. On the company's own side there is no party record. The same
   finding as *the order's only record is the invoice* in flow 3, this time for the parties.

2. **The roles are not separated.** The seller whose panel we access, the seller we do not, those
   doing dropshipping and those buying wholesale sit in the same record type: current account. That
   the same party can have several roles at once was identified in flow 3; that distinction is absent
   here too.

3. **The seller's API information sits with the seller.** Access goes through the seller's panel; on
   the company's side there is no consolidated record showing which seller has an account on which
   marketplace.

4. **The company is not registered as a party.** The company too carries a legal name, tax number and
   address but has no party record on its own side. The issuing-party information on the invoice comes
   from the invoicing integration; the company information is not held anywhere.

## Terms

| Term | Meaning |
|---|---|
| Current account | The record opened in the invoicing integration for a party (customer or supplier); its debt and credit are held here |
| Supplier record | The counterpart in the invoicing integration of the party the company buys goods from |

## Open questions

- Are the party types separated from one another in the invoicing integration? Because the application does not belong to the company, its internal structure is not known.
- Can the same party be both a customer and a supplier? If so, is a single record formed?
- When the same person places an order from both the site and the marketplace, are two separate records formed?
- When ways part with a seller, what happens to the record — does it stay, is it closed?
- How is access to the seller's panel established, and what happens when it is cut off?
