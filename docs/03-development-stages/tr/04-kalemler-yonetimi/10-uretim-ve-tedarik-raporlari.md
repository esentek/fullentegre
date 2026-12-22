# Üretim Raporu ve Tedarik Raporu

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi › Stok Giriş Çıkışı › Üretim Raporu · Tedarik Raporu
- **OpenSpec change:** `14-hareket-gecmisi`

## Ne yapıyorlar

İki rapor aynı defteri iki ayrı soruyla okuyor.

| Rapor | Soru | Hangi satırlar |
|---|---|---|
| **Üretim Raporu** | Ne ürettik, kaça mal oldu | Giriş türü `Üretim` olanlar |
| **Tedarik Raporu** | Ne aldık, kaça aldık | Giriş türü `Tedarik` olanlar |

Bir satır ikisinde birden görünmüyor. Ayırt eden şey kalemin reçetesi değil,
stok girilirken seçilen **giriş türü**.

**Açılış hareketi ikisinde de yok.** Açılış satın alma değil, defterin
başlangıç noktası.

İki ekran da aynı iskeleti kullanıyor, yalnız iki kolon farklı: üretimde
`Üretim maliyeti`, tedarikte `Birim fiyat`.

## Süzgeçler

| Süzgeç | Hangi raporda |
|---|---|
| **SATICI** | ikisinde |
| **KALEM** | ikisinde — `(bütün kalemler)` varsayılan |
| **ARA** | ikisinde — kalem adı, stok kodu ya da barkod |
| **BAŞLANGIÇ / BİTİŞ** | ikisinde — takvimden |
| **SEVKİYAT TÜRÜ** | ikisinde — `(hepsi)` · `Tekli stok girişi` · `Çoklu sevkiyat` |
| **ÜRETİM PERSONELİ** | yalnız üretimde |
| **Geri alınanları göster** | ikisinde — varsayılanı kapalı |

`Geri alınanları göster` kapalıyken geri alınmış kayıtlar listede yok: geri
alınan üretim olmamış sayılıyor. Hareket defterindeki kutuyla aynı iş.

## Kolonlar

| # | Kolon | Ne gösteriyor |
|---|---|---|
| 1 | **Sevkiyat no** | `SVK-8D142E9F`. Aynı sevkiyattan gelen satırların numarası **aynı**. |
| 2 | **Tarih** | Sevkiyat tarihi. |
| 3 | **Kalem adı** | Üretilen ya da alınan kalem. |
| 4 | **Stok kodu** | Kalemin kodu. |
| 5 | **Miktar** | O girişin miktarı. |
| 6 | **Birim** | Kalemin birimi. |
| 7 | **Üretim maliyeti / Birim fiyat** | Kaydın kendi üstünde **donmuş** değer — kalemdeki bugünkü değer değil. |
| 8 | **Toplam maliyet** | Miktar × birim maliyet. |
| 9 | **Yeni güncel stok** | Bu girişten **sonraki** eldeki miktar. |
| 10 | **Not** | Serbest not. |
| 11 | **Sevkiyat türü** | `Tekli stok girişi` ya da `Çoklu sevkiyat`. |
| 12 | **İşlemler** | `Detayı Gör`. |

### Sevkiyat no neden ilk kolon

Aynı sevkiyattan gelen satırların numarası aynı. "Bunlar tek sevkiyattan
çıkmış" bilgisini taşıyan tek şey bu numara ve iki ekranı — raporu ve
Sevkiyatlar listesini — birbirine bağlayan da bu.

### Yeni güncel stok neden satırın içinde

Bu kolon satırın kendi miktarı değil, o ana kadarki **toplam**. Kullanıcı
"bu girişten sonra elimde kaç tane kaldı" sorusunu satırda okuyor. O hesabı
ekran yapamaz, defterin tamamının toplanması gerekiyor.

### Maliyet neden donmuş

Kalemin bugünkü üretim maliyeti değişebilir. Geçen ayın üretimi geçen ayın
maliyetiyle yapıldı ve rapor onu göstermek zorunda. Her kayıt kendi
maliyetini üstünde taşıyor.

Üretim raporunda birim maliyet **düzeltilebilir**: para hiçbir bakiyeye
dokunmuyor, serbestçe düzeltilebiliyor. Miktar düzeltilemiyor — miktar
defterdeki hareketin konusu ve düzeltmesi ters kayıtla yapılıyor.

## Toplam şeridi

Tablonun altında iki toplam duruyor: **toplam miktar** ve **toplam maliyet**.

Bu toplamlar süzgece uyan **bütün** satırların toplamı, yalnız o sayfanın
değil. Kullanıcı "bu ay ne kadar ürettik" sorusunu sayfa çevirmeden okuyor.

## Detayı Gör — üretim detayı

Üretim raporunda her satırın `Detayı Gör` düğmesi var. Pencere o üretimin
**dondurulmuş reçetesini** gösteriyor.

| Kolon | Ne gösteriyor |
|---|---|
| **Bileşen** | Reçetedeki kalem ya da kategori. |
| **Reçetede birim başına** | `0,25 yaprak` — seçilen ölçü cinsinden. |
| **Bu üretimde tüketilen** | Birim başına × üretilen miktar. |
| **Bileşenin bugünkü stoğu** | O kalemin bugünkü miktarı, **ölçü cinsinden**. |

Pencere **salt okunur** ve yapısı gereği öyle: hiçbir yazma yolu taşımıyor.
Burada görünen hiçbir sayı Asıl Kalemler sayfasındaki gerçek stoğu
değiştirmiyor.

Bugünkü stok **ölçü cinsinden** gösteriliyor. Reçete `0,25 yaprak` diyorsa
stoğu `5 top` diye göstermek karşılaştırılamaz iki sayıyı yan yana koymak
olurdu. Her kalemin stoğu kendi ölçüsüne çevriliyor:

| Ölçü | Çevrim |
|---|---|
| **Kalemin kendi birimi** | çevrim yok, bakiyenin kendisi |
| **Ana Kalem Cinsinden Toplam** | o formülün bugünkü sonucu |
| **Bir özellik** | bakiye × özelliğin değeri |

Bir kalemin formülü okunamıyorsa o satır için sıfır dönüyor. Tek kalemin
kusurlu formülü bütün pencereyi düşürmüyor.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (tedarikçi adı, gateway ile) |
| Aggregate | `ProductionRecord`, `StockMovement`, `StockDocument` |
| Value object | `Quantity`, `Money`, `ComponentBasis` |
| Şema ve tablo | `catalog.production_records`, `catalog.production_components`, `catalog.stock_movements`, `catalog.stock_documents`, `catalog.items`, `catalog.item_attributes` |
| Mekanizma | yürüyen stok toplamı · süzgece uyan toplam · dondurulmuş reçete kopyası · formül çözümü · sayfalama |
| Masaüstü | `reportpage` · `productiondetaildialog` |

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) defter, dondurulmuş reçete kopyası
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) rapor sorguları `query/` altında
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği — rapor satıcı kimliği olmadan çalışmıyor
- [ADR-0029](../../../02-architecture/adr/tr/0029-test-stratejisi.md) gerçek PostgreSQL ile uçtan uca test
