# Design

## Context

Gerekçe için `proposal.md` → **Why**. Davranış için `specs/`.

Bugünkü durum:

- `catalog.product_categories` kurulumun kendi ağacı; ekle, düzelt, sil açık.
- `catalog.products.category_id` o ağaca bakıyor.
- Masaüstünde Kategoriler sayfası bu ağacı çiziyor.
- Sipariş modülünde dört pazaryeri karşılayıcısı var: Trendyol, Hepsiburada,
  N11, Pazarama. Hepsi sipariş uçlarını konuşuyor; kategori ucu konuşan yok.
- `pkg/httpclient` devre kesici ve hız sınırıyla duruyor.
- `pkg/scheduler` zamanlanmış işleri çalıştırıyor.

Tasarımı sıkıştıran üç şey:

1. **Ağaç büyük.** On binlerce kategori. Tek istekte indirilemez.
2. **Katalog pazaryerine dokunamaz.** Kategori ağacını çekmek Katalog'un işi
   değil; Katalog "bu ürün hangi kategoride" sorusuyla ilgileniyor.
3. **Ağaç ileride uzak bir kaynağa taşınabilir.** Taşınırsa Katalog'un use
   case'leri değişmemeli.

## Goals / Non-Goals

**Goals**

- Katalog'un use case'leri, ağacın nerede durduğunu bilmeden çalışsın.
- Ağaç hiçbir zaman tek parça taşınmasın.
- Ağacın tabloları, taşınması gerekirse belli olacak kadar ayrı adlandırılsın.

**Non-Goals**

- Uzak karşılayıcının yazılması. Depo port'ları bu change'de kuruluyor,
  HTTP karşılayıcısı ihtiyaç doğduğu gün geliyor.
- Eşleşme tablosunun üretilmesi. Tablo hazır veri olarak geliyor.
- Sistem kategorisi modunun yeniden tasarımı.

## Decisions

### 1 · Sınırı depo port'ları çiziyor

```
  modules/catalog/internal/
    application/port.go                   <- uc depo port'u + istemci port'u
    application/query/...                 <- seviye · arama · degisiklikler
    application/command/...               <- senkron · eslesme yuklemesi
    infrastructure/postgres/              <- uc depo
    infrastructure/marketplace/           <- agac cekici (Trendyol)
    infrastructure/seed/                  <- eslesme CSV okuyucusu
```

Port'lar `application/` içinde, karşılayıcılar `infrastructure/` içinde
([ADR-0006](../../../docs/02-architecture/adr/tr/0006-port-yerlesimi.md)).
Port'lar ürün ve kalem deposuyla aynı cinsten: `SourceCategoryRepository`,
`CategoryMappingRepository`, `CategoryChangeRepository`.

**Neden ayrı bir "kaynak" port'u değil.** İlk tasarım tek bir `CategorySource`
port'u koyuyordu ve seviye kurma, yol şeridi tırmanışı, arama sınırı o portun
karşılayıcısının içine düşüyordu — yani application mantığı bir adapter'e.
Depo port'u aynı sınırı çiziyor ve mantığı yerinde bırakıyor.

**Uzak çalışma kapanmıyor.** Ağaç gerçekten ayrı bir sunucuya çıktığında aynı
port'ların HTTP konuşan bir karşılayıcısı yazılıyor; application katmanı
değişmiyor (ADR-0045 §3).

### 2 · Tablolar Katalog'un şemasında

```
  catalog
    products · items · product_categories · category_settings
    marketplace_categories      <- pazaryeri agaci
    category_mappings           <- pazaryerleri arasi eslesme
    category_changes            <- degisiklik defteri
```

[ADR-0016](../../../docs/02-architecture/adr/tr/0016-veritabani.md) şema
sınırının modül sınırını takip ettiğini söylüyor; aynı ADR'de stok Katalog'un
içinde olduğu için `inventory` şeması hiç açılmamış. Pazaryeri ağacı da
Katalog'un içinde, o yüzden `category` şeması kapandı.

**Neden ayrı şema değil.** Ayrı şemanın tek gerekçesi taşınabilirlikti. Ama
kod Katalog'da, tablo başka şemada olursa Katalog kendi dışındaki bir şemadan
okumuş olur — ADR-0016'nın yasakladığı şey tam bu. Taşınacak tablolar zaten
adlarından belli.

### 3 · Ağaç seviye seviye, arama depoda

Ekran yalnız bulunduğu seviyeyi istiyor. Her kategori "altında kategori var
mı" bilgisini taşıyor; uç kategori bu bilginin yokluğu.

Arama kurulumda yapılamaz çünkü kurulumda ağaç yok. Arama metni servise
gidiyor, servis eşleşen kategorileri **tam yoluyla** dönüyor — kullanıcı
sonucu görünce nerede olduğunu anlıyor.

**Neden diğerini seçmedik.** Ağacı kurulumda kopyalamak (gecelik senkron)
aramayı yerelleştirir ve servis kapalıyken çalışmaya devam ederdi. Ama her
kurulumda on binlerce satır kopya, her kurulumda ayrı tazelik sorunu ve
eşleşme tablosunun da kopyalanması demek. Kaynağı tek yerde tutmak, kopyayı
senkronda tutmaktan basit.

### 4 · Değişiklik defteri ve "son görülen nokta"

Senkron ağaçları karşılaştırıp farkı deftere yazıyor. Defter artan sıralı; her
kaydın bir sırası var.

Kurulum "şu sıradan sonrasını ver" diyerek soruyor. `Okudum, kapat` o sırayı
kurulum tarafında ilerletiyor. Böylece aynı değişiklik ikinci kez
gösterilmiyor ve bilgi kurulumun kendi verisinde duruyor.

Etkilenen ürün sayısı **serviste değil kurulumda** hesaplanıyor: servis kimin
hangi ürünü olduğunu bilmiyor, bilmemeli.

**Neden diğerini seçmedik.** "Son senkronun farkı" diye tek bir liste tutmak
daha basit olurdu. Ama iki senkron arasında uygulamayı hiç açmayan kullanıcı
ilk farkı kaçırırdı. Sıralı defter, kurulumun ne zaman baktığından bağımsız
çalışıyor.

### 5 · Ürün iki kategori alanı taşıyor, biri aktif

Üründe iki ayrı bağ duruyor: sistem kategorisi ve akıllı kategori. Hangisinin
sorulduğunu ve gösterildiğini aktif mod belirliyor.

Kullanıcı yine tek kategori seçiyor — ikilik ekranda değil, veride.

**Neden diğerini seçmedik.** Tek alan tutup mod değişiminde dönüştürmek daha
az kolon olurdu. Ama dönüşüm kayıplı: iki ağacın karşılığı birebir değil ve
yanlış eşleşen bir kategori sessizce oturur. İki alan, mod değişimini geri
alınabilir bir iş yapıyor.

### 6 · Trendyol kategori çekicisi sipariş karşılayıcısından ayrı

Sipariş modülündeki `trendyol.go` sipariş uçlarını konuşuyor ve satıcı
kimlik bilgileriyle çalışıyor. Kategori ağacı satıcıdan bağımsız.

Karşılayıcılar birbirini import etmiyor; kategori çekici servisin kendi
`infrastructure/trendyol/` klasöründe duruyor. Ortak olan yalnız
`pkg/httpclient`.

**Neden diğerini seçmedik.** Var olan karşılayıcıya kategori metotları eklemek
kod tekrarını önlerdi. Ama iki modülü birbirine bağlardı ve kategori çekimi
satıcı kimliği olmadan çalışamaz hâle gelirdi.

## Risks / Trade-offs

**Servis kapalıyken akıllı modda ürün eklenemez** → Kabul edilen bedel.
Sessiz boş liste yerine açık hata gösteriliyor; kullanıcı neden
ekleyemediğini biliyor. Yerel çalışmada bu risk pratikte yok.

**Her seviye bir istek — yavaş gezinme** → Seviye başına birkaç yüz satır.
Yerel çalışmada ağ yok. Uzak çalışmada bir seviye cevabı kurulum tarafında
kısa süre saklanabilir; bu optimizasyon sonraya bırakılıyor.

**Eşleşme tablosu eskir** → Pazaryerleri kategori ekliyor; eşleşmesi olmayan
uç kategoriler çıkıyor. Ekran bunu eşleşmemiş olarak işaretliyor, gizlemiyor.
Tablonun tazelenmesi ayrı bir iş.

**İki kategori alanı kafa karıştırabilir** → Ekranda tek alan görünüyor;
ikinci alan yalnız mod geri alınabilsin diye var. Ürün listesinde hangi modun
kategorisinin gösterildiği aktif moda bağlı.

**Servis `modules/` altında ama context değil** → Yanlış okunursa dokuz
context'e onuncusu eklenmiş sanılır. ADR-0044 bu ayrımı yazacak: servis bir
veri kaynağı, iş alanı değil.

## Migration Plan

1. `category` şeması ve tabloları açılır; servis boş çalışır.
2. Trendyol ağacı ilk kez çekilir. Bu çekimde değişiklik defteri **yazılmaz**;
   ilk ağaç "değişiklik" sayılmaz.
3. Eşleşme verisi yüklenir.
4. Kaynak ayarı eklenir; varsayılan **sistem kategorisi** olur — var olan
   kurulumların davranışı değişmez.
5. Ürüne akıllı kategori alanı eklenir, boş olarak.
6. Masaüstüne ayar penceresi ve akıllı mod ekranı girer.

**Geri alma:** Kaynak ayarı sistem kategorisine çevrilir. `catalog` tarafında
hiçbir veri kaybolmaz; `category` şeması dursa da kimse sormaz.

## Open Questions

- Senkronun sıklığı. Günlük mü, haftalık mı? Pazaryerlerinin kategori ağacı
  sık değişmiyor; sıklık davranışı değiştirmiyor, yalnız ayar.
- Uzak çalışmada kurulumun kendini nasıl tanıttığı. Uzak karşılayıcı yazılırken
  kararlaşacak; port bu bilgiyi taşımıyor.
