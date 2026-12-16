# Tasks

Gereksinimler için `specs/`, yaklaşım için `design.md`.

## 1. Mimari karar ve sözlük

- [x] 1.1 `docs/02-architecture/adr/tr/0043-urun-kaydi.md` yazılıyor: ürün
      Katalog'da ayrı kayıt, stoğu saklanmıyor, kategorisi ana kalemden
      ayrı. ADR-0041'in hangi maddesinin düştüğü (ürün ayrı bir kayıt
      değil) ve hangilerinin yürürlükte kaldığı sayılıyor. Doğrulama:
      dosya ADR indeksine ekli.
- [x] 1.2 ADR-0041'in başına `Değişen madde:` notu ekleniyor; gövdesine
      dokunulmuyor. Doğrulama: ADR-0041 ilk satırlarında ADR-0043
      başvurusu var, "ürün" maddesinin gövdesi yerinde.
- [x] 1.3 `docs/01-domain-design/05-sozluk/05-sozluk.md`: `ürün` maddesi
      üç anlamıyla yeniden yazılıyor ve `ana kalem · kalem türü · ürün
      kategorisi` ayrımı ekleniyor. Doğrulama: üç terim ayrı satırda,
      birbirine karışmıyor.

## 2. Veritabanı

- [x] 2.1 `015_product_categories.up/down.sql`: ad, üst kategori, satıcı;
      aynı üst altında ad tekilliği için benzersiz indeks. Doğrulama:
      aynı üst altında ikinci kez aynı ad reddediliyor, farklı üst altında
      kabul ediliyor.
- [x] 2.2 `016_products.up/down.sql`: satış başlığı zorunlu, satış fiyatı
      `numeric(18,4)`, kategori ve marka başvuruları. Doğrulama: başlıksız
      satır reddediliyor.
- [x] 2.3 `017_product_items.up/down.sql`: ürün, kalem, miktar; `product_id`
      cascade, `item_id` kısıtlı. Doğrulama: up → down → up hatasız
      koşuyor.

## 3. Domain — kategori

- [x] 3.1 `internal/domain/product_category.go`: `ProductCategory`,
      `NewProductCategory`. Dosya başlığı (ROL/KALIP) yazılıyor.
      Doğrulama: ad boşken `catalog.product_category_name_required`.
- [x] 3.2 Döngü denetimi: bir kategori kendi alt ağacındaki kategoriyi üst
      alamıyor. Doğrulama: doğrudan ve dolaylı döngü için iki birim testi
      geçiyor.
- [x] 3.3 `internal/domain/domain_test.go` içine kategori testleri: zorunlu
      alanlar, satıcı kimliği, döngü. Doğrulama:
      `go test ./modules/catalog/internal/domain/` geçiyor.

## 4. Domain — ürün

- [x] 4.1 `internal/domain/product.go`: `Product`, `ProductItemLink`,
      `NewProduct`. Satış başlığı zorunlu, en az bir kalem bağı zorunlu.
      Dosya başlığı yazılıyor. Doğrulama: başlıksız ve bağsız istek ayrı
      hata kodlarıyla reddediliyor.
- [x] 4.2 `internal/domain/errors.go` içine ürün ve kategori hata
      yapıcıları. Doğrulama: her kodun Türkçe mesajı var.
- [x] 4.3 Ürün birim testleri: zorunlu alanlar, bağ miktarının sıfırdan
      büyük olması, satıcı kimliği. Doğrulama: domain paketi geçiyor.

## 5. Application — kategori

- [x] 5.1 `application/port.go` içine `ProductCategoryRepository` outbound
      port'u. Doğrulama: `go build ./...` geçiyor.
- [x] 5.2 `command/create_product_category_handler.go`,
      `update_product_category_handler.go`,
      `delete_product_category_handler.go`. Adlandırma ADR-0040'a uygun.
      Doğrulama: üç dosya da `<UseCase>Handler` kalıbında.
- [x] 5.3 `query/list_product_categories_handler.go`: ağaç ve ürün sayısı.
      Doğrulama: alt kategorileri olan kategori çocuklarıyla dönüyor.
- [x] 5.4 Kategori handler testleri: silme ürünleri kategorisiz bırakıyor,
      alt kategoriler de kategorisiz kalıyor, başka satıcının kategorisi
      üst seçilemiyor. Doğrulama: `application/command` ve `query`
      paketleri geçiyor.

## 6. Application — ürün

- [x] 6.1 `application/port.go` içine `ProductRepository` outbound port'u.
      Doğrulama: `go build ./...` geçiyor.
- [x] 6.2 `application/response.go` içine `ProductRow`, `ProductDetail`,
      `ProductListResponse`. Stok alanı hesaplanan değer olarak
      belgeleniyor. Doğrulama: yanıt tipleri tek yerde.
- [x] 6.3 `command/create_product_handler.go` ve
      `update_product_handler.go`: satış alanları ve kalem bağları.
      Doğrulama: bağsız istek reddediliyor.
- [x] 6.4 `command/delete_product_handler.go`: ürün siliniyor, kalem ve
      defteri durmaya devam ediyor. Doğrulama: silme sonrası kalemin
      bakiyesi değişmiyor.
- [x] 6.5 `query/list_products_handler.go`: süzgeç, sayfalama ve **stok
      hesabı**. Bakiyeler tek sorguda toplu okunuyor; ürün başına sorgu
      açılmıyor. Doğrulama: iki kaleme bağlı üründe en kısıtlı kalem
      belirliyor.
- [x] 6.6 `query/get_product_handler.go`: tek ürün, bağlı kalemleriyle.
      Doğrulama: bağ miktarları yanıtta.
- [x] 6.7 Ürün handler testleri: stok bağlı kalemden geliyor, kaleme giriş
      yapılınca ürün stoğu değişiyor, bir kaleme iki ürün bağlanabiliyor,
      başka satıcının kalemi bağlanamıyor. Doğrulama: `query` ve
      `command` paketleri geçiyor.

## 7. Infrastructure

- [x] 7.1 `postgres/product_category_repository.go`: dosya başlığı,
      kayıt sahipliği her sorguda. Doğrulama: başka satıcının kategorisi
      okunamıyor.
- [x] 7.2 `postgres/product_repository.go`: ürün ve bağları tek işlemde
      yazılıyor; bir bağ yazılamazsa hiçbiri yazılmıyor. Doğrulama:
      gerçek PostgreSQL ile test geçiyor.
- [x] 7.3 Kalem silme engeline dördüncü madde: kalem bir ürüne bağlıysa
      silme reddediliyor ve hangi ürüne bağlı olduğu mesajda yazıyor.
      Doğrulama: 409 dönüyor, ürün adı mesajda.
- [x] 7.4 Gerçek PostgreSQL testleri: kategori ağacı ve döngü, ürün +
      bağların tek işlemde yazılması, ürün silinince kalemin kalması.
      Doğrulama:
      `go test ./modules/catalog/internal/infrastructure/postgres/` geçiyor.

## 8. API

- [x] 8.1 `internal/api/server.go` içine ürün ve kategori rotaları;
      `pkg/httpserver.Serve[I,O]` ile bağlanıyor. Doğrulama: rota tablosu
      tek dosyada.
- [x] 8.2 `module.go` içinde handler'lar kuruluyor; `main.go` `internal/`
      import etmiyor. Doğrulama: `go build ./...` ve
      `go test ./modules/ -run TestArch` geçiyor.
- [x] 8.3 `openapi.yaml`: ürün ve kategori uçları, şemaları ve örnekleri.
      Doğrulama: `go test -run TestOpenAPI ./cmd/server/` geçiyor.

## 9. Masaüstü — menü ve kategoriler

- [x] 9.1 `mainwindow.cpp`: `Ürün Yönetimi` menü ağacı, `Kalemler
      Yönetimi`'nin kardeşi olarak. Doğrulama: altı madde doğru sırada ve
      doğru seviyede.
- [x] 9.2 `apiclient`: ürün ve kategori uçları. Doğrulama: her uç için bir
      çağrı var.
- [x] 9.3 Ürün kategorileri sayfası: ağaç listesi, ekle, düzelt, sil.
      Süzgeç kartı kalem sayfalarıyla aynı kalıpta. Doğrulama: alt
      kategori açılıyor, silme onayı kaç ürünü etkileyeceğini yazıyor.
- [x] 9.4 Ekran testi: kategori ağacı çiziliyor, döngü uyarısı görünüyor.
      Doğrulama: `ekran_testleri.exe` sıfır hatayla çıkıyor.

## 10. Masaüstü — ürün ekleme ve listesi

- [x] 10.1 Tekil Ürün Ekle formu: satış başlığı, açıklama, satış fiyatı,
      KDV, marka, kategori, barkod. Altta tek düğme şeridi:
      `İptal` · `Sadece Sisteme Ekle`. Doğrulama: başlıksız kayıt
      engelleniyor.
- [x] 10.2 Kalem bağlama bölümü: `componentpickerdialog` yeniden
      kullanılıyor, seçilen kalem miktarıyla satıra giriyor. Doğrulama:
      bağsız kayıt engelleniyor.
- [x] 10.3 Ana Ürünler sayfası: satıcı şeridi + süzgeç kartı (kategori,
      ara), tablo. Kolonlar: ürün · kategori · bağlı kalem · stok · satış
      fiyatı · işlemler. Doğrulama: stok bağlı kalemin bakiyesiyle eşit.
- [x] 10.4 Satır İşlemler menüsü: güncelle, sil. Silme onayı neyin
      kalacağını yazıyor. Doğrulama: ürün silinince kalem listede duruyor.
- [x] 10.5 Ekran testleri: ürün formu zorunlu alanları işaretliyor, ürün
      listesi kolonları ve süzgeç kartı sabit sırada. Doğrulama:
      `ekran_testleri.exe` geçiyor.

## 11. Masaüstü — bekleyen iki sayfa

- [x] 11.1 `Çoklu Ürün Ekle` sayfası: başlık ve neyin eksik olduğunu
      anlatan metin. Doğrulama: menüden açılıyor, boş pencere çıkmıyor.
- [x] 11.2 `Satıcı / Pazaryeri Ürünleri` sayfası: başlık ve açıklama —
      ilanların pazaryerinde durduğu, henüz çekilemediği, hangi işle
      geleceği. Doğrulama: metin "boş liste" gibi okunmuyor.

## 12. Uçtan uca doğrulama

- [x] 12.1 Canlı sunucuda: kategori ağacı kuruluyor, ürün açılıp kaleme
      bağlanıyor, listede stok bağlı kalemden görünüyor, kaleme giriş
      yapılınca ürün stoğu değişiyor, ürün silinince kalem duruyor.
      Doğrulama: her adımın sayısı beklenenle eşit.
- [x] 12.2 Bütün katalog ve sunucu testleri koşuyor. Doğrulama:
      `go test ./modules/catalog/... ./cmd/server/...` sıfır hatayla
      bitiyor.
- [x] 12.3 `docs/03-development-stages/06-urun-yonetimi/01-temel-tasarim.md`
      yazılıyor: ürün nedir, kalemden farkı, üç kategori kavramının
      ayrımı, altı sayfanın ne yaptığı, ikisinin neden beklediği.
      Doğrulama: dosya yerinde ve ADR-0043'e bağlı.

## Workflow follow-up

- Kullanıcı ekranlarda tıklayıp gözden geçiriyor.
- Change arşivleniyor ve delta spec'ler ana spec'lere işleniyor.
