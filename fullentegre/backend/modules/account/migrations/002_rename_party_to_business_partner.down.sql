-- 002'nin geri alınması: adlandırma eski haline döner.
ALTER INDEX IF EXISTS account.uq_connections_business_partner_platform
    RENAME TO uq_connections_party_platform;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM information_schema.columns
         WHERE table_schema = 'account'
           AND table_name   = 'platform_connections'
           AND column_name  = 'business_partner_id'
    ) THEN
        ALTER TABLE account.platform_connections
            RENAME COLUMN business_partner_id TO party_id;
    END IF;
END $$;
