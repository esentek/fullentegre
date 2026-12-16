# Design

## 1 · Silme neden sert, neden koşullu

Silmenin üç tasarımı vardı:

| Tasarım | Bedeli |
|---|---|
| **Her şeyi sil (cascade)** | Kalem gidince hareketleri de giderdi. Eldeki miktar hareketlerin toplamı; geçmiş silinince stok defteri yalan söylemeye başlar. |
| **Yumuşak silme (pasife al)** | Her sorguya "pasif olmayanlar" şartı girer, her ekran o şartı unutabilir. Karşılığında kazanılan şey, hiç kullanılmamış bir kalemi arşivde tutmak. |
| **Koşullu sert silme** ✓ | Kullanılmamış kalem gerçekten gider. Kullanılmış kalem hiç silinmez, kullanıcı sebebi okur. |

Üçüncüsü seçildi. Dayanağı şu: **silinebilen kalem, hiç kullanılmamış
kalemdir.** Hareketi yoksa stok defterinde izi yok; başka reçetede geçmiyorsa
kimse ona bakmıyor. Böyle bir kaydı arşivde tutmanın bilgi değeri sıfır.

Engel kontrolü SUNUCUDA, ekranda değil. Ekranda kontrol etmek iki istek
arasında açılan boşlukta yanlış karar vermek demek: liste çekildikten sonra
kaleme hareket girilebiliyor.

## 2 · Silme sırası ve tek işlem

```
  BEGIN
    1. kalem satıcıyla birlikte bulunuyor      -> yoksa 404
    2. hareketi var mi                          -> varsa 409
    3. baska kalemin iceriginde gecıyor mu      -> geciyorsa 409 (+ ustun adi)
    4. DELETE component_lines WHERE item_id = $
    5. DELETE item_attributes WHERE item_id = $
    6. DELETE items          WHERE id = $
  COMMIT
```

4 ve 5 kalemin KENDİ satırları: kalemin neyden oluştuğu ve kendi özellikleri.
Onlar kalemle birlikte doğdu, kalemle birlikte ölüyor. 3'teki kontrol ise
TERS yön: `component_lines.component_item_id = $` — bu kalemi kullanan
başkaları. Onlar kalemin malı değil, o yüzden silinmiyor, silmeyi
engelliyorlar.

Kontrol ile silme aynı işlemde. Ayrı olsaydı kontrolden sonra silmeye kadar
geçen sürede kaleme hareket girilebilirdi.

## 3 · Hata mesajı kimliği değil adı taşıyor

`catalog.item_in_use_as_component` mesajı kalemi kullanan kalemin **adını**
içeriyor:

```
  "A4 Kağıt" silinemiyor: "Korbell Poşet" kaleminin içeriğinde kullanılıyor
```

Kullanıcı kimliği (UUID) ekranda arayamaz. Depo, engeli bulurken üst kalemin
adını aynı sorguda okuyor; ikinci sorgu açılmıyor.

## 4 · Masaüstü: satır içi düğmeler neden `QPushButton` hücresi

İki yol vardı: satıra gerçek `QPushButton` koymak (`setCellWidget`) ya da
hücreyi çizip tıklamayı koordinattan hesaplamak (`QStyledItemDelegate`).

Delegate daha hızlı — her satır için widget doğmuyor. Ama sayfa başına en çok
100 satır gösteriliyor ve bu iki düğme için delegate yazmak, hover ve basılma
durumlarını elle çizmek demek. `setCellWidget` seçildi; 100 satır × 2 düğme
Qt için yük değil.

Düğme, kalemin kimliğini ve adını **değerle yakalıyor** (lambda capture).
Bu güvenli, çünkü liste her tazelendiğinde tablo baştan kuruluyor:
`setRowCount(0)` hücre widget'larını yok ediyor ve düğmeler yeni kimliklerle
yeniden doğuyor. Satır numarasından okumak gerekmiyor — satır numarası
sıralama değişince kayar, kimlik kaymaz.

## 5 · Masaüstü: stil tek yerden

Sayfa stili tek bir kural tablosundan veriliyor, hücre hücre
`setStyleSheet` çağrılmıyor. Sebep ölçüldü: her `setStyleSheet` çağrısı o
widget'ın ve altındaki bütün ağacın stilini baştan hesaplatıyor. Satır
başına çağrı yapılırsa 100 satırlık liste 200 hesap demek ve sayfa görünür
şekilde kasıyor. Satır widget'ları yalnız `objectName` taşıyor.

Kolon genişlikleri:

| Kolon | Davranış |
|---|---|
| Kalem adı | `Stretch` — artan yeri o alıyor |
| Stok kodu · Barkod · Birim · Tür · Neyden oluşur | `ResizeToContents` |
| Eldeki | sabit, sağa yaslı |
| İşlem | sabit, iki düğmeye yetecek kadar |

`setStretchLastSection` kapatılıyor: son kolon artık işlem kolonu ve esnemesi
düğmeleri ortada bırakıyor.

## 6 · Uç ve yetki

`DELETE /api/catalog/items/:id?seller_id=…`

`guards` tablosuna satır EKLENMİYOR: `/api/catalog` öneki zaten
`AuthMiddleware` + `RequireAnyPerm` ile korunuyor (ADR-0038). Yeni önek
açılmadığı için tabloda değişiklik yok.

Kayıt sahipliği istekte `seller_id` olarak geliyor ve depo sorgusuna
giriyor (ADR-0036): `DELETE … WHERE id = $1 AND seller_id = $2`.

---


## 1 · Ana kalem nasıl tanınıyor

Ana kalem ve asıl kalem **aynı tabloda** duruyor. Ayırt edici bir kolon yok
ve açılmıyor; ayrım ilişkiden okunuyor.

```
  catalog.items
    A4 Kagit          <- hicbir seyin bileseni degil   -> ANA KALEM
    A4 Fotokopi       <- hicbir seyin bileseni degil   -> ANA KALEM (icerigi bos)
    Lugaz A4 80gr     <- A4 Kagit'in bileseni          -> ASIL KALEM

  catalog.component_lines
    item_id=A4 Kagit   component_item_id=Lugaz A4 80gr
```

SQL'de tek satır:

```sql
NOT EXISTS (SELECT 1 FROM catalog.component_lines cl
             WHERE cl.component_item_id = i.id
               AND cl.seller_id = i.seller_id)
```

Reddedilen alternatif: `has_recipe`. "Reçetesi olan ana kalemdir" demek,
içeriği henüz girilmemiş yeni ana kalemi listeden düşürüyor — yani kullanıcı
az önce açtığı kalemi öneri listesinde bulamıyor. Tam da işe yaraması gereken
an çalışmıyor.

Bilinen sınır: bir kalem hem ana kalem hem başka bir kalemin bileşeni
olabiliyor (ara ürün). Bu tanımda o kalem ana kalem listesinde görünmüyor.
Kabul edildi — ara ürün şu an kullanılmıyor ve göründüğünde ayrı karar
konusu.

## 2 · Neden ayrı uç

`/items/search` zaten var ama ad, stok kodu ve barkod üzerinden **bütün**
kalemleri döndürüyor; ana kalem kutusunda tedarikçi kalem adları çıkıyordu.

Uca süzgeç parametresi eklemek yerine ayrı uç açıldı. Sebep: iki ucun
döndürdüğü şey farklı. Arama ucu **kalem nesneleri** veriyor (bileşen seçimi
birim bilgisine ihtiyaç duyuyor); bu uç **ad listesi** veriyor. Aynı uca iki
farklı yanıt şekli taşıtmak, çağıran her iki tarafı da diğerinin alanlarını
taşımaya zorlardı.

## 3 · Sıralama: "en yakın eşleşme"

Üç kademeli ve sırası bilinçli:

```sql
ORDER BY (CASE WHEN name ILIKE $onEk THEN 0 ELSE 1 END),  -- 1. baslayanlar
         length(name),                                     -- 2. kisa olan
         name                                              -- 3. alfabetik
```

1. **Başlayanlar önce.** "A4" yazınca `A4 Kağıt` üstte, `Renkli A4` altta.
2. **Kısa olan önce.** Kısa ad genellikle aranan şeyin kendisi; uzun ad onun
   bir türevi. `A4 Kağıt` önce, `A4 Kağıt Özel Kesim` sonra.
3. **Alfabetik.** Eşitlikte sıranın her çağrıda aynı olması için. Olmazsa
   aynı aramada liste her seferinde farklı sırada gelirdi.

## 4 · Toplam neden ayrı dönüyor

Ekran "Tüm Ana Kalemleri Gör (37)" satırını koyup koymayacağını bilmek
zorunda. Dönen ad sayısına bakamaz: on ad döndüyse toplam on mu, yüz mü
belli değil.

Bu yüzden yanıt iki şey taşıyor:

```
  names  -> gosterilecek adlar       (en cok limit kadar)
  total  -> suzgece uyan TEKIL ad    (gercek sayi)
```

`total > len(names)` ise ekran o satırı koyuyor; değilse koymuyor — hepsi
zaten ekrandayken "tümünü gör" demek yalan olurdu.

## 5 · Masaüstü: liste neden odakta açılıyor

`QLineEdit` odak için sinyal vermiyor. Liste yazılmadan açılmak zorunda
olduğu için `QEvent::FocusIn` olayı doğrudan dinleniyor
(`installEventFilter`).

Odakta "tümünü göster" durumu **sıfırlanıyor**: kullanıcı kutuya her
döndüğünde yine ilk on adı görüyor. Taşınsaydı, bir kez tümünü açan kullanıcı
sonraki her odakta beş yüz satırla karşılaşırdı.

## 6 · "Tüm Ana Kalemleri Gör" bir ad değil, düğme

`QCompleter` satırlara tür bilgisi taşımıyor: listedeki her şey bir dize.
O yüzden düğme satırı **metniyle** tanınıyor ve metni ayrıca saklanıyor.

Seçildiğinde `QCompleter` onu kutuya yazmış oluyor — sinyal yazma işleminden
sonra geliyor. Bu yüzden akış şöyle:

```
  secildi  ->  kutuya "Tum Ana Kalemleri Gor (37)" yazildi
           ->  kutu ESKI arama metnine geri alindi
           ->  tam liste istendi (limit 500)
           ->  liste yeniden acildi
```

## 7 · Bayat sonuç gösterilmiyor

İstek dönene kadar kullanıcı yazmaya devam etmiş olabiliyor. Dönen yanıt,
isteği atan metinle karşılaştırılıyor; tutmuyorsa atılıyor.

Olmasaydı: "A4" için atılan istek geç dönüp, kullanıcı artık "Bobin" yazmışken
A4 önerilerini açardı.

Aynı şekilde liste **yalnız kutu odaktayken** açılıyor. Kullanıcı başka alana
geçtiyse yanıt sessizce modeli doldurup bırakıyor; ekranın ortasına
kendiliğinden liste düşmüyor.

## 8 · Asıl kalem ne zaman doğuyor

Bu change'in doğrudan konusu değil ama aynı ekranda ve birlikte çalışıyorlar.

Satır formu kaydedilince asıl kalem **hemen** sunucuda açılıyor; ana kalem
kaydedilene kadar beklemiyor. Sebep: stok kodunu sunucu üretiyor ve satırın
içerik satırı olarak bağlanabilmesi için bir kimliği olmak zorunda.

Sayfa vazgeçilirse ortada sahipsiz bir asıl kalem kalıyor. Zararsız: hareketi
ve üstü olmadığı için Kalemler listesinden silinebiliyor (ADR-0041, change 13).

Asıl kalemin **türü** sorulmuyor, ana kalemden geliyor: "üretim bileşeni" bir
ana kalemin içindeki asıl kalem de üretim bileşeni. Sorulsaydı kullanıcı her
satırda aynı cevabı verirdi.

---


## 1 · Eksik yanıt alanı neden boş sütun üretiyor

Ekran, satırı kaydettikten sonra SUNUCUNUN dönüşünü satıra yazıyor. Sebebi
doğru: stok kodunu sunucu üretiyor, birimi sunucu seçiyor, dolayısıyla
ekranda kullanıcının yazdığı değil kaydedilen değer durmak zorunda.

Ama yanıt eksik dönünce aynı kural tersine çalışıyor:

```
  ekranda:  birim = "Adet"
  yanitta:  unit_name = ""        <- hic doldurulmamis
  sonuc:    ekranda birim = ""    <- dolu degerin ustune bos yazildi
```

Düzeltme yanıtta: `unit_name`, `balance`, `low_stock_threshold` ve
`is_below_threshold` dolduruluyor. Ekran tarafında "boşsa yazma" gibi bir
kural EKLENMİYOR — o kural gerçek bir silmeyi de engellerdi (kullanıcı
barkodu silmek isterse boş dönmesi doğru).

## 2 · Açılış düzeltmesi: neden koşullu

ADR-0041: eldeki miktar kalemin alanı değil, hareketlerin toplamı. Buna
rağmen "başlangıç miktarı" alanının sonradan düzeltilebilmesi gerekiyor,
çünkü ilk girişte yanlış yazılan sayıyı düzeltmenin başka yolu yok.

Üç tasarım vardı:

| Tasarım | Bedeli |
|---|---|
| Eldeki miktarı doğrudan yaz | Hareket geçmişiyle bakiye ayrışır; defter yalan söyler. |
| Her düzeltme için fark hareketi yaz | Kullanıcı 5 yazıp 7'ye çevirince geçmişte "+5" ve "+2" görünür; o ikinci satırın karşılığı yok. |
| **Açılış hareketini düzelt** ✓ | Yalnız açılış varken mümkün. Başka hareket varsa reddediliyor. |

Üçüncüsü seçildi. Dayanağı: açılış hareketi bir OLAY değil, bir BAŞLANGIÇ
DEĞERİ. Başlangıç değerini düzeltmek geçmişi değiştirmek sayılmıyor.
Üzerine gerçek bir giriş ya da çıkış bindiği anda o serbestlik bitiyor.

```
  hareketler = [acilis]            -> acilis duzeltiliyor
  hareketler = [acilis, giris]     -> REDDEDILIYOR (catalog.opening_locked)
  hareketler = []                  -> acilis fisi ve hareketi YAZILIYOR
```

Üçüncü satır da gerekli: kalem açılırken miktar boş bırakılıp sonradan
yazılabiliyor.

## 3 · Ana kalem adı: ters yönde tek sorgu

Liste sorgusu bugün kalemi ve bakiyesini veriyor. Ana kalem adı için
`component_lines` TERS yönde okunuyor — "bu kalemi kim kullanıyor":

```sql
LEFT JOIN LATERAL (
    SELECT ui.name
      FROM catalog.component_lines cl
      JOIN catalog.items ui ON ui.id = cl.item_id
     WHERE cl.component_item_id = i.id AND cl.seller_id = i.seller_id
     ORDER BY ui.name
     LIMIT 1
) ust ON TRUE
```

`LIMIT 1`: yapı çizge, bir kalem birden çok ana kaleme girebiliyor. Listede
tek sütun var ve hepsini yan yana yazmak sütunu okunmaz yapıyor. İlk ana
kalem gösteriliyor; tamamı kalemin kendi ekranında görünüyor.

`LEFT JOIN`: ana kalemin kendisi hiçbir şeyin bileşeni değil, o satırda
alan boş kalıyor. Boş olması bilgi — "bu zaten ana kalem" demek.

Satır başına ayrı sorgu AÇILMIYOR: yüz satırlık listede yüz sorgu olurdu.

## 4 · Kalemler listesi: neden `Neyden Oluşur` kalkıyor

O sütun "reçetesi var mı" sorusunu `üretiliyor` / `satın alınıyor` diye
cevaplıyordu. Ana kalem / asıl kalem ayrımı yerleştikten sonra sorunun
karşılığı kalmadı: içerik kutusu zaten neyin neyden oluştuğunu gösteriyor.

Yerine gelen `Ana Kalem` sütunu daha somut bir soruya cevap veriyor: "bu
satır kimin içinde".

Tür artık kısaltılmadan yazılıyor (`Üretim Bileşeni`). Sütun daraldığında
kırpmak yerine genişliyor; kırpılan tür okunmuyordu.

## 5 · Güncelle ekranı: asıl kalemin kendi formu

Listeden `Güncelle`, bugün ana kalem formunu açıyor: TEMEL BİLGİLER +
ANA KALEM İÇERİĞİ + HAREKET GEÇMİŞİ. Listede duran satır çoğunlukla bir
ASIL kalem ve onun kendi alanları (tedarikçi, marka, birim maliyeti,
barkod, özellikler) o formda hiç yok.

Yeni yerleşim:

```
  +--------------------------------------------+
  |  ASIL KALEM BILGILERI                      |  <- satir formunun aynisi
  |  ad · stok kodu · barkod · birim · miktar  |
  |  tedarikci · marka · maliyet · KDV · ...   |
  |  ozellikler                                |
  +--------------------------------------------+
  |  HAREKET GECMISI                           |
  +--------------------------------------------+
```

Form yeniden YAZILMIYOR: içerik kutusundaki `ItemRowForm` olduğu gibi
kullanılıyor. Aynı alanların iki ayrı yerde iki ayrı kopyası olsaydı
biri eksik kalırdı.
