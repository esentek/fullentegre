# Toplu Sevkiyat Girişi

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi › Stok Giriş Çıkışı › Toplu Sevkiyat Girişi
- **OpenSpec change:** `10-katalog-kalem-modeli` · `11-ambalaj-carpani` · `14-hareket-gecmisi`

## Ne yapıyor

Tek teslimatta gelen bütün kalemleri tek kaydetmeyle deftere yazıyor.

Neden var: tedarik firması bir seferde on kalem getiriyor ve elde bir irsaliye
oluyor. Eski sistemde her satırın yanında bir `Stok Ekle` düğmesi vardı ve on
kalemi tek tek bulup tek tek girmek gerekiyordu. Burada tedarikçi, tarih ve
irsaliye numarası bir kez üstte yazılıyor, altta on satır giriliyor.

## İki sekme

```
┌─ Yeni Sevkiyat ─┬─ Sevkiyatlar ─┐
│                 │               │
│  giriş formu    │  kaydedilmiş  │
│                 │  sevkiyatlar  │
└─────────────────┴───────────────┘
```

## Yeni Sevkiyat sekmesi

### Başlık

Beş alan tek kartta duruyor.

| Alan | Ne yazılıyor |
|---|---|
| **SATICI** | Sevkiyat kimin. |
| **FİŞ TÜRÜ** | `Mal Girişi` · `Çıkış` · `Fire` · `Sayım`. |
| **TARİH** | Takvimden seçiliyor. |
| **TEDARİKÇİ** | Ortak tedarikçi. Listenin son maddesi `+ Yeni tedarikçi ekle…`. |
| **İRSALİYE NO** | Elde duran kâğıdın numarası. |
| **SAYAN** | Yalnız sayım fişinde. Kim saydı. |

`Çıkış` ve `Fire` **şimdilik kapalı**: sebep listesi ve bakiye denetimi bu
ekranda henüz tamamlanmadı. Tek kalemlik çıkış ekranından yapılıyor.

#### Fiş türü neyi değiştiriyor

Tür satırların **yönünü** ve hangi alanların sorulacağını belirliyor.

| Tür | Yön | Başlıkta sorulan | Satırda sorulan |
|---|---|---|---|
| **Mal Girişi** | giriş | tedarikçi, irsaliye | alış fiyatı |
| **Çıkış** | çıkış | — | sebep |
| **Fire** | çıkış | — | sebep |
| **Sayım** | ikisi birden | sayan | sayılan miktar |

İki ayrı kutu (`giriş` / `çıkış`) yerine tür seçimi var. İkisi birden
işaretlenebilse aynı fişte hem giren hem çıkan mal olurdu ve o fiş hiçbir
şeyi anlatmazdı. Sayım tek istisna ve onu da tür çözüyor: sayımda bazı kalem
fazla, bazısı eksik çıkıyor.

#### Ortak tedarikçi

Üstte seçilen tedarikçi bütün satırlara yerleşiyor. Bir satırın tedarikçisi
elle değiştirilince üstteki seçim **o satırı bir daha bozmuyor**. Aynı
irsaliyede iki tedarikçiden mal gelmesi mümkün.

### SEVKİYAT KALEMLERİ

İki düğme var:

- **+ Var Olan Kalem Girişi** — kalem seçici açılıyor, aranıp seçiliyor.
- **+ Yeni Kalem Girişi** — o anda yeni kalem tanımlanıyor ve satıra
  yerleşiyor.

Mal girişi fişinde satırın kolonları:

`Kalem` · `Adet` · `Birim` · `Alış fiyatı` · `Toplam maliyet` ·
`Tedarikçi barkodu` · `KDV %` · `Marka` · `Tedarikçi` · `Açıklama` · (sil)

`Toplam maliyet` elle yazılmıyor: adet × alış fiyatı olarak satırda canlı
hesaplanıyor. Kullanıcı hesap yapmıyor.

Sayım fişinde kolonlar değişiyor: `Defterdeki` · `Sayılan` · `Fark`.

### Reçete uyarısı

Reçetesi olan bir kalem satıra eklenince altta bir şerit çıkıyor:

```
Reçeteye göre temsilî tüketim (stoktan DÜŞMEZ):
  A4 Kağıt 25 yaprak  ·  35cm Poşet Bobini 30 Kilogram
```

Bu sayılar **bilgi**. Kaydedildiğinde bileşenlerin eldeki miktarı
değişmiyor. Şerit yalnız "bu kadar bileşen gitmiş sayılacak" diyor.

Eskiden gerçekten düşüyordu ve şerit `düşecekler` yazıyordu. O davranış geri
alındı: bir kalemin reçetesi olması onu her girişte ürettiğimiz anlamına
gelmiyor.

### Kaydetme

Altta sabit bir şeritte `Sevkiyatı Kaydet` duruyor. Kaydetme başarılıysa
düğmenin üstünde `Sevkiyat kaydedildi` yazısı çıkıyor — pencere açılmıyor.

Doğrulama hataları satır numarasıyla yazılıyor:
`3. satırın miktarı girilmedi: Navigator A4 Top`.

Eksiye düşülüyorsa kaydetmeden önce onay isteniyor.

## Sevkiyatlar sekmesi

Kaydedilmiş sevkiyatların listesi. Üstte süzgeç kartı, altında tek bir tablo.

### Süzgeçler

`SEVKİYAT NO` · `BAŞLANGIÇ` · `BİTİŞ` · `FİŞ TÜRÜ` · `TEDARİKÇİ` ·
`İRSALİYE NO`

Süzgeçler **çizimde** çalışıyor, sunucuya gitmiyor: liste zaten elde ve sayfa
başına elli kayıt dönüyor. Her tuşta sunucuya gitmek listeyi titretirdi.

### Kolonlar

| Kolon | Ne gösteriyor |
|---|---|
| **Sevkiyat no** | `SVK-8D142E9F`. Raporlarda aynı numara yazıyor. |
| **Tarih** | Sevkiyat tarihi. |
| **Fiş türü** | `Mal Girişi`, `Sayım`… |
| **Tedarikçi** | Tedarikçinin adı. |
| **İrsaliye** | İrsaliye numarası. |
| **Sevkiyat kalemi** | `2 kalem`. |
| **İşlemler** | `Detaylar` ve `Geri Al`. |

Liste **yalnız bu ekrandan girilenleri** gösteriyor. Tek kalemlik stok
girişleri de defterde sevkiyat açıyor; onlar bu listede görünürse
"sevkiyatlarım" tek satırlık kayıtlarla dolar ve liste işe yaramaz olur.

### Detaylar

Sevkiyatın satırlarını pencerede açıyor. Kolonlar raporlardakiyle aynı:
`Kalem adı` · `Stok kodu` · `Miktar` · `Birim` · `Birim fiyat` ·
`Toplam maliyet`.

### Geri Al

Sevkiyat **silinmiyor, geri alınıyor.** Satırlarının tersini taşıyan ikinci
bir sevkiyat yazılıyor: eski sevkiyat yerinde duruyor, ikisinin toplamı sıfır
çıkıyor ve bakiye kendiliğinden düzeliyor.

Geri alınmış satır soluk görünüyor ve `Geri Al` düğmesi pasif. Bir geri alma
sevkiyatı da geri alınamıyor.

**Güncelleme yok** ve bu bilerek: kaydedilmiş sevkiyat düzeltilmiyor.
Satırlarını değiştirmek geçmiş bir bakiyeyi sessizce değiştirmek olurdu.
Yanlış girilen sevkiyat geri alınıp doğrusu yeniden giriliyor; iki kayıt da
defterde duruyor.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `İş ortakları` (tedarikçi ve marka, gateway ile) |
| Aggregate | `StockDocument`, `StockMovement`, `ProductionRecord`, `Item` |
| Value object | `Quantity`, `Money`, `DocumentKind`, `MovementReason` |
| Şema ve tablo | `catalog.stock_documents`, `catalog.stock_movements`, `catalog.production_records`, `catalog.production_components` |
| Mekanizma | ters fiş · dondurulmuş alanlar · `entry_source` ayrımı (`single` / `bulk`) · eksi bakiye onayı |
| Masaüstü | `stockdocumentpage` · `itempickerdialog` · `itemeditform` |

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) defter, ters fiş, dondurulmuş reçete kopyası
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command / query ayrımı
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
- [ADR-0025](../../../02-architecture/adr/tr/0025-dogrulama.md) doğrulama tek yerde
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) `entry_source` kolonu migration ile
