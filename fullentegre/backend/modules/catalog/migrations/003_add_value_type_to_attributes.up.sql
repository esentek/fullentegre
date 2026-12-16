-- Özellik değerinin türü.
--
-- Bugün her özellik değeri serbest metin: "A4 Adedi : 100" ile
-- "Renk : Beyaz" arasında veritabanı hiçbir fark görmüyor. Sayısal
-- özelliklerin toplamını almak için sayının ayrı bir kolonda, gerçekten
-- sayı olarak durması gerekiyor.
--
-- NEDEN METNİ ÇÖZMÜYORUZ: toplam SUM ile veritabanında alınıyor.
-- attr_value'yu numeric'e CAST eden bir toplam, bir satırdaki tek bozuk
-- metin yüzünden bütün sorguyu düşürüyor. Şemanın kendi yorumu bunu KDV
-- için zaten söylüyor: özellik serbest metin ve hesap yapan kod serbest
-- metne güvenemiyor.

ALTER TABLE catalog.item_attributes
    ADD COLUMN value_type  VARCHAR NOT NULL DEFAULT 'text',
    ADD COLUMN attr_number NUMERIC(18,6);

-- attr_value YERİNDE DURUYOR ve her türde doluyor: ekranda gösterilen
-- metin o. attr_number yalnız value_type = 'number' olduğunda doluyor.
--
-- Kısıt ikisini bağlıyor. Yarım kayıt — türü sayı ama sayısı yok, ya da
-- türü metin ama sayısı dolu — hiçbir soruya cevap vermiyor ve toplamı
-- sessizce yanlış yapıyor.
ALTER TABLE catalog.item_attributes
    ADD CONSTRAINT ck_item_attributes_value_type CHECK (
        (value_type = 'text'   AND attr_number IS NULL)
     OR (value_type = 'number' AND attr_number IS NOT NULL)
    );

-- Toplam sorgusu satıcının bir kalem kümesindeki SAYI türündeki
-- özellikleri tarıyor. Kısmi indeks: metin özellikleri bu sorguya hiç
-- girmiyor ve kayıtların çoğu metin.
CREATE INDEX ix_item_attributes_sayi
    ON catalog.item_attributes (seller_id, item_id, attr_key)
    WHERE value_type = 'number';
