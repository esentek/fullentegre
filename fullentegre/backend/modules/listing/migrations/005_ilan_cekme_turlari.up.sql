-- ROL:     DRIVEN ADAPTER
--          İlan çekme turunun sonucu: mağaza başına son hata
--          (change 20 · 11.2).
-- KALIP:   -

-- NEDEN BU TABLO: "Satıcı / Pazaryeri Ürünleri" ekranı bir mağazanın
-- ilanlarını gösteriyor. Liste BOŞ olduğunda iki ayrı sebep olabiliyor
-- ve ikisi kullanıcıya farklı şey söylüyor:
--
--   1. Mağazada gerçekten ilan yok.
--   2. İlanlar çekilemedi — jeton geçersiz, hesap kısıtlı, pazaryeri
--      düşük.
--
-- Ayrım yapılmazsa kullanıcı ikincisini birincisi sanıyor ve
-- pazaryerinde duran ilanları bizde yeniden açmaya kalkıyor. Hata
-- metni saklanmazsa ekran yalnız "ilan yok" diyebilir.
--
-- HATA METNİ HAM SAKLANIYOR (ADR-0054 §1, §4): pazaryerinin kendi
-- cevabı — "invalid_token", "Oturum bilgileriniz alınamadı" — olduğu
-- gibi duruyor. Kullanıcı sebebi görmeden bağlantıyı düzeltemiyor ve
-- bizim ürettiğimiz bir cümle onu pazaryeri paneline yollamıyor.
--
-- SATIR BAŞINA BİR MAĞAZA, GEÇMİŞ TUTULMUYOR: ekranın sorduğu tek şey
-- "son tur ne oldu". Tur geçmişi tutulsaydı tablo her saat bir satır
-- daha şişerdi ve hiçbir ekran onu okumuyor.
--
-- ⚠ BAŞARISIZ TUR İLANLARI SİLMİYOR. Bu tabloya yazmak, çekilmiş
-- ilanlara DOKUNMUYOR: `listing.unlinked_listings` yalnız upsert ile
-- yazılıyor, hiçbir yerde toplu silme yok. 401 alan bir tur, bir önceki
-- turun getirdiği ilanları yerinde bırakıyor — silseydi geçici bir
-- jeton hatası kullanıcının bütün listesini süpürürdü.

CREATE TABLE IF NOT EXISTS listing.channel_pull_runs (
    -- ANAHTAR DOĞRUDAN MAĞAZA: ayrı bir `id` kolonu yok çünkü satırın
    -- kimliği zaten mağazanın kendisi. Vekil anahtar eklemek,
    -- `ON CONFLICT` hedefi için ikinci bir tekillik indeksi tutmak
    -- demek olurdu.
    seller_id uuid NOT NULL,
    channel varchar NOT NULL,
    target_partner_id uuid NOT NULL,

    -- last_error, son turun HAM hata metni. Boş = tur başarılı.
    last_error varchar NOT NULL DEFAULT '',

    -- last_run_at, turun bittiği an (başarılı ya da değil).
    last_run_at timestamptz NOT NULL DEFAULT now(),

    -- last_success_at, EN SON BAŞARILI turun anı.
    --
    -- AYRI KOLON: "en son ne zaman denedik" ile "en son ne zaman
    -- gerçekten okuduk" ayrı sorular. Bağlantı bozulduktan sonra tur
    -- her saat koşmaya devam ediyor; ekranda görünmesi gereken şey
    -- listenin ne kadar bayat olduğu.
    last_success_at timestamptz,

    -- listing_count, son BAŞARILI turda okunan ilan sayısı.
    --
    -- NEDEN SAKLANIYOR: tur başarılı ama sıfır ilan döndüyse mağaza
    -- gerçekten boş demektir ve ekran bunu "ilan yok" diye
    -- söyleyebiliyor. Saklanmazsa "boş liste" ile "hiç çekilmedi"
    -- ayrımı yine kaybolurdu.
    listing_count integer NOT NULL DEFAULT 0,

    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT pk_channel_pull_runs
        PRIMARY KEY (seller_id, channel, target_partner_id),

    CONSTRAINT ck_channel_pull_runs_channel
        CHECK (length(btrim(channel)) > 0)
);
