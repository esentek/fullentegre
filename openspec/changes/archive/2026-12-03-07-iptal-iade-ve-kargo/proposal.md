# Proposal

## Why

Sipariş panelinde Yeni, Gönderime Hazır, Kargoda ve Teslim akışı çalışıyor.
Geriye panelin iki eksiği kaldı:

**İptal ve iade panele güvenilir biçimde ulaşmıyor.** Pazaryerinde iptal
edilen sipariş bizde Yeni sekmesinde asılı kalabiliyor; Trendyol'da müşteri
iade talebi açtığında paket hâlâ Teslim sekmesinde duruyor, çünkü Trendyol'da
iade paketin statüsü değil **ayrı bir kaynak** (`/claims`) ve o kaynağı hiç
çekmiyoruz. Kullanıcı panele bakıp "bu sipariş hâlâ bende mi" sorusuna cevap
alamıyor.

**Kargo firması değiştirme hiç yapılmadı.** Düğme arayüzde duruyor ama pasif;
sunucuda uç yok. Pazaryeri yanlış taşıyıcı atadığında kullanıcı bizim
panelimizden çıkıp pazaryeri paneline gitmek zorunda — bu, projenin
"satıcı iki paneli birlikte kullanabilmeli" ilkesine değil, "bizim panel
yetersiz" sonucuna çıkıyor.

## What Changes

### İptal ve iade

- Dört pazaryerinin iptal ve iade sinyalleri tek bir yerel kurala bağlanır;
  paket **tek** yerel durum taşımaya devam eder (iki sekmede birden görünmek
  bugün de imkânsız, bu korunur).
- Trendyol için yeni bir opsiyonel outbound port: iade talepleri paket
  çekmeden **ayrı** bir kaynaktan okunur. Diğer üç pazaryerinde iade normal
  çekme turunda bir statü olarak geldiği için ek uç gerekmez.
- İade talebi açılan **teslim edilmiş** paket İade'ye geçer. Mevcut geçiş
  kuralı buna zaten izin veriyor; eksik olan sinyalin kendisi.
- Pazaryeri listelerinden **kaybolan** açık paket için kayıp tespiti: iki
  turda da görünmeyen paket, bekleme süresi dolduktan sonra iptal sayılır.
  Bugün böyle bir paket panelde sonsuza kadar duruyor.
- İade talebinin **cevap süresi** panelde görünür. Trendyol 48 saat sonra
  aksiyon alınmayan iadeyi otomatik kabul ediyor; bu bir bildirim değil,
  saati işleyen bir iş.

### Kargo firması değiştirme

- Yeni opsiyonel outbound port: bir paket için **izin verilen taşıyıcıları
  listele** ve **taşıyıcıyı değiştir**.
- Hangi pazaryerinde, hangi yerel durumda bu işlemin sunulacağına mevcut
  yetenek beyanı karar verir; arayüzde pazaryeri adı geçen koşul yazılmaz.
- Pazaryerinin reddi ile hız sınırı **ayrı** hatalardır ve kullanıcıya ayrı
  mesaj gösterilir.
- İşlem hem tek paket hem toplu seçim için sunulur.

### Kapsam dışı

- **Kargo etiketi yazdırma** — ayrı bir iş, bu değişiklikte yok.
- **Paket bölme** — ayrı bir iş.
- **İade onaylama ve ret talebi** — bu değişiklik iadeyi *görünür* kılar,
  *karara bağlamaz*. Onaylama Trendyol'da 5 istek/dakika sınırlı ve geri
  alınamaz; kendi değişikliğini hak ediyor.
- **Tedarik edememe bildirimi** (satıcının kendi iptali) — bu değişiklik
  pazaryerinden **gelen** iptali işler, bizden **giden** iptali değil.
- **Trendyol kargo firması değiştirme ucu** — belgemizde hız sınırı var ama
  adresi ve gövdesi yok. Portaldan teyit edilene kadar Trendyol bu porta
  kaydedilmez; diğer üç pazaryeri etkilenmez.

## Capabilities

### New Capabilities

- `order/order-closure`: Siparişin kapanma yollarının yerel karşılığı.
  Pazaryerinden gelen iptal ve iade sinyallerinin okunması, kaybolan
  paketin tespiti, kapalı durumların panele yansıması.

  Gereksinim başlıkları:
  - Pazaryerinde iptal edilen paket panelde iptal görünür
  - İade talebi açılan teslim edilmiş paket iadeye geçer
  - Kapanan paket açık sekmelerden düşer
  - Pazaryeri listelerinden kaybolan paket bekleme süresinden sonra iptal sayılır
  - İade talebinin cevap süresi panelde görünür
  - Kapalı durumlar kapalı sipariş turunda taranır

- `order/cargo-carrier-change`: Bir paketin taşıyıcısının pazaryeri
  üzerinden değiştirilmesi.

  Gereksinim başlıkları:
  - Paket için izin verilen taşıyıcılar listelenir
  - Taşıyıcı değiştirme yalnız destekleyen pazaryerinde ve uygun durumda sunulur
  - Taşıyıcı değişikliği pazaryerine bildirilir ve sonuç panele yazılır
  - Pazaryerinin reddi ile hız sınırı ayrı mesaj verir
  - Taşıyıcı değişikliği paket numarasını ve kargo kodunu bozmaz
  - Toplu seçimde taşıyıcı tek tek değiştirilir

### Modified Capabilities

Yok. Sipariş panelinin mevcut yetenekleri (`06-siparis-paneli` change'i ile
yazılan `order/marketplace-order-sync` ve `order/order-panel`) bu
değişiklikte henüz ana spec'lere alınmadığı için delta yazılmıyor; yeni
gereksinimler kendi yeteneklerinde duruyor.

## Impact

**Kod**

- `modules/order/internal/application/port.go` — iki yeni opsiyonel port
  (`CargoCarrierChanger`, `ClaimFetcher`) ve taşıdıkları tipler.
- `modules/order/internal/application/command/` — taşıyıcı değiştirme ve
  toplu taşıyıcı değiştirme use case'leri; kayıp paket tespiti senkron
  handler'ına eklenir.
- `modules/order/internal/application/query/` — izin verilen taşıyıcıları
  listeleme use case'i.
- `modules/order/internal/domain/` — kapanma kuralları ve kayıp paket
  bekleme süresi; `LocalStatus` geçiş tablosuna dokunulmaz.
- `modules/order/internal/infrastructure/marketplace/` — dört adapter'ın
  iptal/iade eşlemesi; Hepsiburada ve Pazarama taşıyıcı değiştirme;
  Trendyol iade talebi çekme.
- `modules/order/module.go` — iki yeni tablo (hangi pazaryeri hangi portu
  uyguluyor).
- `cmd/server/main.go` — yeni korunan uç öneki yoksa dokunulmaz.
- `fullentegre/desktop/` — taşıyıcı değiştirme kutusu, toplu işlem menüsü,
  iade süre göstergesi.

**Şema**

- `orders.packages` — kayıp paket adaylığının ilk görülme anı.
- İade talebi için ayrı tablo mu, paket üzerinde alan mı — design.md'de
  karara bağlanır.

**API**

- Yeni uçlar: paket için taşıyıcı listesi, taşıyıcı değiştir, toplu
  taşıyıcı değiştir. `openapi.yaml` güncellenir ve mevcut uyum testi geçer.

**Dayandığı kararlar**

- ADR-0023 senkronizasyon — iki tur ve kapalı sipariş penceresi.
- ADR-0019 idempotency — tekrar işlemek zararsız.
- ADR-0036 kayıt sahipliği — hiçbir sorgu yalnız id ile çalışmaz.
- ADR-0006 port yerleşimi — opsiyonel portlar, adapter'lar birbirini
  import etmez.
- ADR-0040 use case yerleşimi — command ve query ayrımı.

Hiçbir ADR değiştirilmiyor.
