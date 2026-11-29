# ADR-0019 — Idempotency

- **Durum:** Kabul edildi
- **Tarih:** 2026-11-29
- **Karar sahibi:** Yazılım geliştirici ve Claude
- **İlgili:** [ADR-0014](0014-outbox.md), [ADR-0018](0018-outbox-iscisi.md), [ADR-0023](0023-senkronizasyon.md)

## Bağlam

**Idempotent** bir iş, bir kez yapılmakla beş kez yapılmak arasında fark
yaratmayan iştir.

Outbox işçisi ([ADR-0018](0018-outbox-iscisi.md)) olayı **en az bir kez**
ulaştırıyor. Aynı olay iki kez işlenebilir: `Publish` başarılı oldu ama satır
"işlendi" olarak işaretlenemeden uygulama kapandı.

Aynı sorun pazaryerinden veri çekmede de var
([ADR-0023](0023-senkronizasyon.md)): çakışma payı yüzünden aynı sipariş iki tur
üst üste geliyor.

İşin iki türü var:

```
GÖRELI   quantity = quantity - 10  iki kez işlenirse 20 düşüyor     KIRILIR
KESİN    quantity = 90             iki kez işlenirse yine 90        GÜVENLİ
         status = 'approved'       iki kez işlenirse yine onaylandı GÜVENLİ
```

## Karar

**Varsayılan: kesin yazma.** Handler, hesaplanmış son durumu yazar. Ekleme ya da
çıkarma yapmaz. Tekrar çalıştığında aynı sonucu üretir, ek bir mekanizma
gerekmez.

Pazaryerinden gelen kayıtlarda bu `ON CONFLICT ... DO UPDATE` ile yapılır:

```sql
INSERT INTO orders.packages (order_id, package_id, marketplace_status, tracking_number)
VALUES ($1, $2, $3, $4)
ON CONFLICT (order_id, package_id) DO UPDATE SET
    marketplace_status = EXCLUDED.marketplace_status,
    tracking_number    = EXCLUDED.tracking_number;
```

**İş göreli olduğunda: işlenmiş olaylar defteri.** Toplama ya da çıkarma yapan
handler'lar — stok düşümü, iade sonrası stok geri ekleme, müşteri harcama
toplamı, üretim reçete tüketimi — kesin yazmayla ifade edilemez. Bunlarda alıcı
modülün şemasında bir defter tutulur:

```sql
CREATE TABLE inventory.processed_events (
    event_id     UUID        PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

Handler akışı:

```go
err := txm.Run(ctx, func(tx pgx.Tx) error {
    if err := ledger.Write(ctx, tx, event.ID); err != nil {
        if apperr.IsConflict(err) {
            return nil        // zaten işlenmiş, sessizce çık
        }
        return err
    }
    return stock.Reduce(ctx, tx, event.Barcode, event.Quantity)
})
```

Üç kural:

1. **Defter satırı ile iş AYNI transaction'da.** Ayrı olursa biri olup diğeri
   olmayabiliyor.
2. **Çakışmada sessizce `return nil`.** Hata atılmıyor; olay zaten işlenmiş,
   bu bir arıza değil.
3. **Anahtar varsayılan olarak `event_id`.** İkinci bir giriş yolu varsa (geri
   doldurma işi, toplu içe alma) iş anahtarı kullanılır ve gerekçesi koda yazılır.

Bu bir **kural**, liste değil. "Şu üç handler'da defter var" diye sabit bir liste
tutulmuyor; yeni bir handler yazılırken sorulacak soru şu: bu iş göreli mi?

## Neden diğerleri değil

### Inbox pattern (hazırlık kuyruğu olarak)

Gelen olayın tam gövdesiyle bir `inbox` tablosuna yazılması, ayrı bir
zamanlanmış işin onu sonradan okuyup işlemesi. Literatürde yaygın bir kalıp.

İki işi birlikte yapıyor.

**Dayanıklılık** — olayı işleyemeden kaybetmemek. Bu projede gerekmiyor: olay
zaten kendi veritabanımızdaki outbox satırından geliyor
([ADR-0014](0014-outbox.md)), kaybolmuyor. Aynı veritabanına ikinci bir kopya
yazmak koruma eklemiyor.

**Tekrar tespiti** — bu, karardaki defterle aynı iş.

Yani reddedilen şey hazırlık kuyruğu ve ikinci işçi; kabul edilen şey defterin
kendisi. Fark: hazırlık kuyruğu olayın tamamını saklayıp sonradan işliyor, defter
yalnız kimliği saklıyor ve işi hemen aynı transaction'da yapıyor.

Hazırlık kuyruğunun gizli bir maliyeti var: olay iki kez kalıcı hale geliyor
(outbox ve inbox), iki işçi tarafından okunuyor, ve her iki aşamada da
"işlendi" işaretinin işle aynı transaction'da olması gerekiyor. Bu üç noktadan
biri atlanırsa tekrar tespiti sessizce çalışmıyor — kalıbın kendisi doğru olsa
da uygulaması kırılgan.

### Her yerde defter tutmak

Her handler için `processed_events` kaydı. Tutarlı ve düşünmeyi azaltıyor.
Bedeli: her olay işlemede bir `INSERT` daha, ve kesin yazma yapan handler'lar
için hiçbir faydası yok — `ON CONFLICT DO UPDATE` zaten korunmuş.

### Hiç defter tutmamak, her şeyi kesin yazmaya zorlamak

Stok düşümünü "son stok şu olsun" biçiminde ifade etmek. Eşzamanlı iki satış
olduğunda son yazan kazanıyor ve bir satışın etkisi kayboluyor. Domain
vizyonunda eşzamanlılık korumasının gerekmediği yazılı ama bu veri kaybı
anlamına gelmez.

### Defteri işten ayrı bir transaction'da tutmak

"Bu olay işlendi mi?" kontrolünü işten önce, ayrı bir sorguyla yapmak; işi
yaptıktan sonra defter satırını ayrıca yazmak. Okunması kolay bir akış.

Reddedilme gerekçesi yarış durumu. İki olay aynı anda geldiğinde ikisi de
kontrolü geçiyor (ikisi de "işlenmemiş" görüyor), ikisi de işi yapıyor ve
biriken değer çift sayılıyor. Kontrolün kendisi bir koruma sağlamıyor; koruma
birincil anahtar çakışmasından geliyor ve o çakışmanın işle aynı transaction'da
olması gerekiyor. 1. kural bu yüzden kural.

## Sonuçlar

**İyi yönü**

- Olayın iki kez gelmesi veri bozmuyor.
- Çoğu handler ek tablo gerektirmiyor; defter yalnız gereken yerde.
- Defter satırı ile iş aynı transaction'da olduğu için yarış durumu yok.

**Bedeli**

- Hangi işin göreli olduğuna her yeni handler'da karar vermek gerekiyor;
  mekanik bir kural değil, muhakeme gerektiriyor.
- `processed_events` tabloları büyüyor; eski satırların temizlenmesi gerekiyor.
- Kesin yazma bazı akışlarda daha fazla veri çekmeyi gerektiriyor (son durumu
  hesaplamak için önce mevcut durumu okumak).

**Tetikleyici**

- Bir modül ayrı sürece taşınırsa o sınırda dayanıklılık garantisi kayboluyor ve
  gerçek bir inbox (hazırlık kuyruğu) gerekli hale geliyor.
