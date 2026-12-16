# Proposal

## Why

Ürün formu bugün gönderime hazır veriyi üretiyor ve saklıyor: ürün alanları,
varyantlar, pazaryerine özel barkod ve satıcı kodu, kategori, öznitelik
değerleri, hedef satıcı ve aktarım şablonu. **Gönderen kod yok.** Kanal
adaptörlerinde yalnız alan kuralları (kırp, doldur, büyüt) duruyor. Yani
kullanıcı "Sisteme ve Pazaryerlerine Ekle" diyor ama hiçbir ürün hiçbir
pazaryerine gitmiyor.

İkinci boşluk: bir ürünün pazaryerindeki **ilanıyla bağı** hiçbir yerde
tutulmuyor. Pazaryeri bize ilanın kimliğini veriyor, biz onu atıyoruz. Bağ
olmadan ne güncelleme yapılabiliyor, ne ilanın durumu okunabiliyor, ne de
kullanıcı "bu ürün nerede satılıyor" sorusunun cevabını görebiliyor.

Üçüncüsü ve en pahalısı: müşterinin pazaryerinde **iki yıllık ilanları var**
([ADR-0043](../../../docs/02-architecture/adr/tr/0043-urun-kaydi.md) bağlamı).
Onları silip yeniden açmak söz konusu değil. Var olan ilana bağlanmanın bir
yolu olmazsa ilk gerçek kurulumda ya gönderim "bu barkod zaten var" diye
ölecek ya da aynı mal iki ayrı kartta satılacak.

Dört pazaryerinin ürün gönderim uçları araştırıldı (Trendyol, Hepsiburada,
n11, Pazarama). Dördü de asenkron ve dördünün yaşam döngüsü birbirinden
farklı. Bu, gönderimin "bir istek at ve bitir" işi olmadığını gösteriyor;
tasarımı kodu yazmadan önce sabitlemek gerekiyor.

## What Changes

- **Gönderim boru hattı.** "Sisteme ve Pazaryerlerine Ekle" kaydı yazıyor ve
  her hedef için bir gönderim işi açıyor; kullanıcı beklemiyor. İş birimi
  ürün × kanal × hedef satıcı; o ürünün bütün varyantları tek istekte,
  ortak model koduyla gidiyor.
- **Üç durumun ayrı izlenmesi.** İşin durumu, kalemin sonucu ve ilanın
  pazaryerindeki durumu üç ayrı eksen. Araştırma üçünün de bağımsız
  olduğunu gösterdi: iş "tamamlandı" dönerken bütün kalemler başarısız
  olabiliyor, kalem başarılı olurken ürün "bilgileri eksik" statüsünde
  kalabiliyor.
- **İki yoklama döngüsü.** Takip anahtarı kalıcı değil (Pazarama'da dört
  saat; n11'de süre yazılı bile değil) ve ürün onayı o anahtardan
  öğrenilemiyor. Kısa ömürlü anahtar döngüsünün yanında, ürünü kendi
  kodumuzla soran sürekli bir mutabakat döngüsü gerekiyor.
- **İlan bağı.** Varyant × satıcı × pazaryeri üçlüsü için pazaryerindeki
  kimlik, ham statü metni ve son hata saklanıyor. **BREAKING:** bugünkü
  `channel_publications` tablosu satıcıyı taşımıyor; iki satıcı aynı
  varyantı aynı pazaryerinde satınca tek satırı paylaşıyorlar. Anahtar
  satıcıyı da kapsayacak.
- **Var olan ilana bağlama.** Gönderimden önce barkod pazaryerinde
  sorulacak; ilan zaten varsa yeni ilan açılmayacak, var olana bağlanacak.
- **Statüye göre izin verilen işlemler.** Hangi statüde hangi işlemin
  yapılabileceği kanal adaptöründe **veri** olarak duracak; ekran kanal adı
  bilmeden düğme çizecek.
- **Ham statü ve ham hata metni.** Pazaryerinin kendi statü adı ve kendi
  hata cümlesi olduğu gibi saklanacak, bizim kelimelerimize çevrilmeyecek.
  n11 hata kodu bile vermiyor, serbest Türkçe metin dönüyor.
- **Ana ürün ekranında ilan listesi.** Ürüne tıklanınca satıcı başlığı
  altında o satıcının pazaryeri ilanları listelenecek: pazaryeri, ilan
  başlığı, pazaryerindeki kod, stok, fiyat ve pazaryeri durumu.
- **Tek boru hattı, iki kaynak.** Boru hattı kaynağı tanımayacak; ilerideki
  XML / dropshipping yüklemesi ikinci bir yükleyici değil, ikinci bir
  kaynak olacak.

Kapsam dışı (ayrı bir change'de tasarlanacak): ürün güncelleme sayfası, ana
üründeki toplu güncelleme, ilan başına stok/fiyat güncelleme işlemleri.

## Capabilities

### New Capabilities

- `catalog/product-dispatch`: Ürünün pazaryerine gönderilmesinin kendisi —
  gönderim işinin kuyruğa alınması, gönderimi, takip anahtarının saklanması,
  sonucun sorulması, yeniden deneme ve hız sınırı davranışı.
- `catalog/channel-listing`: İlanın kendisi — varyant × satıcı × pazaryeri
  bağı, pazaryerindeki kimlik, ham statü ve ret sebebi, var olan ilana
  bağlanma ve statüye göre izin verilen işlemlerin bildirilmesi.

### Modified Capabilities

Yok. Bu change var olan bir davranışı değiştirmiyor; hiç olmayan bir
davranışı ekliyor.

## Impact

**Veritabanı**
- Yeni tablo: gönderim işleri (ürün, kanal, hedef satıcı, durum, takip
  anahtarı, deneme sayısı, son hata, zaman damgaları).
- `catalog.channel_publications` anahtarına hedef satıcı giriyor; satıra
  pazaryerindeki kimlik, ham statü ve son hata alanları ekleniyor.

**Arka uç**
- Yeni outbound port'lar: ürünü gönderen ve sonucu soran.
- Dört kanal adaptörüne gönderim, sonuç sorma ve "bu statüde ne
  yapılabilir" yetenekleri.
- İki arka plan işi: gönderen ve mutabakat.

**Masaüstü**
- Ana ürünler ekranında satıcı bazlı ilan listesi (yalnız görüntüleme).
- Ürün formunda gönderim durumunun görünmesi.

**Belgeler — düzeltme gerekiyor**
- `docs/04-api/api_dokumantasyonlari/pazaryeri_statu_islemleri.md`: Pazarama
  bölümü ürün ekleme sonucunu yanlış uca yönlendiriyor.
- [ADR-0053](../../../docs/02-architecture/adr/tr/0053-urun-gonderimi.md):
  bağlam tablosundaki Pazarama satırı yanlış; 7. maddedeki "ikinci gönderim
  günceller" kuralı Pazarama'da karşılıksız (içerik güncelleme ucu yok).

**Bağımlılık**
- Yeni kütüphane yok. Var olan `pkg/httpclient` (hız sınırı, devre kesici)
  ve outbox deseni kullanılıyor.

**Riskler**
- Araştırma, dört pazaryerinde de doğrulanamayan alanlar bıraktı: ret
  sebebinin hangi alandan okunacağı, bazı statü enum'larının tam listesi,
  onay süreleri ve sorgulama sıklığı sınırları. Tasarım bu alanları ham
  saklayıp tip bağlamayacak; ilk canlı gönderimde şema oradan sabitlenecek.
