# Proposal

## Why

Beş pazaryeri bağlantısı kuruldu ve doğrulandı, ama uygulama hâlâ tek bir
sipariş görmüyor. Firma her sabah her satıcının her pazaryeri panelini tek tek
dolaşıyor; hangi siparişin hazırlandığı hangisinin hazırlanmadığı tarih
filtresiyle ve sayarak ayrıştırılıyor.

Sipariş çekme, sonraki her işin önünde duruyor: kargo etiketi, fatura, stok
düşümü, iade — hepsi "sipariş kaydı bizde" varsayımıyla çalışacak.

## What Changes

**Yeni modül: `modules/order/`** — Sipariş bounded context'inin ilk hâli.

- Dört pazaryerinden (Trendyol, Hepsiburada, N11, Pazarama) sipariş çekilir ve
  10 saniyede bir güncellenir
- Sipariş **paket düzeyinde** tutulur: panelde bir satır = bir paket = bir
  kargo kodu. Bölünmüş siparişin her paketi kendi yaşam döngüsünü yaşar
- **Lokal statüler** (Yeni · Gönderime Hazır · Kargoda · Teslim · İptal · İade)
  pazaryerinin statüsünden ayrı tutulur; ikisi yan yana görünür
- **Paketi Hazırla / Paketi Boz** — pazaryerine göre ya yalnız bizde olur ya da
  pazaryerine de bildirilir; desteklenmeyen işlem kullanıcıya hiç sunulmaz
- **Sipariş paneli**: satıcı sekmeleri, pazaryeri süzgeci, altı statü sekmesi,
  ayrıntılı filtre, toplu işlemler, sipariş detayı, Panel Bilgi Tablosu
- Sidebar'daki `Siparişler` dört sayfaya bölünür; bu change yalnız **Sipariş
  Paneli**'ni (pazaryeri kanalı) dolduruyor

**BREAKING yok.** Mevcut hiçbir uç ya da ekran değişmiyor; sidebar'daki menü
yeniden düzenleniyor.

### Dayandığı kararlar

| Karar | Nasıl kullanılıyor |
|---|---|
| `00-domain-vision` §9/1 ve §9/5 | Pazaryeri paneli kilitlenmez; lokal statü ile pazaryeri statüsü yan yana yaşar. **Lokal statülerin varlık sebebi budur** |
| `03-bounded-contexts` §3.2 | Sipariş tek context; kanal farkı sınır değil, varyasyon. Bu yüzden `Order.Channel` ilk günden var |
| ADR-0023 | Senkron aralıkları (açık 10 sn, kapalı 60 sn), çekme turunun altı kuralı, açık/kapalı ayrımı |
| ADR-0021 | Dış istekler `pkg/httpclient` üzerinden: hız sınırı, devre kesici, tekrar deneme |
| ADR-0006, ADR-0040 | Port/adapter yerleşimi, `command/` ve `query/` ayrımı, use case başına bir dosya |
| ADR-0036 | Kayıt sahipliği: hiçbir sorgu yalnız `id` ile çalışmaz, satıcı kimliğiyle çalışır |
| ADR-0012 | `partners` ve `account` modüllerinden gateway ile okuma |

**Hiçbir ADR değişmiyor.** Bir ara ADR-0023'ün açık/kapalı maddesinin hatalı
olduğu düşünüldü; ADR eşlemeyi zaten adapter'a verdiği için tespit geri alındı.

## Capabilities

### New Capabilities

**`order/marketplace-order-sync`** — Pazaryeri siparişlerinin çekilmesi ve
güncel tutulması.

- Pazaryeri siparişleri düzenli aralıkla çekilir
- Sipariş paket düzeyinde saklanır
- Sipariş kaydı kanalını taşır
- Pazaryeri statüsü lokal statüye eşlenir
- Pazaryeri statüsü ham hâliyle saklanır ve gösterilir
- Açık ve kapalı sipariş ayrımını adapter belirler
- Zaman bilgisi UTC saklanır, kalan süre ondan hesaplanır
- Çekme satıcı kimliğiyle sınırlıdır
- Pazaryerine ulaşılamazsa tur sessizce atlanır
- Aynı sipariş tekrar çekildiğinde çoğalmaz

**`order/package-preparation`** — Paketin gönderime hazır hâle getirilmesi ve
pazaryeri davranış farkları.

- Paket gönderime hazır hâle getirilir
- Pazaryeri gerektiriyorsa hazırlık pazaryerine bildirilir
- Pazaryerine bildirim öncesi kullanıcıdan onay alınır
- Pazaryerinde geri alınan hazırlık bizde de geri alınır
- Paket bozulabilir
- Desteklenmeyen işlem kullanıcıya sunulmaz
- Pazaryeri davranış farkları beyan edilir ve kullanıcıya gösterilir
- Kargo etiketi yalnız gönderime hazır pakete basılabilir
- Birden fazla paket birlikte hazırlanabilir

**`order/order-panel`** — Siparişlerin görüntülenmesi, süzülmesi ve üzerinde
işlem yapılması.

- Siparişler lokal statüye göre sekmelerde listelenir
- Satıcı seçimi listeyi daraltır
- Pazaryeri seçimi listeyi daraltır
- Liste satırı bir paketi ve kalemlerini gösterir
- Gönderilmeyi bekleyen paket sayısı gösterilir
- Siparişler ayrıntılı süzgeçle aranır
- Sipariş ayrıntısı görüntülenir
- Satırlar toplu işlem için seçilir
- Sipariş ekranları kanala göre ayrılır

### Modified Capabilities

Yok. Mevcut üç modülün (`identity`, `partners`, `account`) gereksinimleri
değişmiyor; yalnız gateway ile okunuyorlar.

## Impact

**Yeni kod**

- `modules/order/` — domain, application (`command/` + `query/`), api,
  infrastructure (postgres + pazaryeri adapter'ları)
- `pkg/scheduler/` — senkron zamanlayıcısı (DRIVING ADAPTER)
- `order` veritabanı şeması: sipariş, paket, kalem tabloları
- Masaüstü: sipariş paneli, filtre, detay, Panel Bilgi Tablosu ekranları

**Dokunulan mevcut kod**

- `cmd/server/main.go` — modül kaydı, `guards` tablosuna yeni uç öneki,
  zamanlayıcının bağlanması
- `openapi.yaml` — yeni uçlar ve şemalar
- Masaüstü sidebar — `Siparişler` dört alt sayfaya bölünüyor
- `partners` ve `account` modüllerine gateway metodu eklenebilir (satıcı
  listesi, bağlantı listesi)

**Düzeltilecek belge**

- `docs/04-api/.../pazarama/06_Siparis_Entegrasyonu/00_genel_bakis.md` sonundaki
  "Proje notu" yanlış: yerel statü değişiminde POST atılmadığını söylüyor, oysa
  aynı belge `12`'ye alınmadan kargo kartı açılamayacağını yazıyor

**Dış bağımlılık yok.** Yeni kütüphane eklenmiyor.

## Kapsam dışı

Bunlar **bu change'de yapılmıyor**, sonraki change'lere bırakılıyor:

| Konu | Niçin ertelendi |
|---|---|
| **Paket bölme** | Model destekleyecek (paket zaten aggregate), işlem yazılmayacak |
| **Kargo firması değiştirme** | Düğme duracak, işlem sonra. Beş pazaryerinde de mümkün |
| **İade ekranının tasarımı** | Ayrı sütunlar istiyor (talep nedeni, durum, red); ayrıca ele alınacak |
| **Etiket süzgeci** | Katalog/Listeleme context'i gerekiyor. Kutu tasarımda duracak, çalışmayacak |
| **IdeaSoft** | Web sitesi siparişleri sayfasına ait; sipariş panelinde gösterilmiyor |
| **İdefix, PttAVM, Amazon** | API bağlantıları henüz yok |
| **Fatura, stok düşümü** | Ayrı context'ler |

## Riskler

**Hazırlanmış paket listeden düşebilir.** POST atan pazaryerlerinde (HB, N11,
Pazarama) biri kendi panelinden paketi bozarsa bizim statümüz de Yeni'ye döner
— fiziksel olarak hazırlanmış olsa bile. Bilinçli kabul edildi; ayırt etmeye
çalışılmayacak.

**Pazarama'da hazırlık bir saat başlatıyor.** `12`'ye alınıp kargoya
verilmeyen sipariş için Pazarama otomatik iade süreci başlatıyor ve satıcı
puanını düşürüyor. Onay kutusu bunu açıkça söyleyecek.

**Canlı siparişlere yazma işlemi.** "Paketi Hazırla" gerçek müşteri siparişine
dokunuyor. Doğrulama gerçek ama düşük hacimli siparişlerle, kullanıcı
gözetiminde yapılacak.

**N11 iki protokol kullanıyor.** Bazı uçlar REST, bazıları SOAP. Port aynı
kalır, çeviri adapter içinde olur; hangi ucun hangi protokolde olduğu belgeden
çıkarılacak.

## Doğrulanması gereken iki şey

Kod yazılmadan önce belgeden teyit edilecek:

1. Hepsiburada'da paket bozulduğunda API'nin döndürdüğü statü değeri ve bunun
   "açık" sayılması gerektiği
2. N11'de paket bozma özelliğinin gerçekten bulunmadığı
