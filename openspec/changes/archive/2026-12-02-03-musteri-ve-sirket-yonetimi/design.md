# Design

## Context

Motivasyon ve kapsam için bkz. proposal.md. Mevcut durumda yalnızca `identity`
modülü var. Bu change iki yeni modül ekliyor: `party` (Taraflar) ve `account`
(Hesap Bağlantıları). Her ikisi de identity modülünün kullandığı hexagonal yapıyı
(ADR-0005, ADR-0006) ve modül sınırını (ADR-0004) birebir takip ediyor.

Masaüstü tarafında mevcut `mainwindow.cpp` sidebar'ı düz bir menü listesi
tutuyor. Bu change sidebar'ı iç içe (nested) menü yapısına dönüştürüyor ve dört
yeni sayfa ekliyor.

## Goals / Non-Goals

**Goals:**
- İki backend modülü tam hexagonal katmanlarla kurmak
- Firma ve müşteri CRUD + API bağlantısı yönetimi
- Masaüstü'de dört yeni sayfa: Firma Bilgileri, API Bağlantıları, Müşteri Ekle,
  Müşteriler
- Sidebar'ı anlaşılan nested yapıya dönüştürmek

**Non-Goals:**
- API bağlantıları üzerinden gerçek veri çekme (Listeleme/Sipariş context'i)
- Tedarikçi yönetimi (ayrı change)
- React web ve Flutter mobil (bu change yalnız masaüstü)

## Decisions

### 1. Modül yerleşimi

```
modules/
  party/
    module.go                        COMPOSITION / Facade
    migrations/
      001_create_party_schema.up.sql
      001_create_party_schema.down.sql
    internal/
      domain/
        party.go                     DOMAIN — Party aggregate
        role.go                      DOMAIN — PartyRole value object
      application/
        ports.go                     OUTBOUND PORT — PartyRepository
        service.go                   INBOUND PORT — PartyService
      infrastructure/
        party_repository.go          DRIVEN ADAPTER — PostgreSQL
      api/
        handler.go                   DRIVING ADAPTER — Fiber
        dto.go                       DRIVING ADAPTER — istek/yanıt tipleri

  account/
    module.go                        COMPOSITION / Facade
    migrations/
      001_create_account_schema.up.sql
      001_create_account_schema.down.sql
    internal/
      domain/
        connection.go                DOMAIN — PlatformConnection aggregate
        platform.go                  DOMAIN — Platform enum + alan tanımları
      application/
        ports.go                     OUTBOUND PORT — ConnectionRepository, Encryptor
        service.go                   INBOUND PORT — ConnectionService
      infrastructure/
        connection_repository.go     DRIVEN ADAPTER — PostgreSQL
        encryptor.go                 DRIVEN ADAPTER — AES-256-GCM
      api/
        handler.go                   DRIVING ADAPTER — Fiber
        dto.go                       DRIVING ADAPTER — istek/yanıt tipleri
```

**Neden diğerini seçmedik:** Taraflar ve Hesap Bağlantıları tek modülde
birleştirilebilirdi. Seçmedik çünkü context map'te ayrı context'ler; veri
sahiplikleri farklı (taraf bilgisi firmanın, API kimliği pazaryerinin); farklı
hızlarda değişiyorlar. ADR-0004'ün modül = context kuralıyla tutarlı.

### 2. Veritabanı şemaları

Her modül kendi PostgreSQL şemasında yaşıyor (ADR-0016).

**party şeması:**
```
party.parties
  id          UUID PRIMARY KEY
  role        VARCHAR NOT NULL  -- 'owner', 'customer', 'supplier', ...
  title       VARCHAR NOT NULL  -- unvan
  tax_office  VARCHAR           -- vergi dairesi
  tax_number  VARCHAR           -- vergi numarası
  contact_name VARCHAR          -- yetkili kişi adı
  contact_phone VARCHAR         -- telefon
  contact_email VARCHAR         -- e-posta
  address     TEXT              -- adres
  active      BOOLEAN NOT NULL DEFAULT true
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()

  UNIQUE(role) WHERE role = 'owner'   -- tek sahip kısıtı
  UNIQUE(tax_number) WHERE tax_number IS NOT NULL AND tax_number != ''
```

**account şeması:**
```
account.platform_connections
  id          UUID PRIMARY KEY
  party_id    UUID NOT NULL     -- party.parties.id referans (gateway ile)
  platform    VARCHAR NOT NULL  -- 'trendyol', 'hepsiburada', ...
  credentials BYTEA NOT NULL    -- AES-256-GCM şifreli JSON
  status      VARCHAR NOT NULL DEFAULT 'untested'  -- 'untested', 'ok', 'failed'
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()

  UNIQUE(party_id, platform)   -- bir taraf × bir platform = tek bağlantı
```

**Neden diğerini seçmedik:** Kimlik bilgilerini alan başına ayrı sütunlarda
şifreleyebilirdik. Seçmedik çünkü her platformun alan sayısı farklı (Trendyol 3,
N11 2, IdeaSoft 3+URI). Tek `credentials` BYTEA sütununda şifreli JSON tutmak
platform eklemeyi migration'sız yapıyor.

### 3. Şifreleme yaklaşımı

`account` modülünün `Encryptor` portu `application/ports.go`'da tanımlanır.
Infrastructure'da `pkg/crypto` (veya modül içi `encryptor.go`) AES-256-GCM
uygular. Anahtar `SIFRELEME_ANAHTARI` ortam değişkeninden okunur (ADR-0022).

Akış:
1. Kullanıcı panelden kimlik bilgilerini girer
2. API katmanı DTO'yu alır, application'a iletir
3. Application `Encryptor.Encrypt(json)` çağırır
4. Infrastructure şifreli BYTEA'yı veritabanına yazar
5. Okurken ters yön: `Encryptor.Decrypt(bytea)` → JSON → DTO (maskelenerek)

**Neden diğerini seçmedik:** Transparent Data Encryption (PostgreSQL pgcrypto)
kullanabilirdik. Seçmedik çünkü uygulama seviyesinde şifreleme anahtarın
uygulama dışına çıkmamasını garanti ediyor; veritabanı yedeği çalınsa bile
anahtarsız okunamıyor.

### 4. Modüller arası iletişim

`account` modülü `party_id` tutuyor ama `party` tablosunu doğrudan okumaz
(ADR-0016). Taraf bilgisine ihtiyaç duyduğunda `party` modülünün gateway
arayüzünü kullanır (ADR-0012).

```
account.module.go  --(gateway)--> party.module.go
                                    |
                                    v
                              party.FindByID()
```

**Neden diğerini seçmedik:** Foreign key koyabilirdik. Seçmedik çünkü
cross-schema FK ADR-0016'ya aykırı; modül bağımsızlığını bozuyor.

### 5. Masaüstü sidebar yapısı

Mevcut düz menü listesi, iç içe (nested) yapıya dönüştürülüyor. Her alt menü
grubu bir `QWidget` container içinde yaşıyor; üst menü tıklandığında container
`setVisible(true/false)` ile açılıp kapanıyor.

Yeni sidebar yapısı:
```
OPERASYON
  Anlık Sipariş Ekranı         sayfa 0
  Siparişler                   sayfa 1
  Bileşen Veri Yönetimi        sayfa 2
  ▾ Müşteri ve Tedarikçi
    ▾ Müşteri Yönetimi
      ▾ Cari Hesaplı Müşteriler
        Müşteri Ekle            sayfa 7
        Müşteriler              sayfa 8
      Pazaryeri Müşterileri     sayfa 3 (placeholder)
      Web Sitesi Müşterileri    sayfa 3 (placeholder)
    ▸ Tedarikçi Yönetimi        (kapalı, placeholder)
  Marka Yönetimi                sayfa 4

YÖNETİM
  ▾ Kullanıcı Yönetimi
    Kullanıcı Ekle              dialog
    Kullanıcılar                sayfa 5
  ▾ Şirket Bilgileri
    Firma Bilgileri             sayfa 9
    API Bağlantıları            sayfa 10
  Admin Ayarları                sayfa 6
```

**Neden diğerini seçmedik:** QTreeWidget ile ağaç menü kullanabilirdik. Seçmedik
çünkü her öğenin stilini (ikon, padding, aktif durumu) QSS ile kontrol etmek
QTreeWidget'ta zor; düz QPushButton'lar + container toggle daha esnek.

### 6. Masaüstü sayfaları

Dört yeni sayfa `QStackedWidget`'a ekleniyor:

| Sayfa | İçerik |
|---|---|
| Müşteri Ekle (7) | Form: unvan, vergi bilgisi, iletişim, adres + "Pazaryeri API'si mevcut mu?" toggle + pazaryeri logoları |
| Müşteriler (8) | Tablo: unvan, yetkili, telefon, durum + arama kutusu |
| Firma Bilgileri (9) | Form: firma unvanı, vergi bilgisi, iletişim, adres |
| API Bağlantıları (10) | Kart grid: her servis bir kart (logo + durum + bağlan/düzenle butonu) |

Her sayfa ayrı bir `.cpp`/`.h` dosyası değil, `mainwindow.cpp` içinde
`buildPages()` metoduna ekleniyor — identity change'deki kalıpla aynı.

## Risks / Trade-offs

| Risk | Azaltma |
|---|---|
| Sidebar iç içe yapısı karmaşıklaşabilir | Maksimum 3 seviye, her seviye bir container QWidget |
| Şifreleme anahtarı kaybolursa tüm API bilgileri okunamaz | ADR-0031'deki yedekleme kuralı; `.env` yedekleme hatırlatması |
| `account` modülü `party` gateway'ine bağımlı | Gateway arayüzü dar tutulur (yalnız `FindByID`); bağımlılık yönü doğru (account → party) |
| Platform sayısı artınca `platform.go` enum şişer | Her platform kendi alan tanımını tutuyor; yeni platform eklemek tek dosya değişikliği |
