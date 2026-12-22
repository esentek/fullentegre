# 03 · Sınırlandırılmış bağlamlar

> Son güncelleme: 6 Aralık 2026

Bu belge FullEntegre'nin bounded context'lerini belirler. Sınırlar, `01-event-storming/` altındaki
dokuz akış dosyası ile zaman çizgisinden türetildi; ayrımların altında hangi olay grubuna, hangi
aktöre ve hangi sayıya dayandıkları yazılı.

Bir önceki belge, [subdomain sınıflandırması](../02-subdomain-siniflandirma/02-subdomain-siniflandirma.md),
işin hangi alanlara ayrıldığını ve hangilerinin ayırt edici olduğunu söylüyordu. Burada sorulan
soru değişiyor: **sınır nereden geçsin.**

---

## 1 · Soru neden değişiyor

| | Subdomain | Bounded context |
|---|---|---|
| Hangi uzay | problem | çözüm |
| Nasıl bulunur | keşfedilir | tasarlanır |
| Ölçüt | tutarlı bir iş faaliyeti | modelin ve dilin tutarlılığı |
| Kim karar verir | işin kendisi | biz |

Subdomain'leri belirlerken dil bulgusu yalnızca bir ipucuydu. Burada ölçütün kendisi oluyor:
**bir kelimenin anlamının değiştiği yer, iki context arasındaki sınırın geçtiği yerdir.**

Context aynı zamanda veri sahipliği birimidir. Her context kendi verisine sahiptir; başka bir
context'in tablosunu okumaz, onun domain nesnelerini içine almaz. Aralarındaki geçiş çeviri ya
da sözleşmeyle olur.

> [!NOTE]
> Bounded context mikroservis demek değildir. FullEntegre tek uygulama olarak, context'leri
> birbirinden yalıtılmış modüller hâlinde başlayacak. Sınır doğru çizildiyse bir modülü ileride
> ayırmak kolay olur; yanlış çizildiyse mikroservise bölmek yalnızca hatayı pahalılaştırır.

---

## 2 · Beş kriter

Bounded context, tek bir domain modelinin ve o modelin dilinin geçerli olduğu sınırdır. Sınırın
içinde her terim tek anlama gelir: `ürün` dendiğinde herkesin aklına aynı şey gelir, `iptal` tek
bir işi anlatır. Sınırın dışında aynı kelime pekâlâ başka bir şey anlatıyor olabilir ve bu bir
hata değildir — sınırın varlık sebebi tam olarak budur.

Teknik tarafta context bir sahiplik birimidir. Kendi verisinin sahibidir; başka bir context'in
tablosunu okumaz, onun nesnelerini içine almaz. İki context arasındaki geçiş çeviriyle ya da
tanımlı bir sözleşmeyle olur. Kodda bu, birbirinden yalıtılmış bir modül olarak görünür.

Peki önünde bir iş akışı — olup bitmiş olayların listesi — olan biri bu sınırı nasıl bulur?
Olaylara tek tek bakarak bulmaz. İşin karakterinin değiştiği yerleri arar. Dört şey o karakteri
değiştirir.

**Dil.** Aynı kelime akışın bir yerinde bir şeyi, başka bir yerinde başka bir şeyi anlatmaya
başlıyorsa, o iki yer tek modelde durmuyordur. `ürün` bunun örneği. Katalog tarafında ürün, ne
sattığımızın tarifidir: adı, açıklaması, görseli ve barkodu olan tek bir kayıt; onaya girmez,
statüsü olmaz, sahibi biziz. Pazaryeri tarafında ürün ise o tarifin belirli bir pazaryerinde
satışa açılmış hâlidir: onaya giriyor, reddedilebiliyor, pasife düşüyor ve her pazaryerinde ayrı
yaşıyor.

**Sorumluluğun el değiştirmesi.** Olayları o ana kadar biz doğuruyorsak ve bir noktadan sonra
karşı taraf doğurmaya başlıyorsa, akış orada elimizden çıkıyordur. Ürünü biz oluşturuyoruz,
bilgilerini biz giriyoruz, pazaryerine biz gönderiyoruz; ama o andan sonra onaylanması, revize
istenmesi ve pasife alınması olaylarını pazaryeri doğuruyor.

**Verinin sahibi.** Her olay bir yere yazılır ve o kaydı kimin tuttuğu, kimin
değiştirebildiği değişiyorsa model de değişmiştir. Kataloğa girdiğimiz ad ve görsel bizim
kaydımızda durur, istediğimizde değiştiririz; aynı ürünün pazaryerindeki statüsü ise
pazaryerinin kaydında durur ve biz oraya yazamayız.

**Kuralın sahibi.** Bir yerde kuralı biz koyuyorsak, başka bir yerde kuralı dışarıdan biri
koyuyorsa, o iki yerin iş mantığı aynı sınırda yaşayamaz. Ürüne hangi görselin ve açıklamanın
konacağına biz karar veriyoruz; o ürünün satışa açılıp açılmayacağına pazaryeri karar veriyor.

Bu dördü sınır arar. Ama yalnızca bunlarla çalışmak sistemi gereksiz yere parçalar, çünkü her
fark bir sınır gerekçesi gibi görünmeye başlar. Beşinci kriter dengeyi kurar: **birlikte
değişme.** İki parça her zaman aynı anda değişiyorsa, aralarına konan sınır kazandırdığından
fazlasını götürür — onlar tek context'tir. Bir ürünün reçetesi değiştiğinde bileşenlerinin
stoğu ve o üründen kaç tane hazırlanabileceği aynı anda değişiyor.

| Kriter | Sorusu | Yönü |
|---|---|---|
| **Dil ve anlam farkı** | Aynı kelime iki yerde iki ayrı şey mi anlatıyor | böler |
| **Sorumluluğun el değiştirmesi** | Olayları kim doğuruyor, nerede el değiştiriyor | böler |
| **Veri sahipliği** | Kaydı kim tutuyor, kim değiştirebiliyor | böler |
| **İş kuralı farkı** | Kuralı kim koyuyor, aynı kural her yerde mi geçerli | böler |
| **Birlikte değişme** | İki parça hep aynı anda mı değişiyor | birleştirir |

Bizim elimizde bu kriterlerin uygulanacağı malzeme hazır: iş akışlarından çıkarılmış olaylar, bu
olayların tek zaman çizgisine dizilmiş hâli ve işin ayrıldığı subdomain'ler.

İş akışlarındaki olaylar tek bir zaman çizgisine dizilirken kendiliğinden gruplara ayrıldı:
ürünün var olması, siparişin doğması, paketin hazırlanması, gönderinin çıkması gibi. **Ama bu
gruplar bounded context değildir.** Grup yalnızca işin hangi evrede olduğunu gösteriyor; context
ise modelin ve dilin nerede tutarlı kaldığını gösterir. Gruplar sınırın kendisi değil, sınırın
sınanacağı malzemedir.

Zaman çizgisinde **305 olay** var ve hepsi şu 23 grubun altında duruyor:

| # | Grup | Olay |
|---|---|---|
| | **Ürün çizgisi** | **100** |
| 1 | Ürün var oluyor | 33 |
| 2 | Dropshipping'de ürün var olmuyor, haberi geliyor | 7 |
| 3 | Ürün satış kanallarında listeleniyor | 29 |
| 4 | Ürün pazaryerinde yaşıyor | 31 |
| | **Sipariş çizgisi** | **178** |
| 5 | Sipariş doğuyor | 12 |
| 6 | Sipariş görülüyor — pazaryeri | 11 |
| 7 | Hazırlık kararı ve paketin şekillenmesi — pazaryeri | 12 |
| 8 | Fiziksel hazırlık | 7 |
| 9 | Müşteri tanınmaya çalışılıyor | 10 |
| 10 | Hazırlanmış paketin bozulması | 8 |
| 11 | Web sitesi siparişi görülüyor | 5 |
| 12 | Web sitesi gönderisi hazırlanıyor — kargo servisi üzerinden | 19 |
| 13 | Gönderi çıkıyor | 14 |
| 14 | Dropshipping'de hazırlık dışarıda | 9 |
| 15 | Paneline erişemediğimiz satıcıların siparişi | 6 |
| 16 | Toptan siparişi | 20 |
| 17 | Perakende satışı | 7 |
| 18 | Fatura | 4 |
| 19 | Sapmalar — iptal, iade, kayıp, ceza | 33 |
| 20 | Sipariş çizgisinin ortak kapanışı | 1 |
| | **Kesişmeler** | **27** |
| 21 | Stok | 11 |
| 22 | İş ortakları | 9 |
| 23 | Çizgi dışında kalan: sarf ve hediye | 7 |

---

## 3 · Kriterlerin uygulanması

Elimizde 305 olay, bunların dağıldığı 23 grup ve grupların kendi içinde ayrıldığı dallar var.
Peki beş kriter bu olaylara nasıl uygulanacak?

Olayları tek tek geçirmiyoruz. Zaman çizgisi kurulurken olaylar zaten evrelere ayrıldı, evreler
de kendi içinde dallandı. Bu iki seviye bize iki tarak veriyor: kriterleri önce grup
başlıklarına soruyoruz, kaba ayrımı oradan çıkarıyoruz. Sınırın tam yeri grup seviyesinde
görünmüyorsa bir alt seviyeye, dallara iniyoruz. Çoğu sınır için grup yetiyor.

Üç örnek.

### 3.1 · Katalog ile Listeleme nasıl ayrıldı

23 grup başlığına baktığımızda `ürün` kelimesi dört grupta birden geçiyor. Biri dropshipping'i
anlatıyor ve ürün orada firmada hiç var olmuyor, o yüzden onu `Stoksuz tedarik` tarafına
bıraktık. Kalan üçü şunlar:

`Ürün var oluyor` (33 olay) — ürün fiziksel olarak ortaya çıkıyor. Üç yoldan biriyle: hazır
alınıp satılıyor, bileşenlerden birleştiriliyor ya da yarı mamulden üretiliyor. Sonunda rafa
giriyor ve stoklanıyor.

`Ürün satış kanallarında listeleniyor` (29 olay) — ürünün adı, açıklaması, görseli, barkodu,
kategorisi ve özellikleri panellere giriliyor, sonra pazaryerine gönderiliyor.

`Ürün pazaryerinde yaşıyor` (31 olay) — ürün artık pazaryerinin elinde: onaylanıyor, revize
isteniyor, satışa kapanıyor, pasife düşüyor, arşivleniyor.

Birincisi fiziksel varlık: dükkana giren şeyin kendisi. Kalan ikisi ise ürünün kanallarda var
olup yaşaması — ikisi tek şeyin iki evresi, ayrı context değil. Bu ikisinin karşısına ürünün
kanaldan bağımsız tarifi çıkıyor; tarif ile fiziksel varlık aynı sınırda duruyor ([3.3](#33--üretim-ve-stok-nasıl-katalogun-içine-girdi)).

> [!NOTE]
> İlk denememde `Ürün satış kanallarında listeleniyor` ile `Ürün pazaryerinde yaşıyor`
> gruplarını birbirinden ayırıp `Katalog` ve `İlan` diye iki context çıkarmıştım. Domain
> expert düzeltti: ikisi de kanal tarafı, aralarından sınır geçmiyor. Asıl ayrım şurada —
> pazaryeri için kanal tek tanedir, kendisidir; o yüzden onların modelinde ürün ile ilan
> ayrılmak zorunda değil. Biz entegratörüz, bizde aynı ürün dört pazaryerinde, sitede, dükkanda
> ve toptanda birden yaşıyor. "Bu ürün satışta mı?" sorusu kanal söylenmeden cevaplanamıyor.
> Ayrım bizim için tercih değil, zorunluluk.

| Kriter | Cevap |
|---|---|
| Dil | `ürün` bir yanda kanaldan bağımsız tarif, öbür yanda statüsü olan kanal kaydı |
| Sorumluluk | tarifi biz yazıyoruz; pazaryerine gönderildikten sonra 16 olayı pazaryeri doğuruyor |
| Verinin sahibi | tarif bizim kaydımızda, statü kanalın kaydında — oraya yazamıyoruz |
| İş kuralı | içeriği biz belirliyoruz; onay rejimi her pazaryerinde farklı, bir pazaryerinde hiç görünmüyor |
| Birlikte değişme | yok — tarifi güncellemek ilanı kendiliğinden güncellemiyor, yeniden gönderim gerekiyor |

Sonuç: iki ayrı context — **Katalog** ve **Listeleme**.

### 3.2 · Sipariş niçin bölünmedi

Burada tersi oldu. Sipariş çizgisinde on altı grup var ve ilk bakışta her kanal kendi
context'ini istiyor gibi görünüyor: pazaryeri siparişi, site siparişi, toptan, perakende,
dropshipping. Kriterleri sorduğumuzda öyle çıkmadı.

| Kriter | Cevap |
|---|---|
| Dil | `sipariş` dört kanalda da aynı şey: müşterinin verdiği taahhüt |
| Sorumluluk | her kanalda aynı desen — siparişi dışarısı doğuruyor, biz görüyoruz |
| Verinin sahibi | sipariş kaydı kanalda, hazırlık kaydı bizde; bu da her kanalda aynı |
| İş kuralı | termin ve ceza pazaryerine göre değişiyor, ama bu kanal varyasyonu, ayrı model değil |
| Birlikte değişme | hazırlık kararı, fiziksel hazırlık ve paketin bozulması hep birlikte hareket ediyor |

Hiçbir kriter bölmeyi gerektirmiyor, beşincisi birleştirmeyi gerektiriyor. Sonuç: tek context —
**Sipariş**. Kanal farkı sınır değil, aynı sınırın içindeki varyasyon.


### 3.3 · Üretim ve Stok nasıl Katalog'un içine girdi

Subdomain listesinde `Üretim` ve `Stok` ayrı alanlardı. Context tarafında ikisi de ayrı
kalmadı; birleşme iki adımda oldu.

**Birinci adım: Üretim, Stok'un içine girdi.**

İlgili gruplar `Ürün var oluyor` (33 olay) ve `Stok` (11 olay). Birincisinde ürün üç yoldan
biriyle ortaya çıkıyor: hazır alınıyor, bileşenlerden birleştiriliyor ya da yarı mamulden
üretiliyor. İkincisinde rafın kendisi var: sayım, giriş, çıkış, fire, kritik stok.

Burada beşinci kriter devreye giriyor, çünkü **üretim adımlarının her biri aynı anda bir stok
hareketi.** Bileşen alınıyor — stok girişi. Bileşen ürüne giriyor — stok çıkışı. Yarı mamul
fasona gidiyor — stok çıkışı. Fasonda fire oluyor — stok kaybı. İşlenmiş ürün dönüyor — stok
girişi. `Ürün var oluyor` grubundaki 33 olayın 15'i doğrudan bu hareketleri anlatıyor ve
olayların kendi adları da bunu söylüyor: `Bileşenlerin stok girişi hiçbir yere yazılmadı`,
`Yarı mamulün stok çıkışı hiçbir yere yazılmadı`, `Ürünün stok girişi hiçbir yere yazılmadı`.

Yani `Üretim` ayrı bir context olsaydı, her adımda `Stok`a yazmak zorunda kalırdı. İki parçanın
sürekli birlikte veri değiştirmesi, aralarına konan sınırın kazandırdığından fazlasını
götürdüğünü gösterir.

| Kriter | Cevap |
|---|---|
| Dil | `stok` üç dalda da, `Stok` grubunda da aynı şey: o şeyden kaç tane var |
| Sorumluluk | 44 olayın neredeyse tamamı bizim; dışarı yalnızca fason ve mal alımında çıkıyor |
| Verinin sahibi | raf, adet, reçete, fire — hepsi bizim kaydımızda |
| İş kuralı | reçeteden adet çıkarmak da, fire düşmek de bizim kuralımız |
| Birlikte değişme | **evet** — üretimin her adımı bir stok hareketi; 33 olayın 15'i bunu anlatıyor |

**İkinci adım: Stok, Katalog'un içine girdi.**

Geriye `Katalog` ile `Stok` arasındaki sınır kalıyordu ve o sınır şuraya düşüyordu: bir şeyin
bütün tarifi — adı, kodu, birimi, reçetesi — `Katalog`'da, ama o şeyden kaç tane olduğu
`Stok`'ta. Tek kaydın iki sahibi oluyor.

| Kriter | Cevap |
|---|---|
| Dil | aynı — sayılan şey, tarif edilen şeyin ta kendisi |
| Sorumluluk | ikisi de bizim; dışarı yalnız mal alımında ve fasonda çıkıyor |
| Verinin sahibi | ikisi de bizim kaydımızda |
| İş kuralı | ikisinde de kuralı biz koyuyoruz |
| Birlikte değişme | **evet** — kalem açılınca stoğu doğuyor, reçete değişince tüketimi değişiyor |

Yine dört kriter bölmeyi gerektirmiyor, beşincisi birleştirmeyi gerektiriyor. Sonuç: tek
context — **Katalog**. Dükkana giren her şey orada tek tipte bir **kalem** kaydıdır; "ham madde
mi mamul mü" ayrımı modelde yok, çünkü ayrım sektöre göre değişiyor ve zamanla dönüyor. Bir
şeyin satılık olması kaleminden değil, bir kanalda ilan açılmasından doğuyor — ilan
`Listeleme`'nin işi.

Modelin tamamı
[ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) içinde: kalem, tür, birim,
özellik, bileşen satırı, hareket.

`Üretim` ve `Stok` problem uzayında gerçekten ayrı alanlar — firma bileşen birleştiriyor, fasona
iş veriyor, fire yaşıyor. Ama çözüm uzayında aynı modelin içinde yaşıyorlar. `Üretim`in ileride
kendi sınırını isteyeceği eşik de aynı ADR'de yazılı: **yazılımın hatırlaması gereken bir ara
durum doğduğu gün.** Fason bugün dünyada bir süreç, kayıtta bir an; "şu anda işçide kaç bobin
var?" sorusu cevaplanmak zorunda kaldığı gün o an bir duruma dönüşüyor.

### Geri kalanlar

Aynı soruyu 23 grubun tamamına sorduk. Çoğunda cevap kısa çıktı, çünkü sahiplik devri ya apaçık
ya da hiç yoktu: tedarikçinin XML'i tamamen tedarikçinin, fatura tamamen fatura
entegrasyonunun, kargo tarafı tamamen kargo servisinin. Sonuçta dokuz sınır kaldı.

---

## 4 · Belirlenen bounded context'ler

| # | Context | İngilizce | Verisinin sahibi |
|---|---|---|---|
| 1 | Hesap bağlantıları | `Sales Platform Accounts` | biz |
| 2 | Katalog | `Catalog` | biz |
| 3 | Listeleme | `Listing` | pazaryeri; sitede biz |
| 4 | Sipariş | `Order Management` | biz; siparişi kanal doğuruyor |
| 5 | Kargo | `Shipping` | kargo servisi ve kargo firması |
| 6 | Stoksuz tedarik | `Dropshipping` | tedarikçi |
| 7 | İş ortakları | `Business Partners` | biz ve fatura entegrasyonu; firma kendisi de bir iş ortağıdır (`Owner` rolü) |
| 8 | Faturalandırma | `Invoicing` | fatura entegrasyonu |
| 9 | Kimlik | `Identity & Access` | biz |

`Katalog` üç subdomain'i birden taşıyor: `Katalog yönetimi`, `Stok` ve `Üretim`
([ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md)).

---

## 5 · Subdomain ile karşılaştırma

```mermaid
flowchart LR
  subgraph sd["subdomain"]
    S1["Pazaryeri ve site bağlantıları"]
    S2["Sipariş yönetimi"]
    S3["Katalog yönetimi"]
    S4["Stok"]
    S5["Üretim"]
    S6["Stoksuz tedarik"]
    S7["İş ortakları"]
    S8["Kargo"]
    S9["Faturalandırma"]
    S10["Kimlik ve erişim"]
  end
  subgraph bc["bounded context"]
    C1(("Hesap<br/>bağlantıları"))
    C2(("Sipariş"))
    C3(("Katalog"))
    C4(("Listeleme"))
    C5(("Stoksuz<br/>tedarik"))
    C6(("İş ortakları"))
    C7(("Kargo"))
    C8(("Faturalandırma"))
    C9(("Kimlik"))
  end
  S1 --> C1
  S2 --> C2
  S3 --> C3
  S3 --> C4
  S4 --> C3
  S5 --> C3
  S6 --> C5
  S7 --> C6
  S8 --> C7
  S9 --> C8
  S10 --> C9
```

Yedi subdomain context'ine birebir oturdu. `Katalog yönetimi` ikiye bölündü; bölünen
parçalardan biri `Stok` ve `Üretim` ile aynı context'te birleşti.

| Sapma | Yön | Gerekçe |
|---|---|---|
| Katalog yönetimi → Katalog + Listeleme | bölme | Beş kriterin beşi aynı yeri gösterdi |
| Katalog yönetimi + Stok + Üretim → Katalog | birleşme | Birlikte değişme kriteri iki adımda: üretimin her adımı bir stok hareketi, stok da kalemin kendi bilgisi |

Klasik anlatımlarda her subdomain'in bir bounded context'e eşlendiği görülür; biz de masaya
öyle başladık. Ama kriterleri kendi olaylarımıza sorunca iki yerde bu eşleşme bozuldu:
`Katalog yönetimi` tek bir modelde duramayacak kadar ayrıştığı için ikiye bölündü; `Üretim` ve
`Stok` ise kendi başına bir sınır taşıyamayacak kadar kalemin kendisine bağlı oldukları için
`Katalog`un içinde kaldı.

Bir alanın problem uzayında ayrı olması, çözüm uzayında ayrı bir sınır gerektirdiği anlamına
gelmiyor. Gerekçesi [3.3](#33--üretim-ve-stok-nasıl-katalogun-içine-girdi)'te, modelin tamamı
[ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md)'de.

## 6 · Ertelenen üç tartışma

[`02-subdomain-siniflandirma/`](../02-subdomain-siniflandirma/02-subdomain-siniflandirma.md)
adımı üç tartışmayı bilerek bu adıma bırakmıştı. İkisi yukarıda kapandı, biri açık kaldı.

| Tartışma | Durum | Nerede |
|---|---|---|
| Katalog pazaryeri ile site arasında bölünür mü | Kapandı — bölündü, ama o eksende değil | 3.1 |
| `Sipariş yönetimi` üç işi taşıdığı için bölünür mü | Kapandı — bölünmedi | 3.2 |
| İadenin kanal başına ayrışan para yolları | **Açık** | — |

### Açık kalan: iade parası

İade edilen para üç ayrı yoldan dönüyor ve her yolda başka bir aktör ödüyor.

| Kanal | Parayı kim iade ediyor | Biz ne görüyoruz |
|---|---|---|
| Pazaryeri | pazaryeri | yalnızca panelde iade kaydı |
| Site | biz, bankanın sanal POS'u üzerinden | işlemin tamamı |
| Dropshipping | biz; bedeli tedarikçi karşılar, kısmen karşılar ya da hiç karşılamaz | işlemin tamamı ve tedarikçiyle pazarlık |

Burada iki kriter ayrı bir sınırı işaret ediyor olabilir: para hareketinin sorumlusu kanala göre
değişiyor ve kaydın sahibi de öyle. Ama karar vermeye yetecek malzeme yok — dökümde iade tarafı
en sığ kalan yer; üç akışın iade bölümlerinde toplam yirmi olay var ve hepsinin sıklığı `nadiren`.

Şimdilik iade olayları `Sipariş` içinde duruyor. İade akışı ayrıntılı dökülünce beş kriter bu
olaylara yeniden sorulacak; bir sınır çıkarsa adı muhtemelen `İade` değil, para hareketini
anlatan bir şey olur.

## Sonraki adım

Sınırlar belli oldu; sırada aralarındaki ilişki var.
[`04-context-map/`](../04-context-map/04-context-map.md) şu soruları cevaplar: hangi context
hangisine ne veriyor, bu ilişki hangi tipte (`Customer–Supplier`, `Conformist`, `Anti-Corruption
Layer`), ve pazaryeri, kargo servisi, fatura entegrasyonu gibi dış sistemler haritanın neresinde
duruyor.

Bir ayrım şimdiden belli: bu dokuz context'in hepsi bizim; pazaryeri, kargo ve fatura tarafı
sınırın dışında kalan, modelini bizim belirlemediğimiz sistemler. Haritanın asıl işi o temas
yüzeyini çizmek.
