# Tasks

Sıra bağımlılığa göre: önce yanlış belgeler düzeltilir (kod onlardan
yazılacak), sonra şema, sonra domain, sonra adaptörler, sonra arka plan
işleri, en son ekran.

## 1. Belge düzeltmeleri

Bunlar ilk iş. Kod bu belgelerden yazılacak ve ikisi bugün yanlış.

- [x] 1.1 `docs/04-api/api_dokumantasyonlari/trendyol/` içindeki ürün
      gönderim adresi **V2**'ye güncellenir
      (`POST .../sellers/{sellerId}/v2/products`). V1'in 15 Ekim 2026'da
      kullanımdan kaldırıldığı not düşülür.
- [x] 1.2 `docs/04-api/api_dokumantasyonlari/pazaryeri_statu_islemleri.md`
      Pazarama bölümü düzeltilir: ürün ekleme sonucu `getProductBatchResult`
      ile sorulur, `lake-projections` yalnız fiyat/stok ve aç-kapat
      içindir.
- [x] 1.3 Aynı belgeye dört pazaryerinin **gönderim → satışa çıkış**
      tablosu eklenir: gönderim ucu, takip anahtarı, sonuç ucu, anahtar
      ömrü, azami kalem, üç durumun alan adları.
- [x] 1.4 Yeni ADR: ADR-0053'ün bağlam tablosundaki Trendyol ve Pazarama
      satırlarının düştüğü, 7. maddenin ("ikinci gönderim günceller")
      evrensel olmadığı yazılır. Eski ADR'nin gövdesine dokunulmaz.

## 2. Veritabanı

- [x] 2.1 Göç: gönderim işleri tablosu — ürün, kanal, hedef satıcı, durum,
      takip anahtarı, anahtar alınma zamanı, deneme sayısı, son hata, zaman
      damgaları. Tekillik: (ürün, kanal, hedef satıcı).
- [x] 2.2 Göç: `channel_publications` tekillik anahtarına hedef satıcı
      eklenir; satıra pazaryeri kimliği, ham statü, ham statü okunma
      zamanı ve son hata metni alanları eklenir.
- [x] 2.3 Göç testi: iki satıcının aynı varyant × kanal için ayrı satır
      tutabildiği doğrulanır.

## 3. Domain

- [x] 3.1 `ProductDispatch` tipi ve durum geçişleri; dosya başlığı
      (ROL/KALIP) yazılır.
- [x] 3.2 Geçiş kuralları: hangi durumdan hangisine geçilebilir, geçersiz
      geçiş reddedilir.
- [x] 3.3 `ChannelListing` tipine pazaryeri kimliği, ham statü ve son hata
      alanları; satıcı anahtarı.
- [x] 3.4 Domain testi: geçersiz durum geçişi reddediliyor.
- [x] 3.5 Domain testi: aynı varyant × kanal için iki satıcının ilanı
      birbirini ezmiyor.

## 4. Port'lar

- [x] 4.1 `ChannelProductPublisher` port'u: ürünü ve varyantlarını alıp
      gönderir, takip anahtarı döner. Dosya başlığı yazılır.
- [x] 4.2 `ChannelDispatchResult` port'u: takip anahtarını sorar, kalem
      başına sonuç döner (barkod, başarılı mı, **ham hata metinleri**).
- [x] 4.3 `ChannelListingState` port'u: ürünü kendi kodumuzla sorar, ilanın
      pazaryerindeki kimliğini ve **ham statüsünü** döner.
- [x] 4.4 `ChannelListingActions` port'u: verilen ham statüde hangi
      işlemlere izin verildiğini **veri olarak** döner.
- [x] 4.5 Port testleri: sahte adaptörle dört port'un sözleşmesi.

## 5. Kanal adaptörleri

Her adaptörde dört yetenek: gönder, sonucu sor, durumu sor, izin matrisi.
Doğrulanamayan alanlar ham JSON olarak saklanır, tipe bağlanmaz.

- [x] 5.1 Trendyol gönderim: `POST .../v2/products`, 1000 kalem sınırı,
      `User-Agent` başlığı zorunlu.
- [x] 5.2 Trendyol sonuç: `GET .../products/batch-requests/{id}`;
      `status` (`IN_PROGRESS`/`COMPLETED`), `items[].status`,
      `items[].failureReasons[]`. `requestItem` ham tutulur.
- [x] 5.3 Trendyol durum: `product/{barcode}` ve `approved`/`unapproved`;
      `rejectReasonDetails[]` ham saklanır.
- [x] 5.4 Trendyol izin matrisi (statü belgesindeki tablodan).
- [x] 5.5 Hepsiburada gönderim: `products/import` form-data, JSON dosyası.
- [x] 5.6 Hepsiburada sonuç: `trackingId` sorgusu; `importStatus`,
      `importMessages[]`, `validationResults[]`, `taskDetails` ham tutulur.
      **İki aday yol var; yapılandırmadan seçilebilir yazılır.**
- [x] 5.7 Hepsiburada durum: `products-by-merchant-and-status`;
      `productStatus` ham saklanır.
- [x] 5.8 Hepsiburada izin matrisi.
- [x] 5.9 n11 gönderim: `tasks/product-create`, 1000 kalem.
- [x] 5.10 n11 sonuç: `task-details/page-query`; üst `status` ile kalem
      `status` ayrı okunur, **iki ayrı `reasons` dizisi birleştirilir**,
      tarih biçimi `dd-MM-yyyy HH:mm:ss`.
- [x] 5.11 n11 durum: `product-query?stockCode=`; yanıttaki alan adı
      `status` (istekteki `productStatus` değil). `rejectInfo` ham JSON.
- [x] 5.12 n11 izin matrisi.
- [x] 5.13 Pazarama gönderim: `product/create`, 500 kalem, istekler arası
      10 saniye. **Tek ürün gönderiminde sıfır GUID dönebiliyor; sonuç o
      zaman doğrudan ilk cevaptan okunur.**
- [x] 5.14 Pazarama sonuç: `getProductBatchResult`;
      `failedProducts[].errorReason` ham saklanır, aynı barkod için birden
      çok satır olabilir.
- [x] 5.15 Pazarama durum: `approved`/`unapproved` listeleri; `state` ve
      `stateDescription` ham saklanır.
- [x] 5.16 Pazarama izin matrisi.
- [x] 5.17 Adaptör testleri: dört kanal için sahte sunucuya karşı gönderim
      ve sonuç okuma.
- [x] 5.18 Adaptör testi: bilinmeyen statü/enum değeri hata vermiyor,
      güvenli tarafa düşüyor.

## 6. Uygulama katmanı

- [x] 6.1 Kayıt ile gönderim işi **aynı işlemde** yazılır (outbox).
- [x] 6.2 Eksik zorunlu alanı olan hedef için iş açılmaz; eksik kullanıcıya
      kayıt anında söylenir.
- [x] 6.3 Gönderim öncesi **var olan ilan sorgusu**: ilan varsa bağlanılır,
      açılmaz. Sorgulanamazsa gönderim yapılmaz.
- [x] 6.4 Gönderici arka plan işi: bekleyen işi alır, adaptöre gövdeyi
      kurdurur, gönderir, takip anahtarını yazar.
- [x] 6.5 Sonuç okuyan iş: anahtarla sorar, kalem sonuçlarını ilana işler.
      Anahtar penceresi dolunca iş hata sayılmaz.
- [x] 6.6 Mutabakat işi: ürünü kendi kodumuzla sorar, ham statüyü yazar.
      Aralık ilanın yaşına göre seyrekleşir.
- [x] 6.7 Yeniden deneme: geçici hatada artan aralık, kalıcı rette deneme
      yok. Hız sınırı kanal bazında, kuyruk satıcı bazında.
- [x] 6.8 Sorgu: bir ürünün ilanları satıcıya göre gruplanmış döner.
- [x] 6.9 Sorgu: bağlanmamış ilanlar listesi.
- [x] 6.10 Komut: bağlanmamış bir ilanı elle varyanta bağlama.
- [x] 6.11 Uygulama testleri: 6.1–6.3 için sahte adaptörle.
- [x] 6.12 Uygulama testi: iş "tamamlandı" ama kalemler başarısız senaryosu.
- [x] 6.13 Uygulama testi: takip anahtarı geçersizleşince mutabakata
      devredilmesi.

## 7. API

- [x] 7.1 Uç: ürünün ilanlarını satıcıya göre gruplanmış ver.
- [x] 7.2 Uç: bağlanmamış ilanları listele.
- [x] 7.3 Uç: ilanı varyanta bağla.
- [x] 7.4 Uç: ürünün gönderim durumlarını ver.
- [x] 7.5 `cmd/server/main.go` içindeki `guards` tablosuna yeni önek
      satırı (ADR-0038).
- [x] 7.6 OpenAPI uyum testi.

## 8. Masaüstü

Yalnız görüntüleme. Güncelleme işlemleri bu change'in dışında.

- [x] 8.1 Ana ürünler ekranında ürüne tıklanınca açılan ilan bölümü:
      satıcı başlığı, altında pazaryeri satırları.
- [x] 8.2 Satır kolonları: pazaryeri, ilan başlığı (pazaryerinden),
      pazaryerindeki kod, stok, fiyat, **ham pazaryeri durumu**.
- [x] 8.3 İşlem düğmeleri izin matrisinden çiziliyor; izin verilmeyen
      kapalı ve sebebi yazılı. Ekranda pazaryeri adına bakan koşul yok.
- [x] 8.4 Ürün formunda gönderim durumu: hedef başına satır.
- [x] 8.5 Reddedilen hedefin sebebi pazaryerinin kendi metniyle.
- [x] 8.6 Bağlanmamış ilanlar listesi ve "ana ürüne bağla" akışı.
- [x] 8.7 Ekran testi: iki satıcının ilanları ayrı başlık altında.
- [x] 8.8 Ekran testi: izin verilmeyen işlemin düğmesi kapalı ve sebebi
      okunuyor; ekranda kanal adı geçen koşul yok.
- [x] 8.9 Ekran testi: ham statü metni olduğu gibi yazılıyor.

## 9. Uçtan uca ve kapanış

- [x] 9.1 Uçtan uca: iki varyantlı ürün iki kanala gönderiliyor, sahte
      pazaryeri takip anahtarı dönüyor, sonuç ilana işleniyor.
- [x] 9.2 Uçtan uca: var olan ilan bulunuyor, ikinci ilan açılmıyor.
- [x] 9.3 Uçtan uca: ürün güncellenince ilan bağı korunuyor.
- [x] 9.4 Tam Go takımı (`-p 1 -timeout 40m`) ve ekran testleri temiz.
- [ ] 9.5 **Canlı doğrulama.** Test hesabıyla tek ürün gönderilip
      design.md'deki altı açık soru cevaplanır ve belgelere yazılır:
      Hepsiburada sonuç yolu, Trendyol `attributes` adlandırması, aynı
      barkod ikinci gönderim, n11 `rejectInfo`, Pazarama ret sebebi alanı,
      Hepsiburada `MATCHED` ilanın satışa çıkışı.
- [x] 9.6 `docs/03-development-stages/` altına tarihli bölüm.
- [ ] 9.7 **Tasarım denetimi.** Yeni ekranlar ekran görüntüsüyle denetlenir:
      düğme yazıları kırpılmamış, hizalar tutuyor, kolonlar orantılı,
      boş liste yazıyla söyleniyor, pasif düğme sebebini yazıyor, ham statü
      okunur renkte.

## 10. Listeleme context'inin ayrılması

ADR-0041 ilanı `Listeleme`'ye veriyor: *"ilan `Listeleme`'nin işi"*, *"fiyat,
kanal, ilan durumu `Listeleme`'de"*. Change 19 ve 20 bu işi Katalog'un içine
yazdı; ADR'ye aykırı. Kod port'lardan geçtiği için sınır temiz, taşınıyor.

**Katalog'da kalan:** ürünün bizdeki varoluşu (başlık, varyant, barkod, kalem
bağı), stok, üretim, kategori ağacı ve eşleştirme (ADR-0044/0045 onu bilerek
Katalog'a koydu).

**Listeleme'ye giden:** ürünün pazaryerine gönderilmesi ve orada yaşaması.

- [x] 10.1 ADR: Listeleme context'inin açılması, sınırı ve Katalog ile
      ilişkisi. ADR-0041'in hangi maddesinin yürürlükte kaldığı yazılır.
- [x] 10.2 `modules/listing/` ağacı: `module.go`, `migrations/`,
      `internal/{api,application,domain,infrastructure}`. Dosya başlıkları
      (ROL/KALIP) yazılır.
- [x] 10.3 Göç: `listing` şeması ve yedi tablo
      (`channel_publications`, `channel_targets`, `channel_attribute_values`,
      `transfer_templates`, `channel_category_attributes`,
      `channel_attribute_options`, `product_dispatches`).
      **Var olan veri taşınıyor, silinmiyor.**
- [x] 10.4 Domain: `ChannelPublication`, `ChannelTarget`,
      `ChannelAttributeValue`, `TransferTemplate`, `ProductDispatch`,
      kanal alan değerleri ve kuralları Listeleme'nin domain'ine geçer.
- [x] 10.5 Katalog dışa açık yüzüne `ProductForListing`: ilan için gereken
      ürün tarifi (varyantlar ve ÇÖZÜLMÜŞ görsel adresleri).
      **Görsel Katalog'un verisi**; Listeleme onun dosyasına dokunmuyor.
- [x] 10.6 Listeleme'de gateway: Katalog'u ve Hesap Bağlantıları'nı dışa
      açık yüzlerinden okur (ADR-0012, ADR-0016). İki modül birbirinin
      `internal/`'ını görmüyor.
- [x] 10.7 Application: kanal kurulumu, gönderim, sonuç, mutabakat, ilan
      sorguları ve şablon use case'leri taşınır (ADR-0040 command/query).
- [x] 10.8 Infrastructure: `channel/` adaptörleri ve dört depo taşınır.
- [x] 10.9 API: `/listings`, kanal kurulumu, şablon ve kanal kuralı uçları
      Listeleme'nin rota tablosuna geçer. `guards` tablosuna yeni önek
      satırı (ADR-0038).
- [x] 10.10 `main.go`: Listeleme modülü kurulur, üç arka plan turu oraya
      bağlanır. Katalog'dan gönderim kodu kalmaz.
- [x] 10.11 Masaüstü: uç adresleri değişirse `apiclient` güncellenir.
- [x] 10.12 `modules/arch_test.go` temiz: iki modül birbirinin
      `internal/`'ını import etmiyor.
- [x] 10.13 Tam Go takımı ve ekran testleri temiz.
- [x] 10.14 Belge: context haritası ve sözlük Listeleme'nin kod karşılığıyla
      güncellenir.


## 11. Bağlanmamış ilanlar — eksik kalan halka

`listing.channel_publications` satırı `variant_id`'yi NOT NULL ve
`catalog.product_variants`'a yabancı anahtarla taşıyor. Yani
**pazaryerinde olup bizde karşılığı olmayan bir ilan bu tabloda
saklanamıyor.**

6.9, 6.10 ve 8.6 bu verinin TÜKETİCİSİNİ yazdı (sorgu, elle bağlama
komutu, uç, ekran) ama ÜRETİCİSİ yok: pazaryerinden ilan çekip kaydeden
hiçbir kod yolu bulunmuyor. Mutabakat döngüsü yalnız bizde zaten olan
satırları tazeliyor.

- [ ] 11.1 **Karar:** bağlanmamış ilan nerede duracak. İki seçenek:
      (a) ayrı tablo — ilanın varyantı ve ürünü yok, `channel_publications`
      ile aynı şey değil; (b) `variant_id` ve `product_id` nullable olsun —
      tek tablo iki anlama gelir. ADR gerekiyor.
- [x] 11.2 Pazaryerinden ilan çekme: her kanalın "mağazamdaki bütün
      ürünler" ucu sayfalanarak okunur, bizde karşılığı olmayanlar
      kaydedilir. Dört kanalın ucu farklı; sayfalama ve hız sınırı
      kanal başına.
- [ ] 11.3 Otomatik eşleşme denemesi: barkod ya da satıcı kodu bizdeki
      bir varyantla birebir tutuyorsa bağ kendiliğinden kurulur; kalanlar
      elle bağlanmak üzere listede bekler.
- [ ] 11.4 6.9, 6.10 ve 8.6 gerçek veriyle yeniden sınanır.


## 12. Hepsiburada gönderimi iki fazlı

Hepsiburada kargo firmasını, adres etiketini ve kargoya veriliş süresini
**ürün yükleme gövdesinde istemiyor**; ayrı bir listeleme çağrısında
alıyor. Bugün ürün açılıyor ama kargo, adres ve termin **hiç
ayarlanmıyor** — şablonda duruyorlar, hiçbir uca gitmiyorlar.

- [ ] 12.1 Belgeden doğrula: ikinci fazın ucu hangisi
      (`inventory-uploads` adayı), hangi alanları istiyor, ürün hangi
      statüye geldiğinde kabul ediyor.
- [ ] 12.2 Gönderim akışı iki fazlı olur: `import` → takip anahtarı →
      ürün statüsü → ikinci faz. İkinci faz AYRI bir iş olarak kuyruğa
      yazılır; birinci fazın sonucunu beklemek zorunda.
- [ ] 12.3 İkinci faz başarısız olursa ürün açık kalmış olacak: durum
      ekranda "ilan doğdu ama kargo ayarlanmadı" diye ayrı görünür.
- [ ] 12.4 Test: ikinci faz sahte sunucuya karşı; birinci faz
      sonuçlanmadan ikinci fazın başlamadığı doğrulanır.

## 13. Ana Ürünler ekranı ve ürün detayı

Tasarım: **`ana-urunler-ekrani.md`** (bu klasörde, geçici belge — ekran
bitince silinecek). Aşağıdaki görevler o belgeye dayanıyor; belirsizlik
olursa oraya bakılır.

### 13.1 · Backend — eksik uçlar

- [x] 13.1 İlan başlığı saklanıyor: pazaryerinin KENDİ başlığı okunup
      ilan satırına yazılır. Mutabakat döngüsü zaten ilanı soruyor;
      başlık oradan gelir.
- [ ] 13.2 Stok ve fiyat güncelleme uçları, dört kanal için. Her kanalın
      kendi ucu ve kendi sınırı var (Trendyol `price-and-inventory`,
      n11 `price-stock-update`, Pazarama `updatePrice-v2`/`updateStock-v2`,
      Hepsiburada listeleme yüklemesi).
- [ ] 13.3 İlan işlemleri: arşivle, satıştan çek, satışa aç, sil.
      Hangi statüde hangisinin açık olduğu İZİN MATRİSİNDEN okunur;
      matris kapalı diyorsa uç hiç çağrılmaz.
- [ ] 13.4 Toplu güncelleme komutu: verilen değer seçili ilanlara ve
      ilgili varyantın stoğuna yazılır. Seçilmeyen hiç dokunulmaz.
- [x] 13.5 Ürün listesi yanıtına ilan sayısı ve durum özeti eklenir
      (kaç satışta, kaç onayda, kaç reddedildi).
- [ ] 13.6 Stok eşiği uyarısı ve stok sıfırlanınca bütün pazaryerlerinde
      sıfırlama.

### 13.2 · Masaüstü — Ana Ürünler

- [x] 13.7 Satır: görsel · ürün · kategori · stok · fiyat · ilan sayısı ·
      işlemler. Ürün adının solundaki ok satırı açıyor.
- [x] 13.8 Tek varyantlı üründe varyant başlığı YOK; ürün satırında stok
      ve fiyat kutusu dolu gelir (dükkandaki gerçek stok).
- [x] 13.9 Çok varyantlı üründe stok/fiyat varyant seviyesine iner; ürün
      satırında kutu ve Toplu Güncelle yok. Her varyantın kendi kutusu,
      tik sayacı ve Toplu Güncelle'si var.
- [x] 13.10 Katlanma: satıcı ve varyant katlanır, pazaryeri satırları
      katlanmaz.
- [x] 13.11 Alt tablo kolonları: tik · satıcı · pazaryeri · ilan başlığı
      (API) · SKU · stok · fiyat · HAM pazaryeri durumu · işlemler.
- [ ] 13.12 Satırdaki Güncelle yalnız o ilanı, Toplu Güncelle yalnız
      tiklileri yazar.
- [ ] 13.13 **EZME YASAĞI:** bir alanı güncellemek dokunulmayan alanı
      değiştirmiyor; sunucudan dönen cevapta yazılmayan alan eski
      değeriyle geliyor, sıfır ya da boş değil.
- [x] 13.14 İşlemler menüsü izin matrisinden çiziliyor; onay sürecindeki
      ilanda kutular ve Güncelle soluk.
- [x] 13.15 Varyant adı kullanıcının etiketinden; etiket boşsa
      "Varyant N".
- [x] 13.16 "Detaya Git" ana ürüne girer, varyanta değil.
- [x] 13.17 Ekran testleri: tek varyantlı ve çok varyantlı yerleşim,
      tik kuralı, ezme yasağı, izin matrisinden çizilen menü.

### 13.4 · Ürün detayı — ilan sözleşmesi

Masaüstü ekranı bu altı alandan ÇİZİLİYOR. Ekranda pazaryeri adına
bakan tek bir koşul yok (ADR-0054 §3); sunucu ne dönerse ekran onu
gösteriyor. Alanlar `ChannelListingView` üzerine ekleniyor.

- [x] 13.19 `status_group` — üst kova: `aktif` · `onay` · `pasif`.
      Pazaryerinin onlarca ham statüsü bu üçe indiriliyor.
- [x] 13.20 `status_detail` — alt durum: `onay_bekliyor` ·
      `revize_gerekli` · `tukendi` · `fiyat_gerekli` · `kilitli` ·
      `arsivde` · `satisa_kapali`. Trendyol panelindeki kırılımın
      karşılığı.
- [x] 13.21 `status_reason` — satışa durdurulma / ret sebebi.
      PAZARYERİNİN KENDİ METNİ, çevrilmiyor (ADR-0054 §1).
- [x] 13.22 `editable_fields` — o durumda değiştirilebilen alanlar:
      `title` · `description` · `images` · `category` · `brand` ·
      `attributes` · `list_price` · `sale_price` · `stock` ·
      `vat_rate`.
- [x] 13.23 `allowed_actions` / `blocked_actions` — var olan iki alan,
      statü geçişlerini de kapsayacak şekilde genişletiliyor:
      `satisa_ac` · `satistan_cek` · `arsivle` · `arsivden_cik` ·
      `revize`.
- [x] 13.24 Eşleme tablosu dört kanalın `*_rules.go` dosyasına
      yazılıyor. Kaynağı `docs/04-api/api_dokumantasyonlari/
      pazaryeri_statu_islemleri.md`; o belgede DOĞRULANMADI diye
      işaretli satır koda girmiyor.
- [x] 13.25 **Tükenen + fiyatı girilmesi gereken kesişimi:** ikisi
      birden olan ilan tek bir alt duruma düşüyor ve hangisine
      düştüğü belgede yazılı kurala göre belirleniyor.
- [x] 13.26 Tohum verideki `external_status` değerleri gerçek API
      değerleriyle değiştiriliyor.

### 13.3 · İkinci giriş yolu

- [ ] 13.18 Ürün elle eklenip sonradan "satıcı ve pazaryerlerini bağla"
      denince de aynı yapı çıkıyor.
