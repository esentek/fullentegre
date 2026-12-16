-- ANA KALEM işareti.
--
-- Ana kalem / asıl kalem ayrımı şimdiye kadar İLİŞKİDEN okunuyordu:
-- "hiçbir kalemin bileşeni olmayan kalem ana kalemdir". O kural, içeriği
-- henüz girilmemiş ya da sayfası yarım bırakılmış asıl kalemleri de ana
-- kalem sayıyordu ve Ana Kalem Adı listesinde tedarikçi kalem adları
-- çıkıyordu.
--
-- Artık işaret AÇIK: kalem "Ana Kalem Adı" alanından açıldıysa true,
-- içerik kutusundaki satır formundan açıldıysa false.
--
-- Bu, ADR-0041'in yasakladığı "ham madde mi mamul mü" alanı DEĞİL: kalemin
-- ne olduğunu değil, hangi kapıdan açıldığını kaydediyor.
ALTER TABLE catalog.items
    ADD COLUMN is_root BOOLEAN NOT NULL DEFAULT FALSE;

-- Geri doldurma: içerik satırı OLAN kalemler zaten ana kalem.
UPDATE catalog.items i
   SET is_root = TRUE
 WHERE EXISTS (SELECT 1 FROM catalog.component_lines cl
                WHERE cl.item_id = i.id AND cl.seller_id = i.seller_id);

CREATE INDEX ix_items_ana_kalem
    ON catalog.items (seller_id, name)
 WHERE is_root;
