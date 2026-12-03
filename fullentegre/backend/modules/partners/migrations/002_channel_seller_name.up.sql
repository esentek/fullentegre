-- Kanal satıcı adı: iş ortağının kanallardaki (pazaryeri, web sitesi)
-- mağazalarının sistemde toplandığı tek ad.
--
-- Aynı iş ortağının mağaza adı her kanalda farklı olabiliyor (istenen ad
-- alınmışsa değiştirilmek zorunda kalınıyor). Sipariş paneli gruplamayı
-- unvana değil bu ada göre yapacak.
ALTER TABLE partners.business_partners
    ADD COLUMN channel_seller_name VARCHAR;

-- Benzersiz, ama boş bırakılabilir.
--
-- PostgreSQL benzersiz indekste NULL değerleri birbiriyle çakıştırmaz, bu
-- yüzden "doldurulduysa benzersiz" kuralı ek bir koşul yazmadan karşılanıyor.
-- Kodda boş dize NULL olarak yazılıyor: iki boş dize çakışırdı, iki NULL
-- çakışmaz.
CREATE UNIQUE INDEX uq_business_partners_channel_seller_name
    ON partners.business_partners (channel_seller_name);
