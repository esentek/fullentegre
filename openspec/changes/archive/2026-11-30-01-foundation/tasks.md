# Tasks

Her kod görevi, yazılan dosyaların `ROL` / `KALIP` başlığını da kapsar
([CLAUDE.md](../../../CLAUDE.md) dosya başlığı kuralı).

## 1. Go modülü ve bağımlılıklar

- [x] 1.1 `fullentegre/backend/go.mod` oluştur (`module fullentegre`, Go 1.25);
      `go build ./...` hatasız dönüyor
- [x] 1.2 Bağımlılıkları ekle — Fiber, pgx, golang-migrate, zap, viper;
      `go mod tidy` sonrası `go.sum` oluşuyor ve `go build ./...` geçiyor
- [x] 1.3 `.gitignore`'a Go derleme çıktılarını ve `backend/.env`'i ekle;
      `git status` derlenmiş binary'yi takip edilecek dosya olarak göstermiyor

## 2. Mimari kural denetleyicisi

Bu grup `design.md` → karar 2 ve 3'ü uygular. İlk grup olmasının sebebi: kural
denetleyicisi kurulmadan yazılan her dosya denetlenmemiş kalıyor.

- [x] 2.1 `pkg/archcheck/check.go` yaz — bir dosya yolu ve import listesi alıp
      ihlal listesi döndüren fonksiyon; üçüncü parti ayrımı import yolunun ilk
      parçasındaki noktaya bakar
- [x] 2.2 `pkg/archcheck/check_test.go` yaz — tablo testi: `domain/` içinde
      üçüncü parti import, `application/` içinde pgx/fiber/zap import,
      `domain/` içinde `application/` import, ve her biri için temiz karşılık;
      `go test ./pkg/archcheck/` geçiyor
- [x] 2.3 `pkg/archcheck/scan.go` yaz — verilen klasör ağacını `go/parser` ile
      tarayıp her `.go` dosyasının import listesini çıkarır; taranan dosya
      sayısını döndürür
- [x] 2.4 `pkg/archcheck/scan_test.go` yaz — geçici klasöre yazılan sahte
      dosyalarla taramayı doğrular (ihlalli dosya bulunuyor, temiz dosya
      bulunmuyor, boş klasör sıfır dosya döndürüyor); `go test` geçiyor
- [x] 2.5 `modules/arch_test.go` yaz — gerçek `modules/` ağacını tarar, ihlal
      varsa `t.Errorf` ile her birini ayrı satır olarak bildirir, taranan dosya
      sayısını `t.Logf` ile yazar; `go test ./modules/` geçiyor ve çıktıda
      "0 dosya tarandı" görünüyor

## 3. Yapılandırma okuma

Bu grup `specs/platform/configuration/spec.md` gereksinimlerini karşılar.

- [x] 3.1 `pkg/config/config.go` yaz — `config.yaml` ve ortam değişkeni okuma,
      öncelik sırası ortam > dosya > varsayılan; yapı
      [ADR-0028](../../../docs/02-architecture/adr/tr/0028-yapilandirma.md)
      örneğindeki alanları karşılıyor
- [x] 3.2 Zorunlu alan doğrulaması ekle — eksik ya da biçimsiz alanda hata
      döner, hata mesajı alan adını içerir ve **değeri içermez**
- [x] 3.3 `pkg/config/config_test.go` yaz — öncelik sırası (aynı alan hem
      dosyada hem ortamda → ortam kazanıyor), eksik zorunlu alan hatası,
      biçimsiz süre hatası, hata mesajının sır değeri içermediği;
      `go test ./pkg/config/` geçiyor
- [x] 3.4 `backend/config.yaml` ve `backend/.env.example` yaz — `.env.example`
      yalnız alan adlarını listeler, hiçbir değer içermez; `config.yaml` hiçbir
      sır alanı içermiyor

## 4. Log ve veritabanı havuzu

- [x] 4.1 `pkg/logger/logger.go` yaz — zap kurulumu, seviye yapılandırmadan
      okunur; `go test ./pkg/logger/` ile kurulumun hata vermediği doğrulanıyor
- [x] 4.2 `pkg/database/pool.go` yaz — pgx havuzu açma ve kapatma, bağlantı
      sayısı yapılandırmadan okunur
- [x] 4.3 `pkg/database/migrate.go` yaz — golang-migrate koşucusu,
      **uygulanacak adım yoksa başarı döndürür** (`design.md` → karar 7)
- [x] 4.4 `pkg/database/migrate_test.go` yaz — sıfır adımlı durumun hata
      döndürmediğini doğrular; `go test ./pkg/database/` geçiyor

## 5. HTTP sunucusu ve sağlık kontrolü

Bu grup `specs/platform/service-lifecycle/spec.md` içindeki canlılık ve hazırlık
gereksinimlerini karşılar.

- [x] 5.1 `pkg/httpserver/server.go` yaz — Fiber kurulumu, `/api/v1` grubu
      hazırlanır ama içine uç eklenmez
      ([ADR-0035](../../../docs/02-architecture/adr/tr/0035-api-sozlesmesi.md))
- [x] 5.2 `pkg/httpserver/health.go` yaz — `GET /health/live` her zaman 200;
      `GET /health/ready` veritabanı sorgusu ve şema kontrolü yapar,
      başarısızsa 503. `/api/v1` öneki almıyor
- [x] 5.3 Panik koruması ara katmanı ekle — istek işlenirken beklenmedik çökme
      olursa 500 döner ve süreç ayakta kalır
- [x] 5.4 `pkg/httpserver/health_test.go` yaz — canlılık ucu veritabanı kapalıyken
      de 200 dönüyor, hazırlık ucu veritabanı kapalıyken 503 dönüyor, panikleyen
      bir uç 500 döndürüyor ve sunucu ayakta kalıyor; `go test ./pkg/httpserver/`
      geçiyor

## 6. Açılış ve kapanış

Bu grup `specs/platform/service-lifecycle/spec.md` içindeki şema hazırlığı,
kapanış ve arka plan çökmesi gereksinimlerini karşılar.

- [x] 6.1 `cmd/server/main.go` yaz — açılış sırası
      [ADR-0027](../../../docs/02-architecture/adr/tr/0027-yasam-dongusu.md)'ye
      göre: yapılandırma → log → havuz → migration → HTTP. Migration
      başarısızsa HTTP başlatılmaz ve sıfırdan farklı çıkış kodu döner
- [x] 6.2 `signal.NotifyContext` ile kapanış kur — sinyal gelince yeni istek
      alınmaz, çalışan istekler biter, zaman sınırı yapılandırmadan okunur,
      sınır dolarsa süreç yine çıkar ve bu log'a yazılır
- [x] 6.3 Arka plan turu için panik koruması yardımcısı yaz — tur çökerse süreç
      ayakta kalır, çökme hata seviyesinde log'lanır. (Kullanıcısı olan ilk arka
      plan işi henüz yok; yardımcı ve testi şimdi yazılıyor çünkü
      `main.go` kapanış akışı buna dayanıyor)
- [x] 6.4 `cmd/server/main_test.go` yaz — migration hatasında HTTP'nin hiç
      başlatılmadığını ve çıkış kodunun sıfır olmadığını, panik koruyucusunun
      çökmeyi yuttuğunu doğrular; `go test ./cmd/...` geçiyor

## 7. Derleme, denetim ve dağıtım

- [x] 7.1 `.golangci.yml` yaz — gosec, errcheck, ineffassign, staticcheck etkin
      ([ADR-0030](../../../docs/02-architecture/adr/tr/0030-derleme-ci.md));
      `golangci-lint run` yerelde hatasız geçiyor
- [x] 7.2 `scripts/kontrol.ps1` yaz — `go vet`, `golangci-lint run`, `go test`,
      `govulncheck`, `go build` sırayla; biri başarısızsa betik sıfırdan farklı
      kod döndürüyor. Betik elle koşturulup doğrulanıyor
- [x] 7.3 `Dockerfile` yaz — çok aşamalı, `CGO_ENABLED=0`,
      `-ldflags="-s -w"`, çalışma aşaması alpine ve yalnız binary;
      `docker build` başarıyla tamamlanıyor
- [x] 7.4 `docker-compose.yml` yaz — postgres (kalıcı birim ve sağlık kontrolü
      ile) ve backend; backend postgres hazır olunca başlıyor
- [x] 7.5 `.github/workflows/ci.yml` yaz — beş adım, `golangci-lint` sürümü
      sabitlenmiş; iş akışı dosyası `act` ya da ilk push ile doğrulanıyor

## 8. Uçtan uca doğrulama

- [x] 8.1 `docker compose up` ile ayağa kaldır; `GET /health/live` 200 ve
      `GET /health/ready` 200 döndürüyor
- [x] 8.2 `docker compose stop` ile kapat; log'da kapanış sırasının
      ADR-0027'deki adımları izlediği ve sürecin 15 saniye içinde çıktığı
      görülüyor
- [x] 8.3 Postgres'i durdurup `GET /health/ready` çağır; 503 dönüyor ve
      `GET /health/live` aynı anda 200 dönmeye devam ediyor
- [x] 8.4 Kuralı kasıtlı ihlal eden geçici bir dosya yazıp `go test ./modules/`
      koştur; test kırmızıya düşüyor ve ihlal mesajı dosya yolunu gösteriyor.
      Dosya sonra siliniyor

## Workflow follow-up

- Aşama kaydını `development-stage` skill'i ile yaz (ekran yok, `00-temel/`
  altına ikinci girdi).
- Change'i arşivle; `platform/service-lifecycle` ve `platform/configuration`
  spec'leri ana spec'lere işlenir.
