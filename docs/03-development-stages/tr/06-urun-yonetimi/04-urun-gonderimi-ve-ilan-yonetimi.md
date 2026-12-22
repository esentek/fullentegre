# Ürün gönderimi ve ilan yönetimi

- **Tarih:** 2026-12-15
- **Ekran:** Ana Ürünler · Tekil Ürün Ekle · Satıcı / Pazaryeri Ürünleri
- **OpenSpec change:** `20-urun-gonderimi-ve-ilan-yonetimi`

## Ne istendi

Ürün sisteme kaydedildikten sonra pazaryerine gönderilsin. Dört pazaryeri de
aynı cevabı vermediği için gönderim sonucunun nasıl okunacağı tek tek
araştırılsın. Pazaryerinde zaten duran ilanlar silinip yeniden açılmasın; o
ilanlar bulunup bizim ürün kaydımıza bağlansın. Bir ürünün ilanları satıcı
bazında ayrı görünsün: aynı ürünü iki satıcı aynı pazaryerinde satabiliyor ve
her birinin ayrı stoğu, fiyatı ve pazaryeri kimliği oluyor.

Aynı boru hattı ileride tedarikçi ürünleri yüklenirken de kullanılacak; o
yüzden gönderim kodu kaynağı tanımasın.

## Ne yapıldı

- Gönderim bir **iş kuyruğu** oldu: ürün × pazaryeri × hedef satıcı başına bir
  iş. Kullanıcının isteği kuyruğa yazmakla bitiyor; gönderimi arka plan işi
  yapıyor.
- **Üç ayrı arka plan turu** kuruldu: gönderen, takip anahtarıyla sonucu
  soran, ilanın pazaryerindeki durumunu soran. Üçü ayrı, çünkü takip
  anahtarının ömrü saatler ama onay süreci günler sürüyor.
- Gönderimden önce **ilan sorgulanıyor**. İlan varsa bağlanılıyor, yeni ilan
  açılmıyor. Sorgulanamazsa gönderim hiç yapılmıyor.
- Dört pazaryerinin **izin matrisi veri olarak** yazıldı: hangi statüde hangi
  işlemin açık olduğunu pazaryeri adaptörü bir tablo olarak bildiriyor. Ana
  Ürünler ekranındaki düğmeler o tablodan çiziliyor ve ekranda pazaryeri adına
  bakan tek bir koşul yok.
- Pazaryerinin **statü adı ve hata cümlesi ham saklanıyor**, ekranda olduğu gibi
  gösteriliyor. Hiçbir pazaryeri hata kodu vermiyor; metin tek kaynak.
- **Satıcı / Pazaryeri Ürünleri** ekranı açıklamalı bir bekleme sayfasıydı,
  artık gerçek: bağlanmamış ilanlar listeleniyor ve "Ana Ürüne Bağla" ile
  varyanta bağlanıyor.
- Ana Ürünler ekranında ürünün **İşlemler → Pazaryeri İlanları** menüsü tablonun
  altında bir bölüm açıyor: satıcı başlığı, altında pazaryeri satırları ve hedef
  başına gönderim durumu.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` · `Hesap Bağlantıları` |
| Aggregate | `ProductDispatch`, `ChannelPublication` |
| Şema ve tablo | `catalog.product_dispatches`, `catalog.channel_publications` |
| Mekanizma | iş kuyruğu (veritabanında) · satır kilidi (`FOR UPDATE SKIP LOCKED`) · artan aralıklı yeniden deneme · devre kesici · hız sınırı · migration |

## Uygulanan kararlar

- [ADR-0053](../../../02-architecture/adr/tr/0053-urun-gonderimi.md) ürün gönderimi
- [ADR-0054](../../../02-architecture/adr/tr/0054-gonderim-kanala-gore-degisir.md)
  gönderim kanala göre değişir
- [ADR-0048](../../../02-architecture/adr/tr/0048-katalog-firmanin-ilan-saticinin.md) katalog firmanın, ilan satıcının
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) use case yerleşimi
- [ADR-0038](../../../02-architecture/adr/tr/0038-yetkilendirme-modeli.md) yetkilendirme modeli
- [ADR-0023](../../../02-architecture/adr/tr/0023-senkronizasyon.md) senkronizasyon
