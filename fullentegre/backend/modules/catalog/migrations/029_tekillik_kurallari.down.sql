DROP INDEX IF EXISTS catalog.ux_product_variants_merchant_sku;

DROP INDEX IF EXISTS catalog.ux_product_variants_barcode;
CREATE UNIQUE INDEX ux_product_variants_barcode
    ON catalog.product_variants (product_id, barcode)
    WHERE barcode <> '';

DROP INDEX IF EXISTS catalog.ux_products_system_code;
ALTER TABLE catalog.products
    DROP COLUMN IF EXISTS system_code;

ALTER TABLE catalog.product_variants
    ADD COLUMN IF NOT EXISTS system_code varchar NOT NULL DEFAULT '';
CREATE UNIQUE INDEX ux_product_variants_system_code
    ON catalog.product_variants (seller_id, system_code)
    WHERE system_code <> '';
