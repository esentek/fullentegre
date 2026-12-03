-- 003'ün geri alınması: durum kısıtı kaldırılır, kolon yine her metni kabul
-- eder hâle döner.
ALTER TABLE account.platform_connections
    DROP CONSTRAINT IF EXISTS platform_connections_status_check;
