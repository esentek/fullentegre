-- Kanal yayını: bir varyantın bir kanala hangi değerlerle gideceği.
--
-- Aynı varyant her kanala aynı değerlerle gitmiyor. Biri barkodu on üç
-- haneye tamamlıyor, biri satıcı kodunu büyük harfe çeviriyor, biri
-- indirimsiz fiyat kavramını hiç tanımıyor. Bu tablo o farkı tutuyor.
--
-- SATIR (VARYANT × KANAL) DÜZEYİNDE, ürün düzeyinde DEĞİL.
--
-- Daha önce kullanılan sistem bunu ürün düzeyinde tuttu, arayüzde varyant
-- düzeyinde topladı, yalnız ilk varyantın satırını okudu ve bütün
-- varyantlara bastı. Çok varyantlı üründe veri sessizce kayboluyordu.

CREATE TABLE catalog.channel_publications (
    id           UUID PRIMARY KEY,
    seller_id    UUID NOT NULL,
    variant_id   UUID NOT NULL
                 REFERENCES catalog.product_variants(id) ON DELETE CASCADE,

    -- channel, kanalın kodu: trendyol, hepsiburada, n11, pazarama,
    -- ideasoft…
    --
    -- KISIT LİSTESİ YOK. Kanal listesi veriden geliyor; şemaya yazılsaydı
    -- her yeni kanal bir migration demek olurdu.
    channel      VARCHAR NOT NULL,

    -- Kanala gidecek değerler. Hepsi ortak değerden TÜRETİLMİŞ başlar.
    barcode      VARCHAR NOT NULL DEFAULT '',
    merchant_sku VARCHAR NOT NULL DEFAULT '',
    list_price   NUMERIC(18,4),
    sale_price   NUMERIC(18,4),
    stock        INT,
    vat_rate     NUMERIC(5,2),

    -- ELLE YAZILMIŞ ALANLAR.
    --
    -- Bir alan elle yazıldıysa ortak değer değişse bile KORUNUYOR;
    -- yazılmadıysa ortak değerden yeniden hesaplanıyor.
    --
    -- NEDEN AYRI AYRI KOLON, serbest bir liste değil: alan kümesi küçük ve
    -- durağan. Serbest liste olsaydı yazım hatası sessizce yutulurdu —
    -- daha önce kullanılan sistemde serbest torba tam bunu yapıyordu.
    barcode_overridden      BOOLEAN NOT NULL DEFAULT FALSE,
    merchant_sku_overridden BOOLEAN NOT NULL DEFAULT FALSE,
    list_price_overridden   BOOLEAN NOT NULL DEFAULT FALSE,
    sale_price_overridden   BOOLEAN NOT NULL DEFAULT FALSE,
    stock_overridden        BOOLEAN NOT NULL DEFAULT FALSE,
    vat_rate_overridden     BOOLEAN NOT NULL DEFAULT FALSE,

    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_channel_publications_channel
        CHECK (length(btrim(channel)) > 0),

    CONSTRAINT ck_channel_publications_prices
        CHECK ((list_price IS NULL OR list_price >= 0)
           AND (sale_price IS NULL OR sale_price >= 0)),

    CONSTRAINT ck_channel_publications_stock
        CHECK (stock IS NULL OR stock >= 0),

    CONSTRAINT ck_channel_publications_vat
        CHECK (vat_rate IS NULL OR (vat_rate >= 0 AND vat_rate <= 100))
);

-- BİR VARYANTIN BİR KANALDA TEK SATIRI VAR.
CREATE UNIQUE INDEX ux_channel_publications_variant_channel
    ON catalog.channel_publications (variant_id, channel);

-- Ürün başına toplu okuma bu indeksten geçiyor: ekran bir ürünün bütün
-- varyantlarının bütün kanal satırlarını TEK sorguda istiyor.
CREATE INDEX ix_channel_publications_lookup
    ON catalog.channel_publications (seller_id, variant_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Kanal seçimi: bir ürünün hangi kanala, hangi satıcı hesabından ve hangi
-- aktarım şablonuyla gideceği.
--
-- NEDEN AYRI TABLO: kanal yayını VARYANT başına, kanal seçimi ÜRÜN başına.
-- Üç varyantlı bir ürünü iki satıcıya göndermek, üç varyant × iki satıcı
-- değil; ürün × satıcı. Seçimi varyant satırına koymak aynı bilgiyi üç kez
-- yazmak olurdu.
CREATE TABLE catalog.product_channel_targets (
    id          UUID PRIMARY KEY,
    seller_id   UUID NOT NULL,
    product_id  UUID NOT NULL
                REFERENCES catalog.products(id) ON DELETE CASCADE,
    channel     VARCHAR NOT NULL,

    -- target_partner_id, ürünün gönderileceği SATICI. Kanal hesabının
    -- sahibi olan iş ortağı.
    --
    -- Yabancı anahtar yok: iş ortağı partners şemasında (ADR-0016).
    target_partner_id UUID NOT NULL,

    -- template_id, o satıcının o kanaldaki aktarım şablonu.
    -- Şablon tablosu 024'te açılıyor; yabancı anahtar orada ekleniyor.
    template_id UUID,

    -- channel_category_external_id, o kanalda seçilen kategori.
    --
    -- EŞLEŞTİRMEDEN GELİYOR AMA KİLİTLİ DEĞİL: kullanıcı değiştirebiliyor.
    -- Boşsa eşleştirmenin verdiği varsayılan kullanılıyor.
    channel_category_external_id VARCHAR NOT NULL DEFAULT '',

    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_product_channel_targets_channel
        CHECK (length(btrim(channel)) > 0)
);

CREATE UNIQUE INDEX ux_product_channel_targets
    ON catalog.product_channel_targets (product_id, channel, target_partner_id);

CREATE INDEX ix_product_channel_targets_lookup
    ON catalog.product_channel_targets (seller_id, product_id);

-- ───────────────────────────────────────────────────────────────────────────
-- Kanal öznitelik değerleri: kullanıcının o kanalın formunda doldurduğu
-- değerler.
--
-- VARYANT YAPAN ÖZNİTELİK VARYANT BAŞINA, diğerleri ürün başına. İkisini
-- tek tabloda tutmak için variant_id boş bırakılabiliyor:
--
--   variant_id NULL   → ürün düzeyinde, bütün varyantlara aynı gidiyor
--   variant_id dolu   → o varyanta ait (renk, beden gibi)
CREATE TABLE catalog.channel_attribute_values (
    id           UUID PRIMARY KEY,
    seller_id    UUID NOT NULL,
    product_id   UUID NOT NULL
                 REFERENCES catalog.products(id) ON DELETE CASCADE,
    variant_id   UUID
                 REFERENCES catalog.product_variants(id) ON DELETE CASCADE,
    channel      VARCHAR NOT NULL,

    -- attribute_external_id, kanalın öznitelik kimliği.
    attribute_external_id VARCHAR NOT NULL,

    -- İKİ AYRI DEĞER ALANI, çünkü kanallar iki ayrı şey istiyor:
    --   value_external_id  listeden seçilen değerin kimliği
    --   value_text         serbest metin
    -- Bir kanal yalnız kimlik kabul ediyor, biri yalnız metin, ikisi de
    -- özniteliğe göre değişiyor.
    value_external_id VARCHAR NOT NULL DEFAULT '',
    value_text        VARCHAR NOT NULL DEFAULT '',

    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_channel_attribute_values_channel
        CHECK (length(btrim(channel)) > 0),

    CONSTRAINT ck_channel_attribute_values_attribute
        CHECK (length(btrim(attribute_external_id)) > 0),

    -- EN AZ BİRİ DOLU: boş iki alan "değer girildi" demek değil.
    CONSTRAINT ck_channel_attribute_values_filled
        CHECK (value_external_id <> '' OR value_text <> '')
);

-- Ürün düzeyindeki değer: varyantı olmayan satır bir kez yazılır.
CREATE UNIQUE INDEX ux_channel_attribute_values_product
    ON catalog.channel_attribute_values
       (product_id, channel, attribute_external_id)
    WHERE variant_id IS NULL;

-- Varyant düzeyindeki değer: varyant başına bir kez.
CREATE UNIQUE INDEX ux_channel_attribute_values_variant
    ON catalog.channel_attribute_values
       (variant_id, channel, attribute_external_id)
    WHERE variant_id IS NOT NULL;

CREATE INDEX ix_channel_attribute_values_lookup
    ON catalog.channel_attribute_values (seller_id, product_id, channel);
