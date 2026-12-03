-- Şema adı "order" değil "orders": ORDER SQL'de ayrılmış kelime ve her
-- sorguda tırnak gerektiriyor; bir kez unutulması çalışma anında sözdizimi
-- hatası demek. Context adı yine Order (05-sozluk).
CREATE SCHEMA IF NOT EXISTS orders;

-- Sipariş: müşterinin verdiği taahhüt. Hangi kapıdan girdiğine bakılmaz;
-- kanal farkı sınır değil, aynı sınırın içindeki varyasyon.
CREATE TABLE orders.orders (
    id                   UUID        PRIMARY KEY,
    -- Kayıt sahipliği (ADR-0036): hiçbir sorgu yalnız id ile çalışmaz.
    seller_id            UUID        NOT NULL,
    channel              VARCHAR     NOT NULL,
    -- Yalnız çekilen kanallarda (pazaryeri, web sitesi) dolu.
    marketplace          VARCHAR,
    marketplace_order_no VARCHAR,
    customer_full_name   VARCHAR     NOT NULL DEFAULT '',
    customer_city        VARCHAR     NOT NULL DEFAULT '',
    customer_district    VARCHAR     NOT NULL DEFAULT '',
    customer_address     TEXT        NOT NULL DEFAULT '',
    -- Bütün zamanlar UTC. Çevrim adapter sınırında yapılıyor; pazaryerleri
    -- farklı dilimlerde gönderiyor (Trendyol aynı yanıtta ikisini birden).
    ordered_at           TIMESTAMPTZ NOT NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_orders_channel CHECK (
        channel IN ('marketplace', 'website', 'wholesale', 'retail')
    )
);

-- Aynı sipariş ikinci kez çekildiğinde çoğalmamalı. Satıcı da anahtarda:
-- iki satıcının aynı pazaryerinde aynı numarayı taşıyan siparişi olabilir.
CREATE UNIQUE INDEX uq_orders_marketplace_no
    ON orders.orders (seller_id, marketplace, marketplace_order_no)
    WHERE marketplace IS NOT NULL;

-- Panel listesi her zaman satıcıya göre daraltılıyor.
CREATE INDEX ix_orders_seller_channel
    ON orders.orders (seller_id, channel);

-- Paket: panelde BİR SATIR. Kargoya verilecek fiziksel birim; kendi kargo
-- kodu, kendi durumu ve kendi süreci var. Lokal durum BURADA yaşıyor,
-- siparişin üstünde değil: bölünmüş siparişin bir paketi kargoda, diğeri
-- hazırlanmamış olabilir.
CREATE TABLE orders.packages (
    id                     UUID        PRIMARY KEY,
    order_id               UUID        NOT NULL
        REFERENCES orders.orders (id) ON DELETE CASCADE,

    -- Pazaryerinin paket numarası. Hepsiburada'da paket ancak paketleme
    -- işleminden sonra doğduğu için boş olabilir.
    marketplace_package_id VARCHAR,
    -- Pazaryerinin ürettiği kargo kodu. Taşıyıcının takip numarasıyla aynı
    -- şey değil.
    cargo_code             VARCHAR,
    cargo_carrier          VARCHAR     NOT NULL DEFAULT '',
    tracking_no            VARCHAR     NOT NULL DEFAULT '',

    local_status           VARCHAR     NOT NULL,
    -- Pazaryerinin HAM durum adı. Çevrilmeden saklanıyor; panelde olduğu
    -- gibi gösteriliyor (00-domain-vision §9/5: ikisi yan yana yaşar).
    channel_status         VARCHAR     NOT NULL DEFAULT '',
    dispatch_deadline      TIMESTAMPTZ,

    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT ck_packages_local_status CHECK (
        local_status IN ('new', 'ready_to_ship', 'in_transit',
                         'delivered', 'cancelled', 'returned')
    )
);

-- Aynı pazaryeri paketi ikinci kez yazılmamalı.
CREATE UNIQUE INDEX uq_packages_marketplace_id
    ON orders.packages (order_id, marketplace_package_id)
    WHERE marketplace_package_id IS NOT NULL;

-- Sekme sayaçları ve liste sorgusu bu indeksten geçiyor.
CREATE INDEX ix_packages_order_status
    ON orders.packages (order_id, local_status);

-- Sipariş kalemi: pakete giren tek ürün satırı.
CREATE TABLE orders.order_lines (
    id                  UUID        PRIMARY KEY,
    package_id          UUID        NOT NULL
        REFERENCES orders.packages (id) ON DELETE CASCADE,

    -- Pazaryerinin satır kimliği. Pazarama siparişleri OrderItemId bazlı
    -- takip edilmek zorunda; eşleştirme bununla yapılıyor.
    marketplace_line_id VARCHAR     NOT NULL DEFAULT '',
    product_name        VARCHAR     NOT NULL DEFAULT '',
    barcode             VARCHAR     NOT NULL DEFAULT '',
    sku                 VARCHAR     NOT NULL DEFAULT '',
    quantity            INTEGER     NOT NULL,
    -- Kuruş cinsinden tam sayı: kayan sayı para hesabında yuvarlama hatası
    -- üretiyor.
    unit_price          BIGINT      NOT NULL,
    currency            VARCHAR     NOT NULL DEFAULT 'TRY',
    image_url           TEXT        NOT NULL DEFAULT '',

    CONSTRAINT ck_order_lines_quantity CHECK (quantity > 0),
    CONSTRAINT ck_order_lines_price CHECK (unit_price >= 0)
);

CREATE INDEX ix_order_lines_package
    ON orders.order_lines (package_id);

-- Senkron turunun nerede kaldığı. Satıcı × pazaryeri × iş türü başına tek
-- satır (ADR-0023: ilerleme sayfa sayfa yazılır, tur sonunda değil).
CREATE TABLE orders.sync_cursors (
    seller_id    UUID        NOT NULL,
    marketplace  VARCHAR     NOT NULL,
    job          VARCHAR     NOT NULL,
    last_synced  TIMESTAMPTZ,
    -- N11 SOAP'ta her turda tek statü sorulabiliyor; hangi statüde kalındığı
    -- burada tutuluyor.
    cursor_state VARCHAR     NOT NULL DEFAULT '',
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (seller_id, marketplace, job)
);
