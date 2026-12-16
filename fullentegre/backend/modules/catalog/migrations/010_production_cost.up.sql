-- Üretim maliyeti ve üretim kaydının kendi alanları.
--
-- ÜRETİM MALİYETİ BİRİM MALİYETİNDEN AYRI BİR ŞEY:
--
--   unit_price (hareketin alanı)  = satın alırken ÖDEDİĞİN fiyat
--   production_cost (kalemin alanı) = ürettirirken ödediğin fiyat
--
-- İkisi aynı kalemde birlikte yaşıyor: aynı poşeti bir gün hazır alıyorsun,
-- bir gün ürettiriyorsun. Tek alana sıkıştırmak ikisinden birini bozardı.
--
-- Kalemdeki değer VARSAYILAN: üretim girişinde üstüne yazılabiliyor, çünkü
-- fiyat ürettiren kişiye göre değişiyor.
ALTER TABLE catalog.items
    ADD COLUMN production_cost NUMERIC(18,4);

ALTER TABLE catalog.items
    ADD CONSTRAINT ck_items_production_cost
    CHECK (production_cost IS NULL OR production_cost >= 0);

-- ───────────────────────────────────────────────────────────────────────────
-- Üretim kaydının kendi maliyeti ve notu.
--
-- NEDEN KAYDIN ÜSTÜNDE: kalemdeki değer bugünün fiyatı, bu alan O ÜRETİMİN
-- fiyatı. Kalemin fiyatı sonradan değişince geçmiş üretimlerin maliyeti
-- değişmemek zorunda — reçete kopyasının dondurulmasıyla aynı gerekçe.
ALTER TABLE catalog.production_records
    ADD COLUMN unit_cost NUMERIC(18,4),
    ADD COLUMN operator_id UUID;

ALTER TABLE catalog.production_records
    ADD CONSTRAINT ck_production_records_unit_cost
    CHECK (unit_cost IS NULL OR unit_cost >= 0);

-- operator_id, üretimi yapan kişi.
--
-- ŞİMDİLİK BOŞ ve yabancı anahtarı YOK: üretim personelinin nerede
-- duracağına henüz karar verilmedi (iş ortağı mı, sistem kullanıcısı mı).
-- Kimlik şimdiden tutuluyor ki rapor ekranı hazır olduğunda veri geriye
-- dönük kaybolmasın.
