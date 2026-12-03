# Proposal

## Why

Firmanın ve müşterilerin resmî unvanı ile kanallardaki (pazaryeri, web sitesi)
mağaza adı aynı değil. Üstelik aynı iş ortağının mağaza adı **her kanalda
farklı olabiliyor**: istenen ad bir kanalda alınmışsa değiştirilmek zorunda
kalınıyor.

```
Unvan (resmi)        Kirmizi Beyaz Ogullari Gida Ltd. Sti.
Trendyol magazasi    Hamile Meyveleri
Hepsiburada magazasi Hamile Meyveleri2        <- ad alinmis, degistirilmis
N11 magazasi         HamileMeyveleri
```

Sipariş paneli siparişleri satıcıya göre gruplayacak. Gruplamayı unvana göre
yaparsak kullanıcı ekranda tanımadığı bir ad görüyor; kanal mağaza adına göre
yaparsak aynı satıcı üç ayrı başlık altında bölünüyor.

Eksik olan şey, bu farklı adları sistemde tek bir ad altında toplayan alan.
İş ortağı kaydında böyle bir alan yok.

Şimdi gerekiyor çünkü API bağlantıları girilmeye başlandı; bağlantılar iş
ortağına bağlanıyor ve sipariş çekme bir sonraki faz. Alan sonradan eklenirse
girilmiş bağlantıların sahibi adsız kalıyor ve geriye dönük doldurulması
gerekiyor.

## What Changes

**İş ortağı kaydına tek bir alan ekleniyor: kanal satıcı adı.**

Bağlantı başına değil, kayıt başına. Sebebi: ad zaten kanalların farklı
adlarını birleştirmek için var; kanal başına tutulsaydı birleştirecek bir şey
kalmazdı.

Terim sözlüğe yazıldı: `kanal satıcı adı` → `ChannelSellerName`
([sözlük](../../../docs/01-domain-design/05-sozluk/05-sozluk.md)). Koddaki
`Seller` adı iş ortağı **rolü** için kullanıldığından başına `Channel`
geliyor; "kanal" sözlükte pazaryeri ve web sitesini birlikte anlatan yerleşik
kelime.

**Zorunlu değil, ama dolduruldu ise benzersiz.**

- Zorunlu değil: mevcut kayıtlar (firma ve müşteriler) bu alan olmadan
  oluşturuldu; onları güncellenemez hâle getirmemek için boş kalabiliyor.
- Benzersiz: iki iş ortağı aynı adı taşırsa sipariş paneli ikisinin
  siparişlerini tek başlık altında birleştirir. Bu, ancak siparişler geldiğinde
  fark edilen bir hata olurdu.

**Üç formda görünüyor.** İş ortağı kaydını düzenleyen her ekran:

| Ekran | Yer |
|---|---|
| Yönetim → Şirket Bilgileri → Firma Bilgileri | Kişisel Firma Bilgileri bölümü, unvanın yanında |
| Müşteriler → Müşteri Ekle | aynı bölüm |
| Müşteriler → Detaya git | aynı bölüm |

Alanın yanında bir açıklama simgesi var; neden ayrı bir ad gerektiğini
anlatıyor.

### Dayandığı kararlar

- [ADR-0037](../../../docs/02-architecture/adr/tr/0037-kod-ve-belge-dili.md) —
  iş terimi önce sözlüğe yazıldı, sonra kodda karşılığı seçildi.
- [ADR-0007](../../../docs/02-architecture/adr/tr/0007-zengin-domain.md) —
  benzersizlik kuralı domain tarafında, anemic model değil.
- [ADR-0017](../../../docs/02-architecture/adr/tr/0017-migration.md) — kolon
  yeni bir şema adımıyla ekleniyor, uygulanmış dosyalara dokunulmuyor.
- [ADR-0036](../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md) —
  kayıt sahipliği: alan iş ortağı kaydının parçası, sorgular sahiple birlikte
  çalışıyor.
- [ADR-0035](../../../docs/02-architecture/adr/tr/0035-api-sozlesmesi.md) —
  değişen yanıt ve istek şemaları `openapi.yaml`'a yazılıyor.
- [ADR-0040](../../../docs/02-architecture/adr/tr/0040-use-case-yerlesimi.md) —
  değişiklik mevcut command ve query handler'larında, yeni use case yok.

### Değiştirdiği karar

Hiçbir ADR'nin kararı değişmiyor.

## Capabilities

### New Capabilities

Yeni yetenek yok. Alan, var olan iki yeteneğin kaydına ekleniyor.

### Modified Capabilities

- `partners/owner-record`: firma kaydı kanal satıcı adı taşıyor; firma
  bilgileri formunda görünüyor ve güncellenebiliyor.
- `partners/customer-management`: müşteri kaydı kanal satıcı adı taşıyor;
  ekleme ve düzenleme formlarında görünüyor.

Bu yeteneklerin değişen ve eklenen gereksinim başlıkları:

**`partners/owner-record`**

- **(değişiyor)** Firma bilgileri görüntüleme — kanal satıcı adı da dönüyor
- **(değişiyor)** Firma bilgileri güncelleme — kanal satıcı adı
  güncellenebiliyor
- Kanal satıcı adının ne işe yaradığının kullanıcıya açıklanması

**`partners/customer-management`**

- **(değişiyor)** Müşteri ekleme — kayıt kanal satıcı adı taşıyabiliyor
- **(değişiyor)** Müşteri düzenleme — kanal satıcı adı güncellenebiliyor
- **(değişiyor)** Müşteri detay görüntüleme — kanal satıcı adı da dönüyor
- Kanal satıcı adının benzersiz olması

## Impact

**`partners` modülü** — `BusinessPartner` aggregate'ine alan, yapıcıya ve
güncellemeye parametre, repository'ye kolon, benzersizlik sorgusu. Şema adımı
gerekiyor.

**API sözleşmesi** — `BusinessPartnerResponse`, `CreateBusinessPartnerRequest`
ve `UpdateBusinessPartnerRequest` şemaları değişiyor; 409 durumu ekleniyor.

**Masaüstü** — üç formda bir kutu ve bir açıklama simgesi.

**Kapsam dışı**

- Sipariş paneli ve gruplama. Bu değişiklik yalnız adı tutuyor; onu kullanacak
  ekran sonraki fazda.
- Kanal başına mağaza adı tutmak. Gerekirse ayrı bir iş; bu alan zaten onların
  birleştiricisi.
- Mevcut kayıtların doldurulması. Alan boş kalabildiği için göç gerekmiyor;
  kullanıcı dilediğinde formdan giriyor.
