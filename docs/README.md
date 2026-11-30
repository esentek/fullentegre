# FullEntegre

Çok satıcı × çok pazaryeri e-ticaret entegrasyon uygulaması. Tek binary,
modüler monolit. Her kurulum tek bir firmaya aittir.

Bu dosya giriş noktasıdır: uygulamanın ne yaptığını, hangi parçalardan
oluştuğunu ve belgelerin hangi sırayla okunacağını anlatır.

---

## 1 · Ne çözüyor

Piyasadaki entegratörler **tek satıcının çok pazaryerini** çözüyor. Buradaki
problem bir adım daha geniş: **çok satıcının çok pazaryeri**, üstüne pazaryeri
olmayan üç satış kanalı.

Ürün dört kanaldan çıkıyor ve bugün hiçbiri diğerinin satışını bilmiyor:

```
  pazaryeri  ·  web sitesi  ·  perakende  ·  toptan
```

Pazaryeri kanalında üç ayrı erişim seviyesi var ve karmaşıklığın tamamı burada:

| Seviye | Erişim | Bugün |
|---|---|---|
| Şirketin kendi hesapları | panel ve API bizde | her hesaba tek tek giriliyor |
| Paneline eriştiğimiz satıcılar | panel ve API bizde | her panele tek tek giriliyor |
| Paneline erişemediğimiz satıcılar | ikisi de bizde değil | hiç görülmüyor |

Aynı taraf aynı anda satıcı, dropshipping müşterisi ve toptan müşteri
olabiliyor; bugün bu sıfatlar hiçbir kayıtta ayrışmıyor.

İşin kendisi — kurallar, akışlar, hot spot'lar —
[`01-domain-design/`](01-domain-design/) altında.

---

## 2 · On bounded context

Her context bir modül klasörü ve bir veritabanı şeması.

| Türkçe | Context adı | Paket · şema | Neyi tutuyor |
|---|---|---|---|
| Hesap bağlantıları | `Sales Platform Accounts` | `accounts` | Hangi satıcının hangi pazaryeri hesabına bağlı olduğu, bağlantının kimlik bilgisi ve durumu |
| Katalog | `Catalog` | `catalog` | Ürünün kanaldan bağımsız tarifi — bizim yazdığımız içerik |
| Listeleme | `Listing` | `listing` | Aynı ürünün bir satış kanalındaki ilanı ve statüsü — statünün sahibi pazaryeri |
| Sipariş | `Order Management` | `order` | Kanalda doğan siparişin görülmesi, hazırlanması ve kapanması |
| Stok | `Inventory` | `inventory` | O üründen kaç tane satılabilir; üretim hareketleri de burada |
| Kargo | `Shipping` | `shipping` | Gönderi, etiket, taşıma süreci |
| Stoksuz tedarik | `Dropshipping` | `dropshipping` | Tedarikçinin bildirdiği ürün ve dışarıda hazırlanan sipariş |
| Taraflar | `Business Partners` | `partners` | Firmanın iş yaptığı kişi ve kurumlar, taşıdıkları roller, cari hesapları |
| Faturalandırma | `Invoicing` | `invoicing` | Fatura entegrasyonu |
| Kimlik | `Identity & Access` | `identity` | Kullanıcı ve erişim yetkileri |

Sınırların nasıl çizildiği ve aralarındaki bağlar
[`01-domain-design/03-bounded-contexts/`](01-domain-design/03-bounded-contexts/03-bounded-contexts.md)
ve [`01-domain-design/04-context-map/`](01-domain-design/04-context-map/04-context-map.md)
içinde.

---

## 3 · Mimari

**Hexagonal architecture temelli clean architecture.** Modüler monolit: on
context tek binary içinde, ayrı servis yok. Her modül kendi klasöründe, dışarıya
tek dosya açıyor, geri kalanı Go'nun `internal/` kuralıyla kapalı.

```
                  +-----------------------------+
                  |         application         |
                  |                             |
  +-------+       |   +---------------------+   |       +------------------+
  |  api  | ----> |   |       domain        |   | <---- |  infrastructure  |
  +-------+       |   +---------------------+   |       +------------------+
                  |                             |
                  +-----------------------------+
```

`api` handler'ların implement ettiği arayüzü kullanır, `infrastructure` ise
`application`'ın outbound port arayüzlerini implement eder. `domain` hiçbir şey
import etmez; üçüncü parti kütüphane oraya giremez. Kural insan denetimine
bırakılmaz, `modules/arch_test.go` içindeki import testiyle zorlanır.

Klasör ve dosya adları "port" ya da "adapter" kelimesini içermez. Hexagonal
eşlemesi her dosyanın başındaki `ROL` / `KALIP` yorumunda yaşar.

---

## 4 · Alınan kararlar

Gerekçeleriyle birlikte [`02-architecture/adr/tr/`](02-architecture/adr/tr/README.md)
altında. Konu başlıkları:

| Konu | Karar |
|---|---|
| Yapı | Modüler monolit, tek binary, Go ve Fiber; modül sınırı `internal/` ve import testiyle kapalı |
| Katmanlar | api · application · domain · infrastructure; bağımlılık içe doğru; outbound port'lar kullanıldığı yerde |
| Domain | Zengin model, kural verinin yanında; invariant yapıcıda korunuyor; aggregate root dışından erişim yok |
| Modüller arası | Senkron ihtiyaç gateway ile, asenkron olan event bus ile; modül başkasının tablosunu okumaz |
| Olay dayanıklılığı | Outbox — aggregate kaydı ve olay aynı transaction'da; en az bir kez teslim, bu yüzden idempotency zorunlu |
| Veri | PostgreSQL ve pgx; modül başına şema; migration kod içine gömülü; ORM yok |
| Dış dünya | Zaman aşımı, tekrar, devre kesici, hız sınırı — her bağlantı için ayrı; senkronizasyon penceresi kendi verimizden türüyor |
| Geçmiş | Ürün ve ilan değişiklikleri domain verisi; pazaryeri tarafındaki fiyat sapması görülüyor ve geri alınabiliyor |
| Güvenlik | Kimlik bilgisi `.env`'deki ana anahtarla şifreli, kodda hiç yok; en kritik kural kayıt sahipliği — hiçbir sorgu yalnız `id` ile çalışmaz |
| İşletme | Tek tip hata, giriş doğrulama, log ve metrik, açılış-kapanış sırası, yapılandırma, beş seviyeli test, CI, yedekleme |
| Arayüzler | Qt masaüstü, React web, Flutter mobil; aralarındaki sözleşme `openapi.yaml` |
| Dil | Koda giren her şey İngilizce, kodu açıklayan her şey Türkçe |

---

## 5 · Bu depoda ne var

Klasörler okuma sırasına göre numaralı. İlk üçü projeyi anlamak için, son
ikisi kullanmak için.

```
  fullentegre/                 kod
  docs/
    README.md                  bu dosya
    01-domain-design/          isin kendisi — problem uzayi
    02-architecture/           mimari kararlar, adr/tr ve adr/en
    03-development-stages/     projenin gelistirme asamalari
    04-api/                    API dokumantasyonu
    05-user-guide/             kullanim kilavuzu, ekran basina
  openspec/                    degisikliklerin yurudugu yer
```

**`01-domain-design/`** domain-driven design'ın stratejik tasarım adımlarını tutar:
domain vision, event storming, subdomain sınıflandırması, bounded context'ler,
context map, sözlük. Sırayla okunur, her belge bir öncekinin çıktısına dayanır.

**`02-architecture/adr/`** mimari karar kayıtlarıdır. Her dosya bir kararı ve
niçin öyle verildiğini anlatır. Kararlar bağlayıcıdır; aykırı bir şey
gerekiyorsa kod değil karar tartışılır. Türkçe sürüm asıl kaynaktır.

**`03-development-stages/`** projenin nasıl geliştiğini adım adım tutar.
Geliştirme **spec-driven development** yaklaşımıyla yürüyor; bunun için
**OpenSpec** kullanılıyor. OpenSpec ile gerçekleştirilen her özelliğin (change)
geliştirme aşaması buraya bir dosya olarak kaydediliyor: ne istendi, ne
yapıldı, hangi context'lere dokunuldu, hangi karar uygulandı.

Bu klasör **okumaya yöneliktir** — geliştiricinin ve projeyi inceleyenin takibi
için tutulur. Dosyaları Claude ajanı yazar, ama çalışırken okumaz; uygulamanın
davranışını belirleyen hiçbir şey burada durmaz.

**`04-api/`** uygulamanın dışarıya açtığı uçların dokümantasyonu. Masaüstü, web
ve mobil arayüzlerin hepsi aynı uçları kullanıyor; sözleşme `openapi.yaml`
dosyasıdır.

**`05-user-guide/`** kullanım kılavuzu, ekran başına bir dosya. Bir ekranın
bugün ne yaptığını ve pazaryerine göre nerede farklılaştığını anlatır.
`03-development-stages/` geçmişi tutar, bu klasör bugünü tutar.

`04-api/` ve `05-user-guide/` henüz boş; kod yazıldıkça doluyor.
