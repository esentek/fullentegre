-- Paketin pazaryeri listelerinden İLK KAYBOLDUĞU an.
--
-- Niçin gerekli: bazı pazaryerleri iptal edilen siparişi ayrı bir listede
-- sunmuyor; sipariş yalnızca listelerden kayboluyor. Hepsiburada'nın
-- belgesi bunu açıkça yazıyor — /packages/.../cancelled uç noktası yok.
-- Kaybolan paket bizde son görüldüğü durumda sonsuza kadar kalıyordu.
--
-- Niçin VERİTABANINDA, bellekte değil: bellekte tutulursa sunucu her
-- yeniden başladığında bekleme süresi sıfırlanır ve kayıp paket hiç
-- kapanmaz.
--
-- NULL = paket son turda görüldü, kayıp adayı değil.

ALTER TABLE orders.packages
    ADD COLUMN missing_since TIMESTAMPTZ;

-- Süresi dolmuş adaylar bu indeksten bulunuyor.
CREATE INDEX ix_packages_missing_since
    ON orders.packages (missing_since)
 WHERE missing_since IS NOT NULL;
