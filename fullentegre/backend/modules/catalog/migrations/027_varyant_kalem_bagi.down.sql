DROP INDEX IF EXISTS catalog.ix_product_items_variant;

ALTER TABLE catalog.product_items
    DROP CONSTRAINT IF EXISTS uq_product_items_pair;
ALTER TABLE catalog.product_items
    DROP CONSTRAINT IF EXISTS product_items_variant_id_fkey;
ALTER TABLE catalog.product_items
    DROP COLUMN IF EXISTS variant_id;

ALTER TABLE catalog.product_items
    ADD COLUMN IF NOT EXISTS product_id uuid NOT NULL;
ALTER TABLE catalog.product_items
    ADD CONSTRAINT product_items_product_id_fkey
        FOREIGN KEY (product_id) REFERENCES catalog.products(id)
        ON DELETE CASCADE;
ALTER TABLE catalog.product_items
    ADD CONSTRAINT uq_product_items_pair UNIQUE (product_id, item_id);

ALTER TABLE catalog.product_variants
    DROP COLUMN IF EXISTS label;
