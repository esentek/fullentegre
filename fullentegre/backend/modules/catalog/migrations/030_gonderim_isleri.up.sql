-- Gönderim işi: bir ürünün bir pazaryerinde bir satıcı adına gönderimi
-- (ADR-0053 §2, ADR-0054).
--
-- İŞ BİRİMİ ÜRÜN × KANAL × HEDEF SATICI. Kimlik bilgisi satıcıya ait
-- (ADR-0048), hız sınırı ve devre kesici kanala ait (ADR-0012). O ürünün
-- bütün varyantları aynı işin içinde, tek istekte gidiyor; ayrı ayrı
-- gönderilirse pazaryerinde ilan kartları bölünüyor.
--
-- KAYITLA AYNI İŞLEMDE YAZILIYOR (ADR-0014): kayıt yazılıp iş yazılmazsa
-- ürün hiç gitmez, iş yazılıp kayıt yazılmazsa olmayan ürün gönderilir.

CREATE TABLE catalog.product_dispatches (
    id                UUID PRIMARY KEY,

    -- seller_id, kaydın sahibi FİRMA (ADR-0048). Hiçbir sorgu bu kolon
    -- olmadan çalışmıyor (ADR-0036).
    seller_id         UUID NOT NULL,

    product_id        UUID NOT NULL
                      REFERENCES catalog.products(id) ON DELETE CASCADE,

    -- channel, kanalın kodu. KISIT LİSTESİ YOK: kanal listesi veriden
    -- geliyor, şemaya yazılsaydı her yeni kanal bir göç demek olurdu.
    channel           VARCHAR NOT NULL,

    -- target_partner_id, ilanı açacak SATICI. Aynı ürün aynı kanalda iki
    -- satıcı için gönderilebiliyor ve her biri ayrı iş.
    target_partner_id UUID NOT NULL,

    -- status, BİZİM ürettiğimiz durum. Küçük ve sabit; boru hattı buna
    -- bakıyor (ADR-0054 §1). Pazaryerinin kendi durumu bu kolonda
    -- DEĞİL, ilan kaydında ham olarak duruyor.
    --
    -- bekliyor       -> henüz gönderilmedi
    -- gonderildi     -> istek kabul edildi, takip anahtarı alındı
    -- sonuclandi     -> kalem sonuçları okundu ve ilana işlendi
    -- gonderilemedi  -> ağ/kimlik hatası; yeniden denenecek
    -- reddedildi     -> pazaryeri kalıcı olarak reddetti; denenmeyecek
    status            VARCHAR NOT NULL DEFAULT 'bekliyor',

    -- tracking_key, pazaryerinin verdiği takip anahtarı: Trendyol
    -- batchRequestId, Hepsiburada trackingId, n11 taskId, Pazarama
    -- batchRequestId. Hepsi metin; biçimleri birbirini tutmuyor.
    --
    -- Pazarama tek ürün gönderiminde sıfır GUID dönüyor; o durumda sonuç
    -- doğrudan gönderim cevabından okunuyor ve bu kolon boş kalıyor.
    tracking_key      VARCHAR NOT NULL DEFAULT '',

    -- tracking_taken_at, anahtarın alındığı an. ANAHTARIN ÖMRÜ SINIRLI:
    -- Trendyol ve Pazarama'da dört saat. Pencere dolduğunda iş hata
    -- sayılmıyor, mutabakat döngüsüne devrediliyor (ADR-0054 §2).
    tracking_taken_at TIMESTAMPTZ,

    attempt_count     INTEGER NOT NULL DEFAULT 0,

    -- next_attempt_at, yeniden denemenin en erken zamanı. Artan aralık
    -- buraya yazılıyor; kuyruk bu zamana bakıp sıraya alıyor.
    next_attempt_at   TIMESTAMPTZ,

    -- last_error, pazaryerinin kendi hata metni. HAM SAKLANIYOR
    -- (ADR-0054 §4): pazaryerleri hata KODU vermiyor, serbest metin
    -- dönüyor ve metin tek kaynak. Bizim kelimelerimize çevrilirse
    -- kullanıcı pazaryeri panelinde aynı cümleyi bulamıyor.
    last_error        VARCHAR NOT NULL DEFAULT '',

    -- raw_result, sonuç cevabının çözülmemiş hâli.
    --
    -- DOĞRULANAMAYAN ALANLAR TİPE BAĞLANMIYOR (ADR-0054 §5): dört
    -- pazaryerinde de şeması belgelenmemiş alanlar var. İlk canlı
    -- gönderimlerde buradan okunup şema sabitlenecek.
    raw_result        JSONB,

    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- BİR ÜÇLÜ İÇİN TEK İŞ: aynı ürünü aynı kanalda aynı satıcı için iki kez
-- kuyruğa koymak, pazaryerine aynı isteği iki kez atmak demek.
CREATE UNIQUE INDEX ux_product_dispatches_target
    ON catalog.product_dispatches (product_id, channel, target_partner_id);

-- Kuyruğun okuma deseni: sırası gelmiş bekleyen işler.
CREATE INDEX ix_product_dispatches_queue
    ON catalog.product_dispatches (status, next_attempt_at);

-- Ekranın okuma deseni: bir ürünün bütün gönderimleri.
CREATE INDEX ix_product_dispatches_product
    ON catalog.product_dispatches (seller_id, product_id);
