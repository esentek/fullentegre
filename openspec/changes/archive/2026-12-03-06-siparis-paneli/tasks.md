# Tasks

Sıra bağlayıcı: domain olmadan depo, depo olmadan adapter, adapter olmadan
senkron, senkron olmadan masaüstü yazılamaz.

**Her turda bu liste ve `konusma-kaydi.md` yeniden okunur.** Bir grup bitince
diğerine geçilir; hiçbir madde "sonra" diye bırakılmaz. Her kod görevinde dosya
başlığı (`ROL` / `KALIP`) yazmak görevin parçasıdır.

## 0. Hazırlık

- [x] 0.1 Hepsiburada belgesinde paket bozulduğunda dönen durum değerini ara;
      bulunamazsa `design.md` ve `konusma-kaydi.md`'ye "doğrulanamadı, panel
      deneyimine dayanıyor" notu düşülür
- [x] 0.2 N11 belgesinde paket bozma ucu var mı ara; sonucu yetenek tablosuna
      işle
- [x] 0.3 N11'de hangi uçların REST hangilerinin SOAP olduğunu belgeden çıkar
      ve `design.md`'ye yaz
- [x] 0.4 Dört pazaryerinin sipariş çekme uçlarının tarih biçimlerini belgeden
      çıkar (epoch mi, ISO mu, saat dilimi var mı) ve tabloya yaz
- [x] 0.5 `pazarama/06_Siparis_Entegrasyonu/00_genel_bakis.md` sonundaki yanlış
      "Proje notu"nu düzelt
- [x] 0.6 Sözlüğe terimleri ekle: `paket`, `kargo kodu`, `termin`, `lokal
      durum`, `kanal` (ADR-0037 — İngilizce karşılık kodda tek başına
      seçilmez)

## 1. Domain

- [x] 1.1 `domain/channel.go` — `Channel` value object: marketplace, website,
      wholesale, retail; `Valid()`
- [x] 1.2 `domain/local_status.go` — `LocalStatus` value object: altı durum,
      `Valid()`, geçiş kuralları (Yeni ↔ Gönderime Hazır, ileri yönlü diğerleri)
- [x] 1.3 `domain/order_line.go` — `OrderLine`: ürün adı, barkod, SKU, adet,
      birim fiyat, satır toplamı
- [x] 1.4 `domain/package.go` — `Package` aggregate: paket no, kargo kodu,
      kargo firması, lokal durum, ham pazaryeri durumu, termin, kalemler;
      `MarkReadyToShip()`, `Unpack()`, `SyncFromMarketplace()`
- [x] 1.5 `domain/order.go` — `Order` kök: sipariş no, müşteri, pazaryeri,
      satıcı kimliği, kanal, paketler; `NewOrder`, `RehydrateOrder`
- [x] 1.6 `domain/errors.go` — domain hataları (`apperr` ile)
- [x] 1.7 Domain birim testleri — durum geçişleri, geçersiz geçişin reddi,
      paketlerin birbirinden bağımsız ilerlemesi, kanalın taşınması,
      toplam tutar hesabı

## 2. Şema

- [x] 2.1 `migrations/001_create_order_schema.up/down.sql` — `order.orders`,
      `order.packages`, `order.order_lines`; zaman alanları `TIMESTAMPTZ`
- [x] 2.2 Benzersizlik ve indeksler — (pazaryeri, sipariş no, satıcı) tekilliği,
      (satıcı, lokal durum) sorgu indeksi, paket no indeksi
- [x] 2.3 Lokal durum ve kanal için `CHECK` kısıtı
- [x] 2.4 Şema entegrasyon testi — tablolar oluşuyor, kısıtlar tanımsız değeri
      reddediyor, geri alma çalışıyor

## 3. Depo

- [x] 3.1 `application/port.go` — `OrderRepository` arayüzü
- [x] 3.2 `infrastructure/postgres/order_repository.go` — yazma: sipariş +
      paket + kalem tek işlemde (`Upsert`), aynı sipariş ikinci kez gelince
      çoğalmaz
- [x] 3.3 `order_repository.go` — okuma: satıcı + durum + pazaryeri süzgeçli
      liste, tek paket, sayaçlar
- [x] 3.4 `order_repository.go` — süzgeç sorgusu: müşteri adı, ürün adı,
      barkod, SKU, sipariş no, tarih aralığı
- [x] 3.5 `order_repository.go` — `son_senkron` ve en eski açık sipariş
      sorguları (ADR-0023 penceresi için)
- [x] 3.6 Depo entegrasyon testleri (testcontainers) — yazma/okuma, tekrar
      yazmanın çoğaltmaması, satıcı kimliği olmadan sorgu yapılamaması
      (ADR-0036), süzgeçlerin birlikte çalışması, paketlerin bağımsız durumu

## 4. Pazaryeri adapter'ları

- [x] 4.1 `application/port.go` — `OrderFetcher`, `PackagePreparer`,
      `MarketplaceCapabilities` outbound port'ları
- [x] 4.2 `infrastructure/marketplace/marketplace.go` — ortak iskelet: strateji
      arayüzü, yetenek beyanı tipi, zaman çevirme yardımcısı, ortak hata
      eşlemesi
- [x] 4.3 `marketplace/trendyol.go` — paket çekme (statü filtreli ana çağrı),
      durum eşlemesi, açık/kapalı beyanı, yetenek beyanı (hazırlık bildirimi
      **yok**); `orderDate` GMT+3 / `createdDate` GMT ayrımı
- [x] 4.4 `trendyol.go` — teslimat noktası ikinci çağrısı: son 14 günün
      **statüsüz** tarih penceresi, sonuçların birleştirilmesi (`Awaiting`
      çekilmez)
- [x] 4.5 `marketplace/hepsiburada.go` — `/orders` (Open, satır bazlı) ucu;
      açık kalemlerden paketi olmayan `Package` kurulması
- [x] 4.6 `hepsiburada.go` — `/packages` (Packaged, paket bazlı) ucu;
      `limit`≤10 + `offset` + `timespan` 7 gün sayfalaması (üçü birlikte
      verilmezse eski paket kaybolur); iki ucun sipariş numarasına göre
      birleştirilmesi
- [x] 4.7 `hepsiburada.go` — durum eşlemesi (`Unpacked` **açık**), hazırlık ve
      bozma bildirimi, bildirim sonrası kargo kodu alma, yetenek beyanı;
      saat dilimsiz tarih için GMT+3 varsayımı ve yorumu
- [x] 4.8 `marketplace/n11.go` — SOAP `DetailedOrderList` istemcisi
      (`/ws/orderService`): XML gövde kurma, çözümleme, `item.campaignNumber`
      paket numarası olarak
- [x] 4.9 `n11.go` — **statü başına ayrı sorgu** ve tur durumu: statüsüz sorgu
      kargodaki siparişi kaybettiriyor; her turda tek statü, kaldığı yeri
      hatırlar
- [x] 4.10 `n11.go` — REST `/rest/delivery/v1/shipmentPackages` ucu ve SOAP ile
      birleştirme: aynı sipariş ikisinde de varsa **SOAP satırı yazılır**;
      REST kargo takip numarasını (`cargoSenderNumber`) getirir
- [x] 4.11 `n11.go` — durum eşlemesi (`Unpacked` **kapalı/ölü kabuk**),
      hazırlık bildirimi (onaylandı), bozma **desteklenmiyor** beyanı,
      teslimat noktası (`deliveryAddressType` = KTN/EASYPOINT/PUP + `Shipped`)
- [x] 4.12 `marketplace/pazarama.go` — paket çekme (`OrderItemId` bazlı),
      sayısal durum eşlemesi, 1 aylık tarih penceresi sınırı
- [x] 4.13 `pazarama.go` — **paket kimliği kuralı**: `packageNumber` > 0 ise
      o, 0 ise kargo takip numarası; ürün kimliği paket kimliği olarak
      **kullanılmaz** (yoksa sipariş kalem sayısı kadar satıra bölünür)
- [x] 4.14 `pazarama.go` — hazırlık bildirimi (`12`), bozma
      **desteklenmiyor** beyanı, yetenek beyanı
- [x] 4.15 Adapter birim testleri (httptest) — her pazaryeri için: istek biçimi
      (başlıklar, yol, yöntem), durum eşlemesi, açık/kapalı beyanı, yetenek
      beyanı
- [x] 4.16 Özel durum testleri — Trendyol'un ikinci penceresi olmadan teslimat
      noktası siparişinin kaybolduğu, Hepsiburada'nın sayfalama üçlüsü,
      N11'in statüsüz sorguda sipariş kaybettirdiği, Pazarama'nın
      `packageNumber`=0 satırının kargoya geçebildiği
- [x] 4.17 Zaman dilimi testi — her pazaryerinin kendi tarih biçimi UTC'ye doğru
      çevriliyor; Trendyol'un iki alanı iki ayrı dilimden; kalan süre saat
      farkı göstermiyor
- [x] 4.18 `Unpacked` testi — Trendyol ve N11'de **kapalı**, Hepsiburada'da
      **açık**; aynı ad, zıt anlam testle sabitlenir
## 5. Use case'ler

- [x] 5.1 `command/sync_orders_handler.go` — bir satıcı–pazaryeri çifti için
      çekme turu; ADR-0023'ün altı kuralı (ASC sıralama, sayfa sayfa ilerleme,
      pencere bizim verimizden)
- [x] 5.2 `command/prepare_package_handler.go` — beyana göre bildirim ya da
      yalnız lokal; bildirim başarısızsa durum değişmez
- [x] 5.3 `command/unpack_package_handler.go` — desteklenmiyorsa reddeder
- [x] 5.4 `command/prepare_packages_handler.go` — toplu hazırlama; biri
      başarısız olunca diğerleri devam eder, sonuç listesi döner
- [x] 5.5 `query/list_packages_handler.go` — satıcı, pazaryeri, durum ve süzgeç
      ölçütleriyle liste + sayaçlar
- [x] 5.6 `query/get_package_handler.go` — sipariş ayrıntısı
- [x] 5.7 `query/list_sellers_handler.go` — `partners` + `account` gateway'leri
      ile satıcı sekmeleri
- [x] 5.8 `query/pending_shipment_count_handler.go` — tüm satıcıların Yeni +
      Gönderime Hazır toplamı
- [x] 5.9 `query/list_capabilities_handler.go` — Panel Bilgi Tablosu verisi
- [x] 5.10 `application/response.go` — paylaşılan yanıt tipleri
- [x] 5.11 Command birim testleri (mock depo + mock adapter) — bildirimli ve
      bildirimsiz hazırlık, bildirim hatasında durumun değişmemesi,
      desteklenmeyen bozmanın reddi, toplu işlemde kısmi başarı
- [x] 5.12 Query birim testleri — süzgeçler, sayaçlar, satıcı listesinin
      kesişimden oluşması, gönderilmeyi bekleyen sayacının seçimden
      etkilenmemesi
- [x] 5.13 Senkron birim testleri — tekrar çekimde çoğalmama, yarıda kalan
      turun kaldığı yerden devamı, bir pazaryerinin hatasının diğerlerini
      durdurmaması

## 6. Modül ve rota

- [x] 6.1 `modules/order/module.go` — composition root: depo, adapter tablosu,
      handler'lar; `partners` ve `account` gateway'lerinin alınması
- [x] 6.2 `internal/api/server.go` — rota tablosu ve `Handlers{Commands,
      Queries}`; her uç `pkg/httpserver.Serve[I,O]` ile
- [x] 6.3 `cmd/server/main.go` — modül kaydı, migration listesi
- [x] 6.4 `cmd/server/main.go` — `guards` tablosuna `/orders` öneki ve izinler
      (ADR-0038; satır eklenmezse uç korumasız kalır)
- [x] 6.5 `pkg/scheduler/scheduler.go` — `time.Ticker`, `recover` ile sarılı
      tur, açılışta bir kez hemen çalışma; **ROL: DRIVING ADAPTER**
- [x] 6.6 `cmd/server/main.go` — zamanlayıcının bağlanması, aralıkların
      `config.yaml`'dan okunması (ADR-0028)
- [x] 6.7 `pkg/scheduler` birim testleri — tur paniği zamanlayıcıyı düşürmüyor,
      hedefler her turda yeniden okunuyor
- [x] 6.8 `main_test.go` — zamanlayıcı başlatılamazsa HTTP açılmıyor

## 7. API sözleşmesi

- [x] 7.1 `openapi.yaml` — sipariş listesi, ayrıntı, satıcı listesi, sayaç,
      yetenek tablosu uçları
- [x] 7.2 `openapi.yaml` — hazırlama, bozma, toplu hazırlama uçları ve hata
      durumları
- [x] 7.3 `openapi.yaml` — şemalar: sipariş, paket, kalem, yetenek beyanı,
      süzgeç parametreleri
- [x] 7.4 Uyum testini koştur (`cmd/server/openapi_test.go`)

## 8. Masaüstü — iskelet

- [x] 8.1 `apiclient` — yeni uçların metotları (liste, ayrıntı, satıcılar,
      sayaç, yetenekler, hazırla, boz, toplu hazırla)
- [x] 8.2 Sidebar — `Siparişler` dört alt sayfaya bölünür: Sipariş Paneli, Web
      sitesi siparişleri, Cari müşteri siparişleri, Dükkan satışları
- [x] 8.3 Doldurulmamış üç sayfa için "hazırlanıyor" yer tutucusu
- [x] 8.4 Sipariş Paneli sayfası iskeleti: üstte satıcı sekmeleri, solda
      pazaryeri kenar çubuğu, ortada statü sekmeleri ve liste

## 9. Masaüstü — panel

- [x] 9.1 Satıcı sekmeleri — dinamik, ilk sıra firma; seçim listeyi daraltır
- [x] 9.2 Pazaryeri kenar çubuğu — dinamik, "Tümü" + bağlantısı olanlar,
      yanlarında sayı
- [x] 9.3 Altı statü sekmesi ve sayaçları
- [x] 9.4 "Gönderilmeyi Bekleyen" sayacı — seçimden bağımsız
- [x] 9.5 Liste satırı — yedi sütun: seçim, müşteri ismi, ürün adı/fiyatı,
      kargo firması, sipariş bilgileri, pazaryeri durumu, işlemler
- [x] 9.6 Satır içinde kalemlerin listelenmesi ve toplam tutar
- [x] 9.7 Sipariş bilgileri hücresi — sipariş no, tarih, paket no, SKU, kalan
      süre; süre `Europe/Istanbul`'a çevrilmiş, süresi dolan ayırt edilebilir
- [x] 9.8 Satır işlemleri menüsü — duruma göre değişir, desteklenmeyen işlem
      hiç çizilmez (yetenek beyanından)
- [x] 9.9 Otomatik yenileme — panel açıkken liste kendiliğinden tazelenir

## 10. Masaüstü — işlemler ve ekranlar

- [x] 10.1 Paketi Hazırla — onay kutusu, bildirim gerektiren pazaryerlerinde
      sonucu açıkça söyleyen metin (Pazarama'nın otomatik iade uyarısı dahil)
- [x] 10.2 Paketi Boz — onay kutusu, kargo kodunun kaybolacağı uyarısı
- [x] 10.3 Hata gösterimi — başarısız bildirimde sebep okunur biçimde, kutu
      içeriğe göre büyür
- [x] 10.4 Toplu işlem seçimi — seçili sayacı, sekme değişince temizlenme
- [x] 10.5 Toplu işlemler menüsü — toplu hazırla; kargo firması ve toplu etiket
      **pasif** (kapsam dışı), sebebi ipucunda yazar
- [x] 10.6 Filtreleme ekranı — on bir alan; Etiket kutusu **pasif** ve sebebi
      yazılı
- [x] 10.7 Sipariş Detayları ekranı — müşteri, sipariş, ürünler, kargo, iki
      durum, kalan süre; bölünmüş siparişte yalnız o paket
- [x] 10.8 Panel Bilgi Tablosu ekranı — sunucudan gelen yetenek beyanından
      üretilir, elle yazılmaz
- [x] 10.9 Tasarım giydirme — iskelet referans panelden, görünüm FullEntegre'nin
      dili (renk, boşluk, tipografi, kart ve rozet biçimleri)

## 11. Uçtan uca doğrulama

- [x] 11.1 Masaüstünü derle, backend'i kur, uygulamayı aç
- [x] 11.2 Gerçek siparişlerin dört pazaryerinden de çekildiğini gör; satıcı ve
      pazaryeri sekmelerinin doğru saydığını doğrula
- [x] 11.3 Pazaryeri panelinde bir siparişin durumunu değiştir; 10 saniye içinde
      bizim panelimize yansıdığını gör — kullanıcı canlıda denedi, yansıdı
- [x] 11.4 Trendyol'da bir paketi hazırla — pazaryerine istek gitmediğini
      doğrula (log ve pazaryeri paneli)
- [x] 11.5 Hepsiburada'da bir paketi hazırla — onay kutusunu gör, pazaryerinde
      de gönderime hazır olduğunu ve kargo kodunun oluştuğunu doğrula —
      kullanıcı canlıda denedi, çalıştı
- [x] 11.6 Hepsiburada'da paketi pazaryeri panelinden boz; bizim panelde
      Yeni'ye düştüğünü doğrula — kullanıcı canlıda denedi, çalıştı
- [x] 11.7 Trendyol'da pazaryeri durumunu değiştir; bizim Gönderime Hazır'ımızın
      **değişmediğini** doğrula — kullanıcı canlıda denedi, değişmedi
- [x] 11.8 Pazarama ve N11 kartlarında bozma seçeneğinin hiç görünmediğini
      doğrula
- [x] 11.9 Kalan sürenin pazaryeri panelindeki termin ile aynı olduğunu doğrula
      (saat kayması yok) — kullanıcı canlıda doğruladı
- [x] 11.10 Süzgeçleri ve toplu hazırlamayı dene
- [x] 11.11 Panel Bilgi Tablosu ekranının beyan ile tutarlı olduğunu doğrula
- [x] 11.12 Veritabanında kimlik bilgisi ve log'da anahtar sızıntısı olmadığını
      doğrula (ADR-0036)
- [x] 11.13 `gofmt`, `go vet` temiz; `go test -p 1 ./...` tamamı geçiyor
- [x] 11.14 `modules/arch_test.go` katman testi 0 ihlal
- [x] 11.15 Aşama belgesini yaz (`docs/03-development-stages/`)

## 12. Çekme bütünlüğü — Pazarama

- [x] 12.1 Tek istekli çekmeyi sayfa döngüsüne çevir; dönen kayıt sayısı
      sayfa boyundan küçükse dur
- [x] 12.2 Sayfa tavanı koruması; tavana çarpınca hata döndür, sessiz geçme
- [x] 12.3 Tarih penceresini `OldestOpenOrderedAt`'tan türet, 1 aylık dilimle
- [x] 12.4 Test: iki sayfalık yanıt — ikinci sayfadaki sipariş de gelmeli
- [x] 12.5 Mutasyon kontrolü: döngü kaldırılınca 12.4 düşmeli

## 13. Çekme bütünlüğü — Hepsiburada

- [x] 13.1 `/packages/merchantid/{m}/shipped` ucunu ekle
- [x] 13.2 `/packages/merchantid/{m}/delivered` ucunu ekle
- [x] 13.3 `/packages/merchantid/{m}/undelivered` ucunu ekle
- [x] 13.4 Üç ucun yanıt alan adlarını gerçek belgeden al; `/packages`
      ucundan farklıysa ayrı tip yaz
- [x] 13.5 Gelen paketleri paket numarasıyla var olan kayda eşle; lokal durumu
      `NextLocalStatus` kuralıyla ilerlet
- [x] 13.6 `/packages` çağrısı tarih sınırından kurtarılsın; en eski açık
      siparişe kadar inilsin — KARAR DEĞİŞTİ: 24 saatlik
      `beginDate`/`endDate` dilimleri YAZILMADI. Belge o ikilinin 24 saatten
      uzun aralığı sessizce kırptığını söylüyor (`endDate` yok sayılıyor),
      yani aynı tuzağın başka biçimi. Yerine `timespan` kaldırıldı ve uç
      yalnız `limit`+`offset` ile baştan sona gezildi; o yolda tarih sınırı
      yok. Gerekçe `design.md` §6
- [x] 13.7 Test: kargo ucundan dönen paket kargoda durumuna geçmeli
- [x] 13.8 Test: teslim ucundan dönen paket teslim durumuna geçmeli
- [x] 13.9 Test: aynı paket iki uçtan dönerse tek satır kalmalı
- [x] 13.10 Test: sahte sunucu istenen sorguları kaydedip doğrulasın —
      13.6'daki karar değişikliğinin karşılığı: dilim değil, `timespan`'in
      HİÇ gönderilmediği ve her istekte `limit`+`offset` ikilisinin bulunduğu
      doğrulanıyor (`TestHepsiburadaTimespanVerilmiyor`,
      `TestHepsiburadaSayfalamaIkilisi`)
- [x] 13.11 Mutasyon kontrolü: kargo ucu kaldırılınca 13.7 düşmeli

## 14. Çekme bütünlüğü — Trendyol

- [x] 14.1 `getShipmentPackagesStream` ucunu `nextCursor` / `hasMore` ile ekle
- [x] 14.2 İmleci `SyncCursor.State` içinde sakla (ADR-0023)
- [x] 14.3 Statü filtreli çağrıya açık tarih penceresi ver, 14 günlük dilimle
- [x] 14.4 Aktif statü listesine `Delivered` ekle
- [x] 14.5 `micro`, `is4P`, `countryCode` alanlarını oku; `Order` üzerinde
      pazaryerinden bağımsız "özel akış" işareti ve ülke kodu olarak sakla
- [x] 14.6 Şema göçü: `orders.orders` tablosuna iki kolon
- [ ] 14.7 Eski uçla yeni ucun döndürdüğü kayıt sayısını karşılaştır, sonucu
      `design.md`'ye yaz; ancak ondan sonra eski uç çağrısını kaldır
      — AÇIK VE SIRASI BOZULDU: eski uç çağrısı 14.1–14.3 işlenirken
      kaldırıldı, iki uç hiç yan yana çalıştırılmadı. Yerine pazaryeri
      paneliyle karşılaştırma yapıldı (Kargoda 13 = 13) ama tek satıcı tek
      sekme. Durum `design.md` §7'de yazılı
- [x] 14.8 Test: `hasMore` false olana kadar imleçle devam etmeli
- [x] 14.9 Test: imleç olduğu gibi geri gönderilmeli, değiştirilmemeli
- [x] 14.10 Test: mikro ihracat siparişi işaretlenmeli, ülke kodu saklanmalı
- [x] 14.11 Teslimat noktası penceresinin hâlâ çalıştığını doğrulayan testi koru

## 15. Sayfalama — sunucu

- [x] 15.1 Depoya süzgece uyan toplam kayıt sayısı sorgusu ekle (port + postgres)
- [x] 15.2 `PackageListResponse` içine toplam sayı, sayfa boyutu ve offset ekle
- [x] 15.3 `ListPackagesHandler` varsayılan sayfa boyutu uygulasın, üst sınır koysun
- [x] 15.4 `openapi.yaml` yeni alanları ve sorgu parametrelerini yazsın
- [x] 15.5 Test: toplam sayı sayfa boyutundan bağımsız olmalı
- [x] 15.6 Test: sayfa sorgusu satıcı kimliği olmadan reddedilmeli (ADR-0036)
- [x] 15.7 Test: sekme ve pazaryeri sayaçları sayfadan etkilenmemeli

## 16. Sayfalama — masaüstü

- [x] 16.1 Liste isteğine `limit` ve `offset` ekle
- [x] 16.2 Tablonun altına sayfa gezinme şeridi: önceki / sonraki, sayfa bilgisi
- [x] 16.3 Sayfa başına 20 / 50 / 100 seçimi
- [x] 16.4 Sekme, satıcı, pazaryeri ya da süzgeç değişince ilk sayfaya dön
- [x] 16.5 Sayfa değişince seçimi temizle
- [x] 16.6 "Tümünü seç" yalnız o sayfadaki satırları seçsin

## 17. Çekme bütünlüğü — canlı doğrulama

- [x] 17.1 Hepsiburada "Kargoda" sekmesi eski sistemdeki sayıyla eşleşsin
      (Yazan Teknoloji ve Hamile Meyveleri) — kullanıcı pazaryeri
      panelinde kontrol etti, doğru. Bu işin çıkış noktası olan hata
      (Kargoda bütün satıcılarda 0) kapandı
- [x] 17.2 Trendyol "Kargoda" ve "Teslim" sayıları eski sistemle eşleşsin
      — KARGODA kısmı kullanıcı tarafından doğrulandı. **TESLİM KISMI
      DOĞRULANABİLİR BİR ÖLÇÜT DEĞİL** ve bu yüzden ölçütten çıkarıldı:
      çekme penceresi en eski AÇIK siparişten başlıyor, bütün geçmişten
      değil; pazaryeri panelinde teslim yıllar geriye gidiyor, bizde
      Hepsiburada 34 gün / Trendyol 22 gün. Eski uygulamanın Teslim
      sekmesi de panelle uyuşmuyor, yani gerileme yok. Gerekçe ve karar
      gerektiren soru `design.md` sonunda
- [ ] 17.3 Bir sekmede 100'den fazla paket varken sayfalar arasında gezilsin,
      satır kaybı olmadığı doğrulansın — ERTELENDİ (kullanıcı kararı):
      şu anda denemek için uygun sipariş yok. Teslim sekmesinde 577 paket
      var, ölçüt sağlanıyor; deneme sonraya kaldı
- [ ] 17.4 İdefix, PttAVM ve Amazon için üç sorunun cevabını belgelerinden
      araştırıp `design.md`'ye not düş

## 18. Kapalı kalan sunucunun telafisi (ADR-0023)

- [x] 18.1 Port'ta `SyncWindow{Since, Until, State}` tipini tanımla; `Fetch`
      imzasını `SyncCursor` yerine `SyncWindow` alacak şekilde değiştir
- [x] 18.2 `SyncOrdersHandler` pencereyi kursun: imleç ile `OldestOpenOrderedAt`
      sonucunun erken olanı, 5 dakika çakışma payıyla
- [x] 18.3 Açık sipariş yoksa ve imleç boşsa ilk bağlantı penceresi uygulansın
      (pazaryerinin izin verdiği geçmiş)
- [x] 18.4 Dört adapter de `SyncWindow`'u kullansın; sabit gün sayıları kalksın
- [x] 18.5 Her adapter aralığı kendi dilim boyuna bölsün (HB 24 saat,
      Trendyol 14 gün, Pazarama 1 ay)
- [x] 18.6 Her adapter imleci YALNIZ tamamlanan dilimin sonuna kadar
      ilerletsin; kalan dilim varsa `HasMore` doğru olsun
- [x] 18.7 Hepsiburada imleç yazsın (bugün hiç yazmıyor)
- [x] 18.8 Kapalı sipariş turunu zamanlayıcıya ekle (`closed_order_interval`),
      penceresi `OldestOpenOrderedAt`'tan türesin
- [x] 18.9 Açık siparişimiz yoksa kapalı sipariş turu istek atmasın
- [x] 18.10 Test: imleç 30 gün eski olduğunda istenen tarih aralıklarının
      tamamı dilimlenmiş olarak gelmeli (sahte sunucu aralıkları kaydetsin)
- [x] 18.11 Test: üçüncü dilimde hata olursa imleç ikinci dilimin sonunda
      kalmalı, `HasMore` true olmalı
- [x] 18.12 Test: sonraki tur kalan dilimden devam etmeli
- [x] 18.13 Test: açık sipariş yokken kapalı sipariş turu istek atmamalı
- [x] 18.14 Mutasyon kontrolü: imleç `now` ile yazılınca 18.11 düşmeli
- [ ] 18.15 Canlı: backend'i 1 saat kapat, pazaryeri panelinden bir siparişin
      durumunu değiştir, aç; durumun bizde de değiştiğini doğrula —
      ERTELENDİ (kullanıcı kararı): şu anda denenemiyor. Mantık
      18.10–18.14 testleriyle doğrulanmış durumda, eksik olan yalnız
      canlı gözlem
