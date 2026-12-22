# Akış 8 — Müşteri ve tedarikçi kaydı

İşin taraflarının bugün nerede kayıtlı olduğu: satıcılar, toptan müşteriler, son müşteriler ve
tedarikçiler.

Bu akış kısa, çünkü firmanın bu iş için kullandığı ayrı bir yer yok. Tarafların tek kaydı
fatura entegrasyonunda duruyor. Fatura entegrasyonu firmaya ait bir uygulama olmadığı için iç yapısı
burada anlatılmıyor; yalnızca dışarıdan görünen davranış yazılı.

---

## A · Müşteri tarafı

| Olay | Kim | Sıklık |
|---|---|---|
| Dropshipping hizmeti almak isteyen satıcı firmaya ulaşıp firmanın ürünlerini satmak istediğini söyledi | satıcı | nadiren |
| Dropshipping yapan satıcı fatura entegrasyonunda cari hesap olarak tanımlandı | biz | nadiren |
| Unvan, vergi numarası ve adres bilgisi girildi | biz | nadiren |
| Pazaryeri ve web sitesi müşterisi fatura entegrasyonuna kaydoldu | fatura entegrasyonu | çok sık |
| Müşteri web sitesine üye oldu | müşteri | nadiren |

Firmadan ürün alan her taraf fatura entegrasyonunda cari hesap olarak açılıyor. Bu, paneline
eriştiğimiz satıcıları da, erişemediğimiz satıcıları da, dropshipping yapanları da, toptan
alanları da kapsıyor. Hepsi için sebep aynı: fatura kesen taraf firma olduğu için tarafın
orada tanımlı olması gerekiyor.

Tanımlama elle yapılıyor; unvan, vergi numarası ve adres giriliyor.

Son müşteriler elle girilmiyor. Pazaryerlerinin ve sitenin API'leri fatura entegrasyonuna bağlı
olduğu için sipariş geldikçe müşteri bilgisi oraya düşüyor ve kaydı orada oluşuyor. Sitede
ayrıca üyelik var; müşteri üye olduğunda sitenin kendi kaydı da oluşuyor, ama o kayıtla fatura
entegrasyonundaki kayıt birbirine bağlı değil.

## B · Tedarikçi tarafı

| Olay | Kim | Sıklık |
|---|---|---|
| Firmanın ürün ve malzeme tedarik ettiği tedarikçi fatura entegrasyonunda tanımlandı | biz | nadiren |

Firma yalnızca satan taraf değil, alan taraf da. Al-sat ürünü, hammadde, bileşen, etiket,
kargo poşeti gibi her kalem bir tedarikçiden alınıyor ve o tedarikçi de aynı fatura entegrasyonunda
duruyor.

Tedarikçi kaydı iki yolla oluşuyor: bazen firma kendisi tanımlıyor, bazen tedarikçi fatura
kestiğinde kayıt kendiliğinden düşüyor.

Müşteri tarafında bu ikinci yol yok. Toptan müşteri ürün istediğinde faturayı kesen taraf firma
olduğu için kaydı firma açmak zorunda.

## C · Satıcının pazaryeri hesabı ve API'si

| Olay | Kim | Sıklık |
|---|---|---|
| Bazı satıcıların paneline erişim sağlandı | satıcı | nadiren |
| Bazı satıcılar panel bilgisini vermek istemedi | satıcı | nadiren |
| Satıcının panelinden API bilgisi alındı | biz | nadiren |

Paneline eriştiğimiz satıcıların API bilgisi satıcının kendi pazaryeri panelinin ayarlarında
duruyor. Panele erişim olduğu için ayarlara da erişiliyor. Firmanın tarafında bu bilgilerin
toplandığı bir yer yok.

Erişim her satıcıda kurulmuyor. Bazı satıcılar panel bilgisini vermek istemiyor; o satıcıların
siparişi panelden hiç görülmüyor, etiket WhatsApp'tan geliyor. Vision'daki üç erişim
seviyesinin "paneline erişemediğimiz satıcılar" seviyesi buradan doğuyor.

---

## D · Firmanın kendisi

Firma yalnızca kayıt tutan taraf değil, kendisi de bir taraftır. Firmanın unvanı, vergi
numarası, adresi ve iletişim bilgisi var — tıpkı müşteri ve tedarikçi gibi. Bu bilgiler iki
yerde kullanılıyor:

- Faturada düzenleyen taraf olarak (her faturanın bir satıcı bilgisi var)
- Firmanın kendi pazaryeri API bağlantılarının sahibi olarak

Firma bir `BusinessPartner` kaydıdır ve rolü `Owner` (sahip). Diğer taraflardan farkı: her kurulumda
yalnızca bir sahip olabilir ve bu kayıt silinemez.

---

## Hot spot'lar

1. **Tarafların tek kaydı dışarıda.** Satıcı, toptan müşteri, son müşteri ve tedarikçi — hepsi
   fatura entegrasyonunda duruyor. Firmanın kendi tarafında taraf kaydı yok. Akış 3'teki
   *siparişin tek kaydı fatura* bulgusunun aynısı, bu kez taraflar için.

2. **Roller ayrışmıyor.** Paneline eriştiğimiz satıcı, erişemediğimiz satıcı, dropshipping
   yapan ve toptan alan aynı kayıt türünde duruyor: cari hesap. Aynı tarafın birkaç rolü birden
   olabileceği akış 3'te tespit edilmişti; o ayrım burada da yok.

3. **Satıcının API bilgisi satıcıda duruyor.** Erişim satıcının panelinden geçiyor; firmada
   hangi satıcının hangi pazaryerinde hesabı olduğunu gösteren toplu bir kayıt yok.

4. **Firma bir taraf olarak kayıtlı değil.** Firma da unvan, vergi numarası ve adres taşıyor
   ama kendi tarafında bir taraf kaydı yok. Faturada düzenleyen bilgisi fatura entegrasyonundan
   geliyor; firma bilgisi bir yerde tutulmuyor.

## Terimler

| Terim | Anlamı |
|---|---|
| Cari hesap | Bir taraf (müşteri ya da tedarikçi) için fatura entegrasyonunda açılan kayıt; borcu ve alacağı burada tutuluyor |
| Tedarikçi kaydı | Firmanın mal aldığı tarafın fatura entegrasyonundaki karşılığı |

## Açık sorular

- Fatura entegrasyonunda taraf türleri birbirinden ayrılıyor mu? Uygulama firmaya ait olmadığı için
  iç yapısı bilinmiyor.
- Aynı taraf hem müşteri hem tedarikçi olabiliyor mu? Olursa tek kayıt mı oluşuyor?
- Aynı kişi hem siteden hem pazaryerinden sipariş verdiğinde iki ayrı kayıt mı oluşuyor?
- Bir satıcıyla yolların ayrılması durumunda kayıt ne oluyor — kalıyor mu, kapatılıyor mu?
- Satıcının paneline erişim nasıl kuruluyor ve kesildiğinde ne oluyor?
