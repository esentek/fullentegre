# Paket bölme ve iade yönetimi

> **Bu change AÇIK BIRAKILDI, başlanmadı.** Sipariş panelinin kalan işini
> numarasıyla birlikte ayırmak için şimdi yazıldı. Ürün ve katalog işi
> 09'dan devam ediyor; buraya sırası geldiğinde dönülecek.
>
> Yalnız bu proposal yazıldı. `design.md`, `specs/` ve `tasks.md` işe
> başlandığında yazılacak — şimdi yazılırsa pazaryeri uçları yeniden
> okunmadan tasarım yapılmış olur.

## Why

Change 06 ve 07 sipariş panelini çalışır hâle getirdi: siparişler eksiksiz
çekiliyor, paket hazırlanıyor, taşıyıcı değiştiriliyor, iptal ve iade
**görünüyor.** Üç iş bilinçli olarak dışarıda bırakıldı ve ikisi artık
engelsiz:

**1 · İade görünüyor ama karara bağlanamıyor.** Panelde iade talebini ve
cevap süresini görüyoruz. Onaylayamıyor, reddedemiyoruz. Satıcı iadeyi
sonuçlandırmak için hâlâ pazaryeri paneline gidiyor — yani iade tarafında
panel bir *rapor*, bir *çalışma ekranı* değil.

**2 · Kendi iptalimizi bildiremiyoruz.** Change 07 pazaryerinden **gelen**
iptali işliyor. Satıcının "bu ürünü tedarik edemiyorum" demesi, yani bizden
**giden** iptal, hiç yok.

**3 · Paket bölünemiyor.** Model destekliyor — paket zaten aggregate ve bir
siparişin birden çok paketi olabiliyor. Eksik olan yalnız işlem: bir paketin
kalemlerini iki pakete ayırmak. Stokta olmayan kalem yüzünden tüm paketin
beklemesi gerekiyor.

Niçin bu üçü **birlikte**: hiçbiri başka context'e bağlı değil. Pazaryeri
uçları mevcut, model hazır, Katalog beklemiyorlar. İstenildiği an
başlanabilir.

Niçin **kargo etiketi burada yok**: etiket Katalog/Listeleme context'ine
bağlı. Bu change'e konursa etiket yüzünden tamamı katalog bitene kadar
başlayamaz. Etiket kendi change'inde, Katalog'dan sonra.

## What Changes

### 1 · İade onaylama ve ret

- Panelden iade talebi onaylanabilir ya da reddedilebilir.
- İşlem **geri alınamaz** ve pazaryerinde hız sınırlı (Trendyol: 5
  istek/dakika). Onay kutusu bunu söylemek zorunda.
- Hangi pazaryerinde mümkün olduğuna **yetenek beyanı** karar verir;
  arayüzde pazaryeri adı geçen koşul yazılmaz (ADR-0006).
- Ret gerekçesi pazaryerinin kabul ettiği listeden seçilir; elle metin
  yazılmaz.

### 2 · Tedarik edememe bildirimi

- Satıcı bir paketi ya da kalemi tedarik edemediğini pazaryerine bildirir.
- Bunun bedeli var: çoğu pazaryerinde satıcı puanı düşüyor. Onay kutusu
  bedeli yazmak zorunda — Pazarama'nın hazırlık uyarısında olduğu gibi.
- Yerel durum İptal'e geçer ve son durumdur.

### 3 · İade ekranının kendi sütunları

- İade sekmesi şu an diğer sekmelerle aynı sütunları kullanıyor.
- Kendi sütunlarını istiyor: talep nedeni, talep durumu, cevap süresi, red
  gerekçesi.
- Bu, 1. maddenin arayüz tarafı — ayrı iş değil, aynı işin ekranı.

### 4 · Paket bölme

- Bir paketin kalemleri iki ya da daha çok pakete ayrılabilir.
- Pazaryerine bildirilip bildirilmeyeceğine yetenek beyanı karar verir;
  Hepsiburada'da paketleme zaten kalem kimlikleriyle yapılıyor.
- Bölünen paketin kargo kodu ve durumu ne olacağı karara bağlanacak —
  tasarım aşamasının ilk sorusu.

## Capabilities

### Modified Capabilities

- `order/order-closure`: iade ve iptalin yalnız okunması değil, karara
  bağlanması. Bizden giden iptal.
- `order/package-preparation`: paketin kalemlerinin bölünmesi.
- `order/order-panel`: iade sekmesinin kendi sütunları.

### New Capabilities

Yeni yetenek öngörülmüyor; üçü de var olan yeteneklerin genişlemesi. Tasarım
aşamasında ayrışması gerekirse o zaman açılır.

## Impact

### Dokunulacak yerler

| Katman | Ne |
|---|---|
| `application/port.go` | iade karara bağlama ve tedarik edememe için outbound port; `Capabilities`'e yeni beyan alanları |
| `application/command/` | yeni use case handler'ları (hepsi durum değiştiriyor → `command/`, ADR-0040) |
| `infrastructure/marketplace/` | dört adapter'ın kendi uçları |
| `desktop/` | iade sekmesinin sütunları, iki onay kutusu, bölme ekranı |

### Önce cevaplanacak sorular

Bunlar tasarım aşamasının girdisi, şimdi cevaplanmıyor:

1. Dört pazaryerinin iade onaylama ve ret uçları ne? Hangi ret gerekçeleri
   kabul ediliyor?
2. Tedarik edememe bildirimi her pazaryerinde var mı? Bedeli ne (puan,
   ceza)?
3. Paket bölündüğünde kargo kodu ne olur — eski paket mi korur, ikisi de
   yeni mi alır?
4. İade talebi bugün paket satırında tek alan olarak duruyor
   (`claim_deadline`). Karara bağlama geçmiş istiyorsa ayrı tabloya taşınır
   mı?

### Kapsam dışı

- **Kargo etiketi yazdırma** — Katalog/Listeleme context'ine bağlı, kendi
  change'inde.
- **Teslim edilmiş siparişlerin geri doldurulması** — maliyet bazlı
  fiyatlama işiyle birlikte ele alınacak; gerekçesi change 06'nın
  `design.md` sonunda.
- **IdeaSoft siparişleri** — web sitesi siparişleri sayfasına ait, sipariş
  panelinde gösterilmiyor.
- **İdefix, PttAVM, Amazon** — API bağlantıları yok. PttAVM'nin resmi
  belgesi okunamadı, bulgular change 06'nın `design.md` §10'unda.
