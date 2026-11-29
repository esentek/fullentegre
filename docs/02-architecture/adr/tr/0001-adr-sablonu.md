# ADR-0001 — ADR şablonu ve kayıt disiplini

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici

## Bağlam

Mimari kararların nerede ve nasıl kayıt edileceği belirlenmek zorunda. Kayıt
tutulmazsa iki sorun kaçınılmaz.

**Gerekçe kaybolur.** Kodda görülen bir yapının niçin öyle olduğu bilinmiyorsa
her dokunuşta baştan tartışma gerekiyor. "Poller 10 saniye" bilgisi yetmiyor;
niçin 10 saniye, niçin cron kütüphanesi değil, hangi alternatif elenmiş —
bunlar yazılmazsa karar bir süre sonra keyfi görünüyor.

**Kural yazılı olmayınca ihlal edilir.** Acil bir iş ihtiyacı geldiğinde
katmanları atlayıp doğrudan tabloya yazmak en kısa yol. Bunun bir kurala aykırı
olduğunu söyleyen yazılı bir yer yoksa ihlal farkedilmiyor ve kalıcı hale
geliyor.

## Karar

Her mimari karar ayrı bir dosyada, Nygard formatında tutulur:

```
docs/02-architecture/adr/NNNN-slug.md
```

Dosya başlığının altında dört zorunlu alan bulunur:

| Alan | İçerik |
|---|---|
| Durum | Önerildi / Kabul edildi / Superseded by NNNN |
| Tarih | Kararın alındığı gün |
| Karar sahibi | Kararı veren rol |
| Karar türü | İş gereksinimi mi, teknik tercih mi |
| İlgili | Bağlı diğer ADR'lerin bağlantıları |

Gövde dört bölümden oluşur: **Bağlam → Karar → Neden diğerleri değil → Sonuçlar**.

Üç kural:

1. **Karar değişirse dosya silinmez.** Yeni bir ADR yazılır, eskisinin durumu
   `Superseded by NNNN` olur. Eski gerekçe okunabilir kalır.
2. **"Neden diğerleri değil" bölümü zorunludur.** Elenen seçenek adıyla ve somut
   bedeliyle yazılır. Tek satır "kötü" demek yeterli değil.
3. **Karar türü yazılır.** Bazı kararlar işin kendisinden geliyor (hangi
   pazaryerleri desteklenecek, yedek nereye gidecek); bazıları teknik tercih
   (test stratejisi, CI hattı). Altı ay sonra bir kararı yeniden tartışırken
   hangisi olduğunu bilmek gerekiyor: iş gereksinimi tartışılmaz, teknik tercih
   tartışılır.

Numaralar kronolojiktir, konuya göre gruplanmaz. Bir numara bir kez kullanılır.

## Neden diğerleri değil

### Tek büyük `decisions.md`

Bütün kararların tek bir dosyada tutulması. Arama kolay ama değişiklik takibi
imkânsız: hangi satırın ne zaman neden değiştiği git geçmişinde kayboluyor,
çünkü dosya tek commit'te onlarca yerden değişiyor. Ayrıca dosya büyüdükçe bir
karar değiştirildiğinde eski metin siliniyor ve gerekçe geçmişi yok oluyor.

### MADR ya da Y-statements gibi daha ayrıntılı şablonlar

MADR'ın "Decision Drivers", "Considered Options", "Pros and Cons of the Options"
bölümleri dört başlıkla aynı bilgiyi daha fazla yapıyla taşıyor. Tek kişilik bir
projede doldurulmayan bölümler şablonu güvenilmez hale getiriyor.

### Karar kaydı tutmamak

Bağlam bölümündeki ikinci sorun. Kayıt olmadığında mimari, kodun o anki hali
neyse o oluyor; bir sapmanın sapma olduğunu söyleyecek bir referans kalmıyor.

## Sonuçlar

**İyi yönü**

- Kod incelemesinde "bu niye böyle" sorusunun tek bir cevap yeri var.
- Karar değişimi görünür kalıyor; `Superseded by` zinciri projenin düşünce
  geçmişini taşıyor.
- GitHub'da bir ADR klasörü, projeyi inceleyen teknik birine mimarinin
  tartışılarak kurulduğunu gösteriyor.

**Bedeli**

- Her karar için dosya açma işi. Küçük kararlarda fazla bürokratik duruyor.
- 36 dosya ilk okuyuş için fazla; indeks dosyası (`README.md`) bu yüzden var.
