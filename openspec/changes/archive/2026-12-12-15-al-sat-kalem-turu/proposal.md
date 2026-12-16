# Proposal

## Why

Dükkana giren her şey kalem olarak kaydediliyor ama kalem türü bugün üç değer
taşıyor: üretim bileşeni, sarf bileşeni, işletme bileşeni. **Hazır alınıp
doğrudan satılan mal bu üçünün hiçbirine oturmuyor.** Bebek bezi, ıslak
mendil, sabun, bebek önlüğü — hiçbiri ürünün içine giren bir parça değil,
siparişi hazırlarken tükenen bir sarf değil, makineyi çalıştıran bir işletme
malzemesi de değil. Satılan malın kendisi.

[ADR-0041](../../../docs/02-architecture/adr/tr/0041-katalog-kalem-modeli.md)
bu boşluğu "satılan nihai mal da Katalog'da üretim bileşenidir" diyerek
kapatmıştı. Pratikte tutmuyor: aynı listede bobin ile bebek bezi yan yana
"üretim bileşeni" yazıyor ve maliyetin nereye bineceği sorusu cevapsız
kalıyor. Bobinin maliyeti ürünün üstüne biniyor, bebek bezinin maliyeti
doğrudan satılan malın maliyeti.

Bu change dördüncü türü ekliyor ve iki kalem listesinin süzgeç düzenini
düzeltiyor. Ürün yönetimi işi bundan sonra başlıyor; tür listesi
düzeltilmeden ürün tanımı yapılamıyor.

## What Changes

- **Kalem türüne dördüncü değer: `Al-sat bileşeni`.** Hazır alınıp doğrudan
  satılan mal. Maliyeti doğrudan satılan malın maliyetine biniyor.
- **Tür sırası ekranda sabitleniyor:** üretim bileşeni · al-sat bileşeni ·
  sarf bileşeni · işletme bileşeni.
- **Tür reçeteyi kısıtlamıyor.** Al-sat bileşeni de reçete taşıyabiliyor:
  gelen mala sticker yapıştırmak, ip bağlamak, etiket eklemek reçete
  satırıdır. Türe göre kutu gizlenmiyor.
- **Asıl Kalemler süzgeç düzeni:** süzgeçler tek kartta toplanıyor. Kartın
  sol üst köşesinde satıcı seçimi, kartın içinde `ANA KALEM` →
  `BİLEŞEN TÜRÜ` → `ARA` sırası.
- **Ana Kalemler sayfasına tür süzgeci ekleniyor.** Bugün yok. Sıra:
  satıcı → tür → ara. Süzgeç "altında bu türden en az bir kalem olan"
  kategorileri getiriyor.
- **BREAKING olmayan adlandırma düzeltmesi:** `catalog/item-composition`
  içindeki "al-sat kalem" ifadesi "reçetesi olmayan kalem" olarak
  yazılıyor. Yeni tür adıyla çakışıyor ve iki ayrı şeyi aynı kelimeyle
  anlatıyor.

### Kapsam dışı

- **Ürün kaydı ve Ürün Yönetimi sayfaları.** Ayrı change.
- **Sipariş geldiğinde stok düşümü.** Ürün kaydı olmadan yapılamıyor.
- **İzin bölünmesi** (`panel.urun` → `panel.stok` + `panel.urun`). Rol
  ayrımı konuşuldu ama bu change'e girmiyor.
- **Var olan kalemlerin türünün toplu değiştirilmesi.** Bugün üretim
  bileşeni görünen al-sat mallar elle düzeltilecek; otomatik taşıma yok,
  çünkü hangisinin hangisi olduğunu yalnız kullanıcı biliyor.
- **Listeleme context'i.** Hiç dokunulmuyor.

## Capabilities

### New Capabilities

Yok. İki var olan yetenek değişiyor.

### Modified Capabilities

- `catalog/item-ledger`: kalem türü üçten dörde çıkıyor, iki listenin
  süzgeç düzeni tanımlanıyor.

  Düşen gereksinim:
  - `Kalemin türü maliyetin nereye bineceğini söyler` — gövdesi ve
    senaryoları "üç tür" sayısına bağlıydı

  Eklenen gereksinimler:
  - `Kalem türü dört değerden birini taşır` — düşen gereksinimin yerine
    geliyor. Kural aynı; dördüncü değer, ekrandaki sıra ve türün başka
    alanları kısıtlamadığı eklendi
  - `Ana kalem listesi süzülür` — satıcı, tür ve arama süzgeçleri; tür
    süzgecinin kategoriye nasıl uygulandığı

  Değişen gereksinim:
  - `Kalem listesi süzülür ve sayfalanır` — süzgeç sırası ve
    `BİLEŞEN TÜRÜ` etiketi tanımlanıyor

- `catalog/item-composition`: adlandırma çakışması giderilyor, **davranış
  değişmiyor**.

  Düşen gereksinim:
  - `Bileşen satırı olmayan kalem al-sat kalemdir` — başlıktaki "al-sat
    kalem" ifadesi yeni tür adıyla çakışıyor

  Eklenen gereksinimler:
  - `Reçetenin varlığı kalemin üretildiğini söyler` — düşen gereksinimin
    yerine geliyor. Ayrımın bileşen satırının varlığından okunduğu kuralı
    yürürlükte; yalnız kelime değişiyor
  - `Reçetenin varlığı kalemin türünden bağımsızdır` — al-sat bileşeninin
    reçetesi olabilir, üretim bileşeninin olmayabilir

## Impact

### Mimari karar

[ADR-0041](../../../docs/02-architecture/adr/tr/0041-katalog-kalem-modeli.md)
iki maddesi düşüyor ve yeni bir ADR gerektiriyor:

- "Üç değer" — tür listesi dört değere çıkıyor
- "Satılan nihai mal da Katalog'da üretim bileşenidir" — artık al-sat
  bileşeni

**Yürürlükte kalan maddeleri:** tek kayıt tipi (kalem), türün "maliyet
nereye biner" sorusunu cevaplaması, satılabilirliğin kalemden değil ilandan
doğması, dokuz context, eldeki miktarın hareketlerden toplanması.

Yeni ADR yazılacak ve ADR-0041'in başına hangi maddenin nereye taşındığı
eklenecek; gövdesine dokunulmayacak.

### Veritabanı

- `catalog.items.item_type` üstündeki `CHECK` kısıtı dördüncü değeri
  kabul edecek şekilde yeniden yazılıyor (migration).
- Var olan satırlara dokunulmuyor.

### Backend

- `modules/catalog/internal/domain/item_type.go` — dördüncü sabit, sıra
  listesi, Türkçe karşılık
- `modules/catalog/internal/application/query/list_items_handler.go` ve
  ana kalem listesi sorgusu — tür süzgeci
- `openapi.yaml` — `item_type` enum'u

### Masaüstü

- `itemeditform` — dördüncü radyo düğmesi ve açıklaması, sıra
- `itemlistpage` — süzgeç kartı yerleşimi, `BİLEŞEN TÜRÜ` etiketi
- `itemgrouppage` — tür süzgeci

### Belge

- `docs/01-domain-design/05-sozluk/05-sozluk.md` — `al-sat bileşeni`
  terimi ve `al-sat kalem` ifadesinin düzeltilmesi
- `docs/03-development-stages/04-kalemler-yonetimi/` — aşama kaydı
