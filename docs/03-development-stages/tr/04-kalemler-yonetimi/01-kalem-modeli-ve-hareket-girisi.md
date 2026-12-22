# Kalem modeli ve Hareket Girişi

- **Tarih:** 2026-12-07
- **Ekran:** Kalemler Yönetimi (Yeni Kalem Ekle · Kalemler · Hareket Girişi)
- **OpenSpec change:** `10-katalog-kalem-modeli`

## Ne istendi

Eski sistemdeki "Bileşen ve ürün yönetimi" ekranları yeni sisteme taşınacaktı.
Eski tasarım korunacak ama kapsamı bölünecek: kalemin kendisi Katalog'a, ürünün
pazaryeri alanları Listeleme'ye.

Üç ekran istendi. **Yeni Kalem Ekle**: dükkâna giren her şeyin tanımı — stok
adı, stok kodu, barkod, birim, başlangıç miktarı, tür, bir de "neyden oluşur"
kutusu. **Kalemler**: eklenenlerin listesi. **Hareket Girişi**: eski sistemde
her satırda duran "Stok Ekle" düğmesinin yerine tek bir fiş ekranı — tedarik
firması bir seferde on kalem getiriyor ve elde bir irsaliye oluyor, on kalemi
tek tek bulup tek tek girmek istenmedi.

Eski sistemde yalnız giriş vardı; çıkış da istendi (fire olur, mal zarar görür).
Her alanın yanında `(i)` ikonu ve açıklaması istendi. "Neyden oluşur" kutusunun
çok esnek olması istendi.

## Ne yapıldı

- **Kalem tek kayıt tipi.** Ham madde, yarı mamul ve bileşen ayrı tablolar
  değil. Hangisi olduğu bileşen grafındaki yerinden çıkıyor; ayrı bir alan yok.
- **Miktar hiçbir yerde saklanmıyor.** Eldeki miktar hareketlerin toplamı.
  Böylece "miktar kolonu ile hareketler birbirini tutmuyor" durumu olamıyor.
- **Üç eski alan artık türetiliyor:** "al-sat mı komponentlerden mi" = bileşen
  satırı var mı, "ham madde mi yarı mamul mü" = graftaki yer, "başlangıç
  miktarı" = bir açılış hareketi.
- **Fiş ekranı dört tür taşıyor:** Mal Girişi · Çıkış · Fire · Sayım. Tür
  satırların yönünü ve hangi alanların sorulacağını belirliyor. İki checkbox
  yerine tür seçimi var: ikisi birden işaretlenebilse aynı fişte hem giren hem
  çıkan mal olurdu ve o fiş hiçbir şeyi anlatmazdı. Sayım tek istisna ve onu da
  tür çözüyor.
- **Ortak tedarikçi** bütün satırlara yerleşiyor; bir satır kendi tedarikçisini
  taşıyabiliyor ve üstteki seçim onu bir daha bozmuyor.
- **Üretim ayrı ekran değil.** Reçetesi olan kaleme mal girişi yapılınca
  bileşenleri reçeteden hesaplanıp düşülüyor; kullanıcı bileşen miktarlarını
  yazmıyor. Düşecekler kaydetmeden önce ekranda listeleniyor.
- **Hiçbir kayıt düzeltilmiyor ya da silinmiyor.** Yanlış girilen fiş, tek bir
  ters fişle kapanıyor; eski fiş yerinde duruyor ve iki fişin toplamı sıfır
  çıkıyor.
- **Eksi bakiyeye izin var, işaretli duruyor.** Kaydetmeden önce onay isteniyor.
  Engellenseydi kullanıcı fiilen yaptığı işi kaydedemez ve uydurma bir giriş
  fişi açardı.
- **Kalem ekranı pencere, sayfa değil.** Üç kapıdan açılıyor (menü, reçete
  satırı, fiş satırı) ve kendi içinden yeniden açılabiliyor — poşet › bobin ›
  granül. Üstte yol çubuğu var; iç pencere iptal edilince üstteki formda
  girilenler kaybolmuyor.
- **Her alanda `(i)` açıklaması var** ve modeli öğretiyor: birim neden
  değiştirilemiyor, başlangıç miktarı neden kalemin alanı değil.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (tedarikçi listesi, gateway ile) |
| Aggregate | `Item`, `ComponentLine`, `StockDocument`, `StockMovement`, `ProductionRecord` |
| Value object | `Quantity` (10⁻⁶ ölçekli `int64`), `Money` (10⁻⁴), `ItemType`, `MovementKind`, `MovementReason` |
| Şema ve tablo | `catalog.items`, `catalog.item_attributes`, `catalog.component_lines`, `catalog.units`, `catalog.brands`, `catalog.stock_documents`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components` |
| Mekanizma | migration · gateway · sayfalama · ters kayıt · dondurulmuş reçete kopyası |
| Masaüstü | `itemeditdialog` · `recipetree` · `itemlistpage` · `stockdocumentpage` |

## Sayı kesinliği

Miktar `numeric(18,6)`, fiyat `numeric(18,4)`. Eski şemadaki `numeric(14,3)`
yetmiyor: 420 kg / 18.000 adet = 0,0233 kg/adet, üç hane 0,023'e yuvarlıyor ve
18.000 adette 5,4 kg kayıyor.

Go tarafında `float64` yok; `Quantity` ve `Money` ölçekli `int64`. `domain/`
üçüncü parti kütüphane import etmiyor (ADR-0005), ondalık kütüphanesi de
giremiyor.

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem modeli, dokuz context
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command / query ayrımı, dosya başına bir use case
- [ADR-0038](../../../02-architecture/adr/tr/0038-yetkilendirme-modeli.md) `panel.urun` izni, `guards` tablosuna `/catalog` satırı
- [ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) şema İngilizce, yorum Türkçe
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği — hiçbir sorgu yalnız `id` ile çalışmıyor
- [ADR-0035](../../../02-architecture/adr/tr/0035-api-sozlesmesi.md) openapi.yaml, 22 uç
- [ADR-0029](../../../02-architecture/adr/tr/0029-test-stratejisi.md) testcontainers ile gerçek PostgreSQL
- [ADR-0025](../../../02-architecture/adr/tr/0025-dogrulama.md) `pkg/httpserver.Serve[I,O]`
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) modül başına şema
- [ADR-0016](../../../02-architecture/adr/tr/0016-veritabani.md) başka şemaya SELECT yok
- [ADR-0012](../../../02-architecture/adr/tr/0012-gateway.md) tedarikçi listesi gateway ile
- [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) port yerleşimi
- [ADR-0005](../../../02-architecture/adr/tr/0005-katmanlar.md) `domain/` üçüncü parti görmüyor
- [ADR-0004](../../../02-architecture/adr/tr/0004-modul-siniri.md) modül ağacı ve composition root

## Uygulamada bakılacaklar

Hesabın doğruluğu otomatik testle kanıtlandı (`uctan_uca_test.go`: iki senaryo,
gerçek PostgreSQL). Düğmelerin bağlı olduğunu makine söylemiyor; aşağıdaki
sıra uygulamada bir kez elden geçirilir.

**1 · Menü**
Sidebar'da `Kalem ve Ürün Yönetimi` açılıyor, altında `Kalemler Yönetimi`,
onun altında üç madde var. Sidebar kapatılıp açılınca ikonlar yerinde kalıyor.

**2 · Yeni Kalem Ekle**
Menüden açılan pencere sayfa yığınına girmiyor (arka sayfa değişmiyor).
Birden fazla satıcı varsa hangisine ait olduğu soruluyor. Dört zorunlu alan
boşken Kaydet çalışmıyor ve eksik alan işaretleniyor. `(i)` ikonlarının
üstüne gelince açıklama çıkıyor.

**3 · Neyden oluşur**
`+ Var Olan Kalem` ile bileşen aranıp seçiliyor, birim bileşenden gelip gri
oluyor. `+ Yeni Kalem` aynı pencerenin birebir aynısını açıyor ve üstte yol
çubuğu görünüyor. İç pencere iptal edilince üstteki formdaki bilgiler
duruyor. Satıra tıklanınca alt seviye açılıyor, alt seviyenin miktarı
düzenlenemiyor ve satır sonundaki `›` o kalemin kendi penceresini açıyor.

**4 · Kalemler listesi**
Satıcı seçimi dolu geliyor. Sayfa başına 20/50/100 değişince liste yeniden
çekiliyor. Süzgeç yazıldıkça sayaç süzülmüş toplamı gösteriyor. `Düzelt`
kalem penceresini, `Hareket Girişi` fiş ekranını o kalemle açıyor.

**5 · Hareket Girişi**
Tür değiştirilince üstteki alanlar değişiyor (fire fişinde tedarikçi ve
irsaliye kutuları kayboluyor). Ortak tedarikçi seçilince duran satırlara
yerleşiyor; bir satırın tedarikçisi elle değiştirilince üstteki seçim onu bir
daha bozmuyor. Reçetesi olan kalem eklenince alt satırda "düşecekler"
yazısı çıkıyor ve miktar yazıldıkça güncelleniyor. Fire fişinde `Diğer`
seçilince sebep notu açılıyor.

**6 · Eksiye düşme**
Eldekinden fazla çıkış girilince kaydetmeden önce uyarı çıkıyor, onaylanınca
kayıt tamamlanıyor ve kalem listede eksi işaretiyle görünüyor. Giriş fişi
kaydedilince işaret kalkıyor.

**7 · Ters fiş**
Kaydedilmiş fiş listede görünüyor, `Ters Fişle Kapat` sonrası `kapatıldı`
olarak işaretli duruyor ve bakiyeler eski hâline dönüyor. Aynı fiş ikinci
kez kapatılamıyor.

**8 · Hareket geçmişi**
Var olan bir kalemi düzeltmek için açınca alttaki `HAREKET GEÇMİŞİ` kutusu
görünüyor; aynı kalemin iki tedarikçiden girişi tarih ve fiyatla listede.
Yeni kalem eklerken bu kutu hiç çıkmıyor.

---

## 2026-12-12 · Ekranlar bölündü, üretim bileşen düşürmeyi bıraktı

**OpenSpec change:** `12-ana-kalem-icerigi` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

**Ne istendi:** Kalemler Yönetimi altı ekrana bölündü ve üretim girişinin
bileşen tüketme davranışı kaldırıldı. Bu dosya ilk üç ekranın kaydı; bugünkü
hâlin tamamı aynı klasördeki `02`–`10` numaralı dosyalarda.

**NE DEĞİŞTİ**

- **Üretim artık bileşen düşürmüyor.** Yukarıdaki "Üretim ayrı ekran değil"
  maddesi geçersiz. Reçetesi olan bir kaleme giriş yapmak otomatik olarak
  üretim sayılmıyor; `Tedarik mi Üretim mi` diye açıkça soruluyor ve ikisinde
  de bileşen stoğu değişmiyor. Reçete yalnız **temsilî** olarak kaydın üstünde
  donuyor. Sebebi: bir kalemin reçetesi olması onu her girişte ürettiğimiz
  anlamına gelmiyor — aynı malı hazır da alıyoruz. Gerçek düşüm sipariş
  geldiğinde olacak.
- **Kalemler ikiye bölündü.** `Ana Kalemler` (kategoriler ve toplamlar) ve
  `Asıl Kalemler` (sayılan kalemler) ayrı sayfalar. Ana kalem bir kalem değil:
  stok kodu, birimi, bakiyesi yok.
- **Hareket Girişi ekranının adı `Toplu Sevkiyat Girişi` oldu** ve iki sekmeye
  bölündü: `Yeni Sevkiyat` · `Sevkiyatlar`.
- **Tek kalemlik stok giriş/çıkış sayfası eklendi.** Asıl Kalemler
  listesindeki satırın `İşlemler` menüsünden açılıyor.
- **İki rapor eklendi:** `Üretim Raporu` ve `Tedarik Raporu`.
- **Hareket geçmişi kalem formunun sekmesi oldu**, satır başına
  `Detay` · `Düzelt` · `Geri Al` düğmeleriyle.
- **Reçete satırına ölçü seçimi eklendi:** kalemin kendi birimi · ana kalem
  cinsinden toplam · kalemin bir özelliği.

**NE DEĞİŞMEDİ**

- Kalem tek kayıt tipi.
- Eldeki miktar hiçbir yerde saklanmıyor; hareketlerin toplamı.
- Hiçbir hareket silinmiyor ya da düzeltilmiyor; ters kayıtla kapanıyor.
- Eksi bakiyeye izin var, onay isteniyor, listede işaretli duruyor.
- Kalem ekranı pencere; kendi içinden yeniden açılabiliyor.
- Sayı kesinliği: miktar `numeric(18,6)`, fiyat `numeric(18,4)`, Go tarafında
  ölçekli `int64`.

**Context ve kod:** `Katalog` · `catalog.items` · `catalog.item_groups` ·
`catalog.stock_documents` · `catalog.stock_movements` ·
`catalog.production_records` · `catalog.production_components` ·
`catalog.component_lines`

**Kararlar:** [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md)
kalem modeli · [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md)
use case yerleşimi · [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md)
kayıt sahipliği
