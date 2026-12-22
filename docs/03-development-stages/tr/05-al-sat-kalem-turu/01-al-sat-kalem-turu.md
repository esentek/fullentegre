# Al-sat kalem türü

- **Tarih:** 2026-12-12
- **Ekran:** Kalemler Yönetimi (Yeni Kalem Ekle · Ana Kalemler · Asıl Kalemler)
- **OpenSpec change:** `15-al-sat-kalem-turu`

## Ne istendi

Kalem türü üç değer taşıyordu: üretim bileşeni, sarf bileşeni, işletme
bileşeni. Hazır alınıp doğrudan satılan mal — bebek bezi, ıslak mendil,
sabun — bu üçünün hiçbirine oturmuyordu ve "üretim bileşeni" olarak
kaydediliyordu.

Dördüncü bir tür istendi. İlk olarak `ticari mal` adı önerildi ve
beğenilmedi; öteki üçü "bileşeni" diye bittiği için listeyi tutarsız
yapıyordu. `Al-sat bileşeni` seçildi.

İki listenin süzgeç düzeni de istendi: süzgeçler tek kutuda toplanacak,
satıcı kutunun üst kenarında ayrı duracak ve içinde sıra ana kalem →
bileşen türü → ara olacak. Ana Kalemler sayfasında tür süzgeci hiç yoktu,
eklenecek.

## Ne yapıldı

- **Dördüncü tür eklendi:** `Al-sat bileşeni` (`resale_good`). Ekrandaki
  sıra üretim · al-sat · sarf · işletme.
- **Tür artık hiçbir alanı kısıtlamıyor.** Al-sat bileşeninin de reçetesi
  olabiliyor: gelen mala etiket yapıştırmak, ip bağlamak ya da iki malı
  birleştirmek bir reçete satırı. Reçete yazmak türü değiştirmiyor.
- **"Al-sat bileşeni" ile "reçetesi olmayan kalem" ayrıldı.** İkisi
  birbirine karışıyordu. Tür maliyetin nereye bindiğini söylüyor; reçetenin
  varlığı kalemin üretilip üretilmediğini söylüyor. Spec, sözlük ve ekran
  ipucu bunu açıkça yazıyor.
- **Ana Kalemler sayfasına tür süzgeci eklendi.** Tür ana kalemin kendi
  alanı değil; süzgeç altında o türden **en az bir** kalem bulunan
  kategorileri getiriyor. Süzgeç SQL'de ve sayfalamayla aynı sorguda —
  uygulamada süzülse sayaç ve sayfa bozulurdu.
- **İki listenin süzgeç kartı yeniden düzenlendi.** Satıcı kartın üst
  kenarındaki şeride taşındı; satıcı bir süzgeç değil, hangi defterin açık
  olduğunu söylüyor. Tür kutusu aramanın önüne alındı ve etiketi
  `BİLEŞEN TÜRÜ` oldu — eskiden en sağda, aramadan sonra duruyordu.
- **Ana kalem düzeltme sayfasındaki tür adları düzeltildi.** "Sarf
  Malzemesi" ve "İşletme Malzemesi" yazıyordu; sunucu "Sarf Bileşeni" ve
  "İşletme Bileşeni" dönüyor ve aynı tür iki ekranda iki adla görünüyordu.
- **Var olan kalemler taşınmadı.** Migration hiçbir satırın türünü
  değiştirmedi. Pratikte taşınacak veri de çıkmadı: dördüncü tür
  eklenmeden önce sistemde al-sat olarak düşünülmüş bir kalem yoktu.
  Kural ileriye dönük duruyor — otomatik tahmin reddedildi, çünkü
  "reçetesi olmayan kalem al-sat olsun" yanlış: dışarıdan alınan
  bobinin de reçetesi yok ama ürünün içine giriyor.

## Context ve kod

| | |
|---|---|
| Context | `Katalog` |
| Value object | `ItemType` (dört değer) |
| Şema ve tablo | `catalog.items` (`ck_items_type` kısıtı), `catalog.item_groups` |
| Mekanizma | migration · `EXISTS` ile kategori süzgeci · tek kaynaktan tür metni |
| Backend | `domain/item_type.go` · `application/response.go` (`ItemTypeText`, yeni `ItemTypeDescription`) · `application/port.go` · `query/list_item_groups_handler.go` · `postgres/item_repository.go` · `openapi.yaml` |
| Masaüstü | `itemeditform` · `itemlistpage` · `itemgrouppage` · `itemgroupdetailpage` |

## Uygulanan kararlar

- [ADR-0042](../../../02-architecture/adr/tr/0042-al-sat-kalem-turu.md) al-sat
  kalem türü — bu change'le birlikte yazıldı
- [ADR-0041](../../../02-architecture/adr/tr/0041-katalog-kalem-modeli.md) kalem
  modeli; iki maddesi ADR-0042'ye taşındı, geri kalanı yürürlükte
- [ADR-0040](../../../02-architecture/adr/tr/0040-use-case-yerlesimi.md) command
  / query ayrımı
- [ADR-0037](../../../02-architecture/adr/tr/0037-kod-ve-belge-dili.md) kod adı
  İngilizce (`resale_good`), anlatım Türkçe
- [ADR-0036](../../../02-architecture/adr/tr/0036-guvenlik-tabani.md) kayıt
  sahipliği — iki süzgeç de satıcı kimliğiyle çalışıyor
- [ADR-0035](../../../02-architecture/adr/tr/0035-api-sozlesmesi.md) `openapi.yaml`
  enum'u ve yeni `item_type` parametresi
- [ADR-0029](../../../02-architecture/adr/tr/0029-test-stratejisi.md) gerçek
  PostgreSQL ile kategori süzgeci testi
- [ADR-0025](../../../02-architecture/adr/tr/0025-dogrulama.md) tanımsız tür tek
  yerde reddediliyor
- [ADR-0017](../../../02-architecture/adr/tr/0017-migration.md) `014_item_type_resale_good`

## Doğrulama

| Ne | Sonuç |
|---|---|
| Migration | `schema_migrations_catalog` = 14, dirty = false; kısıt dört değeri taşıyor |
| Go testleri | `./modules/catalog/... ./cmd/server/...` exit 0 |
| Ekran testleri | 32 passed, 0 failed |
| Canlı uçtan uca | 26 kontrol, hepsi geçti |

Canlı testte doğrulananlar: al-sat türünde kalem açılıyor ve `item_type_text`
`Al-sat Bileşeni` dönüyor · reçete yazılınca tür değişmiyor · stok girişi
yapılınca reçetedeki bileşen düşmüyor · tanımsız tür 400 veriyor · kalem
listesi tür süzgeci iki yönde de doğru süzüyor · ana kalem süzgeci "en az bir
kalem" kuralıyla çalışıyor · süzgeçle sayfalama ve toplam bozulmuyor ·
tedarik raporunda görünüyor, üretim raporunda görünmüyor.

## Açık kalan

Bir madde kapsam dışında bırakıldı ve bilerek: **`panel.urun` izni kalem ile
ürünü birlikte açıyor.** Depo elemanı ile katalog elemanının ayrılması için
izin ikiye bölünmeli (`panel.stok` + `panel.urun`). Konuşuldu, bu change'e
alınmadı.
