# 01 · Big Picture Event Storming

> Son güncelleme: 23 Kasım 2026

Bu klasör big picture event storming'in tamamını barındırır: işin bugünkü hâlinin olay
dökümünü, bu olayların tek zaman çizgisinde birleştirilmesini ve olay kümelerinden aday
sınırların çıkarılmasını. Döküm, işin yazılım olmadan, pazaryeri panelleri üzerinden ve elle
yürüyen hâlini anlatır.

> [!IMPORTANT]
> `01-akislar/` altındaki dosyalar uçtan uca iş akışlarıdır, sınırlandırılmış bağlam
> (bounded context) değildir. Dosya adı sınır adı değildir: `01-pazaryeri-satisi.md` diye bir
> dosyanın olması, "Pazaryeri Satışı" diye bir context olacağı anlamına gelmez. Gerekçesi
> aşağıda, *Akış ile sınır aynı eksende değil* başlığındadır.

## Yapı

```
01-event-storming/
├── 01-event-storming.md               bu dosya — yöntem ve aşama haritası
├── 01-akislar/                        aşama 1 · kaotik döküm
├── 02-zaman-cizgisi/                  aşama 2 · tek yüzey
└── 03-kumeler-ve-pivotal-olaylar/     aşama 3 · aday sınırlar
```

Numaralar okuma sırasını gösterir, başka bir anlam taşımaz. Aralık ayrılmaz, yer tutulmaz;
sırası gelmeyen klasör önceden açılmaz.

## Akışlar

Liste kapalı değil; iş öğrenildikçe akış eklenir.

| # | Akış | Durum |
|---|---|---|
| 1 | [Pazaryeri satışı](01-akislar/01-pazaryeri-satisi.md) | Dökümü yapıldı |
| 2 | [Web sitesi satışı](01-akislar/02-web-sitesi-satisi.md) | Dökümü yapıldı |
| 3 | [Toptan satış](01-akislar/03-toptan-satis.md) | Dökümü yapıldı |
| 4 | [Perakende satış](01-akislar/04-perakende-satis.md) | Dökümü yapıldı |
| 5 | [Kendi ürününün satış kanallarına çıkarılması](01-akislar/05-urunun-pazaryerlerine-cikarilmasi.md) | Dökümü yapıldı |
| 6 | [Stok değişimi — bileşenli ürün, fason, al-sat](01-akislar/06-stok-degisimi.md) | Dökümü yapıldı |
| 7 | [Dropshipping](01-akislar/07-dropshipping.md) | Dökümü yapıldı |
| 8 | [Müşteri ve tedarikçi kaydı](01-akislar/08-musteri-ve-tedarikci-kaydi.md) | Dökümü yapıldı |
| 9 | [Müşterinin tanınması](01-akislar/09-musterinin-taninmasi.md) | Dökümü yapıldı |
| 10 | Fatura | Şimdilik ele alınmıyor |

## Bu döküm nasıl toplandı

Event storming normalde bir odada, duvara yapıştırılan post-it'lerle yapılır. Uzaktan
yapıldığında paylaşılan bir çevrimiçi pano kullanılır; bu iş için en çok Miro (hazır
EventStorming şablonları vardır), Mural (kolaylaştırıcı kontrolleri ve oylama) ve FigJam
tercih edilir. Her iki durumda da yüzey tektir, katılımcılar aynı anda aynı yüzeye bakar.

Burada oda da pano da yok. Döküm iki kişilik bir soru-cevapla toplandı: işi bizzat yürüten
kişi anlattı, karşı taraf duyduğunu geri anlatıp eksik ve çelişkili yerleri işaretledi.
Yüzeyin yerini markdown dosyaları, post-it'in yerini tablo satırları tutuyor.

Bu yöntemin bilinen eksiği, her şeyin aynı anda görülememesi. Aşama 2 bu eksiği gidermek için var.

## Neden akışlara bölündü

Döküm konuşarak toplandığı için bölmek gerekti. Bölmenin iki pratik faydası var: kapsamın
atlanmaması ve her oturumun yönetilebilir kalması. Tek dosyaya dökülen yüzlerce olay ne
okunabilir ne denetlenebilir olurdu.

Bölme bir modelleme kararı değildir. Akış dosyaları, sonraki aşamada tek yüzeye taşınacak
notların geçici olarak durduğu yerlerdir.

## Akış ile sınır aynı eksende değil

Bir akış zaman boyunca ilerler: ne oldu, sonra ne oldu. Bounded context ise dil ve sorumluluk
boyunca ayrılır: hangi kelime nerede hangi anlama geliyor, kararı kim veriyor. Bu iki eksen
birbirini kesmez, çaprazlar. Bir akış birkaç sınırdan geçebilir, bir sınır birkaç akışa
hizmet edebilir.

Bunun en görünür işareti tekrar eden olaylardır. `stok düştü`, `kargo kodu oluştu`,
`fatura kesildi` gibi olaylar birden fazla akışta çıkacak. Aynı olayın birçok akışta
görünmesi, o olayın tek bir akışa değil ortak bir sınıra ait olduğunu gösterir. Bu yüzden
akışlar arasındaki tekrar temizlenmez, aşama 3'ün girdisi olarak bırakılır.

Aşama 3 için bir kontrol maddesi: bir context tam olarak bir akışa birebir oturuyorsa
gerekçesi aranır, olduğu gibi kabul edilmez. Yoksa bulunan şey sınır değil, baştan yapılan
bölmenin kendisi olur.

## Üç aşama

| Aşama | Ne yapılır | Nerede | Durum |
|---|---|---|---|
| **1 · Kaotik döküm** | Olaylar geçmiş zamanda, akış akış dökülür | `01-akislar/` | Bitti |
| **2 · Zaman çizgisi** | Tüm akışların olayları tek yüzeye taşınır, tekrarlar eşleşir, boşluklar görünür | [`02-zaman-cizgisi/`](02-zaman-cizgisi/02-zaman-cizgisi.md) | Yazıldı |
| **3 · Kümeleme** | Olay kümeleri ve pivotal olaylar çıkar, aday sınırlar belirir | [`03-kumeler-ve-pivotal-olaylar/`](03-kumeler-ve-pivotal-olaylar/03-kumeler-ve-pivotal-olaylar.md) | Yazıldı |

Aşama 2 yeni bir döküm değil: aşama 1'de akış akış toplanmış olayların zamana göre
dizilmesidir. Bu yüzden aşama 2'ye geçildiğinde akış dosyalarını kurcalamak tavsiye edilmez —
dizilecek malzeme oradan gelir.

Ama olaylar kronolojik sıraya girdiğinde akışları hazırlarken gözden kaçan şeyler görünür hâle
gelir: bir evrenin arasında eksik kalmış bir olay, iki akışta farklı adla yazılmış tek bir iş,
ya da başka bir olayın içinde zaten duran gereksiz bir satır. Bunlar fark edildiğinde
düzeltilir; aşama 2 bu yüzden aynı zamanda bir denetim adımıdır.

**Düzeltme tek yerde kalmaz.** Zaman çizgisinde yapılan her ekleme, çıkarma ve ad değişikliği
akış dosyalarına da uygulanır. İki belge aynı olay kümesini anlatır; biri akışa göre, diğeri
zamana göre dizer. Aralarında fark oluştuğu an ikisi de güvenilmez hâle gelir.

Aşama 3'ün çıktısı, sıradaki belgenin girdisi olur:
[subdomain sınıflandırması](../02-subdomain-siniflandirma/02-subdomain-siniflandirma.md).

## Olay nedir, ne değildir

Olay, işte olup bitmiş bir şeydir ve geçmiş zaman kipinde yazılır. İşlem adı, ekran adı ya da
veri adı olay sayılmaz:

| Olay | Olay değil | Çünkü |
|---|---|---|
| `kargo etiketi yazdırıldı` | `etiket yazdırma` | İşlemin adı, olup bitmiş bir şey değil |
| `sipariş iptal edildi` | `sipariş yönetimi` | Ekran adı |
| `paket teslim alındı` | `sipariş listesi` | Veri adı |

Olaylar sırasız dökülür. Akış dosyalarındaki başlık grupları okumayı kolaylaştırmak içindir,
zaman çizgisi değildir.

Bugün elle yapılan bir iş yarın FullEntegre tarafından yapılacak olsa bile listeden çıkmaz.
Olay aynı kalır, yalnızca onu doğuran taraf değişir.

Belirsiz ya da riskli yerler her akış dosyasının sonundaki **Hot spot'lar**
başlığında toplanıyor. Çözüm fikirleri hiçbir yere yazılmıyor: bu klasör işin bugünkü hâlini
anlatıyor, ne yapılacağına tasarım ve spec aşamasında karar veriliyor.

## Olay tablosu ve olayı kim doğurdu

Akış dosyalarındaki her olay tablosu üç sütunludur:

| Olay | Kim | Sıklık |
|---|---|---|
| Sipariş pazaryerinde oluştu | pazaryeri | çok sık |
| Sipariş görüldü | biz | çok sık |
| Kargo etiketleri yazdırıldı | biz | çok sık |
| Paket müşteriye teslim edildi | kargo firması | çok sık |
| Müşteri iade talebi oluşturdu | müşteri | nadiren |

| Sütun | Ne yazar |
|---|---|
| **Olay** | Olup bitmiş tek bir şey, geçmiş zaman kipinde. Aktör, yer ve koşul buraya yazılmaz. |
| **Kim** | Olayı doğuran taraf. Kapalı bir liste: `biz`, `müşteri`, `pazaryeri`, `site`, `kargo firması`, `kargo servisi`, `fatura entegrasyonu`, `satıcı`, `tedarikçi`, `fasoncu`, `patron`. |
| **Sıklık** | `çok sık` ya da `nadiren`. Olayın her gün mü yoksa arada bir mi yaşandığını gösterir. |

Zaman çizgisinde `Sıklık` sütunu yoktur; orada olayın yeri sırayla verilir, tekrar sayısıyla
değil. Diğer iki sütun iki belgede de aynıdır.

`Kim` sütununda `biz` dışındaki her satır firmanın kontrolünde olmayan bir olayı anlatır. Bu
ayrım aşama 3'te işe yarayacak: dışarıdan gelen olay yoğunluğu çoğu zaman bir sınırın
işaretidir.

## Olay satırlarında pazaryeri adı geçmez

Her pazaryerinin davranışı farklıdır: biri sipariş onayı ister, biri istemez; birinde kargo
kodu sipariş düşer düşmez doğar, birinde paket hazırlanınca. Bu farklar kural değil,
varyasyondur.

FullEntegre tek bir pazaryerinin modelini kanon kabul etmeyecek. Bu yüzden olay satırları
pazaryeri adı içermez, "bazı pazaryerleri" diye yazılır. Davranış farkları her akışın
**Varyasyonlar** başlığında toplanır; gerektiğinde açıklama metninde örnek olarak pazaryeri
adı anılabilir.

## Kaynak ve güvenilirlik

Döküm, işi bizzat yürüten kişinin anlattığına dayanır. Hiçbir olay varsayımla eklenmez; her
satırın arkasında söylenmiş bir cümle vardır.

Anlatılanlar gözlemdir, spesifikasyon değildir. Bilinmeyen yerler uydurulmaz, her akış
dosyasının **Açık sorular** başlığına yazılır. Belgeler yaşar: iş öğrenildikçe olay eklenir,
açık soru kapanır, yanlış anlaşılan satır düzeltilir.
