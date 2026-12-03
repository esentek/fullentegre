-- Sipariş tarihinin GÜVENİLİR olup olmadığı.
--
-- Niçin gerekli: durum uçları (Hepsiburada /shipped, /delivered) sipariş
-- tarihi taşımıyor. O uçlardan kurulan sipariş "şimdi" tarihiyle doğuyor ve
-- panelde bugün verilmiş gibi görünüyor. Bu alan "bu tarih bir yer tutucu"
-- demeyi sağlıyor; ayrıntı ucundan gerçek tarih gelince düzeltiliyor ve
-- alan true oluyor.
--
-- Niçin tarihi NULL bırakmıyoruz: sıralama ve tarih süzgeci tarih kolonunu
-- kullanıyor; NULL satırlar listeden sessizce düşerdi.

ALTER TABLE orders.orders
    ADD COLUMN ordered_at_known BOOLEAN NOT NULL DEFAULT true;

-- Yer tutucu tarihle yazılmış satırlar işaretleniyor.
--
-- Ölçüt: sipariş tarihi ile KAYIT tarihi neredeyse aynı. Pazaryerinden
-- gelen siparişte ikisi arasında saatler, günler var; yer tutucuyla
-- yazılanda ikisi de now() olduğu için saniyeler var.
UPDATE orders.orders
   SET ordered_at_known = false
 WHERE abs(extract(epoch FROM (ordered_at - created_at))) < 5;

-- Tamamlanmayı bekleyen siparişler bu indeksten bulunuyor.
CREATE INDEX ix_orders_unknown_date
    ON orders.orders (seller_id, marketplace)
 WHERE NOT ordered_at_known;
