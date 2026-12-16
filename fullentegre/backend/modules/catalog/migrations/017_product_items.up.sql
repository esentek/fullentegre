-- ÜRÜN ↔ KALEM BAĞI (ADR-0043).
--
-- "Bir adet üründe o kalemden kaç tane var." Hazır alınıp satılan üründe
-- bağ birebir; paketlenmiş sette setin KENDİSİ bir kalem ve bağ yine
-- birebir — setin neyden oluştuğu kalemin reçetesinde duruyor.
--
-- BİR KALEME BİRDEN ÇOK ÜRÜN BAĞLANABİLİYOR: aynı mal iki ayrı adla
-- satılabiliyor ve ikisi aynı stoğu paylaşıyor.

CREATE TABLE catalog.product_items (
    id         UUID          PRIMARY KEY,
    seller_id  UUID          NOT NULL,  -- ADR-0036

    -- Ürün silinince bağ da gidiyor: bağ ürünün parçası.
    product_id UUID          NOT NULL
                             REFERENCES catalog.products (id)
                             ON DELETE CASCADE,

    -- KALEM CASCADE DEĞİL. Kalem silinirken bağ bir ENGEL olarak
    -- okunuyor: ürüne bağlı kalem silinemiyor ve hangi ürüne bağlı
    -- olduğu kullanıcıya yazılıyor.
    item_id    UUID          NOT NULL REFERENCES catalog.items (id),

    quantity   NUMERIC(18,6) NOT NULL,

    created_at TIMESTAMPTZ   NOT NULL DEFAULT now(),

    CONSTRAINT ck_product_items_quantity CHECK (quantity > 0)
);

-- Aynı kalem bir ürüne İKİ KEZ bağlanamıyor: miktar tek satırda durmak
-- zorunda, yoksa "kaç tane" sorusunun iki cevabı oluyor.
CREATE UNIQUE INDEX uq_product_items_pair
    ON catalog.product_items (product_id, item_id);

CREATE INDEX ix_product_items_item ON catalog.product_items (seller_id, item_id);
