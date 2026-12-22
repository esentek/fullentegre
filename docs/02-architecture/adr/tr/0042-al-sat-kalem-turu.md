# ADR-0042 — Al-sat kalem türü

- **Durum:** Kabul edildi
- **Tarih:** 2026-12-12
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **Karar türü:** iş gereksinimi
- **İlgili:** [ADR-0041](0041-katalog-kalem-modeli.md), [ADR-0037](0037-kod-ve-belge-dili.md), [05-sozluk](../../../01-domain-design/tr/05-sozluk/05-sozluk.md)

## Bağlam

[ADR-0041](0041-katalog-kalem-modeli.md) kalem türünü üç değerle tanımladı:
üretim bileşeni, sarf bileşeni, işletme bileşeni. Türün cevapladığı soru
"kalem nedir" değil, **tüketildiğinde maliyetin nereye bindiği.**

Aynı ADR hazır alınıp doğrudan satılan malı da bu listeye şöyle yerleştirdi:
"Satılan nihai mal da Katalog'da üretim bileşenidir." Gerekçesi doğruydu —
bir şeyin satılık olması kaleminden değil, bir kanalda ilan açılmasından
doğuyor.

Pratikte tutmadı. İki somut sorun çıktı:

**1 · Maliyet sorusu cevapsız kalıyor.** Bobinin maliyeti ürünün üstüne
biniyor; bebek bezinin maliyeti doğrudan satılan malın maliyeti. İkisi
"üretim bileşeni" yazdığında tür artık hiçbir şey söylemiyor. Türün tek işi
bu soruyu cevaplamaktı.

**2 · Liste okunamıyor.** Asıl Kalemler sayfasında bobin, granül, bebek bezi
ve ıslak mendil yan yana "üretim bileşeni" yazıyor. Kullanıcı tür süzgecini
hiç kullanamıyor.

Üstüne bir de iş tarafında yeni bir gerçek ortaya çıktı: hazır alınan mal
**doğrudan satılmak zorunda değil.** Bebek bezini ıslak mendille
birleştirip tek ürün olarak satmak mümkün. Yani al-sat mal aynı zamanda
başka bir ürünün bileşeni olabiliyor ve bu da onu "bileşen havuzu / al-sat
havuzu" diye ikiye ayırmanın yanlış olduğunu gösteriyor.

## Karar

### 1 · Tür dört değer taşıyor

| Tür | Maliyet nereye biniyor | Örnek |
|---|---|---|
| üretim bileşeni | ürünün üstüne | bobin, kumaş, granül, düğme |
| **al-sat bileşeni** | **doğrudan satılan malın maliyetine** | bebek bezi, ıslak mendil, sabun |
| sarf bileşeni | siparişin üstüne | kargo kutusu, bant, etiket |
| işletme bileşeni | işletmenin üstüne | kesme bıçağı, kalıp, makine yağı |

Ekranda sıra budur. Kod adı `resale_good`.

### 2 · Tür başka hiçbir alanı kısıtlamaz

Al-sat bileşeninin de reçetesi olabilir. Gelen mala etiket yapıştırmak, ip
bağlamak ya da iki malı birleştirmek bir reçete satırıdır. Türe göre hiçbir
ekran kutusu gizlenmez.

Tersi de geçerli: üretim bileşeninin reçetesi hiç olmayabilir. Dışarıdan
alınan bobinin reçetesi yoktur ama ürünün içine girer.

### 3 · "Reçetesi var mı" ile "türü ne" iki ayrı soru

Reçetenin varlığı kalemin **üretilip üretilmediğini** söyler. Tür
**maliyetin nereye bindiğini** söyler. Biri ötekini belirlemez.

Bu yüzden `catalog/item-composition` içindeki "al-sat kalem" ifadesi
"reçetesi olmayan kalem" olarak yazıldı: aynı kelime iki ayrı şeyi
anlatıyordu.

### 4 · Tek kalem havuzu

Dükkana giren her şey kalemdir ve tek havuzda durur. Hazır alınan mal ayrı
bir havuza çıkmaz. Dört tür aynı listede, aynı sayfada durur; tür yalnız
süzgeçtir, havuz bölmez.

### 5 · Var olan kayıtlar taşınmaz

Migration hiçbir satırın türünü değiştirmez. Bugün üretim bileşeni görünen
al-sat mallar öyle kalır; kullanıcı elle düzeltir.

## Neden diğerleri değil

### "Ticari mal" adı

Türkiye'deki tek düzen hesap planının kendi terimi (153 Ticari Mallar) ve
muhasebe açısından en doğrusu. Elendi çünkü ekranı okuyan kişi depo
elemanı, muhasebeci değil. Öteki üç tür "bileşeni" diye bitiyor; aralarına
giren muhasebe terimi listeyi tutarsız yapıyor ve kullanıcının günlük
dilinde karşılığı yok.

### Dördüncü tür eklemek yerine türü büsbütün kaldırmak

Tür "maliyet nereye biner" sorusunun tek cevabı. Kaldırılsa cevap hiçbir
yerde durmaz ve ürün maliyeti ile işletme gideri aynı havuza karışır.
Ayrıca üç tür bugün kullanılıyor ve kaldırmak var olan veriyi anlamsız
bırakır.

### Türü "yetenek bayrakları"na çevirmek (alınabilir · satılabilir · üretilebilir)

ERP geleneğinde böyle bir kalıp var ve aynı kalemin birden çok yeteneği
olabiliyor. Elendi çünkü tür bu sistemde yetenek değil **maliyet sınıfı** ve
bir kalemin maliyeti tek bir yere biner. Üç bayrak açıldığında maliyetin
nereye bindiği yine belirsiz kalır — asıl soru cevapsız kalır, üstüne üç
alan eklenir.

### Satılabilirliği türe yazmak

ADR-0041 bunu reddetti ve o ret **yürürlüktedir.** Al-sat bileşeni
"satılabilir" demiyor, "maliyeti doğrudan satılan malın maliyetine biniyor"
diyor. Satılabilirlik kalemden değil, bir kanalda ilan açılmasından doğmaya
devam ediyor.

### Var olan kalemlerin türünü otomatik taşımak

"Reçetesi olmayan kalem al-sat olsun" kuralı yanlış: dışarıdan alınan
bobinin reçetesi yok ama ürünün içine giriyor. Tahmin, kullanıcının hiç
istemediği bir maliyet sınıflandırması üretir ve geri almak için elle gezmek
gerekir — elle düzeltmekle aynı iş, üstüne bir de yanlış veri.

## Sonuçlar

**İyi yönü**

- Tür yeniden tek bir soruyu cevaplıyor ve cevabı dört değerde ayrışıyor.
- Hazır alınan mal ile ürünün içine giren parça listede ayrışıyor; tür
  süzgeci işe yarıyor.
- Tek kalem havuzu korunuyor. Al-sat mal başka bir ürünün bileşeni
  olabiliyor; iki havuzlu tasarımın engeli kalkıyor.
- Ürün tanımı işi bundan sonra açılabiliyor: ürün kaydı dört türden
  hangisine dayandığını okuyabiliyor.

**Bedeli**

- Var olan veri taşınmıyor. Bu kararın bedeli ileride ödenecek: bugün
  sistemde al-sat olarak düşünülmüş bir kalem yoktu, o yüzden taşınacak
  satır da çıkmadı. Dördüncü tür eklendikten SONRA yanlış türle açılan
  kalemler elle düzeltilmek zorunda.
- Dört radyo düğmesi kalem formunu uzatıyor. Açıklamalar kaldırılmıyor:
  ayırt edici soru ekranda yazılı olmazsa kullanıcı tahmin ediyor.
- "Al-sat bileşeni" türü ile "reçetesi olmayan kalem" iki ayrı şey ve
  isimleri birbirine yakın. Spec'te ve ekran ipucunda ayrımın açıkça
  yazılması gerekiyor.

**Koda bırakılan**

- Ana kalem tür süzgecinin anlamı "altında o türden en az bir kalem olan"
  şeklinde kuruldu. Kullanıcı ileride "hepsi o türden olan" davranışını
  isterse süzgece ikinci bir kip eklenir.

## ADR-0041'den düşen maddeler

**Düşen**

- Tür listesinin **üç değer** olması → dört değer.
- "Satılan nihai mal da Katalog'da **üretim bileşenidir**" → al-sat
  bileşenidir.

**Yürürlükte kalan**

- Kalem tek kayıt tipi; "ham madde / mamul" ayrımı yok.
- Tür kalemin ne olduğunu değil, maliyetin nereye bindiğini söylüyor.
- Satılabilirlik kalemden değil, bir kanalda ilan açılmasından doğuyor;
  ilan `Listeleme`'nin işi.
- Dokuz context; `Stok` ve `Üretim` Katalog'un içinde.
- Eldeki miktar saklanmıyor, hareketlerin toplamından okunuyor.
- Kaleme "ürün / ham madde" **tip alanı** konulmaması kararı.
