-- Kalem bağı varyanta iniyor, varyant etiket taşıyor (ADR-0049).
--
-- Satılan birim varyant: barkod onda, satıcı kodu onda, fiyat onda.
-- Pazaryeri stoğu da barkod başına soruyor. Reçete ürün düzeyinde
-- kaldığı sürece bir ürünün bütün varyantları aynı kalemlere bakıyor ve
-- hepsi aynı stok sayısını üretiyordu: "38 Numara Mavi" tükendiğinde
-- "40 Numara Kırmızı" da tükenmiş görünüyordu.

-- ETİKET: kullanıcının varyantı kendi gözüyle ayırt etmesi için.
-- Hiçbir pazaryerine gitmiyor ve hiçbir öznitelik kimliğiyle
-- eşleşmiyor; pazaryerine giden ayrım o kanalın kendi formunda seçilen
-- öznitelik değerleri.
ALTER TABLE catalog.product_variants
    ADD COLUMN IF NOT EXISTS label varchar NOT NULL DEFAULT '';

-- BAĞ VARYANTA TAŞINIYOR.
--
-- Kolon EKLENİP DOLDURULMUYOR, baştan kuruluyor: karar alındığında
-- tabloda sıfır satır vardı. Veri olsaydı her bağın hangi varyanta
-- gideceği belirsiz kalırdı ve o soru göçle değil elle cevaplanırdı.
ALTER TABLE catalog.product_items
    DROP CONSTRAINT IF EXISTS uq_product_items_pair;
ALTER TABLE catalog.product_items
    DROP CONSTRAINT IF EXISTS product_items_product_id_fkey;
ALTER TABLE catalog.product_items
    DROP COLUMN IF EXISTS product_id;

ALTER TABLE catalog.product_items
    ADD COLUMN IF NOT EXISTS variant_id uuid NOT NULL;
ALTER TABLE catalog.product_items
    ADD CONSTRAINT product_items_variant_id_fkey
        FOREIGN KEY (variant_id)
        REFERENCES catalog.product_variants(id) ON DELETE CASCADE;
ALTER TABLE catalog.product_items
    ADD CONSTRAINT uq_product_items_pair UNIQUE (variant_id, item_id);

DROP INDEX IF EXISTS catalog.ix_product_items_variant;
CREATE INDEX ix_product_items_variant
    ON catalog.product_items (seller_id, variant_id);
