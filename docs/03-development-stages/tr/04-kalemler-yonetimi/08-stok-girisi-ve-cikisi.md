# Stok girişi ve çıkışı (tek kalem)

- **Tarih:** 2026-12-12
- **Ekran:** Asıl Kalemler › İşlemler › Stok Girişi Yap / Stok Çıkışı Yap
- **OpenSpec change:** `13-kalem-ekranlari` · `14-hareket-gecmisi`

## Ne yapıyor

Tek bir kalemin stoğuna giriş ya da çıkış yazıyor. Kalem zaten seçilmiş
olarak geliyor; satıcı, fiş türü ve tarih yeniden sorulmuyor.

Toplu Sevkiyat Girişi ekranının yerine geçmiyor. O ekran tek teslimatta gelen
on kalem için; bu sayfa tek kalem için ve en kısa yol.

## İki kip, tek sayfa

Giriş ve çıkış aynı iskeleti kullanıyor, yalnız sorulan alanlar değişiyor.
Çıkışta satın alma bilgisi (tedarikçi, maliyet, link, KDV) **hiç görünmüyor**:
çıkışta satın alma yok.

## Stok Girişi

| Alan | Ne yazılıyor |
|---|---|
| **Sevkiyat tarihi** | Malın geldiği gün. |
| **Giriş türü** | `Tedarik` ya da `Üretim`. |
| **Eklenecek stok miktarı** | Kalemin kendi biriminde. |
| **Tedarikçi ismi** | Tedarikte zorunlu. Listede yoksa `Yeni tedarikçi ekle` ile o anda açılıyor. |
| **Tedarikçi markası** | Listeden ya da yerinde. |
| **Tedarikçi barkodu** | Malın kutusunda yazan kod. |
| **Birim maliyeti** | Tedarikte ödenen birim fiyat. |
| **Üretim maliyeti** | Üretimde geçerli. Boş geçilirse kalemdeki varsayılan kullanılıyor. |
| **Satın alma linki** | Tedarikçinin ürün sayfası. |
| **KDV oranı** | Bu girişin oranı. Fatura başka oran yazıyorsa burada değiştiriliyor. |
| **İrsaliye numarası** | Elde duran kâğıdın numarası. |
| **Açıklama** | Serbest not. |

### Giriş türü neden soruluyor

Bu soru bu ekranın en önemli alanı.

Eskiden sorulmuyordu: reçetesi olan kaleme giriş yapmak otomatik olarak üretim
sayılıyordu ve bileşenler düşüyordu. Bu yanlıştı. Bir kalemin reçetesi olması
onu her girişte **ürettiğimiz** anlamına gelmiyor — aynı poşeti bir gün
kendimiz üretiyoruz, bir gün hazır alıyoruz.

Şimdi açıkça soruluyor ve iki cevabın sonucu farklı:

| Giriş türü | Ne oluyor | Hangi raporda |
|---|---|---|
| **Tedarik** | Stok artıyor. Birim maliyet satın alma fiyatı. | Tedarik Raporu |
| **Üretim** | Stok artıyor. Birim maliyet üretim maliyeti. Reçete temsilî olarak deftere donuyor. | Üretim Raporu |

**İkisinde de bileşen stoğu düşmüyor.** Bileşen tüketimi sipariş geldiğinde
oluyor; bu ekran yalnız stok ekliyor.

Varsayılan `Tedarik`: soru sorulmadıysa stok yalnız ekleniyor, kimsenin
bileşeni sessizce eksilmiyor.

## Stok Çıkışı

| Alan | Ne yazılıyor |
|---|---|
| **Sevkiyat tarihi** | Çıkışın olduğu gün. |
| **Çıkacak miktar** | Kalemin kendi biriminde. |
| **Sebep** | Kapalı listeden. |
| **Serbest not** | `Diğer` seçilince açılıyor. |
| **Açıklama** | Serbest not. |

### Sebep neden kapalı liste

Fire analizi "en çok hangi sebepten kaybediyoruz" sorusuna cevap vermek
zorunda. Serbest metinde aynı sebep beş yazımla giriliyor ve gruplanamıyor.

Sebepler: `Satış`, `Ziyan`, `Fire`, `Numune`, `Yırtık`, `Bozuk`,
`Makine hatası`, `Son kullanma`, `İç kullanım`, `Hasar`, `Diğer`.

`Diğer` seçilince serbest not kutusu açılıyor; o tek kaçış kapısı.

## Eksiye düşme

Eldekinden fazla çıkış girilince kayıt **reddedilmiyor**, onay isteniyor.
Onaylanınca kayıt tamamlanıyor ve kalem listede eksi işaretiyle görünüyor.

Neden engellenmiyor: fiilen yapılmış bir iş kaydedilemezse kullanıcı uydurma
bir giriş fişi açar ve o fiş defteri kalıcı olarak bozar. Eksi bakiye bir hata
değil, girilmemiş bir giriş hareketinin işareti. Giriş yazılınca işaret
kendiliğinden kalkıyor.

## Kaydetme sonrası

Kayıt tamamlanınca:

- Deftere bir hareket satırı yazılıyor.
- Bir **sevkiyat kaydı** açılıyor ve `SVK-` numarası alıyor. Sevkiyat türü
  `Tekli stok girişi`.
- Girilen tedarikçi, marka, barkod, maliyet, link ve KDV kalemin üstüne de
  yazılıyor — bir sonraki girişte kutular boş gelmesin diye. Kritik stok,
  kalem özellikleri, kalem reçetesi ve toplam miktar formülü bu yazmadan
  **etkilenmiyor**.
- Satır ilgili raporda görünüyor: `Tedarik` ise Tedarik Raporu, `Üretim` ise
  Üretim Raporu.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (tedarikçi ve marka, gateway ile) |
| Aggregate | `StockDocument`, `StockMovement`, `ProductionRecord`, `Item` |
| Value object | `Quantity`, `Money`, `MovementKind`, `MovementReason` |
| Şema ve tablo | `catalog.stock_documents`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components`, `catalog.items` |
| Mekanizma | dondurulmuş alanlar · dondurulmuş reçete kopyası · eksi bakiye onayı |
| Masaüstü | `itemmovementpage` |

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) defter, dondurulmuş alanlar
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command / query ayrımı
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
- [ADR-0025](../../../02-architecture/adr/tr/0025-dogrulama.md) doğrulama tek yerde
- [ADR-0012](../../../02-architecture/adr/tr/0012-gateway.md) tedarikçi ve marka listesi gateway ile
