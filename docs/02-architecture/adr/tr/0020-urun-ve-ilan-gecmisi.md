# ADR-0020 — Ürün ve ilan geçmişi

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici
- **Değişen madde:** Tablo ve tip adı →
  [ADR-0041](0041-katalog-kalem-modeli.md). `catalog.product_history` yerine
  `catalog.item_history`, `Product` yerine `Item`. Aşağıdaki gövdede eski adlar
  duruyor; düzeltilmiyor. **Bu ADR'nin kararı — geçmiş denetim izi değil domain
  verisi, iki ayrı tabloya bölünür, iki fiyat alanı tutulur, sapma tespit edilir
  ve eski değere dönülebilir — yürürlüktedir.**
- **İlgili:** [ADR-0010](0010-domain-olayi.md), [ADR-0016](0016-veritabani.md), [ADR-0023](0023-senkronizasyon.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Bağlam

İki ihtiyaç var ve ikisi de aynı veriye dayanıyor.

**Birinci ihtiyaç:** kullanıcı bir ürüne tıkladığında geçmişini görmek istiyor —
fiyatı ne zaman değişti, başlığı kim değiştirdi, pazaryeri güncelleme talebini
onayladı mı. Pazaryeri panellerinde bu bilgi var; uygulamada da olması gerekiyor.

**İkinci ihtiyaç:** satıcı kampanya dönemlerinde doğrudan pazaryeri panelinden
fiyat değiştiriyor. Uygulamadaki fiyat artık gerçeği göstermiyor. Satıcı bunu
görmek ve gerekirse eski fiyata dönmek istiyor.

İkinci ihtiyaç birincisinden türüyor: eski fiyata dönebilmek için eski fiyatın
saklanmış olması gerekiyor.

İki şeyin karıştırılmaması gerekiyor. Toplu bir işin ilerleme durumu (yüzde,
toplam / bitti / başarılı / hatalı) geçmiş değil, o anlık bir rapor. Geçmiş,
kalıcı ve sorgulanabilir bir kayıt.

## Karar

**Bu bir denetim izi değil, domain verisi.** Kullanıcı görüyor, yönetici
denetimi için tutulmuyor. Dolayısıyla verinin sahibi modülün kendi şemasında
([ADR-0016](0016-veritabani.md)) duruyor ve aggregate yazıyor.

İki tabloya bölünüyor, çünkü iki ayrı şey:

```
catalog.product_history    başlık, açıklama, barkod, görsel
                           ürünün kendi bilgisi, pazaryerinden bağımsız

listing.listing_history    fiyat, stok, satışta/kapalı
                           satıcı × pazaryeri × ürün başına
                           aynı ürünün Trendyol fiyatı ile n11 fiyatı ayrı satırlar
```

Satır içeriği:

| Alan | İçerik |
|---|---|
| `zaman` | değişikliğin olduğu an |
| `kim` | kullanıcı adı; pazaryerinden gelen kayıtlarda pazaryeri adı |
| `islem` | sabit listeden bir değer |
| `eski` | önceki değer |
| `yeni` | sonraki değer |

`islem` alanı **kod sabiti**, serbest metin değil:

```
price_changed · title_changed · description_changed · stock_changed
update_requested · marketplace_approved · marketplace_rejected
changed_on_marketplace
```

Serbest metin yasağının gerekçesi: aynı iş bir yerde `fiyat_degisti`, başka
yerde `price_update` yazılırsa geçmiş aranamaz hale geliyor. Go tarafında
ölçülen kaynakların ortak uyarısı bu.

Kayıt **değişiklikle aynı transaction'da** yazılır. Yarısı yazılmış geçmiş
olmaz.

### İlanda iki fiyat

Sapmayı görünür kılmak için tek fiyat alanı yetmiyor:

```
target_price      bizim istediğimiz — panelden girilen
observed_price    pazaryerinde şu an ne yazıyor
observed_at       bu bilgi ne zaman okundu
```

Tek alan tutulursa ya ne istendiği ya gerçek kaybediliyor.

Sapma tespiti ürün senkronunda ([ADR-0023](0023-senkronizasyon.md)) yapılıyor:

```
1  pazaryerinden fiyat ve stok oku  ->  observed_price'a yaz
2  observed_price != target_price  VE  bekleyen gönderimimiz yok mu?
   -> biz yapmadık, panelden değiştirilmiş
   -> listing.listing_history'ye "changed_on_marketplace" satırı
   -> ilan SAPMALI işaretlenir, panelde uyarı
```

İkinci adımdaki koşul önemli: biz fiyat gönderdiğimizde pazaryeri hemen
uygulamıyor. O aralıkta `observed_price != target_price` oluyor ama bu sapma değil. Gönderim
"bekliyor" işaretlenir ve sapma kontrolü bekleyen ilanlara bakmaz.

### Geri dönüş

Geçmiş yalnız bir liste değil, geri dönüş kaynağı:

```
10 Mart 09:00   Ahmet      price_changed           100,00 -> 120,00
14 Mart 11:00   Trendyol   changed_on_marketplace  120,00 ->  95,00  [SAPMA]

kullanıcı "eski fiyata dön" der
   -> geçmişten önceki target_price okunur (120,00)
   -> yeniden pazaryerine gönderilir
```

## Neden diğerleri değil

### `api/` katmanında genel bir ara katman (middleware)

İlk önerilen çözüm buydu, geri alındı. Her yazma isteğini (`POST`, `PUT`,
`DELETE`) tek yerde yakalıyor, unutulamıyor. Ama kaydettiği şey "ne istendi"
(`{"fiyat": 120}`), istenen şey ise "eski 100 → yeni 120". Geri dönüş için eski
değer gerekiyor ve ara katman onu bilmiyor.

İkinci sorun: sapma tespitine hiç yardım etmiyor. Pazaryerinde yapılan bir
değişiklik uygulamaya HTTP isteği olarak gelmiyor.

### Domain olaylarından türetmek

Olaylara abone tek bir yazıcı ([ADR-0013](0013-event-bus.md)). Anlamlı kayıt
üretiyor ve yazıcı tek yerde olduğu için unutulması zor.

Reddedilme gerekçesi: domain olayları kullanıcı kimliğini taşımıyor
([ADR-0010](0010-domain-olayi.md)) ve taşımamalı — kimin yaptığı olayı
ilgilendirmiyor. Kullanıcıyı olaya eklemek domain'e bir sunum kaygısı
sokuyor. Aggregate eski ve yeni değeri zaten biliyor, geçmiş satırını doğrudan
yazmak daha az dolambaçlı.

### Yönetici denetim izi (kim, ne zaman, hangi IP)

Ayrı bir `denetim` şeması, tüm olaylara abone bir yazıcı. Bir süre kararın
parçasıydı, sonra kapsam dışı bırakıldı: uygulama satılacak, geçmişi kullanan
kişi uygulamayı kullanan satıcının kendisi. Denetleyen bir yönetici rolü yok.

Kullanıcı adı yine kaydediliyor ama gizli değil — geçmiş listesinde görünüyor.

### Veritabanı tetikleyicisi (trigger) ile gölge tablo

`AFTER UPDATE` tetikleyicisinin eski satırı bir geçmiş tablosuna kopyalaması.
Unutulması imkânsız. Bedeli: iş mantığı veritabanına kayıyor, kullanıcı kimliği
tetikleyiciye ulaşmıyor, ve her kolon değişikliği geçmiş satırı üretiyor —
anlamlı işlem adı yok.

### Event sourcing

Gerekçe [ADR-0007](0007-zengin-domain.md) içinde.

## Sonuçlar

**İyi yönü**

- Kullanıcı ürüne tıkladığında tek bir zaman çizgisi görüyor: kendi yaptıkları
  ve pazaryerinin cevapları aynı listede akıyor.
- Sapma görünür; satıcı panelden yapılan değişikliği farkediyor.
- Eski fiyata dönmek mümkün, çünkü eski değer saklı.

**Bedeli**

- Geçmiş yazımı aggregate metotlarına ek sorumluluk getiriyor; unutulması
  mümkün ve bunu zorlayan bir mekanizma yok.
- İki tablo iki ayrı modülde; ürünün tam geçmişini göstermek için arayüzün iki
  kaynaktan okuyup birleştirmesi gerekiyor.
- `target_price` ve `observed_price` ayrımı her fiyat okuyan kodun hangisini
  istediğine karar vermesini gerektiriyor.
- Geçmiş tabloları büyüyor; sık fiyat değiştiren bir satıcıda hızla şişiyor.

**Koda bırakılan**

- "Bekleyen gönderim" durumunun ne kadar süre sonra zaman aşımına uğrayacağı.
  Pazaryeri hiç uygulamazsa ilan sonsuza kadar "bekliyor" kalmamalı.
