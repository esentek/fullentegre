# ADR-0054 — Gönderimin her adımı kanala göre değişir

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik
- **Değişen madde:** [ADR-0053](0053-urun-gonderimi.md) §5'in iki durumlu
  statü modeli ve §7'nin "ikinci gönderim açmaz, günceller" kuralı düştü.
  **ADR-0053'ün diğer kararları yürürlüktedir:** gönderimin kullanıcıyı
  bekletmemesi (§1), iş biriminin ürün × kanal × hedef satıcı olması ve
  varyantların birlikte gitmesi (§2), kuyruğun outbox olması (§3), yükü
  kanal adaptörünün kurması (§4), takip anahtarının saklanıp sonucun ayrıca
  sorulması (§6), eksik verinin gönderimi başlatmaması (§8).
  Ayrıca ADR-0053'ün bağlam tablosundaki **Trendyol ve Pazarama satırları
  olgusal olarak yanlıştır**; doğruları aşağıda.
- **İlgili:** [ADR-0053](0053-urun-gonderimi.md), [ADR-0012](0012-gateway.md),
  [ADR-0014](0014-outbox.md), [ADR-0023](0023-senkronizasyon.md)

## Bağlam

ADR-0053 dört pazaryerinin ürün gönderimini tek bir kalıpla anlattı. Sonra
dört pazaryerinin resmi kaynakları tek tek tarandı (14 Aralık 2026) ve
kalıbın üç yerde tutmadığı görüldü.

**Önce iki olgusal düzeltme.**

ADR-0053'ün bağlam tablosu şunları yazıyordu:

| | ADR-0053'te yazan | Doğrusu |
|---|---|---|
| Trendyol gönderim ucu | `POST .../sellers/{id}/products` | `POST .../sellers/{sellerId}/v2/products` |
| Pazarama sonuç ucu | ürün detay sorgusu | `GET /product/getProductBatchResult` |

Trendyol'un v2 öneki olmayan ürün yaratma ucu **15 Ekim 2026'da kullanım
dışı kaldı**; ADR yazıldığında o adres zaten ölüydü. Pazarama'da ise
`lake-projections` ucu ürün ekleme için değil, fiyat/stok ve satışa
aç-kapat içindir.

## Karar

### 1 · Statü iki değil üç katmanlıdır

ADR-0053 §5 iki durum tanımlıyordu: bizim gönderim durumumuz ve
pazaryerinin ilan durumu. Araştırma üçüncü bir katmanı ortaya çıkardı ve
üçünün de bağımsız olduğunu gösterdi:

| Katman | Sorusu | Örnek |
|---|---|---|
| **İşin durumu** | İstek işlendi mi? | Trendyol `COMPLETED`, n11 `PROCESSED` |
| **Kalemin sonucu** | Bu barkod kabul edildi mi? | Trendyol `items[].status`, n11 `skus.content[].status` |
| **İlanın durumu** | Ürün pazaryerinde hangi statüde? | Trendyol `pendingApproval`, Hepsiburada `MISSING_INFO` |

Üçü ayrı saklanır ve hiçbiri ötekinden türetilmez.

Kanıt: n11 belgesi `PROCESSED` + bütün kalemler `FAIL` durumunu açıkça
yazıyor. Hepsiburada'da `importStatus: SUCCESS` iken ürün "bilgileri
eksik" statüsünde kalabiliyor. Trendyol'da `COMPLETED` dönerken
`failedItemCount > 0` olabiliyor.

### 2 · İki yoklama döngüsü vardır

ADR-0053 §6 tek bir sonuç sorgusu öngörüyordu. Yetmiyor.

| | Takip anahtarı döngüsü | Mutabakat döngüsü |
|---|---|---|
| Sorusu | İstek işlendi mi? | İlan hangi statüde? |
| Anahtarı | `batchRequestId` / `trackingId` / `taskId` | **Bizim kodumuz** (barkod, stok kodu) |
| Ömrü | Saatler — Trendyol ve Pazarama'da **4 saat** | Sürekli |
| Biter | Sonuç okununca ya da pencere dolunca | Hiç |

Gerekçe: anahtar ömrü kısa, onay süreci uzun ve **dört pazaryerinde de
onay süresi yazılı değil**. n11 belgesi doğrudan söylüyor: ürün onayı
task'tan öğrenilmez.

Anahtar penceresi dolduğunda iş hata sayılmaz; mutabakata devredilir.

### 3 · "Güncelle" diye tek bir iş yoktur

ADR-0053 §7 "ikinci gönderim açmaz, günceller" diyordu. Evrensel değil:

| | İçerik güncelleme |
|---|---|
| Trendyol | Onaysızda bir servis, onaylıda üç ayrı servis. Barkod, model kodu, marka ve kategori onaylıda hiç değişmiyor |
| Hepsiburada | Statüye göre iki ayrı yol: yeniden `import` ya da `ticket-api` üzerinden kısmi güncelleme |
| n11 | Yalnız `Active`/`Suspended` statüsünde. Marka, renk, beden **hiçbir zaman** güncellenmiyor |
| Pazarama | **İçerik güncelleme ucu yok.** Başlık ve görsel ancak satıcı panelinden |

Boru hattı adaptöre "güncelle" diyemez. Sorulan şudur: *bu ilan bu
statüdeyken şu alanları güncelleyebiliyor musun?* Cevap kanaldan ve
statüden gelir.

### 4 · Hata metni ham saklanır, kod aranmaz

Dördü de hata **kodu** vermiyor. Trendyol `failureReasons` kodsuz string
dizisi, n11 serbest Türkçe cümle, Pazarama `errorReason` serbest metin,
Hepsiburada üç ayrı alana dağılmış metin.

Metin ham saklanır ve ekranda ham gösterilir. Aynı kalem için birden çok
metin dönebilir; hepsi saklanır, biri seçilmez.

### 5 · Doğrulanamayan alan tipe bağlanmaz

Araştırma dört pazaryerinde de doğrulanamayan alanlar bıraktı: n11
`rejectInfo` alt şeması, Pazarama ret sebebinin alanı, Hepsiburada sonuç
sorgulama yolu, Trendyol `attributes` adlandırmasındaki iki resmi kaynak
çelişkisi.

Bu alanlar ham JSON olarak saklanır, tipe bağlanmaz, ilk canlı gönderimde
loglanır. Bilinmeyen enum değeri hata değildir; güvenli tarafa düşer.

## Sonuçları

- Gönderim işi kaydı üç durumu ayrı alanlarda tutar.
- İki arka plan işi yazılır: anahtar yoklayan ve mutabakat.
- Adaptör arayüzü "güncelle" değil, "şu alanları şu statüde
  güncelleyebiliyor musun" sorar.
- Ham statü, ham hata metni ve çözülmemiş JSON alanları için kayıtta yer
  ayrılır.
- Trendyol adaptörü v2 adresini kullanır ve `User-Agent` başlığı gönderir.

## Neden diğerleri değil

### Statüleri ortak bir sözlüğe çevirmek

Dört pazaryerinin statüsü tek bir kümede toplanabilirdi; ekran tek dil
konuşurdu.

Elendi çünkü kullanıcı pazaryeri panelinde kendi kelimesini görüyor.
"Onay Bekliyor" yerine bizim ürettiğimiz bir kelime yazarsak panelde
karşılığını bulamıyor. Ayrıca eşleme her pazaryeri statü eklediğinde
bozulur ve bozulduğu fark edilmez.

### Tek döngüyle, anahtarı süresiz yoklamak

Daha az kod. Elendi çünkü anahtar dört saat sonra geçersiz ve onay günler
sürüyor; döngü ürünün satışa çıktığını hiç göremezdi.

### Hata metinlerini sınıflandırıp kodlamak

Metinden kod türetip ona göre davranmak düşünüldü. Elendi çünkü metinler
pazaryerinin elinde ve haber verilmeden değişiyor; eşleşme sessizce
bozulur ve yanlış davranış üretir. Sınıflandırma yalnız yeniden deneme
kararı için, en kaba düzeyde yapılır.
