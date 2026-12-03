DROP INDEX IF EXISTS orders.ix_packages_missing_since;

ALTER TABLE orders.packages
    DROP COLUMN IF EXISTS missing_since;
