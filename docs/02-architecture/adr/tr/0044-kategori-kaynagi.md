# ADR-0044 — Kategori kaynağı ve kategori servisi

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-12
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** iş gereksinimi
- **Değişen maddeler:** 2, 3 ve 4 →
  [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md). Pazaryeri kategori
  ağacı ayrı bir modül ve ayrı bir şema olmaktan çıkıp Katalog'un içine
  girdi; tek `CategorySource` port'unun yerini üç depo port'u aldı.
  **4. maddenin "servis bir bounded context değildir" kısmı
  yürürlüktedir** — dokuz context listesi değişmedi. 1, 5, 6, 7, 8 ve 9.
  maddeler olduğu gibi yürürlüktedir: kaynağın seçilebilir olması, ağacın
  tek parça taşınmaması, ürünün yalnız uç kategoriye bağlanması, eşleşmenin
  yüklenen veri olması, ürünün iki kategori bağı taşıması ve kaynak
  ulaşılamazken ürünün kategorisiz bırakılmaması.
- **İlgili:** [ADR-0043](0043-urun-kaydi.md), [ADR-0004](0004-modul-siniri.md), [ADR-0006](0006-port-yerlesimi.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md), [ADR-0036](0036-guvenlik-tabani.md)

## Bağlam

[ADR-0043](0043-urun-kaydi.md) ürün kategorisini kurulumun kendi kurduğu bir
ağaç olarak tanımladı ve o ağacın "ileride pazaryeri kategorisine eşlenecek"
olduğunu yazdı. Ekran yazıldıktan sonra iki sorun göründü.

**Birincisi: ağacın neye göre kurulacağının cevabı yok.** Kullanıcı "Bebek
Bakım" mı yazsın, "Bebek Ürünleri" mi — verdiği cevabın hiçbir yerde karşılığı
olmuyor. Kendi ağacını kuran kullanıcı aslında boş bir soruya cevap veriyor.

**İkincisi: eşleme her kurulumda tekrar yapılıyor.** Pazaryerleri ilanı ancak
uç kategoriyle açıyor. Dört pazaryerli bir satıcı her üründe önce kendi
kategorisini, sonra Trendyol'unkini, sonra Hepsiburada'nınkini, sonra
N11'inkini seçiyor. Beş seçim, hepsi aynı şeyi söylüyor.

Kategori ağacı oluşturmak çözülmüş bir iş: pazaryerlerinin ağaçları birbirine
benziyor çünkü hepsi aynı ticareti sınıflıyor. O hâlde kullanıcıya sorulacak
tek soru var — **bu ürün hangi uç kategoride?** Gerisi eşlemedir ve eşleme bir
kere yapılırsa her kurulumda tekrar yapılmaz.

Kısıtlar seçeneği daraltıyor:

- Kategori ağacı on binlerce satır; tek istekte taşınamaz.
- Katalog pazaryerine doğrudan istek atamaz; onun sorusu "bu ürün hangi
  kategoride", "Trendyol'un ağacı nasıl geliyor" değil.
- Eşleşme verisi bir kere üretilip çok kurulumda kullanılacak; her kurulumda
  yeniden üretilmesi hem pahalı hem sonucu belirsiz.

## Karar

### 1 · Kategorinin kaynağı seçilebilir

Kurulum kategoriyi iki kaynaktan birinden alır ve aynı anda yalnız biri
açıktır:

- **Akıllı kategori servisi** — ağaç pazaryerinden gelir, diğer pazaryerlerinin
  kategorileri otomatik eşlenir, ağaç düzenlenemez.
- **Sistem kategorisi** — kurulum kendi ağacını kurar; [ADR-0043](0043-urun-kaydi.md)
  madde 4'ün tarif ettiği davranış.

Kullanıcı ürün eklerken **tek** kategori seçer. İkilik ekranda değil, kaynağın
hangisi olduğu ayarındadır.

### 2 · Katalog kategoriyi yalnız bir outbound port üzerinden sorar

Katalog pazaryerine dokunmaz. Kategori ağacı, arama ve eşleşme soruları
`application/` içinde tanımlı tek bir porta gider
([ADR-0006](0006-port-yerlesimi.md)). Portun karşılayıcısı
`infrastructure/` içinde durur.

Kategorinin nereden geldiği Katalog'un use case'lerini değiştirmez.

### 3 · Portun iki karşılayıcısı olur

- **Yerel karşılayıcı** — kategori servisini aynı ikili içinde çağırır.
- **Uzak karşılayıcı** — uzak bir sunucudaki aynı servise HTTP isteği atar.

Hangisinin kurulacağı yapılandırmadan okunur ve `main.go` ile `module.go`
içinde belirlenir. Katalog'un kodu ikisinde de aynıdır.

### 4 · Kategori servisi kendi şemasında, kendi modül ağacında durur

Servis `modules/category/` altında kendi ağacını kurar
([ADR-0004](0004-modul-siniri.md)) ve kendi şemasını kullanır: `category.*`
([ADR-0016](0016-veritabani.md)).

**Servis bir bounded context değildir.** Dokuz context listesi
([ADR-0041](0041-katalog-kalem-modeli.md)) değişmez. Servis bir iş alanını
değil, bir **veri kaynağını** temsil eder: pazaryeri kategori ağacı, ağaçlar
arası eşleşme ve ağaçtaki değişikliklerin defteri. Kendi iş kuralı,
kendi kullanıcısı ve kendi uzmanı yoktur.

Ayrı şemada durmasının sebebi taşınabilirlik: servisi başka bir sunucuya almak
gerektiğinde taşınacak tablolar bellidir.

### 5 · Ağaç hiçbir zaman tek parça taşınmaz

Ekran yalnız bulunduğu seviyeyi ister; alt kategoriye inmek yeni bir istektir.
Arama kurulumda değil serviste yapılır ve sonuçlar tam yoluyla döner.

### 6 · Ürün yalnız uç kategoriye bağlanır

Altında başka kategori bulunan bir kategori ürüne verilmez. Pazaryerleri ilanı
uç kategoriyle açıyor; üst kategori seçtirmek, ilan anında geçersiz olacak bir
seçimi kaydetmek demek.

Pazaryeri eşleşmesi de yalnız uç kategoride gösterilir. "Aksesuar"ın
Hepsiburada karşılığı diye bir şey yoktur; "Abiye Çanta"nın vardır.

### 7 · Eşleşme verisi serviste üretilmez, yüklenir

Servis çalışırken eşleşme hesaplamaz. Eşleşme hazır bir veri kümesi olarak
yüklenir ve yükleme tekrarlanabilir: aynı veri ikinci kez yüklendiğinde kayıt
çoğalmaz, değişen eşleşmeler güncellenir.

### 8 · Ürün iki kategori bağı taşır, biri aktiftir

Üründe sistem kategorisi ve akıllı kategori ayrı alanlarda durur. Aktif kaynak
hangisinin sorulduğunu ve gösterildiğini belirler; diğerini silmez.

Mod değiştirmek geri alınabilir bir iştir.

### 9 · Kaynağa ulaşılamazsa ürün kategorisiz bırakılmaz

Kaynak cevap vermiyorsa boş liste gösterilmez. Ekran sorunun kaynakta olduğunu
yazar ve ürün kaydı reddedilir.

## Neden diğerleri değil

### Kullanıcının kendi ağacını kurmaya devam etmesi

Bugünkü davranış. Elenmedi — **sistem kategorisi modu olarak duruyor.** Tek
kaynak olarak bırakılmadı çünkü ağacın neye göre kurulacağının cevabı yok ve
eşleme işi her kurulumda elle tekrarlanıyor.

### Kendi ağacımızı kurup pazaryeri ağacına eşlemek

[ADR-0043](0043-urun-kaydi.md)'ün öngördüğü yol: kullanıcı kendi ağacını
kurar, biz onu pazaryeri ağacına eşleriz. Elendi çünkü eşleme **her kurulumda
ayrı** yapılırdı: kullanıcının kendi uydurduğu dalın pazaryerinde karşılığını
bulmak, her kurulum için yeniden çözülecek bir problem olurdu. Pazaryeri
ağacını doğrudan kullanmak o problemi ortadan kaldırıyor.

### Her kurulumda yapay zekâya eşleme yaptırmak

Kullanıcı kategoriyi seçince diğer pazaryerlerinin karşılığını o anda bir
modele sormak. Elendi çünkü maliyet kurulum ve ürün başına çarpılıyor, cevabın
doğruluğu her seferinde belirsiz ve aynı soru binlerce kez sorulmuş oluyor.
Eşlemeyi bir kere üretip veri olarak dağıtmak hem ucuz hem tekrarlanabilir.

### Ağacı her kuruluma kopyalamak

Gecelik senkronla ağacın tamamını kuruluma indirmek. Aramayı yerelleştirir ve
kaynak kapalıyken çalışmaya devam ederdi. Elendi çünkü her kurulumda on
binlerce satır kopya, her kurulumda ayrı tazelik sorunu ve eşleşme tablosunun
da kopyalanması demek. Kaynağı tek yerde tutmak kopyayı senkronda tutmaktan
basit.

### Kategori servisini onuncu context yapmak

Servisin kendi tabloları, kendi dış çekicisi ve kendi zamanlanmış işi var;
context'e benziyor. Elendi çünkü context bir **iş alanını** sınırlar, veri
kaynağını değil. Kategori servisinin iş kuralı yok: ağacı olduğu gibi tutuyor,
eşlemeyi olduğu gibi veriyor. Onuncu context sayılsa
[ADR-0002](0002-moduler-monolit.md)'nin context listesi, context haritası ve
sözlük bir iş alanı olmayan bir şeyi iş alanı diye anlatırdı.

### Servisi Katalog'un içine, `catalog` şemasına koymak

Bir migration klasörü ve bir `module.go` kazandırırdı. Elendi çünkü "aynı kod
başka sunucuda çalışır" cümlesinin veri tarafında karşılığı kalmazdı: servisi
ayırmak tablo taşımak anlamına gelirdi.

### Kategori çekimini sipariş modülündeki pazaryeri karşılayıcısına eklemek

`modules/order/internal/infrastructure/marketplace/trendyol.go` zaten Trendyol
konuşuyor. Elendi çünkü iki modülü birbirine bağlardı — karşılayıcılar
birbirini import etmiyor — ve o karşılayıcı satıcı kimlik bilgileriyle
çalışıyor. Kategori ağacı satıcıdan bağımsız. Ortak olan yalnız
`pkg/httpclient`.

### Ürüne tek kategori alanı koyup mod değişiminde dönüştürmek

Bir kolon az olurdu. Elendi çünkü dönüşüm kayıplı: iki ağacın karşılığı birebir
değil ve yanlış eşlenen bir kategori sessizce oturur. İki alan, mod değişimini
geri alınabilir yapıyor.

## Sonuçlar

**İyi yönü**

- Kullanıcıya cevabı olmayan bir soru sorulmuyor: ağacı kurmuyor, uç kategori
  seçiyor.
- Eşleme bir kere üretiliyor, her kurulumda tekrarlanmıyor.
- Katalog'un kodu kategorinin nereden geldiğini bilmiyor; yerelden uzağa geçiş
  tek dosyayı değiştiriyor.
- Servis kendi şemasında; başka sunucuya taşımak veri tarafında hazır.
- Ağaç tek parça taşınmıyor; on binlerce satır hiçbir zaman tek istekte
  gitmiyor.

**Bedeli**

- Akıllı modda kaynak kapalıyken ürün eklenemiyor. Yerel çalışmada bu risk
  pratikte yok; uzak çalışmada var ve kabul ediliyor.
- Üründe iki kategori alanı duruyor. Ekranda tek alan görünüyor, ama veri
  modelinde ikilik var ve rapor yazarken hangi alanın okunacağı aktif moda
  bakıyor.
- Eşleşme verisi eskiyor. Pazaryerleri kategori ekliyor; eşleşmesi olmayan uç
  kategoriler çıkıyor. Ekran bunu işaretliyor, gizlemiyor.
- `modules/` altında context olmayan bir ağaç duruyor. Yanlış okunursa onuncu
  context sanılabilir; bu ADR'nin 4. maddesi o ayrımı yazıyor.

**Koda bırakılan**

- Senkronun sıklığı. Pazaryeri ağaçları sık değişmiyor; sıklık davranışı
  değiştirmiyor, yalnız bir ayar.
- Uzak çalışmada kurulumun kendini nasıl tanıttığı. Uzak karşılayıcı yazılırken
  karara bağlanacak; port bu bilgiyi taşımıyor.
- Uzak çalışmada seviye cevaplarının kurulum tarafında ne kadar saklanacağı.
  Yerel çalışmada gereksiz.

## ADR-0043'ten düşen madde

**Düşen**

- Madde 4'ün ikinci yarısı: ürün kategorisinin "ileride pazaryeri kategorisine
  eşlenecek" ağaç olması. → Akıllı modda ağaç **eşlenmiyor**; doğrudan
  pazaryeri ağacının kendisi oluyor. Eşleme kullanıcının ağacıyla pazaryeri
  arasında değil, pazaryerleri arasında yapılıyor.

**Yürürlükte kalan**

- Ürün Katalog'da ayrı bir kayıttır.
- Ürünün stoğu saklanmaz, bağlı kalemin defterinden okunur.
- Ürün kalemlere miktarıyla bağlanır.
- Ürün kategorisi ana kalemden (`ItemGroup`) ayrıdır ve stok taşımaz.
- Satılabilirlik kalemin bir alanından doğmaz.
- Sistem kategorisi modunda madde 4'ün tamamı, eşleme cümlesi dışında,
  olduğu gibi geçerlidir.
