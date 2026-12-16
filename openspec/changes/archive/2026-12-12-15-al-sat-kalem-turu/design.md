# Design

## Context

Gerekçe için `proposal.md` → **Why**.

Bugünkü durum, tasarımı şekillendiren üç kısıt:

**1 · Tür üç yerde sabitlenmiş durumda.**

```
  fullentegre/backend/modules/catalog/
    internal/domain/item_type.go              uc sabit + AllItemTypes sirasi
    migrations/001_create_catalog_schema.up.sql
                                              CONSTRAINT ck_items_type
    openapi.yaml                              item_type enum

  fullentegre/desktop/src/
    itemeditform.cpp                          uc radyo dugmesi
    itemlistpage.cpp                          suzgec kutusu
```

**2 · Ana kalem listesi sayfalamayı SQL'de yapıyor.** `GroupsWithItems`
önce sayfalanmış kategori listesini çekiyor, sonra o kategorilerin
kalemlerini tek seferde. `COUNT(*) OVER ()` ilk sorgunun içinde; toplam ve
sayfa oradan çıkıyor.

**3 · Tür ana kalemin alanı değil.** `catalog.item_groups` tablosunda tür
kolonu yok ve olmaması doğru — tür kalemin alanı. Ana kalemde görünen şey
altındakilerin türü.

## Goals / Non-Goals

**Goals**

- Dördüncü tür tek kaynaktan gelsin; masaüstü kendi listesini tutmasın.
- Ana kalem tür süzgeci sayfalamayı ve sayacı bozmasın.
- Var olan kalemlerin türü sessizce değişmesin.

**Non-Goals**

- Türe göre ekran bölmek. Dört tür aynı listede duruyor.
- Türün reçeteyi, ana kalem cinsinden toplamı ya da başka bir alanı
  kısıtlaması.
- Ana kaleme tür kolonu eklemek.

## Decisions

### 1 · Dördüncü değer enum ve CHECK kısıtı olarak

`domain/item_type.go` içine `TypeResaleGood ItemType = "resale_good"` sabiti
ekleniyor ve `AllItemTypes` sırası `üretim · al-sat · sarf · işletme` olacak
şekilde yeniden yazılıyor. Migration `014_item_type_resale_good` kısıtı
yeniden kuruyor:

```
  ALTER TABLE catalog.items DROP CONSTRAINT ck_items_type;
  ALTER TABLE catalog.items ADD CONSTRAINT ck_items_type CHECK (
      item_type IN ('production_component', 'resale_good',
                    'fulfillment_consumable', 'operating_supply'));
```

**Neden `resale_good`:** kod adı İngilizce olmak zorunda (ADR-0037) ve
`trade_good` ile `merchandise` muhasebe terimi; `resale_good` "hazır alınıp
yeniden satılan" anlamını taşıyor ve `al-sat` karşılığı en yakın bu.

**Neden diğerini seçmedik — kısıtı tamamen kaldırmak:** tür serbest metne
dönerdi. Yazım hatası taşıyan bir satır sessizce kaydedilir ve hiçbir
süzgece uymaz; hatayı ancak kullanıcı aylar sonra "bu kalem listede yok"
diye fark eder.

**Neden diğerini seçmedik — ayrı `item_types` tablosu:** tür kullanıcının
tanımladığı bir şey değil, kodun bildiği dört değer. Her değere bir satır
açmak, maliyetin nereye bineceği kuralını veritabanına taşımaz — o kural
kodda kalmaya devam eder, yalnız bir JOIN eklenir.

### 2 · Sıra ve Türkçe karşılık domain'de

`AllItemTypes` zaten "ekranda gösterilme sırası" olarak tanımlı ve masaüstü
bunu kullanıyor. Dördüncü değer bu listeye ikinci sıraya giriyor; masaüstünde
sıra elle yazılmıyor.

**Neden diğerini seçmedik — masaüstünde kendi listesi:** iki yerde iki sıra
olur. Birinde dördüncü tür eklenip ötekinde eklenmezse ekran dört seçenek
gösterir, sunucu üçünü kabul eder.

### 3 · Ana kalem tür süzgeci SQL'de, uygulamada değil

`GroupsWithItems` imzası tür parametresi alıyor ve ilk sorguya `EXISTS`
koşulu giriyor:

```
  AND ($6 = '' OR EXISTS (
        SELECT 1 FROM catalog.items i
         WHERE i.group_id = g.id
           AND i.seller_id = g.seller_id
           AND i.item_type = $6))
```

**Neden `EXISTS`:** spec "altında o türden en az bir kalem olan" diyor. `JOIN`
kullanılsa aynı kategori birden çok satır döner ve `COUNT(*) OVER ()` toplamı
şişer.

**Neden diğerini seçmedik — uygulamada süzmek:** sayfalama ve toplam o
sorgunun içinde. Kategoriler çekildikten sonra süzülürse sayfa 20 satır
isteyip 7 satır gösterir, sayaç yanlış sayı yazar ve "sonraki sayfa" boş
gelir.

### 4 · Var olan kalemler taşınmıyor

Migration hiçbir satırın türünü değiştirmiyor. Bugün `production_component`
görünen al-sat mallar öyle kalıyor; kullanıcı elle düzeltiyor.

**Neden diğerini seçmedik — otomatik tahmin:** "reçetesi olmayan kalem
al-sat olsun" kuralı yanlış. Reçetesi olmayan üretim bileşeni var — dışarıdan
alınan bobinin reçetesi yok ama ürünün içine giriyor. Tahmin, kullanıcının
hiç istemediği bir maliyet sınıflandırması üretir ve bunu geri almak için
elle gezmek gerekir. Elle düzeltmekle aynı iş, üstüne bir de yanlış veri.

### 5 · Süzgeç kartı masaüstünde tek kap

`itemlistpage` ve `itemgrouppage` süzgeçleri tek bir `#kart` içine
alınıyor; satıcı seçimi kartın üst kenarında ayrı duruyor.

```
  +-- SATICI: Yazan Teknoloji --------------------------------+
  |                                                           |
  |  ANA KALEM       BILESEN TURU       ARA                   |
  |  [ Hepsi     v]  [ Hepsi        v]  [__________] [ Ara ]  |
  +-----------------------------------------------------------+
```

Kart kalıbı `stockdocumentpage` içindeki `sayfaStili()` ile aynı; yeni bir
görsel dil kurulmuyor.

**Neden diğerini seçmedik — bugünkü düz satır:** süzgeçler sayfa başında
serbest duruyor ve tür kutusu en sağda, aramadan sonra kalmış. Kullanıcı
önce arayıp sonra türe inince kutuyu kaybediyor.

### 6 · Mimari karar burada değil, ADR'de

ADR-0041'in "üç değer" ve "satılan nihai mal üretim bileşenidir" maddeleri
düşüyor. Bu karar `design.md` içinde verilmiyor; **ADR-0042** olarak
yazılıyor ve ADR-0041'in başına hangi maddenin nereye taşındığı eklenip
gövdesine dokunulmuyor.

## Risks / Trade-offs

**Dört tür arasında "al-sat bileşeni" ile "reçetesi olmayan kalem" karışır**
→ `catalog/item-composition` spec'inde ikisinin bağımsız olduğu açıkça
yazılıyor ve `ⓘ` açıklamasında da duruyor. İkisi için iki ayrı senaryo var:
al-sat bileşeninin reçetesi olabiliyor, üretim bileşeninin olmayabiliyor.

**Mevcut veri karışık kalıyor** → bugün al-sat olan mallar üretim bileşeni
görünmeye devam ediyor ve raporlarda maliyet sınıfı yanlış okunuyor.
Kullanıcı düzeltene kadar sürüyor. Bilerek kabul edilen bedel; alternatifi
yanlış otomatik tahmin.

**Tür süzgeci ana kalemde "en az bir" anlamında** → kullanıcı "bu kategori
al-sat" diye okuyabilir, halbuki içinde bir tane al-sat kalem olması yeterli.
Süzgeç kutusunun ipucunda bu yazılıyor.

**Dört radyo düğmesi formu uzatıyor** → her türün altında iki satırlık
açıklama var; dördüncüsüyle bölüm yükseliyor. Açıklamalar kısa tutuluyor,
kaldırılmıyor: ayırt edici soru ekranda yazılı olmazsa kullanıcı tahmin
ediyor.

## Migration Plan

1. `014_item_type_resale_good.up.sql` — `ck_items_type` kısıtı yeniden
   kuruluyor. `down.sql` kısıtı üç değere döndürüyor; dönüş öncesinde
   `resale_good` satırı varsa kısıt kurulamaz, o yüzden `down` önce o
   satırları `production_component`'e çeviriyor.
2. Backend derlenip testler koşuyor; dördüncü değer olmadan da eski
   istemciler çalışmaya devam ediyor (enum genişliyor, daralmıyor).
3. Masaüstü derleniyor.
4. Var olan kalemlerin türü kullanıcı tarafından elle gözden geçiriliyor.

Geri alma: `down` migration + eski binary. Veri kaybı yok; yalnız
`resale_good` türündeki kalemler üretim bileşenine döner.
