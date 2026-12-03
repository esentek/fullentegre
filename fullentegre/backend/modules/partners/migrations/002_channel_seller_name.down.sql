-- 002'nin geri alınması.
DROP INDEX IF EXISTS partners.uq_business_partners_channel_seller_name;

ALTER TABLE partners.business_partners
    DROP COLUMN IF EXISTS channel_seller_name;
