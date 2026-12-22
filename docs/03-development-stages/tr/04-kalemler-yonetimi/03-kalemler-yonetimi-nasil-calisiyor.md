# Kalemler Yönetimi nasıl çalışıyor

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi (genel görünüm)
- **OpenSpec change:** `10-katalog-kalem-modeli` · `13-kalem-ekranlari` · `14-hareket-gecmisi`

Bu dosya altı ekranın birbirine nasıl bağlandığını anlatıyor. Her ekranın
ayrıntısı kendi dosyasında.

## Menüdeki yer

```
📦 Kalem ve Ürün Yönetimi
   ▾ Kalemler Yönetimi
       ➕ Yeni Kalem Ekle
       ▾ Kalemler
           🗂 Ana Kalemler
           📋 Asıl Kalemler
       ▾ Stok Giriş Çıkışı
           🔁 Toplu Sevkiyat Girişi
           🏭 Üretim Raporu
           📥 Tedarik Raporu
```

Üç öbek var ve ayrı durmaları bir karar:

- **Yeni Kalem Ekle** iki öbeğin de üstünde. Kalem açmak ne listeleme işi ne
  defter işi.
- **Kalemler** iki liste: kategoriler ve sayılan kalemler.
- **Stok Giriş Çıkışı** üçü de aynı defterin etrafında. Biri deftere yazıyor,
  ikisi defteri okuyor.

`Yeni Kalem Ekle` bir **pencere**, sayfa değil. Sebebi: kalem ekranı kendi
içinden yeniden açılabiliyor — poşet açarken bobini, bobin açarken granülü
açıyorsun. Aynı anda birden fazla örneğinin olması gerekiyor, sayfa yığını
bunu kaldırmıyor.

## İşin sırası

Kalem yönetimi her zaman aynı sırada yürüyor.

```
1. KALEM TANIMLANIR          Yeni Kalem Ekle
        │                    "Navigator A4 80gr Top" nedir, hangi
        │                    kategoride, birimi ne, türü ne
        v
2. LİSTEDE GÖRÜNÜR           Ana Kalemler / Asıl Kalemler
        │                    kategoriler ve toplamlar / sayılan
        │                    kalemler ve eldeki miktarlar
        v
3. STOK GİRİLİR              iki yoldan biri
        │                    tek kalem  -> satırın İşlemler menüsü
        │                    on kalem   -> Toplu Sevkiyat Girişi
        v
4. DEFTERE YAZILIR           Kalemi Güncelle > Hareket Geçmişi
        │                    her giriş ve çıkış satır satır
        v
5. RAPORDA OKUNUR            Üretim Raporu / Tedarik Raporu
                             ne ürettik / ne aldık, kaça
```

Her adım bir öncekine bağlı. Kalem tanımlanmadan stok girilemiyor, stok
girilmeden defterde satır olmuyor, defterde satır olmadan raporda satır
olmuyor.

## Kalem nasıl açılıyor

Asıl kalem **ana kalemiyle birlikte** açılıyor. Formda üstte ana kalemin adı
yazılıyor, altında o ana kalemin içeriği olarak asıl kalem dolduruluyor.

O adda bir ana kalem varsa kalem onun altına giriyor. Yoksa ana kalem o anda
açılıyor. Kullanıcı önce kategori açıp sonra kalem eklemek zorunda değil.

Form üç kapıdan açılıyor ve üçünde de aynı form:

- Menüden `Yeni Kalem Ekle`
- Asıl Kalemler listesinde satırın `İşlemler` menüsünden `Kalemi Güncelle`
- Reçete satırında `+ Bileşen Ekle` ile yeni bir kalem açılırken

## Stok iki yoldan giriyor

Aynı deftere yazan iki ekran var ve ikisi ayrı duruyor çünkü iki ayrı iş.

**Tekli stok girişi.** Asıl Kalemler listesinde satırın `İşlemler` menüsünden
`Stok Girişi Yap` ya da `Stok Çıkışı Yap`. Kalem zaten seçilmiş olarak
geliyor; satıcı, fiş türü ve tarih yeniden sorulmuyor. Tek kalem için en kısa
yol.

**Çoklu sevkiyat.** `Toplu Sevkiyat Girişi` ekranı. Tedarikçi, tarih ve
irsaliye numarası bir kez üstte yazılıyor, altta on kalem satır satır
giriliyor ve hepsi tek kaydetmeyle tek sevkiyat kaydına yazılıyor.

İkisi de aynı deftere yazıyor, aynı sevkiyat numarasını üretiyor ve aynı
raporlarda görünüyor. Raporda `Sevkiyat türü` kolonu hangisinden geldiğini
söylüyor: `Tekli stok girişi` ya da `Çoklu sevkiyat`.

## Raporlar defteri iki soruyla okuyor

Defter tek, sorular iki:

- **Üretim Raporu** — "ne ürettik, kaça mal oldu". Yalnız `Üretim` olarak
  girilmiş satırlar.
- **Tedarik Raporu** — "ne aldık, kaça aldık". Yalnız `Tedarik` olarak
  girilmiş satırlar.

Bir satır ikisinde birden görünmüyor. Ayırt eden şey kalemin reçetesi değil,
giriş yapılırken seçilen **giriş türü**.

Açılış hareketi ikisinde de yok: açılış satın alma değil, defterin başlangıç
noktası.

## Hiçbir şey silinmiyor

Bu kural bütün ekranlarda geçerli:

- **Hareket** silinmiyor. `Geri Al` ters bir hareket yazıyor, `Düzelt` ters
  hareketle birlikte doğrusunu yazıyor. Satırların hepsi defterde kalıyor.
- **Sevkiyat** silinmiyor. `Geri Al` satırlarının tersini taşıyan ikinci bir
  sevkiyat yazıyor. Eski sevkiyat yerinde duruyor, ikisinin toplamı sıfır
  çıkıyor.
- **Kalem** silinebiliyor ama engelli. Hareketi varsa onay isteniyor. Başka
  bir kalemin reçetesinde geçiyorsa reddediliyor. Geçmiş bir üretim kaydında
  bileşen olarak donmuşsa reddediliyor — o kayıt başka bir kalemin geçmişi.

Eksi bakiyeye izin var ama işaretli duruyor. Kaydetmeden önce onay isteniyor.
Engellenseydi kullanıcı fiilen yaptığı işi kaydedemez ve uydurma bir giriş
fişi açardı; o fiş defteri kalıcı olarak bozardı.

## Uygulanan kararlar

- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem modeli ve defter
- [ADR-0038](../../../02-architecture/adr/tr/0038-yetkilendirme-modeli.md) `panel.urun` izni, `/catalog` öneki `guards` tablosunda
- [ADR-0032](../../../02-architecture/adr/tr/0032-qt-masaustu.md) masaüstü istemci
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği — her ekran satıcı kimliğiyle çalışıyor
