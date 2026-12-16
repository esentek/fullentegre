# Tasks

Sıra bilinçli: **1. bölüm bitince sayfa ekranda görülebiliyor.** Yeni alanlar
o aşamada boş/kapalı duruyor, backend 2–5 ile geliyor, 6 ikisini bağlıyor.

## 1 · Masaüstü yerleşimi — bakılabilir tasarım

- [x] 1.1 Üst bar: satıcı seçimi kutudan çıkıp ince şeride taşınıyor; satıcı
      yoksa şerit uyarı rengine dönüyor ve alttaki kutular kapalı
- [x] 1.2 `TEMEL BİLGİLER` üç alana iniyor: ana kalem adı, birim, tür.
      Stok kodu ve barkod kutudan çıkıyor
- [x] 1.3 `ÖZELLİKLER`, `MALİYET VE UYARI`, `DEPO VE TEDARİK`,
      `MARKA VE AÇIKLAMA` kutuları kaldırılıyor
- [x] 1.4 `NEYDEN OLUŞUR` başlığı `ANA KALEM İÇERİĞİ` oluyor; iki düğme
      başlığın altına geçiyor
- [x] 1.5 İçerik tablosu: kalem ismi, birim, stok kodu, barkod sabit kolonlar;
      her satırın sonunda `Güncelle` ve `Sil`
- [x] 1.6 Satır-içi form bileşeni: `Güncelle` ve `+ Yeni Kalem` satırı aşağı
      doğru açıp formu gösteriyor, kutunun dışına çıkmıyor
- [x] 1.7 Form alanları: asıl kalem adı, stok kodu, barkod, birim, miktar,
      tedarikçi, tedarikçi markası, birim maliyeti, satın alma linki, KDV
      oranı, kritik stok
- [x] 1.8 Formun sağ üstünde `+ Kalem Özellik Değeri Ekle`; küçük kutuda
      özellik adı, değer türü (metin / sayı) ve değer
- [x] 1.9 Eklenen özellikler formun altında listeleniyor, her birinin yanında
      kaldırma düğmesi
- [x] 1.10 Kutuda en çok bir form açık: ikinci `Güncelle` birinciyi kapatıyor
- [x] 1.11 `+ Var Olan Kalem` seçiciden dönen kalemi satır olarak ekliyor
- [x] 1.12 Toplam satırı tabloya ekleniyor (değerler 6. bölümde doluyor)
- [x] 1.13 Derleme ve ekranda elle bakış; yerleşim onaylanıyor

## 2 · Şema ve domain

- [x] 2.1 Migration: `item_attributes.value_type` ve `attr_number` kolonları,
      ikisini bağlayan `CHECK`
- [x] 2.2 `down` migration'ları
- [x] 2.3 `domain`: `AttributeValueType` (`text` / `number`), sayı değerinin
      `Quantity` olarak çözülmesi, çözülemezse hata
- [x] 2.4 `domain`: otomatik stok kodu üretimi için ön ek ve biçim
- [x] 2.5 Domain testleri

## 3 · Application

- [x] 3.1 `command/create_item_handler.go`: stok kodu boşsa üretim, en çok
      üç deneme
- [x] 3.2 `command/create_item_handler.go`: birim boşsa satıcının varsayılan
      birimi (`Adet`) konur
- [x] 3.3 Özellik yazan handler'lar: değer türü ve sayı doğrulaması
- [x] 3.4 `response.go`: özellik yanıtına değer türü ve sayı değeri
- [x] 3.5 `response.go`: içerik listesi yanıtına toplam dizisi
      (`[{ad, toplam}]`) ve miktar toplamı
- [x] 3.6 Command ve query testleri

## 4 · Infrastructure

- [x] 4.1 `item_repository.go`: özellik değer türü ve sayı kolonu
- [x] 4.2 `item_repository.go`: içerik toplamları — miktar toplamı yalnız tek
      birimde, ağırlıklı toplamlar `SUM(quantity * attr_number)`
- [x] 4.3 Stok kodu üretimi için satıcı içinde sıradaki numarayı veren sorgu
- [x] 4.4 Gerçek PostgreSQL ile repository testleri

## 5 · API ve sözleşme

- [x] 5.1 `openapi.yaml`: kalem ve özellik şemalarına yeni alanlar, içerik
      toplamları
- [x] 5.2 `cmd/server/main.go` `guards` tablosu: yeni önek varsa satır
- [x] 5.3 `openapi_test.go` uyum testi geçiyor

## 6 · Masaüstünü bağlama

- [x] 6.1 Özellik kutusu değer türünü gönderiyor; sayı reddedilirse hata
      kullanıcıya dönüyor
- [x] 6.2 Satır formu kaydedince gerçek kalem doğuyor ve satır güncelleniyor
- [x] 6.3 Sayısal özellikler tabloda kolon açıyor, metin özellikler açmıyor
- [x] 6.4 ~~Toplam satırı backend'den gelen değerlerle doluyor; birimler
      farklıysa miktar hücresi boş~~
      **İPTAL — 13-kalem-ekranlari / E32 ve E33.** Toplam satırı
      "reçetedeki her bileşenin her SAYI özelliğini satır miktarıyla
      çarp ve topla" diyordu. Sayılabilir bir özellik için anlamlı
      (2 top × 100 A4 = 200 yaprak), ölçü bildiren bir özellik için
      anlamsız (30 kg × 35 cm = 1050 "cm"). Hangi özelliğin toplanacağına
      program karar veremiyor; o kararı kullanıcı "Ana Kalem Cinsinden
      Toplam" formülüyle veriyor. Şerit kaldırıldı
- [x] 6.5 Stok kodu boş bırakılınca kaydedilen kalemde üretilmiş kod görünüyor

## 7 · Doğrulama

- [x] 7.1 Uçtan uca test: kalem açma, iki asıl kalem ekleme. Toplam
      doğrulaması 13-kalem-ekranlari'na taşındı: kategorinin toplamı
      artık "Ana Kalem Cinsinden Toplam" formüllerinden çıkıyor ve
      `TestUctanUcaAnaKalemToplamlari` onu sınıyor
- [x] 7.2 Uçtan uca test: stok kodu verilmeden açılan kalem, üretilen
      kodun tekilliği — `TestKalemEkleStokKoduUretiliyor`,
      `TestKalemEkleElleYazilanKodSayaciBozmuyor`,
      `TestKalemEkleStokKoduCakismasi`
- [x] 7.3 ~~Uçtan uca test: sayı özelliği ile ağırlıklı toplam, metin
      özelliğinin toplanmaması~~
      **İPTAL — 6.4 ile aynı gerekçe.** Ağırlıklı toplam kaldırıldı;
      yerine `TestUctanUcaReceteBilesenOzelligiOlanKalemOkunuyor` geldi
- [x] 7.4 `gofmt` · `go vet` · tam test takımı
- [x] 7.5 Masaüstü derleme ve elle kontrol listesi
