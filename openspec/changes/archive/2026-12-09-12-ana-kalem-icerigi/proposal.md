# Proposal

## Why

Yeni Kalem Ekle sayfası bugün yedi kutudan oluşuyor ve yedisi de **tek bir
kalemi** tarif ediyor: stok kodu, barkod, marka, maliyet, tedarikçi, raf,
açıklama. Oysa kullanıcının eline geçen şey tek kalem değil — tedarikçiden
gelen asıl kalemler geliyor: aynı A4 kağıdı üç ayrı markadan, üç ayrı stok
koduyla, üç ayrı fiyatla. Bugünkü sayfada bunların her biri için baştan sona
ayrı bir sayfa açılması, doldurulması ve kapatılması gerekiyor.

Sonuç: sayfa kalabalık, bilgi yanlış yerde, ve çok tedarikçili bir kalem
girmek kaç tedarikçi varsa o kadar sayfa açmak demek.

## What Changes

- Sayfa **iki kutuya** iniyor: `TEMEL BİLGİLER` (ana kalemin kimliği) ve
  `ANA KALEM İÇERİĞİ` (asıl kalemlerin listesi).
- **BREAKING (ekran):** `ÖZELLİKLER`, `MALİYET VE UYARI`, `DEPO VE TEDARİK`,
  `MARKA VE AÇIKLAMA` kutuları kalkıyor. Alanları silinmiyor; içerik
  kutusundaki satır formuna taşınıyor. Veritabanında hiçbir kolon düşmüyor.
- `TEMEL BİLGİLER` üç alan taşıyor: ana kalem adı, birim, tür. Stok kodu ve
  barkod buradan çıkıyor.
- Ana kalemin stok kodu artık sorulmuyor, **otomatik üretiliyor**. Kolon
  `NOT NULL` olarak kalıyor.
- İçerik kutusunda `+ Yeni Kalem` **sayfa ya da pencere açmıyor**; kutunun
  içinde bir form açıyor. Form kaydedilince satır oluyor.
- Her satırın sonunda `Güncelle` ve `Sil` var. `Güncelle` satırı aşağı doğru
  açıp aynı formu gösteriyor.
- `+ Var Olan Kalem` seçiciden gelen kalemi satır olarak ekliyor.
- Satır formunda sağ üstte `+ Kalem Özellik Değeri Ekle`: özellik adı, **değer
  türü** (metin / sayı) ve değer.
- Özellik artık **değer türü** taşıyor. Sayı olarak girilen özellik gerçek
  sayı olarak saklanıyor; hesap yapan kod serbest metne bakmak zorunda
  kalmıyor.
- İçerik listesi **toplam satırı** taşıyor: miktar düz, fiyat ve sayısal
  özellikler miktarla ağırlıklı. Kritik stok ve metin özellikler toplanmıyor.

Kapsam dışı — bilerek:

- **Reçete miktarı.** Bugün nasıl çalışıyorsa öyle kalıyor; bu change ona
  dokunmuyor. Birim çevrimi tartışması ayrı bir change ve ayrı bir ADR.
- **Lot ve son kullanma tarihi.** Kalemin değil teslimatın bilgisi; Hareket
  Girişi change'ine ait.
- **Değişken ambalaj.** `11-ambalaj-carpani` ile yazıldı, harekette duruyor.

## Capabilities

### New Capabilities

Yok. Yeni yetenek doğmuyor; iki var olan yeteneğin maddeleri değişiyor.

### Modified Capabilities

- `catalog/item-ledger`: stok kodu ana kalem için otomatik üretiliyor; özellik değer türü taşıyor; kalem açma ekranı
  pencere yerine kutu içi form olarak da açılıyor.
- `catalog/item-composition`: içerik satırı kutunun içinde doğuyor ve yerinde
  düzeltiliyor; liste ağırlıklı toplam satırı taşıyor.

## Impact

**Şema** — `catalog.item_attributes.value_type` ve `attr_number` (yeni
kolonlar). Tek migration.

**Backend** — `modules/catalog`: özellik değer türü doğrulaması, kalem
yanıtına sayısal özellik alanları, otomatik stok kodu üretimi.

**Masaüstü** — `itemeditform` yeniden yerleşiyor; `itempickerdialog` satır
döndürüyor; yeni bir satır-içi form bileşeni.

**Sözleşme** — `openapi.yaml`: kalem ve özellik şemalarına yeni alanlar.

**Dokunulmayan** — hareketler, fişler, üretim, ters fiş, bakiye okuma.
