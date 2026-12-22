# 05 · Ortak dil sözlüğü

> Son güncelleme: 6 Aralık 2026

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

Yedi kelime birden fazla şeyi anlatıyor. Bunlar sözlüğün asıl işi.

### ürün

Üç ayrı şey. Üçü ayrı kayıt, aralarında tek bir ortak tanım yok.

| Context | Ne demek | Kodda |
|---|---|---|
| `Katalog` — kalem | Dükkana giren şeyin kendisi: ad, stok kodu, birim, özellik, bileşen satırı, eldeki miktar | `Item` |
| `Katalog` — ürün | SATTIĞIMIZ şeyin kaydı: satış başlığı, açıklama, satış fiyatı, kategori. Bir ya da birkaç kaleme miktarıyla bağlı | `Product` |
| `Listeleme` | O ürünün tek bir kanaldaki hâli: fiyat, adet, kanal kimliği, yayın durumu | `Listing` |

Sınırı geçerken: bir `Item` kaydına iki `Product` bağlanabilir — aynı mal iki ayrı adla satılıyor.
Bir `Product` dört kanala çıkarsa dört `Listing` doğar. "Bu ürün satışta mı?" sorusunun kanal
söylenmeden cevaplanamamasının sebebi bu.

**Ürünün stoğu yoktur.** Ürün kaydında stok alanı tutulmaz ve ürüne ayrı hareket defteri
açılmaz; stok bağlı kalemlerin defterinden okunur
([ADR-0043](../../../02-architecture/adr/tr/0043-urun-kaydi.md)).

`StockItem` kod adı düştü ve yerini `Item` aldı
([ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md)). `Product` de o ADR'de
düşmüştü; ürün ayrı bir kayıt olunca geri geldi
([ADR-0043](../../../02-architecture/adr/tr/0043-urun-kaydi.md)). Ürün kaydı olmayan kalem de
dükkanda duran bir şeydir: numune, kesme bıçağı, bobin.

### ana kalem · kalem türü · ürün kategorisi

Üçü de "gruplama" gibi duruyor ve karıştırılması veriyi bozuyor.

| Terim | Kodda | Neyi gruplar | Stok taşır mı |
|---|---|---|---|
| ana kalem | `ItemGroup` | Depodaki kalemleri. "A4 Kağıt" altında üç marka top | **Evet** — altındakilerin ana kalem cinsinden toplamı |
| kalem türü | `ItemType` | Hiçbir şeyi. Kalemin maliyetinin nereye bineceğini söyler; dört değer | Hayır |
| ürün kategorisi | `ProductCategory` | Sattığımız ürünleri. "Temizlik › Çöp Poşeti" | Hayır |

Aynı bobin `35cm Poşet Bobini` ana kaleminde durur, türü `üretim bileşeni`dir ve ürün olarak
`Temizlik › Çöp Poşeti` kategorisinde satılır. Üçü birbirinden bağımsızdır.

Ürün kategorisi iki kaynaktan gelebilir ([ADR-0044](../../../02-architecture/adr/tr/0044-kategori-kaynagi.md)):
**akıllı kaynak** açıkken ağaç pazaryerinin kendi ağacıdır ve eşlenmez;
**sistem kaynağı** açıkken ağacı kurulum kendisi kurar. Ana kalem hiçbir
durumda pazaryerine eşlenmez.

### kalem

İki context'te iki ayrı şey. Birbirine çevrilmez.

| Context | Ne demek | Kodda |
|---|---|---|
| `Katalog` | Dükkana giren her şey; tek kayıt tipi | `Item` |
| `Sipariş` | Siparişteki tek bir satır: hangi ilan, kaç adet | `OrderLine` |

İkisi aynı şeye bakmıyor: Katalog'daki kalem dükkanda duran bir şey, siparişteki kalem bir
taahhüdün satırı. Konuşurken hangisi olduğu söylenmezse `sipariş kalemi` yazılır.

### al-sat

İki ayrı şey ve birbirine karıştırılması veriyi bozuyor.

| Terim | Ne demek | Nereden okunur |
|---|---|---|
| `al-sat bileşeni` (`ResaleGood`) | Kalem **türü**: hazır alınıp doğrudan satılan mal. Maliyeti satılan malın maliyetine biner | kalemin `item_type` alanı |
| reçetesi olmayan kalem | Kalem **üretilmemiş**, hazır gelmiş | bileşen satırının yokluğu |

İkisi bağımsızdır. Al-sat bileşeni türündeki bir kalemin reçetesi olabilir — gelen mala etiket
yapıştırmak bir reçete satırıdır. Üretim bileşeni türündeki bir kalemin reçetesi hiç olmayabilir —
dışarıdan alınan bobinin reçetesi yoktur ama ürünün içine girer.

Tür maliyetin nereye bindiğini söyler; reçetenin varlığı kalemin üretilip üretilmediğini söyler
([ADR-0042](../../../02-architecture/adr/tr/0042-al-sat-kalem-turu.md)).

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

`Stok` ve `Üretim` ayrı context olmadığı için terimleri de burada
([ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md)).

| Terim | Kodda | Tanım |
|---|---|---|
| kalem | `Item` | Dükkana giren her şey: satılan mal, üretime giren malzeme, sarf, makine parçası. Tek kayıt tipi; "ham madde / mamul" ayrımı yok |
| kalem türü | `ItemType` | Kalem tükendiğinde maliyetin nereye bindiği. Dört değer; kalemin ne olduğunu söylemez ve başka hiçbir alanını kısıtlamaz |
| üretim bileşeni | `ProductionComponent` | Ürünün içine giren kalem türü |
| al-sat bileşeni | `ResaleGood` | Hazır alınıp doğrudan satılan kalem türü; maliyeti satılan malın maliyetine biner ([ADR-0042](../../../02-architecture/adr/tr/0042-al-sat-kalem-turu.md)) |
| sarf bileşeni | `FulfillmentConsumable` | Siparişi hazırlarken tükenen, ürünün içinde olmayan kalem türü |
| işletme bileşeni | `OperatingSupply` | Üretimi mümkün kılan, hiçbir ürünün içine girmeyen kalem türü |
| birim | `UnitOfMeasure` | Stoğun tutulduğu ölçü. Kalem başına tek tanedir ve her çıkışta tam ölçülebilen birimdir |
| stok kodu | `StockCode` | Kalemin bizdeki tekil kodu; zorunlu |
| özellik | `Attribute` | Hiçbir şey tüketmeyen bilgi; anahtar : değer çifti, değeri boş olabilir |
| bileşen satırı | `ComponentLine` | Bir kalemin hangi kalemden, ne kadar, hangi birimde tükettiği |
| satır notu | `ComponentNote` | Bir bileşen satırına yazılan serbest açıklama; miktarın neden o kadar olduğunu anlatır |
| reçete | `BillOfMaterials` | Bir kalemin bileşen satırlarının tamamı. Özyinelemeli; aynı bileşen birçok kaleme girebilir |
| hareket | `StockMovement` | Eldeki miktarı değiştiren her olay: giriş, çıkış, fire, sayım farkı. Sebebini taşır |
| fiş | `StockDocument` | Birden çok hareketin ortak başlığı: tür, tarih, tedarikçi, irsaliye numarası. Hareket tek başına yazılmaz, bir fişin satırıdır |
| fiş türü | `StockDocumentKind` | Fişin ne olduğu: mal girişi, çıkış, fire, sayım. Satırların yönünü ve istenen alanları belirler |
| ters hareket | `ReversingMovement` | Yanlış girilmiş bir hareketi kapatan, aynı miktarı karşı yönde taşıyan yeni hareket. Eski hareket üstüne yazılmaz |
| üretim kaydı | `ProductionRecord` | Bileşen satırlarının işletildiği olay; o günkü reçetenin kopyasını saklar. Kendi ekranı yoktur: reçetesi olan kaleme mal girişi yapılınca fişin içinden doğar |
| varyant | `ProductVariant` | Satılan birim. Aynı ürünün 38 ve 39 numarası ayrı varyanttır: kendi barkodu, kodu, fiyatı ve stoğu olur. Her ürün en az bir varyant taşır |
| ürün sahibi | `ProductOwner` | Malın kimin olduğu: firma ya da ürünü listelememiz için veren başka bir iş ortağı. Kurulumun firmasını söyleyen alandan ayrıdır ([ADR-0048](../../../02-architecture/adr/tr/0048-katalog-firmanin-ilan-saticinin.md)) |
| grup kodu | `GroupCode` | Bir ürünün varyantlarını kanalda tek ilan kartında toplayan kod. Sistem üretir, bir kez üretilir ve değişmez; değişirse kart bölünür |
| hazır alındı | `BoughtReady` | Reçetesi olan bir kalemin o girişte üretilmediğini, tedarikçiden hazır alındığını söyleyen işaret. İşaretliyse bileşen düşülmez |
| fason | `Subcontracting` | Bir kalemin dışarıda işlenmesi: katlama, boyama, kesim, dikim |
| fire | `Scrap` | İşleme sırasında kaybolan, hiçbir kaleme dönüşemeyen kısım |
| sayım | `StockCount` | Eldeki miktarın elle sayılıp kayıtla karşılaştırılması |
| kritik stok | `LowStockThreshold` | Altına düşüldüğünde uyarı doğuran miktar |
| varyant | `Variant` | Aynı kalemin renk, beden gibi ayrışan hâli; kendi barkodu olur. Kalem modeliyle ilişkisi ADR-0041'de koda bırakıldı |
| barkod | `Barcode` | Kalemin değiştirilemeyen tanımlayıcısı |
| raf | `ShelfLocation` | Kalemin depoda durduğu yerin adı; tek depo varsayımında düz bir metin, bakiyeyi bölmez |
| satın alma linki | `PurchaseUrl` | Kalemin tedarikçideki ya da üreticideki sayfasının adresi |
| varsayılan tedarikçi | `DefaultSupplier` | Kalemin genellikle alındığı tedarikçi; fiş açılırken hazır gelir. Kalemin sabit tedarikçisi DEĞİLDİR, gerçek tedarikçi hareketin alanıdır |
| satıcı stok kodu | `SellerSku` | Kanala gönderilen kod; `stok kodu`ndan türer, bazı kanallarda değiştirilebiliyor |
| kategori eşleştirme | `CategoryMapping` | Bir pazaryerinin uç kategorisinin başka bir pazaryerindeki karşılığı. Hazır veri olarak yüklenir, çalışırken hesaplanmaz |
| uç kategori | `LeafCategory` | Altında başka kategori bulunmayan kategori. İlan ancak uç kategoriyle açılır; ürün yalnız uca bağlanır |
| kategori kaynağı | `CategorySource` | Kategori ağacının nereden geldiği. İki değer: akıllı kategori servisi ve sistem kategorisi. Aynı anda biri açıktır |
| kategori değişikliği | `CategoryChange` | Pazaryeri ağacında senkronla bulunan ekleme, silme ya da ad değişikliği. Deftere yazılır, kurulum okumadığını öğrenir |

Eski `Katalog` ve `Stok` listelerinden sekiz terim düştü. Nereye gittikleri:

| Düşen terim | Nereye gitti |
|---|---|
| ürün `Product` | `kalem` `Item` |
| stok kalemi `StockItem` | `kalem` `Item` — aynı şeyin iki adıydı |
| bileşen `Component` | `bileşen satırı` — kalemin kendisi değil, iki kalem arasındaki bağ |
| yarı mamul `SemiFinishedGood` | kendi bileşen satırları olan ve başka bir kaleme giren `kalem`; ayrı tip değil |
| al-sat ürün `ResaleProduct` | bileşen satırı olmayan `kalem`. **Dikkat:** bu, `al-sat bileşeni` türüyle aynı şey değil — biri reçetenin yokluğu, öteki maliyet sınıfı |
| sarf malzemesi `Consumable` | `sarf bileşeni` türü |
| ürün ambalajı `ProductPackaging` | `üretim bileşeni` türü — satılan şeyin parçası |
| sevkiyat ambalajı `ShippingPackaging` | `sarf bileşeni` türü — tek kaleme bağlanamaz |

#### Hareket türleri

`MovementKind`. Hareketin niçin doğduğunu söyler; yönünü de türü belirler.

| Tür | Kodda | Yön | Nereden doğar |
|---|---|---|---|
| açılış | `Opening` | giriş | Kalem açılırken başlangıç miktarı girilirse |
| mal girişi | `GoodsReceipt` | giriş | Mal Girişi fişi |
| çıkış | `Issue` | çıkış | Çıkış fişi |
| fire | `Scrap` | çıkış | Fire fişi |
| sayım | `CountAdjustment` | iki yön | Sayım fişi; fark kadar yazılır |
| üretim girişi | `ProductionOutput` | giriş | Mal Girişi fişinin reçeteli satırı — üretilen kalem |
| üretim tüketimi | `ProductionConsumption` | çıkış | Aynı satırın reçetesindeki bileşenler |
| satış | `Sale` | çıkış | Sipariş; elle girilmez |
| ters kayıt | `Reversal` | kapattığının tersi | Ters hareket ya da ters fiş |

#### Fire ve çıkış sebepleri

`MovementReason`. Kapalı liste; sonunda `diğer` ve yanında serbest not var.
Kapalı olmasının sebebi fire analizi — serbest metinde aynı sebep beş yazımla
girilir ve gruplanamaz. `diğer` olmasının sebebi ise listede olmayan bir
sebebin kaydı engellememesi.

| Fiş türü | Sebepler |
|---|---|
| fire | yırtık `Torn` · bozuk `Defective` · makine hatası `MachineFault` · son kullanma `Expired` · diğer `Other` |
| çıkış | numune `Sample` · iç kullanım `InternalUse` · hasar `Damaged` · diğer `Other` |

`diğer` seçilirse serbest not zorunludur; listedeki bir sebep seçilirse not
istenmez.

### Listeleme

| Terim | Kodda | Tanım |
|---|---|---|
| ilan | `Listing` | Bir ürünün tek bir kanaldaki satış kaydı |
| kanal | `SalesChannel` | Satışın yapıldığı yer: pazaryeri, site, dükkân, toptan |
| kategori özellik listesi | `CategoryAttributes` | Seçilen kategoriye göre kanalın doldurulmasını istediği alanlar |
| onay süreci | `ApprovalProcess` | İlanın kanal tarafından incelendiği aşama |
| revize | `RevisionRequired` | İlanın düzeltilip yeniden gönderilmesini gerektiren onaylanmama hâli |
| satışa kapatma | `Delisting` | İlanın satıştan çıkarılması; bir kısmı geri alınabiliyor |
| kanal yayını | `ChannelPublication` | Bir varyantın bir kanala hangi değerlerle gideceği: barkod, satıcı kodu, fiyatlar, stok, KDV. Her alan ya ortaktan türetilmiştir ya elle yazılmıştır |
| türetilmiş değer | `DerivedValue` | Ortak değerden kanalın kuralıyla hesaplanmış alan. Ortak değer değişince yeniden hesaplanır |
| elle yazılmış değer | `OverriddenValue` | Kullanıcının o kanal için ayrıca yazdığı alan. Ortak değer değişse de korunur |
| aktarım şablonu | `TransferTemplate` | Bir satıcının bir kanalda kullandığı gönderim ayarları: kargo firması, depo adresleri, hazırlık süresi, desi. Satıcı ve kanal başına tanımlanır |
| varyant ekseni | `VariantAxis` | Kanalın varyant yapan olarak işaretlediği öznitelik; beden, renk, numara gibi. Kanal başına ve kategori başına değişir |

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

Sırada kodun kendisi var. Sözlüğün kod adları doğrudan oraya geçiyor: `Item`, `Listing`,
`Order`, `Shipment`, `BusinessPartner`. Bir sınıf adı bu sözlükte yoksa ya sözlük eksiktir ya
o sınıf gereksizdir.
