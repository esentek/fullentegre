# 04 · Context map

> Son güncelleme: 24 Kasım 2026

Bir önceki belge, [sınırlandırılmış bağlamlar](../03-bounded-contexts/03-bounded-contexts.md),
on sınırın nereden geçtiğini söylüyordu. Ama sınırları bilmek yetmiyor: on context birbirinden
habersiz çalışmıyor, aralarında sürekli veri geçiyor. Bu belge o geçişleri çiziyor.

Sorulan soru şu: **hangi context hangisine ne veriyor, ve bu ilişki bozulduğunda kim kime uymak
zorunda kalıyor.**

---

## 1 · Context map nedir

Context map, bounded context'lerin arasındaki ilişkileri gösteren haritadır. Her bağ için üç şey
söyler: veri hangi yöne akıyor, iki taraftan hangisi diğerini değişmeye zorlayabiliyor, ve
aradaki temas hangi biçimde kuruluyor.

Haritanın işe yaradığı an, bir şeyin değiştiği andır. Bir context değiştiğinde kimin etkileneceğini,
kimin kime söz geçirebileceğini ve nerede savunma gerektiğini önceden söyler. Kod yazılmaya
başlandığında bu kararlar zaten verilmiş olur.

---

## 2 · Yön: upstream ve downstream

Her bağın bir yönü vardır. **Upstream** tarafı veriyi ya da modeli üreten, **downstream** tarafı
onu tüketen taraftır. Ölçü basit: upstream değişince downstream'in de değişmesi gerekiyorsa yön
doğru çizilmiştir.

Bizde en belirgin örnek `Katalog` ile `Listeleme`. Katalogdaki ürünün adı değişirse kanaldaki
ilan da değişmek zorunda; tersi doğru değil, ilanın pazaryerinde reddedilmesi katalog kaydını
etkilemiyor. Yani `Katalog` upstream, `Listeleme` downstream.

---

## 3 · Harita

Okun çıktığı uç upstream, girdiği uç downstream; `U` ve `D` harfleri bunu okun iki ucunda
tekrar söylüyor. Ok üzerindeki kutucuk ilişkinin tipini veriyor, tipler bir sonraki bölümde tek
tek açıklanıyor.

<img src="harita.svg" alt="On bounded context ve aralarındaki on altı bağ; her bağda upstream ve downstream uçları ile ilişkinin tipi" width="100%">

Haritanın sol üstünde `Kimlik` duruyor ve tek bir ok çıkıyor, çünkü on context'in hepsine aynı
şeyi veriyor; her birine ayrı ok çizmek haritayı okunmaz hâle getirirdi.

---

## 4 · İlişki tipleri

### Customer–Supplier

Upstream tarafın downstream'in ihtiyacını dikkate aldığı ilişkidir. Downstream istekte bulunur,
upstream karar verir; ama upstream, downstream'i kırmamakla yükümlüdür.

<img src="iliski-cs.svg" alt="Katalog upstream, Listeleme downstream, ilişki Customer–Supplier" width="520">

Katalogdaki ad ya da görsel değişirse ilan da değişmek zorunda, ama `Katalog` bu değişikliği
`Listeleme`'nin ilanı kırılmayacak biçimde vermekle yükümlü.

### Partnership

İki context'in karşılıklı bağımlı olduğu, birinin tek başına doğru çalışamadığı ilişkidir. Tek
yönlü bir "ben isterim, sen verirsin" ilişkisi değil; iki taraf birlikte planlanır ve birlikte
değişir.

<img src="iliski-p.svg" alt="Sipariş ile Stok arasında iki yönlü Partnership ilişkisi" width="520">

Sipariş stoğu düşürüyor, stok yetmediğinde sipariş iptal oluyor; ikisi aynı anda doğru olmak
zorunda, yoksa elde olmayan mal satılmış oluyor.

### Open Host Service ve Published Language

Bir context çok sayıda tüketiciye hizmet veriyorsa, her biriyle ayrı anlaşma yapmak yerine tek
bir **açık servis** yayınlar; o servisin konuştuğu ortak dile **published language** denir.
Herkes aynı kapıdan, aynı kelimelerle girer.

<img src="iliski-ohs.svg" alt="Kimlik upstream, on context'in hepsi downstream, ilişki Open Host Service ve Published Language" width="520">

`Kimlik` dışında `Hesap bağlantıları` ve `İş ortakları` da aynı konumda: üçü de tüketicisine göre
şekil değiştirmiyor, tek bir arayüz yayınlıyor.

### Conformist

Downstream tarafın, upstream'in modelini olduğu gibi kabul ettiği ilişkidir. Çevirmeye çalışmaz,
pazarlık da edemez; upstream ne diyorsa onu kullanır.

<img src="iliski-cf.svg" alt="Pazaryerinin etiket şablonu upstream, Kargo downstream, ilişki Conformist" width="520">

Bazı pazaryerleri kendi etiket şablonunu zorunlu kılıyor ve biz o şablonu olduğu gibi basıyoruz;
çevrilecek bir şey olmadığı için araya katman koymanın anlamı yok.

### Anti-Corruption Layer

Yabancı bir modelin kendi kelimelerini içeri sokmasını engelleyen çeviri katmanıdır. Ayrı bir
context değil, downstream context'in kenarında duran bir katmandır: domain bir **port** tanımlar,
her dış sistem için bir **adapter** o portu uygular, çeviri adapter'ın içinde olur.

<img src="iliski-acl.svg" alt="Pazaryeri API'si upstream, Listeleme downstream, arada anti-corruption layer" width="520">

Aynı şeye bir pazaryeri `listingId`, diğeri `productCode` diyor; çevirmeden içeri alırsak dört
pazaryerinin kelimesi aynı anda modelimizin içinde yaşamaya başlar.

### Kullanmadığımız iki tip

**Shared Kernel**, iki context'in ortak bir model parçasını paylaşmasıdır; her değişiklik iki
tarafı da bağladığı için sınırı zayıflatır. Bizde yok ve bilerek yok — `Sipariş` ile `Stok`
ortak bir tablo paylaşmak yerine birbirine mesaj geçiyor.

**Separate Ways**, iki context'in hiç konuşmamasıdır. Haritada tamamen kopuk bir çift yok; en
kenarda duran `Kimlik` bile hepsine değiyor.

---

## 5 · Dış sistemlerle temas

On context'in hepsi bizim. Pazaryeri, web sitesi, kargo servisi, fatura entegrasyonu ve
tedarikçi bizim değil: modellerini biz kurmuyoruz, değişiklik haberini bize sormadan veriyorlar.
Haritanın asıl savunma hattı burası.

<img src="harita-dis-temas.svg" alt="Beş dış sistem ve bunlara bakan beş context; her temasta bir anti-corruption layer" width="100%">

Beş context dışarıya bakıyor ve her birinin kendi ACL'i var: `Listeleme`, `Sipariş`, `Kargo`,
`Faturalandırma`, `Stoksuz tedarik`. İçeri bakan beşinde — `Katalog`, `Stok`, `İş ortakları`,
`Hesap bağlantıları`, `Kimlik` — ACL yok, çünkü dış dünyayla hiç temas etmiyorlar.

Kutucukların okun ortasında değil, context'in hemen dibinde durmasının sebebi bu: çeviri katmanı
iki tarafın ortasında duran bir anlaşma değil, bizim kendi kenarımıza koyduğumuz bir savunma.
Pazaryerinin ondan haberi bile yok.

`Kargo`'nun iki ayrı dış teması olması bir aksaklık değil, işin gerçeği: akış dökümünün bulgusu
da aynı şeyi söylüyor — *kargo iki ayrı yoldan çıkıyor, pazaryerinin kendi anlaşması ve aracı
kargo servisi.* İkisinin etiketi, takip kodu ve durum kelimeleri farklı; ikisi de bizim tek
`gönderi` kelimemize çevriliyor.

---

## 6 · Bağların tam listesi

| Upstream | Downstream | Tip | Ne akıyor |
|---|---|---|---|
| Kimlik | on context'in hepsi | `OHS / PL` | kim giriş yaptı, neye yetkisi var |
| Hesap bağlantıları | Listeleme, Sipariş, Kargo | `OHS` | hangi satıcı, hangi kanal, hangi erişim |
| İş ortakları | Sipariş, Faturalandırma | `OHS` | müşteri, tedarikçi, cari tanımı |
| Katalog | Listeleme | `C/S` | ilanın dayandığı ürün kaydı |
| Katalog | Stok | `C/S` | stok kaleminin bağlandığı kayıt |
| Stok | Listeleme | `C/S` | kanala yazılacak adet |
| Listeleme | Sipariş | `C/S` | gelen siparişteki kalem hangi ürün |
| Sipariş | Stok | `P` | satış düşürür, iptal geri ekler; stok yoksa sipariş iptal olur |
| Sipariş | Kargo | `C/S` | gönderilecek paket |
| Sipariş | Faturalandırma | `C/S` | faturalanacak satırlar |
| Sipariş | Stoksuz tedarik | `C/S` | tedarikçiye iletilecek sipariş |
| Kargo | Stoksuz tedarik | `C/S` | tedarikçiye verilecek kargo kodu |
| Stoksuz tedarik | Katalog | `C/S` | XML'den gelen ürünün katalog kaydı |
| Stoksuz tedarik | Listeleme | `C/S` | tedarikçiden gelen fiyat ve adet |

Kısaltmalar: `C/S` Customer–Supplier · `P` Partnership · `OHS` Open Host Service ·
`PL` Published Language · `ACL` Anti-Corruption Layer · `CF` Conformist.

---

## Sonraki adım

Harita, aynı kelimenin iki context arasında geçerken çevrilmesi gerektiğini söylüyor. Peki o
kelimelerin her sınır içindeki **tek tanımı** ne?

[`05-sozluk/`](../05-sozluk/05-sozluk.md) bunu yazacak. Kuyruktaki maddeler bu iki adımdan
çıktı: `ürün`ün üç ayrı anlamı, `listeleme` ile `ilan` ayrımı, `taraf` ile `rol`, `gönderi` ile
`paket`, ve `dropshipping` kelimesinin zıt iki rolde kullanılması.
