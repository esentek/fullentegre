# Tasks

Sıra kasıtlı: backend uçları hızlı birim testleriyle çıkıyor, sonra masaüstü
ekranları derlenip ekranda görünüyor, gerçek PostgreSQL ile ağır doğrulama en
sona kalıyor.

Her kod görevi, dokunduğu dosyanın `ROL` / `KALIP` başlığını da kapsıyor:
yeni dosyada başlık yazılıyor, var olan dosyada başlık hâlâ doğruysa
dokunulmuyor, yanlış kaldıysa düzeltiliyor.

## 1. Veritabanı göçleri

- [x] 1.1 `migrations/008_add_supplier_barcode_to_items.up.sql` ve `.down.sql`:
      `catalog.items` üstüne `supplier_barcode VARCHAR NOT NULL DEFAULT ''`.
      Doğrulama: `go test ./pkg/database/...` geçiyor ve göç ileri–geri
      çalışıyor.
- [x] 1.2 `migrations/009_add_movement_snapshot.up.sql` ve `.down.sql`:
      `catalog.stock_movements` üstüne `supplier_brand`, `supplier_barcode`,
      `purchase_url`, `vat_rate NUMERIC(5,2)`, `description` — hepsi boş
      geçilebilir. Doğrulama: göç ileri–geri çalışıyor, var olan satırlar
      bozulmuyor.
- [x] 1.3 Aynı göçe `corrects_movement_id UUID` ve kendine referans veren
      yabancı anahtar. Doğrulama: var olmayan bir kimlikle satır yazmak
      reddediliyor.

## 2. Domain

- [x] 2.1 `domain/item.go`: `SupplierBarcode` alanı ve değiştiricisi.
      Doğrulama: `go test ./modules/catalog/internal/domain/` geçiyor.
- [x] 2.2 `domain/stock_movement.go`: dondurulan yedi alan hareketin yapıcısına
      giriyor; yazıldıktan sonra değiştirilemiyor. Doğrulama: aynı paketin
      testi geçiyor.
- [x] 2.3 `domain/stock_movement.go`: düzeltme bağı (`CorrectsMovementID`) ve
      "kapanmış hareket yeniden düzeltilemez" kuralı. Doğrulama: kapanmış
      hareketi düzeltmeye çalışan test hata alıyor.
- [x] 2.4 Birim testi: dondurulan alanların kalem sonradan değişse de
      değişmediğini gösteren test (`domain_test.go`).
- [x] 2.5 Birim testi: düzeltme üç satır üretiyor ve net etki yalnız yeni
      miktar kadar — domain seviyesinde test.

## 3. Application — komutlar

- [x] 3.1 `application/port.go`: `MovementRepository` ve `ItemRepository`
      arayüzleri yeni alanlar ve süzgeç için genişliyor. Doğrulama: paket
      derleniyor, `modules/arch_test.go` import testi geçiyor.
- [x] 3.2 `application/command/create_item_movement_handler.go`: tek kalemlik
      giriş. Tek satırlık fiş kurup var olan fiş yazma yolunu çağırıyor
      (design D4). Doğrulama: yeni handler testi geçiyor.
- [x] 3.3 Aynı handler'a çıkış yönü: miktar, sebep, not; tedarikçi ve maliyet
      sorulmuyor. Doğrulama: çıkış testi geçiyor ve eldeki miktar azalıyor.
- [x] 3.4 Aynı handler içinde kalemin alanlarının tazelenmesi — hareketle aynı
      işlemde (design D5). Doğrulama: kayıt başarısız olduğunda kalemin de
      değişmediğini gösteren test geçiyor.
- [x] 3.5 `application/command/correct_movement_handler.go`: ters hareket ve
      yeni hareket tek işlemde. Doğrulama: handler testi geçiyor.
- [x] 3.6 Birim testi: `correct_movement_handler` ara durum bırakmıyor —
      ikinci yazma başarısız olduğunda ters hareket de yazılmamış oluyor.
- [x] 3.7 Birim testi: ADR-0036 — satıcı kimliği olmadan ve başka satıcının
      hareketiyle gelen istekler reddediliyor (her iki yeni komut için).

## 4. Application — sorgular

- [x] 4.1 `application/query/list_item_movements_handler.go`: `include_closed`
      süzgeci; varsayılanı kapanmışları gizlemek (design D7). Doğrulama:
      handler testi iki yanıtın satır sayısını karşılaştırıyor.
- [x] 4.2 `application/query/get_movement_handler.go`: tek hareketin detayı —
      dondurulmuş alanlar ve kalemin güncel alanları ayrı ayrı. Doğrulama:
      handler testi geçiyor.
- [x] 4.3 `application/response.go`: `MovementView` dondurulan alanları ve
      düzeltme bağını taşıyor; detay için ayrı yanıt tipi. Doğrulama: paket
      derleniyor.
- [x] 4.4 Birim testi: `get_movement_handler` başka satıcının hareketi için
      "bulunamadı" dönüyor ve kaydın varlığı sızmıyor.

## 5. Infrastructure

- [x] 5.1 `infrastructure/postgres/item_repository.go`: `supplier_barcode`
      okuma ve yazma. Doğrulama: paket derleniyor, var olan testler geçiyor.
- [x] 5.2 `infrastructure/postgres/movement_repository.go`: dondurulan
      kolonların yazılması. Doğrulama: paket derleniyor.
- [x] 5.3 Aynı dosyada okuma: kapanmış satır süzgeci ve düzeltme bağı,
      sayfalamayla birlikte. Doğrulama: sorgu elle çalıştırıldığında doğru
      sayıda satır dönüyor.
- [x] 5.4 Tek kalemlik hareketin ve düzeltmenin tek veritabanı işleminde
      yazılması. Doğrulama: işlem yarıda kesildiğinde defterin değişmediğini
      gösteren test.

## 6. API ve modül kurulumu

- [x] 6.1 `internal/api/server.go`: yeni rotalar `httpserver.Serve[I,O]` ile
      bağlanıyor (ADR-0006, ADR-0025). Doğrulama: `go vet ./...` temiz.
- [x] 6.2 `module.go`: yeni handler'lar burada kuruluyor; `main.go`
      `internal/`'ı import etmiyor. Doğrulama: `modules/arch_test.go` geçiyor.
- [x] 6.3 `openapi.yaml`: yeni uçlar ve yeni alanlar yazılıyor. Doğrulama:
      `go test ./cmd/server/ -run Openapi` geçiyor.
- [x] 6.4 Yeni uçların `/catalog` öneki altında kaldığı doğrulanıyor;
      `cmd/server/main.go` `guards` tablosuna satır eklenmediği teyit ediliyor.
      Doğrulama: korumasız uç arayan test geçiyor.

## 7. Masaüstü — tedarikçi barkodu

- [x] 7.1 `apiclient.cpp/.h`: yeni uçlar ve yeni alanlar. Doğrulama: masaüstü
      derleniyor.
- [x] 7.2 `itemrowform.cpp/.h`: barkodun altına tedarikçi ismi · tedarikçi
      markası · tedarikçi barkodu üçlüsü, aynı sırayla. Doğrulama: yeni kalem
      ekranı açılıyor ve alan görünüyor.
- [x] 7.3 Alanın kalem düzeltme ekranında da dolu gelmesi ve kaydedilmesi.
      Doğrulama: değer girilip kaydediliyor, ekran yeniden açıldığında duruyor.

## 8. Masaüstü — işlemler menüsü

- [x] 8.1 `itemlistpage.cpp/.h`: satır sonundaki ayrı düğmelerin yerine tek
      `İşlemler` düğmesi ve menüsü. Doğrulama: menü açılıyor, dört seçenek
      görünüyor.
- [x] 8.2 Satırdaki `Hareket Girişi` düğmesinin ve ona bağlı sinyalin
      kaldırılması; sidebar'daki ekranın çalışmaya devam etmesi. Doğrulama:
      satırda düğme yok, menüden toplu ekran hâlâ açılıyor.
- [x] 8.3 Menüden `Kalemi Güncelle` ve `Sil` eski davranışlarını koruyor; silme
      engelleri ekranda aynı şekilde yazıyor. Doğrulama: hareketi olan kalemi
      menüden silmeye çalışınca sebep görünüyor.

## 9. Masaüstü — stok giriş ve çıkış sayfası

- [x] 9.1 `itemmovementpage.cpp/.h` yeni dosya: sayfanın iskeleti, geri tuşu,
      salt okunur kalem adı, stok kodu ve barkod. Doğrulama: menüden açılıyor.
- [x] 9.2 Giriş alanları: eklenecek stok miktarı, tedarikçi, marka, tedarikçi
      barkodu, birim maliyeti, satın alma linki, KDV oranı. Ana kalem adı ve
      kritik stok yok. Doğrulama: ekran görsel olarak doğru.
- [x] 9.3 Kaydetme: düğmenin üstünde yeşil onay, ardından kalem düzeltme
      sayfasına geçiş ve son değerlerin orada görünmesi. Doğrulama: giriş
      yapılıyor, kalem ekranında değerler duruyor.
- [x] 9.4 Çıkış kipi: miktar, sebep listesi (`Satış` · `Ziyan` · `Fire` ·
      `Numune`), not. Satın alma alanları görünmüyor. Doğrulama: çıkış
      kaydediliyor, eldeki miktar azalıyor.
- [x] 9.5 Reçetesi olan kaleme girişte düşecek bileşenlerin kaydetmeden önce
      ekranda yazılması. Doğrulama: reçeteli kalemde uyarı görünüyor.
- [x] 9.6 `mainwindow.cpp/.h`: yeni sayfanın gezinme geçmişine girmesi ve geri
      tuşunun çalışması. Doğrulama: geri tuşu kalem listesine dönüyor.

## 10. Masaüstü — hareket defteri

- [x] 10.1 `itemeditform.cpp/.h`: kutunun üstündeki açıklama paragrafının
      kaldırılması ve kolonların yeni sıraya geçmesi. Doğrulama: kolon sırası
      `İşlem` ile başlıyor, tarih son veri kolonu.
- [x] 10.2 İşlem adlarının baş harflerinin büyük yazılması. Doğrulama: listede
      `Açılış` ve `Mal Girişi` böyle görünüyor.
- [x] 10.3 Satır sonuna `Detayı Gör` · `Düzelt` · `Geri Al` düğmeleri.
      Doğrulama: üç düğme görünüyor ve doğru satırla çalışıyor.
- [x] 10.4 `Kapanmış hareketleri göster` kutusu, varsayılanı kapalı; işaretlenince
      istek yeniden gidiyor. Doğrulama: kutu işaretlenince kapanmış satırlar
      beliriyor.
- [x] 10.5 `movementdetaildialog.cpp/.h` yeni dosya: dondurulmuş alanlar ve
      kalemin güncel alanları ayrı bölümlerde, hiçbiri düzenlenemez. Doğrulama:
      aynı kalemin iki girişinin detayı farklı görünüyor.
- [x] 10.6 `Düzelt`: hareketin formu eski değerleriyle açılıyor, kaydedince tek
      istek gidiyor. Doğrulama: 100 girilen hareket 10'a düzeltiliyor, defterde
      üç satır, net etki 10.
- [x] 10.7 `Geri Al`: onay sorusu ve yalnız ters hareket. Doğrulama: satır
      kapanıyor, yeni hareket oluşmuyor.

## 11. Uçtan uca doğrulama

- [x] 11.1 `gofmt -l` ve `go vet ./...` temiz; dosya başlıkları `ROL`/`KALIP`
      kuralına uyuyor ve başlıktan sonra boş satır var.
- [x] 11.2 Gerçek PostgreSQL ile bütün katalog testleri: göçler, tek kalemlik
      giriş, çıkış, düzeltme, süzgeç, detay. Doğrulama: paket testleri geçiyor.
- [x] 11.3 Canlı uçtan uca: kalem listesinden giriş, kalem ekranına dönüş,
      defterde satırın görünmesi, düzeltme, kapanmışların gizlenmesi. Veri
      bozulmadan eski hâline döndürülüyor.
- [ ] 11.4 `docs/03-development-stages/` altına aşama kaydı yazılıyor.

## 12. Üretim maliyeti ve raporlar

Sonradan eklendi: üretim girişinin kaça mal olduğu ve "ne ürettik / ne
tedarik ettik" soruları. Toplu hareket girişi ekranının kendisi bu change'e
girmiyor — o 15'te.

- [x] 12.1 `migrations/010_production_cost.up.sql` ve `.down.sql`:
      `catalog.items.production_cost`, `catalog.production_records.unit_cost`,
      `.note`, `.operator_id`. Doğrulama: göç ileri–geri çalışıyor.
- [x] 12.2 `domain/item.go` ve `domain/production_record.go`: üretim maliyeti
      ve not alanları. Doğrulama: domain testi geçiyor.
- [x] 12.3 Stok girişi komutu üretim maliyetini üretim kaydına yazıyor;
      verilmezse kalemdeki varsayılan kullanılıyor. Doğrulama: handler testi.
- [x] 12.4 `query/list_production_report_handler.go`: kalem, tarih aralığı ve
      personel süzgeçli üretim raporu; her satırda miktar, birim maliyet,
      toplam maliyet ve o satırdan sonraki yürüyen stok. Doğrulama: handler
      testi geçiyor.
- [x] 12.5 `query/list_supply_report_handler.go`: tedarik raporu — üretim
      OLMAYAN girişler. Doğrulama: handler testi geçiyor.
- [x] 12.6 `command/update_production_record_handler.go`: birim maliyet ve
      not düzeltiliyor. MİKTAR BURADAN DEĞİŞMİYOR: miktar düzeltmesi hareket
      defterindeki Düzelt ile yapılıyor. Doğrulama: handler testi.
- [x] 12.7 Rotalar ve `openapi.yaml`. Doğrulama: uyum testi geçiyor.
- [x] 12.8 Masaüstü: asıl kalem bilgilerine üretim maliyeti alanı.
      Doğrulama: değer girilip kaydediliyor, yeniden açılınca duruyor.
- [x] 12.9 Masaüstü: stok girişi ekranında üretim maliyeti — kalemdeki değer
      varsayılan, üstüne yazılabiliyor; yalnız Üretim seçiliyken görünüyor.
      Doğrulama: ekran testi geçiyor.
- [x] 12.10 Masaüstü: Üretim Raporu sayfası — personel seçimi, tarih aralığı,
      arama; tablo kalem adı · tarih · miktar · maliyet · toplam · yeni stok ·
      not. Doğrulama: ekran testi geçiyor.
- [x] 12.11 Masaüstü: Tedarik Raporu sayfası, aynı iskelet.
      Doğrulama: ekran testi geçiyor.
- [x] 12.12 Sidebar: iki rapor Hareket Girişi'nin altına giriyor.
      Doğrulama: menüden açılıyor, geri tuşu çalışıyor.

## 13. Reçete satırında düşülecek ölçü

Bugün ana kalem satırının miktarı hangi ölçüde yazıldığı SEÇİLMİYOR: sistem
kalemin "Ana Kalem Cinsinden Toplam" formülünden kendisi çıkarıyor. Kullanıcı
0,25 yazarken bunun yaprak mı top mu olduğunu göremiyor ve ekranda beklediği
sayı çıkmıyor. Ölçü artık satırda seçiliyor; seçenekler koda yazılmıyor,
seçilen kalemin KENDİ verisinden doluyor.

- [x] 13.1 `migrations/011_component_line_basis.up.sql` ve `.down.sql`:
      `catalog.component_lines.basis_kind` (`item_unit` · `group_total` ·
      `attribute`) ve `basis_key` (özellik adı; ötekilerde boş). Var olan
      satırlar ana kalem satırıysa `group_total`, kalem satırıysa `item_unit`
      alıyor — bugünkü davranış aynen korunuyor. Doğrulama: göç ileri–geri.
- [x] 13.2 `domain/component_line.go`: ölçü değeri ve doğrulaması.
      `attribute` seçilmişse ad boş olamaz; `item_unit` ve `group_total`
      ad taşıyamaz. Doğrulama: domain testi.
- [x] 13.3 Üretim hesabı ölçüye göre: deftere yazılan miktar
      `(sayı × üretilen) ÷ seçilen ölçünün bir birimdeki değeri`.
      `item_unit` seçilince bölme yok. Doğrulama: handler testi — aynı
      reçete iki farklı ölçüyle iki farklı tüketim yazıyor.
- [x] 13.4 `query`: bir bileşen için seçilebilecek ölçülerin listesi —
      eldeki miktar, ana kalem cinsinden toplam ve kalemin SAYISAL
      özellikleri. Ana kalemde altındaki kalemlerin ORTAK özellikleri.
      Doğrulama: handler testi.
- [x] 13.5 Rotalar ve `openapi.yaml`. Doğrulama: uyum testi geçiyor.
- [x] 13.6 Masaüstü: bileşen satırında "Düşülecek ölçü" açılır listesi;
      seçilen bileşene göre doluyor, seçilmeden Ekle açılmıyor.
      Doğrulama: ekran testi geçiyor.
- [ ] 13.7 Masaüstü: üretim detay penceresi seçilen ölçüyü ve iki birimdeki
      karşılığını gösteriyor. Doğrulama: ekran testi geçiyor.

## 14. Temsilî tüketim uyarıları

Üretim tüketimi deftere yazılıyor ama kalemin eldeki miktarını düşürmüyor.
Kullanıcı eksi işaretli satırı görünce stoğunun düştüğünü sanıyor.

- [x] 14.1 Masaüstü: Kalemi Güncelle formunda eldeki miktar kutusunun altına
      uyarı notu. Doğrulama: ekranda görünüyor.
- [x] 14.2 Masaüstü: hareket defterinde üretim tüketimi satırının miktarı
      `(temsilî)` taşıyor ve sebebi ipucunda. Doğrulama: ekranda görünüyor.
