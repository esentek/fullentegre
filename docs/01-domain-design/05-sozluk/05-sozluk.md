# 05 · Ortak dil sözlüğü

> Son güncelleme: 25 Kasım 2026

Bir önceki belge, [context map](../04-context-map/04-context-map.md), sınırların arasından neyin
geçtiğini çizmişti. Geçen şey veri değil, kelime: `Sipariş` `Kargo`'ya bir paket veriyor, `Katalog`
`Listeleme`'ye bir ürün veriyor. Bu belge o kelimelerin tek tanımını yazıyor.

Sorulan soru şu: **bir kelime hangi sınır içinde ne demek, ve sınırı geçerken neye dönüşüyor.**

---

## 1 · Sözlük niçin var

Ortak dil, aynı kelimenin bir sınır içinde herkes için aynı şeyi anlatmasıdır — konuşurken,
yazarken ve kodda. Tanımın yazılı olmasının sebebi anlaşmazlık çıkmasını önlemek değil;
anlaşmazlığın **nerede** olduğunu görünür kılmak.

Bizde bu iş zorunlu, çünkü dört pazaryeri, bir site ve onlarca tedarikçi aynı şeye ayrı isimler
veriyor. Çeviri yapmazsak hepsinin kelimesi aynı anda modelin içinde yaşamaya başlar — context
map'in `ACL` koyduğu her yer tam olarak bunu engellemek için var.

---

## 2 · Sözlük nasıl okunur

Her madde üç şey söylüyor: **tanımı**, **hangi context'te geçerli olduğu**, ve **koddaki adı**.
Kod adları İngilizce; konuşma dili Türkçe kalıyor, çünkü iş Türkçe konuşuluyor ve kelimeyi
değiştirmek ortak dili bozar.

Tek kural var: **bir kelime iki context'te iki ayrı şey anlatıyorsa, iki ayrı maddedir.** Ortak
bir üst tanım aranmaz, çünkü böyle bir tanım iki tarafı da yanlış anlatır.

---

## 3 · Aynı kelime, ayrı anlamlar

Dört kelime birden fazla şeyi anlatıyor. Bunlar sözlüğün asıl işi.

### ürün

Üç ayrı şey. Üçü ayrı madde, aralarında tek bir ortak tanım yok.

| Context | Ne demek | Kodda |
|---|---|---|
| `Katalog` | Ne sattığımızın tarifi: ad, açıklama, görsel, barkod, varyant | `Product` |
| `Listeleme` | O tarifin tek bir kanaldaki hâli: fiyat, adet, kanal kimliği, yayın durumu | `Listing` |
| `Stok` | Rafta duran fiziksel kalem; kaç adet olduğu sorulabilen şey | `StockItem` |

Sınırı geçerken: bir `Product` dört kanala çıkarsa dört `Listing` doğar, ama `StockItem` tektir.
"Bu ürün satışta mı?" sorusunun kanal söylenmeden cevaplanamamasının sebebi bu.

### listeleme ve ilan

`Listeleme` eylemin ve context'in adı; `ilan` o eylemin ürettiği kayıt.

| Terim | Ne demek | Kodda |
|---|---|---|
| listeleme | Bir ürünü bir kanalda satışa açma işi | `Listing` (context) |
| ilan | O işin ürettiği kayıt: ürün + kanal + fiyat + adet | `Listing` (aggregate) |

`ilan` kelimesi akış dosyalarının hiçbirinde geçmiyor; iş bu kayda ayrı bir isim vermemiş, çünkü
bugün böyle bir kayıt tutulmuyor — bilgi doğrudan panele giriliyor. Kelime bu adımda kondu.

### dropshipping

Zıt iki rol için kullanılıyor ve hangisi olduğu söylenmeden yazılmaz.

| Rol | Ne demek | Kodda |
|---|---|---|
| alan taraf | Firmanın tedarikçiden stoksuz mal alması | `DropshipSourcing` |
| veren taraf | Firmanın satıcıya stoksuz mal vermesi | `DropshipFulfillment` |

İkisi ayrı context'te: alan taraf `Stoksuz tedarik`, veren taraf `Sipariş`.

### paket ve gönderi

Aynı kutunun iki aşaması. İki ayrı context'in iki ayrı kaydı.

| Terim | Context | Ne demek | Kodda |
|---|---|---|---|
| paket | `Sipariş` | Bir siparişin hangi kalemlerinin aynı kutuya gireceği | `Package` |
| gönderi | `Kargo` | O paketin taşıyıcıya verilmiş hâli: etiket, takip kodu, taşıyıcı | `Shipment` |

Sınırı geçerken: `Sipariş` paketi veriyor, `Kargo` ondan bir gönderi doğuruyor. Bir sipariş
birden fazla pakete bölünebiliyor, her paket kendi gönderisini doğuruyor.

---

## 4 · Terimler

Context'e göre. Tanımlar akış dosyalarından geliyor; kod adları bu adımda kondu.

### Katalog

| Terim | Kodda | Tanım |
|---|---|---|
| ürün | `Product` | Ne sattığımızın tarifi; kanaldan bağımsız |
| varyant | `Variant` | Aynı ürünün renk, beden gibi ayrışan hâli; kendi barkodu olur |
| barkod | `Barcode` | Ürünün değiştirilemeyen tanımlayıcısı |
| satıcı stok kodu | `SellerSku` | Satıcının kendi verdiği kod; bazı kanallarda değiştirilebiliyor |
| kategori eşleştirme | `CategoryMapping` | Bizim kategorimizin bir kanaldaki karşılığının bulunması |
| reçete | `BillOfMaterials` | Bir ürünün hangi bileşenlerden kaç adet gerektirdiği |

### Listeleme

| Terim | Kodda | Tanım |
|---|---|---|
| ilan | `Listing` | Bir ürünün tek bir kanaldaki satış kaydı |
| kanal | `SalesChannel` | Satışın yapıldığı yer: pazaryeri, site, dükkân, toptan |
| kategori özellik listesi | `CategoryAttributes` | Seçilen kategoriye göre kanalın doldurulmasını istediği alanlar |
| onay süreci | `ApprovalProcess` | İlanın kanal tarafından incelendiği aşama |
| revize | `RevisionRequired` | İlanın düzeltilip yeniden gönderilmesini gerektiren onaylanmama hâli |
| satışa kapatma | `Delisting` | İlanın satıştan çıkarılması; bir kısmı geri alınabiliyor |

### Stok

| Terim | Kodda | Tanım |
|---|---|---|
| stok kalemi | `StockItem` | Adedi sorulabilen her fiziksel şey |
| stok hareketi | `StockMovement` | Adedi değiştiren her olay: giriş, çıkış, kayıp, sayım farkı |
| bileşen | `Component` | Bir ürünün içine olduğu gibi giren kalem; kendi stoğu ayrı durur |
| yarı mamul | `SemiFinishedGood` | İşlendiğinde ürüne dönüşecek malzeme |
| fason | `Subcontracting` | Yarı mamulün dışarıda işlenmesi: katlama, boyama, kesim, dikim |
| fire | `Scrap` | Kesim ve işleme sırasında kaybolan, ürüne dönüşemeyen kısım |
| al-sat ürün | `ResaleProduct` | Hazır alınıp olduğu gibi satılan ürün; reçetesi yok |
| ürün ambalajı | `ProductPackaging` | Satılan şeyin parçası olan ambalaj |
| sevkiyat ambalajı | `ShippingPackaging` | Gönderi için tüketilen, tek ürüne bağlanamayan ambalaj |
| sarf malzemesi | `Consumable` | Operasyonda tüketilen, ürüne atfedilemeyen kalem |
| kritik stok | `LowStockThreshold` | Altına düşüldüğünde uyarı doğuran adet |
| sayım | `StockCount` | Raftaki adedin elle sayılıp kayıtla karşılaştırılması |

### Sipariş

| Terim | Kodda | Tanım |
|---|---|---|
| sipariş | `Order` | Bir müşteriye mal çıkışını doğuran taahhüt; hangi kapıdan girdiğine bakılmaz |
| sipariş kalemi | `OrderLine` | Siparişteki tek bir ürün ve adedi |
| paket | `Package` | Siparişin aynı kutuya giren kalemleri |
| termin süresi | `DispatchDeadline` | Kanalın siparişi kargoya vermek için tanıdığı süre; aşılırsa ceza kesilir |
| mikro ihracat | `MicroExport` | Yurt dışına giden sipariş tipi; fatura kesilmeden etiket yazdırılamaz |
| gönderim modeli | `FulfillmentModel` | Siparişin hangi iş modeliyle geldiği: yurt içi, mikro ihracat, pazaryeri aracılı. Pazaryerinden bağımsız; her kanal kendi bayrağını bu üç değere eşler |
| pazaryeri aracılı | `BrokeredSale` | Faturanın müşteriye değil pazaryerinin kendi şirketine kesildiği satış. Trendyol'da `is4P` bayrağı bunu söylüyor |
| ülke kodu | `CountryCode` | Siparişin gittiği ülkenin iki harfli kodu. Gönderim modelinden BAĞIMSIZ: mikro ihracat olmayan siparişin de ülke kodu farklı olabilir |
| iade | `Return` | Müşterinin aldığı malı geri göndermesi ve bedelinin dönmesi |
| kanal | `Channel` | Siparişin hangi kapıdan geldiği: pazaryeri, web sitesi, toptan, perakende. Sipariş context'inin içinde bir varyasyon; ayrı bir sınır değil |
| lokal durum | `LocalStatus` | Siparişin BİZİM defterimizdeki durumu: yeni, gönderime hazır, kargoda, teslim, iptal, iade. Pazaryerinin kendi durumundan ayrıdır ve onunla yan yana yaşar |
| kargo kodu | `CargoCode` | Pazaryerinin pakete verdiği kod. Taşıyıcının ürettiği `takip kodu` ile aynı şey değildir; pazaryerine göre sipariş düşer düşmez ya da paket hazırlandıktan sonra oluşur |

### Kargo

| Terim | Kodda | Tanım |
|---|---|---|
| gönderi | `Shipment` | Taşıyıcıya verilmiş paket |
| takip kodu | `TrackingNumber` | Gönderiye ait, taşıyıcının ürettiği numara |
| kargo firması | `Carrier` | Paketi fiziksel olarak taşıyan taşıyıcı |
| kargo servisi | `ShippingProvider` | Birden çok kargo firmasını barındıran, fiyat toplayıp etiket üreten aracı |
| etiket | `ShippingLabel` | Pakete yapıştırılan, taşıyıcının okuduğu belge |

### İş ortakları

| Terim | Kodda | Tanım |
|---|---|---|
| iş ortağı | `BusinessPartner` | İş ilişkisi olan her kişi ya da kurum; firma kendisi de bir iş ortağıdır |
| rol | `BusinessPartnerRole` | Bir iş ortağının konumu; bir iş ortağı aynı anda birkaç rol taşıyabilir |
| sahip | `Owner` | Kurulumu yapan firmanın kendisi; faturada düzenleyen iş ortağı, API bağlantılarının asıl sahibi |
| müşteri | `Customer` | Firmadan mal alan iş ortağı rolü |
| tedarikçi | `Supplier` | Firmaya mal veren iş ortağı rolü |
| satıcı | `Seller` | Firmanın ürününü kendi kanal hesabında listeleyen iş ortağı rolü; aynı zamanda müşteridir |
| kanal satıcı adı | `ChannelSellerName` | Bir iş ortağının kanallardaki mağazalarının sistemde toplandığı tek ad. Aynı iş ortağının mağaza adı her kanalda farklı olabildiği (ad alınmışsa değiştirilmek zorunda kalındığı) için gerekiyor; sipariş paneli gruplamayı unvana değil bu ada göre yapar |
| toptan müşteri | `WholesaleCustomer` | Son müşteri dışında firmadan tedarik eden iş ortağı rolü |
| cari hesap | `CurrentAccount` | Bir iş ortağının borç ve alacağının tutulduğu kayıt |

### Hesap bağlantıları

| Terim | Kodda | Tanım |
|---|---|---|
| kanal hesabı | `PlatformAccount` | Bir satıcının bir kanaldaki hesabı |
| erişim seviyesi | `AccessLevel` | O hesapta firmanın neyi yapabildiği |

### Stoksuz tedarik

| Terim | Kodda | Tanım |
|---|---|---|
| XML tedarikçisi | `XmlSupplier` | Ürün kataloğunu XML olarak yayınlayan toptancı |
| bayilik | `DealershipAgreement` | Tedarikçiyle kurulan, dönemsel ücrete dayalı satış ilişkisi |
| bayiye özel link | `DealerFeedUrl` | Tedarikçinin yalnızca o bayiye tanımladığı XML adresi |
| tedarikçi kategorisi | `SupplierCategory` | Tedarikçinin kendi kategori adı; kanal kategorisiyle ilgisi yok |
| dönemsel ücret | `SubscriptionFee` | Tedarikçiye erişim için ödenen bedel |

### Faturalandırma

| Terim | Kodda | Tanım |
|---|---|---|
| fatura | `Invoice` | Siparişin resmî belgesi |
| fatura entegrasyonu | `InvoicingGateway` | Faturayı kesen ve kanala gönderen dış uygulama |

### Kimlik

| Terim | Kodda | Tanım |
|---|---|---|
| kullanıcı | `User` | Uygulamaya giriş yapan kişi |
| yetki | `Permission` | Bir kullanıcının neyi yapabildiği |

---

## 5 · Dış sistemlerin kelimeleri

Her `ACL`'in işi bu tablodur. Dış sistem kendi kelimesini kullanır, biz kendi kelimemize
çeviririz; dışarının kelimesi sınırın içine girmez.

| Dışarıda | Bizde | Nerede çevriliyor |
|---|---|---|
| `listingId`, `productCode`, ürün kodu | `ilan` kimliği | `Listeleme` |
| işleme alma, paketleme, onaylama | siparişin **gönderime hazırlanması** | `Sipariş` |
| otomatik paketleme | kanalın siparişi kendiliğinden hazırlaması | `Sipariş` |
| kargo kodu (kanalın ürettiği) | `takip kodu` | `Kargo` |
| bağlı site | kargo servisindeki kanal tanımı | `Kargo` |
| tedarikçi barkodu | `barkod` | `Stoksuz tedarik` |
| cari kart, cari kayıt | `cari hesap` | `Faturalandırma` |

Aynı iş için kanaldan kanala değişen üç ad — işleme alma, paketleme, onaylama — tek kelimeye
iniyor. Bu, sözlüğün en çok iş gören satırı: bugün aynı işin üç adı olduğu için her panelde
ayrı düşünmek gerekiyor.

---

## 6 · Modele girmeyen kelimeler

Akış dosyalarında geçen bazı kelimeler bugünkü elle yürüyen işin adı. Çözülen şeyin kendisi
oldukları için modelde karşılıkları yok; sözlüğe sorun olarak girmeleri, terim olarak girmemeleri
gerekiyor.

| Kelime | Bugün ne demek | Niçin modele girmiyor |
|---|---|---|
| tur | Her satıcının her panelinin sırayla dolaşılması | Panellerin tek tek dolaşılması ortadan kalkıyor |
| toplama gruplaması | Etiketlerin masada elle ayrılması | Gruplama kayıttan türeyecek, kâğıttan değil |
| sipariş etiketi | Sipariş bilgisini müşteriye iletmek için basılan belge | Kargo etiketiyle karıştığı için kullanılmıyor |

---

## Sonraki adım

Domain tasarımı burada bitiyor. Elde altı belge var: işin ne olduğu, olay dökümü, subdomain'ler,
bounded context'ler, aralarındaki harita ve bu sözlük.

Sırada kodun kendisi var. Sözlüğün kod adları doğrudan oraya geçiyor: `Product`, `Listing`,
`StockItem`, `Order`, `Shipment`, `BusinessPartner`. Bir sınıf adı bu sözlükte yoksa ya sözlük eksiktir ya
o sınıf gereksizdir.
