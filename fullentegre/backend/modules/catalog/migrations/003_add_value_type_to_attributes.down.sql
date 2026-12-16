DROP INDEX IF EXISTS catalog.ix_item_attributes_sayi;

ALTER TABLE catalog.item_attributes
    DROP CONSTRAINT IF EXISTS ck_item_attributes_value_type;

ALTER TABLE catalog.item_attributes
    DROP COLUMN IF EXISTS attr_number,
    DROP COLUMN IF EXISTS value_type;
