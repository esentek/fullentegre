# Tasks

Sıra bağımlılığa göre: önce domain kuralı (veritabanısız sınanabilir), sonra
şema, sonra depo, sonra uygulama, sonra uç, en son masaüstü ve veri yüklemesi.

## 1. Domain — çözüm kuralı

- [x] 1.1 `internal/domain/category_mapping.go` içine çözüm durumu tipini ekle:
      dört değer (`resolved`, `default`, `unavailable`, `manual`), geçerlilik
      denetimi ve bilinmeyen değer için hata üreteci. Dosya başlığı (ROL/KALIP)
      güncellenir.
- [x] 1.2 Eşleşme tipine öznitelik kimliği, öznitelik adı, değer kimliği, değer
      adı ve durum alanlarını ekle. Yapıcıda koşulsuz satır için kimliklerin
      sıfır olduğunu, koşullu satır için ikisinin birden dolu olduğunu doğrula.
      Hedefin boş olmasına yalnız `unavailable` ve `manual` durumlarında izin
      ver.
- [x] 1.3 Uç kategori uyarısı için tip ve yapıcı ekle (kaynak pazaryeri, kaynak
      kategori, metin). Boş metin reddedilir.
- [x] 1.4 Çözüm fonksiyonunu yaz: bir uç kategorinin bütün eşleşme satırlarını,
      ürünün öznitelik değerlerini ve uyarıyı alıp pazaryeri başına tek sonuç
      üretir. Kural: değeri tutan satır kazanır; yoksa koşulsuz satır döner ve
      kategoride koşullu satır varsa durum `default` olur; kaynağın sunmadığı
      değer verilmişse sonuç üretilmez ve geçersiz değer bildirilir.
- [x] 1.5 Hedefi boş satır ile hiç satırı olmayan pazaryerinin ayrı sonuçlar
      ürettiğini garanti et: biri "karşılığı yok", diğeri "eşleşmesiz".
- [x] 1.6 Domain testleri: her çözüm durumu için ayrı test; değer uyan, değer
      verilmeyen, geçersiz değer verilen, koşulsuz kategori, hedefi boş satır,
      hiç satırı olmayan pazaryeri, uyarının kesin eşleşmeyi değiştirmediği.
- [x] 1.7 Yanlış kurulmuş eşleşmenin yapıcıdan geçmediğini sınayan testler:
      öznitelik kimliği dolu değer kimliği boş, hedefi boş `resolved` satır,
      bilinmeyen durum.

## 2. Şema

- [x] 2.1 `migrations/020_conditional_category_mappings.up.sql`: eşleşme
      tablosuna beş kolonu ekle, birincil anahtarı öznitelik kimliği ve değer
      kimliğini içerecek şekilde değiştir, `target_external_id` kolonunu boş
      olabilir yap. Mevcut satırlar anahtar değiştiği için siliniyor; veri
      dosyadan yeniden yüklenecek.
- [x] 2.2 Aynı migration içinde uyarı tablosunu kur: kaynak pazaryeri, kaynak
      kategori, metin, güncelleme zamanı. Anahtar `(kaynak pazaryeri, kaynak
      kategori)`.
- [x] 2.3 `020_conditional_category_mappings.down.sql`: eklenen kolonları ve
      uyarı tablosunu kaldır, anahtarı eski hâline döndür.
- [x] 2.4 Migration testi: yukarı ve aşağı adımın ikisi de çalışıyor, kolonlar ve
      anahtar bekleneni veriyor, uyarı tablosu kuruluyor.

## 3. Port ve depo

- [x] 3.1 `internal/application/port.go` içindeki eşleşme depo arayüzünü
      güncelle: tek kategori için ve kimlik listesi için okuma, uyarıları toplu
      okuma, eşleşme ve uyarıları tek işlemde yazma.
- [x] 3.2 `internal/infrastructure/postgres/category_mapping_repository.go`
      içinde yeni kolonları okuyan ve yazan karşılayıcıyı yaz. Toplu okuma tek
      sorguda, kimlik listesiyle. Dosya başlığı güncellenir.
- [x] 3.3 Yazma işlemini tek veritabanı işlemine al: eşleşmeler ve uyarılar
      birlikte yazılır, biri düşerse ikisi de yazılmaz.
- [x] 3.4 Depo testleri (gerçek veritabanı): koşullu ve koşulsuz satırların
      birlikte saklanması, aynı verinin ikinci yüklemesinde satır sayısının
      artmaması, toplu okumanın yalnız istenen kimlikleri döndürmesi, bir satır
      bozukken hiçbir şeyin yazılmaması.
- [x] 3.5 Kayıt sahipliği denetimi: eşleşme kurulum geneli bir veri olduğu için
      satıcı kimliği taşımıyor; bunun bilinçli olduğunu dosya başlığında yaz ve
      satıcı kimliğinin yalnız hangi pazaryerlerinin sorulacağını belirlediğini
      testle göster.

## 4. Veri dosyası

- [x] 4.1 `internal/infrastructure/seed/category_mapping_csv.go` okuyucusuna beş
      yeni kolonu ekle. Kolonlar ada göre bulunuyor; eksik kolon açıkça
      bildiriliyor.
- [x] 4.2 Uyarı dosyası için ikinci bir okuyucu yaz. Dosya yolu boşsa uyarı
      okunmuyor.
- [x] 4.3 Sıfır öznitelik kimliğinin kaynakta kullanılmadığı varsayımını
      koruyacak denetimi ekle: veride `attribute_id` sıfır ama değer kimliği
      doluysa yükleme reddedilir.
- [x] 4.4 Okuyucu testleri: beş kolonlu dosya, eksik kolon, bozuk satır, boş
      dosya, sıfır kimlik çakışması, uyarı dosyası okunması.
- [x] 4.5 `seed/README.md` dosya biçimini yeni kolonlarla ve uyarı dosyasıyla
      birlikte yeniden yaz. Örnek dosyayı güncelle.

## 5. Uygulama katmanı

- [x] 5.1 `internal/application/response.go` içindeki eşleşme görünümüne durum,
      gereken öznitelik ve uyarı alanlarını ekle. `matched` alanı kalıyor.
- [x] 5.2 `internal/application/query/list_category_tree_handler.go` içinde
      seviyedeki uç kategorilerin eşleşmelerini ve uyarılarını toplu oku, çözüm
      fonksiyonunu uygula, sonucu görünüme çevir.
- [x] 5.3 Kaynak pazaryerinin hedef listesine girmediği kuralını koru; bu
      change'den önce düzeltildi, testi duruyor.
- [x] 5.4 `import_category_mappings_handler.go` içinde kuralları ve uyarıları
      birlikte yaz, yazılan satır sayılarını ayrı ayrı döndür.
- [x] 5.5 Ürün yazan iki handler'da (`create_product_handler.go`,
      `update_product_handler.go`) seçilen kategorinin koşullu olup olmadığına
      bak; koşulluysa ve değer gelmemişse kaydı reddetme, durumu `default`
      bırak.
- [x] 5.6 Uygulama testleri: seviyede çözüm durumlarının doğru taşınması, toplu
      okumanın tek çağrıda yapıldığı, uyarının satıra iliştiği, bağlı olmayan
      pazaryerinin hiç sorulmadığı.
- [x] 5.7 Yükleme testleri: kurallar ve uyarılar birlikte yazılıyor, bozuk veri
      yüklemeyi tamamen durduruyor.

## 6. Uç ve sözleşme

- [x] 6.1 `openapi.yaml` içindeki eşleşme şemasına `status`,
      `required_attribute` ve `note` alanlarını ekle. Yeni uç eklenmiyor.
- [x] 6.2 `cmd/server/openapi_test.go` uyum testini güncelle: yeni alanlar
      yanıtta var, şemada tanımlı, sarkan referans yok.
- [x] 6.3 `guards` tablosunun değişmediğini doğrula; yeni önek eklenmediği için
      satır eklenmiyor. Jetonsuz isteğin hâlâ reddedildiğini testle göster.

## 7. Masaüstü

- [x] 7.1 `smartcategorybrowser.cpp` eşleşme kolonunda çözüm durumunu göster:
      kesin, varsayılan, karşılığı yok, elle seçim. Dört durum görsel olarak
      ayrılır.
- [x] 7.2 Uyarısı olan satırda uyarı metnini göster.
- [x] 7.3 Varsayılan durumda hangi özniteliğin beklendiğini yaz.
- [x] 7.4 `producteditform.cpp` içinde seçilen kategori koşulluysa gereken
      özniteliği yaz.
- [x] 7.5 Ekran testleri: dört durumun ayrı çizildiği, uyarının göründüğü,
      gereken özniteliğin yazıldığı, durumu olmayan eski yanıtın ekranı
      kırmadığı.
- [x] 7.6 Testlerin gerçekten koruduğunu kanıtla: durum ayrımını kaldır, test
      kırmızıya dönsün, sonra geri al.

## 8. Veri yüklemesi ve uçtan uca

- [x] 8.1 Eşleşme dosyasını yeni kolonlarla üret: koşulsuz satırlar, öznitelik
      kuralları ve durumlar. Uyarı dosyasını üret.
- [x] 8.2 Üretilen dosyayı doğrula: her kaynak kimliği ağaçta ve uç kategori,
      her hedef kimliği karşı ağaçta ve uç kategori, durum değerleri geçerli,
      koşullu satırlarda öznitelik ve değer dolu.
- [x] 8.3 Geliştirme veritabanına yükle ve kapsamı say: kaç uç kategori, kaç
      koşullu satır, kaç uyarı, hangi pazaryeri kaç satır.
- [x] 8.4 Uçtan uca test (gerçek veritabanı): koşullu kategoride değer
      verildiğinde doğru hedef, verilmediğinde varsayılan, geçersiz değerde
      hata, uyarısı olan kategoride uyarının gelmesi.
- [x] 8.5 Canlı uçtan doğrula: koşullu bir kategorinin yanıtında durum, gereken
      öznitelik ve uyarı alanları geliyor; koşulsuz kategoride durum kesin.
- [x] 8.6 Masaüstünü derle ve çalıştır, kategoriler ekranında dört durumu gör.

## 9. Kayıt

- [x] 9.1 Tam Go takımını çalıştır (`go test -p 1 -timeout 25m ./...`), ekran
      testlerini çalıştır, `go build` · `go vet` · `gofmt -l` temiz olsun.
- [x] 9.2 `docs/03-development-stages/06-urun-yonetimi/` altına geliştirme
      aşaması kaydını yaz.

## 10. Dört pazaryerinin ağacı (ADR-0047)

Trendyol seçim ağacı olarak kalıyor; diğer üçü doğrulama için çekiliyor.
Değişiklik defterinde pazaryeri kolonu zaten var, migration gerekmiyor.

- [x] 10.1 Kimlik çözümleme port'u: bir pazaryerine bağlı aktif bir hesabın
      kimlik bilgilerini veren arayüz. Hiç bağlantı yoksa bunu açıkça
      bildirir — boş kimlik dönmez.
- [x] 10.2 Hepsiburada kategori istemcisi: sayfalı `get-all-categories`,
      Basic auth + User-Agent. Sayfalama döngüsü eksiksiz; son sayfa
      sessizce düşmez. Dosya başlığı (ROL/KALIP) yazılır.
- [x] 10.3 Pazarama kategori istemcisi: jeton alıp `getCategoryTree`.
      Kök kategorinin boş üst kimliği (`00000000-...`) boşa çevrilir.
- [x] 10.4 n11 kategori istemcisi: REST `GET /cdn/categories`, kimlik
      `appKey` ve `appSecret` başlıklarında. Ağacın tamamı tek istekte
      geliyor; iç içe yanıt düzleştiriliyor ve `subCategories` null olan
      düğüm uç sayılıyor. (Önce SOAP `CategoryService` ile yazılmıştı;
      n11 o servisi kapattığı için REST'e geçildi — 13.4.)
- [x] 10.5 İstemci testleri (sahte sunucu): her biri için yanıt çözümleme,
      sayfalama, kimlik eksik, yetkisiz, bozuk gövde.
- [x] 10.6 Senkron dört pazaryerini dolaşır; biri düşerse diğerleri devam
      eder. Her pazaryeri kendi sonucunu taşır: kategori sayısı, değişiklik
      sayısı ya da neden çekilemediği.
- [x] 10.7 Senkron sonucunu saklayan yapı: son çekim zamanı, sonuç, hata
      sebebi. Ekran "bağlantı yok" ile "çekilemedi"yi ayırt edebilsin.
- [x] 10.8 Senkron testleri: bir pazaryeri düşerken diğerlerinin yazılması,
      bağlantısız pazaryerinin sessizce geçilmemesi.

- [x] 10.9 Senkron takvimi: her pazaryerinin kendi aralığı. n11 HAFTADA
      BİR ve GECE çekiliyor (ADR-0047 §7); diğerleri günde bir.
- [x] 10.10 Takvim testleri: n11 gündüz çekilmiyor, haftası dolmadan
      çekilmiyor, diğerleri etkilenmiyor.

## 11. Kırık eşleşme (ADR-0047 §4)

- [x] 11.1 Domain: hedefi hedef ağaçta bulunmayan eşleşmenin kırık
      sayılması. Durum HESAPLANIYOR, saklanmıyor.
- [x] 11.2 Depo: bir uç kategorinin eşleşmelerini hedef ağaçla birlikte
      okuyan sorgu. Satır başına sorgu açılmaz.
- [x] 11.3 Seviye sorgusu kırık eşleşmeyi kendi durumuyla döndürür;
      eşleşme SİLİNMEZ.
- [x] 11.4 Domain testleri: hedefi silinmiş eşleşme kırık dönüyor, hedefi
      duran eşleşme etkilenmiyor, kırık eşleşme tablodan silinmiyor.
- [x] 11.5 Uçtan uca test: hedef ağaçtan kategori silinince eşleşmenin
      kırık görünmesi.

## 12. Pazaryeri kategori bildirimi ekranı

- [x] 12.1 Kategori sayacı başlık satırından çıkıp yol şeridine giriyor:
      `Tüm Kategoriler (16 kategori)`.
- [x] 12.2 `Kategori Ayarları`nın yanına `Pazaryeri Kategori Bildirimi`
      düğmesi. Okunmamış değişiklik varsa sayısı düğmede görünür.
- [x] 12.3 Bildirim penceresi: solda pazaryeri menüsü (Trendyol,
      Hepsiburada, n11, Pazarama), sağda o pazaryerinin değişiklikleri.
- [x] 12.4 Her pazaryeri sekmesi son çekim zamanını ve sonucunu yazar;
      "bağlantı yok" ile "çekilemedi" ayrı görünür.
- [x] 12.5 Yeni kategori gelmişse eşleştirme gerektiğini söyleyen uyarı
      penceresinin üstünde durur.
- [x] 12.6 Ekran testleri: dört sekme, boş sekme, çekilememiş pazaryeri,
      okunmamış sayacı, uyarının görünmesi.
- [x] 12.7 Testlerin koruduğunu kanıtla: bir ayrımı kaldır, test kırmızıya
      dönsün, geri al.

## 13. Uçtan uca ve kayıt

- [x] 13.1 Dört ağacı canlı geliştirme veritabanına çek, sayıları doğrula.
      Trendyol 3866 (3360 uç), Hepsiburada 5575 (4783 uç), n11 4351
      (3686 uç) çekildi. Pazarama bağlantısı olmadığı için çekilmedi ve
      bu ayrı görünüyor.
- [x] 13.2 Tam Go takımı ve ekran testleri temiz.
- [x] 13.3 `docs/03-development-stages/06-urun-yonetimi/02-kategori-kaynagi.md`
      altına tarihli bölüm.
- [x] 13.4 n11 kategori istemcisi REST'e geçirildi. Sebep: n11 ürün ve
      kategori SOAP servislerini 25 Ocak 2025'te kapattı; `CategoryService`
      bu yüzden `category bulunamadı` dönüyordu. Desteklenen yol
      `GET https://api.n11.com/cdn/categories` ve ağacın tamamını tek
      istekte veriyor (kimlik `appKey` + `appSecret` başlıklarında).
      Gezinme, `seen` haritası, 20.000 sınırı ve çağrı arası bekleme
      düştü. Canlıda 4351 kategori (3686 uç, 78 kök) çekildi; n11'in
      hedefli 3679 eşleşmesinin tamamı ağaçta bulundu, kırık yok.
      668 çağrı gerekçesi düştüğü için ADR-0047 §7 yerinde düzeltildi:
      n11 da diğer üçü gibi her gece çekiliyor, gece kuralı duruyor.
