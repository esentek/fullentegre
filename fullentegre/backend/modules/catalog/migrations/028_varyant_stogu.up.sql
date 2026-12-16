-- Varyant kendi stok sayısını taşıyor (ADR-0050).
--
-- Pazaryerine bir sayı gitmek zorunda ve o sayıyı kullanıcı kendi
-- giriyor. Bağlı kalemlerin defterinden hesaplanan sayı DEPODAKİ malı
-- söylüyor; pazaryerine açılan miktar ise bir SATIŞ İZNİ ve ikisi
-- bilerek farklı olabiliyor (aynı malı iki kanalda açmamak, fazla
-- satışı önlemek, kampanya için ayırmak).
--
-- BOŞ OLABİLİYOR: stok sonradan girilebiliyor. Boşken pazaryerine
-- sayı gönderilmiyor.
ALTER TABLE catalog.product_variants
    ADD COLUMN IF NOT EXISTS stock numeric(18,6);
