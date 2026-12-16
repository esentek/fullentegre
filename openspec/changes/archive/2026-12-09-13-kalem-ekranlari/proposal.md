# Proposal

Üç parça tek change'de: üçü de **Kalemler listesi** ve **Yeni Kalem
Ekle / Güncelle** ekranlarına dokunuyor, ayrı ayrı izlenmeleri
anlamsızdı.

## A · Kalem silme ve satır düğmeleri

### Neden

Kalemler sayfası listeyi gösteriyor ama okunmuyor. Üç sorun var:

- **Satır çok ince.** Varsayılan `QTableWidget` satır yüksekliği ile yedi
  kolon yan yana sıkışıyor; göz hangi değerin hangi kolona ait olduğunu
  ayıramıyor.
- **Kolonlar kesiliyor.** Stok kodu ve barkod `A4100Lü1…` diye kırpılıyor.
  Kolon genişlikleri içeriğe göre ayarlanmıyor, yalnız ad kolonu esniyor.
- **İşlem düğmeleri satırda değil.** `Düzelt` ve `Hareket Girişi` üst
  çubukta duruyor ve önce satır seçilmesini bekliyor. Kullanıcı kalemi
  listede görüyor ama üzerinde bir şey yapmak için gözünü sayfanın üstüne
  taşımak zorunda.

Buna ek olarak **kalem silme hiç yok.** Ne masaüstünde düğme var ne de
sunucuda uç. Yanlış açılmış bir kalem listede kalıcı duruyor.

### Ne değişiyor

**Masaüstü — Kalemler listesi**

- Satır yüksekliği sabitleniyor, yazı boyu ve kolon genişlikleri okunacak
  hâle geliyor. Kesilen değer kalmıyor.
- Her satırın sonunda `Güncelle` ve `Sil` düğmeleri. `Düzelt` üst çubuktan
  kalkıyor; `Hareket Girişi` seçime bağlı olarak kalıyor.
- `Güncelle` kalemi **Yeni Kalem Ekle ile aynı formda** açıyor ve kalemin
  bilgilerini dolduruyor. Form zaten var (`ItemEditForm::duzelt`); eksik
  olan yalnız satırdan çağrılması.
- `Sil` onay soruyor; sunucu reddederse sebebi kullanıcıya gösteriyor.
- Sayfanın stili tek bir kural tablosundan veriliyor (ADR-0025 çizgisi:
  tekrar eden ekran kodu yazılmaz).

**Backend — kalem silme**

- Yeni uç: `DELETE /api/catalog/items/:id`.
- Silme **koşullu**: hareketi olan ya da başka bir kalemin içeriğinde geçen
  kalem silinmez. İkisi de ayrı hata kodu ve ayrı Türkçe mesaj döner.
- Silinebilen kalemin kendi özellikleri ve kendi içerik satırları aynı
  işlemde siliniyor: yarısı silinmiş kalem olmaz.

Kapsam dışı — bilerek:

- **Yumuşak silme (arşiv / pasife alma) yok.** Hareketi olan kalem zaten
  silinemiyor; silinebilen kalem hiç kullanılmamış kalem demek ve onu
  arşivde tutmanın bir karşılığı yok.
- Toplu silme yok. Satır satır.
- Listeye yeni kolon eklenmiyor; var olanlar okunur hâle geliyor.

### Etki

- `catalog/item-ledger` spec'i: silme kuralı ekleniyor.
- Şema değişmiyor. Migration yok.
- `openapi.yaml`'a bir uç, `guards` tablosuna satır gerekmiyor
  (`/api/catalog` öneki zaten korunuyor).

## B · Ana kalem adı seçimi

### Neden

Ana Kalem Adı her seferinde elle yazılıyor. Kutuya öneri bağlamak tek
başına yetmiyor: var olan arama ucu (`/items/search`) **bütün** kalemleri
döndürüyor ve ana kalem kutusunda tedarikçi kalem adları çıkıyor.

Ayrım için iki kural var, biri yanlış:

| Kural | Sonuç |
|---|---|
| "Reçetesi olan ana kalemdir" | **Yanlış.** İçeriği boş yeni ana kalemin reçetesi yok; listeden düşer. |
| "Hiçbir kalemin bileşeni olmayan ana kalemdir" | **Doğru.** Boş ana kalem kapsanıyor, asıl kalem kapsam dışı. |

### Ne değişiyor

- Yeni uç: `GET /api/v1/catalog/items/root-names`. Adlar tekil, sıralama
  en yakın eşleşmeden uzağa, yanıt toplam tekil ad sayısını taşıyor.
- Kutuya odaklanınca liste açılıyor, en çok 10 ad; fazlası varsa sonda
  `Tüm Ana Kalemleri Gör (N)`.
- Seçmek yalnız **adı yazıyor**, var olan kalemi açmıyor.

Kapsam dışı: ad tekilliği yok, aynı adda ikinci ana kalem açılabiliyor
(kullanıcının kararı).

## C · Satır görünümü, açılış düzeltmesi, sütunlar

### Neden

Asıl kalem kaydedildikten sonra içerik satırında dört sütun boş
görünüyordu. Sebep tek: **kalem yazma yanıtları `unit_name`, `balance` ve
eşik alanlarını hiç doldurmuyordu**; ekran yanıtı satıra işlediği için
dolu değerlerin üstüne boş geçiyordu.

Buna bağlı: **başlangıç miktarı ve birim maliyeti sonradan
değiştirilemiyordu** — güncelleme isteğinde o alanlar yoktu.

Ayrıca Kalemler listesindeki `Neyden Oluşur` sütununun karşılığı kalmadı;
eksik olan şey satırın hangi ana kaleme ait olduğuydu.

### Ne değişiyor

- Oluşturma ve güncelleme yanıtları `unit_name`, `balance`,
  `low_stock_threshold` ve `is_below_threshold` taşıyor.
- Güncelleme **açılış miktarı ve birim maliyeti** kabul ediyor. Tek
  hareket açılışsa düzeltiliyor; başka hareket varsa reddediliyor
  (`catalog.opening_locked`) — eldeki miktar hareketlerin toplamı
  (ADR-0041).
- Kalem listesi her satırda **ana kalem adını** taşıyor.
- Kalemler sütunları: `Ana Kalem · Asıl Kalem Adı · Stok Kodu · Barkod ·
  Şuanki Miktar · Birim · Tür · işlem`. `Neyden Oluşur` kalktı.
- `Güncelle`, hareket geçmişinin üstünde asıl kalem formunu açıyor.

### Etki

- `catalog/item-ledger` spec'i: beş yeni gereksinim.
- Şema değişmiyor, migration yok.
