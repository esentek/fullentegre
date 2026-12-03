DROP INDEX IF EXISTS orders.ix_packages_claim_deadline;

ALTER TABLE orders.packages
    DROP COLUMN IF EXISTS claim_deadline;
