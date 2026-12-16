-- Ambalaj çarpanı (ADR-0041 §7).
--
-- Kalemin birimi HARCARKEN ölçülen birim: A4'ün birimi adet, kumaşın metre.
-- Satın alma ise ambalajla yapılıyor: 1 top, 1 çuval, 1 koli. Bu üç kolon o
-- alışın hangi ambalajla yapıldığını saklıyor.
--
-- quantity DEĞİŞMİYOR ve tek doğru olmaya devam ediyor: stok biriminde,
-- bakiye onun toplamı. Bu kolonlar o sayının nasıl bulunduğunu anlatıyor,
-- yerine geçmiyor.
--
-- NEDEN KALEMDE DEĞİL HAREKETTE: ambalaj değişiyor. Aynı A4 bir gün 100'lük,
-- bir gün 250'lik top olarak geliyor. Kalemde dursaydı ikinci alış birincinin
-- bilgisini bozardı ve geçmiş yalan söylerdi.

ALTER TABLE catalog.stock_movements
    ADD COLUMN pack_name     VARCHAR,
    ADD COLUMN pack_quantity NUMERIC(18,6),
    ADD COLUMN pack_size     NUMERIC(18,6);

-- Hepsi ya da hiçbiri. Yarım ambalaj bilgisi hiçbir soruya cevap vermiyor:
-- adı olup sayısı olmayan kayıt "kaç toptu" sorusunu cevaplayamıyor.
--
-- quantity = pack_quantity * pack_size kuralı BURADA DEĞİL domain'de:
-- çarpım Quantity.MulBy ile yapılıyor ve yarıyı yukarı yuvarlıyor; SQL'deki
-- numeric çarpımı farklı yuvarlayabilir ve aynı kayıt iki kurala birden
-- uymaz.
ALTER TABLE catalog.stock_movements
    ADD CONSTRAINT ck_stock_movements_pack CHECK (
        (pack_name IS NULL AND pack_quantity IS NULL AND pack_size IS NULL)
     OR (pack_name IS NOT NULL AND pack_quantity IS NOT NULL
         AND pack_size IS NOT NULL AND pack_size > 0)
    );

-- Son kullanılan ambalajı önermek için. Kısmi indeks: ambalajsız hareketler
-- bu soruya hiç girmiyor ve defterin çoğu ambalajsız.
CREATE INDEX ix_stock_movements_son_ambalaj
    ON catalog.stock_movements (seller_id, item_id, created_at DESC)
    WHERE pack_name IS NOT NULL;
