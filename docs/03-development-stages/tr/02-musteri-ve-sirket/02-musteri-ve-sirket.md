# Müşteri ve Şirket Yönetimi

- **Tarih:** 2026-12-01
- **Ekran:** Firma bilgileri, API bağlantıları, müşteri ekleme, müşteri listesi
- **OpenSpec change:** `03-musteri-ve-sirket-yonetimi`

## Ne istendi

Firma kaydının (sahip rolü) seed ile oluşması, cari müşteri ekleme/listeleme,
firma bilgilerini görme/düzenleme, 9 pazaryeri ve kargo servisine API
bağlantısı yönetimi (Trendyol, Hepsiburada, N11, Pazarama, Amazon, İdefix,
PttAVM, IdeaSoft, Kargonomi). Masaüstü sidebar'ın iç içe menü yapısına
dönüşmesi.

## Ne yapıldı

> Bu aşamada context'in adı `party` / `Party` / "taraf"tı. Aşama sonunda terim
> `partners` / `BusinessPartner` / "iş ortağı" olarak değişti (ADR-0037,
> sözlük), yerleşim de 03. aşamada yeniden düzenlendi (ADR-0040). Aşağıdaki
> listeler **bugünkü hâli** gösteriyor.

**BusinessPartner modülü — domain (`modules/partners/internal/domain/`):**

- `business_partner.go` — BusinessPartner aggregate: Title, TaxOffice, TaxNumber,
  ContactName, ContactPhone, ContactEmail, Address, Active, Role;
  NewBusinessPartner yapıcısı ve doğrulama (boş unvan reddi)
- `role.go` — BusinessPartnerRole value object: Owner, Customer, Supplier,
  Seller, WholesaleCustomer sabitleri
- `business_partner_test.go` — birim testleri

**BusinessPartner modülü — application (`modules/partners/internal/application/`):**

- `port.go` — BusinessPartnerRepository outbound port: Create, FindByID,
  FindOwner, List, Update, Delete, ExistsByTaxNumber
- `response.go` — BusinessPartnerResponse, CustomerList ve domain → yanıt
  dönüşümü
- `command/create_business_partner_handler.go` — tek sahip kısıtı, vergi no
  tekilliği
- `command/update_business_partner_handler.go`
- `command/deactivate_business_partner_handler.go` — firma kaydı pasife alınamaz
- `command/delete_business_partner_handler.go` — firma kaydı silinemez
- `query/get_owner_handler.go`, `query/get_business_partner_handler.go`,
  `query/list_customers_handler.go`
- `command/handlers_test.go`, `query/handlers_test.go` — birim testleri

**BusinessPartner modülü — infrastructure (`modules/partners/internal/infrastructure/`):**

- `business_partner_repository.go` — PostgreSQL repository: 7 metot, satıcı
  kimliği ile filtreleme; geçersiz UUID metni 404'e çevriliyor (SQLSTATE 22P02)
- `repository_test.go` — entegrasyon testleri (testcontainers)

**BusinessPartner modülü — API (`modules/partners/internal/api/`):**

- `server.go` — rota tablosu ve handler demeti: POST /business-partners,
  GET /business-partners, GET /business-partners/owner,
  GET/PUT/DELETE /business-partners/:id, PUT /business-partners/:id/deactivate

**BusinessPartner modülü — facade (`modules/partners/module.go`):**

- Modülün composition root'u: repo ve handler'lar burada kurulur.
  SeedOwner (seed firma kaydı) ve FindByID (gateway metodu)

**Account modülü — domain (`modules/account/internal/domain/`):**

- `connection.go` — PlatformConnection aggregate: BusinessPartnerID, Platform,
  Credentials (şifreli), Status; NewConnection yapıcısı
- `platform.go` — Platform enum (9 platform) ve her platformun beklediği
  alan tanımları
- `connection_test.go` — 9 birim testi

**Account modülü — application (`modules/account/internal/application/`):**

- `port.go` — ConnectionRepository, Encryptor outbound port arayüzleri
- `response.go` — ConnectionResponse, ConnectionDetailResponse, ConnectionList,
  PlatformList, TestResult
- `command/create_connection_handler.go` — kimlik bilgisini şifreleyip yazar
- `command/update_connection_handler.go` — durum "test edilmemiş"e döner
- `command/delete_connection_handler.go`
- `command/test_connection_handler.go` — durumu değiştirdiği için query değil
- `query/get_connection_handler.go` — kimlik bilgisini maskeli döndürür
- `query/list_connections_handler.go` — iş ortağı kimliği zorunlu
- `query/list_platforms_handler.go` — veritabanına hiç gitmez
- `command/handlers_test.go`, `query/handlers_test.go` — birim testleri

**Account modülü — infrastructure (`modules/account/internal/infrastructure/`):**

- `encryptor.go` — AES-256-GCM şifreleme/çözme (crypto/aes, crypto/cipher,
  crypto/rand)
- `encryptor_test.go` — 4 birim testi
- `connection_repository.go` — PostgreSQL repository, kimlik bilgileri BYTEA
  olarak şifreli
- `repository_test.go` — entegrasyon testleri (testcontainers)

**Account modülü — API ve facade:**

- `api/server.go` — rota tablosu, 7 HTTP ucu: CRUD + platform listesi +
  bağlantı testi. `/platforms` kaydı `/:id`'den önce gelmek zorunda
- `module.go` — modülün composition root'u: şifreleyici, repo ve handler'lar

**Modül kaydı (`cmd/server/main.go`):**

- `newModuleSet` üç modülü kurar, `registerRoutes` bekçileri ve rotaları kaydeder
- Migration listesi, SeedOwner ve SeedAdmin çağrıları

**Yapılandırma (`pkg/config/config.go`):**

- ENCRYPTION_KEY doğrulaması (32 byte)

**OpenAPI (`openapi.yaml`):**

- 11 yeni uç ve 11 yeni şema tanımı

**Veritabanı şeması:**

- `partners.business_partners` — tek sahip partial unique index, vergi no unique index
- `account.platform_connections` — UNIQUE(party_id, platform)

**Qt masaüstü istemci (`fullentegre/desktop/`):**

- Sidebar iç içe menü yapısına dönüştürüldü (Section → SubMenu → Item)
  - 3 seviye: bölüm başlıkları, alt menüler, yaprak öğeler
  - Container QWidget toggle pattern
  - Collapsed modda alt menüler gizleniyor, yalnız üst düzey ikonlar kalıyor
- Firma Bilgileri sayfası (sayfa 9): 7 alanlı form, GET/PUT /business-partners/owner
- API Bağlantıları sayfası (sayfa 10): 3×3 kart grid, 9 servis, durum
  göstergesi, bağlantı formu dialog
- Müşteri Ekle sayfası (sayfa 7): 7 alanlı form, POST /business-partners (role=customer)
- Müşteriler sayfası (sayfa 8): tablo (unvan, yetkili, telefon, durum),
  arama kutusu, çift tıkla detay görünümü, düzenle/pasife al
- 10 yeni API metodu (apiclient.cpp)

**Testler:**

- 10 partners domain birim testi
- 7 partners application birim testi
- 9 account domain birim testi
- 5 account application birim testi
- 4 encryptor birim testi
- BusinessPartner ve account infrastructure entegrasyon testleri (testcontainers)
- Mimari katman testi (arch_test) — otomatik tarama, 0 ihlal

## Context ve kod

| | |
|---|---|
| Context | İş ortakları (Business Partners) + Hesap Bağlantıları (Sales Platform Accounts) |
| Şema ve tablo | partners.business_partners, account.platform_connections |
| Mekanizma | AES-256-GCM (kimlik bilgisi şifreleme), tek sahip kısıtı (partial unique index), platform alan tanımları, iç içe sidebar toggle |

## Uygulanan kararlar

- [ADR-0005](../../../02-architecture/adr/tr/0005-katmanlar.md) — katmanlar ve
  bağımlılık yönü
- [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) — hexagonal
  mimari
- [ADR-0012](../../../02-architecture/adr/tr/0012-gateway.md) — gateway
  pattern (partners → account)
- [ADR-0016](../../../02-architecture/adr/tr/0016-veritabani.md) — PostgreSQL
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) — modül başına
  şema adımları
- [ADR-0022](../../../02-architecture/adr/tr/0022-kimlik-bilgisi.md) — kimlik bilgisi
  saklama (AES-256-GCM)
- [ADR-0024](../../../02-architecture/adr/tr/0024-hata-yonetimi.md) — hata modeli
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) — güvenlik
  tabanı (kayıt sahipliği, API anahtarı şifreleme)

## Sırada ne var

Pazaryeri sipariş operasyonu context'inin kurulması. Sipariş modülü partners
modülünün gateway'ini kullanarak müşteri ve tedarikçi ilişkilerini çözecek,
account modülünün bağlantı bilgileriyle pazaryerlerine API çağrısı yapacak.

---

## 2026-12-02 · Pazaryeri API bağlantısı

**OpenSpec change:** `04-pazaryeri-api-baglantisi`

**Ne istendi:** Kartlardaki "Bağlan" düğmesi hiçbir şey açmıyordu ve
"bağlantı testi" ucu sahteydi — yalnız kaydedilen verinin şifresinin
çözülebildiğine bakıyor, pazaryerine hiç gitmiyordu. Yanlış bir anahtar
"çalışıyor" görünebiliyordu. Kullanıcının anahtarı girebileceği, pazaryerine
özel bir form ve gerçek doğrulama istendi.

**Ne yapıldı:**

- Düğme "API bilgilerini gir" oldu; pazaryerine özel form açıyor. Alan
  listesi, hangisinin gizli, hangisinin zorunlu olduğu ve anahtarın satıcı
  panelinde nereden alınacağı **sunucudan** geliyor — masaüstüne gömülü liste
  yok, yeni pazaryeri eklenince masaüstü değişmiyor
- Gizli alanlar yıldızlı; göz düğmesiyle gösterilip gizlenebiliyor. Kayıtlı
  değerin düz metni sunucudan hiç gelmiyor, maskeli geliyor
- Doğrulama gerçek: her pazaryerine salt okuma bir istek atılıyor. Sonuç
  dört hâlden biri — `ok`, `bad_credentials`, `unreachable`,
  `pending_authorization`
- Dışarıya istek atan ilk yer olduğu için `pkg/httpclient` burada kuruldu:
  hız sınırı → devre kesici → zaman aşımı → tekrar deneme. Anahtar
  `<kaynak>:<satıcı>` ikilisi
- Kargonomi'nin alan listesi düzeltildi: iki parçalı anahtar değil tek Bearer
  jetonu istiyormuş
- Trendyol'un zorunlu `User-Agent` başlığı eklendi (`<satıcı id> -
  <entegratör>`); başlıksız istek 403 alıyor
- Müşteri Ekle ekranında ızgara "toplama kipinde" çalışıyor: müşteri henüz
  kaydedilmemişken bilgiler bekletiliyor, kayıt oluşunca bağlantıya
  çevrilip doğrulanıyor

**Context ve kod:** `Sales Platform Accounts` ·
`account.platform_connections` · `pkg/httpclient`

**Doğrulama:** Beş gerçek bağlantı canlıda kuruldu ve test edildi — Yazan
Teknoloji (Trendyol, Hepsiburada, N11) ve Sedila Teknoloji (Trendyol,
Hepsiburada). Hepsi 300–650 ms sürdü, yani gerçek ağ turu. Kasten bozulan
anahtar reddedildi. Veritabanında kimlik bilgileri 110–194 bayt şifreli
duruyor; düz metin araması ve log taraması sıfır sonuç verdi.

**Kararlar:**
[ADR-0021](../../../02-architecture/adr/tr/0021-dayaniklilik.md) — dayanıklılık
altyapısı (devre kesici, hız sınırı, tekrar deneme) ·
[ADR-0022](../../../02-architecture/adr/tr/0022-kimlik-bilgisi.md) — kimlik
bilgisi AES-256-GCM ile şifreli saklanıyor ·
[ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) — anahtar
koda, log'a, belgeye yazılmıyor ·
[ADR-0039](../../../02-architecture/adr/tr/0039-kutuphane-guvenilirlik-olcutu.md)
— go-retryablehttp ve gobreaker seçimi

---

## 2026-12-02 · Hata mesajları, bağlantı sayfası ve jeton yenileme

**OpenSpec change:** yok — doğrudan yapıldı (kullanıcı kararı).

**Ne istendi:** Hepsiburada bağlantısı "yetki vermedi" diyordu ama sebebi
belirsizdi. Hata kutusu büyüyünce alttaki düğmeler kayboluyordu. Kartlardaki
"Bağlı" yazısı küçüktü. Bütün pazaryeri dokümanları okunup dönen hata kodunun
gerçek karşılığının yazılması istendi.

**Ne yapıldı:**

- **Hepsiburada'nın `User-Agent` başlığı eksikti.** Belgesi başlığı zorunlu
  tutuyor ve eksikse 403 veriyor. Go varsayılanı `Go-http-client/1.1`
  gidiyordu, Hepsiburada bunu entegratör olarak tanımıyordu
- **Hata eşlemesi platform başına ayrıldı.** Eskiden 401 ve 403 her
  pazaryerinde aynı metne düşüyordu. Belgeler okunup her biri ayrıldı:
  Trendyol'da 403 kimlik hatası değil istek kurulumu hatası; Hepsiburada'da
  401/403 hem yanlış bilgi hem bekleyen yetkilendirme (~2 saat) olabilir;
  Pazarama yanlış anahtarı **400** ile reddediyor (OAuth kalıbı), 401 ile
  değil
- **Modal kaldırıldı, tam sayfa geldi.** `platformcredentialdialog` →
  `platformcredentialpage`. Izgaranın içinde bir yığın; Geri'ye basınca
  Müşteri Ekle formundaki yarım dolu alanlar yerinde kalıyor
- **Durum rozeti büyütüldü:** küçük yazı yerine kart genişliğinde dolgulu
  kutu — yeşil "Bağlı", kırmızı "Bağlı değil", turuncu "Bilgiler girildi"
- **Jeton yenileme devreye alındı.** `refresh()` yazılmıştı ama hiçbir
  yerden çağrılmıyordu. Access jetonu 15 dakikada doluyor ve uygulama
  sessizce körleşiyordu — müşteri listesi boş görünüyordu. 18 API çağrısı
  tek bir `send()` kapısından geçiyor; 401'de jeton yenilenip istek bir kez
  tekrarlanıyor. Eşzamanlı 401'ler için kuyruk eklendi: eski kod yenileme
  sürerken gelen ikinci isteğin geri çağrısını sessizce düşürüyordu

**Context ve kod:** `Sales Platform Accounts` ·
`account.platform_connections` · masaüstü `apiclient`, `platformgrid`,
`platformcredentialpage`

**Kararlar:**
[ADR-0024](../../../02-architecture/adr/tr/0024-hata-yonetimi.md) — hata
kullanıcıya anlaşılır metinle dönüyor, ham hata sızmıyor ·
[ADR-0022](../../../02-architecture/adr/tr/0022-kimlik-bilgisi.md) — jeton
yenileme akışı

---

## 2026-12-02 · Kanal satıcı adı

**OpenSpec change:** `05-kanal-satici-adi`

**Ne istendi:** Firmanın resmî unvanı ile pazaryerindeki mağaza adı aynı
değil, mağaza adı da her kanalda farklı olabiliyor. Sipariş paneli gruplamayı
unvana değil mağaza adına göre yapacak. İş ortağı kaydına, o mağaza adlarının
toplandığı tek bir ad alanı eklendi; üç formda (Firma Bilgileri, Müşteri Ekle,
Müşteri Detayı) aynı kutu ve yanında bir açıklama simgesi gösteriliyor.

**Ne yapıldı:**

- `BusinessPartner` aggregate'ine `channelSellerName` alanı; yapıcı,
  rehydrate ve `Update` imzalarına parametre, getter
- Alan boş bırakılabiliyor; dolduruldu ise sistemde benzersiz. Benzersizlik
  depoya sorularak uygulanıyor (`ExistsByChannelSellerName`), veritabanı
  indeksi ikinci savunma hattı
- Boş dize ↔ `NULL` dönüşümü yalnız `infrastructure/` içinde; `NULL` kavramı
  üst katmanlara sızmıyor. İki boş kayıt çakışmıyor çünkü PostgreSQL benzersiz
  indekste `NULL` değerleri çakıştırmıyor
- Oluşturma ve güncelleme komutlarında çakışma kontrolü; güncelleme kaydın
  kendi adını hariç tutuyor (kullanıcı adres düzeltirken adı aynı bırakıyor).
  Çakışmada `business_partner.channel_seller_name_exists` ile 409
- `openapi.yaml`: üç şemaya alan, oluşturma ve güncellemeye 409 açıklaması
- Masaüstü: üç formun `makeCell` yardımcısına açıklama simgesi parametresi;
  etiket, yer tutucu ve açıklama metni tek yerde tanımlı

**Context ve kod:** `Business Partners` · `partners.business_partners`
(`channel_seller_name` kolonu + `uq_business_partners_channel_seller_name`)

**Testler:** 4 domain birim testi, 4 şema entegrasyon testi, 5 depo
entegrasyon testi, 6 command birim testi, 3 query birim testi. Uçtan uca:
firma kaydına ad girildi, aynı ad müşteriye verilmeye çalışılıp reddedildi,
farklı ad kaydedildi, ad boşaltıldı ve veritabanında `NULL` olarak durduğu
doğrulandı.

**Kararlar:**
[ADR-0008](../../../02-architecture/adr/tr/0008-invariant-korumasi.md) —
aggregate kendi dışındaki kayıtları görmüyor, benzersizlik depoya sorularak
uygulanıyor ·
[ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) — uygulanmış
şema adımına dokunulmadı, yeni adım yazıldı ·
[ADR-0024](../../../02-architecture/adr/tr/0024-hata-yonetimi.md) — çakışma
`KindConflict` ile 409'a çevriliyor ·
[ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) — terim
önce sözlüğe yazıldı (`kanal satıcı adı` / `ChannelSellerName`) ·
[ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) — alan
`command/` ve `query/` handler'larına ayrı ayrı girdi
