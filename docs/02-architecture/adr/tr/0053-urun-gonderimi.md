# ADR-0053 — Ürün gönderimi kuyrukla yürür, sonuç ayrıca sorulur

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik
- **Değişen madde:** 5. maddenin iki katmanlı statü modeli ve 7. maddenin
  "ikinci gönderim açmaz, günceller" kuralı düştü →
  [ADR-0054](0054-gonderim-kanala-gore-degisir.md). Statü üç katmanlı;
  güncelleme yolu kanala ve statüye göre değişiyor, Pazarama'da içerik
  güncelleme ucu hiç yok. **Bu ADR'nin diğer maddeleri — 1, 2, 3, 4, 6 ve
  8 — yürürlüktedir.**
  Ayrıca bağlam tablosundaki **Trendyol ve Pazarama satırları olgusal
  olarak yanlıştır** (doğruları ADR-0054'te): Trendyol'un v2 öneki olmayan
  ürün yaratma ucu 15 Ekim 2026'da kapandı, Pazarama'da ürün ekleme sonucu
  `getProductBatchResult` ile sorulur.
- **İlgili:** [ADR-0014](0014-outbox.md), [ADR-0023](0023-senkronizasyon.md),
  [ADR-0012](0012-gateway.md), [ADR-0006](0006-port-yerlesimi.md),
  [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md),
  [ADR-0049](0049-kalem-bagi-varyantta.md), [ADR-0050](0050-varyant-stogu-elle-girilir.md),
  [ADR-0051](0051-tekillik-kurallari.md)

## Bağlam

Ürün formu bugün gönderime hazır veriyi üretiyor ve saklıyor: ürün
alanları, varyantlar, pazaryerine özel barkod ve satıcı kodu, kategori,
öznitelik değerleri, hedef satıcı ve aktarım şablonu. **Gönderen kod
yok.** Kanal adaptörlerinde yalnız alan kuralları (kırp, doldur, büyüt)
duruyor.

Dört pazaryerinin ürün açma ucu da **asenkron** çalışıyor: istek anında
ürün açılmıyor, bir takip anahtarı dönüyor ve sonuç ayrıca sorulacak.

| Pazaryeri | Ürün açma ucu | Takip anahtarı | Sonuç ucu |
|---|---|---|---|
| Trendyol | `POST /integration/product/sellers/{id}/products` | `batchRequestId` | `getBatchRequestResult` |
| Hepsiburada | `POST /product/api/products/import?version=1` (form-data) | `trackingId` | durum sorgulama servisi |
| n11 | `POST /ms/product/tasks/product-create` | `ID` (taskId) | `task-details/page-query` |
| Pazarama | `POST /product/create` | istek kimliği | ürün detay sorgusu |

Üçü de aynı şeyi söylüyor: istek kabul edilir, sonuç dakikalar sonra
belli olur ve ayrı bir sorguyla okunur.

## Karar

### 1 · Gönderim kullanıcıyı bekletmez

"Sisteme ve Pazaryerlerine Ekle" iki şey yapar: kaydı yazar ve her hedef
için bir **gönderim işi** açar. Ekran hemen döner.

Senkron gönderilseydi kullanıcı dört pazaryerinin cevabını bekleyecekti
ve biri yavaşladığında form kilitlenirdi. Üstelik sonuç o cevapta zaten
belli olmuyor.

### 2 · İş birimi: ürün × kanal × hedef satıcı

Bir ürün dört kanala, her kanalda birkaç satıcıya gidebiliyor. Her
üçlü ayrı bir iştir: kimlik bilgisi satıcıya ait (ADR-0048), hız sınırı
ve devre kesici kanala ait (ADR-0012).

Bir işin içinde o ürünün **bütün varyantları** birlikte gider.
Pazaryerleri varyantları tek istekte, ortak model koduyla bekliyor
(ADR-0051 bağlamındaki tablo); ayrı ayrı gönderilirse kartlar bölünür.

### 3 · Kuyruk outbox'tır

İş satırı kayıtla **aynı işlemde** yazılır (ADR-0014). Kayıt yazılıp iş
yazılmazsa ürün hiç gitmez; iş yazılıp kayıt yazılmazsa olmayan ürün
gönderilir. İkisi birlikte ya olur ya olmaz.

Gönderici ayrı bir arka plan işidir ve outbox'tan okur.

### 4 · Yükü kanal adaptörü kurar

Her kanalın JSON'unu kendi adaptörü kurar (ADR-0006). Alan kuralları
zaten orada: barkod dolgusu, satıcı kodunun büyütülmesi, başlık kırpma,
model kodunun kırpılması.

Uygulama katmanı hiçbir pazaryerinin alan adını bilmez; adaptöre ürünü,
varyantları ve çözülmüş değerleri verir, karşılığında gövdeyi alır.

### 5 · İki durum ayrı tutulur: gönderim ve ilan

Gönderim işi şu durumları taşır:

```
bekliyor -> gonderildi -> sonuclandi
                       -> reddedildi (sebebiyle)
     \-> gonderilemedi (ağ/kimlik hatası, yeniden denenir)
```

İlanın kendi durumu ayrıdır (açıldı, onay bekliyor, pasif) ve
pazaryerinden okunur. İkisi karıştırılmaz: gönderim başarılı olup ilan
reddedilebiliyor.

### 6 · Takip anahtarı saklanır, sonuç ayrıca sorulur

Gönderim cevabındaki anahtar işe yazılır. İkinci bir arka plan işi
anahtarı sorar ve sonucu varyant başına yayına işler: açıldıysa
pazaryerindeki kimlik, reddedildiyse **pazaryerinin kendi hata metni**.

Hata metni olduğu gibi saklanır ve ekranda öyle gösterilir. Kendi
cümlemizle değiştirilirse kullanıcı pazaryeri paneline bakıp aynı şeyi
bulamaz.

### 7 · İkinci gönderim açmaz, günceller

Aynı üçlü için ikinci gönderim ürünü yeniden açmaz; günceller
(`updateProducts` / `product-update`). Hangisinin çağrılacağına yayın
kaydındaki pazaryeri kimliği karar verir: varsa güncelleme, yoksa açma.

Her zaman açma çağrılsaydı pazaryeri "bu barkod zaten var" diye
reddederdi; her zaman güncelleme çağrılsaydı yeni ürün hiç açılmazdı.

### 8 · Eksik veri gönderimi başlatmaz

Zorunlu alanı eksik olan hedef için iş hiç açılmaz; eksik kullanıcıya
kayıt anında söylenir. Pazaryerine gidip reddedilmek dakikalar sonra
gelen bir cevap; formda söylemek anında.

## Sonuçları

- `catalog.product_dispatches` tablosu: ürün, kanal, hedef satıcı,
  durum, takip anahtarı, deneme sayısı, son hata, zaman damgaları.
- `channel_publications` satırına pazaryerindeki kimlik ve son hata
  alanları eklenir.
- Her kanal adaptörüne iki yetenek: gövdeyi kur ve gönder, sonucu sor.
- İki arka plan işi: gönderen ve sonucu soran.
- Ürün formunda gönderim durumu görünür; reddedilen hedefin sebebi
  satırında yazılı.

## Neden diğerleri değil

### Kaydın içinde senkron göndermek

En az kod. Elendi çünkü kullanıcı dört pazaryerinin cevabını bekler,
biri yavaşladığında form kilitlenir ve sonuç o cevapta zaten belli
olmaz. Üstelik ağ hatasında kayıt mı geri alınacak, yoksa ürün kayıtlı
ama gönderilmemiş mi kalacak — ikisi de kötü.

### Her varyantı ayrı istekle göndermek

Tek varyantlı ürün için daha basit olurdu. Elendi çünkü pazaryerleri
varyantları ortak model koduyla, tek istekte bekliyor; ayrı
gönderildiğinde kartlar bölünüyor ve kullanıcı pazaryeri panelinde üç
ayrı ilan görüyor.

### Sonucu beklemeden "gönderildi" demek

İş gönderilip unutulabilirdi. Elendi çünkü pazaryerinin reddi dakikalar
sonra geliyor ve kullanıcı ürününü satışta sanıp beklerdi. Reddin
sebebi, gönderimin kendisi kadar değerli.

### Outbox yerine doğrudan kuyruk kütüphanesi

Ayrı bir kuyruk servisi kurulabilirdi. Elendi çünkü tek binary kararı
duruyor ve kayıt ile işin aynı işlemde yazılması ancak aynı
veritabanında mümkün (ADR-0014).
