# Ana Ürünler ekranı ve ürün detayı — tasarım notu

**Geçici belge.** Ekran yapıldıktan sonra silinecek; kalıcı karar gerekirse
ADR'ye taşınır.

Tarih: 2026-12-15

---

## 1 · İki sayfa, iki ayrı soru

| Sayfa | Soru | Ne zaman |
|---|---|---|
| **Tekil Ürün Ekle** | *"Ne gönderelim?"* | Bir kez, açılışta |
| **Ürün detayı** | *"Ne oldu, ne yapabilirim?"* | Sürekli |

Tekil Ürün Ekle bilerek **ortak ve basit**: aynı başlık, aynı açıklama bütün
satıcılara ve pazaryerlerine gider. Amacı ilk gönderimi kolaylaştırmak;
satıcı sonra pazaryeri panelinden kendi düzeltmesini yapar.

**"Güncelle" adı kullanılmıyor.** O kelime ekleme formunu vaat ediyor.
Düğmenin adı **"Detaya Git"**.

Ortak bilgiyi (başlık, açıklama, görsel) düzeltmek yine mümkün: ürün
detayının içinde **"Ortak Bilgileri Düzelt"** işlemi ekleme formunu açıyor.
Böylece iki sayfa karışmıyor ama ikisine de erişiliyor.

---

## 2 · İkinci giriş yolu

Ürün iki yoldan geliyor ve **ikisi de aynı yapıya varıyor**:

1. Tekil Ürün Ekle → ortak bilgiler + pazaryeri seçimi → gönderim
2. Ürün elle eklenir → sonradan **"satıcı ve pazaryerlerini bağla"**

İkinci yolda da aynı satıcı → varyant → pazaryeri ağacı çıkıyor.

---

## 3 · Ana Ürünler satırı

```
GÖRSEL │ ÜRÜN │ KATEGORİ │ STOK │ FİYAT │ İLAN │ İŞLEMLER
```

- Ürün adının **solundaki ok (▾)** satırı açıyor. Görsel değil, ok.
- **İLAN** = o ürünün kaç ilanı olduğu (sayı)
- İŞLEMLER: `[Toplu Güncelle] [Detaya Git] [Sil]`

### 3.1 · Tek varyantlı ürün — varyant başlığı YOK

```
▾ 🖼 360 Derece Mama Tabağı   Mama Sandalyesi  [15] [150]  4  [Toplu Güncelle][Detaya Git][Sil]
  │
  │  SATICI / PAZARYERİ İLANLARI        4/4 SEÇİLİ
  │  — Toplu Güncelle ana üründeki stok/fiyatı yalnız seçili ilanlara yazar
  │
  │  ☑ Yazan Teknoloji  Trendyol     ..._ty    [15] [150]  Aktif Ürünler  [Güncelle][⋯]
  │  ☑ Yazan Teknoloji  n11          ..._n11   [15] [150]  Satışta        [Güncelle][⋯]
  │  ☑ Yazan Teknoloji  Pazarama     ..._pa    [15] [150]  Onaylanmada    [Güncelle][⋯]
  │  ☑ Yazan Teknoloji  Hepsiburada  HBCV...   [15] [150]  Satışta        [Güncelle][⋯]
```

Ürün varyantlı değilse "Varyant 1" diye bir satır **yazılmaz**.

Ürün satırındaki stok kutusu **dolu gelir**: dükkandaki gerçek stok. Depoda
20'den 15'e düştüyse orada 15 yazar; tikleyip Toplu Güncelle denince
pazaryerlerine 15 gider.

### 3.2 · Çok varyantlı ürün — stok/fiyat varyant seviyesine iner

```
▾ 🖼 Bebek Tulum Takımı       Bebek Giyim                  6  [Detaya Git][Sil]
  │
  │  SATICI — Yazan Teknoloji
  │
  │  ▾ VARYANT · Siyah / M           [15] [150]  3/3 SEÇİLİ  [Toplu Güncelle]
  │     ☑ Trendyol      ..._ty    [15] [150]  Aktif Ürünler   [Güncelle][⋯]
  │     ☑ n11           ..._n11   [15] [150]  Satışta         [Güncelle][⋯]
  │     ☑ Hepsiburada   HBCV...   [15] [150]  Satışta         [Güncelle][⋯]
  │
  │  ▾ VARYANT · Beyaz / L           [8]  [150]  0/3 SEÇİLİ  [Toplu Güncelle]
  │     ☐ Trendyol      ..._ty    [8]  [150]  Onay Sürecinde  [Güncelle][⋯]
  │     ☐ Pazarama      ..._pa    [8]  [150]  Onaylanmada     [Güncelle][⋯]
```

Çok varyantlı üründe **ürün satırında stok/fiyat kutusu ve Toplu Güncelle
YOK**. Stok varyantın, ürünün değil; tek sayı göstermeye kalkmak yanlış
sayı göstermek olurdu.

Her varyantın **kendi kutusu, kendi tik sayacı, kendi Toplu Güncelle'si** var.

### 3.3 · Katlanma

- **Satıcı** katlanır
- **Varyant** katlanır
- **Pazaryeri satırları katlanmaz** — onlar zaten listenin kendisi

Derinlik gerçek bir sorun: iki satıcı × üç varyant × dört pazaryeri = tek
ürünün altında 24 satır.

### 3.4 · Varyant adı

Kullanıcının yazdığı **etiket** gösterilir ("Siyah / M", ADR-0049). Etiket
boşsa "Varyant 1"e düşülür. "Varyant 1" tek başına hiçbir şey anlatmıyor.

---

## 4 · Alt tablonun kolonları

```
☑ │ SATICI │ PAZARYERİ │ İLAN BAŞLIĞI (API) │ SKU │ STOK │ FİYAT │ PAZARYERİ DURUMU │ İŞLEMLER
```

- **İlan başlığı (API)** — pazaryerinin **kendi** başlığı, bizim yazdığımız
  değil. Satıcı pazaryeri panelinden değiştirmiş olabilir; kullanıcı
  karşılaştırma yapabilsin diye orada ne varsa o yazıyor.
- **SKU** — o kanala giden kod: `..._ty`, `..._n11`, `..._pa`.
  Hepsiburada kendi kodunu veriyor (`HBCV0000NLEY1A`).
- **Stok / Fiyat** — satır bazında yazılabilir kutular.
- **Pazaryeri durumu** — **HAM STATÜ**, rozet olarak. Çevrilmiyor
  (ADR-0054 §1).

---

## 5 · Güncelleme ve tik kuralı

**Satırdaki `[Güncelle]`** → yalnız o ilanın stok ve fiyatını o pazaryerinde
günceller. Stok ve fiyat en sık değişen iki alan; en kolay erişilen yerde
duruyor.

**`[Toplu Güncelle]`** → üstteki kutuya yazılan değeri:

1. **tikli her ilana** yazar ve o pazaryerinde günceller
2. **ve tikli ilanı olan varyantın** bizdeki stoğuna yazar

**Tiksiz ilan ve tiksiz varyant hiç dokunulmaz** — ne bizde ne pazaryerinde.

### 5.1 · Stok paylaştırma yok

Her pazaryerine **aynı sayı** gider. Stok bölüştürme kurgusu yok.

### 5.2 · Eşik ve sıfır

- Stok belirli bir eşiğin (2–3) altına düşünce **uyarı verilir**
- Stok **0 olunca bütün pazaryerlerinde anında sıfırlanır**

### 5.3 · EZME YASAĞI

Yaşanmış hata: stok güncellendi, **fiyat kutusu 0 oldu** — form yenilenirken
eski değeri getirmek yerine sıfırladı.

Kural: **bir alanı güncellemek, dokunulmayan alanı değiştirmez.** Üç yerde:

- Satır Güncelle → yalnız o satır; ana kutuya dokunmaz
- Toplu Güncelle → yalnız tikli satırlar; tiksizler hiç değişmez
- Sunucudan dönen cevap → yazılmayan alan **eski değeriyle** geri gelir,
  boş ya da sıfır değil

Altyapı var: her alanın **"elle yazıldı" bayrağı** duruyor
(`channel_publications.*_overridden`), dokunulmayan alan ortak değerden
türetiliyor. Ekran o protokolü doğru kullanacak.

---

## 6 · İşlemler menüsü duruma göre değişir

Menü, o ilanın **o anki ham statüsünde** yapılabilecekleri gösterir. Örnekler:

| Pazaryeri | Durum | Yapılabilen |
|---|---|---|
| Trendyol | Aktif Ürünler | Trendyol'da Arşivle |
| n11 | Satışta | Satıştan kaldır · n11'den sil |
| Pazarama | Yapay zeka manuel ürün onaylama | **hiçbir şey** — Güncelle de pasif |
| Hepsiburada | Satışta | Satışa kapat |

**Silme yok, arşivleme var.** Var olan ürün doğrudan silinmiyor; stok 0 /
fiyat 0 zaten pasife düşürüyor.

Onay sürecindeki ilanda **stok/fiyat kutuları ve Güncelle düğmesi soluk**
(pasif) görünür.

Bu menü **izin matrisinden** çiziliyor (ADR-0054 §3). Ekranda pazaryeri
adına bakan koşul yok.

---

## 7 · Detaya Git

**Ana ürüne girer**, varyanta değil. Varyantlar o sayfanın içinde yaşıyor:
ortak bilgiler + varyantlar + her varyantın pazaryeri ilanları.

---

## 8 · Hazır olanlar ve eksikler

### Hazır

- `/listing/products/:id/listings` — satıcıya göre gruplanmış ilanlar, ham
  statü, izin verilen işler ve kapalı olanların sebepleri
- `channel_publications` — kanal başına stok/fiyat ve "elle yazıldı" bayrağı
- İzin matrisleri — dört kanal, veri olarak

### Eksik

| Ne | Durum |
|---|---|
| İlan başlığı (API) | **Saklanmıyor** — pazaryerinin kendi başlığını hiç okumuyoruz |
| Stok/fiyat güncelleme uçları | **Yazılmadı** — dört pazaryerinin fiyat-stok ucu yok |
| Arşivle / satıştan çek / sil | **Yazılmadı** — matris "yapılabilir" diyor ama yapan kod yok |
| Toplu güncelle | **Yazılmadı** |
| Ürün listesinde ilan sayısı ve durum özeti | **Yazılmadı** |
| Stok eşiği uyarısı ve 0'da sıfırlama | **Yazılmadı** |
