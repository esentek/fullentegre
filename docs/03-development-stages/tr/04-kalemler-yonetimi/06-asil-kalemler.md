# Asıl Kalemler

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi › Kalemler › Asıl Kalemler
- **OpenSpec change:** `10-katalog-kalem-modeli` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

## Ne yapıyor

**"Elimde hangi kalemler var, kaç tane var"** sorusuna cevap veriyor. Günlük
işin başladığı yer burası: stok girişi, stok çıkışı ve kalem düzeltme hep bu
listeden açılıyor.

## Süzgeçler

Üstte beş süzgeç var ve hepsi yazıldıkça çalışıyor.

| Süzgeç | Ne yapıyor |
|---|---|
| **SATICI** | Kalemler satıcıya ait; liste bir satıcının kalemlerini gösteriyor. |
| **ANA KALEM** | Tek kategorinin altını gösteriyor. `Hepsi` varsayılan. |
| **ARA** | Kalem adında, stok kodunda ve barkodda arıyor. |
| **TÜR** | Üretim bileşeni · Sarf bileşeni · İşletme bileşeni. |
| **Yalnız eksideki kalemler** | Bakiyesi sıfırın altına düşmüş kalemler. |

Altta sayfalama var: `Sayfa başına: 20 / 50 / 100` ve
`%1 kayıttan %2–%3 · sayfa %4 / %5` şeklinde bir sayaç. Sayaç süzülmüş
toplamı gösteriyor, listenin tamamını değil.

## Kolonlar

| Kolon | Ne gösteriyor |
|---|---|
| **ANA KALEM** | Kalemin kategorisi. Kategorisizse boş. |
| **ASIL KALEM ADI** | Kalemin adı. Artan yeri yalnız bu kolon alıyor. |
| **STOK KODU** | Bu sistemin ürettiği kod. Satıcı içinde tekil. |
| **BARKOD** | Kalemin barkodu. |
| **ŞUANKİ MİKTAR** | Eldeki miktar — hareketlerin toplamı. |
| **BİRİM** | Adet, Kilogram, Metre… |
| **TÜR** | Üç türden biri. |
| **İŞLEM** | `☰ İşlemler` menüsü. |

Artan yeri yalnız ad kolonunun almasının sebebi var: eskiden son kolon
esniyordu ve stok kodu ile barkod `A4100Lü1…` diye kırpılıyordu.

**Eksi bakiyeli satır işaretli** görünüyor. Eksi bakiye bir hata değil,
girilmemiş bir giriş hareketinin işareti: mal gelmiş, çıkışı yazılmış, girişi
yazılmamış. Giriş fişi yazılınca işaret kendiliğinden kalkıyor.

## İşlemler menüsü

Satırın sonunda tek bir `☰ İşlemler` düğmesi var; tıklanınca dört seçenekli
menü açılıyor.

| Seçenek | Nereye gidiyor |
|---|---|
| **Kalemi Güncelle** | Kalem formu — `07-kalemi-guncelle.md` |
| **Sil** | Silme onayı |
| **Stok Girişi Yap** | Tek kalemlik giriş sayfası — `08-stok-girisi-ve-cikisi.md` |
| **Stok Çıkışı Yap** | Tek kalemlik çıkış sayfası — aynı dosya |

Neden tek menü: dört düğme yan yana dururken satır okunamaz oluyordu ve
kolonlar kırpılıyordu. İşlemler menüsü satırı tek düğmeye indiriyor.

Toplu Sevkiyat Girişi ekranına götüren bir satır düğmesi **yok** ve bilerek
yok: o ekran tek teslimatta gelen on kalem için, tek kalem için değil. Menüden
erişiliyor.

## + Yeni Kalem

Listenin üstündeki düğme `Yeni Kalem Ekle` formunu açıyor. Satıcı seçimi
listeden geliyor, yeniden sorulmuyor.

## Silme

`Sil` üç engelden geçiyor ve üçü ayrı:

1. **Hareketi varsa** onay isteniyor (`Geçmiş de silinecek`). Onaylanırsa
   kalemin bütün hareketleri de gidiyor. Onaylanabilir bir engel — kullanıcı
   geçmişin gideceğini bilerek silmek isteyebilir.
2. **Başka bir kalemin reçetesinde geçiyorsa** reddediliyor. O satır üst
   kalemin ne tükettiğini anlatıyor; bileşen silinirse reçete eksiliyor.
   Ekranda hangi kalemde kullanıldığı yazıyor.
3. **Geçmiş bir üretim kaydında bileşen olarak donmuşsa** reddediliyor.
   Onay bayrağıyla bile kalkmayan bir engel: gidecek olan **başka** bir kalemin
   geçmişi. O kayıt "bilinmeyen bir şeyden şu kadar gitti" demeye başlardı.

Kalemin **kendi** üretim kayıtları engel değil; kalemle birlikte gidiyorlar.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` |
| Aggregate | `Item`, `ComponentLine`, `StockMovement` |
| Şema ve tablo | `catalog.items`, `catalog.item_groups`, `catalog.stock_movements`, `catalog.component_lines`, `catalog.production_records`, `catalog.production_components` |
| Mekanizma | sayfalama · defterden bakiye toplamı · silme engelleri |
| Masaüstü | `itemlistpage` · `itemeditform` · `itemmovementpage` |

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) eldeki miktar hareketlerin toplamı
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command / query ayrımı
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği — liste yalnız sahibi satıcının kalemlerini veriyor
- [ADR-0038](../../../02-architecture/adr/tr/0038-yetkilendirme-modeli.md) `panel.urun` izni
