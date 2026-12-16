# Tasarım

## 1 · Çarpan nerede duruyor

`catalog.stock_movements` üstünde üç kolon:

```
  pack_name      VARCHAR         "Top" · "Çuval" · "Koli"
  pack_quantity  NUMERIC(18,6)   1
  pack_size      NUMERIC(18,6)   100
```

`quantity` yine stok biriminde ve **tek doğru**: `100 Adet`. Üç kolon o sayının
nasıl bulunduğunu anlatıyor, onun yerine geçmiyor. Bakiye toplaması değişmiyor;
mevcut sorgular bu kolonları hiç görmüyor.

Kalemde değil harekette olmasının sebebi ADR-0041 §7: ambalaj değişiyor. Aynı
kalem bir gün 100'lük, bir gün 250'lik top olarak geliyor. Kalemde dursaydı
ikinci alış birincinin bilgisini bozardı ve geçmiş yalan söylerdi.

## 2 · Hepsi ya da hiçbiri

Veritabanı kısıtı:

```sql
CONSTRAINT ck_stock_movements_pack CHECK (
    (pack_name IS NULL AND pack_quantity IS NULL AND pack_size IS NULL)
 OR (pack_name IS NOT NULL AND pack_quantity IS NOT NULL AND pack_size IS NOT NULL)
)
```

Yarım ambalaj bilgisi hiçbir soruya cevap vermiyor: adı olup sayısı olmayan
kayıt "kaç toptu" sorusunu cevaplayamıyor. Kısıt veritabanında, çünkü bu
kuralın geçerliliği uygulamanın hangi sürümünün yazdığına bağlı olamaz.

İkinci kısıt **domain'de**, veritabanında değil:

```
  quantity == pack_quantity × pack_size
```

Veritabanında olmamasının sebebi yuvarlama: çarpım `Quantity.MulBy` ile
yapılıyor ve yarıyı yukarı yuvarlıyor. SQL'deki `numeric` çarpımı farklı
yuvarlayabilir ve aynı kayıt iki kurala birden uymaz.

## 3 · Yön ve tür

Ambalaj yalnız **mal girişinde**. Çıkış, fire ve sayımda reddediliyor.

Sebep: çıkışta harcadığın şey ambalaj değil. Yarım top kullandığında "0,5 top"
çıkışı yazmıyorsun, 50 yaprak çıkıyor. Ambalaj malın **geldiği** biçim; gittiği
biçim değil.

Üretim satırında da yok: üretilen kalemin girişini üretim kaydı doğuruyor ve
oradaki miktar reçeteden geliyor, ambalajdan değil.

## 4 · Fiyat

Birim fiyat deftere **stok birimi başına** yazılmaya devam ediyor. Ambalaj
başına fiyat girilirse `pack_size`'a bölünüp yazılıyor.

Ambalaj fiyatı ayrı kolon olarak **saklanmıyor**: `unit_price × pack_size` ile
geri bulunabiliyor, yani kolon yeni bir bilgi taşımıyor.

Yuvarlama kabul ediliyor ve ekranda gösteriliyor: `Money` ölçeği 10⁻⁴, yani
180 ÷ 7 = 25,7142857 → `25,7143` yazılıyor ve geri çarpımda 180,0001 çıkıyor.
Fark bir kuruşun on binde biri. Kullanıcı bölünmüş birim fiyatı kaydetmeden
önce satırda görüyor; sürpriz olmuyor.

## 5 · Öneri nereden geliyor

Kalem listesi yanıtına iki alan ekleniyor: `last_pack_name`, `last_pack_size`.

Kaynağı kalem tablosu değil, **hareket geçmişi**:

```sql
LEFT JOIN LATERAL (
    SELECT m.pack_name, m.pack_size
      FROM catalog.stock_movements m
     WHERE m.seller_id = i.seller_id
       AND m.item_id   = i.id
       AND m.pack_name IS NOT NULL
       AND m.reverses_movement_id IS NULL
       AND NOT EXISTS (
             SELECT 1 FROM catalog.stock_movements t
              WHERE t.reverses_movement_id = m.id)
     ORDER BY m.created_at DESC
     LIMIT 1
) sp ON TRUE
```

Ters fişle kapatılmış hareket öneri üretmiyor: kullanıcının geri aldığı bir
girişin ambalajını ona tekrar önermek, düzelttiği hatayı geri getirmek olurdu.

Ayrı bir uç açılmıyor. Kalem seçme penceresi zaten kalem listesini çekiyor;
öneri seçimle birlikte geliyor ve fazladan istek atılmıyor.

Öneri kalemde saklanmadığı için farklı ambalaj geldiğinde üstüne yazmak
hiçbir şeyi bozmuyor — sonraki öneri zaten yeni girişten okunacak.

## 6 · Ekran

Mal girişi satırında üç kolon daha; tür değişince kayboluyorlar (fiş ekranı
zaten kolonları türe göre kuruyor).

```
  Kalem       Ambalaj  Adet      Icindeki     Miktar      Fiyat
  A4 Kagidi   Top       1    x     100    =   100 Adet    180 TL/top
                                               ^ hesaplanan, salt okunur
```

`Miktar` kolonu ambalaj doluyken salt okunur: iki yerden girilebilen tek sayı,
hangisinin doğru olduğu sorusunu doğurur. Ambalaj boşken kolon bugünkü gibi
elle yazılıyor.

## 7 · Reddedilen seçenekler

**Ambalajı kalemin özelliği yapmak.** Bedeli: aynı kalem iki farklı ambalajla
gelemez. 250'lik top alındığı gün özelliği değiştirmek gerekir ve o kalemi
kullanan geçmiş kayıtların anlamı sessizce kayar.

**Reçete satırında formül (`0,25 ÷ özellik.içindeki`).** Bedeli: ifade
ayrıştırıcı, hatalı formül uyarısı, özellik silinince ne olacağı, her ekranda
formül gösterimi. Bir kolon eklemek yerine yeni bir kavram geliyor.

**Ambalajı ayrı kalem yapmak (`A4 100'lük`, `A4 250'lik`).** Bedeli: bakiye
ikiye bölünür, reçete hangisini seçeceğini bilemez, yeni ambalaj gelince A4
kullanan bütün reçeteler elden geçer.
