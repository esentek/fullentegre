-- KATEGORİ KAYNAĞI AYARI (ADR-0044 §1).
--
-- Kurulum kategoriyi iki kaynaktan birinden alıyor ve aynı anda yalnız biri
-- açık. Kullanıcı ürün eklerken TEK kategori seçiyor; ikilik ekranda değil,
-- kaynağın hangisi olduğu ayarında.

CREATE TABLE catalog.category_settings (
    -- Satıcı başına tek satır: ayar satıcının kendi verisi (ADR-0036).
    seller_id      UUID        PRIMARY KEY,

    -- system — kurulumun kendi kurduğu ağaç (ADR-0043 madde 4)
    -- smart   — akıllı kategori servisi; ağaç pazaryerinden geliyor
    source_mode    VARCHAR     NOT NULL DEFAULT 'system',

    -- seen_sequence, değişiklik defterinde en son görülen sıra.
    --
    -- KURULUM TARAFINDA DURUYOR, serviste değil: "okudum" bilgisi
    -- kurulumun kendi verisi ve her kurulum farklı yerde kalmış olabilir.
    seen_sequence  BIGINT      NOT NULL DEFAULT 0,

    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_category_settings_mode
        CHECK (source_mode IN ('system', 'smart')),
    -- Sıra geriye gitmiyor.
    CONSTRAINT ck_category_settings_sequence CHECK (seen_sequence >= 0)
);

-- ───────────────────────────────────────────────────────────────────────────
-- Ürünün akıllı mod kategorisi.
--
-- İKİ AYRI ALAN ve bu bilerek böyle (ADR-0044 §8). Tek alan tutulup mod
-- değişiminde dönüştürülseydi dönüşüm KAYIPLI olurdu: iki ağacın karşılığı
-- birebir değil ve yanlış eşlenen bir kategori sessizce otururdu.
--
-- Ekranda yine TEK kategori görünüyor; aktif mod hangisinin sorulduğunu ve
-- gösterildiğini belirliyor. İkilik veride, kullanıcının gördüğü yerde
-- değil.
--
-- UUID DEĞİL METİN: bu kimlik pazaryerinin kimliği, bizim ürettiğimiz bir
-- kimlik değil.
-- ───────────────────────────────────────────────────────────────────────────
ALTER TABLE catalog.products
    ADD COLUMN source_category_marketplace VARCHAR,
    ADD COLUMN source_category_external_id VARCHAR;

-- İkisi birlikte dolu ya da birlikte boş: yarım kimlik kategoriyi
-- bulunamaz yapardı.
ALTER TABLE catalog.products
    ADD CONSTRAINT ck_products_source_category CHECK (
        (source_category_marketplace IS NULL
            AND source_category_external_id IS NULL)
        OR
        (length(btrim(coalesce(source_category_marketplace, ''))) > 0
            AND length(btrim(coalesce(source_category_external_id, ''))) > 0)
    );

-- "Bu kategoriye kaç ürünüm bağlı" sorusu: değişiklik şeridi her satır için
-- bunu soruyor.
CREATE INDEX ix_products_source_category
    ON catalog.products (seller_id, source_category_marketplace,
                         source_category_external_id)
    WHERE source_category_external_id IS NOT NULL;
