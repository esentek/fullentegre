-- Kanal kategorisinin öznitelik şeması.
--
-- Her kanal, her kategorisi için kendi özellik listesini tutuyor: Topuk
-- Tipi, Renk, Cinsiyet, Beden. Liste kanaldan okunuyor ve burada
-- saklanıyor.
--
-- NEDEN SAKLANIYOR: kullanıcı kategoriyi seçtiği anda form dolmak zorunda.
-- Her seçimde dört kanala gitmek hem yavaş hem hız sınırını yiyor.
--
-- NEDEN ELLE YAZILMIYOR: kanal yeni bir öznitelik eklediğinde ekran kodu
-- değişmemeli. Daha önce kullanılan sistem de bunu doğru yapmıştı ve
-- tekrarlanmaya değer bulundu.

CREATE TABLE catalog.channel_category_attributes (
    id          UUID PRIMARY KEY,
    channel     VARCHAR NOT NULL,

    -- category_external_id, kanalın kategori kimliği.
    category_external_id VARCHAR NOT NULL,

    -- attribute_external_id, kanalın öznitelik kimliği.
    attribute_external_id VARCHAR NOT NULL,
    name        VARCHAR NOT NULL,

    -- required, kanalın bu alanı zorunlu tutup tutmadığı.
    -- Zorunlular formun BAŞINDA gösteriliyor; opsiyoneller kapalı geliyor
    -- çünkü bir kanalın opsiyonel listesi otuzdan fazla alan olabiliyor.
    required    BOOLEAN NOT NULL DEFAULT FALSE,

    -- variant_axis, bu özniteliğin VARYANT YAPIP yapmadığı.
    --
    -- Varyant yapan öznitelik formda varyant SAYISI KADAR soruluyor;
    -- diğerleri bir kez. Hangisinin varyant yaptığı kanala ve kategoriye
    -- göre değişiyor: aynı şeye bir kanal "Beden", biri "Ayakkabı
    -- Numarası", biri "Numara" diyor.
    variant_axis BOOLEAN NOT NULL DEFAULT FALSE,

    -- splits_card, değeri değişince kanalın AYRI İLAN KARTI açıp
    -- açmadığı. Bir kanalda renk böyle davranıyor: ayrı kart oluyor.
    -- Kullanıcıya bu fark anlatılıyor.
    splits_card BOOLEAN NOT NULL DEFAULT FALSE,

    -- allows_custom_value, serbest metne izin verilip verilmediği.
    -- Kapalıysa değer YALNIZ listeden seçilebiliyor; bir kanalda serbest
    -- metin kaçışı hiç yok.
    allows_custom_value BOOLEAN NOT NULL DEFAULT FALSE,

    -- allows_multiple_values, birden çok değer gönderilip gönderilemediği.
    allows_multiple_values BOOLEAN NOT NULL DEFAULT FALSE,

    -- display_order, kanalın verdiği sıra.
    display_order INT NOT NULL DEFAULT 0,

    fetched_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_channel_category_attributes_channel
        CHECK (length(btrim(channel)) > 0),

    CONSTRAINT ck_channel_category_attributes_category
        CHECK (length(btrim(category_external_id)) > 0),

    CONSTRAINT ck_channel_category_attributes_attribute
        CHECK (length(btrim(attribute_external_id)) > 0)
);

CREATE UNIQUE INDEX ux_channel_category_attributes
    ON catalog.channel_category_attributes
       (channel, category_external_id, attribute_external_id);

CREATE INDEX ix_channel_category_attributes_lookup
    ON catalog.channel_category_attributes
       (channel, category_external_id, required DESC, display_order);

-- ───────────────────────────────────────────────────────────────────────────
-- Özniteliğin değer listesi.
--
-- AYRI TABLO, çünkü bir özniteliğin binlerce değeri olabiliyor (renk,
-- beden, marka). Öznitelik satırının içine gömülseydi o satır tek başına
-- megabaytlarca olurdu ve liste için okunan her satır onu da taşırdı.
CREATE TABLE catalog.channel_attribute_options (
    id          UUID PRIMARY KEY,
    channel     VARCHAR NOT NULL,
    category_external_id  VARCHAR NOT NULL,
    attribute_external_id VARCHAR NOT NULL,

    value_external_id VARCHAR NOT NULL,
    value_label       VARCHAR NOT NULL,

    fetched_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_channel_attribute_options_value
        CHECK (length(btrim(value_external_id)) > 0)
);

CREATE UNIQUE INDEX ux_channel_attribute_options
    ON catalog.channel_attribute_options
       (channel, category_external_id, attribute_external_id,
        value_external_id);

CREATE INDEX ix_channel_attribute_options_lookup
    ON catalog.channel_attribute_options
       (channel, category_external_id, attribute_external_id, value_label);

-- ───────────────────────────────────────────────────────────────────────────
-- Ürün görselleri.
--
-- Görsel ürün düzeyinde: kanalların hepsi görseli kart düzeyinde istiyor
-- ve varyant başına ayrı görsel kabul etmiyor.
--
-- İKİ BİÇİM:
--   kaynak "url"   → kullanıcının yapıştırdığı adres, olduğu gibi gider
--   kaynak "file"  → yüklenen dosya; asıl kaynak YEREL, kanala verilen
--                    herkese açık adres TEK KULLANIMLIK
CREATE TABLE catalog.product_images (
    id          UUID PRIMARY KEY,
    seller_id   UUID NOT NULL,
    product_id  UUID NOT NULL
                REFERENCES catalog.products(id) ON DELETE CASCADE,

    -- position, sıra. İLK GÖRSEL VİTRİN görselidir.
    position    INT NOT NULL,

    -- source, görselin nereden geldiği: 'url' ya da 'file'.
    source      VARCHAR NOT NULL,

    -- original_url, yapıştırılan adres ('url' kaynağında dolu).
    original_url VARCHAR NOT NULL DEFAULT '',

    -- local_path, yüklenen dosyanın yereldeki yolu ('file' kaynağında
    -- dolu). ASIL KAYNAK BU.
    local_path  VARCHAR NOT NULL DEFAULT '',

    -- public_url, kanalın erişeceği herkese açık adres.
    -- Tek kullanımlık: ölürse yerelden yeniden üretiliyor.
    public_url  VARCHAR NOT NULL DEFAULT '',

    -- public_verified_at, adresin en son ne zaman doğrulandığı.
    -- Doğrulama adresi indirip gerçekten görsel döndüğüne bakıyor.
    public_verified_at TIMESTAMPTZ,

    content_type VARCHAR NOT NULL DEFAULT '',
    byte_size    BIGINT,

    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_product_images_source
        CHECK (source IN ('url', 'file')),

    -- KAYNAĞA GÖRE HANGİ ALANIN DOLU OLACAĞI ZORLANIYOR: yapıştırılan
    -- adresin yerel dosyası, yüklenen dosyanın da özgün adresi olmaz.
    CONSTRAINT ck_product_images_source_fields
        CHECK ((source = 'url'  AND original_url <> '' AND local_path = '')
            OR (source = 'file' AND local_path   <> '' AND original_url = '')),

    CONSTRAINT ck_product_images_position
        CHECK (position >= 1),

    CONSTRAINT ck_product_images_size
        CHECK (byte_size IS NULL OR byte_size > 0)
);

CREATE UNIQUE INDEX ux_product_images_position
    ON catalog.product_images (product_id, position);

CREATE INDEX ix_product_images_lookup
    ON catalog.product_images (seller_id, product_id, position);
