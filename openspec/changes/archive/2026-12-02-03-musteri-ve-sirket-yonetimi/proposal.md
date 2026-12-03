# Proposal

## Why

FullEntegre kurulumunda firma bilgisi ve iş ortakları (müşteri, tedarikçi) henüz
yönetilemiyor. Firma kendisi bir taraf kaydına sahip değil; cari müşteriler
(paneline eriştiğimiz satıcılar, dropshipping yapanlar, toptan alanlar)
eklenemiyor ve listelenemiyor. Pazaryeri API bağlantıları da henüz firmaya ya da
müşteriye bağlanamıyor. Bu change, Taraflar ve Hesap Bağlantıları context'lerinin
ilk backend + masaüstü dilimini kuruyor.

## What Changes

- **Firma kaydı (sahip):** İlk kurulumda otomatik oluşan, silinemez, `Owner`
  rollü `Party` kaydı. Unvan, vergi no, adres, iletişim bilgisi.
- **Cari müşteri ekleme/listeleme:** `Customer` rollü `Party` kaydı oluşturma
  ve listeleme. Kişi/şirket bilgileri, iletişim, adres.
- **API bağlantıları:** Firma ve müşteri düzeyinde pazaryeri/kargo hesap
  bilgilerinin girilmesi ve saklanması. 9 servis: Trendyol, Hepsiburada, N11,
  Pazarama, Amazon (yakında), İdefix (yakında), PttAVM (yakında), IdeaSoft,
  Kargonomi. Kimlik bilgileri AES-256-GCM ile şifreli saklanır (ADR-0022).
- **Sidebar yeniden yapılandırma:** OPERASYON altında "Müşteri ve Tedarikçi"
  alt menüsü; YÖNETİM altında "Şirket Bilgileri → Firma Bilgileri + API
  Bağlantıları" alt menüsü.
- **Yeni modüller:** `modules/party` (Taraflar context'i) ve
  `modules/account` (Hesap Bağlantıları context'i) backend modülleri.

## Capabilities

### New Capabilities

- `party/owner-record`: Firma kaydı (sahip taraf)
  - Firma bilgileri CRUD (unvan, vergi no, adres, iletişim)
  - İlk kurulumda otomatik oluşturma (seed)
  - Tek sahip kısıtı ve silinemezlik
  - Firma bilgileri masaüstü sayfası

- `party/customer-management`: Cari müşteri yönetimi
  - Müşteri ekleme (kişi/şirket bilgisi, iletişim, adres)
  - Müşteri listeleme ve arama
  - Müşteri detay görüntüleme
  - Müşteri düzenleme ve pasife alma
  - "Pazaryeri API'si mevcut mu?" toggle'ı ile hesap bağlantısı tetikleme
  - Masaüstü formu ve liste sayfası

- `account/platform-connections`: Pazaryeri ve kargo API bağlantıları
  - Firma düzeyinde API bağlantısı ekleme/düzenleme/silme
  - Müşteri düzeyinde API bağlantısı ekleme/düzenleme/silme
  - 9 servis desteği (Trendyol, HB, N11, Pazarama, Amazon, İdefix, PttAVM, IdeaSoft, Kargonomi)
  - Kimlik bilgisi şifreli saklama (AES-256-GCM, ADR-0022)
  - Bağlantı doğrulama (test isteği)
  - Masaüstü API bağlantıları sayfası

### Modified Capabilities

_(Mevcut spec'lerde davranış değişikliği yok.)_

## Impact

### Dayandığı ADR'ler

| ADR | Ne diyor |
|---|---|
| ADR-0002 | Modüler monolit; on context |
| ADR-0004 | Modül sınırı; `modules/<context>/internal/` yapısı |
| ADR-0005 | Katmanlar; domain hiçbir şey import etmez |
| ADR-0006 | Port yerleşimi; outbound port `application/`'da |
| ADR-0012 | Gateway; modüller arası senkron iletişim |
| ADR-0016 | Veritabanı; modül başına ayrı PostgreSQL şeması |
| ADR-0022 | Kimlik bilgisi; AES-256-GCM ile şifreli saklama |
| ADR-0032 | Qt masaüstü; donanım erişimi gerektiği için Qt |
| ADR-0035 | API sözleşmesi; yeni uçlar `openapi.yaml`'a eklenir |
| ADR-0036 | Güvenlik tabanı; kayıt sahipliği kuralı |

### Etkilenen kod

- **Backend:** Yeni `modules/party/` ve `modules/account/` modülleri,
  `cmd/server/main.go`'da modül kaydı, yeni migration'lar, `openapi.yaml`
  güncelleme.
- **Masaüstü:** Sidebar yeniden yapılandırma (`mainwindow.cpp`), yeni sayfalar
  (Firma Bilgileri, API Bağlantıları, Müşteri Ekle, Müşteriler).
- **Veritabanı:** `party` ve `account` şemaları, migration dosyaları.

### Kapsam dışı

- Tedarikçi yönetimi (ayrı change)
- Pazaryeri müşterileri ve web sitesi müşterileri (otomatik düşen kayıtlar,
  sipariş context'iyle birlikte gelecek)
- API bağlantıları üzerinden gerçek veri çekme/gönderme (Listeleme ve Sipariş
  context'lerinin işi)
- Cari hesap bakiye takibi (Faturalandırma context'inin işi)
- React web ve Flutter mobil istemciler (bu change yalnız masaüstü)
