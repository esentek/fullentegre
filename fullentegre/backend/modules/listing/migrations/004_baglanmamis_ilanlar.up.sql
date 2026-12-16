-- ROL:     DRIVEN ADAPTER
--          Pazaryerinde duran ama bizde karşılığı olmayan ilanların
--          tablosu (change 20 · 11.1).
-- KALIP:   -

-- ══════════════════════════════════════════════════════════════════════
-- KARAR: BAĞLANMAMIŞ İLAN AYRI TABLODA DURUYOR (change 20 · 11.1 · (a))
-- ══════════════════════════════════════════════════════════════════════
--
-- Elenen seçenek, `listing.channel_publications` tablosundaki
-- `variant_id` ve `product_id` kolonlarını nullable yapmaktı. Dört
-- gerekçeyle elendi.
--
-- 1 · ANAHTARLARI AYNI DEĞİL.
--
--     İlan yayını BİZİM NİYETİMİZ ve anahtarı (varyant, kanal, hedef
--     satıcı). Bağlanmamış ilanın VARYANTI YOK; kimliği yalnız
--     pazaryerinin verdiği şey: (satıcı, kanal, hedef satıcı, dış
--     anahtar).
--
--     İki anahtar tek tekillik indeksine sığmıyor. `variant_id` NULL
--     olduğunda var olan kısmi indeks
--     (`ux_channel_publications_target`) hiçbir şeyi korumuyor:
--     PostgreSQL NULL'ları birbirinden farklı sayıyor, yani aynı ilan
--     bin kez eklenebilir ve kısıt tek kelime etmez. Çekme işi her
--     turda aynı ilanı yeniden yazdığı için bu teorik bir risk değil.
--
-- 2 · VAR OLAN HER SORGU ZAYIFLARDI.
--
--     `ForProduct`, `CountsByProduct`, `Replace`, `ByTarget`,
--     `DueForReconcile` ve gönderim işçisi bu tabloyu okuyor ve hepsi
--     satırda varyant olduğunu varsayıyor. Her birine
--     `AND variant_id IS NOT NULL` eklenmesi gerekirdi; birini unutmak
--     SESSİZ bir hata üretir — gönderim işçisi varyantı olmayan bir
--     satır için stok yazmaya kalkar. Göç 002 bunun tersini savunup
--     `product_id`'yi tam da bu yüzden NOT NULL yapmıştı; onu geri
--     almak o kararı çürütmek olurdu.
--
-- 3 · AYNI KOLON İKİ ANLAMA GELİRDİ.
--
--     `channel_publications.sale_price` BİZİM YAZMAK İSTEDİĞİMİZ fiyat.
--     Bağlanmamış ilanın fiyatı ise PAZARYERİNDE ŞU AN DURAN fiyat.
--     İkisini aynı kolona koymak, satırın bağlı olup olmamasına göre
--     anlamı değişen bir kolon demek. Ekran da, güncelleme kodu da o
--     ayrımı her okumada yeniden yapmak zorunda kalırdı.
--
-- 4 · İKİ DÖNGÜ İKİ TABLOYA BAKIYOR, KARIŞMIYOR.
--
--     Mutabakat döngüsü (`DueForReconcile`) yalnız BAĞLI ilanları
--     tazeliyor ve bu tabloyu hiç görmüyor. Bağlanmamış ilanları
--     tazeleyen şey çekme işinin kendisi: her tur mağazanın tamamını
--     yeniden okuyor. Tek tabloda olsaydı mutabakat döngüsü de
--     süzgeçlenmek zorunda kalırdı.
--
-- SATIRIN KİMLİĞİ BAĞLAMADA KORUNMUYOR, BİLEREK.
--
-- Bu satır bir GELEN KUTUSU kaydı: "pazaryerinde şunu gördük". İlan
-- yayını ise bizim yönettiğimiz kayıt. Bağlama birincisini tüketip
-- ikincisini üretiyor; satır siliniyor. Kimliği koruyup satırı iki
-- tabloda birden tutmak, aynı ilanın iki statüsü olması ve ikisinin
-- ayrışması demek olurdu. Ekran bağlamadan sonra listeyi zaten
-- yeniden okuyor.

CREATE TABLE IF NOT EXISTS listing.unlinked_listings (
    id uuid PRIMARY KEY,

    -- seller_id, kaydın hangi kurulumun defterinde durduğu (ADR-0036).
    --
    -- Bağlanmamış ilanın bizde karşılığı yok, yani "kimin ürünü"
    -- sorusunun cevabı da yok. Çekme işi burayı FİRMANIN kendi iş
    -- ortağı kimliğiyle dolduruyor: kurulum tek bir firmaya ait ve
    -- ekrandaki satıcı listesinde firma ilk sırada.
    seller_id uuid NOT NULL,

    -- channel, kanalın kodu. KISIT LİSTESİ YOK: kanal listesi veriden
    -- geliyor, şemaya yazılsaydı her yeni kanal bir göç demek olurdu.
    channel varchar NOT NULL,

    -- target_partner_id, ilanın HANGİ MAĞAZADA durduğu.
    --
    -- NOT NULL ve bu çekme işinde her zaman biliniyor: ilan o hesabın
    -- anahtarıyla okundu. `channel_publications` tarafında aynı kolon
    -- nullable, çünkü orada göçten önce yazılmış satırlar var.
    --
    -- Yabancı anahtar yok: iş ortağı `partners` şemasında (ADR-0016).
    target_partner_id uuid NOT NULL,

    -- external_key, SATIRIN PAZARYERİNDEKİ KİMLİĞİ — tekillik anahtarı.
    --
    -- Dört kanal dört ayrı şey veriyor: Trendyol `contentId`,
    -- Hepsiburada `hbSku`, n11 `n11ProductId`, Pazarama ise ayrı bir
    -- ilan kimliği hiç döndürmüyor ve kendi kimliği barkodun kendisi.
    -- Adaptör kendi kanalında neyin kimlik olduğunu biliyor ve bu
    -- kolonu o dolduruyor: önce dış kimlik, yoksa barkod, o da yoksa
    -- satıcı kodu.
    --
    -- NEDEN GEREKİYOR: çekme işi her turda mağazanın tamamını yeniden
    -- okuyor. Bu anahtar olmasaydı her tur aynı ilanı bir kez daha
    -- eklerdi.
    external_key varchar NOT NULL,

    -- external_id, pazaryerinin ilana verdiği kimlik. BOŞ OLABİLİR:
    -- Pazarama ayrı bir kimlik döndürmüyor.
    external_id varchar NOT NULL DEFAULT '',

    barcode varchar NOT NULL DEFAULT '',
    merchant_sku varchar NOT NULL DEFAULT '',

    -- listing_title, PAZARYERİNİN KENDİ başlığı (ADR-0054 §1).
    -- Kırpılmışsa kırpılmış hâli duruyor; tamamlanmıyor.
    listing_title varchar NOT NULL DEFAULT '',

    -- external_status, pazaryerinin KENDİ statü adı, HAM.
    --
    -- ÇEVRİLMİYOR (ADR-0054 §1). Ortak bir sözlüğe oturtulsaydı
    -- kullanıcı pazaryeri panelinde o kelimeyi bulamazdı.
    external_status varchar NOT NULL DEFAULT '',

    -- status_reason, pazaryerinin KENDİ ret / bekleme metni, ham
    -- (ADR-0054 §4). Dördünde de hata kodu yok, serbest metin var.
    status_reason varchar NOT NULL DEFAULT '',

    -- stock / list_price / sale_price, PAZARYERİNDE ŞU AN DURAN
    -- değerler — bizim yazmak istediğimiz değerler DEĞİL. Bu ayrım
    -- tablonun ayrı durmasının üçüncü gerekçesi.
    stock bigint,
    list_price numeric(18,4),
    sale_price numeric(18,4),

    -- image_url, PAZARYERİNDEKİ ilanın görseli.
    --
    -- NEDEN SAKLANIYOR: "Satıcı / Pazaryeri Ürünleri" ekranı her
    -- satırda görsel gösteriyor. Bağlanmamış ilanın bizde ürünü yok,
    -- yani Katalog'dan çözülecek bir görsel de yok — tek kaynak
    -- pazaryerinin kendi cevabı.
    --
    -- YALNIZ İLK GÖRSEL: ekran satırda tek küçük resim gösteriyor ve
    -- bir ilanın on görseli olabiliyor. Tamamını saklamak, hiç
    -- okunmayacak veriyi taşımak olurdu.
    --
    -- ADRES SAKLANIYOR, DOSYA DEĞİL: görsel pazaryerinin sunucusunda
    -- duruyor ve bizim kaydımız değil.
    image_url varchar NOT NULL DEFAULT '',

    -- raw_state, çözülmemiş cevap. Doğrulanamayan alanlar tipe
    -- bağlanmıyor (ADR-0054 §5).
    raw_state jsonb,

    -- ADAY EŞLEŞME (change 20 · 11.3).
    --
    -- BAĞ DEĞİL, ADAY. Barkod ya da satıcı kodu bizdeki bir varyantla
    -- birebir tuttuğunda buraya yazılıyor ve ekran onu önceden seçili
    -- gösteriyor; bağ KURULMUYOR.
    --
    -- NEDEN OTOMATİK BAĞLANMIYOR: yanlış bağlanan ilan, yanlış ürünün
    -- stoğunu pazaryerine yazıyor. Barkod başka bir entegratörle
    -- açılmış ilanlarda bizdekinden farklı olabiliyor ve aynı barkodun
    -- iki ayrı üründe durduğu kurulumlar var. Hatanın bedeli, elle
    -- onayın bedelinden büyük.
    candidate_product_id uuid,
    candidate_variant_id uuid,

    -- candidate_source, adayın NEYLE bulunduğu: 'barcode' ya da
    -- 'merchant_sku'. Ekran kullanıcıya hangi alanın tuttuğunu
    -- yazıyor; "neden bu ürün öneriliyor" sorusunun cevabı bu.
    candidate_source varchar NOT NULL DEFAULT '',

    -- seen_at, ilanın pazaryerinde EN SON görüldüğü an. Çekme işi her
    -- turda tazeliyor.
    seen_at timestamptz NOT NULL DEFAULT now(),

    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT ck_unlinked_listings_channel
        CHECK (length(btrim(channel)) > 0),
    CONSTRAINT ck_unlinked_listings_key
        CHECK (length(btrim(external_key)) > 0),

    -- ADAY YARIM OLAMAZ: ürünü olup varyantı olmayan bir aday, bağlama
    -- ekranında hangi satırın seçileceğini söyleyemez.
    CONSTRAINT ck_unlinked_listings_candidate
        CHECK ((candidate_product_id IS NULL
                AND candidate_variant_id IS NULL)
            OR (candidate_product_id IS NOT NULL
                AND candidate_variant_id IS NOT NULL))
);

-- TEKİLLİK: aynı mağazadaki aynı ilan tek satır.
--
-- ÇEKME İŞİNİN `ON CONFLICT` HEDEFİ BU İNDEKS. Dört kolonun dördü de
-- anahtarda: hedef satıcı olmadan iki mağazadaki aynı barkod tek satıra
-- düşerdi, satıcı olmadan da iki kurulum birbirini ezerdi.
CREATE UNIQUE INDEX IF NOT EXISTS ux_unlinked_listings_key
    ON listing.unlinked_listings
       (seller_id, channel, target_partner_id, external_key);

-- EKRANIN SORGUSU BU İNDEKSTEN GEÇİYOR: satıcı başta (ADR-0036),
-- kanal süzgeci ikinci sırada.
CREATE INDEX IF NOT EXISTS ix_unlinked_listings_seller_channel
    ON listing.unlinked_listings (seller_id, channel);

-- ÇEKME İŞİ VAR OLAN İLANI ATLAMAK İÇİN KODLARA BAKIYOR.
--
-- "Bu barkod zaten bağlı bir ilanda mı" sorusu her turda, her hedef
-- için soruluyor. İndeks olmasaydı tablo baştan sona taranırdı.
--
-- TABLO VARLIĞI KONTROL EDİLİYOR: `CREATE INDEX`in `IF EXISTS`i yok
-- ve tablo 001'de taşınıyor. Kalıp 002'den geliyor; adım tekrar
-- koşabilsin diye indeksin kendisi `IF NOT EXISTS` ile açılıyor.
DO $$
BEGIN
    IF to_regclass('listing.channel_publications') IS NOT NULL THEN
        CREATE INDEX IF NOT EXISTS ix_channel_publications_codes
            ON listing.channel_publications
               (seller_id, channel, target_partner_id, barcode,
                merchant_sku);
    END IF;
END
$$;
