# Tasks

Her kod görevi kendi dosya başlığını (`ROL` / `KALIP`) yazmayı da kapsar;
ayrı madde açılmaz. Başlıktan sonra boş satır zorunlu.

Masaüstü işleri sona bırakılmaz ama ağır testler sona bırakılır: ekran
önce derlenip gözle görülür, konteynerli testler en sonda koşar.

## 1. Karar ve belge

- [x] 1.1 Yeni ADR: kayıt sahipliğinde **katalog / ilan ayrımı**.
      Katalogdaki filtre firma kimliğiyle, ilan ve siparişteki filtre
      satıcı kimliğiyle çalışır. ADR-0036 silinmez; §10'un hangi kayıtlar
      için nasıl okunacağı başına yazılır.
- [x] 1.2 ADR indeksine satır eklenir, ADR sayısı ile indeks satır sayısı
      karşılaştırılarak doğrulanır.
- [x] 1.3 Sözlüğe terimler: `varyant` (Variant), `kanal` (Channel),
      `kanal yayını` (ChannelPublication), `aktarım şablonu`
      (TransferTemplate), `ürün sahibi` (ProductOwner), `grup kodu`
      (GroupCode).
- [x] 1.4 IdeaSoft'un ürün ve ürün görseli uçlarının belgeleri bulunur ve
      `docs/04-api/` altına konur. Bulunamazsa IdeaSoft adaptörü bu
      change'in dışında bırakılır ve sebebi yazılır.

## 2. Şema

- [x] 2.1 `022_product_owner_and_variants` — `catalog.products` ürün
      sahibi alanını alır (iş ortağı kaydına bakar), var olan kayıtlar
      firma kaydıyla doldurulur.
- [x] 2.2 `022` — `catalog.product_variants` açılır: ürün bağı, sistem
      kodu, barkod, satıcı stok kodu, fiyatlar, KDV, grup kodu.
      Aynı üründe barkod tekilliği kısıtı.
- [x] 2.3 `022` — veri taşıma: var olan her ürün için tek varyant
      üretilir, barkod ve fiyat oraya taşınır; ürün kaydındaki o kolonlar
      düşer.
- [x] 2.4 `023_channel_publications` — `(varyant, kanal)` başına satır:
      barkod, satıcı kodu, fiyatlar, stok, KDV ve her alanın elle yazılıp
      yazılmadığı.
- [x] 2.5 `024_transfer_templates` — `(satıcı, kanal)` başına şablon;
      kanala özel alanlar serbest biçimde.
- [x] 2.6 `025_channel_attributes` — kanal kategorisi başına öznitelik
      şeması ve değer listesi, tazeleme zamanıyla.
- [x] 2.7 Her migration'ın `down` dosyası yazılır.
- [x] 2.8 Migration testleri: up/down çalışıyor, kısıtlar bekleneni
      yapıyor. Canlı geliştirme veritabanında `BEGIN…ROLLBACK` içinde
      denenir.

## 3. Domain — varyant

- [x] 3.1 `ProductVariant`: kodlar, fiyatlar, KDV, kaleme bağ.
- [x] 3.2 Doğrulama: en az bir varyant, aynı üründe barkod tekilliği,
      indirimsiz fiyat indirimliden küçük olamaz.
- [x] 3.3 Grup kodu üretimi: en dar kanal sınırına sığan, çakışmayan,
      bir kez üretilip değişmeyen kod.
- [x] 3.4 Varyantlar arası tutarlılık: başlık, açıklama, görsel, marka ve
      kategori varyanta göre değişemez.
- [x] 3.5 Domain testleri: varyantsız ürün reddi, barkod çakışması,
      fiyat kuralı, grup kodu çakışmazlığı ve değişmezliği.
- [x] 3.6 Testlerin koruduğunu kanıtla: grup kodu üretimini "ilk 10
      karakteri al" hâline çevir, testin kırmızıya döndüğünü gör, geri al.

## 4. Domain — kanal yayını

- [x] 4.1 `ChannelPublication`: alan başına değer + **türetilmiş / elle
      yazılmış** hâli.
- [x] 4.2 Ortak değer değişince türetilmişleri yeniden hesaplama, elle
      yazılanları koruma.
- [x] 4.3 Kanal kuralı portu: "bu değerleri göndersem ne gider" sorusunu
      cevaplayan arayüz. Domain kanal adı bilmez.
- [x] 4.4 Kanal kuralı sonucunda değişen alanların işaretlenmesi
      (sessiz kırpma yok).
- [x] 4.5 Domain testleri: türetilmiş yenileniyor, elle yazılan
      korunuyor, değişen alan işaretli dönüyor.
- [x] 4.6 Testlerin koruduğunu kanıtla: elle yazılanı da yeniden
      hesaplat, kırmızıyı gör, geri al.

## 5. Domain — şablon ve öznitelik

- [x] 5.1 `TransferTemplate`: satıcı + kanal + kanala özel alanlar.
- [x] 5.2 Doğrulama: satıcısız şablon reddedilir; seçilen satıcının
      şablonu yoksa gönderim hazırlanmaz.
- [x] 5.3 `ChannelAttribute`: öznitelik şeması, zorunluluk, varyant yapma,
      serbest metne açıklık.
- [x] 5.4 Varyant yapan özniteliğin varyant başına sorulması kuralı.
- [x] 5.5 Domain testleri: zorunlu eksik tespiti, serbest metne kapalı
      alanda metin reddi, varyant başına tekrar sayısı.

## 6. Port ve depolar

- [x] 6.1 `application/port.go`: `ChannelProductClient`,
      `ChannelCatalogQuery`, `ChannelAttributeSource`, `ImageStore`,
      `TransferTemplateRepository`, `ProductVariantRepository`,
      `ChannelPublicationRepository`.
- [x] 6.2 Varyant kalıcılığı. **AYRI DEPO AÇILMADI:** varyant ürün
      aggregate'inin içinde yaşıyor ve aggregate kökü kendi çocuklarını
      yazıyor (DDD). Ayrı depo, varyantı üründen bağımsız yazılabilir
      kılardı ve "en az bir varyant" kuralı iki yerden korunmak zorunda
      kalırdı. Okuma ve yazma `ProductRepo` içinde: `writeVariants`,
      `readVariants`; ürün başına toplu okuma tek sorguda.
- [x] 6.3 `ChannelPublicationRepo` — `(varyant, kanal)` okuma/yazma,
      ürün başına tek sorguda okuma (satır başına sorgu açılmaz).
- [x] 6.4 `TransferTemplateRepo`.
- [x] 6.5 `ChannelAttributeRepo` — şema saklama ve tazeleme zamanı.
- [x] 6.6 Depo testleri (konteynerli): varyant × kanal satırlarının ayrı
      saklanması, elle yazılan değerin gidiş–dönüşte korunması, varyant
      silinince kanal satırının düşmesi, şablon adının satıcı × kanal
      başına tekil olması, ürün silinince kurulumun tamamen düşmesi.
      Beşi de gerçek PostgreSQL ile geçiyor.

## 7. Kanal adaptörleri

- [x] 7.1 Ortak kanal kuralı arayüzü: alan alan dönüşüm ve sınırlar.
      Belgelenmemiş sınır **koda yazılmaz**.
- [x] 7.2 Trendyol kuralları: barkod 40 ve yalnız `. - _`, ortadaki
      boşluğun temizlenmesi, başlık 100 (karakter bazlı kırpma),
      `productMainId` 40, liste fiyatı ≥ satış, stok 20.000, görsel 8 ve
      https.
- [x] 7.3 Hepsiburada kuralları: barkod 13 hane normalleştirme, satıcı
      kodu büyük harf ve boşluksuz, fiyatın virgüllü metne çevrilmesi,
      liste fiyatı kavramının olmaması, görsel 10 ve png/jpg.
- [x] 7.4 n11 kuralları: başlık en az 15, KDV yalnız 0/1/10/20, fiyat
      nokta ve iki hane, barkodun zorunlu olmaması ve geçersizse
      düşmesi uyarısı.
- [x] 7.5 Pazarama kuralları: `Name` 100 / `DisplayName` 250, grup kodu
      10, desi tam sayı, markanın kimlikten gelmesi.
- [x] 7.6 Kanal öznitelik şeması okuyucuları (dört kanal).
- [x] 7.7 Kanal katalog barkod sorgusu. **İKİ KANALDA UÇ YOK:**
      Hepsiburada ve n11 barkodu kataloğunda arayan belgelenmiş bir uç
      sunmuyor; istek atılmıyor, sebep notu dönüyor. Trendyol'un ucu
      ortak kataloğu değil KENDİ MAĞAZAYI kapsıyor ve her cevap bu
      kapsam notunu taşıyor. Uydurulmuş uç yazılmadı.
- [x] 7.8 Marka çözümleme: Trendyol kimlik, Pazarama kimlik, Hepsiburada
      metin, n11 öznitelik. Çözülemeyen marka gönderim öncesi uyarı
      olarak dönüyor; kayıt engellenmiyor. Tipler `application` port'una
      taşındı ve kanal kurulumu komutuna bağlandı — yazılıp çağrılmayan
      bir çözümleyici işi bitmiş saymıyor.
- [x] 7.9 Adaptör testleri (sahte sunucu): her kanal için kural
      dönüşümleri, öznitelik şeması çözümleme, katalog sorgusu.
- [x] 7.10 Testlerin koruduğunu kanıtla: Hepsiburada barkod
      normalleştirmesini kaldır, kırmızıyı gör, geri al.
- [x] 7.11 Adaptörler birbirini import etmiyor — mimari testle doğrula.

## 8. Görseller

- [x] 8.1 Yerel görsel deposu: dosya saklama, içerikten biçim doğrulama
      (uzantıya güvenilmez).
- [x] 8.2 Herkese açık adres üretimi: **ömre göre sıralı** zincir ve
      üretilen adresin doğrulanması.
- [x] 8.3 Gönderim öncesi adres doğrulama ve ölü adresi yerelden
      yeniden yükleme.
- [x] 8.4 Kanal görsel kurallarının denetimi: adet, biçim, güvenli
      bağlantı; kurala uymayan görsel sessizce atılmaz.
- [x] 8.5 Yapıştırılan adresin olduğu gibi geçmesi.
- [x] 8.6 Görsel testleri: biçim doğrulama, zincir sırası, doğrulanamayan
      adresin atlanması, hiç adres üretilemezse gönderimin hazırlanmaması.

## 9. Uygulama katmanı

- [x] 9.1 `create_product_handler` — ürün, varyantlar ve görseller tek
      işlemde. **KANAL SATIRLARI AYRI KOMUTTA:** ekrandaki iki düğmeye
      birebir karşılık geliyor. "Sadece Sisteme Ekle" yalnız bu komutu,
      "Sisteme ve Kanallara Ekle" ikisini çağırıyor. Tek komut olsaydı
      kanal kurulumu olmadan ürün açmak mümkün olmazdı — oysa o geçerli
      bir durum: kanalda zaten var olan ürünü sisteme almak.
- [x] 9.2 `update_product_handler` — varyant ve görseller baştan
      yazılıyor, grup koduna dokunulmuyor.
- [x] 9.1b `save_channel_setup_handler` — hedefler, kanal değerleri ve
      öznitelikler. Türetilmiş değerler kanal adaptöründen hesaplanıyor;
      ekran yalnız elle yazılanları gönderiyor.
- [x] 9.3 `get_product_handler` varyant ve görselleri dönüyor;
      `get_channel_setup_handler` kanal kurulumunu ayrı dönüyor (ürün
      listesi yüz satır olabiliyor, her satıra kanal kurulumu eklemek
      listeyi binlerce satıra çevirirdi).
- [x] 9.4 `list_channel_attributes_handler` — kanal + kategori için
      öznitelik şeması.
- [x] 9.5 `check_barcode_in_catalogs_handler` — dört kanalda barkod
      sorgusu, tek turda.
- [x] 9.6 `upsert_transfer_template_handler` ve
      `list_transfer_templates_handler`.
- [x] 9.7 `upload_product_image_handler`.
- [x] 9.8 Uygulama testleri: her handler için kabul ve ret yolları.

## 10. API

- [x] 10.1 Ürün uçları: oluştur, güncelle, oku, listele (varyantlarla).
- [x] 10.2 Kanal öznitelik ucu.
- [x] 10.3 Barkod katalog sorgusu ucu.
- [x] 10.4 Aktarım şablonu uçları.
- [x] 10.5 Görsel yükleme ucu.
- [x] 10.6 `openapi.yaml` güncellenir; uyum testi geçer.
- [x] 10.7 Bekçi tablosu denetlendi (ADR-0038). **YENİ SATIR GEREKMİYOR:**
      bütün yeni uçlar `/catalog` öneki altında kayıtlı ve o önek zaten
      `PanelCatalog` izniyle korunuyor. Yeni bir ÖNEK açılsaydı satır
      gerekirdi. Tablodaki yoruma bu uçlar yazıldı ki sonraki okuyan
      kapsamı görsün.

## 11. Masaüstü — Ürün Ekle sayfası

- [x] 11.1 Sayfa iskeleti: Genel Bilgiler · Ürün Kalemleri · Varyantlar ·
      Kanallar · alt eksik satırı ve iki düğme.
- [x] 11.2 Genel Bilgiler: başlık, kategori (sistem ağacından), marka,
      etiketler, açıklama, görseller. Beşi de zorunlu.
- [x] 11.3 Ürün sahibi alanı.
- [x] 11.4 Ürün Kalemleri: var olan `BAĞLI KALEMLER` kartı yeniden
      adlandırılır, `+ Yeni Kalem Ekle` kısa yolu ve yönlendirme yazısı
      eklenir.
- [x] 11.5 Varyantlar: varyant kutusu, etiket, kodlar, fiyatlar, stok,
      KDV. `+ Özellik Ekle` YOK.
- [x] 11.6 `Ekle` düğmesi kanal satırlarını açar; her satır kendi
      kanalının rengini taşır.
- [x] 11.7 Kanal satırında `Düzenle` / `Tamam`; elle yazılan alan
      işaretlenir.
- [x] 11.8 Kanallar bölümü: liste veriden gelir, ürün yükleme desteği
      olmayan kanal sebebiyle görünür.
- [x] 11.9 Kanal kutusu: kategori (değiştirilebilir), zorunlu alanlar
      üstte, opsiyonel bölüm kapalı ve sayısı başlıkta.
- [x] 11.10 Varyant yapan öznitelik varyant başına satır olarak çizilir.
- [x] 11.11 Satıcı seçimi ve seçilen her satıcının altında şablon seçimi.
      Şablonu olmayan satıcı uyarılır.
- [x] 11.12 Barkod yanındaki ⓘ: katalog sorgusu sonucu ve son ek uyarısı.
- [x] 11.13 Alt satırda eksikler tek satırda toplanır; düğmeler eksik
      varken pasif ve sebebini söyler.
- [x] 11.14 Ekran testleri: zorunlu alan eksikliği, kanal satırı üretimi,
      elle yazılanın korunması, varyant başına öznitelik sayısı, opsiyonel
      bölümün kapalı gelmesi, şablonsuz satıcı uyarısı.
- [x] 11.15 Ekran kalitesi testleri: düğme yazısı kırpılmıyor, hiçbir
      kolon tablonun %40'ını geçmiyor, kanal renkleri veriden geliyor,
      hover'da yazı okunur kalıyor.
- [x] 11.16 Testlerin koruduğunu kanıtla: bir ayrımı boz, kırmızıyı gör,
      geri al.
- [x] 11.17 **Gözle doğrula:** sayfa offscreen yakalanıp incelenir.
      "Derlendi, test geçti" yeterli değil.

## 12. Masaüstü — Aktarım Şablonları

- [x] 12.1 Menüye `Aktarım Şablonları` bölümü; alt satırlar **veriden**
      gelir.
- [x] 12.2 Şablon listesi: şablon adı, satıcı ve kanala özel kolonlar.
- [x] 12.3 Şablon ekleme/güncelleme formu; alanlar kanaldan gelir.
- [x] 12.4 Satıcı seçilince depo adresleri gelir; liste saklanır
      (bir kanalda bu uç saatte bir istekle sınırlı).
- [x] 12.5 Ekran testleri: kanala göre farklı alanlar, satıcısız kayıt
      reddi, adres listesinin satıcıdan sonra gelmesi.
- [x] 12.6 **Gözle doğrula.**

## 14. Kalem bağı varyanta iniyor (ADR-0049)

Karar 2026-12-14'te alındı. Kalem bağı ürün düzeyinden varyant düzeyine
iner, varyant serbest metin bir etiket taşır, varyantın stoğu bağlı
kalemlerden hesaplanır ve yazılmaz.

**Taşınacak veri yok:** karar alındığında veritabanında sıfır ürün ve
sıfır kalem bağı vardı.

### Veritabanı

- [x] 14.1 Göç: `catalog.product_variants` tablosuna `label` kolonu
      (`varchar not null default ''`).
- [x] 14.2 Göç: `catalog.product_items` tablosunda `product_id` yerine
      `variant_id`; yabancı anahtar `catalog.product_variants(id)` ve
      varyant silinince bağ da silinir. Tekillik kısıtı
      `(variant_id, item_id)` olur.

### Domain

- [x] 14.3 `ProductVariant` tipine `Label` alanı; etiketin hiçbir
      pazaryerine gitmediği dosya notunda yazılı.
- [x] 14.4 Kalem bağı `Product`'tan `ProductVariant`'a taşınır; "ürün en
      az bir kaleme bağlanır" kuralı "varyant en az bir kaleme bağlanır"
      olur ve hata metni buna göre değişir.
- [x] 14.5 ADR-0043 §3'ü doğrulayan domain testleri yeni kurala göre
      yazılır; eskileri silinmez, yeniden yazılır.

### Uygulama ve depo

- [x] 14.6 `ProductVariantInput` tipine `label` ve `items` alanları;
      `CreateProductRequest` içindeki ürün düzeyi `items` dizisi kalkar.
- [x] 14.7 `UpdateProductRequest` aynı biçimi alır; varyant silinince
      kalem bağları da silinir.
- [x] 14.8 `ProductRepository` varyant bağlarını yazar ve okur; ürün
      listesi ekranının "bağlı kalem" kolonu varyant bağlarının
      birleşiminden hesaplanır.
- [x] 14.9 Kalem silme engeli varyant bağına bakar; hata metni hangi
      ürünün hangi varyantının engellediğini yazar.
- [x] 14.10 Varyant stoğu bağlı kalemlerin defterinden hesaplanıp
      yanıtta döner; kalemin kendi reçetesi varsa düşüm oradan devam
      eder.

### Masaüstü

- [x] 14.11 "Ürün Kalemleri" bölümü ürün genel bilgilerinden kalkar,
      her varyant kutusunun içine girer: kalem seçimi ve adet.
- [x] 14.12 Varyant "Etiket" kutusu isteğe girer ve kayıttan geri
      okunur. Boşken ekran sırayı yazar ("Varyant 2").
- [x] 14.13 "Gerçek Stok" kutusu SALT OKUNUR olur: sunucunun hesapladığı
      sayıyı gösterir, hangi kalemlerden geldiğini ipucunda yazar.
      Pazaryerine giden sayı budur.
- [x] 14.14 "Kayıt için eksik" satırı yeni kurala göre: kalem bağı
      olmayan varyant adıyla söylenir.

### Doğrulama

- [x] 14.15 Ekran testi: iki varyant iki ayrı kaleme bağlanıyor ve
      istekte her varyant kendi kalemini taşıyor.
- [x] 14.16 Ekran testi: etiket yazılıp kaydediliyor ve geri okunuyor.
- [ ] 14.17 Uçtan uca: iki varyantlı ürün kaydediliyor, her varyantın
      stoğu kendi kaleminden okunuyor ve iki sayı birbirinden farklı.
- [ ] 14.18 `docs/03-development-stages/06-urun-yonetimi/` altına
      tarihli bölüm.

## 15. Stok elle girilir, öznitelikler varyanta göre gruplanır

Karar 2026-12-14 akşamı alındı: [ADR-0050](../../../docs/02-architecture/adr/tr/0050-varyant-stogu-elle-girilir.md).

- [x] 15.1 Göç 028: `catalog.product_variants` tablosuna `stock`
      kolonu (boş olabilir).
- [x] 15.2 `ProductVariant.Stock` alanı; eksi değer reddediliyor.
      İstekte `stock`, yanıtta `stock` (girilen) ve `item_stock`
      (kalem defterinden hesaplanan) AYRI alanlar.
- [x] 15.3 Ürün formundaki "Gerçek Stok" kutusu yazılabilir oldu;
      hesaplanan sayı kutunun altında ayrı satırda duruyor.
- [x] 15.4 Varyantın kalem bölümünün üstüne ince ayırıcı çizgi,
      başlığı büyütüldü.
- [x] 15.5 Pazaryeri zorunlu/opsiyonel alanları ORTAK ve VARYANT
      BAŞINA diye gruplanıyor: ortak alanlar üstte, altında her
      varyant kendi başlığıyla ("Varyant 1", "Varyant 2"). Alanın
      altındaki küçük "varyant N" yazısı kalktı.
- [x] 15.6 Ekran testi: ortak öznitelik bir kez, varyant ekseni her
      varyant için ayrı soruluyor ve her varyantın kendi başlığı var.
- [ ] 15.7 **Sipariş düşümü** (ADR-0050 §3): sipariş geldiğinde
      varyantın stoğu, bağlı kalemlerin defteri ve o kalemlerin
      reçeteleri TEK İŞTE düşecek. Bugün stok yalnız giriliyor ve
      pazaryerine gönderiliyor; düşüm yazılmadı.

## 16. Varyant kimliği korunuyor (ADR-0052)

- [x] 16.1 Depo `Update` varyantları silip yeniden yazmıyor; listede
      olmayanı siliyor, kalanın sırasını öteleyip kimliğiyle yazıyor.
- [x] 16.2 Kimlik istekten ya da barkoddan bulunuyor; ikisi de yoksa
      yeni üretiliyor.
- [x] 16.3 Bilinmeyen varyant sırasına kanal değeri yazılmak
      istendiğinde istek reddediliyor.
- [x] 16.4 Masaüstü varyant kimliğini kayıttan okuyup geri gönderiyor.
- [x] 16.5 Uçtan uca testler: güncelleme kanal satırlarını koruyor,
      çıkarılan varyantın satırı düşüyor.

## 17. Ürün gönderimi (ADR-0053)

Tasarım 2026-12-14'te yazıldı. Bugün gönderen kod yok.

### Veritabanı

- [ ] 17.1 Göç: `catalog.product_dispatches` — ürün, kanal, hedef
      satıcı, durum, takip anahtarı, deneme sayısı, son hata, zaman
      damgaları. Tekillik: (ürün, kanal, hedef satıcı).
- [ ] 17.2 Göç: `channel_publications` satırına pazaryerindeki ürün
      kimliği ve son hata alanları.

### Port ve adaptörler

- [ ] 17.3 `ChannelProductPublisher` port'u: gövdeyi kur + gönder,
      takip anahtarını dön.
- [ ] 17.4 `ChannelDispatchResult` port'u: takip anahtarını sor,
      varyant başına sonuç dön (açıldı / reddedildi + pazaryerinin
      kendi hata metni).
- [ ] 17.5 Trendyol: `createProducts` / `updateProducts`,
      `getBatchRequestResult`. Varyantlar tek istekte, ortak
      `productMainId` ile.
- [ ] 17.6 Hepsiburada: `products/import` (form-data JSON dosyası),
      `trackingId` takibi. Aynı `VaryantGroupID`.
- [ ] 17.7 n11: `tasks/product-create` / `product-update`,
      `task-details/page-query`. Aynı `productMainId`.
- [ ] 17.8 Pazarama: `product/create`, sonuç sorgusu.

### Uygulama

- [ ] 17.9 Kayıt ile gönderim işi AYNI İŞLEMDE yazılıyor (ADR-0014).
- [ ] 17.10 Gönderici arka plan işi: bekleyen işi alır, adaptöre
      gövdeyi kurdurur, gönderir, takip anahtarını yazar.
- [ ] 17.11 Sonuç soran arka plan işi: anahtarı sorar, varyant başına
      yayına işler; pazaryerinin hata metni olduğu gibi saklanır.
- [ ] 17.12 İkinci gönderim açmıyor, güncelliyor: karar yayın
      kaydındaki pazaryeri kimliğine bakıyor.
- [ ] 17.13 Eksik zorunlu alanı olan hedef için iş hiç açılmıyor;
      eksik kayıt anında söyleniyor.
- [ ] 17.14 Yeniden deneme ve devre kesici: ağ ve kimlik hatasında
      üstel geri çekilme, kalıcı redde deneme yok.

### Masaüstü

- [ ] 17.15 Ürün formunda gönderim durumu: hedef başına satır —
      bekliyor / gönderildi / açıldı / reddedildi.
- [ ] 17.16 Reddedilen hedefin sebebi satırında, pazaryerinin kendi
      metniyle.

### Doğrulama

- [ ] 17.17 Uçtan uca: iki varyantlı ürün iki kanala gönderiliyor,
      sahte pazaryeri sunucusu takip anahtarı dönüyor, sonuç yayına
      işleniyor.
- [ ] 17.18 Uçtan uca: ikinci gönderim güncelleme ucuna gidiyor.
- [ ] 17.19 Canlı doğrulama: gerçek bağlantıyla bir test ürünü
      açılıyor ve pazaryeri panelinde görülüyor.

## 13. Uçtan uca ve kayıt

- [x] 13.1 Uçtan uca: ürün açılır, üç varyant eklenir, iki kanal seçilir,
      kanal satırları üretilir, biri elle değiştirilir, kayıt okunur ve
      değerler korunmuş görünür.
- [x] 13.2 Uçtan uca: ortak değer değişince türetilmiş yenilenir, elle
      yazılan korunur.
- [x] 13.3 Uçtan uca: görsel yüklenir, adres üretilir, ölü adres
      yenilenir.
- [ ] 13.4 Canlı doğrulama: dört kanalın öznitelik şeması gerçek
      bağlantıyla çekilir, sayıları yazılır.
- [ ] 13.5 Tam Go takımı (`-p 1 -timeout 25m`) ve ekran testleri temiz.
- [x] 13.6 `docs/03-development-stages/06-urun-yonetimi/` altına tarihli
      bölüm.
- [x] 13.7 **Tasarım denetimi.** İş bittikten sonra bütün yeni ekranlar
      tek tek açılıp şu listeye karşı denetlenir. Uymayan her madde
      düzeltilir, sonra yeniden bakılır:

      - düğme yazıları tam görünüyor, kırpılmamış
      - hiçbir düğme ya da alan kaymış değil, hizalar tutuyor
      - tablo kolonlarından biri çok uzun biri çok kısa değil
      - iç içe tablo yok, kutu içinde kutu yok
      - bilgi taşımayan arka plan rengi yok
      - boş alanlar orantılı; blok ekranın ortasında asılı kalmıyor
      - kanal renkleri birbirinden ayrışıyor ve veriden geliyor
      - üzerine gelince yazı okunur kalıyor
      - zorunlu alanlar üstte, opsiyoneller kapalı
      - boş liste yazıyla söyleniyor, pasif düğme sebebini yazıyor

      Denetim **ekran görüntüsüyle** yapılır; derleme ve test çıktısı
      yeterli sayılmaz.
