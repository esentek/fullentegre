# Proposal

## Why

Ürün kategorisi bugün elle kuruluyor: kullanıcı kendi ağacını açıyor, dallarını
kendi adlandırıyor. Bu ağacın **neye göre** kurulacağının cevabı yok. İşletme
sahibi "Bebek Bakım mı yazayım, Bebek Ürünleri mi" diye düşünüyor ve verdiği
cevabın hiçbir yerde karşılığı olmuyor.

Asıl sıkıntı ürün pazaryerine çıkarken başlıyor. Her pazaryerinin kendi
kategori ağacı var ve ilan açmak için o ağaçtan uç bir kategori seçmek zorunlu.
Kullanıcı aynı ürün için kendi kategorisini seçiyor, sonra Trendyol
kategorisini, sonra Hepsiburada'yı, sonra N11'i. Dört pazaryerli bir satıcı her
üründe beş kere kategori seçiyor ve hepsi aynı şeyi söylüyor.

Kategori ağacı oluşturma dünyada çözülmüş bir iş. Pazaryerlerinin ağaçları
birbirine benziyor çünkü hepsi aynı ticareti sınıflıyor. O hâlde kullanıcıya
soracağımız tek bir soru var: **bu ürün hangi uç kategoride?** Gerisi
eşlemedir ve eşlemeyi bir kere biz yaparsak her kurulumda tekrar yapılmaz.

## What Changes

- **Kategori kaynağı seçilebilir oluyor.** Kategoriler sayfasına `Kategori
  Ayarları` giriyor; iki kaynaktan biri açık oluyor:
  - **Akıllı Kategori Servisi** — ağaç Trendyol'dan geliyor, diğer
    pazaryerlerinin kategorileri otomatik eşleniyor, ağaç düzenlenemiyor.
  - **Sistem Kategorisi** — bugünkü davranış: kullanıcı kendi ağacını kuruyor.
  Aynı anda yalnız biri açık. Kullanıcı ürün eklerken **tek** kategori
  seçiyor.

- **Pazaryeri kategori ağacı Katalog'a giriyor.** Trendyol kategori ağacı,
  her uç kategorinin diğer pazaryerlerindeki karşılığı ve ağaçtaki
  değişikliklerin defteri Katalog'un `catalog` şemasında duruyor
  (ADR-0045). Ayrı bir modül ya da ayrı bir şema yok: ağacın tek müşterisi
  Katalog.

- **Katalog Trendyol'a use case'lerden dokunmuyor.** Ağaç çekimi bir
  adapter'in işi; application katmanı üç depo port'u üzerinden okuyor.
  İleride ağaç uzak bir kaynağa taşınırsa aynı port'ların HTTP konuşan bir
  **uzak** karşılayıcı. Katalog'un kodu ikisinde de aynı.

- **Ağaç tek seferde indirilmiyor.** Kategori ağacı on binlerce satır. Ekran
  yalnız o anki seviyeyi istiyor; alt kategoriye inmek yeni bir istek.
  Arama da serviste yapılıyor.

- **Eşleşme uç kategoride gösteriliyor.** "Aksesuar"ın Hepsiburada karşılığı
  diye bir şey yok; "Abiye Çanta"nın var. Pazaryeri eşleşmesi kolonu yalnız uç
  kategoriye inince beliriyor.

- **Ağaç değişiklikleri kullanıcıya bildiriliyor.** Pazaryerleri kategori
  siliyor, ekliyor, adını değiştiriyor. Senkron sonrası sayfanın başında
  "son senkronda şu değişti" şeridi çıkıyor ve **kullanıcının kendi
  ürünlerinden kaçı etkilendiğini** yazıyor. Kapatıldığında okunmuş sayılıyor;
  aynı değişiklik ikinci kez gösterilmiyor.

- **Servis yoksa ürün eklenemiyor.** Akıllı mod açıkken servise
  ulaşılamıyorsa kategori seçilemez; ekran bunu açıkça söylüyor. Sessizce boş
  liste gösterilmiyor.

### Kapsam dışı

- **Sistem kategorisi modunun yeniden tasarımı.** Bugünkü ekran ve tablo
  olduğu gibi duruyor, yalnız ayar anahtarının altına bağlanıyor.
  `catalog/product-category` yetenek olarak yürürlükte kalıyor ve o modun
  davranışını anlatıyor.
- **Uzak (HTTP) karşılayıcı.** Port ve yerel karşılayıcı bu change'de yazılıyor;
  HTTP karşılayıcı portun ikinci dosyası olarak sonra geliyor.
- **Kategori özellikleri (attribute).** Pazaryeri uç kategorisi seçilince
  çıkan zorunlu alanlar — beden, renk, hacim. Listeleme modülünün işi.
- **Pazaryerine gönderim.** İlan açma, eşleşmiş kategoriyle istek atma.
- **Eşleşmenin kendi üretimi.** Eşleşme tablosu hazır veri olarak yükleniyor.
  Tablonun nasıl üretildiği bu change'in konusu değil.
- **Mod değiştirince var olan ürünlerin kategorisi.** Anahtar kurulurken
  ürünlerin iki ayrı alanda duracağı kabul ediliyor; dönüşüm ve taşıma ayrı
  bir iş.

## Capabilities

### New Capabilities

- `catalog/category-source`: Kategorinin nereden geldiğinin kararı ve o
  kaynağa sorulan sorular. Katalog'un kategori hakkında bildiği her şey bu
  yetenekten geçiyor.
  - Kategori kaynağı iki moddan biri olarak seçilir
  - Katalog kategoriyi yalnız kaynak üzerinden sorar
  - Kategori ağacı seviye seviye istenir
  - Kategori aramaya kaynak cevap verir
  - Ürün yalnız uç kategoriye bağlanır
  - Pazaryeri eşleşmesi yalnız uç kategoride gösterilir
  - Kategori kaynağına ulaşılamazsa ürün kategorisiz bırakılmaz
  - Her kurulum kendi kaynak ayarını taşır
  - Kategori değişiklikleri etkisiyle birlikte bildirilir

- `catalog/source-category-tree`: Pazaryeri kategori ağacını, ağaçlar arası
  eşleşmeyi ve ağaçtaki değişiklikleri tutan Katalog yeteneği.
  - Katalog pazaryeri kategori ağacını tutar
  - Uç kategori diğer pazaryerlerine eşlenir
  - Eşleşme tablosu hazır veri olarak yüklenir
  - Senkron ağaçtaki değişikliği defterine yazar
  - Kurulum görmediği değişikliği öğrenir
  - Servis aynı kurulumda ya da uzakta çalışır

### Modified Capabilities

Yok. `catalog/product-category` yürürlükte kalıyor; gereksinimleri sistem
kategorisi modunu anlatıyor ve değişmiyor.

## Impact

### Mimari karar

İki ADR yazıldı: **ADR-0044 — Kategori kaynağı ve kategori servisi** ve
onun 2, 3 ve 4. maddelerini düşüren **ADR-0045 — Pazaryeri kategori ağacı
Katalog'un içindedir.**

Dayandıkları:

- [ADR-0006](../../../docs/02-architecture/adr/tr/0006-port-yerlesimi.md) — port ve
  karşılayıcı ayrımı. Kategori kaynağı bir outbound port; yerel ve uzak
  karşılayıcılar o portu karşılıyor.
- [ADR-0036](../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md) —
  kayıt sahipliği. Ürün–kategori bağı satıcı kimliğiyle sorulur.
- [ADR-0040](../../../docs/02-architecture/adr/tr/0040-use-case-yerlesimi.md) —
  use case yerleşimi.
- [ADR-0043](../../../docs/02-architecture/adr/tr/0043-urun-kaydi.md) — ürün
  kaydı. Ürünün bir kategorisi olduğu kararı buradan geliyor.

**Değişen madde:** ADR-0043 ürün kategorisini "kullanıcının kurduğu, ileride
pazaryeri kategorisine eşlenecek ağaç" diye tanımlıyordu. ADR-0044 bu maddeyi
değiştiriyor: kategori ağacı artık **eşlenmiyor**, akıllı modda doğrudan
pazaryeri ağacının kendisi oluyor. ADR-0043'ün gövdesine dokunulmayacak,
başına taşınan maddenin notu yazılacak.

`CLAUDE.md`'deki yayınlama kuralı **yürürlükte kalıyor**: eşleştirme mantığı
aynı kodun içinde duruyor, yalnız yayınlama anında gövdesi dışarıda
bırakılıyor. Uzak karşılayıcı onun yerine geçmiyor, yanına ekleniyor.

### Veritabanı

- Yeni şema `category`: pazaryeri kategori ağacı, uç kategori eşleşmeleri,
  senkron değişiklik defteri.
- `catalog` şemasında kaynak ayarı ve ürünün akıllı mod kategorisi için alan.

### Backend

- `catalog/internal/application/port.go`: kategori kaynağı outbound portu.
- `catalog/internal/infrastructure/`: portun yerel karşılayıcısı.
- Kategori servisi paketi: Trendyol ağaç çekici, eşleşme okuyucu, değişiklik
  defteri, migration'lar.
- `pkg/scheduler`: ağaç senkronu.
- `cmd/server/main.go`: yapılandırmadan karşılayıcı seçimi.

### Masaüstü

- Kategoriler sayfası: `Kategori Ayarları` düğmesi ve kaynak seçim penceresi.
- Akıllı mod ekranı: değişiklik şeridi, arama kutusu, seviye seviye inen tablo
  (kategori adı · alt kategoriler · ürünler · durum · \[uçta\] pazaryeri
  eşleşmesi · işlemler).
- Tekil Ürün Ekle: kategori kutusu aktif kaynaktan besleniyor.

### Belge

- `docs/02-architecture/adr/tr/0044-kategori-kaynagi.md` ve indeks satırı.
- ADR-0043'ün başına değişen madde notu.
- `docs/01-domain-design/05-sozluk/`: uç kategori, kategori kaynağı,
  kategori eşleşmesi.
