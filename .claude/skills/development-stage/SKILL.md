---
name: development-stage
description: FullEntegre'de bitmiş bir işi docs/03-development-stages/ altına kaydeder. Kullanıcı "development stage", "aşama yaz", "aşamayı kaydet" dediğinde ya da bir özelliğin kodu yazılıp bittiğinde kullanılır. Kayıt insan okuması içindir; uygulamanın davranışını belirlemez.
---

# Geliştirme aşaması kaydı

Bitmiş bir işi `docs/03-development-stages/` altına tek dosya olarak yazar.

Bu klasör **insan içindir.** Geliştiricinin ve projeyi inceleyenin "nerede
kaldık, bu ekranda ne değişti" sorusuna cevap verir. Uygulamanın davranışını
belirleyen hiçbir şey burada durmaz, bu yüzden başka hiçbir işte okunmaz.

## Ne zaman çalışır

Kod yazıldıktan **sonra.** Önce iş biter, sonra kayıt yazılır. Plan kaydı
değil, olan şeyin kaydıdır.

## Yerleşim

Ekran bazlı. Bir ekran = bir klasör. Ekranı olmayan işler `00-temel/` altında.

```
  docs/03-development-stages/
    00-temel/
      01-temel-belgeler.md
    01-anlik-siparis-ekrani/
      01-siparis-listesi.md
      02-otomatik-yenileme.md
    02-siparis-paneli-ekrani/
```

**Numara açılış sırasıdır, menü sırası değil.** Bir kez verildikten sonra
değişmez. Yeni ekran sidebar'ın ortasına girse bile sıradaki boş numarayı alır.
Hiçbir klasör ya da dosya sonradan yeniden numaralanmaz.

Klasör ve dosya adları Türkçe, küçük harf, tireli, Türkçe karaktersiz:
`01-anlik-siparis-ekrani`, `02-otomatik-yenileme.md`.

`README.md` yazılmaz — ne klasörlerin içine, ne en üste. Ağacın kendisi
index'tir.

## Adımlar

### 1 · Ne yapıldığını topla

Konuşmadan ve yapılan işten şunları çıkar:

- Kullanıcının isteği (prompt'un özeti)
- Dokunulan context'ler
- Üretilen aggregate, value object, domain olayı
- Yazılan veritabanı şeması ve tablolar
- Kullanılan mekanizmalar: outbox, event bus, gateway, idempotency defteri,
  devre kesici, hız sınırı, migration
- Uygulanan ADR'ler

Varsa OpenSpec change'inin adını not et. Yoksa boş bırak — OpenSpec'e bağımlı
değildir.

### 2 · Hangi dosyaya yazılacak

```
  ls docs/03-development-stages/
  ls docs/03-development-stages/<ekran-klasoru>/
```

**Yalnız dosya adlarına bakılır, içleri açılmaz.** Klasör elli dosya olsa bile
kontekste elli ad girer, elli dosya girmez.

İki ihtimal var:

| Durum | Ne yapılır |
|---|---|
| Ekranda **yeni** bir yetenek | Yeni dosya. Numara = klasördeki en büyük numara + 1 |
| Var olan bir yetenek **değişti / genişledi** | O dosyanın altına tarihli bölüm eklenir |

Uygun ekran klasörü yoksa yeni klasör önerilir, numara = en büyük + 1.

**Yazmadan önce kararı tek satırla söyle ve onay al:**

```
  "Siparis listesi filtresi" -> 01-anlik-siparis-ekrani/01-siparis-listesi.md
  altina ek. Yeni dosya degil. Onayliyor musun?
```

Kullanıcı düzeltirse ona uyulur. "Bu listenin parçası mı, kendi başına özellik
mi" sorusunun tek doğru cevabı yoktur; karar kullanıcınındır.

Ek yapılacaksa yalnız **o bir dosya** okunur, diğerleri açılmaz.

### 3 · Yeni dosya biçimi

```markdown
# Sipariş listesi

- **Tarih:** 2026-12-05
- **Ekran:** Anlık sipariş
- **OpenSpec change:** `cek-siparis`

## Ne istendi

Kullanıcının isteğinin özeti, iki üç cümle. Prompt birebir kopyalanmaz —
kullanıcı sesle yazdığı için ham metin dağınıktır, düzgün Türkçeye çevrilir.
İstek neyse o yazılır; yorum eklenmez.

## Ne yapıldı

- Üç beş madde. Olan şey, kullanıcı gözünden.

## Context ve kod

| | |
|---|---|
| Context | `Order Management` · `Sales Platform Accounts` |
| Aggregate | `Order`, `OrderLine` |
| Domain olayı | `OrderReceived` |
| Şema ve tablo | `order.orders`, `order.order_lines`, `order.outbox` |
| Mekanizma | outbox · event bus · idempotency defteri |

## Uygulanan kararlar

- [ADR-0014](../../02-architecture/adr/tr/0014-outbox.md) outbox
- [ADR-0023](../../02-architecture/adr/tr/0023-senkronizasyon.md) senkronizasyon
- [ADR-0036](../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt sahipliği
```

Boş satırı olan kolonlar tablodan silinir, `-` yazılmaz.

### 4 · Var olan dosyaya ek biçimi

Dosyanın sonuna eklenir:

```markdown
---

## 2026-12-19 · Tarih filtresi

**OpenSpec change:** `siparis-filtre`

**Ne istendi:** Listede tarih aralığı seçilebilsin.

**Ne yapıldı:** Sorguya tarih parametresi, ekrana iki tarih kutusu.

**Context ve kod:** `Order Management` · `order.orders`

**Kararlar:** [ADR-0036](../../02-architecture/adr/tr/0036-guvenlik-tabani.md)
kayıt sahipliği
```

Var olan içerik değiştirilmez, yalnız alta eklenir.

## Kurallar

- Bir girdi **bir ekranı geçmez.** Geçiyorsa iş çok büyük yapılmış demektir.
- Dosya listesi değil, **şema ve tablo adı** yazılır. `git log` dosya listesini
  zaten veriyor; burada anlamlı olan hangi veriye dokunulduğu.
- "Uygulanan kararlar" bölümü **boş bırakılamaz.** Hiçbir ADR uygulanmadıysa o
  iş ya altyapı dışı bir iştir ya da bir karar atlanmıştır — ikisi de yazılır.
- Prompt birebir kopyalanmaz, özetlenir.
- Anlatım Türkçe, kod adları İngilizce ([ADR-0037](../../../docs/02-architecture/adr/tr/0037-kod-ve-belge-dili.md)).
- Aforizma, benzetme, vurucu cümle yazılmaz. Düz teknik anlatım.
- Bu klasördeki dosyalar başka hiçbir işte okunmaz.
