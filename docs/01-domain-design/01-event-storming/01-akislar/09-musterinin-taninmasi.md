# Akış 9 — Müşterinin tanınması

Sipariş veren müşterinin daha önce alıp almadığını anlamaya çalışmak.

Bu akış kısa ve bugün göze bağlı yürüyor. Müşteri geçmişi tek bir yerde duruyor — fatura
entegrasyonunda — ama orada yalnızca iş sahibinin kendi pazaryerlerinden gelen müşteriler var.
Paneline eriştiğimiz diğer satıcıların müşterileri oraya hiç kaydolmuyor. Bu yüzden geçmiş
sorusunun cevabı çoğu zaman panellerden aranarak bulunuyor.

---

## A · Pazaryerinin verdiği bilgi

| Olay | Kim | Sıklık |
|---|---|---|
| Bazı pazaryerleri siparişin yanında ilk sipariş bilgisini gösterdi | pazaryeri | çok sık |
| Fatura entegrasyonunda müşterinin geçmişine bakıldı | biz | nadiren |

Siparişin yanında müşterinin adı yazıyor. Pazaryerlerinden yalnızca birinde, müşteri o
pazaryerinde ilk kez alıyorsa adının altında "ilk sipariş" ibaresi çıkıyor (Trendyol). Diğer
pazaryerlerinde böyle bir bilgi hiç yok — N11 ve Pazarama'da görülmedi.

Bu bilgi son zamanlarda kaldırıldı. Yani akışın dayandığı tek hazır bilgi artık yok.

Gösterildiğinde de kapsamı yalnızca o pazaryeri. Başka pazaryerinden ya da başka satıcının
hesabından yapılan alışverişi kapsamıyor.

Bunun dışında bir kaynak var: fatura entegrasyonu. Sipariş geldikçe müşteri bilgisi oraya düştüğü
için geçmiş orada birikiyor ve bazen oraya bakılıyor. Ama yalnızca iş sahibinin kendi
pazaryerleri bu servise bağlı; paneline eriştiğimiz diğer satıcıların müşterileri oraya hiç
kaydolmuyor.

## B · Elle arama

| Olay | Kim | Sıklık |
|---|---|---|
| Müşterinin adı tanıdık geldi | biz | nadiren |
| Panelde müşteri adıyla arama yapıldı | biz | nadiren |
| Aynı arama diğer satıcıların panellerinde tekrarlandı | biz | nadiren |
| Müşterinin daha önce aldığı görüldü | biz | nadiren |
| Müşterinin ilk kez aldığına karar verildi | biz | nadiren |
| Müşterinin başka pazaryerinden de aldığı görüldü | biz | nadiren |
| Müşterinin geçmiş siparişleri görüntülendi | biz | nadiren |

Arama her siparişte yapılmıyor. Müşterinin adı tanıdık geldiğinde yapılıyor.

Yöntem şu: panelin müşteri arama kısmına ad ve soyad giriliyor. Aranan tek şey bu. Sonuç
çıkarsa müşteri daha önce almış sayılıyor, çıkmazsa ilk kez alıyor sayılıyor.

Bir müşterinin firmadan hiç alıp almadığını anlamak için bu arama, pazaryeri bilgisi firmada
olan bütün satıcıların bütün pazaryerlerinde tekrarlanıyor. Bakılması gereken panel sayısı
ikiden sekize kadar çıkıyor.

Pazaryeri bilgisi firmada olmayan satıcıların müşterilerine bakma imkânı yok.

Aynı müşterinin farklı pazaryerlerinden alışveriş yaptığı bu yolla görülebiliyor.

## C · Sonuç

| Olay | Kim | Sıklık |
|---|---|---|
| İlk kez alan müşteriye hediye kondu | biz | nadiren |

Müşteri o pazaryerinde ilk kez alıyorsa pakete hediye konuyor. Hediyenin ne olacağı ve
konulup konulmayacağı bir kurala bağlı değil; o anki tercihe göre karar veriliyor.

Müşterinin daha önce aldığı anlaşıldığında ise bir şey yapılmıyor. Bilgi öğreniliyor ve orada
kalıyor.

---

## Hot spot'lar

1. **Müşteri geçmişi var ama yarısı eksik.** Geçmiş fatura entegrasyonunda birikiyor, ancak oraya
   yalnızca iş sahibinin kendi pazaryerleri bağlı. Paneline eriştiğimiz diğer satıcıların
   müşterileri hiç kaydolmuyor. Yani tek kayıt yeri hem dışarıda hem kısmi.

2. **"İlk sipariş" bilgisi tek bir pazaryerinden geliyor.** Diğerleri bu bilgiyi hiç vermiyor;
   veren pazaryeri de kaldırmış olabilir. Yani bilginin kaynağı hem tek hem belirsiz.

3. **İlk müşteri kararı yanlış olabiliyor.** Bir pazaryerinde ilk kez alan müşteri başka
   pazaryerinde eski müşteri olabilir. Hediye kararı bu eksik bilgiyle veriliyor.

4. **Arama göze ve hatırlamaya bağlı.** Adı tanıdık gelmeyen müşteri hiç aranmıyor; tanıdık
   gelmesi de kişiye bağlı.

5. **Ad üzerinden eşleştirme güvenilir değil ve yanlış sonuç verdi.** Aranan tek şey ad ve
   soyad. Aynı adı taşıyan iki farklı müşterinin karıştırıldığı oldu.

6. **Her satıcı için ayrı panel geziliyor.** Tek bir müşteri sorusunun cevabı sekiz panele
   kadar gezmeyi gerektiriyor.

7. **Pazaryeri bilgisi firmada olmayan satıcıların müşterileri hiç görünmüyor.** Müşteri
   geçmişi en baştan eksik; o kısma bakma imkânı yok.

8. **Bulunan bilgi bir işe yaramıyor.** Müşterinin daha önce aldığı anlaşıldığında yapılan bir
   şey yok. Harcanan emeğin karşılığı yalnızca hediye kararı.

## Terimler

| Terim | Anlamı |
|---|---|
| İlk sipariş bilgisi | Bazı pazaryerlerinin siparişin yanında gösterdiği, müşterinin o pazaryerinde ilk kez aldığını belirten ibare |

## Açık sorular

- Fatura entegrasyonundaki müşteri geçmişine hangi durumlarda bakılıyor, ne kadar işe yarıyor?
- Karıştırılan müşteri yüzünden ne oldu — yanlış hediye mi gitti, başka bir sonucu mu oldu?
