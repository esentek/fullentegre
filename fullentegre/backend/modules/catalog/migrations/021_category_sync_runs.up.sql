-- ROL:     DRIVEN ADAPTER
--          Pazaryeri kategori çekimlerinin kaydını tutan tablo
--          (ADR-0047 §3, §6, §7).
-- KALIP:   -

-- PAZARYERİ BAŞINA TEK SATIR. Çekim geçmişi tutulmuyor, yalnız son durum:
-- ekranın sorduğu soru "en son ne oldu", "geçen ay ne olmuştu" değil.
-- Geçmiş istenirse değişiklik defteri zaten tutuyor.
CREATE TABLE catalog.category_sync_runs (
    marketplace       VARCHAR     NOT NULL PRIMARY KEY,

    -- last_attempt_at, son DENEMENİN zamanı; başarısız olsa da yazılıyor.
    --
    -- "Haftası doldu mu" sorusu buna bakıyor. Yalnız başarılar sayılsaydı
    -- sürekli düşen bir pazaryeri her turda yeniden denenirdi.
    last_attempt_at   TIMESTAMPTZ NOT NULL,

    -- last_success_at, son BAŞARILI çekimin zamanı. Ekran "ağaç ne kadar
    -- bayat" sorusunu bununla cevaplıyor.
    last_success_at   TIMESTAMPTZ,

    -- Son başarılı çekimin sonuçları.
    category_count    INTEGER     NOT NULL DEFAULT 0,
    change_count      INTEGER     NOT NULL DEFAULT 0,

    -- failure, son deneme başarısızsa sebebi; başarılıysa boş.
    --
    -- "BAĞLANTI YOK" İLE "ÇEKİLEMEDİ" AYRI GÖRÜNMEK ZORUNDA (ADR-0047 §3)
    -- ve ikisini ayıran şey bu metin. Boş bırakılsaydı ekran yalnız
    -- "çekilemedi" diyebilirdi.
    failure           TEXT        NOT NULL DEFAULT '',

    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_category_sync_runs_marketplace
        CHECK (length(btrim(marketplace)) > 0),
    CONSTRAINT ck_category_sync_runs_counts
        CHECK (category_count >= 0 AND change_count >= 0)
);
