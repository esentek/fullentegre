# ADR-0046 — Kategori eşleşmesi bir özniteliğin değerine bağlı olabilir

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-13
- **Karar sahibi:** Yazılım geliştirici
- **Karar türü:** mimari
- **Değişen maddeler:** Yok. [ADR-0044](0044-kategori-kaynagi.md) §7'yi
  (eşleşmenin yüklenen veri olması) genişletir, hiçbir maddesini düşürmez.
  [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md)'in dört maddesi de
  yürürlüktedir.
- **İlgili:** [ADR-0044](0044-kategori-kaynagi.md), [ADR-0045](0045-kategori-kaynagi-katalogun-icinde.md), [ADR-0016](0016-veritabani.md), [ADR-0036](0036-guvenlik-tabani.md), [ADR-0037](0037-kod-ve-belge-dili.md)

## Bağlam

### Ürün eklerken kategori nasıl seçiliyor

Bir ürünü sistem üzerinden pazaryerlerine açarken kategori seçimi normalde şöyle
yürür: önce sistem kategorisi seçilir, sonra her pazaryerinin kategorisi ayrı
ayrı seçilir. Trendyol kategorisi seçilir, Hepsiburada kategorisi seçilir, n11
kategorisi seçilir, Pazarama kategorisi seçilir. Her birinin uç kategorisi tek
tek elle bulunur.

Klasik uygulamalarda bunun daha akıllı bir çözümü var: önce sistem kategorisi
seçilir, sonra arka plandaki yapay zekâ o sistem kategorisine en uygun pazaryeri
kategorisini seçer.

Burada kullanılan yöntem bu ikisinden de farklı. Her Trendyol kategorisi ana
kategori olarak alınmış ve her pazaryerinin Trendyol'a karşılık gelen en uç
kategorisi önceden tasarlanmış. Bu eşleşme daha önce kullanılan bir sistemde
kurulmuş; oradaki veri buraya aktarıldı. Kullanıcı yalnız Trendyol ağacından uç
kategoriyi seçiyor, diğer pazaryerlerinin kategorisi eşleşmeden geliyor
([ADR-0044](0044-kategori-kaynagi.md) §1).

### Eşleşme her zaman bire bir değil

Aktarılan veri 3361 uç kategorinin tamamını kapsıyor. Ama bu kategorilerin
hepsinde kaynak uç kategorinin **tek** bir hedef karşılığı yok.

Bazı kategorilerde hedef pazaryeri, kaynağın tek kategoride tuttuğu şeyi bir
özniteliğin değerine göre birden fazla kategoriye bölüyor. Kaynak ağaçta
"Şapka" tek bir uç kategori; hedef pazaryerinde "Erkek Şapka" ve "Kadın Şapka"
diye iki ayrı uç kategori var. Hangisinin doğru olduğu ürünün Cinsiyet
özniteliğine bağlı.

Bu durum 144 uç kategoride görülüyor ve on beş ayrı öznitelik sürüyor:
Cinsiyet, Form, İç Materyal, Boy, Boyut, Eldiven Tipi, Film Tarzı, Gitar Tipi,
Kağıt Boyutu, Kapasite, Kask Tipi, Ağırlık, Mevsim, Mont Tipi, Bisiklet Tipi.

Üç ayrı alt durum var:

1. **Öznitelik değeri hedefi belirliyor.** Değer biliniyorsa doğru uç kategori
   kesin. 128 kategori böyle.
2. **Hedef pazaryerinde karşılığı yok.** Kaynak "Unisex" değerini sunuyor, hedef
   pazaryeri unisex uç kategorisi tutmuyor. Burada doğru cevap yok; seçim
   kullanıcıya bırakılmak zorunda.
3. **Kaynak ayrımı hiç sunmuyor.** Hedef pazaryeri bölüyor ama kaynak o bilgiyi
   öznitelik olarak tutmuyor. Örnek: hedef pazaryeri yapbozu parça sayısına
   göre bölüyor, kaynakta parça sayısı özniteliği yok. Sekiz kategori böyle ve
   her biri için eşleştirmeyi kuran kişi serbest metin bir uyarı yazmış.

### Mevcut tablonun tutamadığı

`catalog.category_mappings` tablosunun anahtarı
`(kaynak pazaryeri, kaynak kategori, hedef pazaryeri)`. Bu anahtar bir kaynak uç
kategoriye hedef pazaryeri başına **tek** satır veriyor. Yukarıdaki üç durumun
hiçbiri bu anahtara sığmıyor:

- Koşullu eşleşmeler yazılamıyor, çünkü öznitelik ve değer için yer yok.
- Çözüm durumu yazılamıyor, çünkü durum alanı yok. Hedefi olmayan bir satırla
  hedefi kesin olan bir satır ayırt edilemiyor.
- Uyarı metni yazılamıyor.

Veri yüklenirken bu üç grup dışarıda kaldı. Dışarıda kalmayan ama tehlikeli olan
bir grup daha var: koşullu kuralı olup kaynak veride tek satırı bulunan on beş
kategori. Bunlar tabloya **varsayılan** değerleriyle girdi; kuralları
giremediği için sistem o satırın bir varsayılan olduğunu bilmiyor ve
özniteliğe göre değişmesi gerektiğini söyleyemiyor. Yanlış kategoriye ilan
açılması bu satırlarda sessizce olur.

## Karar

### 1 · Eşleşme bir özniteliğin değerine bağlı olabilir

Eşleşmenin anahtarı
`(kaynak pazaryeri, kaynak kategori, hedef pazaryeri, öznitelik, öznitelik değeri)`
olur. Öznitelik ve değer alanları boş bırakılabilir; boş olan satır koşulsuz
eşleşmedir.

Öznitelik kimliği kaynak pazaryerinin kendi öznitelik kimliğidir, bizim
uydurduğumuz bir ad değil. Değer kimliği de aynı şekilde kaynağın kendi değer
kimliğidir. Çeviri yapılmaz: ürün formu zaten o kimliklerle çalışıyor, araya
bir eşleme daha koymak ikinci bir hata kaynağı olurdu.

### 2 · Koşullu kuralı olan kategoride koşulsuz satır yalnız varsayılandır

Bir kaynak uç kategorinin hem koşulsuz satırı hem koşullu satırları olabilir.
Bu durumda koşulsuz satır **varsayılan** sayılır, kesin cevap sayılmaz.

Öznitelik değeri bilindiğinde koşullu satır kazanır. Değer bilinmiyorsa
varsayılan gösterilir ve hangi özniteliğin doldurulması gerektiği yazılır.

Varsayılanın kesin cevaptan ayırt edilmesi bu ADR'nin asıl sebebidir. Ayırt
edilmezse sistem yanlış kategoriyi doğru gibi gösterir ve hata ilan açılana
kadar görünmez.

### 3 · Her eşleşme satırı bir çözüm durumu taşır

Durum dört değerden biri:

| Durum | Anlamı |
|---|---|
| `resolved` | Hedef uç kategori kesin |
| `default` | Hedef bir varsayılan; öznitelik doldurulunca değişebilir |
| `unavailable` | Hedef pazaryerinde bu değerin karşılığı yok |
| `manual` | Hedef belirlenemiyor, kullanıcı seçecek |

`unavailable` ve `manual` satırlarının hedef kategorisi boş olabilir. Boş hedef
"eşleşme yok" demek değil, "cevabın olmadığı biliniyor" demek; ikisi ekranda
ayrı görünür.

### 4 · Uç kategori serbest metin uyarı taşıyabilir

Kaynak uç kategorisi başına bir uyarı metni tutulur. Uyarı eşleşmeyi
değiştirmez, yanına yazılır.

Bu metin hesaplanamaz; eşleştirmeyi kuran kişinin yazdığı bilgidir ve başka
hiçbir yerden türetilemez. Uyarısı olan kategoride eşleşme `resolved` olsa bile
ekran uyarıyı gösterir.

### 5 · Öznitelik değeri gelmeden eşleşme kesinleşmez

Ürün kaydedilirken koşullu eşleşmesi olan bir kategori seçilmişse ve gereken
öznitelik değeri gelmemişse eşleşme kesinleşmez. Bu durumda ürün kaydı
reddedilmez; eşleşme `default` durumuyla saklanır ve ekran hangi özniteliğin
beklendiğini yazar.

Reddetmek, [ADR-0044](0044-kategori-kaynagi.md) §9'daki "kaynağa ulaşılamazsa
ürün kategorisiz bırakılmaz" kuralının tersi olurdu: orada sorun kaynakta,
burada eksik olan kullanıcının henüz girmediği bir alan. Kullanıcıyı ürünü
kaydetmekten alıkoymak yerine ne eksik olduğu söylenir.

### 6 · Migration boş tablo kurar, veri dosyadan gelir

Şema adımı yalnız tabloyu ve kolonları kurar. Eşleşmenin kendisi, çözüm
durumları ve uyarı metinleri şema adımının içinde durmaz; kurulum verisi olarak
dosyadan yüklenir ([ADR-0044](0044-kategori-kaynagi.md) §7).

Dosya biçimi `modules/catalog/seed/README.md` içinde tanımlıdır. Yükleme
tekrarlanabilir: aynı dosya ikinci kez yüklendiğinde kayıt çoğalmaz.

## Neden diğerleri değil

### Koşullu eşleşmeyi ayrı bir tabloya koymak

Kaynak sistemde eşleşme ve koşullu kural iki ayrı tabloda duruyordu. Burada tek
tabloda birleştirildi çünkü ikisi aynı soruyu cevaplıyor: "bu kaynak
kategorinin bu pazaryerindeki karşılığı ne". İki tablo olsaydı her sorgu iki
tabloyu birleştirmek zorunda kalır, hangisinin kazandığı kuralı da sorgunun
içine gömülürdü.

Tek tabloda boş öznitelik alanı koşulsuz satırı zaten ayırıyor ve sıralama
kuralı tek satırlık: önce değeri tutan satır, yoksa koşulsuz satır.

### Cinsiyete özel bir kolon açmak

Durumların çoğunu Cinsiyet sürüyor, bu yüzden `gender` diye bir kolon açmak akla
geliyor. Açılmadı: veri on beş ayrı öznitelik taşıyor ve Cinsiyet onlardan
yalnız biri. Cinsiyete özel kolon, kalan on dört özniteliği ya dışarıda
bırakırdı ya da her biri için yeni bir kolon açmayı gerektirirdi.

### Ürüne hangi hedef kategorinin kullanılacağını elle yazdırmak

Kullanıcı her pazaryeri için uç kategoriyi kendi seçseydi koşullu eşleşmeye hiç
gerek kalmazdı. Bu, bu ADR'nin baştaki bağlamında anlatılan birinci yöntem ve
zaten bırakılmış olan yöntem: dört pazaryeri için dört ayrı ağaçta uç kategori
aramak, ürün eklemeyi tek tek elle yapılan bir işe çeviriyor.

### Eksik kalan 136 kategoriyi boş bırakmak

Eşleşmesi yazılamayan kategorileri boş bırakmak tabloyu değiştirmeden çalışırdı.
Bırakılmadı çünkü bu kategoriler giyim ve ayakkabı dallarında yoğunlaşıyor —
yani en çok ilan açılan yerde. Boş bırakmak, eşleşmenin olduğu veriyi
kullanmamak demek olurdu.

### Varsayılanı kesin cevap gibi göstermek

On beş kategori zaten varsayılan değerleriyle tabloda duruyor ve sistem onların
varsayılan olduğunu bilmiyor. Bu hâliyle bırakmak en ucuz yoldu. Bırakılmadı
çünkü sessiz yanlış, görünür eksikten kötü: eksik kategoriyi kullanıcı ekranda
görüp elle seçer, yanlış kategoriyi göremez.
