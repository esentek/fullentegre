# ADR-0055 — Listeleme kendi modülünde

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-15
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** teknik
- **Değişen madde:** Hiçbir kararı düşürmüyor. Tersine, **ADR-0041'in zaten
  söylediğini koda uyguluyor**: *"ilan `Listeleme`'nin işi"* ve *"fiyat,
  kanal, ilan durumu `Listeleme`'de"*. ADR-0041'in kalem modeli, birim
  kuralı ve Katalog'un üç subdomain'i (Katalog yönetimi · Stok · Üretim)
  taşıması aynen yürürlüktedir.
- **İlgili:** [ADR-0004](0004-modul-siniri.md),
  [ADR-0005](0005-katmanlar.md), [ADR-0006](0006-port-yerlesimi.md),
  [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md),
  [ADR-0041](0041-katalog-kalem-modeli.md),
  [ADR-0044](0044-kategori-kaynagi.md), [ADR-0048](0048-katalog-firmanin-ilan-saticinin.md),
  [ADR-0053](0053-urun-gonderimi.md),
  [ADR-0054](0054-gonderim-kanala-gore-degisir.md)

## Bağlam

Domain design `Listeleme`'yi (`Listing`) dokuz bounded context'ten biri olarak
saydı ve sınırını iki olay grubuyla çizdi: *"ürün satış kanallarında
listeleniyor"* (29 olay) ve *"ürün pazaryerinde yaşıyor"* (31 olay). Ayrımın
gerekçesi de yazılı:

| Kriter | Katalog | Listeleme |
|---|---|---|
| Dil | kanaldan bağımsız **tarif** | statüsü olan **kanal kaydı** |
| Verinin sahibi | tarif bizim kaydımızda | statü kanalın kaydında, oraya yazamıyoruz |
| İş kuralı | içeriği biz belirliyoruz | onay rejimi her pazaryerinde farklı |
| Birlikte değişme | — | **yok**: tarifi güncellemek ilanı güncellemiyor |

ADR-0041 aynı sınırı ikinci kez çizdi: *"Bir şeyin satılık olması kaleminden
değil, bir kanalda ilan açılmasından doğuyor; ilan `Listeleme`'nin işi."*

Buna rağmen change 19 (ürün ekleme ve kanala hazırlık) ve change 20 (ürün
gönderimi ve ilan yönetimi) bu işin tamamını `modules/catalog/` içine yazdı.
Kanal hedefleri, kanal değerleri, aktarım şablonları, öznitelik şeması,
gönderim kuyruğu ve ilan durumu — hepsi Katalog'un şemasında ve kodunda.

Bu ADR'ye aykırıydı ve yazılırken fark edilmedi.

## Karar

`Listeleme` kendi modülünde durur: `modules/listing/`.

### 1 · Sınır

**Katalog'da kalan** — ürünün bizdeki varoluşu:

- ürün tarifi: başlık, açıklama, marka, kategori, sistem kodu
- varyant: barkod, satıcı kodu, etiket, kalem bağı
- kalem defteri, stok, üretim, reçete
- pazaryeri kategori ağacı ve eşleştirme (ADR-0044/0045 onu bilerek
  Katalog'a koydu; bu ADR ona dokunmuyor)
- ürün görselleri: dosyanın kendisi ve herkese açık adrese çevrilmesi

**Listeleme'ye geçen** — ürünün kanalda var olması ve yaşaması:

- kanal hedefleri (hangi ürün hangi pazaryerine hangi satıcıyla gidiyor)
- kanal değerleri (o kanala giden barkod, fiyat, stok, KDV ve elle yazılmış
  işaretleri)
- aktarım şablonları
- kanal kategorisi öznitelik şeması ve doldurulmuş değerler
- gönderim kuyruğu, takip anahtarı, kalem sonuçları
- ilanın pazaryerindeki kimliği, **ham statüsü** ve ret metni
- kanal alan kuralları ve statü izin matrisleri

**Ayırt edici soru:** *bu veri pazaryeri olmasa da var mıydı?* Barkod vardı,
`_TY` ekli barkod yoktu. Stok vardı, "Trendyol'a bildirilen stok" yoktu.

### 2 · İki modül birbirinin içini görmüyor

Listeleme, Katalog'u ve Hesap Bağlantıları'nı **dışa açık yüzlerinden**
okur; aradaki çeviriyi kendi `infrastructure/gateway/` klasöründe yapar
(ADR-0012, ADR-0016). `internal/` karşılıklı görünmez; `modules/arch_test.go`
bunu zorlar.

Katalog bu iş için tek bir metot açar: **ilan için ürün tarifi** —
varyantlarıyla ve **çözülmüş görsel adresleriyle**.

Adresin Katalog tarafında çözülmesi bilerek böyle: görsel Katalog'un verisi,
yerel dosya asıl kaynak ve herkese açık adres tek kullanımlık (change 19 · 9.
karar). Listeleme o dosyaya hiç dokunmuyor.

### 3 · Olay yayını yok

Listeleme ile Katalog arasında event bus ya da modüller arası outbox
kurulmuyor.

Gerekçe domain design'ın kendi tablosunda: **birlikte değişme yok.** Tarifi
güncellemek ilanı kendiliğinden güncellemiyor; yeniden gönderim gerekiyor ve
onu kullanıcı başlatıyor. Otomatik yayılma istenen bir davranış değil —
pazaryeri onaylı üründe başlığı değiştirmeyi ayrı bir servise bağlıyor,
biri de içerik güncellemeyi hiç kabul etmiyor (ADR-0054).

Listeleme'nin **kendi içindeki** gönderim kuyruğu zaten outbox: iş, ilan
satırlarıyla aynı veritabanı işleminde yazılıyor (ADR-0053 §3). Dışarı bir
şey yayınlamadığı için otobüse gerek yok.

Olay yayını **Sipariş → Katalog** yönünde gerekecek (sipariş geldiğinde
stoğun düşmesi, ADR-0050 §3). Orası ayrı bir karardır.

### 4 · Veri taşınıyor, silinmiyor

Tablolar `catalog` şemasından `listing` şemasına **taşınır**; yeniden
oluşturulup eskisi atılmaz. Kurulumda girilmiş hedefler, şablonlar ve
öznitelik değerleri duruyor ve onları yeniden girmek kullanıcıya iş çıkarmak
olurdu.

## Seçenekler

**Katalog'da bırakıp ADR-0041'i değiştirmek.** Elendi. ADR-0041'in o maddesi
tek başına durmuyor; domain design'daki context ayrımının koddaki
karşılığı. Değiştirmek için ayrımın kendisini çürütmek gerekirdi, oysa
ayrımın beş kriteri de hâlâ geçerli — özellikle "birlikte değişme yok".

**Ayrı servis (ayrı binary).** Elendi. ADR-0003 (Go ve Fiber) tek binary diyor; modüler
monolit sınırı modülle çiziyor, süreçle değil. Ayrı servis, ağ üzerinden
çağrı ve dağıtık işlem sorunu getirirdi — karşılığı yok.

**Yalnız change 20'yi taşımak, kanal kurulumunu Katalog'da bırakmak.**
Elendi. Kanal kurulumu ile gönderim aynı veriye bakıyor: hedefler ve kanal
değerleri olmadan gönderim gövdesi kurulamıyor. Sınırın ortasından geçen bir
kesit, iki modülün aynı tabloya yazması demek olurdu.

## Sonuç

- `modules/listing/` açıldı; ADR-0004'teki ağaç aynen uygulandı.
- `listing` şeması ve yedi tablo oraya taşındı.
- Katalog'da pazaryerine gönderme koduna dair bir şey kalmadı.
- Listeleme, Katalog'u ve Hesap Bağlantıları'nı gateway'den okuyor.
- Kanal adaptörleri (dört pazaryeri × dört yetenek) Listeleme'nin
  `infrastructure/channel/` klasöründe.

### Bedeli

Ürün kaydetmek artık iki modüle yazıyor: tarif Katalog'a, kanal kurulumu
Listeleme'ye. İkisi **tek veritabanı işleminde değil** — ürün yazılıp kanal
kurulumu yazılamazsa ürün kanalsız kalıyor. Bu kabul edildi: ekranda zaten
iki ayrı düğme var ("Sadece Sisteme Ekle" ve "Sisteme ve Pazaryerlerine
Ekle") ve kanalsız ürün geçerli bir durum — kanalda zaten var olan ürünü
sisteme almak için kullanılıyor. Kurulum yarım kalırsa ekran yeniden
kaydedildiğinde baştan yazılıyor.
