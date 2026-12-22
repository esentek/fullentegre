# Customer and Company Management

- **Date:** 2026-12-01
- **Screen:** Company information, API connections, add customer, customer list
- **OpenSpec change:** `03-musteri-ve-sirket-yonetimi`

## What was requested

The company record (the Owner role) being created via seed, adding/listing
customer accounts, viewing/editing company information, managing API connections
to 9 marketplaces and shipping services (Trendyol, Hepsiburada, N11, Pazarama,
Amazon, İdefix, PttAVM, IdeaSoft, Kargonomi). Turning the desktop sidebar into a
nested menu structure.

## What was done

> At this stage the context's name was `party` / `Party` / "taraf" (party). At
> the end of the stage the term changed to `partners` / `BusinessPartner` / "iş
> ortağı" (business partner) (ADR-0037, glossary), and the layout was reorganized
> in stage 03 (ADR-0040). The lists below show the **current state**.

**BusinessPartner module — domain (`modules/partners/internal/domain/`):**

- `business_partner.go` — BusinessPartner aggregate: Title, TaxOffice, TaxNumber,
  ContactName, ContactPhone, ContactEmail, Address, Active, Role; the
  NewBusinessPartner constructor and validation (rejecting an empty title)
- `role.go` — BusinessPartnerRole value object: the Owner, Customer, Supplier,
  Seller, WholesaleCustomer constants
- `business_partner_test.go` — unit tests

**BusinessPartner module — application (`modules/partners/internal/application/`):**

- `port.go` — BusinessPartnerRepository outbound port: Create, FindByID,
  FindOwner, List, Update, Delete, ExistsByTaxNumber
- `response.go` — BusinessPartnerResponse, CustomerList, and the domain →
  response conversion
- `command/create_business_partner_handler.go` — the single-owner constraint,
  tax-number uniqueness
- `command/update_business_partner_handler.go`
- `command/deactivate_business_partner_handler.go` — the company record cannot
  be deactivated
- `command/delete_business_partner_handler.go` — the company record cannot be
  deleted
- `query/get_owner_handler.go`, `query/get_business_partner_handler.go`,
  `query/list_customers_handler.go`
- `command/handlers_test.go`, `query/handlers_test.go` — unit tests

**BusinessPartner module — infrastructure (`modules/partners/internal/infrastructure/`):**

- `business_partner_repository.go` — PostgreSQL repository: 7 methods, filtering
  by seller identity; invalid UUID text is converted to 404 (SQLSTATE 22P02)
- `repository_test.go` — integration tests (testcontainers)

**BusinessPartner module — API (`modules/partners/internal/api/`):**

- `server.go` — the route table and the handler bundle: POST /business-partners,
  GET /business-partners, GET /business-partners/owner,
  GET/PUT/DELETE /business-partners/:id, PUT /business-partners/:id/deactivate

**BusinessPartner module — facade (`modules/partners/module.go`):**

- The module's composition root: the repo and handlers are set up here. SeedOwner
  (the seed company record) and FindByID (the gateway method)

**Account module — domain (`modules/account/internal/domain/`):**

- `connection.go` — PlatformConnection aggregate: BusinessPartnerID, Platform,
  Credentials (encrypted), Status; the NewConnection constructor
- `platform.go` — the Platform enum (9 platforms) and the field definitions each
  platform expects
- `connection_test.go` — 9 unit tests

**Account module — application (`modules/account/internal/application/`):**

- `port.go` — ConnectionRepository, Encryptor outbound port interfaces
- `response.go` — ConnectionResponse, ConnectionDetailResponse, ConnectionList,
  PlatformList, TestResult
- `command/create_connection_handler.go` — encrypts the credentials and writes
  them
- `command/update_connection_handler.go` — the status returns to "untested"
- `command/delete_connection_handler.go`
- `command/test_connection_handler.go` — not a query, because it changes the
  status
- `query/get_connection_handler.go` — returns the credentials masked
- `query/list_connections_handler.go` — the business partner identity is required
- `query/list_platforms_handler.go` — never goes to the database
- `command/handlers_test.go`, `query/handlers_test.go` — unit tests

**Account module — infrastructure (`modules/account/internal/infrastructure/`):**

- `encryptor.go` — AES-256-GCM encrypt/decrypt (crypto/aes, crypto/cipher,
  crypto/rand)
- `encryptor_test.go` — 4 unit tests
- `connection_repository.go` — PostgreSQL repository, credentials encrypted as
  BYTEA
- `repository_test.go` — integration tests (testcontainers)

**Account module — API and facade:**

- `api/server.go` — the route table, 7 HTTP endpoints: CRUD + platform list +
  connection test. The `/platforms` entry must come before `/:id`
- `module.go` — the module's composition root: the encryptor, the repo, and the
  handlers

**Module registration (`cmd/server/main.go`):**

- `newModuleSet` sets up the three modules, `registerRoutes` registers the guards
  and routes
- The migration list, the SeedOwner and SeedAdmin calls

**Configuration (`pkg/config/config.go`):**

- ENCRYPTION_KEY validation (32 bytes)

**OpenAPI (`openapi.yaml`):**

- 11 new endpoints and 11 new schema definitions

**Database schema:**

- `partners.business_partners` — a single-owner partial unique index, a
  tax-number unique index
- `account.platform_connections` — UNIQUE(party_id, platform)

**Qt desktop client (`fullentegre/desktop/`):**

- The sidebar was turned into a nested menu structure (Section → SubMenu → Item)
  - 3 levels: section headers, submenus, leaf items
  - Container QWidget toggle pattern
  - In collapsed mode the submenus are hidden, only the top-level icons remain
- Company Information page (page 9): a 7-field form, GET/PUT
  /business-partners/owner
- API Connections page (page 10): a 3×3 card grid, 9 services, a status
  indicator, a connection-form dialog
- Add Customer page (page 7): a 7-field form, POST /business-partners
  (role=customer)
- Customers page (page 8): a table (title, contact, phone, status), a search box,
  a double-click detail view, edit/deactivate
- 10 new API methods (apiclient.cpp)

**Tests:**

- 10 partners domain unit tests
- 7 partners application unit tests
- 9 account domain unit tests
- 5 account application unit tests
- 4 encryptor unit tests
- BusinessPartner and account infrastructure integration tests (testcontainers)
- Architecture layer test (arch_test) — automatic scan, 0 violations

## Context and code

| | |
|---|---|
| Context | Business Partners + Sales Platform Accounts |
| Schema and tables | partners.business_partners, account.platform_connections |
| Mechanism | AES-256-GCM (credential encryption), single-owner constraint (partial unique index), platform field definitions, nested sidebar toggle |

## Applied decisions

- [ADR-0005](../../../02-architecture/adr/en/0005-katmanlar.md) — layers and
  dependency direction
- [ADR-0006](../../../02-architecture/adr/en/0006-port-yerlesimi.md) — hexagonal
  architecture
- [ADR-0012](../../../02-architecture/adr/en/0012-gateway.md) — gateway pattern
  (partners → account)
- [ADR-0016](../../../02-architecture/adr/en/0016-veritabani.md) — PostgreSQL
- [ADR-0017](../../../02-architecture/adr/en/0017-migration.md) — per-module
  schema steps
- [ADR-0022](../../../02-architecture/adr/en/0022-kimlik-bilgisi.md) — credential
  storage (AES-256-GCM)
- [ADR-0024](../../../02-architecture/adr/en/0024-hata-yonetimi.md) — error model
- [ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) — security
  baseline (record ownership, API key encryption)

## What's next

Setting up the marketplace order operation context. The order module will use the
partners module's gateway to resolve customer and supplier relationships, and
will make API calls to the marketplaces with the account module's connection
information.

---

## 2026-12-02 · Marketplace API connection

**OpenSpec change:** `04-pazaryeri-api-baglantisi`

**What was requested:** The "Connect" button on the cards opened nothing, and the
"connection test" endpoint was fake — it only checked that the stored data could
be decrypted, never going to the marketplace. A wrong key could appear to "work".
A marketplace-specific form in which the user can enter the key, and real
verification, were requested.

**What was done:**

- The button became "Enter API information"; it opens a marketplace-specific
  form. The field list, which of them is secret, which is required, and where in
  the seller panel the key is obtained, all come **from the server** — there is
  no list embedded in the desktop, and the desktop does not change when a new
  marketplace is added
- Secret fields are starred; they can be shown and hidden with an eye button. The
  plaintext of a stored value never comes from the server, it comes masked
- The verification is real: a read-only request is sent to each marketplace. The
  result is one of four states — `ok`, `bad_credentials`, `unreachable`,
  `pending_authorization`
- Since it is the first place to send a request outward, `pkg/httpclient` was set
  up here: rate limit → circuit breaker → timeout → retry. The key is the
  `<source>:<seller>` pair
- Kargonomi's field list was fixed: it wants not a two-part key but a single
  Bearer token
- Trendyol's required `User-Agent` header was added (`<seller id> -
  <integrator>`); a request without the header gets a 403
- On the Add Customer screen the grid works in "batch mode": while the customer
  is not yet saved, the information is held; once the record is created it is
  turned into a connection and verified

**Context and code:** `Sales Platform Accounts` ·
`account.platform_connections` · `pkg/httpclient`

**Verification:** Five real connections were set up and tested live — Yazan
Teknoloji (Trendyol, Hepsiburada, N11) and Sedila Teknoloji (Trendyol,
Hepsiburada). All took 300–650 ms, i.e. a real network round-trip. A
deliberately broken key was rejected. In the database the credentials sit
encrypted at 110–194 bytes; a plaintext search and a log scan both returned zero
results.

**Decisions:**
[ADR-0021](../../../02-architecture/adr/en/0021-dayaniklilik.md) — resilience
infrastructure (circuit breaker, rate limit, retry) ·
[ADR-0022](../../../02-architecture/adr/en/0022-kimlik-bilgisi.md) — credentials
are stored encrypted with AES-256-GCM ·
[ADR-0036](../../../02-architecture/adr/en/0036-guvenlik-tabani.md) — the key is
not written to code, log, or document ·
[ADR-0039](../../../02-architecture/adr/en/0039-kutuphane-guvenilirlik-olcutu.md)
— the choice of go-retryablehttp and gobreaker

---

## 2026-12-02 · Error messages, connection page, and token refresh

**OpenSpec change:** none — done directly (user's decision).

**What was requested:** The Hepsiburada connection said "did not authorize" but
the reason was unclear. When the error box grew, the buttons beneath it
disappeared. The "Connected" text on the cards was small. All marketplace
documents were to be read and the real meaning of the returned error code
written.

**What was done:**

- **Hepsiburada's `User-Agent` header was missing.** Its documentation requires
  the header and returns 403 if it is missing. The Go default `Go-http-client/1.1`
  was being sent, and Hepsiburada did not recognize it as an integrator
- **The error mapping was split per platform.** Previously 401 and 403 fell to
  the same text on every marketplace. The documents were read and each was split:
  on Trendyol a 403 is not an identity error but a request-setup error; on
  Hepsiburada 401/403 can be both wrong information and pending authorization
  (~2 hours); Pazarama rejects a wrong key with **400** (OAuth pattern), not 401
- **The modal was removed, a full page arrived.** `platformcredentialdialog` →
  `platformcredentialpage`. A stack inside the grid; when Back is pressed, the
  half-filled fields on the Add Customer form stay in place
- **The status badge was enlarged:** instead of small text, a filled box the
  width of the card — green "Connected", red "Not connected", orange
  "Information entered"
- **Token refresh was enabled.** `refresh()` was written but was not called from
  anywhere. The access token expires in 15 minutes and the application went
  silently blind — the customer list appeared empty. 18 API calls pass through a
  single `send()` gate; on a 401 the token is refreshed and the request retried
  once. A queue was added for concurrent 401s: the old code silently dropped the
  callback of the second request that arrived while a refresh was in progress

**Context and code:** `Sales Platform Accounts` ·
`account.platform_connections` · desktop `apiclient`, `platformgrid`,
`platformcredentialpage`

**Decisions:**
[ADR-0024](../../../02-architecture/adr/en/0024-hata-yonetimi.md) — the error
returns to the user as understandable text, the raw error does not leak ·
[ADR-0022](../../../02-architecture/adr/en/0022-kimlik-bilgisi.md) — the token
refresh flow

---

## 2026-12-02 · Channel seller name

**OpenSpec change:** `05-kanal-satici-adi`

**What was requested:** The firm's official title and its store name on the
marketplace are not the same, and the store name can also differ on each channel.
The order panel will group not by title but by store name. A single name field in
which those store names are collected was added to the business partner record;
on three forms (Company Information, Add Customer, Customer Detail) the same box
and, beside it, an explanation icon are shown.

**What was done:**

- A `channelSellerName` field on the `BusinessPartner` aggregate; a parameter in
  the constructor, rehydrate, and `Update` signatures, a getter
- The field can be left empty; if filled, it is unique in the system. Uniqueness
  is enforced by asking the repository (`ExistsByChannelSellerName`), with the
  database index as a second line of defense
- The empty-string ↔ `NULL` conversion is only inside `infrastructure/`; the
  `NULL` concept does not leak to the upper layers. Two empty records do not
  collide because PostgreSQL does not treat `NULL` values as colliding in a unique
  index
- A conflict check in the create and update commands; the update excludes the
  record's own name (the user keeps the name the same while fixing the address).
  On a conflict, a 409 via `business_partner.channel_seller_name_exists`
- `openapi.yaml`: the field on three schemas, a 409 description on create and
  update
- Desktop: an explanation-icon parameter on the `makeCell` helper of the three
  forms; the label, placeholder, and explanation text are defined in one place

**Context and code:** `Business Partners` · `partners.business_partners`
(the `channel_seller_name` column + `uq_business_partners_channel_seller_name`)

**Tests:** 4 domain unit tests, 4 schema integration tests, 5 repository
integration tests, 6 command unit tests, 3 query unit tests. End to end: a name
was entered on the company record, the same name was attempted on a customer and
rejected, a different name was saved, the name was cleared, and it was verified
that it stands as `NULL` in the database.

**Decisions:**
[ADR-0008](../../../02-architecture/adr/en/0008-invariant-korumasi.md) — the
aggregate does not see records outside itself, uniqueness is enforced by asking
the repository ·
[ADR-0017](../../../02-architecture/adr/en/0017-migration.md) — the applied
schema step was not touched, a new step was written ·
[ADR-0024](../../../02-architecture/adr/en/0024-hata-yonetimi.md) — a conflict is
converted to 409 via `KindConflict` ·
[ADR-0037](../../../02-architecture/adr/en/0037-kod-ve-belge-dili.md) — the term
was written to the glossary first (`kanal satıcı adı` / `ChannelSellerName`) ·
[ADR-0040](../../../02-architecture/adr/en/0040-use-case-yerlesimi.md) — the field
entered the `command/` and `query/` handlers separately
