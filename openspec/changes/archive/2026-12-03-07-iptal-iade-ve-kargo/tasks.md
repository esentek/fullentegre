# Tasks

Sıra bilinçli: önce sinyalin gelmesi (iptal/iade), sonra kaybolanın
kapanması, en son taşıyıcı değiştirme. İlk iki blok panelde yanlış
gösterilen veriyi düzeltiyor; üçüncüsü yeni yetenek.

## 1. Hazırlık

- [x] 1.1 ADR-0023'ü oku; kapalı sipariş turunun penceresini ve
      `ClosedOnly` bayrağının bugünkü kullanımını doğrula
- [x] 1.2 Dört adapter'ın mevcut iptal/iade eşlemesini tek tabloda çıkar;
      `design.md`'deki tabloyla karşılaştır, fark varsa düzelt
- [x] 1.3 Canlı veride her pazaryeri için İptal ve İade sekmelerindeki
      bugünkü sayıları kaydet (sonra karşılaştırmak için)

## 2. İade talebi portu (Trendyol)

- [x] 2.1 Port'ta `ClaimReport` tipini tanımla: sipariş numarası, paket
      numarası, ham durum, hedef yerel durum, cevap süresi
- [x] 2.2 Port'ta `ClaimFetcher` opsiyonel arayüzünü tanımla
- [x] 2.3 `FetchResult`'a iade raporlarını ekle ya da ayrı dönüş tipi
      kullan; karar gerekçesiyle birlikte yoruma yazılsın
- [x] 2.4 Trendyol adapter'ına `/claims` çağrısını ekle; sayfalama ve
      tarih penceresi kurallarını belgeden al
- [x] 2.5 `claimDate` GMT geliyor; GMT+3 çevirimini `isoNoZone`/epoch
      yardımcılarıyla yap, yeni tarih çözümleyici yazma
- [x] 2.6 İade statülerini yerel duruma eşle; hangi statünün İade'ye
      düşeceğine karar ver ve gerekçeyi yorumda yaz
- [x] 2.7 Yanıt alan adları canlıdan doğrulansın: kayıt geldiği hâlde
      hiçbiri okunamazsa hata dönsün ve alan adlarını bildirsin
- [x] 2.8 `module.go`'da `claimFetchers` tablosunu kur; yalnız Trendyol
- [x] 2.9 Kapalı sipariş turunda çağır; açık turda çağırma
- [x] 2.10 Test: iade talebi gelen teslim edilmiş paket İade'ye geçer
- [x] 2.11 Test: eşleşmeyen iade talebi turu düşürmez
- [x] 2.12 Test: iade talebi açık turda sorulmaz
- [x] 2.13 Mutasyon kontrolü: eşleme kaldırılınca 2.10 düşmeli

## 3. Diğer üç pazaryerinin iptal ve iadesi

- [x] 3.1 Hepsiburada: `ClaimCreated` ve iptal statülerinin eşlemesini
      doğrula; `/orders` ucunun hangi statüleri döndürdüğünü teyit et
- [x] 3.2 N11: `Claimed` ve `Rejected` statü turunda mı, eşlemeleri doğru
      mu — doğrula
- [x] 3.3 Pazarama: `6`, `13`, `14`, `7`, `8`, `10` kodlarının eşlemesini
      doğrula
- [x] 3.4 Test: her pazaryeri için iptal edilen paket İptal'e düşer
- [x] 3.5 Test: her pazaryeri için iade edilen paket İade'ye düşer
- [x] 3.6 Test: teslim edilmiş paket iptal bildirimi alırsa Teslim'de kalır

## 4. Kayıp paket tespiti

- [x] 4.1 Şema göçü: paketin kayıp adaylığının ilk görülme anı
- [x] 4.2 Domain'de bekleme süresi kuralı; zaman dışarıdan verilsin
- [x] 4.3 Senkron handler'ında o turda görülen paket kimliklerini topla
- [x] 4.4 Açık paketlerden o turda görülmeyenleri aday işaretle
- [x] 4.5 Geri gelen paketin adaylığını sil
- [x] 4.6 Süresi dolan adayı İptal'e geçir
- [x] 4.7 **Tur hatayla bittiyse hiçbir paket aday işaretlenmesin**
- [x] 4.8 İkinci bir doğrulama isteği ATILMASIN; o turun listesi kullanılsın
- [x] 4.9 Test: iki turda görünmeyen paket aday olur ama iptal olmaz
- [x] 4.10 Test: geri gelen paketin adaylığı silinir
- [x] 4.11 Test: süre dolunca paket iptal olur
- [x] 4.12 Test: hatalı tur aday işaretlemez
- [x] 4.13 Test: kapalı paket aday olmaz
- [x] 4.14 Mutasyon kontrolü: hata kontrolü kaldırılınca 4.12 düşmeli

## 5. İade süre göstergesi

- [x] 5.1 Yanıta iade cevap süresi alanını ekle
- [x] 5.2 Süresi geçmiş iade için işaret alanı ekle
- [x] 5.3 `openapi.yaml`'a yeni alanları yaz
- [x] 5.4 Masaüstünde İade sekmesinde kalan süreyi göster
- [x] 5.5 Test: süre bildirmeyen pazaryerinde alan boş kalır ve satır
      süresi geçmiş işaretlenmez

## 6. Taşıyıcı değiştirme — port ve beyan

- [x] 6.1 Port'ta `CargoCarrier` tipini tanımla (kod ve görünen ad)
- [x] 6.2 Port'ta `CargoCarrierChanger` opsiyonel arayüzünü tanımla:
      `Available` ve `Change`
- [x] 6.3 `Capabilities`'e `CarrierChangeSupported` ve
      `CarrierChangeStatuses` alanlarını ekle
- [x] 6.4 `module.go`'da `carrierChangers` tablosunu kur
- [x] 6.5 Yanıta `can_change_carrier` alanını ekle; kararı sunucu versin

## 7. Taşıyıcı değiştirme — adapter'lar

- [x] 7.1 Hepsiburada: `/changablecargocompanies` listeleme
- [x] 7.2 Hepsiburada: `/changecargocompany` değiştirme, 204 başarı
- [x] 7.3 Hepsiburada: `isCargoChangable` alanını oku ve beyana yansıt
- [x] 7.4 Pazarama: `PUT /order/update-packages` ile taşıyıcı değiştirme
- [x] 7.5 Pazarama: izin verilen taşıyıcı listesinin kaynağını belgeden
      bul; yoksa sabit listeyi gerekçesiyle yaz
- [x] 7.6 N11 ve Trendyol bu portu UYGULAMASIN; gerekçeyi yoruma yaz
- [x] 7.7 Hata sınıflandırması: kabul edilmedi / hız sınırı / ulaşılamadı
      ayrı `apperr` kodlarına çevrilsin
- [x] 7.8 Test: 409 "kabul edilmedi" mesajı verir
- [x] 7.9 Test: 429 "bekleyin" mesajı verir ve süre içerir
- [x] 7.10 Test: değişiklik sonrası paket numarası ve kargo kodu değişmez

## 8. Taşıyıcı değiştirme — use case ve uçlar

- [x] 8.1 `query/list_carriers_handler.go` — izin verilen taşıyıcılar
- [x] 8.2 `command/change_carrier_handler.go` — tek paket
- [x] 8.3 `command/change_carriers_handler.go` — toplu sarmalayıcı
- [x] 8.4 Rota tablosuna üç uç; mevcut `/packages` öneki altında
- [x] 8.5 Desteklemeyen pazaryerine gelen istek reddedilsin (ikinci
      savunma hattı)
- [x] 8.6 Her sorgu satıcı kimliğiyle çalışsın (ADR-0036)
- [x] 8.7 `openapi.yaml`'a üç uç ve şemaları
- [x] 8.8 Test: desteklenmeyen pazaryeri reddedilir
- [x] 8.9 Test: satıcı kimliği olmadan istek reddedilir
- [x] 8.10 Test: toplu işlemde biri patlarsa diğerleri devam eder

## 9. Masaüstü

- [x] 9.1 Taşıyıcı değiştirme kutusu: üstte şu anki taşıyıcı, altında
      izin verilenler
- [x] 9.2 Düğme yalnız `can_change_carrier` true ise etkin olsun
- [x] 9.3 Başarı: yeşil, yeni taşıyıcı adıyla
- [x] 9.4 Red: hangi pazaryerinin kabul etmediği yazsın
- [x] 9.5 Hız sınırı: bekleme süresiyle birlikte yazsın
- [x] 9.6 Toplu işlemler menüsüne taşıyıcı değiştirme
- [x] 9.7 Toplu seçimde birden çok pazaryeri varsa her biri için ayrı
      seçim sunulsun
- [x] 9.8 Pazaryeri hiç taşıyıcı döndürmezse kutu bunu söylesin ve istek
      atılmasın

## 10. Uçtan uca doğrulama

- [x] 10.1 Pazaryeri panelinden bir siparişi iptal et; bizde İptal'e
      düştüğünü gör — İPTAL EYLEMİ YAPILMADI (gerçek para), onun yerine
      pazaryerinde hâlihazırda iptal edilmiş siparişler gözlendi:
      Trendyol'da ham durumu `Cancelled` olan 2 paket bizim İptal
      sekmesinde duruyor. Ölçüm `design.md` §12
- [x] 10.2 Teslim edilmiş bir siparişe iade talebi aç; bizde Teslim'den
      düşüp İade'ye geçtiğini gör — TALEP AÇILMADI; son durum gözlendi:
      Trendyol `Returned` 1 paket ve Hepsiburada `UnDelivered` 1 paket
      İade'de, ikisi de Teslim'de DEĞİL. GEÇİŞİN KENDİSİ canlıda
      izlenmedi; Teslim → İade geçişi yalnız testlerle doğrulanmış durumda
- [x] 10.3 Hiçbir paketin iki sekmede birden görünmediğini doğrula —
      yapısal (`ck_packages_local_status` tek değere kilitliyor) ve canlı
      (631 paket, sekme toplamı 631, tekil kimlik 631). `design.md` §12
- [ ] 10.4 Hepsiburada'da paketlenmiş bir siparişi iptal et; kayıp
      tespitinin onu kapattığını gör — AÇIK VE CANLI DENENEMEZ. Canlı
      veride `missing_since` dolu hiç paket yok, yani kayıp tespiti hiç
      tetiklenmedi. Tetiklemenin tek yolu gerçek bir iptal; iptal satıcıya
      para olarak yansıdığı için yapılmıyor. Paketlemek ya da paketi
      bozmak yerine geçmiyor: paketlenen paket `/shipped` ucunda
      görünmeye devam ediyor, bozulan paket açık listeye geri dönüyor —
      ikisinde de paket "kaybolmuyor". Mantık sahte sunucu testleriyle ve
      üç korumayla (3 dakika bekleme, `FullOpenListing` beyanı, yalnız
      açık durumlar) doğrulanmış durumda. `design.md` §3 ve §9
- [x] 10.5 Taşıyıcıyı değiştir; pazaryeri panelinde de değiştiğini gör —
      Trendyol ve Hepsiburada'da kullanıcı denedi, pazaryeri panelinde
      değişti. Hepsiburada "paketlenecek" durumu için kalem ucu gerekti
- [x] 10.6 Aynı pakete üst üste taşıyıcı değiştir; hız sınırı mesajını gör
      — kullanıcı canlıda denedi, mesaj çıktı
- [x] 10.7 İptal ve İade sayılarını 1.3'teki kayıtla ve pazaryeri
      paneliyle karşılaştır — 1.3 kaydıyla karşılaştırma yapıldı
      (`design.md` §12): değişen tek sayı Hepsiburada İade 0 → 1, yani
      işin hedefi. N11 ve Pazarama'nın sıfırı hiçbir şey söylemiyor, o iki
      pazaryerinin hiç siparişi yok. PAZARYERİ PANELİYLE karşılaştırma
      yalnız Trendyol Kargoda sekmesi için yapıldı (13 = 13)
- [x] 10.8 Tam test takımı `-p 1` ile geçsin — 33 paket geçti, düşen yok,
      çıkış kodu 0. `-p 1` zorunlu: paralel paketler testcontainers'ı
      Windows'ta düşürüyor
- [x] 10.9 `gofmt`, `go vet` ve mimari import testi temiz olsun —
      `gofmt -l .` boş, `go vet ./...` sessiz, `go test ./modules/` geçti

## 11. Açık kararlar — kapatılacak

- [x] 11.1 Trendyol taşıyıcı değiştirme ucunun adresi ve gövdesi
      portaldan teyit edilsin; `design.md`'ye yazılsın
- [x] 11.2 İade talebinin nerede saklanacağına karar ver (paket satırında
      alan / ayrı tablo); `design.md`'yi güncelle
- [x] 11.3 Kayıp paket bekleme süresine karar ver; sabit mi, pazaryerine
      göre mi
