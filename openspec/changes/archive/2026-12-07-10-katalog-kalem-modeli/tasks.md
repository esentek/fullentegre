# Tasks

Gereksinimler `specs/catalog/*/spec.md`, nasıl yapılacağı `design.md`.

## 1. Sözlük ve belge

Terim sözlüğe yazılmadan kodda İngilizce karşılığı seçilemiyor (ADR-0037), bu
yüzden ilk grup bu.

- [x] 1.1 `docs/01-domain-design/05-sozluk/05-sozluk.md` Katalog tablosuna altı terim ekle: `fiş` / `StockDocument`, `fiş türü` / `StockDocumentKind`, `ters hareket` / `ReversingMovement`, `raf` / `ShelfLocation`, `satır notu` / `ComponentNote`, `varsayılan tedarikçi` / `DefaultSupplier`; doğrulama: tablodaki her terimin bir İngilizce karşılığı var ve bu change'in hiçbir kod dosyasında sözlükte olmayan iş terimi geçmiyor
- [x] 1.2 `docs/01-domain-design/05-sozluk/05-sozluk.md` içinde hareket türlerinin kod adlarını yaz (`MovementKind`: açılış · mal girişi · çıkış · fire · sayım · üretim girişi · üretim tüketimi · satış · ters kayıt) ve fire/çıkış sebep listesini yaz; doğrulama: `design.md` §10'daki liste ile sözlük birebir aynı
- [x] 1.3 `openspec/config.yaml` `context` bölümünü düzelt: "10 bounded context ... Stok" satırını dokuz context'le değiştir, `Stok`u çıkar; doğrulama: `openspec validate --specs` yeşil ve dosyada `Stok,` geçmiyor
- [x] 1.4 `fullentegre/backend/pkg/database/migrate.go` 44 ve 114. satırdaki `"inventory"` örneklerini `"catalog"` ile değiştir; doğrulama: `grep -rn inventory fullentegre/backend/` boş dönüyor

## 2. Şema ve migration

- [x] 2.1 `modules/catalog/migrations/001_create_catalog_schema.up.sql` — `catalog` şeması ile `items`, `item_attributes`, `units`, `brands` tabloları; her tabloda `seller_id`, stok kodu tekilliği `(seller_id, stok_kodu)`, tür için üç değerli `CHECK`; doğrulama: `go test ./pkg/database/...` migration'ı uyguluyor ve geri alıyor
- [x] 2.2 Aynı migration'a `component_lines` tablosu — `miktar numeric(18,6)` ve `CHECK (miktar > 0)`, `(item_id, component_item_id)` tekil, kendine referans yasağı `CHECK (item_id <> component_item_id)`; doğrulama: eksi ve sıfır miktar ile kendine referans veritabanı seviyesinde reddediliyor
- [x] 2.3 Aynı migration'a `stock_documents` ve `stock_movements` tabloları — fiş türü için dört değerli `CHECK`, `miktar numeric(18,6)` ve `CHECK (miktar <> 0)`, `birim_fiyat numeric(18,4)`, `reverses_document_id` ve `reverses_movement_id` üzerinde tekil indeks, `(seller_id, item_id)` indeksi; doğrulama: aynı hareketi iki kere kapatma denemesi tekil indeksle reddediliyor
- [x] 2.4 Aynı migration'a `production_records` ve `production_components` tabloları — kaydın fişe bağı (`document_id`), kopya satırlarında kalem, miktar ve birim; doğrulama: üretim kaydı silinince kopya satırları da düşüyor
- [x] 2.5 `001_create_catalog_schema.down.sql` — şemayı düşür; doğrulama: up ve down sırayla çalıştırıldığında veritabanı başlangıç hâline dönüyor
- [x] 2.6 Her tablonun üstüne neyi neden tuttuğunu anlatan Türkçe yorum yaz, `orders` şemasındaki kalıpla; doğrulama: `seller_id` taşıyan her tabloda ADR-0036 atfı var

## 3. Domain

Her dosyaya ROL (`DOMAIN`) ve KALIP başlığı yazılacak; başlıktan sonra boş satır
zorunlu.

- [x] 3.1 `internal/domain/item_type.go` — `ItemType` value object, üç değer ve `Valid()`; doğrulama: tanımsız değer `Valid()` ile reddediliyor
- [x] 3.2 `internal/domain/unit.go` — `UnitOfMeasure`, özel birim desteği; ayrıca `internal/domain/quantity.go` — `Quantity` ve `Money` ölçekli `int64` olarak (domain üçüncü parti import etmiyor, hazır ondalık tipi yok; `design.md` §7b); doğrulama: boş ad reddediliyor, 300 × 0,1 tam 30 veriyor
- [x] 3.3 `internal/domain/item.go` — `Item` aggregate, dört zorunlu alan kontrolü, hareketi olan kalemin biriminin değişemediği kuralı; doğrulama: birim değişikliği hareket varken hata döndürüyor
- [x] 3.4 `internal/domain/attribute.go` — `Attribute`, aynı anahtarın iki kere girilemediği kuralı; doğrulama: yinelenen anahtar hata döndürüyor
- [x] 3.5 `internal/domain/component_line.go` — `ComponentLine`, sıfır ve eksi miktar yasağı, birimin bileşenden geldiği kuralı; doğrulama: satıra elle birim verme denemesi hata döndürüyor
- [x] 3.6 `internal/domain/composition.go` — `CevrimVarMi(hedef, mevcutAltAgac)`, çevrimin geçtiği kalemleri hata içinde döndürüyor; doğrulama: A→B→C→A zinciri hata ve yol bilgisi döndürüyor
- [x] 3.7 `internal/domain/movement_kind.go` ve `reason.go` — hareket türleri, fire ve çıkış sebep listeleri, `diğer` + serbest not kuralı; doğrulama: `diğer` seçilip not boş bırakılırsa hata, listedeki sebeple not istenmiyor
- [x] 3.8 `internal/domain/stock_movement.go` — işaretli miktar, yönün türden türetilmesi, ters hareket üretimi; doğrulama: giriş artı, fire eksi işaret alıyor ve ters hareket aynı mutlak değeri karşı yönde taşıyor
- [x] 3.9 `internal/domain/stock_document.go` — fiş türüne göre zorunlu alanlar, sayım fişinin iki yön taşıması, ters fiş üretimi; doğrulama: Mal Girişi tedarikçisiz reddediliyor, Fire tedarikçi istemiyor, Sayım karışık yön kabul ediyor
- [x] 3.10 `internal/domain/production_record.go` — reçete kopyasının dondurulması, kaydın doğduğu fişe bağlanması, reçetesi olmayan kalem için kayıt açılamaması; doğrulama: reçetesi boş kalem için kayıt açma denemesi hata döndürüyor ve kaydın hareketleri hem fişe hem kayda bağlı
- [x] 3.11 `internal/domain/errors.go` — Türkçe hata mesajları; doğrulama: her domain hatası kullanıcıya dönebilecek Türkçe bir metin taşıyor
- [x] 3.12 `internal/domain/domain_test.go` — yukarıdaki her kural için birim testi, üçüncü parti kütüphane kullanmadan; doğrulama: `go test ./modules/catalog/internal/domain/...` yeşil
- [x] 3.13 `go test ./modules/...` içindeki `arch_test.go` import testini çalıştır; doğrulama: `catalog/internal/domain` hiçbir üçüncü parti paket import etmiyor

## 4. Application — port ve command

- [x] 4.1 `internal/application/port.go` — `ItemRepository`, `MovementRepository`, `ProductionRepository`, `UnitRepository`, `BrandRepository`, `SupplierDirectory` arayüzleri; doğrulama: `arch_test.go` `application`'ın pgx ve fiber import etmediğini doğruluyor
- [x] 4.2 `internal/application/response.go` — command ve query'nin paylaştığı yanıt tipleri (kalem, özellik, bileşen satırı, bakiye, fiş, hareket, üretim kaydı); doğrulama: hiçbir handler kendi yanıt tipini ayrıca tanımlamıyor
- [x] 4.3 `command/create_item_handler.go` — dört zorunlu alan, başlangıç miktarı verilince açılış hareketi doğurma; doğrulama: miktar verilen çağrı kalem ve bir hareket üretiyor, verilmeyen çağrı yalnız kalem üretiyor
- [x] 4.4 `command/update_item_handler.go` — tarif düzeltme, hareketi olan kalemin birim kilidi, eldeki miktarın düzenlenemezliği; doğrulama: miktar alanı istekte gelse bile yok sayılıyor
- [x] 4.5 `command/set_item_attributes_handler.go`; doğrulama: yinelenen anahtar hata döndürüyor
- [x] 4.6 `command/set_component_lines_handler.go` — çevrim kontrolünü domain'e sorup alt ağacı repository'den alma; doğrulama: dolaylı çevrim denemesi hata ve kalem yolu döndürüyor
- [x] 4.7 `command/create_unit_handler.go` ve `command/create_brand_handler.go`; doğrulama: yerinde eklenen kayıt yalnız ad ile oluşuyor
- [x] 4.8 `command/create_stock_document_handler.go` — fiş ve satırları tek işlemde, ortak tedarikçinin satırlara yerleşmesi, bir satır hatalıysa hiçbirinin yazılmaması; doğrulama: on satırlı fişin bir satırı hatalı olduğunda hiçbir hareket oluşmuyor
- [x] 4.9 Aynı handler'da eksi bakiye yolu — yetersiz stokta çıkış reddedilmiyor, kalem eksi işaretine düşüyor; doğrulama: eldekinden fazla çıkış kaydediliyor ve bakiye eksi okunuyor
- [x] 4.10 `command/reverse_movement_handler.go` ve `command/reverse_stock_document_handler.go`; doğrulama: ikinci kez kapatma denemesi hata döndürüyor, bakiye kapatma sonrası eski hâline dönüyor
- [x] 4.11 Üretimin `command/create_stock_document_handler.go` içinde işlenmesi — reçetesi olan satırın saptanması, kopyanın dondurulması, bileşen yetmese de yazma; doğrulama: reçete kaydettikten sonra değiştirildiğinde kayıttaki kopya değişmiyor
- [x] 4.12 Fişin, satırlarının ve üretim kayıtlarının TEK işlemde yazılması; doğrulama: ters fiş hem girişi hem bileşen tüketimini geri alıyor, ayrı bir iptal komutu yok

> **2.4, 3.10, 4.11 ve 4.12 yeniden yazıldı.** Üretim kaydının ayrı komutları
> (`create_production_record_handler.go`, `reverse_production_record_handler.go`)
> ve `reverses_record_id` kolonu kaldırıldı; üretim mal girişi fişinin içine
> alındı. Sebep ve neyin değişmediği `design.md` **Ek karar 15**'te.

- [x] 4.13 `command/handlers_test.go` — her command için sahte repository ile test; doğrulama: `go test ./modules/catalog/internal/application/command/...` yeşil
- [x] 4.14 Her command handler'ında satıcı kimliğinin istekten değil jetondan okunduğunu doğrulayan test; doğrulama: başka satıcının kalemine yazma denemesi her handler'da reddediliyor

## 5. Application — query

- [x] 5.1 `query/list_items_handler.go` — limit/offset sayfalama, toplam kayıt sayısı, ad/kod/barkod/tür süzgeci, bakiyenin tek gruplanmış toplamla gelmesi; doğrulama: `order` modülündeki `sayfalama_test.go` kalıbıyla yazılan test yeşil
- [x] 5.2 Aynı handler'da "eksideki kalemler" süzgeci; doğrulama: süzgeç yalnız bakiyesi sıfırın altında olan kalemleri döndürüyor
- [x] 5.3 `query/get_item_handler.go` — kalem, özellikleri, birinci seviye bileşenleri ve bakiyesi; doğrulama: alt seviye bileşenler bu yanıtta gelmiyor
- [x] 5.4 `query/list_component_children_handler.go` — tek seviye ağaç açılışı, alt seviyesi olan satırların işaretlenmesi; doğrulama: yanıt yalnız bir seviye iniyor ve her satır "açılabilir mi" bilgisini taşıyor
- [x] 5.5 `query/search_items_handler.go` — bileşen ve fiş arama kutusu, ad/kod/barkod üzerinden, satıcıya daraltılmış; doğrulama: başka satıcının kalemi sonuçlarda görünmüyor
- [x] 5.6 `query/list_stock_documents_handler.go` ve `get_stock_document_handler.go` — tedarikçi, tarih aralığı, tür ve irsaliye numarası süzgeci, sayfalama; doğrulama: irsaliye numarasıyla arama o fişi döndürüyor
- [x] 5.7 `query/list_item_movements_handler.go` — kalemin hareketleri ve tedarikçi geçmişi; doğrulama: aynı kalem iki tedarikçiden girince ikisi de listede ve toplam doğru
- [x] 5.8 `query/list_production_records_handler.go` ve `get_production_record_handler.go` — dondurulmuş kopyayı döndürme; doğrulama: yanıt bugünkü reçeteye değil kaydın kopyasına dayanıyor
- [x] 5.9 `query/list_units_handler.go`, `list_brands_handler.go`, `list_suppliers_handler.go`; doğrulama: tedarikçi listesi gateway'den geliyor, Katalog şemasında tedarikçi tablosu yok
- [x] 5.10 `query/handlers_test.go` — her query için test; doğrulama: `go test ./modules/catalog/internal/application/query/...` yeşil
- [x] 5.11 Hiçbir query'nin yalnız `id` ile çalışmadığını doğrulayan test (ADR-0036); doğrulama: her query imzasında satıcı kimliği var ve eksik verildiğinde hata dönüyor

## 6. Infrastructure

- [x] 6.1 `internal/infrastructure/postgres/item_repository.go` — ROL `DRIVEN ADAPTER`; doğrulama: testcontainers testi kalem yazıp okuyor
- [x] 6.2 `postgres/movement_repository.go` — fiş ve satırları tek işlemde yazma, bakiyeyi gruplanmış toplamla okuma; doğrulama: testcontainers testinde on satırlı fiş tek işlemde yazılıyor, bir satır hatalıyken hiçbiri yazılmıyor
- [x] 6.3 `postgres/production_repository.go` — kayıt ve dondurulmuş kopya; doğrulama: testcontainers testi kopyayı geri okuyor
- [x] 6.4 `postgres/unit_repository.go` ve `brand_repository.go`; doğrulama: testcontainers testi yerinde ekleme yolunu doğruluyor
- [x] 6.5 `postgres/composition_repository.go` — bir kalemin alt ağacını (dolaylı bileşenlerini) tek sorguda döndürme; doğrulama: dört seviyeli zincirde alt ağaç eksiksiz dönüyor
- [x] 6.6 `internal/infrastructure/gateway/supplier_directory.go` — `partners.Module`'ü saran adapter (ADR-0012), kalıbı `order/.../gateway/seller_directory.go`; doğrulama: Katalog kodunda `partners` şemasına hiçbir `SELECT` yok
- [x] 6.7 `postgres` paketi için testcontainers testleri; doğrulama: `go test -p 1 ./modules/catalog/internal/infrastructure/...` yeşil
- [x] 6.8 `arch_test.go` import testi; doğrulama: `catalog/internal/infrastructure` dışında hiçbir katman pgx import etmiyor

## 7. partners modülünün yüzü

- [x] 7.1 `modules/partners/module.go` — `ListSuppliers(ctx, sellerID)` metodu, `RoleSupplier` ile daraltılmış; doğrulama: var olan `ListAllPartners` davranışı değişmiyor
- [x] 7.2 `modules/partners/module.go` — `CreateSupplier(ctx, sellerID, ad)` metodu, yalnız ad ile kayıt; doğrulama: oluşan kayıt `RoleSupplier` taşıyor ve diğer alanları boş
- [x] 7.3 İki metot için test; doğrulama: `go test ./modules/partners/...` yeşil ve mevcut testler kırılmıyor

## 8. API, modül kaydı ve sözleşme

- [x] 8.1 `internal/api/server.go` — rota tablosu ve `Handlers{Commands, Queries}`, her uç `pkg/httpserver.Serve[I,O]` ile bağlı; doğrulama: `service.go` ve `api/handler.go` yok, tekrar eden controller kodu yok
- [x] 8.2 `modules/catalog/module.go` — composition root, ROL `COMPOSITION`; doğrulama: `main.go` yalnız veritabanı havuzu ve router veriyor, `internal/` import etmiyor
- [x] 8.3 `cmd/server/main.go` — modül kaydı ve `registerRoutes` çağrısı; doğrulama: `go build ./...` yeşil ve uygulama ayağa kalkıyor
- [x] 8.4 `cmd/server/main.go` `guards` tablosuna `{"/catalog", []identity.Permission{identity.PanelUrun}}` satırı (ADR-0038); doğrulama: jetonsuz istek 401, `panel.urun` izni olmayan jeton 403 dönüyor
- [x] 8.5 `modules/identity/internal/domain/role.go` — `PanelUrun` yorumunu "Kalem ve Ürün Yönetimi" yap; doğrulama: izin değeri `panel.urun` olarak değişmemiş
- [x] 8.6 `cmd/server/openapi.yaml` — bütün yeni uçlar (ADR-0035); doğrulama: `go test ./cmd/server/... -run OpenAPI` yeşil
- [x] 8.7 Yetki ve sahiplik için uçtan uca test: başka satıcının kalem kimliğiyle istek; doğrulama: yanıt kaydın var olup olmadığını sızdırmıyor
- [x] 8.8 `GET /catalog/sellers` ucu ve `gateway/seller_directory.go` — kalem ekranlarının satıcı seçimi; doğrulama: yalnız `panel.urun` izni olan kullanıcı listeyi alabiliyor ve pazaryeri bağlantısı olmayan satıcı da listede

## 9. Masaüstü — kalem ekranı

- [x] 9.1 `desktop/src/itemeditdialog.{h,cpp}` iskeleti — altı kutu (Temel Bilgiler · Neyden Oluşur · Özellikler · Maliyet ve Uyarı · Depo ve Tedarik), pencere olarak açılıyor; doğrulama: `b.bat` derliyor ve pencere açılıyor
- [x] 9.2 Temel Bilgiler kutusu — kalem adı, stok kodu, barkod, birim seçimi ve yerinde birim ekleme, üç türlü radyo; doğrulama: dört zorunlu alan boşken kaydet düğmesi çalışmıyor ve eksik alan işaretleniyor
- [x] 9.3 Her alanın yanına `(i)` ikonu ve açıklama metni; doğrulama: metinler `design.md` ve bu change'in konuşmasındaki tabloyla aynı, tür açıklamaları "ürünün içine giriyor mu" sorusunu soruyor
- [x] 9.4 Özellikler kutusu — anahtar/değer satırı ekleme ve silme, önerilen anahtar listesi, listede olmayan anahtar yazılabilmesi; doğrulama: yinelenen anahtar ekranda engelleniyor
- [x] 9.5 Maliyet ve Uyarı kutusu — KDV oranı, kritik stok; doğrulama: boş bırakılabiliyor ve kalem kaydediliyor
- [x] 9.6 Depo ve Tedarik kutusu — başlangıç miktarı, birim maliyet, tedarikçi/marka seçimi ve yerinde ekleme, raf, satın alma linki, açıklama; doğrulama: başlangıç miktarı girilen kayıt bir açılış hareketi üretiyor ve miktar alanı kayıttan sonra düzenlenemiyor
- [x] 9.7 Pencerenin kendi içinden yeniden açılması ve üstte yol (breadcrumb) gösterimi; doğrulama: poşet > bobin > granül zinciri açılıyor, granül kaydedilince bobinin satırına yerleşiyor
- [x] 9.8 İç içe açılan pencerenin iptali; doğrulama: iptal sonrası üstteki satır boş kalıyor ve üstteki formda girilmiş bilgiler kaybolmuyor
- [x] 9.9 Aynı pencerenin menüden ve fişten açılması; doğrulama: üç kapıdan açılan pencere aynı alanları gösteriyor ve kod tek yerde

## 10. Masaüstü — reçete ağacı

- [x] 10.1 `desktop/src/recipetree.{h,cpp}` — Neyden Oluşur satırları, var olan kalemi arayarak seçme, kesirli miktar, satır notu, satır silme; doğrulama: bileşen seçilince birim bileşenden gelip gri oluyor
- [x] 10.2 Ağacın kapalı gelmesi ve satıra tıklanınca tek seviye açılması; doğrulama: ekran ilk açıldığında yalnız birinci seviye görünüyor, tıklanınca alt seviye isteniyor
- [x] 10.3 Alt seviyenin salt okunur olması ve satır sonundaki `[>]` düğmesiyle o kalemin kendi penceresinin açılması; doğrulama: alt satırın miktarı düzenlenemiyor, düğme doğru kalemi açıyor
- [x] 10.4 Çevrim hatasının ekranda gösterilmesi; doğrulama: dolaylı çevrim denemesinde çevrimin geçtiği kalemler kullanıcıya yazılıyor
- [x] 10.5 Reçete satırından yeni kalem açma; doğrulama: açılan pencere kaydedilince satır doluyor

## 11. Masaüstü — Kalemler listesi

- [x] 11.1 `desktop/src/itemlistpage.{h,cpp}` — sayfa 2 placeholder'ının yerine liste; doğrulama: liste satıcının kalemlerini gösteriyor, her satırda bakiye ve birim var
- [x] 11.2 Sayfalama — sayfa başına 20/50/100 seçeneği, toplam kayıt ve sayfa sayısı; doğrulama: tüm satırlar tek istekte çekilmiyor, seçim değişince istek limit/offset gönderiyor
- [x] 11.3 Süzgeçler — ad, stok kodu, barkod, tür, eksideki kalemler; doğrulama: süzgeç sayacı süzülmüş sonucun toplamını gösteriyor
- [x] 11.4 Eksi bakiyeli satırın işaretlenmesi; doğrulama: bakiyesi sıfırın altında olan satır listede ayırt edilebiliyor
- [x] 11.5 Satırdan düzeltme ve satırdan hareket girişi; doğrulama: düzeltme kalem penceresini, hareket girişi fiş ekranını o kalemle açıyor

## 12. Masaüstü — Hareket Girişi

- [x] 12.1 `desktop/src/stockdocumentpage.{h,cpp}` iskeleti — üstte fiş türü seçimi (Mal Girişi · Çıkış · Fire · Sayım); doğrulama: tür değişince üstteki alanlar değişiyor
- [x] 12.2 Mal Girişi başlığı — ortak tedarikçi, yerinde tedarikçi ekleme, tarih, irsaliye numarası; doğrulama: ortak tedarikçi seçilince duran ve sonradan eklenen satırlara yerleşiyor
- [x] 12.3 Satır listesi — `+ Var Olan Kalem Girişi`, kalem arama, miktar, alış fiyatı, satır tedarikçisi, marka, açıklama; doğrulama: satır tedarikçisi değiştirilince üstteki ortak seçim onu bozmuyor
- [x] 12.4 `+ Yeni Kalem Girişi` — kalem penceresini açma ve kaydedince satıra yerleştirme; doğrulama: iptal edilince yalnız o satır boş kalıyor, diğer satırlar duruyor
- [x] 12.5 Çıkış ve Fire başlıkları — satır başına sebep listesi, `diğer` seçiminde serbest not; doğrulama: tedarikçi ve fiyat alanları bu türlerde çıkmıyor
- [x] 12.6 Sayım fişi — satırda sayılan miktar, defterdeki miktar ve fark gösterimi, karışık yön; doğrulama: fazla ve eksik satır aynı fişte kaydediliyor
- [x] 12.7 Eksiye düşme uyarısı; doğrulama: kaydetmeden önce uyarı çıkıyor, onaylanınca kayıt tamamlanıyor
- [x] 12.8 Fiş listesi ve ters fişle kapatma; doğrulama: kapatılmış fiş listede işaretli, onu kapatan ters fiş de listede
- [x] 12.9 Kalem ekranında hareket geçmişi ve tedarikçi geçmişi; doğrulama: aynı kalemin iki tedarikçiden girişi tarih ve fiyatla listeleniyor

## 13. Masaüstü — menü ve üretim

- [x] 13.1 `desktop/src/mainwindow.cpp` sidebar — `Bileşen Veri Yönetimi` yerine `Kalem ve Ürün Yönetimi > Kalemler Yönetimi > (Yeni Kalem Ekle · Kalemler · Hareket Girişi)`; doğrulama: menü açılıp kapanıyor, kapalı sidebar'da ikon kalıyor, sayfa indeksleri kaymıyor
- [x] 13.2 `Yeni Kalem Ekle` maddesinin pencere açması (sayfa -1 kalıbı, `Kullanıcı Ekle` gibi); doğrulama: menüden açılan pencere sayfa yığınına girmiyor
- [x] 13.3 Üretimin mal girişi fişinin içine alınması — reçetesi olan satırda tüketilecek miktarların kaydetmeden önce listelenmesi; doğrulama: reçetesi olmayan satırda hiçbir şey düşmüyor ve hata da verilmiyor
- [x] 13.4 `hazır alındı` kaçış kapısı ve fişten geri alma; doğrulama: kutu işaretliyken bileşen düşmüyor, ters fiş hem girişi hem tüketimi geri alıyor, üretim kaydı listede kapatılmış görünüyor
- [x] 13.5 Masaüstü derleme ve dağıtım; doğrulama: `b.bat` ve `d.bat` hatasız çalışıyor, `build_err.txt` ve `deploy_err.txt` boş

> **13.3 ve 13.4 yeniden yazıldı.** Önce "Üretim kaydı ekranı" ve "Üretim kaydı
> listesi ve ters kayıtla iptal" idi. Üretimin ayrı ekranı kaldırıldı ve mal
> girişi fişinin içine alındı; sebebi ve neyin değiştiği `design.md` içindeki
> **Ek karar 15**'te yazılı.

## 14. Bütünlük kontrolü

- [x] 14.1 `gofmt -l`, `go build ./...`, `go vet ./...`; doğrulama: üçü de temiz
- [x] 14.2 `go test -p 1 ./...`; doğrulama: tüm testler yeşil, mevcut modüllerin testleri kırılmamış
- [x] 14.3 Her yeni kod dosyasının ROL ve KALIP başlığını ve başlıktan sonraki boş satırı taşıdığını denetle; doğrulama: başlıksız dosya yok ve `go doc` çıktısında başlık görünmüyor
- [x] 14.4 Uçtan uca senaryo: kalem aç → reçete yaz → mal girişi fişiyle on kalem gir → reçeteli kaleme giriş yap (üretim doğar) → fişi ters fişle kapat; doğrulama: her adımda bakiyeler elle hesaplanan değerle aynı
- [x] 14.5 Uçtan uca senaryo: eldekinden fazla çıkış → kalem eksi işaretine düşüyor → giriş fişi → işaret kalkıyor; doğrulama: "eksideki kalemler" süzgeci iki durumu da doğru gösteriyor
- [x] 14.6 `openspec validate "10-katalog-kalem-modeli" --strict`; doğrulama: yeşil ve her spec gereksinimi karşılanmış bir görevle eşleşiyor

## Workflow follow-up

- `docs/03-development-stages/` altına ekran kaydı yazılır (insan için tutulur,
  başka hiçbir işte okunmaz).
- Change arşivlenir: delta spec'ler ana spec'lere işlenir, klasör
  `openspec/changes/archive/` altına taşınır.
