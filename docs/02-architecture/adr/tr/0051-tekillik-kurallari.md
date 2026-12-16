# ADR-0051 — Sistem kodu üründe, barkod ve satıcı kodu firma genelinde tekil

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** iş gereksinimi
- **Değişen madde:** [ADR-0049](0049-kalem-bagi-varyantta.md) ve
  [ADR-0043](0043-urun-kaydi.md) sistem kodunun yerini hiç konuşmamıştı;
  alan varyantta duruyordu. Bu ADR onu ürüne taşıyor ve tekillik
  kurallarını yazıyor. Her iki ADR'nin diğer kararları yürürlüktedir;
  özellikle ADR-0043'ün grup kodu kararı (kanal kartını toplayan kodun
  üretilmesi ve değişmemesi) **değişmedi**.
- **İlgili:** [ADR-0036](0036-guvenlik-tabani.md),
  [ADR-0043](0043-urun-kaydi.md), [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md),
  [ADR-0049](0049-kalem-bagi-varyantta.md)

## Bağlam

Üç pazaryerinin ürün belgesi de aynı modeli istiyor:

| | Ortak model kodu | Varyant başına tekil kod | Barkod |
|---|---|---|---|
| Trendyol | `productMainId` — zorunlu, 40 hane, panelde "Model Kodu" | `stockCode` — "tedarikçi iç sistemindeki **unique** stok kodu", 100 hane | `barcode` zorunlu, 40 hane |
| Hepsiburada | `VaryantGroupID` — "aynı değere sahip kayıtlar aynı ürünün varyantlarıdır" | `merchantSku` — UPPERCASE, boşluksuz | `Barcode` (EAN13) |
| n11 | `productMainId` — "ürüne ait tüm modeller için aynı id yazınız" | `stockCode` — zorunlu, "uniq", 255 hane | `barcode` |

Trendyol belgesi bunu açıkça yazıyor: *"Bir ürünün birden fazla
variant'ı olması durumunda `productMainId` değeri AYNI olacak şekilde
gönderilmesi beklenmektedir. Ürünün sadece `attributes` bölümü
farklılaştırılmalıdır."*

Bizde durum şöyleydi:

- **Sistem Kodu varyantta duruyordu** ve varyant başına tekildi. Aynı
  ürünün iki varyantı iki ayrı iç kod taşıyordu; kullanıcı ürününü tek
  koddan arayamıyordu.
- **Barkod yalnız ürün içinde tekildi** (`product_id, barcode`). Aynı
  barkod iki ayrı üründe durabiliyordu. Pazaryeri bize siparişi barkodla
  söylüyor; iki kayıt aynı barkodu taşıyınca hangi malın çıkacağı
  belirsiz kalıyor.
- **Satıcı kodunun hiç tekillik kısıtı yoktu.** Pazaryerleri stok ve
  fiyat güncellemesini bu koda göre yapıyor; iki varyant aynı kodu
  taşırsa güncelleme yanlış kayda gider.

## Karar

### 1 · Sistem kodu ürünün alanıdır

`SystemCode` `Product` üzerinde durur. Bir ürünün bütün varyantları aynı
iç kodu paylaşır.

Boş olabilir. **Doluysa firma genelinde tekildir:** aynı sistem kodlu
ikinci bir ürün açılamaz.

Hiçbir kanala gönderilmez. Kanala giden model kodu `GroupCode`'dur ve o
sistem tarafından üretilir, değişmez (ADR-0043). İkisi ayrı yaşar: biri
kullanıcının kendi kodu, öteki kanal kartının kimliği.

### 2 · Barkod firma genelinde tekildir

`product_variants.barcode` tekillik kısıtı `(product_id, barcode)`
yerine `(seller_id, barcode)` olur. Boş barkod çakışma sayılmaz; barkod
bir kanalda zorunlu değil.

### 3 · Satıcı kodu firma genelinde tekildir

`product_variants.merchant_sku` için `(seller_id, merchant_sku)` tekillik
kısıtı eklenir. Boş kod çakışma sayılmaz.

### 4 · Kapsam firmadır, satıcı değil

Üç kısıtın hepsi `seller_id` kolonuyla kurulur. ADR-0048'in okunuşuyla:
katalog kayıtlarında bu kolon **firmayı** gösterir. Kod aynı firmanın
iki ürününde çakışamaz; başka bir firmanın kodu bizi ilgilendirmez.

### 5 · İhlal kullanıcıya hangi kuralın kestiğini söyler

Veritabanı aynı tabloda birden çok tekil indeks taşıyor. İhlal
yakalandığında kısıt adı okunur ve hata ona göre seçilir: sistem kodu,
barkod ve satıcı kodu için ayrı mesajlar. Tek mesaj yazılsaydı kullanıcı
yanlış alanı aramaya giderdi.

## Sonuçları

- `catalog.products` tablosuna `system_code` kolonu ve
  `ux_products_system_code (seller_id, system_code)` kısmi tekil indeksi.
- `catalog.product_variants.system_code` kolonu ve indeksi düşer.
- `ux_product_variants_barcode` artık `(seller_id, barcode)`.
- `ux_product_variants_merchant_sku (seller_id, merchant_sku)` eklenir.
- Ürün formunda "Sistem Kodu" kutusu Genel Bilgiler bölümüne taşınır.
- Taşınacak veri yok: karar alındığında tabloda sıfır ürün vardı.

## Neden diğerleri değil

### Sistem kodunu varyantta bırakıp grup kodunu kullanıcıya açmak

Kullanıcı kanal model kodunu kendisi yazardı ve "ortak kod" ihtiyacı
böyle karşılanırdı.

Elendi çünkü grup kodu kanal kartının kimliği: değişirse kart bölünür ve
eski karttaki yorumlar, puanlar ve satış geçmişi kopar. Kullanıcının
elinde olmaması bilerek verilmiş bir karar (ADR-0043). İç kod ile kanal
kodu ayrı yaşıyor.

### Barkodu ürün içinde tekil bırakmak

Bugünkü hâliydi. Elendi çünkü pazaryeri siparişi barkodla söylüyor ve
barkod bizde tekil değilse eşleştirme iki kayıt arasında kalıyor.

### Tekilliği uygulama katmanında sorgu ile kontrol etmek

Kayıttan önce "bu kod var mı" diye sorulabilirdi. Elendi çünkü iki
eşzamanlı kayıt arasında yarış var: ikisi de sorguyu geçip ikisi de
yazar. Kısıt veritabanında duruyor; uygulama yalnız ihlali okunur bir
mesaja çeviriyor.
