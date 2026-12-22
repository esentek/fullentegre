# Architecture decision records

Each file in this folder holds an architectural decision and its rationale. The
decisions are **binding**: before writing code the relevant ADR is read, and if
something contrary is needed, the decision is discussed, not the code.

Format and discipline are in [ADR-0001](0001-adr-sablonu.md). When writing a new
decision, [sablon.md](sablon.md) is used.

These files are the **English translations**. The source of truth lives under
[`../tr/`](../tr/README.md); a decision changes there first and is then carried
over here ([ADR-0037](0037-kod-ve-belge-dili.md)).

## List

| # | Decision | Summary |
|---|---|---|
| [0001](0001-adr-sablonu.md) | ADR template | Nygard format, chronological number, a decision is not deleted |
| [0002](0002-moduler-monolit.md) | Modular monolith | Single binary, nine contexts ([0041](0041-katalog-kalem-modeli.md)), no microservices |
| [0003](0003-go-ve-fiber.md) | Go and Fiber | Language and web framework |
| [0004](0004-modul-siniri.md) | Module boundary | Project tree, `internal/` + import test, no separate `go.mod` |
| [0005](0005-katmanlar.md) | Layers | api / application / domain / infrastructure, dependency inward |
| [0006](0006-port-yerlesimi.md) | Port placement | Outbound port in `application/`, inbound a single generic `Handler[I,O]` |
| [0007](0007-zengin-domain.md) | Rich domain | The rule next to the data, not an anemic model |
| [0008](0008-invariant-korumasi.md) | Invariant protection | Fields closed, constructor validates, reconstruction from the DB separate |
| [0009](0009-aggregate.md) | Aggregate | The code generates the identity, one aggregate per tx, only the root |
| [0010](0010-domain-olayi.md) | Domain event | The aggregate accumulates, `PopEvents` takes and empties |
| [0011](0011-mediator-yok.md) | No mediator | Direct call; in Go a method cannot take a type parameter (bundle shape → [0040](0040-use-case-yerlesimi.md)) |
| [0012](0012-gateway.md) | Gateway | Synchronous, one-to-one, each module its own transaction |
| [0013](0013-event-bus.md) | Event bus | Always asynchronous, feeds only the outbox, a plain loop |
| [0014](0014-outbox.md) | Outbox | Aggregate + event in the same transaction |
| [0015](0015-manuel-dependency-injection.md) | Manual DI | No container, a factory per module, `main.go` wires it |
| [0016](0016-veritabani.md) | Database | PostgreSQL + pgx, a schema per module, no ORM |
| [0017](0017-migration.md) | Migration | golang-migrate + `embed.FS`, a folder per module |
| [0018](0018-outbox-iscisi.md) | Outbox worker | Goroutine + ticker, at-least-once delivery |
| [0019](0019-idempotency.md) | Idempotency | Default exactly-once write; a ledger of processed events in relative work |
| [0020](0020-urun-ve-ilan-gecmisi.md) | Product and listing history | Domain data, two price fields, drift detection, rollback |
| [0021](0021-dayaniklilik.md) | Resilience | Timeout, retry, circuit breaker, rate limit — per key |
| [0022](0022-kimlik-bilgisi.md) | Credentials | Master key in `.env`, AES-GCM encrypted in the DB, not in code |
| [0023](0023-senkronizasyon.md) | Synchronization | Windowed 10 s open, 60 s closed, ASC, page-by-page progress |
| [0024](0024-hata-yonetimi.md) | Error handling | `pkg/apperr` single type, Kind + Code, log only in `api/` |
| [0025](0025-dogrulama.md) | Validation | Tag on the `api/` DTO, the command with domain types |
| [0026](0026-gozlemlenebilirlik.md) | Observability | zap, Prometheus, OpenTelemetry — all in `pkg/` |
| [0027](0027-yasam-dongusu.md) | Lifecycle | Startup order, graceful shutdown, healthcheck, panic protection |
| [0028](0028-yapilandirma.md) | Configuration | `.env` secret, `config.yaml` behavior, DB business setting |
| [0029](0029-test-stratejisi.md) | Test strategy | Five levels, stdlib `testing`, testcontainers |
| [0030](0030-derleme-ci.md) | Build and CI | GitHub Actions five steps, `scripts/kontrol.ps1`, Docker |
| [0031](0031-yedekleme.md) | Backup | Reminder + button in the panel, encrypted, integrity check |
| [0032](0032-qt-masaustu.md) | Qt desktop | Not Electron, because hardware access is needed |
| [0033](0033-react-web.md) | React web | Warehouse and accounting screens, install-free access |
| [0034](0034-flutter-mobil.md) | Flutter mobile | Narrow scope: viewing and notification |
| [0035](0035-api-sozlesmesi.md) | API contract | `/api/v1` prefix, `openapi.yaml` + CI conformance test |
| [0036](0036-guvenlik-tabani.md) | Security baseline | Six layers, 28 rules; the most critical is record ownership |
| [0037](0037-kod-ve-belge-dili.md) | Code and document language | Identifiers English, comments and ADRs Turkish |
| [0038](0038-yetkilendirme-modeli.md) | Authorization model | Role/permission separate, panel level, fixed roles, admin exempt |
| [0039](0039-kutuphane-guvenilirlik-olcutu.md) | Library reliability criterion | The criterion is not the domain but reliability; JWT golang-jwt, AES/pbkdf2 stdlib |
| [0040](0040-use-case-yerlesimi.md) | Use case placement | `command/` + `query/`, `<use_case>_handler.go`, bundle in `api/server.go` |
| [0041](0041-katalog-kalem-modeli.md) | Catalog item model | Nine contexts, Stock inside Catalog; item · kind · unit · attribute · component line · movement |
| [0042](0042-al-sat-kalem-turu.md) | Resale item kind | The kind has four values; resale good added, the kind does not constrain the recipe (two clauses of [0041](0041-katalog-kalem-modeli.md) fell) |
| [0043](0043-urun-kaydi.md) | Product record | The product is a separate record in Catalog; its stock is not stored, read from the item; the product category is separate from the item group (one clause of [0041](0041-katalog-kalem-modeli.md) fell) |
| [0044](0044-kategori-kaynagi.md) | Category source and category service | The source is selectable (smart service / system); the tree is not carried as a single piece; the mapping is loaded data; the product is bound to a leaf category; the product carries two category bindings (one clause of [0043](0043-urun-kaydi.md) fell; clauses 2, 3 and 4 moved to [0045](0045-kategori-kaynagi-katalogun-icinde.md)) |
| [0045](0045-kategori-kaynagi-katalogun-icinde.md) | The marketplace category tree is inside Catalog | `modules/category` was closed, the tables moved to the `catalog` schema; three repository ports instead of the service port; the `/category-service` endpoints were closed ([0044](0044-kategori-kaynagi.md) §2, §3, §4 fell) |
| [0046](0046-kosullu-kategori-eslesmesi.md) | A category mapping can depend on the value of an attribute | Attribute and value added to the mapping key; in a category with a conditional rule the unconditional row is only a default; every row carries a resolution state; a leaf category can carry a warning text ([0044](0044-kategori-kaynagi.md) §7 expanded, no clause fell) |
| [0047](0047-butun-pazaryeri-agaclari.md) | Every marketplace's category tree is pulled too | Trendyol stays as the selection tree; the Hepsiburada, n11 and Pazarama trees are pulled for validation; a pull requiring credentials is done with a connected account's credentials; a mapping whose target has been deleted counts as broken but is not deleted; all four trees are pulled every night ([0044](0044-kategori-kaynagi.md) §5 expanded, §1 in force) |
| [0048](0048-katalog-firmanin-ilan-saticinin.md) | The catalog belongs to the company, the listing to the seller | In catalog records the query filter is the company identifier; in listings, orders and platform accounts it is the seller identifier; the `seller_id` column stays by name; an owner field comes to the product ([0036](0036-guvenlik-tabani.md) §10 in force, only its reading was written) |
| [0049](0049-kalem-bagi-varyantta.md) | The item binding sits on the variant, the variant has a label | The item binding drops from the product to the variant; the variant's stock is computed from the bound items, not written; the variant carries a free-text label and the label goes to no marketplace ([0043](0043-urun-kaydi.md) §3 fell, §2 §4 §5 in force) |
| [0050](0050-varyant-stogu-elle-girilir.md) | The variant's stock is entered by hand | The number that goes to the marketplace is not the goods in the warehouse but the quantity opened for sale; the user enters it, the system does not compute it; the number from the item ledger sits in a separate field side by side; the order deduction descends to the variant, the items and the recipes together ([0049](0049-kalem-bagi-varyantta.md) §2 fell, §1 §3 §4 in force) |
| [0051](0051-tekillik-kurallari.md) | System code on the product, barcode and seller code unique company-wide | The system code moved from the variant to the product and is unique company-wide; the barcode's uniqueness went from within the product to company-wide; a uniqueness constraint was added to the seller code; the violation says which rule cut; the channel model code GroupCode lives separately ([0043](0043-urun-kaydi.md) group code decision in force) |
| [0052](0052-varyant-kimligi-korunur.md) | The variant identity is preserved on save | The update does not delete and rewrite the variants, it synchronizes them; the identity is found from the request or from the barcode; an unknown variant position is an error; the screen sends the identity back — marketplace information is no longer deleted on save |
| [0053](0053-urun-gonderimi.md) | Product dispatch runs through a queue, the result is asked separately | The dispatch does not keep the user waiting; the unit of work is product × channel × target seller and the variants go together; the queue is the outbox; the payload is built by the channel adapter; the tracking key is stored and the result asked separately; a second dispatch does not open, it updates; missing data does not start a dispatch |
| [0054](0054-gonderim-kanala-gore-degisir.md) | Every step of the dispatch differs by channel | The status is three layers (job · item · listing); two polling loops (tracking key and reconciliation); "update" is not a single job, it is asked by channel and status; the error text is stored codeless and raw; a field that cannot be verified is not bound to a type ([0053](0053-urun-gonderimi.md) §5 and §7 fell, §1 §2 §3 §4 §6 §8 in force) |
| [0055](0055-listeleme-context-i.md) | Listing in its own module | `modules/listing/` was opened: channel targets, channel values, templates, the attribute schema, the dispatch queue and the listing status were moved there from Catalog; Catalog continues to hold the product's existence with us, the stock, the production and the category tree; the two modules do not see each other's `internal/`, they read from the gateway; no event publishing was set up because updating the recipe does not update the listing ([0041](0041-katalog-kalem-modeli.md) already said so, the code was fitted to it) |

## Rules that are not ADRs but are still binding

### File header

At the top of every code file, before the `package` line:

```go
// ROL:     DRIVEN ADAPTER
//          application/order_repository.go'daki Repository
//          outbound port'unu karşılar.
// KALIP:   Adapter (GoF, yapısal)

package postgres
```

`ROL` is one of: `DRIVING ADAPTER` · `INBOUND PORT` · `OUTBOUND PORT` ·
`DRIVEN ADAPTER` · `DOMAIN` · `COMPOSITION`. `KALIP` is the applied GoF pattern
or `-`.

**A blank line after the header is mandatory.** Without the blank line the header
counts as package documentation and `gofmt` turns indented lines into a code
block. The blank line also keeps the header out of the `go doc` output; this is a
file note, not package documentation.

Folder and file **names** do not contain the words "port" / "adapter"
([ADR-0005](0005-katmanlar.md)).

### GoF design patterns

Patterns are not applied by rote. A pattern enters the list only when it
corresponds to a concrete need in the project; one without a counterpart is
rejected.

| Status | Patterns |
|---|---|
| To be applied | Adapter · Decorator · Facade · Observer · Strategy · Command |
| Strong candidate | Composite (recipe / component graph — [0041](0041-katalog-kalem-modeli.md)) |
| Rejected | Mediator ([ADR-0011](0011-mediator-yok.md)) · Singleton · Template Method (requires inheritance, not in Go) · Abstract Factory · Builder · Bridge · Proxy · Flyweight · Prototype · Iterator · Visitor · Memento · State · Interpreter · Chain of Responsibility |

Repository is **not** a GoF pattern — it belongs to Fowler and Evans.

### Library rule

Security and encryption only with the Go standard library
([ADR-0022](0022-kimlik-bilgisi.md)). In other areas an off-the-shelf library is
free.

### Three decisions left to the code

| Topic | Where |
|---|---|
| Whether a port will be placed behind the `pkg/transaction` manager | [ADR-0006](0006-port-yerlesimi.md) |
| Whether the `UnDelivered` status is open or closed | [ADR-0023](0023-senkronizasyon.md) |
| Which marketplace supports ASC ordering | [ADR-0023](0023-senkronizasyon.md) |
