-- party -> business_partner adlandırma düzeltmesi.
--
-- Context'in adı party iken bu kolon party_id olarak oluşturuldu. Terim
-- "iş ortağı" / BusinessPartner olarak değiştiğinde Go kodu ve 001 dosyası
-- güncellendi, ama 001 zaten uygulanmış olduğu için mevcut veritabanlarında
-- kolon party_id olarak kaldı. Sonuç: INSERT ve SELECT'ler 500 veriyordu.
--
-- Koşullu yazıldı çünkü iki farklı durum var:
--   - Eski veritabanı: kolon party_id, yeniden adlandırılması gerekiyor.
--   - Sıfırdan kurulan veritabanı: 001 kolonu zaten business_partner_id
--     oluşturuyor, bu adımın hiçbir şey yapmaması gerekiyor.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM information_schema.columns
         WHERE table_schema = 'account'
           AND table_name   = 'platform_connections'
           AND column_name  = 'party_id'
    ) THEN
        ALTER TABLE account.platform_connections
            RENAME COLUMN party_id TO business_partner_id;
    END IF;
END $$;

-- İndeks adı her iki durumda da eski terimi taşıyor (001 onu
-- uq_connections_party_platform olarak oluşturuyor).
ALTER INDEX IF EXISTS account.uq_connections_party_platform
    RENAME TO uq_connections_business_partner_platform;
