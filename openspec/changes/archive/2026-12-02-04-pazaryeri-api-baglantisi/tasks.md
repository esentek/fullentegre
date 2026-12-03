# Tasks

Sıra bağlayıcı: taşıma katmanı olmadan adapter yazılamaz, adapter olmadan use
case doğrulanamaz, use case olmadan masaüstü bağlanamaz.

## 1. Dayanıklı HTTP taşıma katmanı

- [x] 1.1 `sony/gobreaker/v2`, `hashicorp/go-retryablehttp` ve
      `golang.org/x/time/rate` bağımlılıklarını ekle, `go.mod` ve `go.sum`'ı
      güncelle, `govulncheck`'i çalıştır
- [x] 1.2 `pkg/httpclient/client.go` — zaman aşımı ve yeniden deneme taşıyan
      istek sarmalayıcısı; dosya başlığına ROL `DRIVEN ADAPTER` ve KALIP
      `Decorator` yaz
- [x] 1.3 `pkg/httpclient/breaker.go` — anahtar başına devre kesici; anahtar
      `<kaynak>:<satıcı>`, eşik ve açık kalma süresi yapılandırmadan (ADR-0021)
- [x] 1.4 `pkg/httpclient/limiter.go` — anahtar başına hız sınırı, aynı anahtar
      biçimiyle
- [x] 1.5 Hata sınıflandırması: zaman aşımı, bağlantı hatası ve 5xx `External`,
      401/403 çağırana olduğu gibi dönsün (`pkg/apperr`)
- [x] 1.6 Birim testleri — zaman aşımı, yeniden deneme sayısı ve 4xx'te yeniden
      denememe davranışı (`httptest` ile sahte sunucu)
- [x] 1.7 Birim testleri — devre kesicinin eşikte açılması, açıkken isteği hiç
      atmaması, süre sonunda yeniden denemesi
- [x] 1.8 Birim testleri — hız sınırının ikinci isteği beklettiği, farklı
      hedeflerin birbirini etkilemediği
- [x] 1.9 Yapılandırma: zaman aşımı, deneme sayısı, devre kesici eşiği ve
      pazaryeri başına hız sınırı `config.yaml`'a, `pkg/config` doğrulamasıyla

## 2. Domain düzeltmeleri ve bağlantı durumu

- [x] 2.1 `account/internal/domain/platform.go` — Kargonomi alan listesini tek
      jetona indir
- [x] 2.2 `platform.go` — Trendyol alan listesine entegratör adı alanını ekle
      (zorunlu değil)
- [x] 2.3 `platform.go` — IdeaSoft'u devre dışı listeye al; alan listesi kalsın
      ama bağlantı kurulamaz olsun
- [x] 2.4 `platform.go` — pazaryeri başına yönlendirme metni (panelde izlenecek
      menü yolu) alanı ekle
- [x] 2.5 `account/internal/domain/connection.go` — `disconnected` durumunu ve
      `Disconnect()` metodunu ekle; `MarkOK`/`MarkFailed` ile ilişkisini kur
- [x] 2.6 Domain birim testleri — yeni durum geçişleri, devre dışı platforma
      bağlantı kurulamaması, Kargonomi tek alan
- [x] 2.7 `account/migrations/003_*.sql` — durum kümesini genişleten şema adımı;
      uygulanmış dosyalara dokunulmaz
- [x] 2.8 Şema adımı entegrasyon testi (testcontainers) — migration ileri ve
      geri çalışıyor

## 3. Doğrulama port'u ve pazaryeri adapter'ları

- [x] 3.1 `account/internal/application/port.go` — doğrulayıcı outbound port'u
      tanımla; girdi kimlik bilgileri, çıktı üç hata sınıfından biri
- [x] 3.2 `infrastructure/verify/trendyol.go` — Basic kimlik + zorunlu istemci
      kimliği başlığı; entegratör adı boşsa kendi entegrasyonu değeri
- [x] 3.3 `infrastructure/verify/hepsiburada.go` — Basic kimlik; yetki
      beklemede hâlini ayırt eden kontrol
- [x] 3.4 `infrastructure/verify/n11.go` — iki başlıkla kimlik, tek kayıtlık
      sorgu
- [x] 3.5 `infrastructure/verify/pazarama.go` — jeton alma adımı, jeton
      dönerse doğrulanmış
- [x] 3.6 `infrastructure/verify/kargonomi.go` — Bearer jeton, bakiye sorgusu
- [x] 3.7 Platform başına adapter seçen fabrika; bilinmeyen platform için
      anlamlı hata
- [x] 3.8 Adapter birim testleri — her pazaryeri için başarılı yanıt
      (`httptest` sahte sunucu)
- [x] 3.9 Adapter birim testleri — 401/403 yetki hatasına, zaman aşımı
      ulaşılamadıya eşleniyor
- [x] 3.10 Trendyol birim testi — istemci kimliği başlığı gönderilmezse
      isteğin hiç atılmadığı; başlığın iki biçimi
- [x] 3.11 Hepsiburada birim testi — yetki beklemede hâlinin yetki
      hatasından ayrıldığı

## 4. Use case'ler

- [x] 4.1 `application/command/test_connection_handler.go` — sahte gövdeyi
      kaldır, doğrulayıcı port'unu kullan, sonucu bağlantı durumuna yaz
- [x] 4.2 `application/command/disconnect_connection_handler.go` — yeni handler;
      durumu `disconnected` yapar, kimlik bilgisini silmez
- [x] 4.3 `application/command/update_connection_handler.go` — maskeli gelen
      alanı "değiştirilmedi" sayıp saklı değeri koru
- [x] 4.4 `application/command/create_connection_handler.go` — devre dışı
      platforma bağlantı kurulmasını reddet
- [x] 4.5 `application/query/list_platforms_handler.go` — yönlendirme metnini
      ve alan listesini yanıta ekle
- [x] 4.6 `application/query/list_connections_handler.go` — kart durumunu
      verecek alanları yanıta ekle
- [x] 4.7 `module.go` — doğrulayıcı fabrikasını ve yeni handler'ı bağla
- [x] 4.8 Command birim testleri — doğrulama başarılı/başarısız durum yazımı,
      başarısızlıkta kaydın korunması
- [x] 4.9 Command birim testleri — bağlantı kesme, kesilmiş bağlantının
      yeniden doğrulanması
- [x] 4.10 Command birim testleri — maskeli alanın korunması, yazılan alanın
      değişmesi, düz metnin yanıta hiç girmemesi
- [x] 4.11 Query birim testleri — alan listesi ve yönlendirme metni, devre dışı
      platformun işaretlenmesi

## 5. API ucu ve sözleşme

- [x] 5.1 `internal/api/server.go` — bağlantı kesme ucunu kaydet; doğrulama ucu
      mevcut, dönüş tipini güncelle
- [x] 5.2 `openapi.yaml` — yeni uç ve değişen yanıtlar; 401/403 ve 502
      durumları
- [x] 5.3 Uyum testini çalıştır (`cmd/server/openapi_test.go`) — kod ile
      sözleşme aynı
- [x] 5.4 Yetki haritasını gözden geçir — `/connections` öneki değişmiyor,
      doğrula

## 6. Masaüstü — durumlu pazaryeri ızgarası

- [x] 6.1 `desktop/src/platformgrid.{h,cpp}` — iş ortağı kimliği alan, platform
      listesini ve mevcut bağlantıları yükleyen bileşen
- [x] 6.2 Kart üç durumu gösterecek: bağlantı yok, bağlı, bağlı değil
- [x] 6.3 Devre dışı ve "yakında" platformların kartlarını ayırt et
- [x] 6.4 `mainwindow.cpp` — üç sayfadaki (API Bağlantıları, Müşteri Ekle,
      Müşteri Detayı) eski durumsuz ızgarayı yeni bileşenle değiştir
- [x] 6.5 `apiclient.{h,cpp}` — bağlantı kesme ve doğrulama çağrıları

## 7. Masaüstü — pazaryerine özel form

- [x] 7.1 `desktop/src/platformcredentialdialog.{h,cpp}` — alanları sunucudan
      gelen listeye göre kuran form
- [x] 7.2 Gizli alanlar okunamaz, göz düğmesiyle açılıp kapanıyor
- [x] 7.3 Yönlendirme metnini formun içinde göster
- [x] 7.4 Yeni kayıtta tek düğme (kaydet ve bağlan); var olan kayıtta iki düğme
      (güncelle ve bağlan, bağlantıyı kes)
- [x] 7.5 Sonuç gösterimi: başarıda yeşil bildirim, başarısızlıkta hangi
      bilginin kontrol edileceğini söyleyen uyarı kutusu
- [x] 7.6 Ulaşılamadı ve yetki beklemede hâllerine ayrı mesaj
- [x] 7.7 Zorunlu alan boşsa kaydetmeyi engelle
- [x] 7.8 Güncelleme formunda maskeli değerleri göster; dokunulmayan alanı
      değiştirilmemiş olarak gönder
- [x] 7.9 Formu mevcut tasarım diline uydur (kutu boyutları, başlık, alt bar)

## 8. Uçtan uca doğrulama

- [x] 8.1 Masaüstünü derle, uygulamayı aç, Şirket Bilgileri → API Bağlantıları
      sayfasında üç kart durumunu gör
- [x] 8.2 Gerçek anahtarla bir pazaryerine bağlan; başarılı doğrulamayı ve
      kartın bağlı duruma geçtiğini gör
- [x] 8.3 Anahtarı bilerek bozup başarısız doğrulamayı ve mesajı gör; kaydın
      durduğunu doğrula
- [x] 8.4 Bağlantıyı kes, kartın bağlı değile döndüğünü ve bilgilerin
      korunduğunu gör; yeniden bağlan
- [x] 8.5 Aynı akışı Müşteri Detayı sayfasında bir müşteri için tekrarla
- [x] 8.6 Veritabanında kimlik bilgisinin şifreli durduğunu, düz metnin hiçbir
      yerde bulunmadığını doğrula
- [x] 8.7 Log'da anahtar sızmadığını doğrula
- [x] 8.8 `go test -p 1 ./...` tamamını koştur; `gofmt` ve `go vet` temiz
- [x] 8.9 Aşama belgesini yaz (`docs/03-development-stages/`)
