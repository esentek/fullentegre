# Tekil Ürün Ekle — ekran istekleri

Geliştiricinin kendi ekranından (daha önce kullanılan sistem) aktardığı
istekler. Her madde ekran görüntüsüyle verildi.

## 1 · Katlama ikonu
- [x] 1.1 Başlıkların yanındaki siyah üçgen kalkacak. Diğer sayfalardaki
      gibi küçük, düzgün bir ikon kullanılacak.

## 2 · Genel Bilgiler kutusu
- [x] 2.1 Birinci satır: **Ürün Başlığı + Kategori** yan yana. Başlık
      kutunun %75–80'ini kaplayacak.
- [x] 2.2 İkinci satır: **Ürün Sahibi + Marka**.
- [x] 2.3 **Etiketler bu kutudan kalkacak.** Etiket varyanta taşınıyor:
      her varyantın etiketi farklı.
- [x] 2.4 Kutular bir tık daha geniş.
- [x] 2.5 Ürün Açıklaması bir tık daha geniş/büyük.
- [x] 2.6 "Yapay Zekâ ile Oluştur" düğmesi: yanına parantez içinde
      **(yakında)**, tasarımı daha iyi.
- [x] 2.7 Ürün Görselleri başlığı biraz daha büyük; bırakma alanı
      kolonun ORTASINDA ve daha geniş; adres satırı onun altında.

## 3 · Kategori kutusu
- [x] 3.1 Kutuya TIKLAYINCA liste açılacak: üstte arama kutusu, altında
      kategoriler. Yazmadan da liste gelecek.
- [x] 3.2 Alt kategorisi olan satırda ▸ işareti olacak, tıklayınca içine
      inilecek.

## 4 · Ürün Kalemleri kutusu
- [x] 4.1 Mevcut açıklama kalkacak ("ürüne ayrı stok girilmiyor" YANLIŞ:
      gerçek stok varyantta giriliyor).
- [x] 4.2 Yerine: "Bu ürüne ait kalemler. Sipariş geldikçe hem bu ürünün
      gerçek stoğu hem de bağlı olduğu kalemlerin stokları düşecektir."
- [x] 4.3 "Yeni Kalem Oluştur" ile açılan kalem, dönüşte BU ürünün
      kalemleri arasına eklenecek.

## 5 · Form hâli korunacak
- [x] 5.1 Sayfadan çıkıp geri dönüldüğünde girilen her şey DURACAK.
- [x] 5.2 Yalnız kaydedildiğinde ("Sisteme Ekle" / "Pazaryerlerine Ekle")
      temizlenecek.

## 6 · Varyantlar
- [x] 6.1 Etiket kutusu varyantın ÜSTÜNDE: "Etiket" yazısı + kutusu.
- [x] 6.2 Altında tek satır: Sistem Kodu · Barkod · Satıcı Kodu ·
      İndirimsiz Fiyat (₺) · İndirimli Fiyat (₺) · Gerçek Stok ·
      KDV Oranı · **Ekle**.
- [x] 6.3 "Ekle"ye basılınca varyantın altında PAZARYERİ SATIRLARI
      açılacak: her pazaryeri kendi renginde, bir satırda Barkod ·
      Satıcı Kodu · İndirimsiz · İndirimli · Stok · KDV ve en sağda
      **Düzenle**.
- [x] 6.4 Her değerin yanında **ⓘ** olacak; ipucunda o pazaryerinin
      kuralı yazacak (neden değiştiği).
- [x] 6.5 Kanal kuralları GERÇEKTEN uygulanacak: satıcı kodunun sonuna
      pazaryeri eki (_ty, _hb, _n11, _pa), barkod pazaryerinin istediği
      biçime çevrilecek (ör. Hepsiburada on üç haneye tamamlıyor).
- [x] 6.6 **Kargonomi pazaryeri değil, listeden çıkacak.** Beşinci
      pazaryeri olarak İdeasoft yazılacak.

## 7 · Genel
- [ ] 7.1 Sayfa küçültme/yakınlaştırma (tarayıcıdaki gibi).

## 8 · İkinci turda gelenler (2026-12-14)

- [x] 8.1 Yapay Zekâ düğmesi pasif gri değil: kendi rengi var, tıklanıyor
      ve ne zaman geleceğini söylüyor.
- [x] 8.2 Kategori seçimi açılır PANEL oldu: üstte arama kutusu, altında
      kaynak adı, satırlar; alt kategorisi olanın sağında ok, içine
      inilince üstte "← Geri".
- [x] 8.3 Kart başlıkları bir tık büyüdü, katlama oku ince chevron.
- [x] 8.4 Her alanın ⓘ'si artık O PAZARYERİNİN KURALINI yazıyor; değer
      değişmese de duruyor. Kural metni kanalı uygulayan adaptörden
      geliyor (yeni uç: `GET /catalog/channel-rules`).
- [x] 8.5 Varyant pazaryeri satırları "bağlı pazaryeri yok" diyordu:
      sebebi arka uç konteynerinin bir derleme geride kalmasıydı
      (`sales_channel` alanı yoktu). Konteyner yenilendi.

## 9 · Üçüncü tur (2026-12-14 gece)

- [x] 9.1 Kategori paneli okunaklı değil: satırlar küçük, yazı küçük.
      Gönderilen tasarımdaki gibi olacak.
- [x] 9.2 Panel YALNIZ BİR KEZ açılıyor; ikinci tıklamada gelmiyor.
- [x] 9.3 Ürün sahibi kutusunun yazısı: "Bu ürünün sahibini seç".
- [x] 9.4 Pazaryeri satırlarının ve kutularının sol kenarındaki KALIN
      renkli çizgi kalkacak.
- [x] 9.5 Satırdaki kutular arasındaki boşluk artacak.
- [x] 9.6 Desteklenmeyen pazaryerleri (Amazon, İdefix, PttAVM, İdeaSoft)
      varyant satırı açmayacak; kapalı ve "yakında" yazacak.
- [x] 9.7 Barkod ve satıcı kodu O PAZARYERİNİN EKİYLE görünecek:
      Trendyol `_ty`, Hepsiburada `_hb`, n11 `_n11`, Pazarama `_pa`,
      Amazon `_an`, İdefix `_x`, PttAVM `_ptt`, İdeaSoft `_ide`.
      Hepsiburada barkodu ek almıyor, on üç haneye sıfırla tamamlanıyor.
- [x] 9.8 Değerler "Ekle" der demez TÜRETİLMİŞ hâliyle görünecek —
      kaydetmeyi beklemeden. Her alanın yanında ⓘ ve o pazaryerinin
      kuralı.
- [x] 9.9 Pazaryeri kutusu açılınca içinde ÇERÇEVELİ bir "KATEGORİ VE
      ÖZELLİKLER" kutusu olacak: kategori satırı (yol şeridiyle),
      altında Zorunlu Alanlar, altında Opsiyonel Alanlar. Satıcılar da
      kendi kutusunda.

## 10 · Dördüncü tur (2026-12-14 sabah)

Bu turun tamamının kökü TEK bir şeydi: arka uç konteyneri bir önceki
ikiliyi çalıştırıyordu. `product_upload`, `/catalog/channel-rules` ve
`/catalog/channel-preview` o ikilide hiç yoktu — dolayısıyla sekiz
pazaryerinin hepsi satır açıyor, hiçbir alan son ek almıyor ve ⓘ
hiçbir yerde görünmüyordu. Konteyner yeniden kuruldu.

- [x] 10.1 Kategori paneli bomboş satırlar çiziyor. Stil sayfasındaki
      `padding:9px` satır widget'ını yirmi altı pikselden YEDİ piksele
      indiriyor, yazı kırpılıyordu. Boşluk artık satırın kendi
      yerleşiminde. Testi piksel ölçüyor: satırın boyası sayılıyor,
      `QLabel::text()` dolu diye geçmiyor.
- [x] 10.2 Katlama okunun ucu başlıkla hizalı olacak. "⌄" karakterinin
      mürekkebi em kutusunun alt yarısında duruyordu. Ok artık
      çiziliyor; testi ikonun BOYALI PİKSELLERİNİN merkezini ölçüyor.
- [x] 10.3 Ürün açıklaması kutusu daha geniş. Form sütunu %80'den
      %93'e çıktı, kutunun yüksekliği 120–150 piksel oldu.
- [x] 10.4 Her pazaryerinin barkod ve satıcı kodu kutusunun yanında ⓘ
      ve o pazaryerinin kuralı. Kural metni kanal adaptöründen geliyor.
- [x] 10.5 Son ekler gerçekten uygulanıyor: değerler "Ekle" denince
      türetilmiş hâliyle geliyor.
- [x] 10.6 Bağlı olmayan pazaryerleri (Pazarama) ve ürün gönderimi
      yazılmamış olanlar (Amazon, İdefix, PttAVM, İdeaSoft) SÖNÜK
      satır açıyor: gri zemin, kapalı kutular, kapalı düzenle düğmesi
      ve satırın altında sebebi. 9.6'da satırı hiç açmıyorduk;
      kullanıcı o pazaryerini listede göremeyince sebebini de hiçbir
      yerde bulamıyordu.

### Bu turda kapanan test boşluğu

Ekran testleri uygulamanın GENEL STİL SAYFASINI hiç yüklemiyordu.
Üretimde stilin ezdiği bir kural ekranı bozuyor, test yeşil kalıyordu —
10.1 tam olarak böyle kaçtı. `initTestCase` artık `main.cpp` ne
yüklüyorsa onu yüklüyor.

## 11 · Beşinci tur (2026-12-14 öğle)

- [x] 11.1 Varyant kanal tablosunda kolonlar hizalandı. Başlık satırı
      ile kutu satırı kenar boşluklarını AYRI yazıyordu (12/8'e karşı
      14/14); üstüne ⓘ gizlendiğinde yerleşim onu yok sayıp kalan
      yirmi iki pikseli kutunun iki yanına paylaştırıyor ve kutuyu on
      bir piksel sağa kaydırıyordu. Ölçüler tek yerde: `kAlanBilgiGen`,
      `kAlanBilgiBosluk`, `kKanalKolonBosluk`, `kKanalKenarBosluk`,
      `kKanalSatirBosluk`. Her alan sabit genişlikte bir hücrede duruyor
      (kutu + ⓘ yuvası); başlık o kutunun üstüne ortalanıyor.
- [x] 11.2 Satırlar arası boşluk altı pikselden on piksele çıktı.
- [x] 11.3 Ürün gönderilemeyecek pazaryeri artık HİÇ görünmüyor — ne
      varyant satırı açıyor ne de aşağıdaki pazaryeri kutusu listede
      duruyor. 10.6'da sönük satır açıyorduk; satırda yapılacak bir şey
      olmadığı için tablo boş satırlarla uzuyordu. Gizlenen kutunun
      seçimi de düşüyor: görünmeyen kutu işaretli kalsaydı kayıt
      isteğine kullanıcının göremediği bir pazaryeri girerdi.
- [x] 11.4 Sistem kategorisi seçilince her pazaryerinin kategorisi
      kendiliğinden doluyor. Eşleşme seçilen kategoriyle BİRLİKTE
      geliyor (ADR-0046 §3: uç kategorinin `matches` dizisi); ayrı
      istek yok. Çözülemeyen pazaryeri "elle seçilecek" diyor ve
      sebebini yazıyor. Kutu kilitli değil — eşleşme bir öneri.
      Kategori kutuları eskiden hiç doldurulmuyordu ve kayıt isteğine
      boş kategori gidiyordu.

### Bu turda kapanan test boşluğu

Kolon hizası hiçbir testte ölçülmüyordu. Yeni test pikseli ölçüyor:
her başlığın orta noktası ile kutunun orta noktası form koordinatında
karşılaştırılıyor, ayrıca iki satırın aynı kolonu aynı x'e düşüyor mu
diye bakılıyor. Genişlikleri koddan okumak yerleşimin ne yaptığını
söylemiyor.

## 12 · Altıncı tur (2026-12-14 öğleden sonra)

- [x] 12.1 ⓘ açıklaması artık Qt ipucu değil, kendi balonu
      (`src/infopopup.h`). Genişlik SABİT 380 piksel, yükseklik
      içeriğe göre: metin uzadığında balon yalnız aşağı büyüyor.
      Önce her ⓘ ayrı boyda koyu bir kutu açıyor, fare çekilince de
      kayboluyordu. Zemin beyaz, yazı koyu, kenarlık ve gölge var;
      başlıkta hangi pazaryerinin hangi alanı olduğu yazıyor.
      Simgeye TIKLANINCA açılıyor, kendiliğinden kapanmıyor.
- [x] 12.2 ⓘ simgesi çiziliyor (`bilgiSimgesi`). "ⓘ" karakteri her
      fontta yok; yüklü değilse Qt boş kare koyuyor, varsa halkanın
      kalınlığı fonttan fonta değişiyordu. İki ton: alanın değeri
      kanal kuralı yüzünden değiştiyse kehribar, yalnız kural
      anlatılıyorsa soluk mavi.
- [x] 12.3 Kaynak pazaryerinin kategori kutusu boş kalmıyor. Sunucu
      eşleşme listesinden kaynağın kendisini çıkarıyor — doğrusu da
      bu, bir kategorinin kendisiyle eşleşmesi diye bir şey yok. Ama
      ekranda o pazaryerinin de kutusu var: kaynak Trendyol iken
      Hepsiburada ile N11 doluyor, Trendyol boş duruyordu. Seçilen
      kategori zaten o pazaryerinin kategorisi; kutuya o yazılıyor.
- [x] 12.4 Her pazaryerinin kategori kutusu KENDİ AĞACINI açıyor.
      Kutu açılır liste değil, tıklanınca arama kutusu ve seviye
      seviye gezilen panel açılıyor — sistem kategorisindeki panelin
      aynısı. `category-tree` ve `category-tree/search` uçlarına
      `marketplace` parametresi masaüstünden de geçiyor; arka uç onu
      zaten kabul ediyordu.
- [x] 12.5 Kategori seçilince o pazaryerinin ÖZNİTELİK FORMU geliyor.
      `listCatalogChannelAttributes` kodda duruyordu ama ürün formu
      onu bir kez bile çağırmıyordu; "Kategori Özellikleri" bu yüzden
      hiç gelmedi. Artık kategori ister eşleşmeden gelsin ister
      ağaçtan seçilsin tek kapıdan geçiyor ve şema oradan isteniyor.
      Aynı kategori ikinci kez sorulmuyor.
- [x] 12.6 Zorunlu alanlar ilk bakışta görünüyor; opsiyoneller sayısı
      başlıkta yazılı ve kapalı duruyor. Alanlar artık DÖRT KOLONA
      diziliyor, etiket kutunun üstünde. Tek kolonda alt alta
      dizildiğinde otuz öznitelikli bir kategori ekranı metrelerce
      uzatıyordu.

### Bu turda kapanan test boşluğu

`listCatalogChannelAttributes` sanal değildi; sahte sunucu onu
karşılayamıyordu ve "şema hiç istenmiyor" durumu hiçbir testte
görünmüyordu. Artık sanal, sahtesi var ve test kategori seçilince
zorunlu alanın kutusunun çizildiğini doğruluyor. İkinci test
pazaryeri kategori kutusuna tıklanınca KAYNAK ağacın değil o
pazaryerinin ağacının istendiğini doğruluyor.

## 13 · Yedinci tur (2026-12-14 akşam)

- [x] 13.1 ⓘ simgesi yeniden çizildi: dolgun daire, içinde beyaz "i",
      üstten alta ince bir ton geçişi. Önceki hâli soluk zeminli ince
      bir halkaydı; on altı pikselde halka kayboluyor, harf gri zeminde
      seçilmiyordu. Renk iki değer taşıyor: kural yüzünden DEĞİŞEN alan
      kehribar, yalnız kural anlatılan alan mavi.
- [x] 13.2 Pazaryerine ait eşleşme uyarısı artık o pazaryerinin kendi
      kutusunda. Önce hepsi tek metinde birleşip SİSTEM kategorisinin
      altında yazıyordu: kullanıcı kategoriyi seçtiği yerde başka bir
      pazaryerinin eksiğini okuyor, hangi kutuya bakacağını
      bilemiyordu. Sistem kategorisinin altında yalnız UÇ KATEGORİNİN
      KENDİ notu kalıyor — o not bir pazaryerine değil, seçilen
      kategoriye ait (ADR-0046 §4). Uyarı kutunun GÖVDESİNİN DIŞINDA:
      gövde ancak pazaryeri seçilince açılıyor, uyarı seçmeden önce de
      görünmeli.
- [x] 13.3 Onay kutusu seçiliyken TİK gösteriyor. Önce yalnız içi dolu
      bir kareydi; seçili mi değil mi ancak rengi hatırlayan anlıyordu.
      Tik SVG olarak kaynağa gömülü: stil sayfası QCheckBox
      göstergesine ancak resim koyabiliyor, çizimle yapılamıyor.
- [x] 13.4 Ürün formunun ZATEN topladığı alanlar kategori özniteliği
      olarak sorulmuyor. Pazaryerleri kategori öznitelik listesinde
      kendi temel alanlarını da döndürüyor: Hepsiburada "Satıcı Stok
      Kodu", "Ürün Adı", "Barkod", "Marka", "KDV", "Görsel1"; n11
      "Marka". Hepsi ürün ve varyant formunda zaten dolduruluyor;
      ikinci kez sorulduğunda kullanıcı aynı değeri iki yere yazıyor ve
      ikisi birbirinden sapıyordu. Kararı KANAL ADAPTÖRÜ veriyor
      (`SuppliedByProduct`), bayrak satırla birlikte saklanıyor
      (göç 026) ve hem form sorgusu hem kayıt doğrulaması aynı satırı
      okuyor. Trendyol'da işaretlenen alan yok; onun listesi zaten
      yalnız kategori özniteliği taşıyordu.
- [x] 13.5 Diskten eklenen görsel artık gerçekten gönderiliyor.
      Masaüstü ürün kaydında `local_path` yolluyordu; sunucu onu hiç
      okumuyor ve okumaması gerekiyor (ADR-0036 §16: dosya yolunu
      istemci yazamaz). Dosya önce `POST /catalog/product-images`
      ucuna yükleniyor, uç kimliği dönüyor, ürün kaydına `image_id`
      giriyor. Aynı dosya ikinci kayıt denemesinde yeniden
      yüklenmiyor.

### Denetimde çıkan, HENÜZ KAPANMAYAN iki alan

Bu iki kutu formda duruyor ama girilen değerin gideceği bir yer yok.
İkisi de yazılı bir karara dokunuyor, o yüzden tek başına
değiştirilmedi:

- **Varyant "Etiket" kutusu.** `ProductVariantInput` içinde karşılığı
  yok, `catalog.product_variants` tablosunda kolonu yok. Sebebi yazılı:
  `product_variant.go` "VARYANTI ÖZELLİĞİ DEĞİL SIRASI ADLANDIRIYOR"
  diyor — aynı varyantın rengi her pazaryerinde başka bir öznitelik
  kimliğiyle duruyor, ortak bir ad üretmek üçünü de yanlış gösterir.
  Ya kutu kalkacak ya da kararı değiştiren bir ADR yazılacak.
- **Varyant "Gerçek Stok" kutusu.** Kutunun ipucu "kaleme giriş olarak
  yazılıyor" diyor ama hiçbir giriş açılmıyor. ADR-0043 ürünün stoğunu
  bağlı kalemlerin defterinden okuyor; stok hareketi ucu var
  (`createCatalogItemMovement`) ama bir varyant birden çok kaleme
  miktarıyla bağlanabildiği için "şu varyantın stoğu" hangi kaleme
  hangi miktarla yazılacak belirsiz. Karar verilmeden yazılmadı.

Formun geri kalanı eksiksiz gidiyor: başlık, açıklama, kategori (sistem
ve kaynak ayrı alanlarda), marka, ürün sahibi, kalem bağları ve
miktarları, varyant başına sistem kodu/barkod/satıcı kodu/indirimsiz/
indirimli/KDV, görseller, pazaryeri hedefleri (satıcı, şablon, kanal
kategorisi), pazaryeri öznitelik değerleri ve elle yazılan kanal
değerleri.

## 14 · Kalan tek madde

- [ ] 7.1 Sayfa küçültme/yakınlaştırma. Qt'de stil ölçüleri piksel
      cinsinden yazılı; gerçek yakınlaştırma için bütün stil
      sayfalarının ölçek çarpanıyla yeniden üretilmesi gerekiyor.
      Ayrı bir iş olarak duruyor.
