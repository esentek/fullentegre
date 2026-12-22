# Sistem tasarımı

- **Tarih:** 2026-11-24
- **Ekran:** —
- **OpenSpec change:** —

## Ne istendi

FullEntegre sıfırdan tasarlanarak yazılacak. Kod yazmaya başlamadan önce iş
alanı analiz edilsin, sınırlar çizilsin, kararlar gerekçesiyle kaydedilsin ve
kod o kararlara uymak zorunda kalsın.

## Ne yapıldı

### 1. Domain-Driven Design — stratejik tasarım

İlk iş `docs/01-domain-design/` altında yapıldı. DDD'nin stratejik kısmı:

- **Event storming** — firmanın iş akışları çıkarıldı: pazaryeri satışı, web
  sitesi satışı, toptan, perakende, dropshipping, stok değişimi, müşteri ve
  tedarikçi kaydı, üretim. 305 olay dokuz akış dosyasında.
- **Subdomain sınıflandırması** — iş alanları belirlendi ve hangilerinin ayırt
  edici (core), hangilerinin destek, hangilerinin jenerik olduğu kararlaştırıldı.
- **Bounded context'ler** — beş kriter (dil farkı, sorumluluk devri, veri
  sahipliği, iş kuralı farkı, birlikte değişme) olaylara uygulanarak on
  sınırlandırılmış bağlam çıkarıldı.
- **Context map** — on context arasındaki ilişkiler çizildi: kim kime veri
  veriyor, ilişki tipi ne (Customer–Supplier, Partnership, OHS, ACL, Conformist).
  Dış sistemlerle (pazaryeri, kargo, fatura entegrasyonu) temas yüzeyleri
  belirlendi.
- **Sözlük** — aynı kelimenin farklı context'lerde farklı anlama geldiği yerler
  tespit edildi ve terimler İngilizce karşılıklarıyla kaydedildi.

Bu aşamada kod yazılmadı. Çıktı tamamen belge: olay listesi, context haritası,
sözlük.

### 2. OpenSpec ve Spec-Driven Development

Domain tasarımı bittikten sonra geliştirme yöntemi araştırıldı. Birçok
Spec-Driven Development yaklaşımı tarandı ve OpenSpec'e karar verildi.

OpenSpec şunu sağlıyor: geliştireceğimiz her özelliği bir **change** olarak ele
alıyoruz. Change'in içinde proposal (ne ve neden), spec (ne yapmalı), design
(nasıl yapmalı) ve tasks (adım adım görevler) var. Bu yapı başka yöntemlerde
"feature" olarak adlandırılıyor.

**DDD ile OpenSpec arasındaki ilişki:**

DDD ve Spec-Driven Development birbirinden farklı şeyler:

- **DDD** problem ve çözüm uzayını tasarlar — context sınırlarını, ilişkileri,
  terimleri belirler. Bir kerelik yapılır, sonra güncellenir.
- **OpenSpec** o tasarıma göre geliştirme yaparken her özelliğin planlanmasını,
  izlenmesini ve doğrulanmasını sağlar. Her change'de tekrarlanır.

İlk önce DDD ile sistem tasarımı yapıldı. Sonra her özellik OpenSpec change'i
olarak ele alınıyor.

### 3. ADR'lerin çıkarılması

Domain design belgelerine bakılarak ve geliştiriciyle soru-cevap yapılarak mimari
kararlar (ADR) çıkarıldı. ADR'ler domain design'ın kodla ilgili kararlarını
bağlayıcı kural haline getiriyor.

Örneğin:
- Context map'teki "her context kendi verisine sahip" kuralı → ADR-0016
  (modül başına ayrı PostgreSQL şeması)
- Context map'teki ACL ihtiyacı → ADR-0006 (hexagonal mimari, port/adapter)
- 10 bounded context → ADR-0004 (modül sınırı, her context bir klasör)

ADR'ler domain design'ın context isimlerini, sınırlarını ve ilişkilerini zaten
içeriyor. Kod yazarken ADR'ler okunuyor; domain design belgelerine ayrıca
başvurmaya gerek kalmıyor.

### 4. Özellik geliştirme akışı

OpenSpec ile Spec-Driven Development yöntemiyle geliştirme yaparken DDD'deki
context sınırlarını doğrudan OpenSpec'e taşımak yerine iş ihtiyaçlarına göre
ilerliyoruz. Her özellik (feature) bir OpenSpec change'i olarak ele alınıyor.

Bir özellik birden fazla context'e dokunabiliyor. Örneğin sipariş paneli hem
Sipariş context'ini hem Stok context'ini hem de Hesap Bağlantıları context'ini
kapsıyor. Burada DDD ile OpenSpec'in işbirliği devreye giriyor: OpenSpec bir
özelliği planlarken, o özelliğin hangi context sınırlarını geçeceğine ve hangi
context'lere dokunacağına DDD stratejik tasarımı karar veriyor. Context map'teki
ilişki tipleri (Customer–Supplier, Partnership, ACL) modüllerin birbirleriyle
nasıl konuşacağını belirliyor; OpenSpec ise bu kararları somut tasarım ve
görevlere dönüştürüyor.

```
  Domain Design (bir kerelik)
       |
       v
  ADR'ler (baglayici kurallar)
       |
       v
  OpenSpec change'leri (her ozellik icin)
       |
       +-- proposal  : ne ve neden
       +-- spec      : ne yapmali
       +-- design    : nasil yapmali
       +-- tasks     : adim adim gorevler
       |
       v
  Kod (ADR'lere uyarak, OpenSpec task'larina gore)
```

## Akış özeti

| Sıra | Ne yapıldı | Nerede |
|---|---|---|
| 1 | Event storming, subdomain, bounded context, context map, sözlük | `docs/01-domain-design/` |
| 2 | OpenSpec kurulumu, geliştirme yöntemi kararı | `openspec/config.yaml` |
| 3 | 37 mimari karar kaydı (ADR) | `docs/02-architecture/adr/tr/` |
| 4 | Her özellik OpenSpec change olarak geliştiriliyor | `openspec/changes/` |

## Sırada ne var

Temel belgeler ve karar kayıtlarının yazılması.
→ [01-temel-belgeler.md](01-temel-belgeler.md)
