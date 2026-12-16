-- 024'ün geri alınması.

DROP TABLE IF EXISTS catalog.channel_warehouse_addresses;

ALTER TABLE catalog.product_channel_targets
    DROP CONSTRAINT IF EXISTS fk_product_channel_targets_template;

DROP TABLE IF EXISTS catalog.transfer_templates;
