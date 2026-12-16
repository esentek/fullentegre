# ADR-0048 — Katalog firmanın, ilan satıcının

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-13
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** mimari
- **Değişen maddeler:** [ADR-0036](0036-guvenlik-tabani.md) §10 **kayıt
  sahipliği** yürürlüktedir ve düşmüyor. Değişen tek şey o maddedeki
  "satıcı kimliği" ifadesinin katalog kayıtlarında ne anlama geldiği:
  orada filtre **firma** kimliğidir. İlan, sipariş ve kanal hesabında
  filtre satıcı kimliği olmaya devam ediyor. §10 dışındaki 27 kural
  olduğu gibi yürürlüktedir.
- **İlgili:** [ADR-0036](0036-guvenlik-tabani.md), [ADR-0009](0009-aggregate.md), [ADR-0016](0016-veritabani.md), [ADR-0041](0041-katalog-kalem-modeli.md)

## Bağlam

### "Satıcı" bu sistemde iki ayrı şeye benziyor

Sözlükte **satıcı** (`Seller`) şöyle tanımlı: *firmanın ürününü kendi
kanal hesabında listeleyen iş ortağı rolü.* Yani satıcı firmanın kendisi
değil; firmanın malını kendi mağazasında satan taraf.

Uygulamada iki biçimde karşımıza çıkıyor ve ikisi de aynı çalışıyor:

- firmanın kendi birden fazla kanal hesabı (aynı firma, iki Trendyol
  mağazası)
- firmanın ürününü satan iş ortağı

İkisi de ürünün **sahipliğini değiştirmiyor.** Mal firmanın; satıcı onu
kendi vitrinine koyuyor.

### ADR-0036 §10 "satıcı kimliği" diyor

[ADR-0036](0036-guvenlik-tabani.md) §10 şunu söylüyor:

> KAYIT SAHİPLİĞİ: her sorguda satıcı kimliği filtresi.
> "id=5'i getir" değil, "bu satıcının id=5'ini getir".

Gerekçesi doğru ve güçlü: çok satıcılı bir sistemde satıcı A, URL'deki
kimliği değiştirip satıcı B'nin kaydını görebiliyor. Bu kural o açığı
kapatıyor ve kuralın kendisi tartışılmıyor.

### Ama katalog zaten satıcıya göre bölünmüyor

Veritabanı ölçüldü. Katalog şemasındaki on dört tablonun hepsinde
`seller_id` var: `items`, `products`, `product_items`, `component_lines`,
`stock_movements`, `units`, `brands` ve diğerleri.

Hepsi **tek bir değeri** taşıyor: `partners.business_partners` içindeki
**sahip** kaydını (rol `owner`). Yani kolon bugün fiilen "firma" demek.

Bu beklenen bir şey. Her kurulum tek bir firmaya ait ve dükkândaki mal o
firmanın. Bir kalemin "hangi satıcıya ait olduğu" sorusunun karşılığı yok;
kalem dükkâna girmiş bir mal.

### Ürün ekleme bu karışıklığı görünür kıldı

Ürün ekleme ekranı aynı ürünü birden çok satıcının kanal hesabına
göndermek üzere tasarlandı. Ürün satıcıya ait olsaydı aynı ürünün üç
satıcı için üç ayrı kaydı açılırdı: başlık değişince üç kez değiştirilir,
stok üç yerde sayılır, görseller üç kez yüklenirdi.

Ayrıca yeni bir ihtiyaç çıktı: **ürünün sahibi her zaman firma olmayabilir.**
Bir iş ortağı "şu ürünü sen listele" diye mal verebiliyor. O ürün dükkânda
fiziksel olarak bulunmuyor ama sisteme giriliyor ve kanallara gönderiliyor.

Bu, `seller_id`'den farklı bir sorunun cevabı: `seller_id` kurulumun
firmasını söylüyor, sahip malın kimin olduğunu.

## Karar

### 1 · Katalog kayıtlarında filtre firma kimliğidir

Ürün, varyant, kalem, kategori, marka, birim, stok hareketi ve üretim
kayıtlarında sorgu **firma** kimliğiyle çalışır.

Kural mekanik olarak değişmiyor: sorgu yine hiçbir zaman yalnız `id` ile
çalışmıyor, yine repository seviyesinde zorlanıyor, kimlik almayan bir
sorgu fonksiyonu yine yazılmıyor. Değişen tek şey o kimliğin **ne olduğu**.

### 2 · İlan, sipariş ve kanal hesabında filtre satıcı kimliğidir

İlan bir satıcının bir kanaldaki vitrinidir. Sipariş o vitrinden gelir.
Kanal hesabı o satıcıya aittir.

Bu kayıtlarda [ADR-0036](0036-guvenlik-tabani.md) §10 olduğu gibi
yürürlüktedir: satıcı A, satıcı B'nin ilanını ve siparişini göremez.

### 3 · Kolon adı değişmiyor

Katalog tablolarındaki `seller_id` kolonu olduğu gibi kalıyor.

Adı yanlış ama davranışı doğru. On dört tabloyu, bütün repository'leri,
bütün handler'ları ve bütün testleri yalnız adlandırma için elden geçirmek
kazancından büyük bir iş; üstelik her dokunulan satır yeni bir hata
ihtimali. Adın ne anlama geldiği bu kararda yazılı.

Kolonun yeniden adlandırılması gerekirse ayrı bir iş olarak, tek seferde
ve kendi testleriyle yapılır.

### 4 · Ürünün sahibi ayrı bir alandır

Ürün bir **sahip** taşır ve bu `seller_id`'den ayrı bir alandır:

| Alan | Sorusu | Değeri |
|---|---|---|
| `seller_id` | Hangi kurulumun kaydı | Her zaman firma |
| ürün sahibi | Mal kimin | Firma ya da başka bir iş ortağı |

Sahibi başka bir iş ortağı olan ürün dükkânda fiziksel olarak
bulunmayabilir.

### 5 · Kalem sahipliği bu kararın dışında

Kalem (`Item`) firmaya ait olmaya devam ediyor. Sahibi başka firma olan
ürünün depodaki karşılığının nasıl ele alınacağı — kalem açılacak mı,
açılacaksa stoğu ne olacak — ayrı bir kararda ele alınacak.

Bugünkü kural değişmiyor: ürün yalnız kendi firmasının kalemine bağlanır.

## Neden diğerleri değil

### `seller_id`'yi katalogdan tamamen silmek

Kolon tek değer taşıyor, yani bilgi taşımıyor; silmek teorik olarak doğru.

Ama silindiğinde kayıt sahipliği kuralı katalog için mekanizmasız kalırdı.
Bugün sorgular kimlik parametresi almak zorunda; kolon kalkarsa o zorunluluk
da kalkar ve "id=5'i getir" yazmak serbest hâle gelir. Kuralın kendisi
tartışılmıyordu, yalnız kimliğin ne olduğu.

İkinci sebep: ileride bir kurulumun birden fazla firma taşıması gerekirse
kolon yeniden lazım olur. Silip geri eklemek, yerinde bırakmaktan pahalı.

### Kolonu `owner_id` olarak yeniden adlandırmak

Doğru ad bu olurdu. Ama on dört tablo, onların repository'leri, SQL
sorguları, domain tipleri, handler imzaları ve testleri demek. Bu
change'in asıl işi ürün ekleme ekranı; adlandırma temizliği onun içine
sıkıştırılırsa ikisi de yarım kalır.

Ayrıca yeni ad da tam doğru olmaz: ürünün **sahibi** ayrı bir kavram
olarak geliyor ve `owner_id` ikisini karıştırırdı.

### Ürün sahibini ayrı bir tabloda tutmak

Sahip ürün başına tek değer; ayrı tablo bire-bir bir bağ demek olurdu.
Her okumada bir birleştirme daha, hiçbir kazanç yok.

### Sahibi başka firma olan ürünü ayrı bir kayıt tipi yapmak

[ADR-0041](0041-katalog-kalem-modeli.md) aynı soruyu kalem için çözmüştü:
dükkâna giren her şey tek kayıt tipi, tür bir alan. Aynı gerekçe burada da
geçerli — sahibi değişen şey ürünün kendisi değil, bir alanı.

## Sonuç

- Katalogdaki filtrenin firma kimliği olduğu yazılı hâle geldi; kod
  değişmiyor.
- Ürüne sahip alanı geliyor.
- [ADR-0036](0036-guvenlik-tabani.md)'nın 28 kuralı yürürlükte; §10'un
  katalogdaki okunuşu bu kararda.
