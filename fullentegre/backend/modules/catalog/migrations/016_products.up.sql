-- ÜRÜN: SATTIĞIMIZ şeyin kaydı (ADR-0043).
--
-- KALEMDEN AYRI TABLO. Kalem deponun dilini taşıyor (stok kodu, birim,
-- tedarikçi, alış maliyeti, reçete); ürün satışın dilini taşıyor (satış
-- başlığı, satış fiyatı, kategori). Satış alanları kaleme konulsa
-- kalemlerin çoğunda boş kalırdı — bıçak, granül ve makine yağı
-- satılmıyor.
--
-- STOK KOLONU YOK ve bilerek yok. Ürünün stoğu bağlı kalemlerin
-- defterinden okunuyor. İkinci bir defter aynı fiziksel malı iki yerde
-- sayar ve sipariş geldiğinde hangisinin düşeceği belirsiz kalır.

CREATE TABLE catalog.products (
    id          UUID          PRIMARY KEY,
    seller_id   UUID          NOT NULL,  -- ADR-0036

    -- title, SATIŞ başlığı. Kalemin adından ayrı: kalem adı depoda
    -- tanımak için kısa, satış başlığı müşteriye sunmak için uzun.
    title       VARCHAR       NOT NULL,
    description VARCHAR       NOT NULL DEFAULT '',

    -- sale_price, SATIŞ fiyatı. Kalemdeki alış ve üretim maliyetinden
    -- ayrı bir sayı. Boş olabiliyor: fiyat sonra kararlaştırılabiliyor.
    sale_price  NUMERIC(18,4),
    vat_rate    NUMERIC(5,2),

    brand_id    UUID          REFERENCES catalog.brands (id),
    -- ON DELETE SET NULL: kategori silinince ürün silinmiyor,
    -- kategorisiz kalıyor.
    category_id UUID          REFERENCES catalog.product_categories (id)
                              ON DELETE SET NULL,

    barcode     VARCHAR       NOT NULL DEFAULT '',

    created_at  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT now(),

    CONSTRAINT ck_products_title CHECK (length(btrim(title)) > 0),
    CONSTRAINT ck_products_price CHECK (sale_price IS NULL OR sale_price >= 0)
);

CREATE INDEX ix_products_seller       ON catalog.products (seller_id, title);
CREATE INDEX ix_products_category     ON catalog.products (seller_id, category_id);
