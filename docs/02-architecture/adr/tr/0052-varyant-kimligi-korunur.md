# ADR-0052 — Varyant kimliği kaydetmede korunur

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-14
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik
- **Değişen madde:** Yok. Bu ADR bir veri kaybı hatasının kökünü
  kapatıyor ve [ADR-0049](0049-kalem-bagi-varyantta.md) ile
  [ADR-0051](0051-tekillik-kurallari.md) kararlarının üstüne biniyor.
- **İlgili:** [ADR-0049](0049-kalem-bagi-varyantta.md),
  [ADR-0051](0051-tekillik-kurallari.md)

## Bağlam

Ürün güncellemesi varyantları **silip yeniden yazıyordu** ve her
yazışta yeni kimlik üretiyordu. Varyant kimliğine üç tablo
`ON DELETE CASCADE` ile bağlı:

- `channel_publications` — pazaryerine özel barkod ve satıcı kodu
  (`_ty`, `_hb` ekli hâlleri), türetilmiş fiyat ve stok
- `channel_attribute_values` — Cinsiyet, Renk, Beden gibi pazaryeri
  öznitelik değerleri
- `product_items` — varyantın kalem bağları

Sonuç: **kullanıcı yalnız ürün başlığını düzeltse bile bütün pazaryeri
bilgileri siliniyordu.** "Sisteme ve Pazaryerlerine Ekle" yolunda ekran
kanal kurulumunu hemen yeniden gönderdiği için fark edilmiyordu; ama
"Sadece Sisteme Ekle" göndermiyor ve orada veri sessizce kayboluyordu.

İkinci bir sessiz hata daha vardı. Ekran kanal değerlerini **varyant
sırasıyla** gönderiyor (yeni üründe kimlik henüz istemcide yok) ve
sunucu sırayı kimliğe çeviriyor. Sıra bulunamazsa kimlik boş kalıyor ve
değer "bütün varyantlara ortak" sayılıyordu — yanlış veri hata vermeden
kaydediliyordu.

## Karar

### 1 · Varyant satırı silinip yeniden yazılmaz, eşitlenir

Güncelleme üç adımda yürür:

1. Listede olmayan varyantlar silinir.
2. Kalanların sırası geçici olarak ötelenir.
3. Hepsi kimliğiyle yazılır (`ON CONFLICT (id) DO UPDATE`).

Sıra neden ötelenir: `(product_id, position)` tekil. Kullanıcı iki
varyantın yerini değiştirdiğinde ara adımda iki satır aynı sırayı taşır
ve kısıt keser. Öteleme pozitif yöndedir; şemadaki kısıt sıranın birden
küçük olmasını yasaklıyor.

Kalem bağları varyant başına silinip yeniden yazılır: kimlik korunduğu
için eski bağlar kendiliğinden düşmüyor.

### 2 · Kimlik iki yoldan bulunur

İstek varyant kimliğini taşıyorsa o kullanılır. Taşımıyorsa **barkodu
eşleşen** varyantın kimliği kullanılır. İkisi de yoksa yeni kimlik
üretilir.

Barkod yedeği gerekli: kimlik göndermeyen bir istemci o varyantın
pazaryeri bilgilerini sessizce siler. Barkod zaten firma genelinde tekil
(ADR-0051 §2), bu yüzden güvenli bir ikinci anahtar.

### 3 · Bilinmeyen varyant sırası hatadır

Kanal değeri bilinmeyen bir sıraya yazılmak istendiğinde istek
reddedilir. Sessizce ürün düzeyine düşmek, yanlış veriyi hiçbir yerde
görünmeden kaydetmek demekti.

### 4 · Ekran kimliği geri gönderir

Ürün yanıtı her varyantın kimliğini taşır; ürün formu onu saklar ve
kayıtta geri gönderir. Yeni varyantta alan boş gider — kimliği sunucu
üretir.

## Sonuçları

- `ProductVariantInput` bir `id` alanı taşır.
- `buildVariants` var olan varyantları alır ve kimlik seçer.
- Depo `Update` artık toptan silme yapmaz.
- Masaüstü varyant kimliğini kayıttan okuyup geri gönderir.
- Uçtan uca iki test: güncelleme kanal satırlarını koruyor, çıkarılan
  varyantın satırı düşüyor.

## Neden diğerleri değil

### Kanal tablolarındaki CASCADE'i kaldırmak

Varyant silinince kanal satırı kalsaydı kimlik korunması gerekmezdi.

Elendi çünkü o zaman silinen varyantın kanal satırları yetim kalırdı ve
"bu satır hangi varyanta ait" sorusunun cevabı olmazdı. CASCADE doğru:
sorun silmenin kendisiydi, silmenin sonucu değil.

### Kanal satırlarını güncelleme öncesi okuyup sonra geri yazmak

Depo eski satırları belleğe alıp yeni kimliklere yazabilirdi.

Elendi çünkü eşleme yine bir anahtara ihtiyaç duyuyor — hangi eski
satır hangi yeni varyanta gidecek? O anahtar zaten kimlik ya da barkod;
o hâlde kimliği baştan korumak daha az iş ve daha az hata.

### Ekranın her kayıtta kanal kurulumunu da göndermesi

"Sadece Sisteme Ekle" de kanal kurulumunu gönderseydi veri geri
yazılırdı.

Elendi çünkü kullanıcı kanal kutularını hiç açmadan kaydedebiliyor; o
durumda ekranın elinde gönderecek bir şey yok ve boş gönderim var olanı
siler. Üstelik bu, veri kaybını gizlemek olurdu, kökünü kapatmak değil.
