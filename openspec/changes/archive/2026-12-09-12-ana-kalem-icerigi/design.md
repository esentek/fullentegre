# Design

## 1 · Tek form, üç kabuk

Form `ItemEditForm` bir `QWidget` olarak kalıyor ve kendi başına nasıl
gösterildiğini bilmiyor. Üç kabuk onu sarıyor:

| Kapı | Kabuk | Neden |
|---|---|---|
| Menü | sayfa (MainWindow sayfa yığını) | ana görev, geri dönülecek bir yer yok |
| İçerik kutusu | kutunun içinde açılan form | üstteki yarı dolu form ekranda kalmak zorunda |
| Hareket fişi | pencere | çağıran ekran fiş, sayfa yığını fişin |

İçerik kutusunun pencere değil kutu içi form olmasının sebebi şu: kullanıcı
ana kalemin adını, kategorisini ve birimini yazmış durumda. Pencere açılırsa
o bilgiler görünmez oluyor ve kullanıcı neyin içine kalem eklediğini
ekranda göremiyor.

Satır ve form **aynı veriyi** gösteriyor, iki ayrı durum:

```
   KAPALI  ->  satir     (kalem ismi, birim, stok kodu, barkod, olculebilirler)
      ^            |
      |            | Guncelle
      | Kaydet     v
   ACIK    ->  form      (satirin butun alanlari + ozellikler)
```

Kutu her an **en çok bir** formu açık tutuyor. İkinci bir `Güncelle` birinciyi
kapatıyor: iki açık form aynı anda düzenlenirse hangisinin kaydedilmediği
kullanıcıya görünmüyor.

## 2 · Ana kalemin birimi sorulmuyor

Ana kalem ekranında yalnız **ad** ve **tür** soruluyor. Birim kalktı: ana kalem
tek başına ölçülen bir şey değil, içindeki asıl kalemlerin toplamı. Ölçü asıl
kalemin bilgisi ve içerik satırının formunda duruyor.

`items.unit_id` **şemada `NOT NULL` kalıyor** — hareketler o birimde ölçülüyor
ve bu kolonu gevşetmek bütün hareket hesabını belirsiz bırakırdı. Değişen şey
değerin nereden geldiği: istek birim taşımıyorsa `create_item_handler` satıcının
varsayılan birimini (`Adet`) koyuyor.

Düzeltmede ekran birimi **olduğu gibi geri gönderiyor** (`m_yuklenen`). Alan
formdan kalktı diye kalemin birimi silinmiyor.

Masaüstünde ana kalem formu birim listesini artık çekmiyor, ama varsayılan
birim kurulumunu (`seedCatalogDefaultUnits`) çağırmaya devam ediyor: satır
formu birim soruyor ve birimlerin var olması gerekiyor.

## 3 · Otomatik stok kodu

`items.stock_code` `NOT NULL` ve tekil kalıyor — şema değişmiyor. Değişen şey
kodun **nereden geldiği**: kullanıcı boş bırakırsa `AK-` öneki ve satıcı içinde
artan bir sayıdan üretiliyor.

Üretim `domain`'de değil `command` katmanında, çünkü tekilliği görmek için
veritabanına bakmak gerekiyor. Çakışma olursa (iki kullanıcı aynı anda) tekil
indeks hatası yakalanıp bir sonraki sayı deneniyor; en çok üç deneme.

Kullanıcıya sorulmamasının sebebi: pazaryerinde görünen stok kodu Katalog'un
alanı değil, Listeleme context'inin alanı. Bu kod yalnız iç kimlik.

## 4 · Özellik değer türü

İki yeni kolon:

```sql
ALTER TABLE catalog.item_attributes
    ADD COLUMN value_type VARCHAR       NOT NULL DEFAULT 'text',
    ADD COLUMN attr_number NUMERIC(18,6);
```

`attr_value` yerinde duruyor ve **her türde** doluyor: ekranda gösterilen metin
o. `attr_number` yalnız `value_type = 'number'` olduğunda doluyor.

Neden ayrı sayı kolonu var, neden metni her seferinde çözmüyoruz: şemanın
kendi yorumu bunu KDV için zaten söylüyor — *"özellik serbest metin ve hesap
yapan kod serbest metne güvenemiyor."* Toplam satırı `SUM` ile veritabanında
hesaplanıyor; `numeric`'e `CAST` eden bir toplam, bir satırdaki tek bozuk metin
yüzünden bütün sorguyu düşürüyor.

Kısıt ikisini bağlıyor:

```sql
CONSTRAINT ck_item_attributes_value_type CHECK (
    (value_type = 'text'   AND attr_number IS NULL)
 OR (value_type = 'number' AND attr_number IS NOT NULL))
```

Var olan satırlar `DEFAULT 'text'` ile `metin` oluyor; veri taşıma yok.

## 5 · Toplam satırı nerede hesaplanıyor

**Backend'de**, masaüstünde değil.

Sebep: para `Money` olarak 10⁻⁴ ölçekli `int64`, miktar `Quantity` olarak 10⁻⁶.
Qt tarafında toplamak `double` kullanmak demek ve toplamada sapma başlıyor —
defterin tek işi toplamak. Backend toplamı ölçekli tamsayı olarak hesaplayıp
dizgi olarak döndürüyor, masaüstü yalnız yazdırıyor.

Kolonlar dinamik: hangi sayısal özelliklerin kolon açacağı listedeki kalemlere
bağlı. Yanıt bu yüzden sabit alan listesi değil, `[{ad, toplam}]` biçiminde bir
dizi taşıyor.

Birim farkı kuralı: miktar toplamı yalnız bütün satırların `unit_id`'si aynıysa
dönüyor. Farklıysa alan boş dönüyor — `5 Adet + 120 Metre` diye bir sayı yok ve
uydurulmuş bir toplam, olmayan toplamdan kötü.

## 6 · Kapsam dışı bırakılanlar

| Ne | Neden bu change'de değil |
|---|---|
| Reçete miktarı ve birim çevrimi | ADR-0041 §4'ü değiştiriyor; ayrı ADR ve ayrı change gerektiriyor. Bugünkü davranış aynen kalıyor. |
| Lot ve son kullanma tarihi | Kalemin değil teslimatın bilgisi. Hareket Girişi change'ine ait. |
| Parti verimi, fire yüzdesi | Katkı niteliğinde: kaleme ve reçete satırına birer kolon. Hiçbir şeyi bozmadan sonra eklenebiliyor. |
| İşçilik | `item_type`'a yeni değer. Stoksuz kalem kavramı gerektiriyor, ayrı tartışma. |

## 7 · Elenen seçenekler

**Reçeteyi özellik olarak saklamak.** Kullanıcının önerisiydi: değer türü
`metin` / `sayı` / `kalem özelliği` olsun, üçüncüsü başka kalemin değerine
referans verip dört işlem yapsın.

Elendi, üç sebeple. Özellik tanımı gereği hiçbir şey tüketmiyor, reçete satırı
tüketiyor. `component_lines` bugün üç şeyi garanti ediyor (aynı bileşen iki
satır olamaz, kalem kendini içeremez, dolaylı çevrim domain'de yakalanıyor) ve
serbest anahtar–değer tablosu üçünü de yapamıyor. Üçüncüsü ADR-0041 üretim
anında reçetenin dondurulmuş kopyasını saklıyor; serbest formül motoru "dün
hangi formülle üretmiştim" sorusunu cevapsız bırakıyor.

**Ana kalemi "kova" olarak kullanmak.** İçerik kutusu reçete değil, "elimdeki
A4'ler" listesi olsun.

Elendi, çünkü bu change `Ana Kalem Kategorisi` alanını getiriyor ve gruplama
sorusunun cevabı o oluyor. Üç A4'ü aynı kategoriye koyup listede süzmek, aynı
işi üstlerinde ayrı bir kayıt açmadan yapıyor. Kova yorumu kabul edilseydi ana
kalemin bakiyesi belirsiz kalacaktı: çocuklarının toplamı mı, üretildikçe artan
mı.

**Toplamı masaüstünde hesaplamak.** Elendi; bölüm 5'teki `double` sapması.

**Stok kodunu kaldırmak.** `stock_code`'u nullable yapmak düşünüldü. Elendi:
kod yalnız bu ekranda sorulmuyor, fiş ekranı ve arama onun üzerinden çalışıyor.
Boş kod, aramayı kalemin yarısında çalışmaz hâle getiriyor.
