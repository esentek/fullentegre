# Design

## Context

Dört pazaryerinin ürün gönderim uçları ayrı ayrı araştırıldı (14 Aralık
2026). Araştırma hem resmi geliştirici sitelerinden hem depodaki yerel
kopyalardan yapıldı. Tasarımın tamamı o bulgulara dayanıyor.

**Önce iki düzeltme, çünkü bugünkü belgelerimiz yanlış:**

1. **Trendyol V1 ölü.** `POST /integration/product/sellers/{sellerId}/products`
   **15 Ekim 2026'da kullanımdan kaldırıldı.** Doğrusu:
   `POST /integration/product/sellers/{sellerId}/v2/products`.
   [ADR-0053](../../../docs/02-architecture/adr/tr/0053-urun-gonderimi.md)
   bağlam tablosu ve yerel belgeler eski adresi taşıyor.
2. **Pazarama'da ürün ekleme sonucu yanlış uçtan soruluyor.**
   `product/create` sonucu `getProductBatchResult` ile sorulur;
   `lake-projections` yalnız fiyat/stok ve satışa aç-kapat içindir.
   `docs/04-api/api_dokumantasyonlari/pazaryeri_statu_islemleri.md`
   (289-291) ve ADR-0053 bunu karıştırıyor.

Ayrıca kullanışlı bir keşif: Trendyol dokümanı makine okunur veriyor —
`developers.trendyol.com/llms.txt` indeks, her doküman adresinin sonuna
`.md`, `/reference/<operationId>.md` ise tam OpenAPI şeması.

## Goals / Non-Goals

**Goals**
- Ürünü dört pazaryerine gönderebilmek ve sonucunu izleyebilmek.
- İlanın pazaryeriyle bağını kurmak; var olan ilanı yeniden açmamak.
- İlan durumunu ve o durumda yapılabilecekleri ekrana taşımak.
- Boru hattını kaynaktan bağımsız kurmak (ileride tedarikçi akışı).

**Non-Goals**
- Ürün güncelleme sayfası ve ana üründeki toplu güncelleme — ayrı change.
- İlan başına stok/fiyat güncelleme işlemleri — ayrı change.
- Pazaryerinden toplu ilan içe aktarma — ayrı change.
- Sipariş düşümü — change 19'un 15.7 görevi.

## Araştırma bulguları — dört pazaryeri yan yana

### Gönderim ve sonuç

| | Gönderim ucu | Takip anahtarı | Sonuç ucu | Anahtar ömrü | Azami kalem |
|---|---|---|---|---|---|
| Trendyol | `POST .../v2/products` | `batchRequestId` | `GET .../products/batch-requests/{id}` | **4 saat** | 1000 |
| Hepsiburada | `POST /product/api/products/import?version=1` (form-data) | `trackingId` | `GET /product/api/products/status/{id}` *(yol şüpheli)* | yazılı değil | yazılı değil |
| n11 | `POST /ms/product/tasks/product-create` | `ID` (taskId) | `POST /ms/product/task-details/page-query` | yazılı değil | 1000 |
| Pazarama | `POST /product/create` | `data.batchRequestId` | `GET /product/getProductBatchResult` | **4 saat** | 500 |

### Üç durumun alanları

| | İşin durumu | Kalemin sonucu | Hata metni | Ürünün durumu |
|---|---|---|---|---|
| Trendyol | `status`: `IN_PROGRESS` \| `COMPLETED` | `items[].status`: `SUCCESS` \| `FAILED` | `items[].failureReasons[]` | `unapproved` (`pendingApproval`/`rejected`) → `approved` + `onSale` |
| Hepsiburada | batch alanı **yok** | `importStatus`: `PROCESSING`/`SUCCESS`/`FAILED` | `importMessages[]`, `validationResults[]`, `taskDetails.reason` | `productStatus`: `WAITING`/`MISSING_INFO`/`PRE_MATCHED`/`MATCHED`/`REJECTED`/… |
| n11 | `status`: `IN_QUEUE`/`PROCESSED`/`REJECT` | `skus.content[].status`: `SUCCESS`/`FAIL` | `skus.content[].reasons[]` | `status`: `InCatalogApproval`/`InApproval`/`Active`/`CatalogRejected`/… |
| Pazarama | `status`: 1/2/3 | `failedProducts[]` | `failedProducts[].errorReason` | `state` + `stateDescription` |

### Gönderimden sonra ne oluyor

- **Trendyol:** `SUCCESS` → ürün **onay sürecine girer**, `unapproved`
  havuzunda `pendingApproval`. Onaylı olmak yayında olmak değil; `onSale`,
  `locked`, `archived`, `blacklisted` ayrı bayraklar.
- **Hepsiburada:** `MATCHED` olunca ilan **kendiliğinden doğuyor ama satışta
  değil** — fiyat ve stok ayrıca gönderilmeli. Belgenin kendi içinde çelişki
  var (bir yerde "otomatik satışa açılır", başka yerde "açmaz"); güvenli yol
  ilanı okuyup satılabilir değilse beslemek.
- **n11:** barkod/`catalogId` verilirse katalog onayı atlanıyor, ürün
  "Satıcı Onayı Bekliyor"da açılıyor. Verilmezse `InCatalogApproval`
  kuyruğuna giriyor.
- **Pazarama:** onay sürecine giriyor; onaylanınca `approved` listesine
  geçiyor.

**Hiçbirinde resmi onay süresi yazmıyor.** Dördü de. Koda sabit bekleme
süresi yazılmayacak.

### Güncelleme yolları birbirine benzemiyor

| | İçerik güncelleme |
|---|---|
| Trendyol | Onaysızda `unapproved-bulk-update`; onaylıda `content-bulk-update` + `variant-bulk-update`. Barkod, `productMainId`, `brandId`, `categoryId` onaylıda değişmez. |
| Hepsiburada | `MISSING_INFO`/`PRE_MATCHED`'te yeniden `import`; `MATCHED`'te import kapalı, `ticket-api` ile `hbSku` üzerinden kısmi güncelleme. |
| n11 | `product-update`, yalnız `Active`/`Suspended`. Marka, renk, beden **hiç** güncellenmiyor. |
| Pazarama | **İçerik güncelleme ucu yok.** Yalnız fiyat, stok, KDV, satışa aç/kapat. Başlık ve görsel ancak panelden. |

### Hız sınırı

- **Trendyol:** servis grubu başına, satıcının listeleme seviyesine göre.
  Yazma 200–600 istek/dk (gönderim, güncelleme, silme ortak havuz), okuma
  1000–2000 istek/dk. Üstüne: aynı uca **10 saniyede en fazla 50 istek**.
- **Hepsiburada:** katalog 180 istek/dk/IP; `ticket-api` 100 istek/dk/IP.
- **n11:** resmi sınır **yayınlanmamış**.
- **Pazarama:** istekler arası **10 saniye**, satıcı bazında.

## Decisions

### 1 · Üç durum üç alan, biri ötekinden türetilmez

İşin durumu, kalemin sonucu ve ilanın durumu ayrı saklanır.

Araştırma dördünde de üçünün bağımsız olduğunu gösterdi: n11'de `PROCESSED`
iken bütün kalemler `FAIL` olabiliyor; Hepsiburada'da `importStatus: SUCCESS`
iken ürün "bilgileri eksik" statüsünde kalıyor; Trendyol'da `COMPLETED`
dönerken `failedItemCount > 0` olabiliyor.

**Alternatif — tek bir "durum" alanı.** Elendi: üç soruyu tek alanla
cevaplamak, cevapların ikisini kaybetmek demek.

### 2 · İki ayrı döngü: anahtar ve mutabakat

```
  DONGU 1  takip anahtari            DONGU 2  mutabakat
  --------------------------        -----------------------------
  omru: saatler                     omru: surekli
  sorusu: "istek islendi mi"        sorusu: "ilan hangi statude"
  anahtar: batchRequestId /         anahtar: BIZIM kodumuz
           trackingId / taskId               (barkod, stok kodu)
  biter: sonuc okununca ya da       biter: hic
         pencere dolunca
```

Gerekçe: anahtar ömrü kısa (Trendyol ve Pazarama'da dört saat), onay süreci
uzun ve belirsiz. n11 belgesi açıkça yazıyor: ürün onayı task'tan
öğrenilmez.

Mutabakat döngüsü var olan uçları kullanıyor: Trendyol `approved` /
`unapproved` / `product/{barcode}`, Hepsiburada
`products-by-merchant-and-status`, n11 `product-query`, Pazarama
`approved` / `unapproved`.

**Alternatif — tek döngü, anahtarı süresiz yokla.** Elendi: anahtar dört
saat sonra geçersiz ve onay günler sürebiliyor.

### 3 · İzin matrisi veri, kod değil

"Şu statüde şu işlem yapılabilir mi" sorusunu her kanal adaptörü bir tablo
olarak bildirir. Ekran tabloyu sorar, düğmeyi ona göre çizer.

Matrisin kaynağı zaten yazılı:
`docs/04-api/api_dokumantasyonlari/pazaryeri_statu_islemleri.md`.

**Alternatif — ekranda koşul.** Elendi: dört pazaryeri × sekiz statü ×
altı işlem, `if` ile yazıldığında okunmaz oluyor ve beşinci pazaryerinde
her ekran tek tek açılıyor.

### 4 · Ham statü ve ham hata metni

Pazaryerinin statü adı ve hata cümlesi olduğu gibi saklanır, ekranda öyle
gösterilir. Yanında bizim ürettiğimiz küçük ve sabit bir durum durur; boru
hattı ona bakar.

Gerekçe iki tane. Biri: çevrilirse kullanıcı pazaryeri panelinde aynı
kelimeyi bulamaz. İkisi: pazaryerleri hata **kodu** vermiyor — Trendyol
`failureReasons` kodsuz string dizisi, n11 serbest Türkçe metin, Pazarama
`errorReason` serbest metin. Metin tek kaynak.

Aynı kalem için birden çok hata metni dönebiliyor (Pazarama örneğinde iki
tane). Hepsi saklanır.

### 5 · İlan anahtarı satıcıyı içerir

`channel_publications` bugün `(variant_id, channel)` ile tekil; hedef
satıcıyı taşımıyor. Aynı varyantı iki satıcı aynı pazaryerinde satınca tek
satırı paylaşıyorlar — oysa iki ayrı ilan, iki ayrı kimlik, iki ayrı stok.

Anahtar `(variant_id, channel, target_partner_id)` olur. Satıra pazaryeri
kimliği, ham statü ve son hata eklenir.

### 6 · Gönderimden önce sorulur, körlemesine açılmaz

Gönderimden önce barkod o satıcıda sorulur. İlan varsa bağlanılır,
açılmaz.

Sorgu uçları: Trendyol `GET .../product/{barcode}`, Hepsiburada
`check-product-status`, n11 `product-query?stockCode=`, Pazarama
`getProductTitleCodeSearch` / `approved` listesi.

Sorgulanamazsa (ağ ya da yetki hatası) gönderim yapılmaz, iş yeniden
denenir. Körlemesine açmak, müşterinin iki yıllık ilanının yanına ikinci bir
ilan koymak demek.

**Alternatif — gönder, "zaten var" hatası gelirse bağlan.** Elendi:
Trendyol'un bu durumda ne döndüğü **belgelenmemiş** ve hata metni kodsuz.
Hataya göre davranmak tahmine dayanırdı.

### 7 · "Güncelle" tek bir iş değil

Boru hattı adaptöre "güncelle" diyemez. Adaptöre sorulan şudur: *bu ilan bu
statüdeyken şu alanları güncelleyebiliyor musun?*

Gerekçe tabloda: Pazarama'da içerik güncelleme ucu **hiç yok**;
Hepsiburada'da statüye göre iki ayrı yol; n11'de marka/renk/beden hiçbir
zaman güncellenmiyor; Trendyol'da onaylı/onaysız iki ayrı servis ailesi.

ADR-0053'ün 7. maddesi ("ikinci gönderim açmaz, günceller") bu yüzden
evrensel değil; kanal başına cevaplanır.

### 8 · Doğrulanamayan alanlar tip bağlamaz

Araştırma dört pazaryerinde de doğrulanamayan alanlar bıraktı: n11
`rejectInfo` alt şeması, Pazarama ret sebebinin hangi alanda olduğu,
Hepsiburada sonuç sorgulama yolunun iki aday arasında hangisi olduğu,
Trendyol `attributes` alan adlandırmasındaki iki resmi kaynak çelişkisi.

Bu alanlar ham JSON olarak saklanır, tipe bağlanmaz ve ilk canlı
gönderimde loglanır. Şema oradan sabitlenir.

Bilinmeyen enum değeri hata değildir: güvenli tarafa düşer ("henüz
bitmedi" / "elle incele").

### 9 · Boru hattı kaynağı tanımaz

Kaynak ile kanal arasındaki ortak dil, varyant başına kanal değerleri ve
öznitelik değerleridir — bugün `channel_publications` ve
`channel_attribute_values` zaten bunu tutuyor.

Kaynak o kutuyu doldurur, kanal okur. İkisi birbirini tanımaz.

**Bilinen gerilim:** tedarikçi akışından gelen ürünün bizde kalemi yok;
ADR-0049 ise "her varyant en az bir kaleme bağlı" diyor. Bu gerilim bu
change'de çözülmüyor, yalnız kayda geçiyor — boru hattının kaynaktan
bağımsız olması o kararı ileriye bırakmayı mümkün kılıyor.

## Risks / Trade-offs

| Risk | Karşılık |
|---|---|
| Doğrulanamayan alanlar canlıda beklenenden farklı gelebilir | Ham sakla, tip bağlama, ilk gönderimde logla |
| Pazaryeri ucu sessizce değişiyor (Trendyol V1 örneği) | Adaptör sürümü tek yerde; uç adresi sabit değil yapılandırma |
| Hız sınırı aşımı bütün satıcıları durdurabilir | Sınır kanal bazında; kuyruk satıcı bazında sıraya girer |
| Onay süresi belirsiz, mutabakat sonsuza kadar sorabilir | Mutabakat aralığı ilanın yaşına göre seyrekleşir |
| İki yıllık ilanların bağı kurulamazsa mükerrer ilan | Gönderimden önce sorgu zorunlu; sorulamazsa gönderim yok |

## Migration Plan

1. Göç: gönderim işleri tablosu.
2. Göç: `channel_publications` anahtarına hedef satıcı; pazaryeri kimliği,
   ham statü ve son hata alanları. Veri yok sayılabilir (bugün sıfır ürün).
3. Port ve adaptörler — dört kanal, üç yetenek (gönder, sonucu sor,
   statüde ne yapılabilir).
4. İki arka plan işi.
5. Masaüstü: ilan listesi ve gönderim durumu (yalnız görüntüleme).
6. Belge düzeltmeleri (Trendyol V2, Pazarama sonuç ucu) — **ilk iş**,
   çünkü kod bunlardan yazılacak.

## Open Questions

Hepsi canlı/test hesabında tek ürünle çözülecek:

1. Hepsiburada sonuç sorgulama yolu: `products/status/{trackingId}` mi,
   `products/import/{trackingId}` mi?
2. Trendyol `attributes` alanı: `attributeValueId` mi `attributeValueIds` mi?
3. Aynı barkod ikinci kez gönderilirse dört pazaryeri ne döner?
4. n11 `rejectInfo` alt şeması.
5. Pazarama ret sebebi gerçekten `waitingApproveExp`'te mi?
6. Hepsiburada'da `MATCHED` ilan fiyat/stokla kendiliğinden satışa çıkıyor
   mu (belgedeki çelişki)?
