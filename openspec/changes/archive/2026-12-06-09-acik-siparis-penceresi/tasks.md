# Görevler

## 1 · Turun kapsadığı aralık taşınır

- [x] 1.1 `application/port.go`: `FetchResult`'a `CoveredSince time.Time` alanı
      eklenir. Yorumu şunu yazar: tek turluk değer, `Cursor`'a konmaz çünkü
      imleç turlar arasında yaşar.
- [x] 1.2 `application/port.go`: `Repository.MarkMissing` imzasına
      `kapsananEnEski time.Time` eklenir. Yorumuna çağıran sorumluluğu yazılır:
      sıfır değer geçilirse bütün açık paketler aday olur, bu yüzden
      `FetchResult.CoveredSince` sıfırsa metot ÇAĞRILMAZ.
- [x] 1.3 `infrastructure/postgres/order_queries.go`: `MarkMissing` sorgusuna
      `AND o.ordered_at >= $N` koşulu eklenir. Hem adaylık işaretleme hem
      iptale geçirme adımına; ikisi de aynı sınırla çalışır.
- [x] 1.4 `application/command/sync_orders_handler.go`: `MarkMissing` çağrısı
      `res.CoveredSince` geçirir. `CoveredSince` sıfırsa çağrı atlanır ve
      atlandığı log'a yazılır (sessiz atlama yok). Log `application/`
      katmanında yapılamadığı için (ADR-0006) `SyncOrdersResult` bir
      `MissingSkipped` alanıyla taşıyor, `cmd/server/main.go` yazıyor.
- [x] 1.5 `MarkMissing` sorgusu `nil` `seen` listesine karşı sağlamlaştırılır:
      `coalesce($5::text[], '{}'::text[])`. Bu görev sonradan eklendi —
      test yazılırken bulundu. `nil` geçilince pgx NULL yazıyor,
      `NOT (x = ANY(NULL))` NULL dönüyor ve tespit SESSİZCE kapanıyordu.
      Bugünkü çağıran hep boş dilim verdiği için üretimde oluşmuyordu;
      sessizce kapanan bir güvenlik mekanizması yine de kabul edilemez.

## 2 · Hepsiburada açık uçlarına pencere

- [x] 2.1 `hepsiburada.go`: `hbAsgariPencere` sabiti eklenir (asgari
      `timespan`). Değeri `24 * time.Hour` — ucun kendi varsayılanı, altına
      inmek daraltma olur.
- [x] 2.2 `hepsiburada.go`: `hbTimespan(w application.SyncWindow, now time.Time) int`
      yazılır. `w.Since`'den şimdiye kadarki süreyi saate çevirir, yukarı
      yuvarlar, `[hbAsgariPencere, hbMaxHistory]` aralığına kıstırır.
      `w.Since` sıfırsa `hbMaxHistory` döner.
- [x] 2.3 `fetchPackages` ve `fetchOpen` imzalarına `w application.SyncWindow`
      eklenir; `Fetch` zaten elinde tutuyor, geçirir.
- [x] 2.4 Her iki fonksiyonun `url.Values`'ına `timespan` eklenir.
- [x] 2.5 `fetchPackages` üstündeki "SAYFALAMA TUZAĞI VE ÇÖZÜMÜ" yorumu
      yeniden yazılır: ölçüm tablosu, parametresizliğin 24 saat anlamına
      geldiği, `limit+offset`'in pencereyi genişletmediği.
- [x] 2.6 `fetchStatuses` üstündeki "limit+offset, timespan yok" yorumu
      düzeltilir. Kapalı uçlarda `timespan` sonucu değiştirmiyor (ölçüldü:
      `/shipped` 5, `/delivered` 258, `/undelivered` 0 — üç değerde de aynı),
      bu yüzden o uçlara eklenmiyor. Yorum bunu ölçümle söyler.
- [x] 2.7 `Fetch` dönüşünde `CoveredSince` doldurulur: gönderilen
      `timespan`'den geri hesaplanır, `w.Since`'den değil. Gerçekten sorulan
      aralık yazılır.
- [x] 2.8 Hata yolunda (`yarim`) `CoveredSince` SIFIR bırakılır. Tur yarım
      bittiyse hiçbir aralık eksiksiz sorulmamıştır.

## 3 · Durum yorumları düzeltilir, davranış korunur

- [x] 3.1 `hepsiburada.go`: `hbPackage` tipine `Status string \`json:"status"\``
      eklenir. KULLANILMIYOR; alan, varlığının ölçülmüş bir olgu olduğunu
      kayda geçirmek için duruyor.
- [x] 3.2 `hbPackaged` yorumu düzeltilir. Bugün "uç bir durum alanı
      taşımıyor" diyor; ölçüm `"status":"Open"` döndürdüğünü gösterdi. Yeni
      yorum alanın VAR olduğunu ama kullanılmadığını ve niçin
      kullanılmadığını belge alıntısıyla yazar.
- [x] 3.3 `hbPaketUcu.ham` yorumu, yanıttaki `status` alanına bilerek
      bakılmadığını söyler.
- [x] 3.4 `channel_status` davranışı DEĞİŞMEZ: `/packages` ucundan gelen
      paket `uc.ham` ("Packaged") ile yazılmaya devam eder. Belge kaynağı:
      `uygulama_notlari.md` "Statü değerleri" tablosu — `Open` (packages)
      "gönderime hazır" demek, `Open` (orders) "paketlenmemiş" demek.

## 4 · Testler

- [x] 4.1 `hbTimespan` birim testi: `Since` sıfır, `Since` 1 saat önce,
      `Since` 3 gün önce, `Since` 1 yıl önce. Dördünde de sonuç
      `[24, 4320]` aralığında ve beklenen değerde.
- [x] 4.2 Adapter testi: açık uçlara giden istekte `timespan` var, kapalı
      uçlara gidende yok.
- [x] 4.3 Adapter testi: yanıt `"status":"Open"` taşısa bile
      `channel_status` `uc.ham` kalır. Bu test bir regresyonu kapatıyor —
      geliştirme sırasında tam tersi yapıldı ve panel bozuldu.
- [x] 4.4 `MarkMissing` repo testi (testcontainers): tabandan eski sipariş
      tarihli açık paket aday olmuyor; tabandan yeni olan oluyor.
- [x] 4.5 Handler testi: `CoveredSince` sıfır dönen turda `MarkMissing`
      çağrılmıyor.
- [x] 4.6 `go test ./... -p 1` tamamı geçer. `-p 1` zorunlu: testcontainers
      Windows'ta paralel paketle çakışıyor.
- [x] 4.7 `gofmt -l` ve `go vet ./...` temiz.

## 5 · Bozulan kayıtların taranması

- [x] 5.1 Tarama sorgusu çalıştırılır: `local_status='cancelled'` ve
      `channel_status` iptal ailesinden DEĞİL olan paketler. **Sonuç: 0
      satır** (dağıtım ve `1000000001`'in düzeltilmesinden sonra, iki satıcı
      ve dört pazaryerinin tamamında).
- [x] 5.2 Bulunan her paket canlı API'den tek tek doğrulanır
      (`/packages/merchantid/{m}/packagenumber/{p}`). Tarama boş döndüğü
      için doğrulanacak kayıt kalmadı. `1000000001` bu yolla doğrulandı:
      HTTP 200, `"status":"Open"`.
- [x] 5.3 `1000000001` kaydı elle düzeltildi (kargo saatine yetişmesi için);
      taramanın onu artık bulmadığı doğrulandı.

## 6 · Canlı doğrulama

- [x] 6.1 Açık paket sayısı Hepsiburada paneliyle karşılaştırıldı. **Sedila
      Teknoloji**: API `timespan` ile 5, bizde 5, paket numaraları birebir
      aynı. **Yazan Teknoloji**: kullanıcı panelden doğruladı, sayı aynı.
- [x] 6.2 24 saati geçmiş bir açık paketin bir sonraki turda iptal
      EDİLMEDİĞİ görülür. Bu, hatanın kapandığının tek gerçek kanıtı.
      **Ölçüldü**: dağıtım sonrası 5 dakika, 30 saniyede bir, 11 örnek;
      `1000000001` hepsinde `new` kaldı. Dağıtımdan önceki iki denemede
      3 dakika içinde `cancelled` oluyordu.
- [x] 6.3 Panelde pazaryeri durum sütunu ekranda doğrulandı. Hamile
      Meyveleri'nin paketleri "Gönderime Hazır", Yazan Teknoloji'nin
      siparişleri "Paketlenecek" görünüyor. İkisi de DOĞRU, çünkü iki ayrı
      uçtan geliyorlar: `/packages` ucundan gelen paket Hepsiburada'da
      paketlenmiş sayılıyor (`Packaged` → "Gönderime Hazır"), `/orders`
      ucundan gelen açık kalem henüz paketlenmemiş (`Open` →
      "Paketlenecek"). Aynı ham durum adının iki uçta zıt anlama gelmesi
      bu change'de spec'e girdi.
