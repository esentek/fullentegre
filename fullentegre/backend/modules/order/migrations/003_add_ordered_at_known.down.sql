DROP INDEX IF EXISTS orders.ix_orders_unknown_date;

ALTER TABLE orders.orders
    DROP COLUMN IF EXISTS ordered_at_known;
