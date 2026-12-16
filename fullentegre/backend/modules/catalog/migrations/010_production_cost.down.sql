ALTER TABLE catalog.production_records
    DROP CONSTRAINT IF EXISTS ck_production_records_unit_cost;

ALTER TABLE catalog.production_records
    DROP COLUMN IF EXISTS operator_id,
    DROP COLUMN IF EXISTS unit_cost;

ALTER TABLE catalog.items
    DROP CONSTRAINT IF EXISTS ck_items_production_cost;

ALTER TABLE catalog.items
    DROP COLUMN IF EXISTS production_cost;
