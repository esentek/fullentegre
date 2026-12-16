# Tasks

Gereksinimler için `specs/`, yaklaşım için `design.md`.

## 1. Mimari karar

- [x] 1.1 `docs/02-architecture/adr/tr/0042-al-sat-kalem-turu.md` yazılıyor:
      dördüncü tür, hangi ADR-0041 maddelerinin düştüğü (üç değer · satılan
      nihai mal üretim bileşenidir) ve hangilerinin yürürlükte kaldığı
      (tek kayıt tipi · tür maliyet sınıfıdır · satılabilirlik ilandan
      doğar · dokuz context). Doğrulama: dosya `docs/.../README.md`
      indeksine ekli ve iki madde adıyla sayılmış.
- [x] 1.2 ADR-0041'in **başına** hangi maddenin ADR-0042'ye taşındığı
      yazılıyor; gövdesine dokunulmuyor. Doğrulama: ADR-0041'in ilk
      satırlarında ADR-0042 başvurusu var, "Üç değer" tablosu yerinde
      duruyor.
- [x] 1.3 `docs/01-domain-design/05-sozluk/05-sozluk.md` Katalog bölümüne
      `al-sat bileşeni` / `ResaleGood` maddesi ekleniyor ve `al-sat kalem`
      ifadesi "reçetesi olmayan kalem" olarak düzeltiliyor. Doğrulama:
      sözlükte iki terim ayrı maddede ve birbirine karışmıyor.

## 2. Veritabanı

- [x] 2.1 `modules/catalog/migrations/014_item_type_resale_good.up.sql`
      yazılıyor: `ck_items_type` kısıtı düşürülüp dört değerle yeniden
      kuruluyor. Doğrulama: `resale_good` türünde satır eklenebiliyor,
      tanımsız bir değer reddediliyor.
- [x] 2.2 `014_item_type_resale_good.down.sql` yazılıyor: önce
      `resale_good` satırları `production_component`'e çevriliyor, sonra
      kısıt üç değere döndürülüyor. Doğrulama: up → down → up sırası
      hatasız koşuyor.

## 3. Domain

- [x] 3.1 `internal/domain/item_type.go` içine `TypeResaleGood` sabiti ve
      açıklama yorumu ekleniyor; `AllItemTypes` sırası üretim · al-sat ·
      sarf · işletme olarak yeniden yazılıyor. Dosya başlığı (ROL/KALIP)
      korunuyor. Doğrulama: `Valid()` dördünü kabul ediyor.
- [x] 3.2 Türün Türkçe karşılığı ve ekran açıklaması domain'de
      tanımlanıyor; masaüstü kendi listesini tutmuyor. Doğrulama:
      `go build ./...` geçiyor, dört değerin karşılığı tek yerden geliyor.
- [x] 3.3 `internal/domain/domain_test.go` içine iki test: `resale_good`
      geçerli, tanımsız değer `catalog.item_type_invalid` veriyor.
      Doğrulama: `go test ./modules/catalog/internal/domain/` geçiyor.

## 4. Kalem listesi tür süzgeci

- [x] 4.1 `ListItemsRequest` tür süzgeci dört değeri kabul ediyor; var
      olan süzgeç mantığı değişmiyor. Doğrulama: `item_type=resale_good`
      ile yalnız o türden kalemler dönüyor.
- [x] 4.2 `openapi.yaml` içindeki `item_type` enum'u dördüncü değeri
      taşıyor. Doğrulama: `go test -run TestOpenAPI ./cmd/server/` geçiyor.
- [x] 4.3 Kalem listesi sorgusu için test: al-sat bileşeni süzgeci yalnız
      o türü getiriyor, sayaç süzülmüş toplamı veriyor. Doğrulama:
      `go test ./modules/catalog/internal/application/query/` geçiyor.

## 5. Ana kalem listesi tür süzgeci

- [x] 5.1 `application/port.go` içindeki `GroupsWithItems` imzası tür
      parametresi alıyor; `ListItemGroupsRequest` içine `item_type`
      süzgeci giriyor. Dosya başlıkları korunuyor. Doğrulama:
      `go build ./...` geçiyor.
- [x] 5.2 `postgres/item_repository.go` içindeki kategori sorgusuna
      `EXISTS` koşulu ekleniyor; sayfalama ve `COUNT(*) OVER ()` aynı
      sorguda kalıyor. Doğrulama: süzgeç uygulanınca sayaç süzülmüş
      kategori sayısını veriyor, sonraki sayfa boş gelmiyor.
- [x] 5.3 `openapi.yaml` ana kalem listesi ucuna `item_type` parametresi
      ekleniyor. Doğrulama: `TestOpenAPI` geçiyor.
- [x] 5.4 Gerçek PostgreSQL ile test: altında bir al-sat bir üretim
      bileşeni olan kategori al-sat süzgecinde görünüyor, hepsi üretim
      bileşeni olan kategori görünmüyor. Doğrulama:
      `go test ./modules/catalog/internal/infrastructure/postgres/` geçiyor.

## 6. Masaüstü — kalem formu

- [x] 6.1 `itemeditform.cpp` içine dördüncü radyo düğmesi ve açıklaması
      ekleniyor; sıra üretim · al-sat · sarf · işletme. Doğrulama: form
      dört seçenek gösteriyor, her birinin açıklaması altında.
- [x] 6.2 Al-sat bileşeni seçilince kalem reçetesi ve ana kalem cinsinden
      toplam kutuları görünür kalıyor; hiçbir kutu türe göre
      gizlenmiyor. Doğrulama: ekran testi geçiyor.
- [x] 6.3 Ekran testi: `tests/ekran_testleri.cpp` içine iki test — form
      dört tür taşıyor ve sırası doğru; al-sat seçiliyken reçete kutusu
      görünür. Doğrulama: `ekran_testleri.exe` sıfır hatayla çıkıyor.

## 7. Masaüstü — Asıl Kalemler süzgeç kartı

- [x] 7.1 `itemlistpage.cpp` süzgeçleri tek `#kart` içine alınıyor;
      satıcı seçimi kartın üst kenarında duruyor, içinde ANA KALEM →
      BİLEŞEN TÜRÜ → ARA sırası. Doğrulama: kart tek, içinde üç alan bu
      sırada.
- [x] 7.2 Tür süzgeci kutusu dört değeri ve `Hepsi` seçeneğini taşıyor;
      etiketi `BİLEŞEN TÜRÜ`. Doğrulama: seçim listeye uygulanıyor.
- [x] 7.3 Ekran testi: süzgeçler tek kartta ve sabit sırada, satıcı kartın
      dışında. Doğrulama: `ekran_testleri.exe` geçiyor.

## 8. Masaüstü — Ana Kalemler süzgeç kartı

- [x] 8.1 `itemgrouppage.cpp` içine tür süzgeci ekleniyor ve süzgeçler
      tek `#kart` içine alınıyor; satıcı üstte, içinde TÜR → ARA.
      Doğrulama: kart tek, iki alan bu sırada.
- [x] 8.2 Tür süzgeci isteğe `item_type` olarak gidiyor ve liste
      yenileniyor. Doğrulama: al-sat seçilince yalnız o türden kalem
      taşıyan kategoriler listeleniyor.
- [x] 8.3 Süzgeç kutusunun ipucunda "altında bu türden en az bir kalem
      olan ana kalemler" yazıyor. Doğrulama: ipucu ekranda görünüyor.
- [x] 8.4 Ekran testi: tür süzgeci kartın içinde, satıcıdan sonra ve
      aramadan önce. Doğrulama: `ekran_testleri.exe` geçiyor.

## 9. Uçtan uca doğrulama

- [x] 9.1 Canlı sunucuda: al-sat bileşeni türünde kalem açılıyor, reçete
      yazılıyor, stok giriliyor, iki listede süzgeçle bulunuyor,
      raporlarda görünüyor. Doğrulama: her adımın sayısı beklenenle
      eşit.
- [x] 9.2 Bütün katalog ve sunucu testleri koşuyor. Doğrulama:
      `go test ./modules/catalog/... ./cmd/server/...` sıfır hatayla
      bitiyor.
- [x] 9.3 `docs/03-development-stages/04-kalemler-yonetimi/` altına aşama
      kaydı yazılıyor. Doğrulama: dosya adı ve yeri kullanıcıyla
      onaylanmış, dört tür ve iki süzgeç kartı anlatılmış.

## Workflow follow-up

- Kullanıcı ekranlarda tıklayıp gözden geçiriyor.
- Change arşivleniyor ve delta spec'ler ana spec'lere işleniyor.
