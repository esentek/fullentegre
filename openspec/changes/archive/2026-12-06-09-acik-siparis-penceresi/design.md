# Tasarım

## 1 · Problem tek cümlede

Açık paket listesi sessizce 24 saatle sınırlıydı, ama kayıp paket tespiti o
listenin eksiksiz olduğuna güveniyordu. Yanlış beyan, güvenlik mekanizmasını
silaha çevirdi.

## 2 · İki ayrı düzeltme, ikisi de gerekli

```
  +--------------------------------------------------------------+
  |  1. PENCERE                 2. SINIR                         |
  |  timespan gonderilir        tespit pencereyi asamaz           |
  |                                                              |
  |  bu olayi onler             bu SINIFI onler                  |
  |  (24 saat -> 180 gun)       (yanlis beyan artik oldurmez)     |
  +--------------------------------------------------------------+
```

Yalnız birincisini yapmak yetmez. Pencere ne kadar genişse genişlesin bir
sınırı var; o sınırdan eski açık bir paket yine yanlış iptal edilirdi. İkinci
madde o ihtimali kapatıyor: tespit, turun **sorduğu** aralığın dışına
uzanamaz.

Yalnız ikincisini yapmak da yetmez. Paket iptal edilmezdi ama panelde de
görünmezdi, çünkü liste onu hiç getirmiyordu.

## 3 · `timespan` değeri nereden gelir

Sabit yazılmıyor. `Fetch` zaten `application.SyncWindow` alıyor ve pencerenin
başlangıcını (`Since`) application katmanı hesaplıyor — en eski açık siparişten
türüyor (ADR-0023). Adapter o tarihi saate çevirip gönderir:

```
  timespan = ceil( (now - w.Since) / 1 saat )
             clamp [ hbAsgariPencere , hbMaxHistory ]
```

Niçin böyle: **hangi aralık** sorusu application'ın, **o aralığı nasıl
yürürüm** sorusu adapter'ın (ADR-0006). `timespan` Hepsiburada'ya özgü bir
parametre adıdır ve adapter'ın içinde kalır.

Alt sınır niçin var: `w.Since` sıfır ya da "şimdi"ye çok yakın olabilir (ilk
bağlantı, bozuk imleç). O durumda `timespan=0` ya da `timespan=1` gönderilirse
liste neredeyse boş döner ve tespit yine yanlış çalışır. Asgari pencere bunu
engeller.

Üst sınır niçin var: `MaxHistory` pazaryerinin kabul ettiği azami geçmiş.
Ondan büyük bir değer göndermenin anlamı yok.

### Ölçülen davranış

```
  timespan yok   ->  4 kayit     (24 saat gibi davraniyor)
  timespan=12    ->  1
  timespan=24    ->  4
  timespan=48    ->  5   <-- 25 saatlik paket burada ortaya cikti
  timespan=168   ->  5
  timespan=720   ->  5
  timespan=4320  ->  5
  timespan=8760  ->  5
  timespan=99999 ->  5   HTTP 200, tavan hatasi yok
```

Hepsiburada büyük değere hata vermiyor, yalnız elinde olanı döndürüyor.
`MaxHistory` (180 gün = 4320 saat) üst sınır olarak güvenli.

`/orders` ucu da `timespan`'i reddetmiyor (HTTP 200). O uçta bugün kayıt yok,
bu yüzden parametrenin sonucu değiştirip değiştirmediği **ölçülemedi.**
Simetri için gönderilecek: aynı sunucudaki kardeş uç sessizce daraltıyorsa
bunun da daralttığını varsaymak, varsaymamaktan güvenli.

## 4 · Tespitin sınırı nasıl taşınıyor

`FetchResult` yeni bir alan kazanıyor: turun gerçekten kapsadığı en eski tarih.
Adapter onu doldurur, handler kayıp tespitine geçirir.

```mermaid
flowchart LR
    A[SyncWindow.Since] --> B[adapter: timespan]
    B --> C[pazaryeri listesi]
    C --> D[FetchResult.CoveredSince]
    D --> E[MarkMissing tarih tabani]
    E --> F{paket bu tarihten<br/>sonra mi?}
    F -->|evet| G[kayip adayi olabilir]
    F -->|hayir| H[dokunulmaz]
```

`MarkMissing` imzası bir parametre alıyor ve sorgusu bir koşul kazanıyor:

```sql
AND o.ordered_at >= $4
```

Niçin imzaya ekleniyor, varsayılan bırakılmıyor: bu bir **güvenlik koşulu.**
Çağıran onu atlayabiliyorsa bir gün atlanır. Derleyici zorlasın.

Niçin `ordered_at`: paketin pazaryerinde doğduğu an. `created_at` bizim
kaydımızın tarihi, pazaryeri penceresiyle ilgisi yok.

### Alan adı

`FetchResult.CoveredSince`. `Cursor` içine konmuyor: imleç kalıcı, turlar
arasında saklanıyor; bu değer tek turluk. İkisi aynı yerde durursa biri
diğerinin ömrünü alır.

## 5 · Durum alanı: yorum yanlıştı, davranış doğruydu

Bu bölüm bir **yanlış teşhisin kaydı.** Değişiklik yapılmadı; niçin
yapılmadığının yazılması gerekiyor, yoksa aynı "düzeltme" yeniden denenir.

Koddaki yorum yanlıştı:

> Uç bir durum alanı taşımıyor; döndürdüğü her paket tanım gereği
> paketlenmiş durumda.

Ölçüm: uç `"status":"Open"` döndürüyor. Buradan "demek ki yanlış ad
yazıyoruz" sonucu çıkarıldı ve yanıttaki ad yazılmaya başlandı. Panel bozuldu.

Sebep belgede yazılı (`uygulama_notlari.md`, "Statü değerleri"):

```
  Open (orders)              ->  siparis yeni, PAKETLENMEMIS
  Open / Packaged (packages) ->  paketlenmis, GONDERIME HAZIR
```

`paketleme.md` 5. bölüm aynı şeyi açıkça söylüyor: "Paketlerin `Open`
statüsü vardır; `Open` statüsündeki paket **gönderime hazır** anlamına
gelir."

Yani ham değer tek başına anlamsız; anlamı **çağrılan uç** belirliyor.
`hbPaketUclari` tablosu tam bunun için var ve `ham: hbPackaged` yazması
doğru. Yanıttaki `"Open"` olduğu gibi yazılsa panel onu "Paketlenecek" diye
gösterir — gönderime hazır bir paket paketlenmemiş görünür ve pazaryerinin
verdiği bilgi kaybolur.

Yapılan üç şey:

1. `hbPackage.Status` alanı EKLENDİ ama kullanılmıyor. Varlığı ölçülmüş bir
   olgu; "bu uç durum taşımıyor" yanlışının geri gelmemesi için duruyor.
   İleride `Unpacked` gibi ucun adından çıkarılamayan bir değer gelirse
   kullanılacak yer orası.
2. Yorumlar belge alıntısıyla düzeltildi.
3. Davranışı koruyan bir test yazıldı: yanıt `"Open"` taşısa bile
   `channel_status` `uc.ham` kalıyor.

`local_status` eşlemesi de değişmiyor. `hbStatus` `Open`, `Packaged` ve
`ReadyToShip`'in üçünü `StatusNew`'e eşliyor; doğru, çünkü bizim "Gönderime
Hazır" kaydımız yalnız kullanıcı "Paketi Hazırla" dediğinde doğuyor.

## 6 · Bozulan kaydın düzeltilmesi

Yanlış iptalin imzası şu: `local_status = 'cancelled'` ama `channel_status`
iptal ailesinden değil.

```
  gercek iptal   ->  channel_status: CancelledByMerchant / CancelledByCustomer
                                    / CancelledBySap / Cancelled
  yanlis iptal   ->  channel_status: Open / Packaged / ReadyToShip / Unpacked
```

Tarama bu imzayla yapılır. Bugünkü durumda tek kayıt var (`1000000001`), ve o
kayıt elle düzeltildi — panel kargo saatine yetişsin diye. Taramanın yine
yazılması gerekiyor: aynı hata 24 saatten uzun süre canlıda kaldı, başka
kurulumda başka kayıt olabilir.

Düzeltme migration DEĞİL. Bir kez çalışacak bakım sorgusu olarak
`design.md`'de duruyor ve `tasks.md` içinde elle uygulanıyor. Niçin migration
değil: migration şemayı değiştirir, bu veriyi düzeltiyor; ve düzeltilecek
kayıt her kurulumda farklı.

## 7 · Niçin bu hata yazıldı

Ders burada, suçlu aramak için değil.

Change 07'de `timespan` kaldırıldı ve gerekçe yazıldı: "o parametre sonucu son
7 güne kısıyordu." Gerekçe makul görünüyor, çünkü `timespan=168` gerçekten
"son 168 saat" demek. Atlanan şey şu: **parametrenin yokluğu da bir değer.**
Belge "limit+offset YA DA beginDate+endDate" diyor, üçüncü seçeneğin
varsayılanını yazmıyor.

Kaldırma kararı canlıda doğrulanmadı. Doğrulanması kolaydı: parametreyle ve
parametresiz iki istek, dönen sayıları karşılaştır. Spec'e giren kural bu —
"tarih parametresi verilmeyen uç" senaryosu.

İkinci ders: `FullOpenListing: true` bir **beyan.** Kod onu yazarken doğru
olduğunu kanıtlamadı, varsaydı. Beyana dayanan karar yıkıcıysa (burada: otomatik
iptal) beyan tek başına yetmemeli. İkinci maddedeki tarih sınırı bunun
karşılığı.

## 8 · Denenecekler

Birim testle kapanan:

- `timespan` hesabı: `Since` sıfır, `Since` çok yakın, `Since` `MaxHistory`'den
  eski — üçünde de gönderilen değer sınırların içinde.
- `MarkMissing` tarih tabanı: tabandan eski paket aday olmuyor, yeni paket
  oluyor.
- `channel_status`: yanıt `"Open"` taşısa bile `uc.ham` yazılıyor.

Canlıda ölçülecek:

- Düzeltme sonrası açık paket sayısı Hepsiburada paneliyle eşit mi.
- 24 saati geçen bir açık paket bir sonraki turda iptal edilmiyor mu. Bu olayın
  tekrarlanmamasının tek gerçek kanıtı bu; bugünkü paket 25 saatlik, yarın
  49 saatlik olacak ve listede durmaya devam etmeli.
