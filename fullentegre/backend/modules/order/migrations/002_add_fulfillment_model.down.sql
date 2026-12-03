DROP INDEX IF EXISTS orders.ix_orders_special_fulfillment;

ALTER TABLE orders.orders
    DROP CONSTRAINT IF EXISTS ck_orders_fulfillment_model;

ALTER TABLE orders.orders
    DROP COLUMN IF EXISTS fulfillment_model,
    DROP COLUMN IF EXISTS country_code;
