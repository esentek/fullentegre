# ADR-0041 — Katalog kalem modeli ve dokuz context

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-06
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** iş gereksinimi
- **Değişen madde:** Kalem türü listesi ve satılan nihai malın türü →
  [ADR-0042](0042-al-sat-kalem-turu.md). Aşağıdaki "Üç değer" tablosu dört
  değere çıktı (dördüncüsü **al-sat bileşeni**) ve "Satılan nihai mal da
  Katalog'da üretim bileşenidir" cümlesi düştü. **Bu ADR'nin geri kalan
  kararları — tek kayıt tipi, türün maliyet sınıfı olması, satılabilirliğin
  ilandan doğması, dokuz context, eldeki miktarın hareketlerden toplanması,
  kaleme tip alanı konulmaması — yürürlüktedir.**
- **Değişen madde:** `Product` kod adının düşmesi →
  [ADR-0043](0043-urun-kaydi.md). Aşağıdaki "ürün, ilanı açılmış bir kalem
  demek — ayrı bir kayıt değil" tespiti düştü: ürün artık Katalog'da ayrı
  bir kayıt. **`StockItem`'in düşmesi ve kaleme "ürün / ham madde" tip
  alanı konulmaması yürürlüktedir**; satılabilirlik hâlâ kalemin bir
  alanından doğmuyor.
- **İlgili:** [ADR-0002](0002-moduler-monolit.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0020](0020-urun-ve-ilan-gecmisi.md), [ADR-0037](0037-kod-ve-belge-dili.md), [03-bounded-contexts](../../../01-domain-design/tr/03-bounded-contexts/03-bounded-contexts.md)

## Bağlam

[ADR-0002](0002-moduler-monolit.md) on bounded context sayıyor ve `Stok` onlardan
biri. O liste
[03-bounded-contexts](../../../01-domain-design/tr/03-bounded-contexts/03-bounded-contexts.md)
adımından geliyor; orada `Üretim` beşinci kriterle (birlikte değişme) `Stok`un
içine alınmıştı.

Açık kalan soru `Katalog` ile `Stok` arasındaki sınır. Şimdi cevaplanması
gerekiyor, çünkü sıradaki iş Katalog modülü ve ilk tablo yazılmadan sınırın
yerinin belli olması lazım.

Sınır bugünkü hâliyle şöyle düşüyor: bir şeyin **bütün tarifi** Katalog'da —
adı, kodu, birimi, reçetesi — ama o şeyden **kaç tane olduğu** başka bir
context'te. Tek kaydın iki sahibi oluyor.

[ADR-0016](0016-veritabani.md) başka şemaya `SELECT` atılmasını yasakladığı için
bunun bedeli somut: kalem ekleyen her ekran iki context'e yazıyor, kalem
gösteren her ekran bir [ADR-0012](0012-gateway.md) gateway çağrısı yapıyor.

Beş kriteri bu sınıra sorduğumuzda:

| Kriter | Cevap |
|---|---|
| Dil | aynı — sayılan şey, tarif edilen şeyin ta kendisi |
| Sorumluluk | ikisi de bizim; dışarı yalnız mal alımında ve fasonda çıkıyor |
| Verinin sahibi | ikisi de bizim kaydımızda |
| İş kuralı | ikisinde de kuralı biz koyuyoruz |
| Birlikte değişme | **evet** — kalem açılınca stoğu doğuyor, reçete değişince tüketimi değişiyor |

Dört kriter bölmeyi gerektirmiyor, beşincisi birleştirmeyi gerektiriyor. Bu,
`Üretim`in `Stok`a girmesindeki muhakemenin aynısı.

İkinci bağlam işin kendisinden geliyor. Firma bugün poşet üretiyor, dün başka
şey üretiyordu, yarın başka şey üretecek. Bugün ham madde olan bobin poşetçinin
elinde üründür. Bu yüzden modelin "ham madde" ile "mamul"ü ayrı kayıt tipleri
olarak tutması, bugünün iş koluna sabitlenmek olur.

## Karar

### 1 · Dokuz context

`Stok` ayrı bir context değil. `Katalog`un içinde. `Üretim` de — 03-bounded-contexts
onu `Stok`a almıştı, `Stok` da buraya giriyor.

```
  Hesap baglantilari · Katalog · Listeleme · Siparis · Kargo
  Stoksuz tedarik · Is ortaklari · Faturalandirma · Kimlik
```

`inventory` şeması açılmaz. Katalog'un şeması `catalog`.

### 2 · Kalem (`Item`) — tek kayıt tipi

Dükkana giren her şey bir **kalem**: satılan mal, üretime giren malzeme, kargo
poşeti, makinenin kesme bıçağı. Hepsi aynı tipte kayıt.

Kalemin "ham madde mi mamul mü" diye bir alanı **yok.** Sebebi yukarıda: ayrım
sektöre göre değişiyor ve zamanla dönüyor. Aynı kayıt iki tip arasında gidip
gelirse geçmiş bozulur.

Bir kalemin dört parçası var:

```
  KALEM     ad · stok kodu (tekil) · birim · tur
    |
    +-- OZELLIKLER      anahtar : deger      (hicbir sey tuketmeyen bilgi)
    +-- BILESEN SATIRI  hangi kalem, ne kadar, hangi birimde
    +-- HAREKET         giris · cikis · fire · sayim farki
```

`Product` kod adı düşüyor; yerini `Item` alıyor. `StockItem` de düşüyor — aynı
şeyi iki adla anlatıyorlardı.

### 3 · Tür: maliyetin nereye bindiği

Tür, kalemin **ne olduğunu** söylemiyor. Tüketildiğinde **maliyetin nereye
bindiğini** söylüyor. Üç değer:

| Tür | Ne demek | Örnek |
|---|---|---|
| üretim bileşeni | ürünün içine giriyor | bobin, kumaş, granül, düğme |
| sarf bileşeni | siparişi hazırlarken tükeniyor, ürünün içinde değil | kargo kutusu, bant, etiket |
| işletme bileşeni | üretimi mümkün kılıyor, hiçbir ürünün içine girmiyor | kesme bıçağı, kalıp, makine yağı |

Ayırt edici soru tek: **ürünün içine giriyor mu.** Bıçak poşetin içine girmiyor,
bobin giriyor.

Satılan nihai mal da Katalog'da üretim bileşenidir. Bir şeyin satılık olması
kaleminden değil, bir kanalda **ilan açılmasından** doğuyor; ilan `Listeleme`'nin
işi. İlanı olmayan kalem dükkanda duran bir şeydir — numune de, bıçak da,
bobin de.

### 4 · Birim: tükettiğin birim, tek tane

Stok **tek birimde** tutulur. İkinci bir stok birimi yok.

Kural: **her çıkışta tam ölçebildiğin birim.** Bobini kiloyla harcıyorsan birim
kilogram; poşeti adetle satıyorsan birim adet.

Özel birim, tükettiğin birim satın aldığın birimden farklı olduğunda açılır:

```
  parfum     satin alinan: sise      tuketilen: fis
             birim: fis · giris: 1 sise = 2000 fis
```

Kalemin diğer ölçüleri kaybolmuyor, **özellik** olarak duruyor (`gramaj: 21 gr`).
Bir başka kalemden yediği miktar ise özellik değil, bileşen satırı.

### 5 · Bileşen satırı: ne, ne kadar, hangi birimde

Her satır bir kalem, bir miktar, bir birim. Miktar kesirli olabilir, bu yüzden
"çeyrek A4" için ayrı birim açılmaz: `0,25 adet A4`.

Özyinelemeli ve derinlik sınırı yok. Aynı bileşen birçok kaleme girebildiği için
yapı ağaç değil **yönlü çevrimsiz çizge** (DAG). Tek yasak: bir kalem dolaylı
olarak kendini içeremez.

Hesabın yönü önemli:

```
  yanlis yon:  1 bobin  -->  ? poset      her bobin farkli, cevabi yok
  dogru yon:   1 poset  -->  0,021 kg     olculebilir, sabit
```

"Bir bobinden kaç poşet çıkar" girilen bir sayı değil, hareketlerden sonradan
hesaplanan bir analiz sorusu.

### 6 · Özellik: hiçbir şey tüketmeyen bilgi

Anahtar : değer çiftleri, serbest. Sabit liste yok; kaleme göre eklenir.
Değersiz olanı da yazılabilir.

```
  kapasite : 500 bebek bezi
  gramaj   : 21 gr
  katlama  : 52
  kokulu   : (degersiz)
```

Ayırt etme kuralı — her yeni ayrıntı bu soruyla yerleşir:

```
  Bir sey tuketiyor mu?
     evet  -->  bilesen satiri ya da hareket
     hayir -->  ozellik
```

### 7 · Hareket: eldeki miktar hareketlerin toplamı

Eldeki miktar elle yazılan bir sayı değil, hareketlerin toplamı.

Ambalaj, marka, tarih, tedarikçi **kalemin değil hareketin** bilgisi. Bu yüzden
"her bobin farklı kiloda" ve "A4 topu bazen 100 bazen 250 yaprak" bir modelleme
sorunu değil:

| Kalem | Birim | Giriş satırı |
|---|---|---|
| bobin | kg | 7 bobin, toplam 138,4 kg |
| A4 kağıdı | adet | 5 top × 100 = 500 adet |
| A4 kağıdı | adet | 2 top × 250 = 500 adet |

"Top" ve "bobin" ayrı kalem değil, giriş satırındaki çarpan.

Maliyetin nereye bindiğini de hareket söyler, kalem değil: üretim kaydına
bağlıysa ürüne, pakete bağlıysa siparişe, makineye bağlıysa makineye. Aynı bant
hem ürünü birleştirip hem kutuyu kapatabilir; kalem iki kere tanımlanmaz, iki
ayrı hareket yazılır.

### 8 · Üretim: bileşen satırlarının işletilmesi

"50 adet yaptım" tek bir **üretim kaydı** doğurur: bileşenler düşer, çıkan kalem
artar.

Üretim kaydı **o günkü reçetenin kopyasını saklar.** Reçete altı ay sonra
değişse bile eski kayıtlar o gün gerçekten ne tükettiğini göstermeye devam eder.
Bu, `orders.orders`ın müşteri anlık görüntüsü tutmasıyla aynı desen.

Reçete miktarı tahminle başlayabilir. Veri birikince gerçeği hareketlerden
çıkar:

```
  bir ayda giren     420 kg bobin
  bir ayda uretilen  18.000 adet poset
  gercek tuketim     0,0233 kg
```

Reçete düzeltilir, geçmiş bozulmaz — kopya duruyor.

### 9 · Ayrılma dikişleri

Katalog büyük bir context. İleride `Üretim` ayrılmak isterse diye dört dikiş
baştan korunur:

1. **Üretim kaydı** kendi tablosunda, reçete kopyasıyla birlikte.
2. **Hareket** kendi tablosunda ve sebebini taşıyor (üretim · sipariş · makine ·
   sayım).
3. **Bileşen satırı** kalemden ayrı tabloda.
4. **Kalem tablosu satış hakkında hiçbir alan taşımaz** — fiyat, kanal, ilan
   durumu `Listeleme`'de.

Ayrılma eşiği tek bir soruyla ölçülür: **yazılımın hatırlaması gereken bir ara
durum doğdu mu.**

Fason bugün dünyada bir süreç, kayıtta bir an: mal gidiyor, işlenmiş dönüyor,
arada hatırlanan bir şey yok. "Şu anda işçide kaç bobin var?" sorusunun
cevaplanması gerektiği gün ara durum doğar ve `Üretim` kendi sınırını ister.

## Neden diğerleri değil

### `Stok` ayrı context kalsın

Bedeli: bir kalemin tarifi bir context'te, adedi başka context'te. Kalem ekleyen
ekran iki context'e yazar, kalem gösteren ekran gateway çağırır
([ADR-0016](0016-veritabani.md) başka şemaya `SELECT` yasağı). Karşılığında
kazanılan bir şey yok — iki tarafın da dili aynı, verisi bizim, kuralı bizim.

### Kaleme "ürün / ham madde" tip alanı

Bedeli: ayrım sektöre göre değişiyor ve zamanla dönüyor. Aynı kayıt iki tip
arasında geçerse geçmiş bozulur. Satılabilirlik zaten ilandan türüyor, tipten
değil.

### İki stok birimi (hem kilo hem metre)

Bedeli: iki bakiye. Biri ölçülüyor, biri orandan hesaplanıyor; oran sabit
olmadığı için (bobinin kalınlığı değişiyor) hesaplanan bakiye zamanla yalan
söyler. Diğer ölçü özellik olarak duruyor, bakiye olarak durmuyor.

### `Üretim` şimdiden ayrı context

Bedeli: üretimin her adımı Katalog'a yazmak zorunda kalır — gateway
([ADR-0012](0012-gateway.md)) ya da olay ([ADR-0013](0013-event-bus.md)). Bugün
hatırlanacak bir ara durum yok; sınırın koruyacağı bir şey yok, bedeli var.

## Sonuçlar

**İyi yönü**

- Bir kalem tek kayıt, tek şema, tek ekran.
- Yeni sektör yeni kayıt tipi gerektirmiyor. Kumaş metreyle, granül kiloyla,
  parfüm fısla tutuluyor; değişen şey birim ve özellik adları, yapı değil.
- "Bir bobinden kaç poşet çıkar" sonradan hesaplanan bir analiz sorusuna
  dönüşüyor; girilmesi gereken bir sayı olmaktan çıkıyor.
- Makine parçası, numune, sarf malzemesi için ayrı kavram açmak gerekmiyor;
  tür ve ilan yokluğu ikisini de anlatıyor.

**Bedeli**

- `Katalog` geniş bir context: kalem, özellik, bileşen satırı, hareket ve üretim
  kaydı aynı sınırın içinde.
- Üretim ciddileşirse ayırma işi ileriye kalıyor. Dört dikiş bunun sigortası ama
  bedelsiz değil.
- Dört ADR'nin birer maddesi düşüyor: [ADR-0002](0002-moduler-monolit.md)
  (context sayısı), [ADR-0016](0016-veritabani.md) (`inventory` şeması),
  [ADR-0020](0020-urun-ve-ilan-gecmisi.md) (`catalog.product_history` adı),
  [ADR-0037](0037-kod-ve-belge-dili.md) (terim tablosu).

**Koda bırakılan**

- **Varyant.** `varyant` / `Variant` sözlükte duruyor ama kalem modeliyle
  ilişkisi karara bağlanmadı: aynı kalemin varyantı mı, ayrı stok kodlu ayrı
  kalem mi. İki kullanım da işte geçiyor. Katalog modülü yazılırken karara
  bağlanacak.
- Kesirli miktarın ölçeği. Eski şema `numeric(14,3)` kullanıyor; yeterli olup
  olmadığı doğrulanacak.
- Bileşen çevriminin (bir kalemin kendini dolaylı içermesi) nerede sınanacağı:
  domain mı, veritabanı mı.
- Hareketin sebep alanının sabit liste mi açık liste mi olacağı.
