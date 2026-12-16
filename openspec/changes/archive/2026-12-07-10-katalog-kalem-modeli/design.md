# Design

## Context

Neden ve ne — `proposal.md`. Davranış — `specs/catalog/*/spec.md`. Burada yalnız
nasıl.

Üç şey bu tasarımı sıkıştırıyor:

- **ADR-0041 miktarın saklanmasını yasaklıyor.** "Eldeki miktar hiçbir yerde
  yazılı durmaz, hareketlerin toplamıdır." Bu tek cümle tablo yerleşimini,
  okuma sorgularını ve düzeltme mekanizmasını birden belirliyor.
- **ADR-0016 başka şemaya `SELECT` atılmasını yasaklıyor.** Tedarikçi
  `partners` şemasında; Katalog ona ancak modülün dışa açık yüzünden erişir.
- **ADR-0041 üç maddeyi "koda bırakılan" diye açık bıraktı**: kesirli miktarın
  ölçeği, çevrim kontrolünün yeri, hareket sebebinin açık mı kapalı mı liste
  olacağı. Üçü de burada karara bağlanıyor; hiçbiri yeni ADR gerektirmiyor,
  çünkü ADR-0041 bu kararları zaten koda devretmiş.

Var olan dört modül (`identity`, `partners`, `account`, `order`) bu tasarımın
kalıbını veriyor. Katalog onlardan sapmıyor.

## Goals / Non-Goals

**Goals**

- Miktarın tek kaynağı hareket defteri olsun; ikinci bir doğru olmasın.
- Geçmiş hiçbir yoldan değişmesin: ne hareket, ne fiş, ne üretim kaydı.
- Kalem açma ekranı tek yazılsın, üç yerden çağrılsın, kendi içinde açılsın.
- Üretim ayrı bir context'e çıkmak isterse dört ayrım yerinde dursun
  (ADR-0041 §9).

**Non-Goals**

- Maliyet yöntemi burada seçilmiyor. Fiş fiyatı taşıyor; "birim maliyet kaç"
  sorusu okuma anında, Ürün Analizi change'inde cevaplanacak.
- Çok depo yok. Bakiye kalem başına tek sayı.
- Katalog'un başka modüle `outbox` olayı yayması yok. Sipariş ↔ Katalog bağı
  (`P`, stok düşürme) Sipariş change'inde kurulacak; bu change yalnız defteri
  kuruyor.

## Decisions

### 1 · Şema `catalog`, dokuz tablo

```
  catalog.items                   kalem — name, stock_code, barcode, unit_id,
                                  item_type, vat_rate, low_stock_threshold,
                                  brand_id, shelf_location, purchase_url,
                                  description, default_supplier_id
  catalog.item_attributes         ozellik — item_id, attr_key, attr_value
  catalog.component_lines         bilesen satiri — item_id, component_item_id,
                                  quantity, note
  catalog.units                   birim tanimi (ozel birim dahil) — name
  catalog.brands                  marka — name
  catalog.stock_documents         fis — kind, document_date, supplier_id,
                                  waybill_no, reverses_document_id
  catalog.stock_movements         hareket — document_id, production_record_id,
                                  item_id, kind, quantity (ISARETLI),
                                  unit_price, supplier_id, reason,
                                  reason_note, reverses_movement_id
  catalog.production_records      uretim kaydi — document_id, item_id,
                                  produced_quantity, record_date
  catalog.production_components   dondurulmus recete kopyasi — record_id,
                                  component_item_id, quantity, unit_name

Kolon adlari Ingilizce, yorumlar Turkce (ADR-0037). Her tabloda seller_id var.
```

`orders` şeması adını `order` yerine çoğul almak zorunda kalmıştı: `ORDER`
SQL'de ayrılmış kelime. `catalog` ayrılmış kelime değil, o yüzden tekil kalıyor.

Her tabloda `seller_id` var ve her tekil indeks onu içeriyor (ADR-0036). Stok
kodu tekilliği `(seller_id, stok_kodu)` üzerinde; iki satıcı aynı kodu
kullanabilir. Kalıp `orders.orders` içindeki
`uq_orders_marketplace_no` indeksinden alınıyor.

**Neden ayrı `catalog.brands`, `partners`'ta değil:** marka bir iş ortağı
değil, kalemin özniteliği. `partners.business_partners` rol taşıyan taraf
kayıtlarını tutuyor (owner, customer, supplier); marka oraya girerse rol listesi
anlamını yitirir.

### 2 · Eldeki miktar her okumada toplanır, saklanmaz

`catalog.items` içinde `on_hand` diye bir kolon **yok.** Bakiye
`stock_movements` üzerinden toplanarak okunuyor.

**Neden önbellek kolonu değil:** ADR-0041 bunu doğrudan yasaklıyor ve sebebi
somut — kolon ile defter birbirinden ayrılırsa hangisinin doğru olduğunu söyleyen
bir şey kalmıyor. Eski sistemin kırıldığı yer tam burasıydı.

Maliyeti ölçülü: liste sorgusu kalem başına ayrı sorgu atmıyor, tek bir
gruplanmış toplamla çalışıyor. `(seller_id, item_id)` üzerinde indeks var.

### 3 · Hareket miktarı işaretli saklanır

`stock_movements.miktar` eksi değer alabilir. Giriş artı, çıkış ve fire eksi,
sayım farkı iki yönde de olabilir. Yön ayrı bir kolonda tutulmuyor; raporlama
için `kind` kolonu var (açılış · mal girişi · çıkış · fire · sayım · üretim
girişi · üretim tüketimi · satış · ters kayıt).

**Neden işaretsiz miktar + yön kolonu değil:** defterin tek işi toplamak. İşaretli
kolonda toplam tek bir `SUM`; işaretsiz kolonda her sorgu yönü hesaba katmak
zorunda ve bir yerde atlanırsa bakiye sessizce yanlış çıkar. Sayım fişinin aynı
fişte iki yön taşıması da işaretli kolonla kendiliğinden çalışıyor.

Ekran mutlak değeri ve yön işaretini gösteriyor; eksi sayı kullanıcıya
gösterilmiyor.

### 4 · Fiş ve hareket iki ayrı tablo

**Neden tek tablo + her satırda tekrarlayan başlık değil:** "bu fişi toptan
kapat" ve "irsaliye numarasıyla ara" başlığın **tek satır** olmasını gerektiriyor.
Tekrarlayan başlıkta aynı fişin iki satırı farklı tedarikçi söyleyebilir ve
hangisinin doğru olduğunu söyleyen bir şey olmaz.

Satır tedarikçisi hem fişte hem satırda duruyor: üstteki ortak tedarikçi
satırları doldurur, satır kendi değerini taşıyabilir (spec:
*Ortak tedarikçi satırları doldurur*). İki kolon bilerek var, çünkü ikisi iki
ayrı soruya cevap veriyor — "bu teslimat kimden" ve "bu satır kimden".

### 5 · Ters kayıt kendi tablosuna kendi işaret ediyor

`stock_movements.reverses_movement_id` ve
`stock_documents.reverses_document_id` — ikisi de aynı tabloya bakan boş
bırakılabilir bağlantı. İkisinde de o kolon üzerinde tekil indeks var: bir
kayıt yalnız bir kere kapatılabilir (spec: *ikinci ters hareket oluşmaz*).

`production_records` tablosunda böyle bir kolon YOK: üretim kaydının kendi
iptali yok, doğduğu fiş kapatılınca hareketleri birlikte geri alınıyor
(karar 15).

**Neden `iptal_edildi` bayrağı değil:** bayrak kaydı değiştirmek demek, ADR-0041
"geçmiş üstüne yazılmaz" diyor. Ters kayıt ise yeni bir satır; eski satır
olduğu gibi duruyor ve iki satırın toplamı sıfır çıkıyor — bakiye kendiliğinden
düzeliyor, ayrıca bir düzeltme kodu gerekmiyor.

### 6 · Üretim kaydının reçete kopyası tablo, JSON değil

`production_components` satır satır kopyalanıyor.

**Neden JSON kolonu değil:** Ürün Analizi "bu bileşen geçen ay kaç üretimde
kaç kilo tükendi" diye sormak zorunda. İkisi de satır bazında sorgu; JSON içinde
ikisi de elle açıp dolaşmak demek. Önceki örnek `orders.orders`: müşteri
anlık görüntüsü kolon olarak saklanıyor, blob olarak değil.

### 7 · Kesirli miktar `numeric(18,6)`

ADR-0041 açık maddesi: *"Eski şema `numeric(14,3)` kullanıyor; yeterli olup
olmadığı doğrulanacak."* **Yeterli değil.**

```
  0,021    kg bobin / poset      -> 3 hane yeter
  0,0233   kg iplik / adet       -> 4 hane gerekli
  0,000125 kg boyar madde / adet -> 6 hane gerekli
```

Reçete miktarı üst kalemin **bir birimi** için yazıldığı için 18.000 adetlik bir
üretimde bölünen sayı küçülüyor. Üç hane 0,0233'ü 0,023'e yuvarlıyor; 18.000
adette bu 5,4 kg'lık sapma demek.

Bütün miktar kolonları `numeric(18,6)`, fiyat kolonları `numeric(18,4)`.

**Neden `double precision` değil:** kayan nokta toplamada sapıyor ve defterin
tek işi toplamak. Üç yüz hareketin toplamının tam çıkması gerekiyor.

### 7b · Kesirli miktarın Go tipi: ölçekli `int64`

Şema tarafı yukarıda çözüldü (`numeric(18,6)`), ama Go tarafı açık kalmıştı.
`domain/` üçüncü parti kütüphane import etmiyor (ADR-0005), dolayısıyla hazır
bir ondalık tipi yok.

Karar: `domain.Quantity` ve `domain.Money`, ölçekli `int64`.

```
  modules/catalog/internal/domain/quantity.go
      Quantity int64   10^-6 biriminde tam sayi   0,021 kg -> 21000
      Money    int64   10^-4 biriminde tam sayi
```

**Neden `float64` değil:** aynı gerekçe, bir seviye yukarıda. Defterin tek işi
toplamak; kayan noktada üç yüz kere 0,1 eklemek tam 30 vermiyor. Tam sayıda
sapma yok ve bu test edilebilir bir iddia (`domain_test.go`).

**Neden `string` değil:** toplama yapılamıyor, her işlem ayrıştırma gerektiriyor.

Metne çevirme iki yönde de `domain` içinde: veritabanı `numeric`'i metin olarak
veriyor, kullanıcı da metin giriyor. Ondalık ayırıcı olarak hem nokta hem virgül
kabul ediliyor (Türkçe klavyede virgül yazılıyor); dışarıya hep nokta veriliyor,
çünkü PostgreSQL `numeric`'i böyle bekliyor.

Ölçeğin üstünde hane verilirse **hata dönüyor, yuvarlanmıyor.** Sessizce
yuvarlanırsa kullanıcı yazdığından farklı bir miktar kaydedilmiş olur ve bunu
hiçbir yerde görmez. Tek yuvarlama yeri çarpma: reçetedeki birim miktar üretilen
adede çarpılırken ölçek iki katına çıkıyor ve geri bölünüyor. O yuvarlama kayıt
anında yapılıp dondurulan kopyaya yazılıyor, sonradan yeniden hesaplanmıyor.

### 8 · Çevrim kontrolü domain'de, satır eklenirken

ADR-0041 açık maddesi. Karar: **domain.**

```
  modules/catalog/internal/domain/composition.go
      func CevrimVarMi(hedef ItemID, mevcutAltAgac []ItemID) error
```

Handler mevcut alt ağacı repository port'undan alıyor, domain saf Go ile
sınıyor ve çevrimin geçtiği kalemleri hata içinde döndürüyor.

**Neden veritabanı tetikleyicisi değil:** spec kullanıcıya çevrimin **hangi
kalemlerden geçtiğini** göstermeyi istiyor. Tetikleyici bunu yapamıyor — ya
genel bir kısıt hatası veriyor ya da içine Türkçe mesaj ve kalem adı gömmek
gerekiyor, ikisi de `domain/` kuralını (ADR-0005) dışarı taşıyor.

### 9 · Tedarikçi `partners`'tan gateway ile geliyor

`partners.business_partners` içinde `RoleSupplier` **zaten tanımlı**
(`modules/partners/internal/domain/role.go`). Katalog kendi tedarikçi tablosunu
açmıyor; `partners.Module`'ün dışa açık yüzünü çağırıyor.

```
  modules/catalog/internal/application/port.go
      type SupplierDirectory interface {
          ListSuppliers(ctx, sellerID) ([]Supplier, error)
          CreateSupplier(ctx, sellerID, ad string) (Supplier, error)
      }

  modules/catalog/internal/infrastructure/gateway/supplier_directory.go
      partners.Module'u sarar (ADR-0012)
```

Bunun için `modules/partners/module.go`'ya iki metot eklenecek:
`ListSuppliers` ve `CreateSupplier`. **Tablo değişmiyor**, yalnız modülün dışa
açık yüzü genişliyor. Kalıp `modules/order/internal/infrastructure/gateway/seller_directory.go`.

`CreateSupplier` ayrı bir command yazmıyor; var olan `CreateBusinessPartner`'ı
rolü sabitlenmiş hâlde çağırıyor. İki ayrı yol olsa iki ayrı doğrulama kümesi
doğar ve zamanla ayrışırlar.

**Düzeltme — tedarikçi firma çapında, satıcı başına değil.** Port ilk hâlinde
her metoda `sellerID` alıyordu. `partners.business_partners` tablosunda
`seller_id` kolonu **yok**: iş ortağı kaydı firmaya ait, satıcıya değil
(her kurulum tek bir firmaya ait). Tedarikçiden mal firma alıyor; hangi satıcı
hesabının o malı sattığı ayrı bir soru. Parametre kaldırıldı:

```
  List(ctx)                         firmanin tedarikcileri
  Create(ctx, ad)                   yalniz ad ile acar
  Names(ctx, ids)                   kimlik -> ad
```

Bu ADR-0036'yı zayıflatmıyor. Satıcıya göre süzülen şey **kalem, fiş ve
hareket**; tedarikçi TANIMI değil. `/catalog` önekindeki uçlar yine satıcı
kimliği istiyor ve `guards` tablosunun arkasında duruyor.

**Neden `catalog.suppliers` değil:** context map tedarikçiyi İş ortakları'na
veriyor (`İş ortakları → Sipariş, Faturalandırma`, akan şey "müşteri, tedarikçi,
cari tanımı"). Katalog kendi tedarikçisini açarsa aynı firma iki yerde iki ayrı
kayıt oluyor ve her hareket satırı yanlış olana işaret ediyor. Geri almak her
hareket satırına dokunmak demek.

### 10 · Hareket sebebi kapalı liste + "diğer" + serbest not

ADR-0041 açık maddesi. Karar: **kapalı liste**, sonunda `diğer`, yanında serbest
metin notu.

```
  fire:   yırtık · bozuk · makine hatası · son kullanma · diğer + not
  çıkış:  numune · iç kullanım · hasar · diğer + not
```

**Neden tamamen açık liste değil:** fire analizi "en çok hangi sebepten fire
veriyoruz" sorusuna cevap vermek zorunda; serbest metinde aynı sebep beş farklı
yazımla girilir ve gruplanamaz. **Neden tamamen kapalı değil:** listede olmayan
bir sebep kaydı engellerse kullanıcı rastgele bir sebep seçer ve veri sessizce
yanlış olur. `diğer` + not ikisini birden çözüyor.

### 11 · Masaüstü: kalem ekranı pencere (dialog), sayfa değil

`mainwindow.cpp` içindeki `m_pages` bir `QStackedWidget`; her sayfa menü
indeksine bağlı tek bir örnek. Kalem ekranı buna sığmıyor: üç yerden açılıyor ve
**kendi içinden** yeniden açılıyor (poşet > bobin > granül), yani aynı anda
birden fazla örneği olmak zorunda.

Karar: `ItemEditDialog` ayrı bir pencere sınıfı olarak yazılıyor.

```
  fullentegre/desktop/src/itemeditdialog.{h,cpp}     kalem ekle / duzelt
  fullentegre/desktop/src/itemlistpage.{h,cpp}       Kalemler (sayfa 2 yerine)
  fullentegre/desktop/src/stockdocumentpage.{h,cpp}  Hareket Girisi
  fullentegre/desktop/src/recipetree.{h,cpp}         recete agaci bileseni
```

Sidebar'da bu kalıbın örneği zaten var: *"Kullanıcı Ekle (dialog, sayfa -1)"*.
Menüden açılan `Yeni Kalem Ekle` de aynı pencereyi açıyor, ayrı bir sayfa
açmıyor.

Sayfa 2'nin bugünkü placeholder'ı (`Bileşen Veri Yönetimi`) `Kalemler` listesiyle
değişiyor; menü ağacı `Kalem ve Ürün Yönetimi > Kalemler Yönetimi` olarak
yeniden kuruluyor.

### 12 · Katman ve use case yerleşimi

```
  modules/catalog/
    module.go                                  COMPOSITION
    migrations/001_create_catalog_schema.{up,down}.sql
    internal/
      api/server.go                            rota tablosu + Handlers
      application/port.go                       ItemRepository, MovementRepository,
                                                ProductionRepository, SupplierDirectory,
                                                BrandRepository, UnitRepository
      application/response.go                   paylasilan yanit tipleri
      application/command/
        create_item_handler.go                  CreateItemHandler
        update_item_handler.go
        set_item_attributes_handler.go
        set_component_lines_handler.go
        create_unit_handler.go
        create_brand_handler.go
        create_stock_document_handler.go        fis + satirlari tek islemde
        reverse_stock_document_handler.go
        reverse_movement_handler.go
        create_production_record_handler.go
        reverse_production_record_handler.go
      application/query/
        list_items_handler.go                   sayfalama + suzgec
        get_item_handler.go                     ozellik + recete + bakiye
        list_component_children_handler.go      agac acilisi, tek seviye
        search_items_handler.go                 bilesen ve fis arama kutusu
        list_stock_documents_handler.go
        get_stock_document_handler.go
        list_item_movements_handler.go          tedarikci gecmisi dahil
        list_production_records_handler.go
        get_production_record_handler.go
        list_units_handler.go
        list_brands_handler.go
        list_suppliers_handler.go               gateway uzerinden
      domain/
        item.go · item_type.go · unit.go · attribute.go
        component_line.go · composition.go      cevrim kontrolu
        stock_document.go · stock_movement.go · movement_kind.go · reason.go
        production_record.go
        errors.go
      infrastructure/
        postgres/*.go                           repository adapter'lari
        gateway/supplier_directory.go            partners'a bakan adapter
```

Ayrım ölçütü ADR-0040: veritabanına **yazan** `command/`, yalnız **okuyan**
`query/`. Dosya adı `<use_case>_handler.go`, struct `<UseCase>Handler`, yapıcı
`New<UseCase>Handler`, istek tipi `<UseCase>Request`.

`list_component_children_handler.go` ayrı bir use case: ağaç kapalı geliyor ve
satıra tıklanınca **tek seviye** isteniyor (spec). Tüm ağacı tek seferde
getirmek sınırsız derinlikte büyük reçetelerde ekranı kilitler.

### 13 · Yetki: yeni izin gerekmiyor

`identity.PanelUrun` (`panel.urun`) **zaten tanımlı**
(`modules/identity/internal/domain/role.go:27`), yorumu "Bileşen ve Ürün
Yönetimi". `guards` tablosuna tek satır ekleniyor:

```go
// Kalem ve Ürün Yönetimi.
{"/catalog", []identity.Permission{identity.PanelUrun}},
```

Satır eklenmezse uç sessizce korumasız kalıyor (ADR-0038). İznin yorumu da
menünün yeni adıyla güncelleniyor.

### 14 · Sayfalama kalıbı `order` modülünden

`modules/order/internal/application/query/sayfalama_test.go` ve
`list_packages_handler.go` limit/offset kalıbını ve yanıtta toplam kayıt
sayısını zaten kuruyor. Kalem ve fiş listeleri aynı kalıbı kullanıyor, yeni bir
yol açılmıyor.

## Risks / Trade-offs

**Bakiye her okumada toplanıyor** → Kalem sayısı ve hareket sayısı büyüdükçe
liste sorgusu yavaşlar. Azaltma: `(seller_id, item_id)` indeksi ve tek
gruplanmış toplam. Ölçüm gerekirse `item_id` başına özetleyen bir
materialized view eklenebilir — ama kolon olarak **items** üzerine yazılmaz,
çünkü ikinci doğru yaratır.

**`numeric(18,6)` yuvarlama sınırı** → Altı haneden küçük oranlar yine
yuvarlanır. Azaltma: reçete miktarı üst kalemin bir birimi için değil, ölçülebilir
bir parti için yazılabilir (örnek: "1000 adet için 0,25 kg"). Bu change'de
yapılmıyor; gerekirse bileşen satırına "kaç birim için" alanı eklenir.

**Eksi bakiyeye izin** → Kimse düzeltmezse maliyet ve stok raporu yanlış kalır.
Azaltma: liste işareti ve "eksideki kalemler" süzgeci (spec). Rapor tarafı
Ürün Analizi change'inde eksi bakiyeli kalemi ayrıca uyaracak.

**Fiş tek işlemde ya hep ya hiç** → On satırlı fişin bir satırı kaydedilemezse
hiçbiri kaydedilmiyor; kullanıcı dokuz satırı yeniden girmek zorunda kalmıyor
ama kaydetmeyi tekrar deniyor. Azaltma: doğrulama kaydetmeden önce ekranda
çalışıyor, hatalı satır kaydetme denemesinden önce işaretleniyor.

**`partners` modülünün yüzü genişliyor** → `proposal.md` ilk hâlinde "hiçbir
mevcut modül değişmiyor" diyordu; tedarikçinin İş ortakları'nda durması bunu
bozuyor. Tablo değişmiyor, iki metot ekleniyor. Alternatifi Katalog'un kendi
tedarikçi tablosunu açması ve bu geri alınamaz bir sınır ihlali olurdu.

## Migration Plan

1. `001_create_catalog_schema.up.sql` — dokuz tablo, indeksler, `CHECK`
   kısıtları (tür üç değer, fiş türü dört değer, miktar sıfırdan farklı).
2. `partners/module.go` — `ListSuppliers`, `CreateSupplier`.
3. Katalog modülü: domain → application → infrastructure → api → `module.go`.
4. `cmd/server/main.go` — modül kaydı ve `guards` satırı.
5. `cmd/server/openapi.yaml` — yeni uçlar (`openapi_test.go` zorluyor).
6. Masaüstü: `ItemEditDialog` → `ItemListPage` → `StockDocumentPage` →
   `RecipeTree` → sidebar ağacı.
7. `pkg/database/migrate.go` 44 ve 114. satırdaki `"inventory"` yorumları
   düzeltilir; o şema hiç açılmıyor (ADR-0041).

Geri alma: `001_create_catalog_schema.down.sql` şemayı düşürüyor. Katalog
hiçbir modülün tablosuna yazmadığı için geri alma başka modülü etkilemiyor;
`partners`'a eklenen iki metot ise çağrılmadığında zararsız.

## Open Questions

- **Birim listesinin ilk içeriği.** Kurulumda hangi birimler hazır gelsin (adet,
  kg, gram, metre, litre, paket...). Liste açık olduğu için sonradan
  değiştirilebilir; spec'i ve tabloyu etkilemiyor.
- **Fire ve çıkış sebep listesinin ilk içeriği.** Yukarıdaki öneri başlangıç;
  işletmeden gelen sebepler eklenecek. `diğer` + not olduğu için eksik liste
  hiçbir kaydı engellemiyor.
- **Kritik stok uyarısının nerede görüneceği.** Bu change kolonu ve eşiği
  kuruyor; uyarının panelin neresinde çıkacağı (sayaç, bildirim, liste işareti)
  ayrı bir iş.

---

## Ek karar · 15 · Üretim fişin içinden doğuyor, ayrı ekranı yok

Bu karar, change yazıldıktan sonra verildi ve 5 ile 6 numaralı kararların bir
kısmını değiştirdi. Aşağıda **ne değişti / ne değişmedi** ayrı yazılıyor.

### Ne değişti

**Üretimin kendi ekranı ve kendi ucu kalktı.** `POST /catalog/production` ve
`POST /catalog/production/{id}/reverse` uçları, `CreateProductionRecordHandler`
ve `ReverseProductionRecordHandler` handler'ları, `ProductionRecord.Reverse`
domain metodu ve `production_records.reverses_record_id` kolonu silindi.

Yerine: **Mal Girişi fişinin bir satırı reçetesi olan bir kaleme işaret
ediyorsa o satır üretim satırıdır.** Fiş kaydedilirken o satır için üretim
kaydı açılıyor ve bileşenleri düşülüyor; kullanıcı bileşen miktarlarını
yazmıyor.

**Ayırt edici ölçüt reçetenin varlığı.** Kullanıcıya "aldın mı ürettin mi" diye
ayrı bir düğme sorulmuyor. Aynı ölçüt kalem türünü de belirliyor — al-sat mı
üretilen mi sorusunun cevabı zaten reçetenin varlığı, ayrı bir alan yok.
Tutarlı olan bu.

**Kaçış kapısı satırda:** `bought_ready` işaretlenirse bileşen düşmüyor. Nadir
durum için — normalde ürettiğin kalemi bir gün tedarikçiden hazır alırsan.

**Hareketin iki sahibi olabiliyor.** `ck_stock_movements_owner` kısıtı "ya fiş
ya üretim kaydı" yerine "en az biri" oldu; üretimin doğurduğu hareketler hem
`document_id` hem `production_record_id` taşıyor.

- **Fişe bağlı olmaları** ters fişin hepsini bir kerede geri almasını sağlıyor.
- **Üretim kaydına bağlı olmaları** hangi reçeteyle tükendiklerini saklıyor.

**Üretim kaydı artık fişe bağlı:** `production_records.document_id`. "İptal
edilmiş mi" sorusu kaydın kendi alanına değil fişine bakıyor.

**Mal girişinde tedarikçi koşullu oldu.** Şema kısıtı artık yalnız "tedarikçi
yalnız mal girişinde olabilir" diyor. Zorunluluk satırlara bakıyor ve
`domain.NewStockDocument` içinde: satın alınan bir satır varsa tedarikçi
isteniyor, bütün satırları üretim olan fişte istenmiyor. Kısıt veritabanında
tutulamıyor çünkü koşul fişin satırlarına bakıyor, başlığına değil.

### Ne değişmedi

- **Dondurulmuş reçete kopyası.** `production_components` satır satır duruyor;
  reçete sonradan düzeltilince geçmiş üretim kayıtları değişmiyor.
- **Eksi bakiyeye izin.** Bileşen yetmese de kayıt yazılıyor; kaydetmeden önce
  onay isteniyor.
- **Hiçbir şey silinmiyor.** Üretim kaydı ve kopyası ters fişten sonra da
  yerinde duruyor; yalnız etkisi sıfırlanıyor.
- **Miktar saklanmıyor.** Bakiye hâlâ hareketlerin toplamı.
- **Fiş ve hareket iki ayrı tablo** (karar 4), **işaretli miktar** (karar 3),
  **`numeric(18,6)`** (karar 7) ve **ölçekli `int64`** (karar 7b) olduğu gibi.

### Neden fişin içine, Hareket Girişi'ne beşinci tür olarak değil

Beşinci tür de düşünüldü ve bırakıldı: o ekranın başlık alanları (tedarikçi,
irsaliye, fiyat) üretimde hiç yok ve kullanıcı yine "aldım mı ürettim mi" diye
bir seçim yapmak zorunda kalıyordu. Reçetenin varlığı o seçimi zaten
cevapladığı için soru ortadan kalktı.

### Bedeli

Reçetesi olan bir kalemi gerçekten satın alırken kullanıcı `bought_ready`
kutusunu işaretlemeyi unutursa bileşenleri yanlışlıkla düşer. Düzeltmesi var ve
pahalı değil: fişi ters fişle kapat, kutuyu işaretleyip yeniden gir. Yanlış
kaydın izi defterde kalıyor — zaten istenen de bu.
