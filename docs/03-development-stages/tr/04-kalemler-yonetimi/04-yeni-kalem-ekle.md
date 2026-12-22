# Yeni Kalem Ekle

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi › Yeni Kalem Ekle
- **OpenSpec change:** `10-katalog-kalem-modeli` · `12-ana-kalem-icerigi` · `13-kalem-ekranlari`

## Ne yapıyor

Depoya giren bir şeyin tanımını açıyor. Burada miktar girilmiyor — burada
"bu nedir" sorusu cevaplanıyor.

Ekran bir **pencere**, sayfa değil: kendi içinden yeniden açılabiliyor. Poşeti
tanımlarken bobini, bobini tanımlarken granülü açıyorsun. Üstte yol çubuğu
duruyor (`A4 Kağıt › Navigator A4 Top`) ve iç pencere iptal edilince üstteki
formda yazdıkların kaybolmuyor.

## Üç bölüm

Form yukarıdan aşağı üç bölümden geçiyor.

### 1 · TEMEL BİLGİLER — ana kalem

Burada **kategori** tanımlanıyor, sayılan kalem değil.

| Alan | Ne yazılıyor |
|---|---|
| **Ana Kalem Adı** | Elde tuttuğun şeyi dükkanda ne diye anıyorsan o. `A4 Kağıt`, `35cm Poşet Bobini`. |
| **Tür** | Üretim bileşeni · Sarf bileşeni · İşletme bileşeni. Üç radyo düğmesi ve her birinin açıklaması yanında. |

Ana kalem adı yazılırken **eşleşen adlar öneriliyor**. O adda bir kategori
varsa yeni kalem onun altına giriyor; yoksa kategori kaydetme anında
açılıyor. Ayrı bir "kategori ekle" ekranı yok ve bilerek yok: ana kalem
sayılan bir şey değil, tek başına kaydedilmesi anlamsız olurdu.

Tür neden burada: tür kalemin alanı ama bir kategorinin altındaki kalemler
normalde aynı türden. Burada bir kez seçiliyor ve altındaki satırlara
geçiyor.

### 2 · ANA KALEM İÇERİĞİ — asıl kalemler

Kategorinin altındaki sayılan kalemler burada satır satır duruyor.

`+ Asıl Kalem Ekle` basılınca satırın yerinde bir **form** açılıyor — pencere
açılmıyor, sayfa değişmiyor. Sebebi: kullanıcı ana kalemin adını ve türünü
yazmış durumda. Pencere açılsa o bilgiler görünmez olurdu ve kullanıcı neyin
içine kalem eklediğini ekranda göremezdi.

Bu form `07-kalemi-guncelle.md` dosyasında ayrıntılı anlatılıyor; aynı form
hem burada hem kalem düzeltme ekranında çalışıyor.

Kutu iki seviyeyi birden gösteriyor ve ikisi ayrı kurallara tabi:

- **Birinci seviye** (bu kategorinin kendi asıl kalemleri) — düzenlenebilir.
  `Güncelle` satırın altında aynı formu açıyor.
- **Alt seviyeler** (o kalemlerin reçetesindeki kalemler) — salt okunur.
  Buradan düzenlemek başka bir kalemin reçetesini değiştirmek olurdu ve o
  kalem başka ürünlerde de kullanılıyor olabilir. Satır sonundaki `›` o
  kalemin kendi ekranını açıyor; düzeltme orada yapılıyor.

### 3 · ASIL KALEM BİLGİLERİ

Bu bölüm **yalnız var olan bir kalem düzeltilirken** görünüyor. Yeni kalem
açarken çıkmıyor, çünkü henüz düzeltilecek bir asıl kalem yok.

İçeriği ikinci bölümdeki satır formunun aynısı. Kendi `Kalemi Güncelle` ve
`İptal` düğmeleri var ve ikisi de sayfanın kendi kaydetme işine bağlı — aynı
ekranda iki ayrı kaydetme yolu yok, bir işin iki kapısı var.

## Kaydetme

Zorunlu alanlar: ana kalem adı, tür, asıl kalem adı, stok kodu, birim.

Eksik alan varsa `Kaydet` çalışmıyor ve eksik alan işaretleniyor. Alan
doldurulunca işaret kendiliğinden kalkıyor.

**Stok kodu satıcı içinde tekil.** Aynı kod ikinci kez girilirse kayıt
reddediliyor. Barkod ve tedarikçi barkodunda tekillik aranmıyor: aynı mal her
tedarikçide başka barkodla gelebiliyor.

## Başlangıç miktarı

Asıl kalem formunda `Başlangıç miktarı` kutusu var. Bu kutu kalemin bir alanı
değil: doldurulursa kaydetme anında bir **açılış hareketi** yazılıyor ve
eldeki miktar o değere eşit oluyor.

Kutu boş bırakılırsa hiç hareket doğmuyor ve eldeki miktar sıfır görünüyor.

Kalemin açılıştan başka hareketi varsa kutu **kilitleniyor** ve artık eldeki
miktarı gösteriyor. Sebebi: o sayı artık açılışın sayısı değil, bütün
hareketlerin toplamı. Açılış satırına yazılırsa defter sessizce bozulur.
Kilitliyken düzeltme hareket defterindeki `Düzelt` ile yapılıyor.

## Her alanın yanında ⓘ

Her alanın etiketinin yanında bir `ⓘ` ikonu var ve üstüne gelince açıklama
çıkıyor. Açıklamalar modeli öğretiyor:

- Birim neden hareket varken değiştirilemiyor
- Başlangıç miktarı neden kalemin alanı değil
- Tedarikçi barkodu neden stok kodunun yerine geçmiyor

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (tedarikçi listesi, gateway ile) |
| Aggregate | `Item`, `ItemGroup`, `ComponentLine` |
| Value object | `Quantity`, `Money`, `ItemType` |
| Şema ve tablo | `catalog.items`, `catalog.item_groups`, `catalog.item_attributes`, `catalog.component_lines`, `catalog.units`, `catalog.brands` |
| Masaüstü | `itemeditform` · `itemcontentbox` · `itemrowform` · `componentpickerdialog` · `formulabuilder` |

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem modeli, ana kalem / asıl kalem
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command / query ayrımı
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
- [ADR-0025](../../../02-architecture/adr/tr/0025-dogrulama.md) `pkg/httpserver.Serve[I,O]` ile doğrulama
- [ADR-0012](../../../02-architecture/adr/tr/0012-gateway.md) tedarikçi listesi gateway ile
