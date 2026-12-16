# Proposal

## Why

Katalog context'i henüz yazılmadı. ADR-0041 kalem modelini karara bağladı ama
tek satır kod yok: dükkana giren hiçbir şeyin kaydı tutulamıyor, reçete
yazılamıyor, stok hareketi girilemiyor. Sipariş ve Listeleme'nin dayanacağı
kayıt bu, o yüzden sıradaki iş.

Eski sistemde bu ekranlar vardı ve iki yerde kırılıyordu: miktar elle yazılan
bir alandı (değişikliğin sebebi hiçbir yerde kalmıyordu) ve stok girişi kalem
başına tek tek yapılıyordu (tek teslimatta on kalem gelince ekran on kere
dolaşılıyordu). İkisi de bu change'de kapanıyor.

## What Changes

**Yeni modül: `modules/catalog/`**

- **Kalem (`Item`) tek kayıt tipi.** Satılan mal, üretime giren malzeme, kargo
  poşeti, makine bıçağı — hepsi aynı tipte kayıt. Dört zorunlu alan: ad, stok
  kodu, birim, tür.
- **Tür maliyetin nereye bindiğini söyler**, kalemin ne olduğunu söylemez:
  üretim bileşeni · sarf bileşeni · işletme bileşeni.
- **Stok tek birimde tutulur.** İkinci stok birimi yok. Özel birim tanımlanabilir
  (parfüm: `fıs`).
- **Özellik** serbest anahtar–değer çifti. Sektöre göre değişen her şey burada
  (gramaj, renk, lot, mikron) — forma sabit kutu eklenmiyor.
- **Bileşen satırı** "neyden oluşur": hangi kalem, ne kadar, satır notu. Kesirli
  miktar serbest, iç içe sınırsız, çizge (bir kalem birden çok kalemde geçer).
  Tek yasak: kalem kendini dolaylı olarak içeremez.
- **Eldeki miktar hiçbir yerde yazılı durmaz**, hareketlerin toplamıdır.
- **Hareket bir fişe bağlı yazılır.** Fiş türü yönü belirler: Mal Girişi · Çıkış
  · Fire · Sayım. Tek fişte on kalem girilir, ortak tedarikçi satırları doldurur.
- **Tedarikçi hareketin alanı, kalemin değil.** Aynı kalem üç tedarikçiden,
  üç fiyattan girer.
- **Yazılmış hareket değiştirilmez**, ters hareketle kapanır. Fiş toptan ters
  fişle kapanır.
- **Eksi bakiyeye izin verilir.** Fiilen yapılmış iş kaydedilemezse kullanıcı
  uydurma fiş açar ve defter kalıcı olarak bozulur; eksi bakiye ise "bir giriş
  fişi girilmemiş" bilgisidir ve işaretli durur.
- **Üretim fişin içinden doğar.** Reçetesi olan bir kaleme Mal Girişi fişiyle
  giriş yapılınca reçete işletilir ve bileşenleri düşülür; kullanıcı bileşen
  miktarlarını yazmaz. Ayırt edici ölçüt reçetenin varlığıdır — ayrı bir ekran,
  ayrı bir fiş türü ve "aldın mı ürettin mi" diye ayrı bir soru yoktur. Kayıt o
  günkü reçetenin kopyasını dondurur; reçete sonradan düzeltilince geçmiş
  üretim kayıtları değişmez. İptal de kendi başına değil: fiş ters fişle
  kapatılınca hareketleri birlikte geri alınır.

**Masaüstü: `Kalem ve Ürün Yönetimi` menüsü**

Bugün sidebar'da `Bileşen Veri Yönetimi` adıyla boş bir placeholder duruyor
(sayfa 2). Yerine `Kalemler Yönetimi` altında üç ekran geliyor: Yeni Kalem Ekle
· Kalemler · Hareket Girişi.

Kalem açma ekranı tek yazılır, üç kapıdan açılır: menüden, reçete satırından,
fişten. Kendi içinden de açılabilir (poşet > bobin > granül).

## Capabilities

### New Capabilities

- `catalog/item-ledger`: Kalem kaydının kendisi — alanları, birimi, türü,
  özellikleri, eldeki miktarın nereden okunduğu, kalem listesi ve kalem açma
  ekranının her yerden çağrılması.

  - Kalem dört zorunlu alanla açılır
  - Stok kodu satıcı içinde tekildir
  - Kalem tek birimde tutulur ve birim sonradan değişmez
  - Özel birim tanımlanabilir
  - Kalemin türü maliyetin nereye bineceğini söyler
  - Özellik serbest anahtar ve değer çiftidir
  - Eldeki miktar hareketlerin toplamından okunur
  - Eksi bakiyeli kalem işaretlenir
  - Kalem listesi süzülür ve sayfalanır
  - Kalem kaydı yalnız sahibi satıcıya görünür
  - Kalem açma ekranı her yerden çağrılır ve kendi içinde açılabilir
  - Tedarikçi, marka ve birim listeden seçilir, yoksa yerinde eklenir

- `catalog/item-composition`: Bir kalemin neyden oluştuğu — bileşen satırı,
  reçete ağacı, çevrim yasağı.

  - Bileşen satırı kalem, miktar ve not taşır
  - Bileşen satırının birimi bileşenin kendi birimidir
  - Bileşen miktarı kesirli olabilir
  - Bileşen satırı olmayan kalem al-sat kalemdir
  - Kalem kendini dolaylı olarak içeremez
  - Reçete ağacı kapalı gelir, satıra tıklanınca açılır
  - Alt seviye salt okunurdur ve kendi ekranından düzeltilir
  - Bileşen var olan kalemler arasından aranarak seçilir

- `catalog/stock-movement`: Eldeki miktarı değiştiren her olay — hareket, fiş,
  ters hareket, eksi bakiye.

  - Hareket bir fişe bağlı olarak yazılır
  - Fiş türü hareketin yönünü ve istenen alanları belirler
  - Sayım fişi aynı fişte hem artış hem azalış taşır
  - Tedarikçi hareketin alanıdır, kalemin değil
  - Ortak tedarikçi satırları doldurur, satır kendi tedarikçisini taşıyabilir
  - Tek fişte birden çok kalem girilir
  - Fiş ekranından yeni kalem açılabilir
  - Yazılmış hareket değiştirilmez, ters hareketle kapanır
  - Fiş toptan ters fişle kapanır
  - Açılış miktarı bir hareket olarak yazılır
  - Elle girilen çıkış eldeki miktar yetmese de kaydedilir
  - Fiş irsaliye numarasıyla ve tedarikçiyle bulunur
  - Fiş yalnız sahibi satıcıya görünür

- `catalog/production`: Üretim — reçetenin mal girişi fişinden işlenmesi ve o
  günkü hâlinin dondurulması.

  - Üretim reçetesi olan kaleme yapılan girişten doğar
  - Üretim kaydı o günkü reçetenin kopyasını dondurur
  - Reçete sonradan düzeltilince geçmiş üretim kayıtları değişmez
  - Üretim eldeki bileşen yetmese de yazılır
  - Üretim, doğduğu fişin ters fişiyle geri alınır
  - Üretim kaydı yalnız sahibi satıcıya görünür

### Modified Capabilities

Yok. Katalog'un hiç spec'i yoktu; dört yetenek de yeni.

## Dayandığı kararlar

| ADR | Ne veriyor |
|---|---|
| [0041](../../../docs/02-architecture/adr/tr/0041-katalog-kalem-modeli.md) | Kalem modelinin tamamı: tek kayıt tipi, tür, tek birim, bileşen satırı, hareket, üretim kaydı, dokuz context |
| [0004](../../../docs/02-architecture/adr/tr/0004-modul-siniri.md) | `modules/catalog/` yerleşimi, `internal/`, import testi |
| [0005](../../../docs/02-architecture/adr/tr/0005-katmanlar.md) · [0006](../../../docs/02-architecture/adr/tr/0006-port-yerlesimi.md) | Katman yönü ve `pkg/httpserver.Serve[I,O]` |
| [0040](../../../docs/02-architecture/adr/tr/0040-use-case-yerlesimi.md) | `command/` ve `query/` ayrımı, dosya ve tip adlandırma |
| [0016](../../../docs/02-architecture/adr/tr/0016-veritabani.md) | `catalog` şeması, başka şemaya `SELECT` yasağı |
| [0036](../../../docs/02-architecture/adr/tr/0036-guvenlik-tabani.md) | Kayıt sahipliği: hiçbir sorgu yalnız `id` ile çalışmaz |
| [0038](../../../docs/02-architecture/adr/tr/0038-yetkilendirme-modeli.md) | `main.go` içindeki `guards` tablosuna satır |
| [0035](../../../docs/02-architecture/adr/tr/0035-api-sozlesmesi.md) | Her yeni uç `openapi.yaml`'a yazılır |
| [0037](../../../docs/02-architecture/adr/tr/0037-kod-ve-belge-dili.md) | Terim sözlükten gelir, kodda tek başına seçilmez |

**Hiçbir ADR değişmiyor.** ADR-0041'in "koda bırakılan" dediği iki madde bu
change'de karara bağlanıyor — çevrim kontrolünün nerede duracağı ve kesirli
miktarın ölçeği — ikisi de `design.md`'de, yeni ADR gerektirmiyor.

## Kapsam dışı

- **Ürün Yönetimi'nin tamamı.** Satış başlığı, açıklama, görsel, kendi kategori
  ağacımız, varyant. Ayrı bir change.
- **Varyant kararı.** ADR-0041'in açık maddesi; Ürün Yönetimi konuşulurken
  karara bağlanacak. Kalem Yönetimi'nin hiçbir parçası varyantı bilmiyor.
- **Listeleme.** Pazaryeri seçimi, kanal kategorisi, kanala özel kod ve fiyat.
  Not: stok eksiye düştüğünde kanala `0` yazılır, `-3` yazılmaz — bu kural
  Listeleme change'inde uygulanacak.
- **Maliyet yöntemi.** Aynı kalem üç tedarikçiden üç fiyattan girdiğinde birim
  maliyetin hangisi olduğu (son alış · ağırlıklı ortalama · FIFO). Fişler fiyatı
  taşıyor, okuma anındaki yöntem Ürün Analizi change'inde seçilecek.
- **Çok depo.** Tek depo varsayımıyla yazılıyor: bakiye kalem başına tek sayı,
  raf düz bir metin alanı. Çok depo, her harekete depo alanı ve yeni bir transfer
  hareketi demek — ayrı change.
- **Ürün analizi, kategoriler, aktarım şablonları.** Eski sistemin menüsünde
  vardı; hiçbiri bu change'de yok.
- **Kalem geçmişi** ([ADR-0020](../../../docs/02-architecture/adr/tr/0020-urun-ve-ilan-gecmisi.md)).
  `catalog.item_history` bu change'de kurulmuyor. ADR-0020 geçmişi denetim izi
  değil **kullanıcının gördüğü domain verisi** sayıyor; o yüzden tablo tek
  başına işe yaramıyor — her command handler'ın aynı transaction'da satır
  yazması ve kalem ekranında bir geçmiş sekmesi gerekiyor. Üçü birlikte kendi
  change'inde gelecek. Boş tablo kurmak en kötü seçenek olurdu: bitmiş gibi
  görünüp ADR-0020'nin istediği şeyi hiç vermiyor.

  Kalem ekranındaki `HAREKET GEÇMİŞİ` kutusu bu değil: o kutu kalemin GİRİŞ
  ve ÇIKIŞLARINI, yani hareketleri listeliyor. Kalem geçmişi ise kalemin
  TANIMINDA ne zaman neyin değiştiğini söylüyor — stok kodu düzeltildi, kritik
  stok yükseltildi gibi. İkisi ayrı soru.
- **Kategori eşleştirme ve maliyet bazlı fiyatlama.** Katalog içinde yaşayacak
  ama yayınlama anında gövdesi dışarıda bırakılan kısım; bu change'de yok.

## Impact

**Yeni kod**

- `fullentegre/backend/modules/catalog/` — `module.go`, `migrations/`,
  `internal/{api,application,domain,infrastructure}`
- `catalog` şeması: kalem, özellik, bileşen satırı, hareket, fiş, üretim kaydı,
  birim, kalem geçmişi tabloları

**Değişen kod**

- `cmd/server/main.go` — modül kaydı ve `guards` tablosuna `/api/catalog` satırı
- `cmd/server/openapi.yaml` — yeni uçlar (uyum testi `openapi_test.go` zorluyor)
- `fullentegre/desktop/src/mainwindow.cpp` — sayfa 2 placeholder'ı yerine
  `Kalemler Yönetimi` ağacı ve üç ekran
- `fullentegre/backend/pkg/database/migrate.go` — 44 ve 114. satırdaki yorumlar
  örnek modül adı olarak `"inventory"` kullanıyor; o şema hiç açılmıyor
  (ADR-0041), yorumlar düzeltilecek
- `modules/partners/module.go` — iki metot eklenecek: `ListSuppliers`,
  `CreateSupplier`. Tedarikçi İş ortakları'na ait (`RoleSupplier` orada zaten
  tanımlı); Katalog kendi tedarikçi tablosunu açmıyor, modülün dışa açık yüzünü
  gateway'le çağırıyor (ADR-0012). **Tablo değişmiyor**, yalnız yüz genişliyor.
- `modules/identity/internal/domain/role.go` — `PanelUrun` izni zaten var,
  yorumu menünün yeni adıyla güncellenecek. Yeni izin eklenmiyor.

**Belge**

- `docs/01-domain-design/05-sozluk/05-sozluk.md` — bu change'de doğan terimlerin
  İngilizce karşılığı sözlüğe yazılmadan kodda seçilemiyor: `fiş`, `fiş türü`,
  `ters hareket`, `raf`, `satır notu`, `varsayılan tedarikçi`
- `openspec/config.yaml` — `context` bölümü hâlâ "10 bounded context ... Stok"
  diyor; ADR-0041 dokuza indirdi. Bu dosya OpenSpec yapılandırması, change'in
  kod kapsamı dışında; ayrıca düzeltilecek

**Dokunulmayan**

Sipariş, Kargo, Faturalandırma, Kimlik, Hesap bağlantıları. Bu change hiçbir
mevcut modülün **tablosunu** değiştirmiyor ve hiçbir mevcut ucun davranışını
değiştirmiyor.
