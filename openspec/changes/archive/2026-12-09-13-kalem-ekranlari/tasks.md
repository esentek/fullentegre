# Tasks

Üç parça tek change'de: kalem silme, ana kalem adı seçimi, satır ve
liste düzeltmeleri. Üçü de aynı iki ekrana dokunuyor.

## A · Kalem silme ve Kalemler listesi

### A1 · Domain

- [x] 1.1 `domain/errors.go`: `ErrKalemHareketiVar` (`catalog.item_has_movements`)
- [x] 1.2 `domain/errors.go`: `ErrKalemBilesenOlarakKullaniliyor`
      (`catalog.item_in_use_as_component`), mesaj üst kalemin adını taşıyor

### A2 · Application

- [x] 2.1 `application/port.go`: `ItemRepository.Delete(ctx, sellerID, itemID)`
- [x] 2.2 `application/port.go`: `CompositionRepository.ParentNames(ctx,
      sellerID, componentItemID)` — bu kalemi kullanan kalemlerin adları
- [x] 2.3 `application/command/delete_item_handler.go`: satıcı kimliği
      denetimi, iki engelin sırayla sorulması
- [x] 2.4 Command testleri: silinen kalem, hareketli kalem, bileşen olarak
      kullanılan kalem, satıcısız istek, başka satıcının kalemi

### A3 · Infrastructure

- [x] 3.1 `postgres/item_repository.go`: `Delete` — tek işlemde içerik
      satırları, özellikler ve kalem
- [x] 3.2 `postgres/composition_repository.go`: `ParentNames`
- [x] 3.3 Gerçek PostgreSQL ile silme testleri

### A4 · API ve sözleşme

- [x] 4.1 `internal/api/server.go`: `g.Delete("/items/:id", …)`
- [x] 4.2 `module.go`: handler kurulumu
- [x] 4.3 `openapi.yaml`: `delete` işlemi ve hata kodları
- [x] 4.4 `openapi_test.go` uyum testi geçiyor

### A5 · Masaüstü — Kalemler listesi

- [x] 5.1 `apiclient`: `deleteCatalogItem`
- [x] 5.2 Sayfa stili tek kural tablosundan; satır yüksekliği ve yazı boyu
      okunur hâle geliyor
- [x] 5.3 Kolon genişlikleri: ad esniyor, geri kalanı içeriğe göre;
      değer kırpılmıyor
- [x] 5.4 Her satırın sonunda `Güncelle` ve `Sil`; `İşlem` kolonu
- [x] 5.5 `Düzelt` üst çubuktan kalkıyor; `Hareket Girişi` seçime bağlı kalıyor
- [x] 5.6 `Güncelle` kalemi var olan `ItemEditForm::duzelt` formunda açıyor
- [x] 5.7 `Sil` onay soruyor; sunucu reddederse sebep kullanıcıya gösteriliyor
- [x] 5.8 Silme başarılıysa liste tazeleniyor, sayfa numarası korunuyor

### A6 · Doğrulama

- [x] 6.1 `gofmt` · `go vet` · test takımı

      NOT: `modules/catalog/...` paketinin TAMAMI tek koşuda bitmiyor —
      her test kendi PostgreSQL konteynerini açıyor ve paket Go'nun 10
      dakikalık varsayılan sınırını aşıyor. Bu turdan bağımsız, var olan
      bir sorun. Silme testi ayrı koşuldu ve geçti.
- [x] 6.2 Masaüstü derleme ve ekranda elle kontrol

## B · Ana kalem adı seçimi

### B1 · Application

- [x] 1.1 `application/port.go`: `ItemRepository.RootNames(ctx, sellerID,
      search, limit)` — adlar ve toplam tekil ad sayısı
- [x] 1.2 `application/response.go`: `RootNameList` (`names`, `total`)
- [x] 1.3 `application/query/list_root_names_handler.go`: satıcı kimliği
      denetimi, öntanımlı sınır 10, tavan 500
- [x] 1.4 Query testleri: satıcısız istek, öntanımlı sınır, tavan,
      arama süzgeci, satıcı daraltması

### B2 · Infrastructure

- [x] 2.1 `postgres/item_repository.go`: `RootNames` — ana kalem kuralı
      `NOT EXISTS (… component_lines …)`, `GROUP BY name` ile tekilleştirme
- [x] 2.2 Sıralama: önce metinle başlayanlar, sonra kısa ad, sonra alfabetik
- [x] 2.3 Gerçek PostgreSQL testi: içeriği boş ana kalem listede, bileşen
      olan kalem listede değil, sıralama doğru

### B3 · API ve sözleşme

- [x] 3.1 `internal/api/server.go`: `g.Get("/items/root-names", …)`,
      `/items/:id`'den ÖNCE kaydediliyor
- [x] 3.2 `module.go`: handler kurulumu
- [x] 3.3 `openapi.yaml`: uç ve `CatalogRootNameList` şeması
- [x] 3.4 `openapi_test.go` uyum testi geçiyor

### B4 · Masaüstü

- [x] 4.1 `apiclient`: `listCatalogRootNames`
- [x] 4.2 Kutuya odaklanınca liste açılıyor (`QEvent::FocusIn`)
- [x] 4.3 En çok 10 ad; fazlası varsa sonda `Tüm Ana Kalemleri Gör (N)`
- [x] 4.4 O satıra basınca tam liste (500 tavanı) açılıyor
- [x] 4.5 Yazarken liste daralıyor, en yakın eşleşme başta
- [x] 4.6 Seçmek yalnız adı yazıyor; var olan kalemi AÇMIYOR
- [x] 4.7 Bayat yanıt atılıyor; liste yalnız kutu odaktayken açılıyor
- [x] 4.8 Satıcı değişince öneriler siliniyor

### B5 · Doğrulama

- [x] 5.1 `gofmt` · `go vet` · domain, application, uçtan uca testler
- [x] 5.2 Masaüstü derleme
- [x] 5.3 Backend yeniden kurulup çalıştırıldı (uç canlı, 401 dönüyor)
- [x] 5.4 Canlı sunucuda uçtan uca sınandı: ana kalem + asıl kalem açıldı,
      bağlandı, root-names bağlamadan önce 2 bağlandıktan sonra 1 ad döndü
- [x] 5.5 Ekranda elle kontrol

## C · Satır görünümü, açılış düzeltmesi, sütunlar

### C1 · Backend — yanıt alanları

- [x] 1.1 `create_item_handler.go`: yanıta birim adı, eldeki miktar,
      kritik stok eşiği ve eşik altı bayrağı
- [x] 1.2 `update_item_handler.go`: aynı alanlar; handler birim deposunu
      ve hareket deposunu alıyor
- [x] 1.3 `module.go`: yeni bağımlılıklar
- [x] 1.4 Command testleri

### C2 · Backend — açılış düzeltmesi

- [x] 2.1 `domain/errors.go`: `ErrAcilisKilitli` (`catalog.opening_locked`)
- [x] 2.2 `port.go`: açılış hareketini bulma ve düzeltme sözleşmesi
- [x] 2.3 `update_item_handler.go`: açılış miktarı ve birim maliyeti
- [x] 2.4 `postgres`: açılış hareketini güncelleyen sorgu
- [x] 2.5 Command testleri: tek açılış, başka hareket, hiç hareket yok

### C3 · Backend — ana kalem adı

- [x] 3.1 `response.go`: `ItemWithBalance.RootName`
- [x] 3.2 `postgres/item_repository.go`: liste sorgusuna ters yönlü
      `LEFT JOIN LATERAL`
- [x] 3.3 Gerçek PostgreSQL testi — `TestUctanUcaAnaKalemAdlari` (kategori
      listesi, bileşeni olan kategorinin düşmemesi, sıralama)

### C4 · API ve sözleşme

- [x] 4.1 `openapi.yaml`: yeni alanlar ve açılış parametreleri
- [x] 4.2 `openapi_test.go` geçiyor

### C5 · Masaüstü — Kalemler listesi

- [x] 5.1 `Neyden Oluşur` sütunu kalkıyor
- [x] 5.2 Sütunlar: Ana Kalem · Asıl Kalem Adı · Stok Kodu · Barkod ·
      Şuanki Miktar · Birim · Tür · işlem
- [x] 5.3 Tür kısaltılmadan yazılıyor

### C6 · Masaüstü — satır ve Güncelle

- [x] 6.1 İçerik satırı birim, eldeki ve birim maliyetini gösteriyor
- [x] 6.2 `Güncelle` hareket geçmişinin üstünde asıl kalem formunu açıyor
- [x] 6.3 Formdaki başlangıç miktarı ve birim maliyeti kaydediliyor

### C7 · Doğrulama

- [x] 7.1 `gofmt` · `go vet` · testler
- [x] 7.2 Backend yeniden kuruldu, canlı uçtan uca sınandı
- [x] 7.3 Masaüstü derlendi

## D · Ana kalem adının gerçekten kaydedilmesi

- [x] D1 İçerik satırı yazılmadan ÖNCE ana kalem açılıyor; ikisi birlikte
      doğuyor (`ItemContentBox::anaKalemiSaglayiciAyarla`)
- [x] D2 Ana kalem adı boşken satır eklenemiyor; sebep kullanıcıya dönüyor
- [x] D3 İçerik bağlantısı satır yazılır yazılmaz yazılıyor; sayfanın
      Kaydet düğmesi beklenmiyor
- [x] D4 Sayfa ikinci Kaydet'te yeni kalem açmıyor, var olanı güncelliyor
- [x] D5 `ŞUANKİ MİKTAR` başlığının kırpılması düzeltildi
- [x] D6 Canlı uçtan uca sınandı: öneri listesi yalnız is_root, silme iki adımlı
- [x] D7 Onay ve uyarı kutuları uygulamanın kendi görünümüne geçti
- [x] D8 Ekranda elle kontrol

## E · Formül ve Ana Kalemler sayfası

Karar: ana kalem bir KATEGORİ (kalem değil). Sayısal özellikler dört işleme
girebiliyor; formül kullanıcı tarafından YAZILMIYOR, düğmeyle kuruluyor.
İşlem önceliği parantezli.

### E1 · Hesap motoru

- [x] E1.1 `domain/formula.go`: belirteç tipleri, öncelikli iniş
      çözümleyicisi, parantez
- [x] E1.2 `big.Rat` ile tam kesir; yuvarlama yalnız sonda
- [x] E1.3 Eksik değer SIFIR değil BİLİNMEYEN
- [x] E1.4 Formül hataları: bozuk, parantez, işlem, sayı, alan, sıfıra
      bölme, döngü
- [x] E1.5 Motor testleri: öncelik, parantez, tam bölme, yüzde, soldan
      sağa, bozuk formüller

### E2 · Özellik formülü — veri ve API

- [x] E2.1 Migration: `item_attributes.value_type` üçüncü değer
      (`formula`) ve `attr_formula` JSONB
- [x] E2.2 `domain/attribute.go`: formül türü, kaydetmeden önce yapı
      denetimi
- [x] E2.3 Okuma anında hesap; özellikler arası DÖNGÜ denetimi
- [x] E2.4 `openapi.yaml` ve uyum testi

### E3 · Ana Kalemler sayfası — backend

- [x] E3.1 Ana kalem listesi ucu: kategori, kalem sayısı, sayısal
      özelliklerin ağırlıklı toplamları
- [x] E3.2 Gerçek PostgreSQL testi: kategori, kalem sayısı, ağırlıklı
      toplamlar — SAYI ve FORMÜL ayrı ayrı doğrulandı

### E4 · Masaüstü

- [x] E4.1 Menü ikiye bölünüyor: `Ana Kalemler` · `Asıl Kalemler`
- [x] E4.2 Ana Kalemler sayfası: satıcı, arama, `+ Yeni Ana Kalem`,
      kalem sayısı ve toplam sütunları
- [x] E4.3 Özellik kutusunda üçüncü değer türü: sistem değişkeni
- [x] E4.4 Formül kurucu modalı: değişken listesi, işlem, parantez,
      zincir; uygulamanın kendi görünümünde
- [x] E4.5 Satır formunda `ANA KALEM CİNSİNDEN TOPLAM` bölümü
      (Kalem özellikleri ile Açıklama arasında)

### E5 · Toplam anlambilimi

- [x] E5.1 SAYI özelliği BİR BİRİM için: miktarla çarpılıyor
- [x] E5.2 FORMÜL özelliği KALEMİN TAMAMI için: miktarla bir daha
      çarpılmıyor — çarpılsaydı miktar iki kez sayılırdı
      (canlı denemede 3000 yerine 27500 çıkmıştı)
- [x] E5.3 Çözülemeyen formül toplamaya hiç girmiyor

### E6 · Toplam düzeltmesi — "toplam neyin toplamı"

Denemede çıkan tablo yanlıştı: Ana Kalemler sayfası kalemin HER sayısal
özelliğine kolon açıp topluyordu. "A4 Adedi : 100" bir topta kaç yaprak
olduğunu söylüyor; kategoride kaç yaprak olduğunu değil. Toplama neyin
girdiğine kullanıcı kalem formundaki toplam formülüyle karar veriyor.

- [x] E6.1 `ItemGroupRow` üç alana indi: ad, kalem sayısı, `total`.
      Sayısal özellik kolonları kaldırıldı
- [x] E6.2 `total` YALNIZ `Ana Kalem Cinsinden Toplam` formüllerinin
      sonuçlarından çıkıyor; sabit ad `domain.ToplamOzelligi`
- [x] E6.3 Formül kurulmamışsa toplam BOŞ — sıfır değil; ekran `—`
      gösteriyor
- [x] E6.4 Depo sorgusu `vat_rate` ve `low_stock_threshold` da okuyor:
      aynı formül Güncelle ekranıyla Ana Kalemler'de aynı sonucu
      vermek zorunda
- [x] E6.5 `openapi.yaml`: `numbers` yerine `total`
- [x] E6.6 Masaüstü Ana Kalemler sayfası: üç sabit kolon
- [x] E6.7 Testler yeniden yazıldı: formül sonucundan toplam, formülsüz
      kalem toplam vermiyor, zincir çözülüyor

### E7 · Toplam satırı ekranda hesaplanıyor

- [x] E7.1 `formulSonucu`: belirteç listesini EKRANDAKİ değerlerle
      hesaplayan çözümleyici (sunucudaki motorun aynı kuralları)
- [x] E7.2 Toplam bölümü denklem olarak okunuyor:
      `ANA KALEM CİNSİNDEN TOPLAM MİKTAR = <formül> = <sonuç>`;
      başlık büyütüldü, formül ve sonuç kendi kutularında
- [x] E7.3 Sonuç canlı: başlangıç miktarı, özellik değeri, KDV ya da
      kritik stok değişince yeniden hesaplanıyor
- [x] E7.4 Formül özelliğinin hesaplanan değeri de ekranda çıkıyor;
      tür etiketi `formül` yazıyor
- [x] E7.5 Toplam formülünde yalnız MİKTAR değişkenleri seçilebiliyor:
      orana oran katmak çıkan sayıyı miktar olmaktan çıkarırdı
- [x] E7.6 Birim maliyeti değişken listesinden kaldırıldı: kalem
      okunurken geri gelmeyen bir alan, seçilse sonuç hiç çıkmazdı

### E8 · Formül kurucu

- [x] E8.1 Sabit sayı kutusu, değişken seçiliyken EKRANDAN KALKIYOR —
      kilitli durmuyor

### E9 · Güncellemede özellikler kayboluyordu (hata)

- [x] E9.1 `ItemEditForm::kaydet()` özellikleri sunucuya hiç
      göndermiyordu: güncelleme isteği özellik almıyor, özelliklerin
      kendi ucu var ve o uç çağrılmıyordu. Formda kurulan formül
      ekranda görünüp kaydedilmiyordu
- [x] E9.2 Gerçek PostgreSQL testi: formülsüz açılan kalem güncellemeyle
      formül kazanıyor, toplam 750 çıkıyor; miktar 10'a çıkınca toplam
      1500 oluyor (sonuç saklanmıyor, her okumada hesaplanıyor)

### E10 · Eski modelden kalan test

- [x] E10.1 `TestUctanUcaAnaKalemAdlari` ana kalemi hâlâ bir KALEM
      sanıyordu: "reçete yazılınca bileşen listeden düşer" diye
      sınıyordu. Kategori modelinde o soru yok — kategori hiçbir zaman
      bileşen olmuyor. Test yeni modele göre yeniden yazıldı:
      kategoriler listelenir, kalem adları listelenmez, bileşeni olan
      kategori listeden düşmez

### E11 · Formül başka kalemlerin değerlerini çağırabiliyor

Kalem özelliği, BAŞKA bir kalemin değerinden ya da bir ANA KALEMİN
toplamından hesaplanabiliyor. Kullanıcının senaryosu: "bu poşete bir A4
kağıdının çeyreği giriyor." O sayıyı elle kopyalamak, A4'ün miktarı
değiştiğinde yanlışa dönerdi.

- [x] E11.1 İki yeni belirteç türü: `item` (başka kalemin alanı ya da
      özelliği) ve `group` (kategorinin toplamı). Belirteç `f` (kalem
      içindeki anahtar) ve `l` (ekranda görünen yol) alanları kazandı
- [x] E11.2 `domain.Reference` ve `FormulaRefs`: domain veritabanı
      bilmiyor, yalnız "neye ihtiyaç var" diyor
- [x] E11.3 `FormulaInput.Outside`: eksik başvuru BİLİNMEYEN, sıfır değil
      — silinmiş bir kalem bütün hesapları sessizce sıfırlamıyor
- [x] E11.4 `application.ResolveOutside`: dış kayıtları turlar hâlinde
      yükleyip çözüyor. Zincir izleniyor, DÖNGÜ duruyor (tur sınırı) ve
      sonuç bilinmeyen kalıyor — hata değil
- [x] E11.5 `FormulaSources` depo sorgusu: istenen kalemler ve istenen
      kategorilerin altındaki kalemler TEK sorguda; kayıt sahipliği her
      iki süzgeçte de var (ADR-0036)
- [x] E11.6 `GET /catalog/formula-sources`: ana kalem → asıl kalem →
      değer ağacı, her değerin o anki sayısıyla
- [x] E11.7 `application.GroupTotal` ortak: aynı toplamı hem Ana Kalemler
      sayfası hem formül çözümleyicisi hesaplıyor, iki ayrı hesap olsa
      aynı kategori iki ayrı sayı verirdi
- [x] E11.8 Masaüstü: iki kademeli seçici — NEREDEN (bu kalem / bir ana
      kalem) sonra NEYİ. Satırlar `Ana Kalem.Kalem.Değer` biçiminde ve
      parantezde o anki sayı
- [x] E11.9 Masaüstü hesabı da dış değerleri okuyor: anahtar biçimi
      sunucudaki `Reference.MapKey()` ile aynı, yoksa ekranda çıkan sonuç
      sunucunun hesapladığından farklı olurdu
- [x] E11.10 Ana kalem cinsinden toplam formülünde kaynak ağacı
      VERİLMİYOR: o toplam kalemin kendi miktarından çıkmak zorunda
- [x] E11.11 Özellik kutusunda satır EKRANDAN KALKIYOR: metin/sayıda
      değer kutusu var formül kutusu yok, sistem değişkeninde tersi.
      Kilitli kutu "burada bir şey olacak ama olmuyor" diyordu
- [x] E11.12 Gerçek PostgreSQL testi: başka kalemden 37,5 · kategori
      toplamından 187,5 · zincirli toplam 300; A4'ün miktarı değişince
      kategori payı 375 oluyor (sonuç saklanmıyor)

### E12 · Seçicide sayı özelliğinin değeri görünmüyordu (hata)

- [x] E12.1 Depo sayı özelliğinin yalnız `Number` alanını dolduruyor,
      `Value`'yu boş bırakıyordu. Değer seçicisi `Value`'ya baktığı için
      "A4 Adedi" satırı değeri yokmuş gibi görünüyordu — kullanıcı hangi
      değeri seçtiğini göremiyordu

### E13 · Reçete ile formül ayrıldı

Kullanıcı "her korbel poşette bir A4'ün 0,25'i kullanılıyor" demek istedi
ve bunu FORMÜL özelliğiyle kurmaya çalıştı. Formül yalnız bir sayı okur,
hiçbir şey tüketmez (ADR-0041 §6): "A4 Kağıt toplamı × 0,25" yazınca
kategorinin tamamının çeyreği çıktı (1375) ve hiçbir stok hareket etmedi.
Tüketen tek mekanizma REÇETE ve o zaten vardı — eksik olan ekrandı.

- [x] E13.1 Asıl kalem formuna "Neyden oluşur" bölümü: bileşen seç +
      BİR ADET için miktar (0,25). Miktar bileşenin kendi biriminde
- [x] E13.2 Bileşen serbest metin DEĞİL, ItemPickerDialog ile var olan
      kalemler arasından seçiliyor; kalemin kendisi listeden çıkarılıyor
- [x] E13.3 Miktar boş bırakılamıyor: miktarsız bileşen "bundan gidiyor
      ama ne kadar bilinmiyor" demek ve o satırla stok düşülemez
- [x] E13.4 Her iki kayıt yolu da reçeteyi yazıyor: içerik kutusundaki
      satır formu ve Güncelle sayfasındaki asıl kalem formu
- [x] E13.5 İçerik kutusu artık bileşen satırı YAZMIYOR. Eskiden her
      satıra sabit "1" koyuyordu: kimsenin kurmadığı "bir poşet için
      1 A4" reçetesi doğuyordu. Kategori üyeliği zaten group_name ile
      kayıtlı
- [x] E13.6 Düzeltmede içerik kutusu kapalı: reçete artık formun içinde
      ve kutu açık kalsa aynı reçete ekranda iki kez görünür, iki ayrı
      yerden düzeltilebilirdi
- [x] E13.7 Gerçek PostgreSQL testi: 0,25 × A4 reçetesiyle 100 poşet
      üretilince A4 100'den 75'e düşüyor, ters fişte 100'e dönüyor;
      bileşen miktarı 0.25 olarak okunuyor (sabit 1 değil)

### E14 · Reçetede ANA KALEM seçilebiliyor, tüketim FIFO

Kullanıcı "bir poşete bir A4'ün çeyreği giriyor" derken hangi MARKA A4
olduğuyla ilgilenmiyor. Kategoride üç marka varsa üçü için üç ayrı satır
yazmak hem yanlış (üçü birden gitmiyor) hem de marka değişince reçeteyi
elle düzeltmek demek.

Stok hareketi KALEM bazında tutuluyor; kategoriden tüketirken hangi
kalemin defterinden düşüleceğine bir kural gerekiyordu. Kullanıcı FIFO
dedi: ilk alınan marka önce tükeniyor, bitince sıradakine geçiliyor.
Kural YAZILIMSAL — ambarda kimse "önce şu paleti aç" demiyor ve elle
çıkış yapılabiliyor.

- [x] E14.1 Migration 007: `component_lines.component_group_id`,
      `component_item_id` nullable, "tam biri dolu" kısıtı, iki kısmi
      tekil indeks
- [x] E14.2 `ComponentLine` kategoriyi de gösterebiliyor;
      `NewComponentGroupLine`, `Hedef()`, `KategoriMi()`
- [x] E14.3 `fifoDagit`: kategori satırı FIFO ile kalemlere bölünüyor.
      Bakiyesi olmayan kalem atlanıyor; yetmeyen miktar sıradaki son
      kaleme yazılıp eksiye düşüyor ve kaydetmeden önce uyarı çıkıyor
- [x] E14.4 `GroupFIFO` sorgusu: sıra ilk GİRİŞ tarihine göre, hiç
      girişi olmayan kalem en sona (NULLS LAST), eşitlikte ada göre
- [x] E14.5 `production_components.from_group_id`: bölünen satırların
      aynı reçete satırından geldiği okunabiliyor
- [x] E14.6 Kategori satırı çevrim denetimine girmiyor: kategori bir
      kalem değil, kendi reçetesi yok, zincirin halkası olamıyor
- [x] E14.7 Kayıt sahipliği (ADR-0036): `GroupName` bilinmeyen
      kategoride BOŞ AD dönüyor, hata değil — boş ad reddediliyor,
      yoksa başka satıcının kategorisi sessizce reçeteye girerdi
- [x] E14.8 `GET /catalog/item-tree`: ana kalem → asıl kalem ağacı,
      kategorinin bakiyesi altındakilerin toplamı
- [x] E14.9 Masaüstü `ComponentPickerDialog`: iki kademeli ağaç, ikisi
      de seçilebiliyor, çift tıklama seçiyor. Kategoride stok kodu,
      barkod ve birim kolonları BOŞ
- [x] E14.10 Gerçek PostgreSQL testi: Lutex 15 (1 Aralık), Navigator 10
      (3 Aralık), CopyMaster 5 (5 Aralık) · 100 poşet × 0,25 = 25 →
      Lutex 0, Navigator 0, CopyMaster 5 (dokunulmadı); ters fişte
      15 ve 10'a dönüyor

### E15 · Reçete satırının düzeni

- [x] E15.1 Bölüm adı "Kalem reçetesi"; açıklaması hangi alt kalemden
      kaçar adet gittiğini anlatıyor
- [x] E15.2 Satır düzeni: `kalem adı · işlem · sayı · = sonuç · düğme`.
      Seçilen kayıt BAŞTA, okunuşu "A4 Kağıt × 0,25"
- [x] E15.3 İşlem kutusu: × ÷ + − %. Hesap BİR ADET üstünde çalışıyor,
      "× 0,25" ile "÷ 4" aynı sonucu veriyor
- [x] E15.4 Sonuç arka planda hesaplanıp satırda yazıyor: kullanıcı
      "÷ 4" yazdığında bunun 0,25 ettiğini kaydetmeden önce görüyor
- [x] E15.5 Düğme duruma göre: miktar geçersizken "Ekle" ve imleci
      kutuya götürüyor, geçerliyken "Kaldır"
- [x] E15.6 Satırda stok kodu ve barkod YOK, yalnız ad: kullanıcı
      onları seçerken görüyor, satırda adı okumak istiyor
- [x] E15.7 `sayilariDoldur` kategori satırını atlıyor: boş kimlik uuid
      dizisine girince sorgu düşüyordu

### E16 · Kategoriden tüketim TOPLAMDAN düşüyor

İlk kurulumda kategorinin havuzu kalemlerin BAKİYELERİ toplamıydı: 15 + 10
+ 5 = 30. O sayı kullanıcıya hiçbir şey söylemiyor. Kullanıcının kurduğu
şey "Ana Kalem Cinsinden Toplam Miktar" ve kategorinin toplamı o: 5500
yaprak. Tüketim de ondan düşmek zorunda.

İKİ AYRI BİRİM çıkıyor ortaya ve asıl iş bu:

    reçete miktarı   ANA KALEM biriminde  — 0,25 yaprak
    kalem defteri    kendi biriminde      — top

Çevrim kalemin kendi iki sayısının oranı ve markadan markaya değişiyor:
Lutex'in topunda 250, Navigator'ınkinde 100 yaprak var.

- [x] E16.1 `GroupStockItem` iki miktar taşıyor: `OnHand` (kendi birimi)
      ve `PoolAmount` (ana kalem birimi)
- [x] E16.2 `fifoDagit` havuzdan bölüyor, `kendiBirimine` kalemin kendi
      birimine çeviriyor. Çarpma önce bölme sonra: önce bölünseydi
      15/3750 altı haneye yuvarlanıp sapma verirdi
- [x] E16.3 Havuza katkısı olmayan kalem atlanıyor (formülü yok ya da
      stoğu bitmiş); hiçbiri katkı vermiyorsa tüketim REDDEDİLİYOR —
      bilinmeyen bir havuzdan düşmek sessizce yanlış defter yazardı
- [x] E16.4 `GroupFIFO` özellikleriyle dönüyor; havuz payı formül ve
      değeri uygulamada çözülüyor (depo formül bilmiyor)
- [x] E16.5 Seçicide kategorinin sayısı ana kalem cinsinden TOPLAM;
      formül kurulmamışsa "— formül yok" yazıyor
- [x] E16.6 Gerçek PostgreSQL testi: Lutex 3750 · Navigator 1000 ·
      CopyMaster 750 = 5500. 100 poşet × 0,25 = 25 yaprak → Lutex
      15'ten 14,9 topa iner, kategori toplamı 5500'den 5475'e düşer
      (tam 25). Diğer iki markaya dokunulmaz, ters fişte geri gelir
- [x] E16.7 Toplamı olmayan kategoriden tüketim reddediliyor

### E17 · Seçici ve reçete satırı tasarımı

- [x] E17.1 Kolon adı "ELDEKİ" yerine "MEVCUT STOK"
- [x] E17.2 Ana kalem SATIRINA tıklamak altındakileri açıyor; yandaki
      küçük üçgeni bulmak gerekmiyor
- [x] E17.3 Fare üstüne gelince zemin değişiyor, imleç el oluyor, seçili
      satır mavi kalıyor — hangisinin seçili olduğu "Seç"e basmadan
      görünüyor
- [x] E17.4 İşlem kutusu "İşlem seçiniz" ile başlıyor ve seçilen işlem
      kutunun içinde yazıyor ("× çarpı"). Çarpma seçili gelseydi
      kullanıcı seçtiğini sanıp geçerdi
- [x] E17.5 Rozet ADIN SOLUNDA: satırın ilk okunan şeyi "bu bir ana
      kalem mi" olmak zorunda, tüketimin nereden düşeceğini o belirliyor
- [x] E17.6 İşlem ve sayı adın hemen yanında: üçü tek cümle kuruyor
- [x] E17.7 "= 0,25" yerine düz Türkçe cümle: "Bu kalemden her 1 adet
      için 0,25 Adet A4 Kağıt düşecek."
- [x] E17.8 EKLE AKIŞI: seçilen bileşen TASLAK (amber çerçeve). İşlem
      ve sayı girilip "Ekle"ye basılınca reçeteye giriyor, çerçeve
      griye dönüyor ve "Ekle" kayboluyor. Onaylanmamış satır sunucuya
      gitmiyor; kaydetmede uyarı çıkıyor

### E18 · Seçicide asıl kalemler de ana kalem cinsinden

- [x] E18.1 Asıl kalem satırlarındaki MEVCUT STOK artık kendi bakiyesi
      değil, ana kalem cinsinden karşılığı: 750 + 3750 + 1000 = 5500.
      "5 + 15 + 10 = 30" ile üstteki "5500" yan yana durduğunda hangi
      sayının ne olduğu okunamıyordu
- [x] E18.2 Kendi bakiyesi kaybolmuyor: ipucunda hem ana kalem cinsinden
      hem kendi defterindeki miktar yazıyor
- [x] E18.3 Formülü olmayan kalemde "— formül yok" yazıyor

### E19 · "Beklenmeyen bir hata oluştu" — ikinci kayıtta (hata)

Kullanıcı kalemi kaydediyor, sonra satırdan Güncelle deyip tekrar
kaydettiğinde hata alıyordu. İlk kayıtta çizgede henüz kategori satırı
yoktu, ikincisinde vardı.

- [x] E19.1 Çevrim denetiminin çizge sorgusu `component_item_id`'yi düz
      metne okuyordu ve kategori satırında o kolon NULL:
      "cannot scan NULL into *string" bütün reçete kaydını düşürüyordu.
      Sorgu artık kategori satırlarını süzüyor — kategori zaten çevrimin
      halkası olamıyor
- [x] E19.2 Gerçek PostgreSQL testi: kategori satırlı reçete üç kez
      üst üste yazılabiliyor, üçüncüsünde miktar değiştirilerek

### E20 · Canlı doğrulama

- [x] E20.1 Kullanıcının kendi verisinde uçtan uca: Korbell poşetine
      "A4 Kağıt × 0,25" reçetesi yazıldı, 100 adet üretildi.
      CopyMaster (ilk giren) 5 → 4,833333 top düştü (25 yaprak ÷ 150),
      kategori toplamı 5500 → 5474,99995 oldu. Ters fiş ve reçete
      temizliğiyle veri eski hâline döndürüldü
- [x] E20.2 0,00005 sapma defterin ondalık hane sınırından: 25/150 altı
      haneye tam sığmıyor. Defter altı hanede tam, sapma yalnız türetilen
      kategori toplamında ve milyarda dokuz mertebesinde

### E21 · Hareket kilitleri kaldırıldı

Kullanıcı yeni açtığı kalemi güncelleyemiyordu: "bu kalemin hareketi var,
birimi değiştirilemez". Kurallar doğruydu — eldeki miktar o birimde
ölçülmüş, açılışı sonradan oynatmak toplamı bozuyor — ama HAREKET GEÇMİŞİ
HENÜZ TASARLANMADI ve kilitler kalemin düzeltilmesini de engelliyordu.

Geçmiş kurulduğunda kurallar geri gelecek; o zaman birim değişince geçmiş
miktarların çevrilmesi mi yoksa değişimin yasaklanması mı doğru, o da
belli olacak.

- [x] E21.1 `Item.ChangeUnit` hareket parametresini bıraktı; boş birim
      hâlâ reddediliyor
- [x] E21.2 Açılış düzeltmesindeki iki `ErrAcilisKilitli` dalı kaldırıldı;
      açılış varsa düzeltiliyor, yoksa yazılıyor
- [x] E21.3 Masaüstünde birim kutusu ve açılış alanları artık
      kilitlenmiyor
- [x] E21.4 Testler yeni kurala göre yeniden yazıldı; silme onayı
      (force) olduğu gibi duruyor
- [x] E21.5 Canlı doğrulama: hareketi olan kalemde birim Adet → Top,
      açılış 7 → 9 değişti

### E22 · "+ Var Olan Kalem" kaldırıldı

- [x] E22.1 İçerik kutusu bir KATEGORİNİN kalemlerini listeliyor; var
      olan bir kalemi oraya eklemek kalemi kategoriye taşımak demekti ve
      kimse onu kastetmiyordu. Reçeteye bileşen eklemek "Bileşen Ekle"
      ile yapılıyor; iki düğmenin ikisi de "var olan kalem seç" diyordu

### E23 · Ana Kalem düzeltme sayfası

Ana Kalemler sayfasında hiçbir şey yapılamıyordu: liste vardı, eylem yoktu.

- [x] E23.1 Satır sonunda Güncelle ve Sil; ana kaleme ÇİFT TIKLAMAK da
      düzeltme sayfasını açıyor
- [x] E23.2 Silme uyarısı ne olacağını söylüyor: "%N asıl kalem var,
      kalemler SİLİNMEYECEK, kategorisiz kalacak… Tavsiye edilmez."
      Silinince kaç kalemin kategorisiz kaldığı bildiriliyor
- [x] E23.3 Yeni sayfa `ItemGroupDetailPage`: üstte ad, üretim türü ve
      toplam; altta o kategoriye bağlı asıl kalemler
- [x] E23.4 TÜR kategorinin kendi alanı DEĞİL. Kutuda bir tür seçmek
      ALTINDAKİ BÜTÜN kalemlerin türünü değiştiriyor; kalemler farklı
      türlerdeyse kutu "karışık" diyor ve dokunulmadıkça kimseye
      dokunmuyor. Ayrı kolon açılmadı — aynı gerçeği iki yerde tutmak
      ikisinin ayrışmasıyla biter
- [x] E23.5 Alttaki her kalemde Güncelle (kalem formunu açıyor, geri
      dönüş bu sayfaya) ve Sil
- [x] E23.6 Kalem silme uyarısı formül varsa ayrıca söylüyor: "BU ASIL
      KALEMİN İÇİNDE FORMÜLLER VAR… onu çağıran başka formüller de
      çözülemez hâle gelecek"
- [x] E23.7 Backend: `GET/PUT/DELETE /catalog/item-groups/:id`.
      Silmede kalemler SİLİNMİYOR, kategorisiz kalıyor; kategoriyi
      reçetesinde kullanan satırlar düşüyor. Hepsi tek işlemde
- [x] E23.8 Aynı adda ikinci kategori reddediliyor
- [x] E23.9 Gerçek PostgreSQL testi: ad ve tür değişiyor, tür hepsine
      uygulanıyor, silmede kategori gidiyor kalemler kalıyor

### E24 · Filtre şeritleri ve gezinme

- [x] E24.1 "Yenile" düğmeleri kaldırıldı: sayfalar zaten her açılışta ve
      her değişiklikten sonra tazeleniyor
- [x] E24.2 Ana Kalemler ve Asıl Kalemler süzgeçleri tek KART içinde,
      etiketli ve yuvarlatılmış kutularla
- [x] E24.3 Asıl Kalemler'e ANA KALEM süzgeci eklendi; backend
      `group_id` parametresini aldı
- [x] E24.4 Ana kalem kolonu SOLA YASLI, sayılar sağda
- [x] E24.5 Başlığın üstünde GERİ düğmesi. Tek yerde (başlık şeridinde)
      duruyor; sayfalar aynı yığında ve geçmişi tutan da yığın. Geçmiş
      boşken gizli
- [x] E24.6 Kaydetme artık SESSİZ DEĞİL: "Kalem eklendi" / "Kalem
      güncellendi" / "Ana kalem güncellendi" bildirimi çıkıp
      kendiliğinden kayboluyor. Form kapanması tek başına "kaydedildi mi,
      vazgeçildi mi" sorusunu cevaplamıyordu

### E25 · "Kalemi Güncelle" düğmesi hiç bağlı değilmiş (hata)

Güncelle sayfasındaki asıl kalem formunun kendi "Kalemi Güncelle" ve
"İptal" düğmeleri ekranda duruyordu ama sinyalleri HİÇ BAĞLANMAMIŞTI.
Kullanıcı düğmeye basıyor, hiçbir şey olmuyor, yaptığı değişiklik de
kaydedilmiyordu. Sayfanın kendi Kaydet düğmesi ayrı bir yerdeydi ve
kullanıcının onu bulması gerekiyordu.

- [x] E25.1 `ItemRowForm::kaydedildi` sayfanın `kaydet()`ine bağlandı:
      form içindeki düğme de kaydediyor ve bildirim çıkıyor
- [x] E25.2 `ItemRowForm::vazgecildi` sayfanın `vazgecildi` sinyaline
      bağlandı: İptal de çalışıyor
- [x] E25.3 Ekranda duran bir düğmenin çalışmaması, olmayan düğmeden
      kötü — iki kapı aynı işe açılıyor, iki ayrı kaydetme yolu yok

### E26 · Geri düğmesinin görünümü

- [x] E26.1 Geri düğmesi `headerBtn` stilini kullanıyordu: o kutu 40
      piksel genişliğinde ve İKON için yapılmış, yazıyı kırpıyordu.
      Kendi stili verildi — kenarlıklı, yuvarlatılmış, yazıya göre geniş
- [x] E26.2 Ok "←" yerine "‹" ile yazılıyor: tek yönlü ok bazı Windows
      yazı tiplerinde yok ve yerine tire çiziliyordu

### E27 · Başarı haberi düğmenin üstünde, sayfa kapanmıyor

Köşede beliren bildirim gözün o an bulunmadığı yerde duruyordu; kullanıcı
bastığı yere bakıyor. Üstelik kaydettikten sonra sayfa kapanıp listeye
dönüyordu: bir alanı daha düzeltmek için aynı kalemi baştan açmak
gerekiyordu.

- [x] E27.1 `dugmeBasariGoster`: basılan düğmenin yazısı YEŞİL
      "Güncellendi" / "Eklendi" oluyor
- [x] E27.2 Kullanıcı formda bir şeye dokunduğu ANDA düğme eski hâline
      dönüyor — artık kaydedilmemiş bir değişiklik var. Olay süzgeci
      uygulama çapına kuruluyor (Qt'de süzgeç yalnız kurulduğu nesneye
      GELEN olayları görüyor; formun üstüne kurulsa içindeki kutuya
      yazılan harf görünmezdi) ve ilk dokunuşta kendini kaldırıyor
- [x] E27.3 Düğme bu sırada BASILABİLİR kalıyor: aynı form arka arkaya
      kaydedilebiliyor
- [x] E27.4 Haber HANGİ düğmeye basıldıysa onun üstünde: sayfanın alt
      "Kaydet"i ile formun "Kalemi Güncelle"si ayrı ayrı
- [x] E27.5 Kaydettikten sonra SAYFADAN ÇIKILMIYOR; listeler yine de
      tazeleniyor
- [x] E27.6 İçerik kutusunda DÜZELTMEDE form açık kalıyor, YENİ satırda
      kapanıyor: açık kalan form aynı kalemi ikinci kez eklemeye davet
      ederdi
- [x] E27.7 Köşe bildirimi (`bildirimGoster`) tamamen kaldırıldı. Ana
      kalem silmede kategorisiz kalan kalem sayısı pencerede söyleniyor:
      satırın kaybolması bunu anlatmıyor

### E28 · Kaydet tepkisi kayboldu (hata) ve düğme taraması

Yeni Kalem Ekle sayfasında alttaki "Kaydet" çalışıyor ama hiçbir tepki
vermiyordu. Sebep: o dalın tek tepkisi "listeye dönmek"ti ve sayfadan
çıkmayı kaldırınca geriye hiçbir şey kalmamıştı. Kayıt oluyordu, kullanıcı
olduğunu göremiyordu.

- [x] E28.1 Yeni sayfa dalında da başarı haberi veriliyor
- [x] E28.2 Başarı yazısı DÜĞMENİN KENDİ YAZISINDAN çıkarılıyor:
      Kaydet → "Kaydedildi" · Güncelle → "Güncellendi" ·
      Ekle → "Eklendi" · Sil → "Silindi". Kullanıcı hangi işi yaptıysa
      onun olduğunu okuyor
- [x] E28.3 Beş ekrandaki bütün QPushButton'lar tarandı: bağlanmamış
      düğme yok
- [x] E28.4 Bütün sinyaller tarandı: `ItemContentBox::degisti` yayılıyor
      ama kimse dinlemiyordu. Sayfadan çıkılmadığı için arkadaki listeler
      bayatlıyordu; `ItemEditForm::icerikDegisti` ile bağlandı

### E29 · Reçeteye bileşen eklenince kalem açılamıyordu (hata)

Kullanıcı reçeteye "1 Adet 35cm Poşet Bobini × 30" ekledi ve kalem
açılamaz oldu: `"1050.000000000000" en çok 6 ondalık hane taşıyabilir`.
Kalem silinmiş gibi görünüyordu.

Sebep: içerik toplamı SQL'de "miktar × özellik" çarpıyor ve
numeric(18,6) × numeric(18,6) PostgreSQL'de 12 ondalık haneli bir sayı
veriyor. 30 × 35 = "1050.000000000000"; miktar okuyucusu altı haneden
fazlasını reddediyor ve BÜTÜN kalem okunamaz hâle geliyordu.

- [x] E29.1 Çarpım SQL'de altı haneye yuvarlanıyor. Yuvarlama güvenli:
      iki miktarın çarpımı zaten altı haneden fazlasını anlamlı kılmıyor
- [x] E29.2 Gerçek PostgreSQL testi: sayı özelliği olan bileşeni olan
      kalem okunabiliyor, ağırlıklı toplam 1050 çıkıyor

### E30 · Birim çevrimi: kuralı ekrana yazdık

Bobinin birimi KİLOGRAM; kullanıcı "poşet 30 gram" diye 30 yazdı ve bu
30 KİLOGRAM demek oldu. Program birim çeviremez: iki birim arasında sabit
bir oran yok (bir metre bobin kaç kilo gelir?). Yapılabilecek tek şey
kuralı görünür kılmak.

- [x] E30.1 Kalem reçetesi ipucu kuralı örnekleriyle yazıyor:
      "bileşen KİLOGRAM ise 30 gram için 0,03 yazılır"
- [x] E30.2 "Ekle"ye basınca ONAY çıkıyor ve satırın ne yapacağını
      birebir yazıyor: "Bu kalemden her 1 adet için 30 Kilogram …
      düşecek. Miktar bileşenin KENDİ biriminde yazılır: burada birim
      \"Kilogram\"."
- [x] E30.3 Satırdaki cümle birimi iki kez söylüyor: "… düşecek.
      (miktar Kilogram cinsinden)"
- [x] E30.4 Boş reçete metni de kuralı tekrarlıyor

### E31 · Asıl kalem adı kolonu

- [x] E31.1 ASIL KALEM ADI kolonu genişletildi (380 px başlangıç,
      artan yeri o alıyor): listenin en önemli kolonu, kullanıcı satırı
      ondan tanıyor

### E32 · Anlamsız ağırlıklı toplam kaldırıldı

Kullanıcı reçeteye "0,03 kg bobin" yazdığında arka planda bobinin
"Poşet Genişliği 35 cm" özelliği de miktarla çarpılıyordu. Kural
"reçetedeki her bileşenin her SAYI özelliğini satır miktarıyla çarp ve
topla" diyordu:

    2 top × (A4 Adedi 100)   =  200 yaprak      anlamlı
    30 kg × (Genişlik 35 cm) = 1050 "cm"        anlamsız

Genişlik, gramaj, kalınlık miktarla ölçeklenmiyor. Hangi özelliğin
toplanacağına program karar veremiyor; o kararı kullanıcı "Ana Kalem
Cinsinden Toplam" formülüyle zaten veriyor. Ana Kalemler sayfasında da
aynı sebeple bu kuraldan vazgeçilmişti.

Üstelik bu sayı HİÇBİR YERDE GÖSTERİLMİYORDU: ekran yanıttaki totals
alanını okumuyor.

- [x] E32.1 `ComponentTotals.Numbers` hesabı kaldırıldı
- [x] E32.2 Test senaryosu kullanıcının kendi örneğiyle yazıldı:
      36 kg bobin, bir poşet 0,03 kg, 1000 poşet üretildi → bobin 6 kg.
      Bobinin genişliği hesaba hiç girmiyor

### E33 · Sorulmadan eklenmiş şeylerin denetimi

- [x] E33.1 İçerik tablosunun altındaki TOPLAM şeridi kaldırıldı: yarım
      kalmıştı, her hücresinde "—" yazıyordu ve hiçbir zaman bir sayı
      göstermedi. Arkasındaki hesap da (E32) anlamsızdı
- [x] E33.2 Denetim yapıldı; kalan ikisi RAPOR EDİLDİ, dokunulmadı:
      otomatik stok kodu üretimi (kod boş bırakılırsa) ve birim boşsa
      varsayılan "Adet". İkisi de belgeli kararlar ve ekranda görünüyor
- [x] E33.3 `desktop/src/recipetree.cpp/.h` derlemeye dahil değil, ölü
      dosya. Silinmedi — kullanıcıya soruldu

### E34 · Birim çevirici ve cümlelerin düzeltilmesi

- [x] E34.1 Bileşen adı TIRNAK İÇİNDE: adın kendisi de bir miktarla
      başlayabiliyor ("1 Adet 35cm Poşet Bobini") ve iki miktar yan yana
      gelince cümle okunmaz oluyordu — "0,03 Kilogram 1 Adet 35cm Poşet
      Bobini". Yeni hâli: «Bu kalemden 1 adet üretildiğinde "1 Adet 35cm
      Poşet Bobini" bileşeninden 0,03 Kilogram düşecek.»
- [x] E34.2 Onay penceresinin metni kullanıcının dikte ettiği gibi
      yazıldı
- [x] E34.3 Asıl kalem formunun üst şeridine BİRİM ÇEVİRİCİ eklendi:
      gram↔kilogram, miligram↔gram, santimetre↔metre, milimetre↔metre,
      milimetre↔santimetre, metre↔kilometre, mililitre↔litre. Yazarken
      hesaplıyor, sonucu panoya kopyalıyor
- [x] E34.4 "Program birim çevirmez, çünkü sabit oran yok" ifadesi
      YANLIŞTI ve düzeltildi: gram ile kilogram arasındaki oran sabit.
      Doğru sebep, kullanıcının kendi açtığı birimlerin (Top, Balya,
      Fıs) kaç gram geldiğinin bilinememesi
- [x] E34.5 `desktop/src/recipetree.cpp/.h` silindi (kullanıcı onayı)
- [x] E34.6 Çeviricinin kutuları kırpılıyordu: `#formCombo` ve
      `#secondaryBtn` kurallarının dikey iç boşluğu (7-10 piksel)
      26 piksellik sabit yüksekliğe sığmıyordu. Çeviriciye kendi
      kuralları verildi (dikey boşluk sıfır, yükseklik 30) ve açılır
      liste kutuya sığacak genişlikte

### E35 · "Beklenmeyen bir hata" teşhis edilemiyordu

Kullanıcı yeni kalem eklerken bu uyarıyı aldı; sunucuda hiçbir iz yoktu.
Sebebi: çerçevenin hata işleyicisi HER durum için aynı mesajı
döndürüyordu — 404 (olmayan uç), 405 (yanlış yöntem), 400 (gövde
okunamadı) ve gerçek çökmeler aynı cümleyi veriyordu. Üstelik yalnız
5xx log'a yazılıyordu, yani 4xx sessizce kayboluyordu.

- [x] E35.1 Hata işleyicisi 4xx'i de log'a yazıyor (uyarı seviyesinde):
      yol, yöntem ve durum kodu ile
- [x] E35.2 Mesaj duruma göre: 404 "istenen uç bulunamadı" ·
      405 "bu uç bu yöntemle çağrılamıyor" · 400 "istek okunamadı" ·
      5xx "beklenmeyen bir hata oluştu". Olmayan bir uca yapılan istekle
      gerçek bir çökme artık ayırt ediliyor
- [x] E35.3 Masaüstü BOŞ KİMLİKLİ isteği hiç göndermiyor
      ("/items//components" gibi): gönderilmeden kesiliyor ve sebebi
      kullanıcıya Türkçe yazılıyor. O yol, bu mesajı iz bırakmadan
      üretebilen tek yoldu
- [x] E35.4 Uçtan uca denendi — yeni kalem (elle ve otomatik stok
      koduyla), yeni ana kalem, aynı kategoriye ikinci kalem, reçete
      yazma, özellik yazma, güncelleme ve okuma: hepsi temiz. Hata
      YENİDEN ÜRETİLEMEDİ; bir daha olursa artık sunucu günlüğünde
      hangi uç olduğu yazacak
- [x] E35.5 HATA: E35.3'teki guard fazla genişti — sondaki eğik çizgiyi
      de boş kimlik sayıyordu ve "/api/v1/users/" gibi GERÇEK uçları
      engelliyordu. Giriş ekranında kullanıcı listesi hiç yüklenmedi.
      Guard yalnız ortadaki boş bölüme ("//") daraltıldı; sondaki eğik
      çizgi bu projede meşru bir uç biçimi (users, business-partners,
      connections)
