# ADR-0032 — Qt masaüstü istemcisi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **İlgili:** [ADR-0033](0033-react-web.md), [ADR-0034](0034-flutter-mobil.md), [ADR-0035](0035-api-sozlesmesi.md)

## Bağlam

Uygulamanın birincil kullanım yeri ofis bilgisayarı. Gün boyu açık duruyor,
siparişler oradan işleniyor, barkod okuyucu oraya bağlı, kargo etiketi oradan
yazdırılıyor.

Üç erişim seviyesi var (iş modelinde tanımlı) ve masaüstü en yetkili olanı
kullanıyor.

## Karar

Masaüstü istemcisi Qt ile yazılır. Arka uçla HTTP üzerinden,
`/api/v1` sözleşmesiyle konuşur ([ADR-0035](0035-api-sozlesmesi.md)).

İstemci **durum tutmaz**; tüm veri arka uçtan okunuyor. Yerel bir veritabanı
kopyası yok.

Oturum jetonu işletim sisteminin kimlik kasasında (Windows Credential Manager)
saklanır ([ADR-0036](0036-guvenlik-tabani.md), 21. kural).

## Neden diğerleri değil

### Electron ya da Tauri (web teknolojileriyle masaüstü)

React arayüzü ([ADR-0033](0033-react-web.md)) masaüstünde de kullanılabilirdi;
tek arayüz kodu, tek bakım.

Reddedilme gerekçesi donanım erişimi. Barkod okuyucu, etiket yazıcısı ve terazi
gibi cihazlarla konuşmak gerekiyor; bunlar seri port ve yazıcı sürücüsü
seviyesinde iş. Electron'da bu yerel eklenti (native module) yazmak demek, yani
sonuçta yine C++ koduna düşülüyor.

İkinci gerekçe: Electron her kurulumda bir Chromium taşıyor. Ofis
bilgisayarının gün boyu açık duran uygulaması için bellek tüketimi fark
yaratıyor.

Tauri daha hafif (sistem web görünümünü kullanıyor) ama donanım tarafında aynı
sorun duruyor.

### Masaüstü yerine yalnız web arayüzü

Tek arayüz, en az iş. Barkod okuyucu ve yazıcı erişimi tarayıcıdan sınırlı;
yazdırma işlemi tarayıcı diyaloğundan geçiyor ve etiket yazıcısında hizalama
sorun çıkarıyor.

### WinUI, WPF ya da .NET MAUI

Windows'ta en doğal seçenekler. Reddedilme gerekçesi: Windows'a kilitlenme.
Qt'nin aynı kodla Linux'ta da çalışması, ileride bir müşterinin farklı işletim
sistemi istemesi durumunda yeniden yazım gerektirmiyor.

### Go ile masaüstü (Fyne, Walk)

Arka uç Go olduğu için tek dil olurdu. Reddedilme gerekçesi olgunluk: tablo,
ağaç ve bağlamsal menü gibi karmaşık arayüz bileşenlerinde Go kütüphaneleri
Qt'nin seviyesinde değil. Bu uygulamanın ana ekranı binlerce satırlık bir sipariş
tablosu.

## Sonuçlar

**İyi yönü**

- Donanım erişimi doğrudan; ara katman yok.
- Tek dosyalık dağıtım mümkün.
- Çapraz platform; Windows'a kilitlenme yok.

**Bedeli**

- Üçüncü bir arayüz teknolojisi. React ve Flutter ile birlikte üç ayrı arayüz
  kodu bakılıyor.
- C++ geliştirme hızı, web arayüzünün altında.
- Arayüz değişikliği üç yerde tekrarlanıyor. API sözleşmesi
  ([ADR-0035](0035-api-sozlesmesi.md)) bu yüzden önemli: en az veri sözleşmesi
  tek yerden okunuyor.
