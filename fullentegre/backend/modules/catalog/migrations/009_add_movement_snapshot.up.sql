-- Hareketin DONDURDUĞU alanlar.
--
-- Giriş yapılırken elle girilen bilgi hareketin kendi üstünde kalıyor. Kalem
-- sonradan değişse bile bu satırlar değişmiyor.
--
-- NEDEN: marka, satın alma linki ve KDV oranı bugüne kadar yalnız kalemin
-- üstünde duruyordu. Bir kalemin on girişi varsa onunun "detayı" kalemin o
-- anki değerlerini gösteriyordu — yani on hareketin onunda aynı şeyi. Hangi
-- girişin hangi markadan, hangi fiyata, hangi KDV oranıyla geldiği
-- okunamıyordu.
--
-- NEDEN AYRI TABLO DEĞİL: ilişki birebir. Her hareketin tam bir takımı var,
-- eksiği olanı yok. Ayrı tablo her okumaya bir birleştirme ekler ve
-- karşılığında hiçbir şey vermez. production_components ayrı tablodur çünkü
-- oradaki ilişki bire-çok: bir üretim kaydının n bileşen satırı var.
--
-- Tedarikçi (supplier_id) ve birim fiyat (unit_price) zaten harekette; bu göç
-- takımın geri kalanını ekliyor.
--
-- GÖÇ ÖNCESİ SATIRLAR BOŞ KALIYOR. Kalemin bugünkü değeri eski satırlara
-- KOPYALANMIYOR: kopyalamak olmayan bir geçmiş uydurmak olurdu. Ekran boş
-- alanı "o gün kaydedilmemiş" olarak gösteriyor.

ALTER TABLE catalog.stock_movements
    ADD COLUMN supplier_brand   VARCHAR NOT NULL DEFAULT '',
    ADD COLUMN supplier_barcode VARCHAR NOT NULL DEFAULT '',
    ADD COLUMN purchase_url     VARCHAR NOT NULL DEFAULT '',
    ADD COLUMN description      VARCHAR NOT NULL DEFAULT '',
    ADD COLUMN vat_rate         NUMERIC(5,2);

-- Kalemdeki kuralın aynısı (ck_items_vat_rate).
ALTER TABLE catalog.stock_movements
    ADD CONSTRAINT ck_stock_movements_vat_rate
    CHECK (vat_rate IS NULL OR vat_rate >= 0);

-- ───────────────────────────────────────────────────────────────────────────
-- Düzeltmenin bağı.
--
-- Düzeltme ÜÇ satır yazıyor:
--
--   A  Mal Girisi  +100                           <- kapandi
--   B  Mal Girisi  -100   reverses_movement_id=A
--   C  Mal Girisi  + 10   corrects_movement_id=A  <- yasayan satir
--
-- NEDEN reverses_movement_id YENİDEN KULLANILMADI: o alan "bu satır şu
-- satırın tersidir" demek. C bir ters hareket değil, yeni bir gerçek hareket.
-- Alanı C'ye yazmak A'yı ikinci kez kapatılmış saymak olur ve "kapanmış
-- hareketleri gizle" süzgeci C'yi de gizlerdi — kullanıcı düzeltmenin
-- sonucunu hiç görmezdi.
--
-- Kendine referans: düzeltilen hareket aynı tablodadır.
ALTER TABLE catalog.stock_movements
    ADD COLUMN corrects_movement_id UUID
        REFERENCES catalog.stock_movements (id);

-- Bir hareket yalnız BİR KERE düzeltilebiliyor (spec: kapanmış hareket
-- yeniden düzeltilemez). İkinci düzeltme, düzeltmenin kendi satırı üzerinden
-- yapılıyor.
CREATE UNIQUE INDEX uq_stock_movements_corrects
    ON catalog.stock_movements (corrects_movement_id)
    WHERE corrects_movement_id IS NOT NULL;

-- Aynı satır hem ters hem düzeltme olamaz: B tersi, C düzeltmesi.
ALTER TABLE catalog.stock_movements
    ADD CONSTRAINT ck_stock_movements_duzeltme_tek_rol
    CHECK (reverses_movement_id IS NULL OR corrects_movement_id IS NULL);
