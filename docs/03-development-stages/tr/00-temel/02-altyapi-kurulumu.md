# Altyapı kurulumu

- **Tarih:** 2026-11-30
- **Ekran:** —
- **OpenSpec change:** `01-foundation`

## Ne istendi

Temel belgeler yazıldıktan sonra uygulamanın ayağa kalkabilmesi için gereken
altyapının kurulması. Henüz hiçbir iş mantığı yok; amaç programın açılıp
kapanabilmesi, veritabanına bağlanabilmesi, sağlık kontrolünü geçebilmesi ve
bütün bunların Docker konteynırında çalışabilmesi.

## Ne yapıldı

**Proje yerleşimi:**

- `fullentegre/backend/cmd/server/main.go` — programın giriş noktası
- `fullentegre/backend/pkg/` — paylaşılan altyapı paketleri
- `fullentegre/backend/modules/` — modüllerin geleceği yer (şimdilik boş)

**Altyapı paketleri (`pkg/`):**

- `config/` — YAML dosyasından yapılandırma okuma, ortam değişkenlerinden
  gizli bilgi alma, doğrulama
- `logger/` — zap üzerine kurulu yapılandırılabilir log yazıcı
- `database/pool.go` — pgx bağlantı havuzu (açma, kapatma, sağlık kontrolü)
- `database/migrate.go` — modül başına şema adımları (golang-migrate)
- `database/redact.go` — hata mesajlarından şifre temizleme
- `httpserver/server.go` — Fiber HTTP sunucusu kurulumu ve başlatma
- `httpserver/health.go` — `/health/live` ve `/health/ready` uçları
- `httpserver/recover.go` — panik koruması (HTTP istekleri ve arka plan işleri)

**Açılış ve kapanış:**

- `main.go` beş adımı sırayla kuruyor: yapılandırma → log → veritabanı →
  şema adımları → HTTP sunucusu
- Graceful shutdown: `signal.NotifyContext` ile sinyal yakalama, `defer` ile
  temizlik sıralama
- Docker HEALTHCHECK → `/health/ready` → veritabanı ping zinciri

**Docker ve CI:**

- `Dockerfile` — iki aşamalı derleme (Go derleyici → temiz çalışma konteynırı)
- `docker-compose.yml` — PostgreSQL + uygulama birlikte ayağa kalkıyor
- `scripts/kontrol.ps1` — yerel geliştirme kontrol betiği
- `.github/workflows/` — GitHub Actions CI

**Mimari kurallar:**

- `modules/arch_test.go` — katman kuralını zorlayan import testi
- Her dosyada ROL / KALIP başlığı

## Context ve kod

| | |
|---|---|
| Context | henüz yok; modüller bu altyapıya takılacak |
| Şema ve tablo | migration altyapısı hazır, tablo tanımı yok |
| Mekanizma | yapılandırma, bağlantı havuzu, sağlık kontrolü, panik koruması |

## Uygulanan kararlar

- [ADR-0003](../../../02-architecture/adr/tr/0003-go-ve-fiber.md) — Go ve Fiber
- [ADR-0004](../../../02-architecture/adr/tr/0004-modul-siniri.md) — modül sınırı ve
  proje ağacı
- [ADR-0005](../../../02-architecture/adr/tr/0005-katmanlar.md) — katmanlar ve
  bağımlılık yönü
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) — modül başına
  şema adımları
- [ADR-0027](../../../02-architecture/adr/tr/0027-yasam-dongusu.md) — açılış ve
  kapanış sırası
- [ADR-0028](../../../02-architecture/adr/tr/0028-yapilandirma.md) — yapılandırma
- [ADR-0030](../../../02-architecture/adr/tr/0030-derleme-ci.md) — derleme ve CI
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) — güvenlik
  tabanı (şifre temizleme, hata sızdırmama)

## Sırada ne var

İlk iş context'i (bounded context) kurmak — sipariş modülü gelecek. Modülün
kendi `internal/` yapısı, port/adapter'ları ve migration dosyaları bu altyapıya
oturacak.
