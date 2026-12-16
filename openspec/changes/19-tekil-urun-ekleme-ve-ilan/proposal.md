# Proposal

## Why

Bugün ürün yalnız sistemin içinde açılıyor; hiçbir satış kanalına
gönderilemiyor. Kullanıcı ürünü pazaryerinin kendi panelinde bir daha
açmak zorunda kalıyor ve aynı bilgi dört ayrı yerde elle giriliyor.

Üstelik bugünkü ürün kaydı satılan şeyi tam karşılamıyor: tek barkod ve
tek fiyat taşıyor, oysa satılan şey varyanttır — aynı ayakkabının 38, 39,
40 numarası ayrı barkod, ayrı stok, ayrı fiyattır.

## What Changes

### Ürün kaydı

- Ürün **firmaya** ait; satıcı yalnız ilan tarafında. Katalogdaki
  `seller_id` kolonu bugün zaten firmanın kaydını gösteriyor (tek değer:
  sahip kaydı), yani kolon düşmüyor — **adı yanlış, davranışı doğru.**
  Gereksinim metni düzeltiliyor.
- Ürüne **sahip** alanı geliyor: firma kendisi ya da başka bir firma
  (bize listelemesi için ürün veren taraf). Bu `seller_id`'den AYRI bir
  alan: biri kurulumun firmasını, öteki malın kimin olduğunu söylüyor.
- Ürün **şemsiye** oluyor; satılan birim varyant.

### Varyant

- Her ürün en az bir **varyant** taşıyor. Varyantsız ürün yok, tek
  varyantlı ürün var.
- Varyant kendi kodlarını taşıyor: sistem kodu (dışarı çıkmaz), barkod,
  satıcı stok kodu.
- Varyant kendi fiyatını, stoğunu ve KDV oranını taşıyor. Stok yine
  **bağlı kalemden** okunuyor, varyantta saklanmıyor.
- Varyant grup kodu **üretiliyor**, insan okunur koddan kesilmiyor.

### Kanallar

- Hedef artık yalnız pazaryeri değil **kanal**: pazaryerleri ve web
  sitesi (IdeaSoft) aynı port'un uygulamaları.
- Kanal listesi **veriden** geliyor: API bağlantısı olan her satıcının
  her kanalı. Yeni kanal eklenince ekran kodu değişmiyor.
- Sistem kategorisi seçilince her kanalın karşılık kategorisi
  eşleştirmeden geliyor; kategori **kilitli değil**, değiştirilebiliyor.
- Her kanalın kategori öznitelikleri o kanalın API'sinden çekilip forma
  basılıyor. Zorunlular üstte, opsiyoneller kapalı.
- Varyant yapan öznitelik **varyant başına** soruluyor.
- Her varyantın her kanal için ayrı değer satırı var: barkod, satıcı
  kodu, fiyatlar, stok, KDV. Değerler ortaktan **türetiliyor**; elle
  yazılan **korunuyor**.
- Kanal kuralı (13 hane barkod dolgusu, büyük harfe çevirme, liste
  fiyatı ≥ satış fiyatı) **tek yerde**, kanal adaptöründe duruyor.
  Masaüstü hiçbir kanal kuralı bilmiyor.
- **Sessiz kırpma yok.** Değer kanal kuralı yüzünden değişiyorsa
  değişmiş hâli ekranda görünüyor.
- Barkod gönderimden önce kanalın **kataloğunda aranıyor** ve sonucu
  kullanıcıya söyleniyor; gönderim engellenmiyor.

### Aktarım şablonları

- **Satıcı × kanal** başına gönderim şablonu: kargo firması, depo
  adresleri, hazırlık süresi, desi.
- Şablonun alanları **kanaldan** geliyor; her kanal farklı şey istiyor.
- Menüde Ürün Yönetimi altında yeni bir bölüm.

### Görseller

- Görsel ya **adres** olarak yapıştırılıyor ya **dosya** olarak
  yükleniyor.
- Yüklenen dosyanın kalıcı kaynağı **yerel disk**; kanala verilen
  herkese açık adres tek kullanımlık ve her gönderimden önce
  doğrulanıyor.

### Kapsam dışı

- **Gönderim ve takip** — asenkron gönderim, statü izleme, reddedilen
  ürün ekranı, ilan bağlama. Ayrı bir change olacak.
- Çoklu ürün ekleme.
- Dropshipping ürün yönetimi (tedarikçi XML'inden ürün çekme).
- Ürün tipi kavramı: **getirilmiyor.** Stok davranışı kaleme ait
  (ADR-0041), ürüne tip konulmuyor.

## Capabilities

### New Capabilities

- `catalog/product-variant`: Satılan birimin kaydı — kodları, fiyatı,
  kaleme bağı, grup kodu.
  - Varyant satılan birimdir
  - Varyant kendi kodlarını taşır
  - Varyantın stoğu bağlı kalemden okunur
  - Varyant grup kodu üretilir ve bir daha değişmez
  - Varyantlar arasında yalnız belirli alanlar farklılaşır

- `catalog/channel-attribute`: Bir kanal kategorisinin öznitelik şeması —
  nereden okunduğu, nasıl saklandığı, formda nasıl sorulduğu.
  - Kanal kategorisinin öznitelikleri kanaldan okunur ve saklanır
  - Zorunlu öznitelikler üstte, opsiyoneller kapalı gösterilir
  - Varyant yapan öznitelik varyant başına sorulur
  - Öznitelik değeri kanalın kendi listesinden seçilir

- `catalog/channel-publication`: Bir varyantın bir kanala hangi
  değerlerle gideceği.
  - Her varyantın her kanal için ayrı satırı vardır
  - Kanal değeri ortaktan türetilir, elle yazılan korunur
  - Kanal kuralı yalnız kanal adaptöründe durur
  - Değer kanal kuralıyla değişiyorsa değişmiş hâli görünür
  - Barkod gönderimden önce kanalın kataloğunda aranır
  - Kanal listesi bağlantılardan gelir

- `catalog/transfer-template`: Satıcı ve kanal başına gönderim şablonu.
  - Aktarım şablonu satıcı ve kanal başına tanımlanır
  - Şablonun alanları kanaldan gelir
  - Şablonu olmayan satıcıya gönderim hazırlanmaz

- `catalog/product-image`: Ürün görselinin alınması ve kanalın
  erişebileceği adrese dönüşmesi.
  - Görsel ya adrestir ya dosyadır
  - Yüklenen görselin kalıcı kaynağı yereldir
  - Herkese açık adres ömre göre seçilir ve doğrulanır
  - Kanalın görsel kuralları gönderimden önce denetlenir

### Modified Capabilities

- `catalog/product`: Sahiplik kuralı değişiyor ve ürün şemsiyeye
  dönüşüyor.
  - Ürün yalnız sahibi satıcıya görünür → **Ürün firmaya aittir** (aynı
    filtre, düzeltilmiş gerekçe)
  - Ürün satış alanlarını taşır → barkod ve fiyat varyanta iniyor
  - Ürün en az bir varyant taşır (yeni gereksinim)
  - Ürünün sahibi firma ya da başka bir firma olabilir (yeni gereksinim)

## Impact

### Dayandığı kararlar

- [ADR-0004](../../../docs/02-architecture/adr/tr/0004-modul-yerlesimi.md),
  [ADR-0006](../../../docs/02-architecture/adr/tr/0006-hexagonal.md) katmanlar ve port/adapter
- [ADR-0040](../../../docs/02-architecture/adr/tr/0040-use-case-yerlesimi.md) command/query yerleşimi
- [ADR-0041](../../../docs/02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kaleme tip alanı konulmaz
- [ADR-0044](../../../docs/02-architecture/adr/tr/0044-kategori-kaynagi.md) kategori kaynağı
- [ADR-0046](../../../docs/02-architecture/adr/tr/0046-kosullu-kategori-eslesmesi.md) koşullu kategori eşleşmesi
- [ADR-0047](../../../docs/02-architecture/adr/tr/0047-butun-pazaryeri-agaclari.md) bütün kanal ağaçları

### Değiştirdiği karar

- [ADR-0036](../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md) §10 **kayıt sahipliği**.
  Kural **yürürlükte kalıyor**, ama adı düzeltiliyor: katalog
  kayıtlarında filtre satıcı değil **firma** kimliğiyle çalışıyor ve
  bugün zaten öyle çalışıyor. İlan, sipariş ve kanal hesabında filtre
  satıcı kimliğiyle çalışmaya devam ediyor. Yeni bir ADR bu ayrımı
  yazacak; eski ADR silinmeyecek.

### Dokunulan yerler

| Katman | Ne |
|---|---|
| Şema | `catalog.products` (sahip alanı ekleniyor), yeni `catalog.product_variants`, `catalog.channel_publications`, `catalog.transfer_templates`, `catalog.channel_attributes` |
| Domain | `Product`, yeni `ProductVariant`, `ChannelPublication`, `TransferTemplate` |
| Port | kanal adaptörü için öznitelik şeması, kural uygulama ve katalog sorgusu portları |
| Adapter | dört kanalın ürün tarafı; görsel barındırma |
| API | ürün uçları, öznitelik uçları, şablon uçları |
| Masaüstü | Ürün Ekle sayfası baştan, yeni Aktarım Şablonları ekranı, menüye yeni bölüm |

### Dışa bağımlılık

Dört kanalın ürün API'si. Alan kuralları, sınırları ve tuzakları
`design.md` içinde kanal kanal çıkarıldı.
