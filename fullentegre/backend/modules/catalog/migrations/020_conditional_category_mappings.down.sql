-- ROL:     DRIVEN ADAPTER
--          020'nin geri alınması: koşullu eşleşme kolonları ve uyarı tablosu
--          kaldırılır, tekillik anahtarı 019'daki hâline döner.
-- KALIP:   -

DROP TABLE IF EXISTS catalog.category_mapping_notes;

-- KOŞULLU SATIRLAR SİLİNİYOR. Eski anahtar bir kaynak kategoriye pazaryeri
-- başına tek satır veriyor; koşullu satırlar bırakılsaydı indeks kurulamazdı.
-- Hedefi boş satırlar da siliniyor: eski kısıtlar boş hedefe izin vermiyor.
DELETE FROM catalog.category_mappings
 WHERE attribute_id <> 0
    OR attribute_value_id <> 0
    OR status <> 'resolved'
    OR length(btrim(target_external_id)) = 0
    OR length(btrim(target_name)) = 0
    OR length(btrim(target_path)) = 0;

ALTER TABLE catalog.category_mappings
    DROP CONSTRAINT IF EXISTS ck_category_mappings_status,
    DROP CONSTRAINT IF EXISTS ck_category_mappings_target_presence,
    DROP CONSTRAINT IF EXISTS ck_category_mappings_attribute_pair,
    DROP CONSTRAINT IF EXISTS ck_category_mappings_attribute_name;

DROP INDEX IF EXISTS catalog.uq_category_mappings_source_target;

CREATE UNIQUE INDEX uq_category_mappings_source_target
    ON catalog.category_mappings
       (source_marketplace, source_external_id, target_marketplace);

ALTER TABLE catalog.category_mappings
    DROP COLUMN IF EXISTS attribute_id,
    DROP COLUMN IF EXISTS attribute_name,
    DROP COLUMN IF EXISTS attribute_value_id,
    DROP COLUMN IF EXISTS attribute_value_name,
    DROP COLUMN IF EXISTS status;

-- 019'un kaldırdığımız kısıtları geri geliyor.
ALTER TABLE catalog.category_mappings
    ADD CONSTRAINT ck_category_mappings_target_external
        CHECK (length(btrim(target_external_id)) > 0),
    ADD CONSTRAINT ck_category_mappings_target_name
        CHECK (length(btrim(target_name)) > 0),
    ADD CONSTRAINT ck_category_mappings_target_path
        CHECK (length(btrim(target_path)) > 0);
