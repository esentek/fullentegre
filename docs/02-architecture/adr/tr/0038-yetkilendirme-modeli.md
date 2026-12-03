# ADR-0038 — Yetkilendirme modeli

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-30
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** iş gereksinimi (model teknik tercih)
- **İlgili:** [ADR-0036](0036-guvenlik-tabani.md), [ADR-0004](0004-modul-siniri.md), [ADR-0005](0005-katmanlar.md), [ADR-0012](0012-gateway.md), [ADR-0016](0016-veritabani.md)

## Bağlam

Uygulamaya insanlar girecek: admin, yönetici, depo sorumlusu, sipariş
kargo/hazırlama sorumlusu, pazaryeri ürün yönetimi sorumlusu. Her birinin
erişeceği ekranlar farklı. Depocunun sipariş panelinde işi yok; kargocunun ürün
yönetiminde işi yok.

[ADR-0036](0036-guvenlik-tabani.md) kural 5 "yetki her uçta sunucuda kontrol
edilir" diyor ama **hangi modelle** kontrol edileceğini tanımlamıyor. Bu ADR o
boşluğu dolduruyor: yetki neye göre verilir, nasıl temsil edilir.

Bir karışıklığı baştan ayıralım. ADR-0036 ve iş modeli belgesindeki "üç erişim
seviyesi" **satıcı verisi** eksenidir — hangi satıcının pazaryeri verisini nasıl
görüyoruz (kendi hesabımız / panele eriştiğimiz satıcı / erişemediğimiz satıcı).
Bu ADR'nin konusu olan **uygulama kullanıcısının yetkisi** ayrı bir eksendir.
Bir depo sorumlusu bir uygulama kullanıcısıdır; satıcı erişim seviyesiyle ilgisi
yoktur. İki eksen birbirine karışmaz.

Kısıt: [ADR-0036](0036-guvenlik-tabani.md) hazır bir yetki kütüphanesini (Casbin
gibi) zaten reddetmiş. Model elle, basit tutulacak.

## Karar

Yedi madde.

```
1  Rol ve izin AYRI kavramdır.
   İzin = tek bir panele erişim hakkı.
   Rol  = bir izin kümesine verilen ad.

2  Yetki PANEL seviyesindedir. İşlem seviyesi yok.
   Bir panele erişen kullanıcı o panelin bütün işlemlerini yapar.

3  Roller kodda SABİTTİR: admin, yönetici, depo sorumlusu,
   kargo/hazırlama sorumlusu, pazaryeri sorumlusu.
   Admin yerleşiktir ve silinemez.

4  Her rol bir VARSAYILAN panel izin kümesi taşır.
   Kullanıcı oluşturulurken seçilen rolün varsayılanı uygulanır;
   admin tek tek değiştirebilir.
   Etkin izin = rol varsayılanı + kullanıcıya özel değişiklik.

5  Admin panel izni kontrolünden MUAFTIR; hepsine erişir.

6  Panel izin anahtarları sabit bir listeden gelir ve bounded
   context panellerine karşılık gelir. Anlık sipariş ekranının
   anahtarı yoktur — açık uçtur.

7  Yetki her uçta SUNUCUDA kontrol edilir (ADR-0036 kural 5).
   Arayüzde menü gizlemek yetki değildir.
```

Modelin kodda nasıl temsil edileceği (roller kodda harita, izinler kullanıcı
başına tablo, jetonun ne taşıdığı) bu ADR'nin değil, ilgili değişikliğin
`design.md`'sinin işidir.

## Neden diğerleri değil

### İşlem seviyesi ince yetki

Her panelde ayrı ayrı "görüntüle / düzenle / sil" izni. Tam kontrol verir ama
kullanıcı ekleme formunu onlarca kutucukla doldurur ve çoğu hiç kullanılmaz.
Bizim rollerimiz zaten panellere göre ayrışıyor: kargocu ve depocu farklı
panellere bakıyor, aynı panelde farklı işlem yapmıyor. Sipariş silme gibi yıkıcı
işlemler zaten nadirdir ve panel içinde kalır. İnceliğin bedeli karşılığını
vermiyor. Reddedildi; gerekirse ileride tek bir panelde (sipariş) işlem ayrımı
eklenir ve bu ADR genişler.

### Hazır yetki kütüphanesi (Casbin)

Kural motoru bu ölçek için fazla. Rol kontrolü basit bir karşılaştırma; kütüphane
karmaşıklık getiriyor ve yanlış yapılandırıldığında sessizce her şeye izin
veriyor. [ADR-0036](0036-guvenlik-tabani.md) bunu zaten reddetmişti; burada tekrar
ediliyor.

### Rolleri veritabanında tutup "rol ekle/sil" vermek

Roller tabloya alınıp arayüzden yönetilebilirdi. Ama rol seti sabit ve az; admin
muafiyeti bir kod davranışı (karşılaştırma), tabloyla ifade edilmez. Tabloya
almak "rol ekle" ekranı, izin-rol bağ tablosu ve bunların yönetimi demek —
istenmeyen karmaşıklık. Geliştiricinin kendi isteği de sabit roldü. Reddedildi.

### Saf rol tabanlı (kullanıcıya özel izin yok)

İzinleri yalnız role bağlamak, kullanıcı başına ince ayarı imkânsız kılar.
Oysa bir depocuya istisnai olarak bir panel daha açmak gerekebilir. Rol
varsayılanı + kullanıcıya özel değişiklik bu esnekliği basitçe veriyor.
Reddedildi.

### Nitelik tabanlı yetki (ABAC)

"Kullanıcının bölümü X ve saat 09–18 ise eriş" gibi kural tabanlı model. Çok
genel; bu uygulamanın ihtiyacı sabit panellere sabit erişim. Orantısız.
Reddedildi.

## Sonuçlar

**İyi yönü**

- Basit: izin bir metin anahtarı karşılaştırması, rol bir harita. Elle yazılır,
  test edilir, hata payı düşük.
- Form sade: rol seçilince kutucuklar işaretli gelir, gerekirse değiştirilir.
- Admin muafiyeti hızlı yol: admin isteklerinde izin sorgusu yapılmaz.
- Dış bağımlılık yok; [ADR-0036](0036-guvenlik-tabani.md) kütüphane kuralıyla
  uyumlu.

**Bedeli**

- Panel seviyesi "görsün ama bu işlemi yapamasın" diyemiyor. Bir panelde işlem
  ayrımı gerekirse bu ADR genişlemek zorunda.
- Roller kodda sabit; yeni rol eklemek kod değişikliği (veritabanı değişikliği
  değil).
- Yeni her modül kendi panel izin anahtarını bu listeye eklemek zorunda;
  unutulursa panel yetkisiz açık kalır. Kod incelemesiyle yakalanır.

**Koda bırakılan**

- Panel izin anahtarlarının tam listesi. Başlangıç listesi ilgili değişikliğin
  `design.md`'sinde; modüller eklendikçe büyür.
- Etkin iznin ve rol varsayılanının kodda nerede durduğu (kullanıcı başına tablo
  mu, rol haritası mı) — `design.md`.
