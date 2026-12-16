# Design

## Context

Gerekçe için `proposal.md` — Why. Davranış sözleşmesi için
`specs/catalog/item-ledger/spec.md` ve `specs/catalog/stock-movement/spec.md`.

Bugünün durumu, bu tasarımı anlamak için gerekli kadarıyla:

- Eldeki miktar hiçbir yerde saklanmıyor; `catalog.stock_movements`
  satırlarının toplamından okunuyor.
- Her hareket bir fişe (`catalog.stock_documents`) bağlı. Fişsiz hareket yok.
- `CreateStockDocumentHandler` bir fişi, satırlarını, reçeteli kalemler için
  üretim kaydını ve kategori bileşenlerinin FIFO dağıtımını **tek işlemde**
  yazıyor.
- `POST /movements/:id/reverse` yazılı ve çalışıyor; hiçbir ekrana bağlı değil.
- Hareketin kendi alanları: miktar, birim fiyat, tedarikçi, ambalaj, sebep,
  not. Marka, satın alma linki ve KDV oranı kalemin üstünde.

**Hiçbir mimari karar değişmiyor.** ADR-0005 katmanlar, ADR-0006 port
yerleşimi, ADR-0025 doğrulama, ADR-0036 kayıt sahipliği, ADR-0040 use case
yerleşimi ve ADR-0041 katalog kalem modeli olduğu gibi uygulanıyor. Bir ADR'nin
düşmesi gerekirse bu dosyada değil, yeni bir ADR'de yazılır.

## Goals / Non-Goals

**Goals**

- Tek kalemlik giriş ve çıkış, toplu fiş ekranının mantığını **tekrar
  yazmadan** çalışsın: reçete tüketimi ve FIFO dağıtımı aynı kodla olsun.
- Düzeltme yarım kalmasın: ters hareket ve yeni hareket ya ikisi birlikte
  yazılsın ya hiçbiri.
- Hareket geçmişi süzgeci ve sayfalaması aynı yerde olsun.

**Non-Goals**

- Yürüyen bakiye kolonu. Hesabı var ama bu change'in kapsamında değil.
- `catalog.stock_documents` üstünde değişiklik. Tek kalemlik giriş de fiş
  yazıyor; fişin yapısı aynı kalıyor.
- Hareketin ambalaj alanlarının dondurulması. Ambalaj bilgisi zaten hareketin
  üstünde (ADR-0011'den bağımsız, `002_add_pack_to_movements`).

## Decisions

### D1 · Dondurulan alanlar `stock_movements` kolonları olur

Hareketle donan yedi bilgi — tedarikçi ismi, tedarikçi markası, tedarikçi
barkodu, birim maliyeti, satın alma linki, KDV oranı, açıklama — hareket
satırının kendi kolonlarında durur. Tedarikçi ve birim fiyat zaten orada;
eklenecek olanlar marka, tedarikçi barkodu, satın alma linki, KDV oranı ve
açıklama.

**Neden ayrı bir anlık görüntü tablosu seçilmedi.** İlişki birebir: her
hareketin tam bir takımı var, eksiği olanı yok. Ayrı tablo her okumaya bir
birleştirme ekler ve karşılığında hiçbir şey vermez. `production_components`
ayrı tablodur çünkü oradaki ilişki bire-çok: bir üretim kaydının n bileşen
satırı var. Burada öyle bir çokluk yok.

### D2 · Düzeltme tek komuttur, tek işlemde yazar

`Düzelt` arka planda **tek** komut çalıştırır. Komut aynı veritabanı işleminde
iki satır yazar: eski hareketin tersi ve yeni doğru hareket.

**Neden masaüstünden iki çağrı seçilmedi.** İki çağrı arasında program kapansa
ya da ağ kopsa defterde yalnız ters hareket kalır: miktar sıfırlanmış, doğrusu
hiç yazılmamış olur. Kullanıcı neyi kaybettiğini de bilmez, çünkü ekran
kapanmıştır. Spec bu ara durumun görünmemesini şart koşuyor
(`Düzeltme yarıda kalamaz`).

### D3 · Düzeltmenin yeni satırı ayrı bir bağ taşır

`stock_movements` üstünde `reverses_movement_id` var: "bu satır şu satırın
tersidir". Düzeltmenin **üçüncü** satırı bir ters hareket değil, yeni bir
gerçek harekettir; ama hangi düzeltmeye ait olduğu bilinmek zorunda. Bunun için
ayrı bir bağ ekleniyor: `corrects_movement_id`.

```
   A  Mal Girisi  +100                           <- kapandi
   B  Mal Girisi  -100   reverses_movement_id=A
   C  Mal Girisi  + 10   corrects_movement_id=A  <- yasayan satir
```

**Neden `reverses_movement_id` yeniden kullanılmadı.** O alanı C'ye yazmak
"C, A'nın tersidir" demek olur; A ikinci kez kapatılmış sayılır ve `Kapanmış
hareketleri göster` süzgeci C'yi de gizler — yani kullanıcı düzeltmenin
sonucunu hiç görmez.

### D4 · Tek kalemlik hareket var olan fiş yazma yolunu kullanır

Yeni komut, tek satırlık bir fiş kurup var olan fiş yazma yolunu çağırır.
Reçete tüketimi, üretim kaydının dondurulması ve kategori bileşenlerinin FIFO
dağıtımı aynı kodda kalır.

**Neden masaüstünün var olan `POST /documents` ucunu çağırması seçilmedi.** O
zaman yeni ekran fiş türü kodlarını, ambalaj kurallarını, tedarikçi çözümlemesini
ve eksiye düşme onayını kendi başına bilmek zorunda kalır — toplu fiş ekranının
ikinci bir kopyası doğar. İkisi zamanla ayrışır ve hangisinin doğru olduğu
sorusu ortaya çıkar.

**Neden fişsiz hareket seçilmedi.** `catalog/stock-movement` spec'i "hareket
bir fişe bağlı olarak yazılır" diyor. Fişsiz hareket ADR değil spec kırar ve
fiş defteri ekranı yazıldığında o hareketler hiçbir fişte görünmez.

### D5 · Kalemin alanlarının tazelenmesi hareketle aynı işlemdedir

Girişte verilen tedarikçi, marka, tedarikçi barkodu, birim maliyeti, satın alma
linki ve KDV oranı, hareketle **aynı veritabanı işleminde** kalemin üstüne de
yazılır.

**Neden masaüstünden ikinci bir güncelleme isteği seçilmedi.** Hareket yazılıp
kalem güncellenmezse kullanıcı Kalemi Güncelle sayfasına gidiyor ve eski
değerleri görüyor — spec'in "son girilen değerler orada durur" şartı kırılıyor,
ama defterde hareket var. Yarım durum kullanıcıya hatayı yanlış yerde
gösteriyor.

### D6 · Tedarikçi barkodu iki yerde durur

Kalemin üstünde (`catalog.items`) ve hareketin üstünde
(`catalog.stock_movements`).

**Neden yalnız kalemde tutulmadı.** Aynı kalem iki tedarikçiden girdiğinde iki
ayrı barkodu olur; geçmişi okumak için her girişin kendi barkodu gerekiyor.

**Neden yalnız harekette tutulmadı.** Stok girişi ekranı alanı boş değil, son
kullanılan değerle açılmak zorunda; ve kalem bilgileri ekranı bu alanı
gösteriyor. İkisi de kalemin üstündeki değeri okuyor.

### D7 · Kapanmış satır süzgeci veritabanında uygulanır

`Kapanmış hareketleri göster` seçeneği sorguya bir parametre olarak gidiyor;
süzme veritabanında yapılıyor.

**Neden ekranda süzme seçilmedi.** Liste sayfalı: elli satır isteyip
yirmisini ekranda gizlemek sayfa boyutunu ve toplam sayacı yanlış gösterir.
Kullanıcı "50 satır" seçtiğinde otuz satır görür.

## Katman ve dosya yerleşimi

ADR-0040 adlandırması: durum değiştiren `command/`, yalnız okuyan `query/`.

```
fullentegre/backend/modules/catalog/
  migrations/
    008_add_supplier_barcode_to_items.up.sql     items.supplier_barcode
    008_add_supplier_barcode_to_items.down.sql
    009_add_movement_snapshot.up.sql             dondurulan kolonlar +
    009_add_movement_snapshot.down.sql           corrects_movement_id
  internal/
    api/server.go                                yeni rotalar
    application/response.go                      MovementView yeni alanlar
    application/port.go                          MovementRepository genisliyor
    application/command/
      create_item_movement_handler.go            YENI — tek kalemlik giris/cikis
      correct_movement_handler.go                YENI — ters + yeni, tek islem
      create_stock_document_handler.go           dokunulmuyor, cagriliyor
    application/query/
      list_item_movements_handler.go             include_closed suzgeci
      get_movement_handler.go                    YENI — detay penceresi
    domain/
      stock_movement.go                          dondurulan alanlar
      item.go                                    supplier_barcode
    infrastructure/postgres/
      movement_repository.go                     yeni kolonlar, suzgec
      item_repository.go                         supplier_barcode
```

```
fullentegre/desktop/src/
  itemmovementpage.cpp/.h       YENI — stok giris ve cikis sayfasi
  movementdetaildialog.cpp/.h   YENI — hareket detayi penceresi
  itemlistpage.cpp/.h           islemler menusu, satir dugmelerinin kalkmasi
  itemeditform.cpp/.h           hareket gecmisi kutusu: kolonlar, satir islemleri
  itemrowform.cpp/.h            tedarikci barkodu alani
  mainwindow.cpp/.h             yeni sayfa, gezinme, geri tusu
  apiclient.cpp/.h              yeni uclar
```

`main.go` yalnız modüle veritabanı havuzu ve router veriyor; yeni handler'ları
`modules/catalog/module.go` kuruyor. Yeni uçlar `/catalog` önekinin altında
kaldığı için `cmd/server/main.go` içindeki `guards` tablosuna **satır
eklenmiyor** — o önek `{"/catalog", []identity.Permission{identity.PanelUrun}}`
satırıyla zaten korunuyor.

## Risks / Trade-offs

**Reçeteli kaleme stok girişi üretim yazar.** `Stok Girişi Yap` reçetesi olan
bir kaleme yapılırsa bileşenler düşer ve bir üretim kaydı doğar — toplu fiş
ekranındaki davranışın aynısı. Kullanıcı "sadece stok ekliyorum" diye düşünüp
bileşenlerin azalmasına şaşırabilir. → Ekranda, reçetesi olan kalemde
kaydetmeden önce ne kadar bileşen düşeceği yazılır; toplu ekran bunu zaten
yapıyor.

**Düzeltme bir teslimatı üç satır yapıyor.** Defter kalabalıklaşıyor. →
`Kapanmış hareketleri göster` varsayılan kapalı; günlük işte tek satır görünür.

**Dondurulan kolonlar kalemin alanlarını tekrarlıyor.** Aynı bilgi iki yerde
duruyor ve biri değişince öteki değişmiyor — kasıtlı, ama "hangisi doğru"
sorusunu doğuruyor. → Detay penceresi ikisini **ayrı bölümlerde** gösteriyor ve
hangisinin dondurulmuş olduğunu yazıyor.

**Eski hareketlerin dondurulmuş alanları boş.** Göç öncesi yazılmış
hareketlerde marka, tedarikçi barkodu, satın alma linki ve KDV oranı yok. →
Kolonlar boş geçilebilir; detay penceresi boş alanı "o gün kaydedilmemiş"
olarak gösteriyor. Kalemin güncel değeri o satıra kopyalanmıyor — kopyalamak
yanlış bir geçmiş uydurmak olur.

## Migration Plan

1. `008` — `catalog.items` üstüne `supplier_barcode VARCHAR NOT NULL DEFAULT ''`.
   Var olan satırlar boş değerle geçiyor, kimse bozulmuyor.
2. `009` — `catalog.stock_movements` üstüne dondurulan kolonlar (hepsi boş
   geçilebilir) ve `corrects_movement_id UUID` kendine referans veren yabancı
   anahtarla.
3. Backend uçları, sonra masaüstü ekranları.
4. **Geri dönüş.** İki göçün de `down.sql`'i kolonları düşürüyor. Göç geri
   alınırsa dondurulmuş bilgiler kaybolur, hareketler ve bakiyeler durur —
   kolonlar hiçbir hesaba girmiyor.
