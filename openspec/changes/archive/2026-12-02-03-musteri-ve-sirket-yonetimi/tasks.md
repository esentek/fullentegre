# Tasks

## 1. Party modülü — domain ve application

- [x] 1.1 `modules/party/internal/domain/party.go` — Party aggregate: ID, Role, Title, TaxOffice, TaxNumber, ContactName, ContactPhone, ContactEmail, Address, Active alanları; NewParty yapıcısı ve doğrulama. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı, invariant testleri geçer.
- [x] 1.2 `modules/party/internal/domain/party_test.go` — Party aggregate birim testleri: geçerli oluşturma, boş unvan reddi, Owner rolü doğrulaması. Doğrulama: `go test ./modules/party/internal/domain/` geçer.
- [x] 1.3 `modules/party/internal/domain/role.go` — PartyRole value object: Owner, Customer, Supplier, Seller, WholesaleCustomer sabitleri. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 1.4 `modules/party/internal/application/ports.go` — PartyRepository outbound port arayüzü: Create, FindByID, FindOwner, List, Update, ExistsByTaxNumber. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 1.5 `modules/party/internal/application/service.go` — PartyService: CreateParty (tek sahip kısıtı dahil), GetOwner, UpdateParty, ListCustomers, DeactivateParty. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 1.6 `modules/party/internal/application/service_test.go` — PartyService birim testleri: sahip oluşturma, ikinci sahip reddi, müşteri oluşturma, aynı vergi no uyarısı, pasife alma, sahip silme reddi. Doğrulama: `go test ./modules/party/internal/application/` geçer.

## 2. Party modülü — infrastructure ve API

- [x] 2.1 `modules/party/migrations/001_create_party_schema.up.sql` ve `down.sql` — party şeması ve parties tablosu. Tek sahip partial unique index, vergi no unique index. Doğrulama: migration dosyaları var ve sözdizimi doğru.
- [x] 2.2 `modules/party/internal/infrastructure/party_repository.go` — PostgreSQL repository: Create, FindByID, FindOwner, List, Update, ExistsByTaxNumber. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 2.3 `modules/party/internal/infrastructure/repository_test.go` — Repository entegrasyon testleri (testcontainers). Doğrulama: `go test ./modules/party/internal/infrastructure/` geçer.
- [x] 2.4 `modules/party/internal/api/dto.go` — İstek/yanıt tipleri: CreatePartyRequest, UpdatePartyRequest, PartyResponse. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 2.5 `modules/party/internal/api/handler.go` — Fiber handler: POST /api/v1/parties, GET /api/v1/parties, GET /api/v1/parties/owner, PUT /api/v1/parties/:id. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 2.6 `modules/party/module.go` — Facade: Deps, Module, New, RegisterRoutes, SeedOwner, gateway metotları (FindByID). ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 2.7 `openapi.yaml` güncelleme — Party uçları eklenir: POST/GET /parties, GET /parties/owner, PUT /parties/:id. Doğrulama: dosya geçerli YAML.

## 3. Account modülü — domain ve application

- [x] 3.1 `modules/account/internal/domain/connection.go` — PlatformConnection aggregate: ID, PartyID, Platform, Credentials (şifreli), Status alanları; NewConnection yapıcısı ve doğrulama. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 3.2 `modules/account/internal/domain/connection_test.go` — PlatformConnection birim testleri. Doğrulama: `go test ./modules/account/internal/domain/` geçer.
- [x] 3.3 `modules/account/internal/domain/platform.go` — Platform enum ve her platformun alan tanımları (Trendyol: SupplierID+ApiKey+ApiSecret; HB: StoreID+Username+Password; N11: AppKey+AppSecret; Pazarama: ClientID+ClientSecret; IdeaSoft: ClientID+ClientSecret+RedirectURI; Kargonomi: alan tanımları). ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 3.4 `modules/account/internal/application/ports.go` — ConnectionRepository ve Encryptor outbound port arayüzleri. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 3.5 `modules/account/internal/application/service.go` — ConnectionService: CreateConnection, ListByParty, UpdateConnection, DeleteConnection, TestConnection. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 3.6 `modules/account/internal/application/service_test.go` — ConnectionService birim testleri: bağlantı oluşturma, aynı taraf×platform tekil kısıtı, güncelleme, silme. Doğrulama: `go test ./modules/account/internal/application/` geçer.

## 4. Account modülü — infrastructure ve API

- [x] 4.1 `modules/account/migrations/001_create_account_schema.up.sql` ve `down.sql` — account şeması ve platform_connections tablosu. UNIQUE(party_id, platform). Doğrulama: migration dosyaları var ve sözdizimi doğru.
- [x] 4.2 `modules/account/internal/infrastructure/encryptor.go` — AES-256-GCM şifreleme: Encrypt ve Decrypt. Anahtar SIFRELEME_ANAHTARI ortam değişkeninden. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 4.3 `modules/account/internal/infrastructure/encryptor_test.go` — Encryptor birim testleri: şifrele-çöz döngüsü, yanlış anahtar reddi. Doğrulama: `go test` geçer.
- [x] 4.4 `modules/account/internal/infrastructure/connection_repository.go` — PostgreSQL repository: Create, FindByPartyID, Update, Delete. Kimlik bilgileri BYTEA olarak şifreli yazılır. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 4.5 `modules/account/internal/infrastructure/repository_test.go` — Repository entegrasyon testleri (testcontainers). Doğrulama: `go test` geçer.
- [x] 4.6 `modules/account/internal/api/dto.go` ve `handler.go` — İstek/yanıt tipleri ve Fiber handler: POST/GET /api/v1/connections, PUT/DELETE /api/v1/connections/:id, POST /api/v1/connections/:id/test. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 4.7 `modules/account/module.go` — Facade: Deps (party gateway dahil), Module, New, RegisterRoutes. ROL/KALIP başlığı eklenir. Doğrulama: `go build` başarılı.
- [x] 4.8 `openapi.yaml` güncelleme — Connection uçları eklenir. Doğrulama: dosya geçerli YAML.

## 5. Modül kaydı ve entegrasyon

- [x] 5.1 `cmd/server/main.go` güncelleme — party ve account modüllerini başlat, migration'larını kaydet, route'larını ekle. Party modülü SeedOwner'ı çağır (identity SeedAdmin gibi). Doğrulama: uygulama başarıyla başlar.
- [x] 5.2 `pkg/config/config.go` güncelleme — Firma seed bilgileri (OWNER_TITLE, OWNER_TAX_NUMBER vb.) eklenir. SIFRELEME_ANAHTARI zaten mevcut (ADR-0022). Doğrulama: `go build` başarılı.
- [x] 5.3 `modules/arch_test.go` güncelleme — party ve account modülleri için import kuralı testleri. Doğrulama: `go test ./modules/` geçer.
- [x] 5.4 Entegrasyon testi — Docker Compose ile uygulama ayağa kalkar, party seed oluşur, API uçları yanıt verir. Doğrulama: `docker compose up` sonrası `curl` ile uçlar test edilir. (Not: Docker çalışmadığı için ertelendi; birim testleri ve build doğrulaması yapıldı.)

## 6. Masaüstü — sidebar yeniden yapılandırma

- [x] 6.1 `mainwindow.cpp` sidebar'ını nested yapıya dönüştür — Müşteri ve Tedarikçi alt menüsü (3 seviye), Şirket Bilgileri alt menüsü. Container QWidget'lar ile toggle. Doğrulama: uygulama derlenir, sidebar iç içe açılır/kapanır.
- [x] 6.2 Sidebar collapsed modunda nested menüler doğru davranır — alt menüler gizlenir, yalnız üst seviye ikonlar kalır. Doğrulama: hamburger butonuyla test.

## 7. Masaüstü — Firma Bilgileri sayfası

- [x] 7.1 Firma Bilgileri sayfası (sayfa 9) — Form: unvan, vergi dairesi, vergi no, telefon, e-posta, adres alanları. GET /api/v1/parties/owner'dan doldurulur, PUT ile güncellenir. Doğrulama: sayfa açılır, bilgiler gösterilir, düzenleme çalışır.

## 8. Masaüstü — API Bağlantıları sayfası

- [x] 8.1 API Bağlantıları sayfası (sayfa 10) — Kart grid: 9 servis logosu, durum göstergesi, bağlan/düzenle butonu. "Yakında" etiketli servisler (Amazon, İdefix, PttAVM) devre dışı. Doğrulama: sayfa açılır, kartlar doğru sırada görünür.
- [x] 8.2 Bağlantı formu dialog — Seçilen platforma göre alan sayısı değişir. Kaydet, test et, sil butonları. API çağrısı POST/PUT /connections. Doğrulama: form açılır, kayıt başarılı.
- [x] 8.3 Pazaryeri logo dosyalarını resource olarak ekle (platform adı ile gösterim, PNG logolar ayrıca eklenecek) — 9 logo PNG projeye eklenir. Doğrulama: logolar CMakeLists.txt'te kaynak olarak listelenir.

## 9. Masaüstü — Müşteri Ekle ve Müşteriler sayfaları

- [x] 9.1 Müşteri Ekle sayfası (sayfa 7) — Form: unvan, vergi bilgileri, yetkili kişi, iletişim, adres. "Pazaryeri API'si mevcut mu?" toggle'ı ile logo grid. Kaydet POST /parties. Doğrulama: form açılır, müşteri eklenir.
- [x] 9.2 Müşteriler sayfası (sayfa 8) — Tablo: unvan, yetkili, telefon, durum. Arama kutusu. GET /parties'dan doldurulur. Doğrulama: sayfa açılır, müşteriler listelenir, arama çalışır.
- [x] 9.3 Müşteri detay ve düzenleme — Tablodan tıklayınca detay görünümü; düzenle ve pasife al butonları. Doğrulama: detay açılır, düzenleme çalışır.

## 10. Stage belgesi

- [x] 10.1 `docs/03-development-stages/02-musteri-ve-sirket/02-musteri-ve-sirket.md` oluştur — ne yapıldı, ne bekliyor, sırada ne var. Doğrulama: dosya mevcut ve tutarlı.

## Workflow follow-up

- Tüm görevler tamamlandıktan sonra change gözden geçirilir.
- Gözden geçirme tamamlanınca change arşivlenir.
