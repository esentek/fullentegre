-- Bağlantı durumuna CHECK kısıtı.
--
-- status kolonu düz VARCHAR olarak oluşturulmuştu ve her metni kabul ediyordu.
-- Domain tarafında dört geçerli durum var (ValidStatus); bu kısıt onun
-- veritabanı karşılığı. Koddaki bir yazım hatası artık satır yazamıyor.
--
-- disconnected bu adımda anlam kazanıyor: kullanıcı bağlantıyı kestiğinde
-- kimlik bilgisi silinmiyor, durum buna çekiliyor. failed'dan ayrı tutuluyor
-- çünkü biri hata, diğeri kullanıcının kararı.
ALTER TABLE account.platform_connections
    ADD CONSTRAINT platform_connections_status_check
    CHECK (status IN ('untested', 'ok', 'failed', 'disconnected'));
