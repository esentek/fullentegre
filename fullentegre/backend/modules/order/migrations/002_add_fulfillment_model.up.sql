-- Siparişin İŞ MODELİ ve gittiği ülke.
--
-- Niçin orders tablosunda, paket değil: model siparişin tamamına ait. Bir
-- siparişin bir paketi mikro ihracat, diğeri yurt içi olamaz.
--
-- Niçin pazaryeri adı geçmiyor: her pazaryeri aynı şeyi başka bayrakla
-- söylüyor (Trendyol'da micro ve is4P). Bayrağı bu üç değere çevirmek
-- adapter'ın işi; şema yalnız sonucu tutuyor.

ALTER TABLE orders.orders
    ADD COLUMN fulfillment_model VARCHAR NOT NULL DEFAULT 'domestic',
    ADD COLUMN country_code      VARCHAR NOT NULL DEFAULT '';

ALTER TABLE orders.orders
    ADD CONSTRAINT ck_orders_fulfillment_model CHECK (
        fulfillment_model IN ('domestic', 'micro_export', 'brokered')
    );

-- Yurt içi olmayan siparişler ayrı listelenecek (fatura kuralı farklı).
-- Kısmi indeks: satırların ezici çoğunluğu 'domestic' ve onları
-- indekslemenin faydası yok.
CREATE INDEX ix_orders_special_fulfillment
    ON orders.orders (seller_id, fulfillment_model)
 WHERE fulfillment_model <> 'domestic';
