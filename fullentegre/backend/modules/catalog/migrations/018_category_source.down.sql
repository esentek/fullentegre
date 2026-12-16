-- Ürün kolonları önce: tablo duruyor, yalnız kolonlar düşüyor.
DROP INDEX IF EXISTS catalog.ix_products_source_category;
ALTER TABLE catalog.products
    DROP CONSTRAINT IF EXISTS ck_products_source_category;
ALTER TABLE catalog.products
    DROP COLUMN IF EXISTS source_category_external_id,
    DROP COLUMN IF EXISTS source_category_marketplace;

DROP TABLE IF EXISTS catalog.category_settings;
