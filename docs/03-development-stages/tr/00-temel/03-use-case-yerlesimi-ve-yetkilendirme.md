# Use case yerleşimi ve yetkilendirme

- **Tarih:** 2026-12-02
- **Ekran:** yok — üç modülün iç yapısı, yetkilendirme bağlantısı ve sözleşme testi
- **OpenSpec change:** yok (iki bitmiş change bu gün arşivlendi)

## Ne istendi

Önceki gün `partners` modülü yeni bir yapıya geçirilmişti: `application/service.go`
yerine use case başına handler, `api/handler.go` yerine rota tablosu. İstek üç
parçaydı. Birincisi, handler demetini tutan struct'ların `api/` katmanından
`application/` katmanına taşınması. İkincisi, `identity` ve `account`
modüllerinin de aynı yapıya geçirilmesi, ilgili ADR'lerin ve `CLAUDE.md`'nin
güncellenmesi, bitmiş OpenSpec change'lerinin arşivlenmesi. Üçüncüsü,
tanımlanmış ama hiçbir rotaya uygulanmamış olan panel izni kontrolünün
gerçekten devreye alınması.

## Ne yapıldı

- **Struct taşıma denendi, olmadı.** `application` paketi `command`'ı import
  edemiyor çünkü `command` zaten `application`'ı import ediyor — Go'da import
  cycle, derleyici reddediyor. Demet `api/server.go` içinde kaldı; gerekçesi
  ADR-0040'a yazıldı.
- **ADR-0040 yazıldı.** Kod ADR-0011'in `Karar` bölümüyle çelişiyordu (tek düzey
  `Application` struct'ı, tek `application` paketi). ADR yerinde düzeltilmedi;
  yeni karar yazıldı, eskisinin başına hangi maddenin taşındığı eklendi.
- **`identity` ve `account` dönüştürüldü.** `service.go` ve `api/handler.go`
  kalktı; use case başına handler dosyası, `command/` ve `query/` ayrımı geldi.
  `identity/module.go` içinde duran use case gövdeleri (kullanıcı oluşturma,
  güncelleme, listeleme, etkinlik) handler'lara taşındı — composition root artık
  yalnız kurup bağlıyor.
- **Panel izni devreye alındı.** `RequirePerm` tanımlıydı ama hiçbir rotaya
  uygulanmamıştı: jeton isteniyor, rol kontrol edilmiyordu. Korunan dört uç
  öneki için panel haritası kuruldu. Bir uç iki panelden erişildiği için
  `RequireAnyPerm` eklendi.
- **Sözleşme uyum testi yazıldı.** Kodun kayıtlı rota listesi ile
  `openapi.yaml` karşılaştırılıyor. Yazılırken `DELETE /business-partners/{id}`
  ucunun sözleşmede hiç olmadığı ortaya çıktı.
- **Dört hata düzeltildi** (aşağıda).
- **İki OpenSpec change arşivlendi**, spec'leri ana spec ağacına işlendi.

## Düzeltilen hatalar

| Hata | Sebep |
|---|---|
| Bağlantı ekleme 500 veriyordu | Tabloda kolon `party_id`, kodda `business_partner_id`. İlk migration dosyası **uygulandıktan sonra** elle düzeltilmiş; veritabanı o sürümü uygulanmış saydığı için düzeltme hiç çalışmamış |
| 500'ler hiçbir yere loglanmıyordu | `WriteError` yanıtı kendisi yazıp `nil` döndüğü için Fiber'ın `ErrorHandler`'ı hiç tetiklenmiyordu |
| `?business_partner_id=` çalışmıyordu | `Serve` gövde ve yol parametresini bağlıyor, sorgu dizisini bağlamıyordu |
| Test takımı rastgele düşüyordu | Beş paket aynı anda testcontainers ile PostgreSQL kaldırıyor |

Birinci hata bugünkü işten değil; `party` → `partners` yeniden adlandırmasından
beri kırıktı ve masaüstündeki "Bağlan" düğmesi pencere açmadığı için hiç
tetiklenmemişti.

## Context ve kod

| | |
|---|---|
| Context | `Identity & Access` · `Business Partners` · `Sales Platform Accounts` |
| Şema ve tablo | `account.platform_connections` (kolon `party_id` → `business_partner_id`, indeks adı) |
| Mekanizma | migration · yetkilendirme middleware · jenerik HTTP adapter · testcontainers |

Yeni aggregate, value object ya da domain olayı üretilmedi; iş mevcut
davranışın yerleşimini ve korunmasını değiştirdi.

## Yetki haritası

Korunan uç öneki başına gereken panel izni. Harita `cmd/server/main.go`
içindeki `guards` tablosunda; yeni korunan önek eklenince oraya satır eklenir.

| Uç öneki | Gereken izin |
|---|---|
| `/activity` | `panel.admin` |
| `/users` | `panel.ayarlar` |
| `/business-partners` | `panel.musteri` |
| `/connections` | `panel.ayarlar` **veya** `panel.musteri` |

Son satırın sebebi: API bağlantısı hem "Firma Bilgileri" hem "Müşteri Ekle"
ekranından yönetiliyor. Tek izne bağlanırsa ekranlardan biri çalışmaz.

Rol başına ölçülen sonuç:

| Rol | `/activity` | `/users` | `/business-partners` | `/connections` |
|---|---|---|---|---|
| admin (muaf) | 200 | 200 | 200 | 200 |
| yonetici | 403 | 200 | 200 | 200 |
| kargo_hazirlama | 403 | 403 | 200 | 200 |
| depo | 403 | 403 | 403 | 403 |

## Uygulanan kararlar

- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) use case
  yerleşimi, `command/` ve `query/` ayrımı — **bu gün yazıldı**
- [ADR-0011](../../../02-architecture/adr/tr/0011-mediator-yok.md) handler demeti
  maddesi ADR-0040'a taşındı; mediator kararı yürürlükte
- [ADR-0038](../../../02-architecture/adr/tr/0038-yetkilendirme-modeli.md) panel
  seviyesi yetki, admin muafiyeti
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kural 5:
  yetki sunucuda kontrol edilir
- [ADR-0035](../../../02-architecture/adr/tr/0035-api-sozlesmesi.md) uyum testi
  yazıldı; her uç `openapi.yaml`'da
- [ADR-0024](../../../02-architecture/adr/tr/0024-hata-yonetimi.md) beklenmeyen
  hata loglanır, beklenen hata loglanmaz
- [ADR-0006](../../../02-architecture/adr/tr/0006-port-yerlesimi.md) outbound port
  `application/`'da, inbound port tek jenerik `Handler[I,O]`
- [ADR-0015](../../../02-architecture/adr/tr/0015-manuel-dependency-injection.md)
  elle bağlama; `newModuleSet` + `registerRoutes`
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) kolon adı
  düzeltmesi yeni migration ile, uygulanmış dosya değiştirilmeden
- [ADR-0029](../../../02-architecture/adr/tr/0029-test-stratejisi.md) birim ve
  entegrasyon testleri
- [ADR-0030](../../../02-architecture/adr/tr/0030-derleme-ci.md) CI test koşumu
  `-p 1` ile sıraya alındı
- [ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) `openapi.yaml`
  ve arşivlenen spec'lerde `taraf` → `iş ortağı`
