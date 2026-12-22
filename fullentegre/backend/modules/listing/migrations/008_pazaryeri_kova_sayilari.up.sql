-- ROL:     DRIVEN ADAPTER
--          Çekme turunda pazaryerinin KENDİ panelinden okunan kova
--          sayıları (change 20 · 11.2).
-- KALIP:   -

-- ══════════════════════════════════════════════════════════════════════
-- NEDEN PAZARYERİNİN SAYISI SAKLANIYOR
-- ══════════════════════════════════════════════════════════════════════
--
-- Kova sayılarını şimdiye kadar KENDİ veritabanımızdaki bayrakları
-- sayarak üretiyorduk. Ama Trendyol bir ürünü aynı anda birden çok
-- bayrakla (hem arşiv hem kara liste) işaretliyor ve kendi panelinde
-- bunları kendi iç kuralıyla sayıyor — o kural belgede yazılı değil.
-- Bayrakları ham sayınca panelden sapıyorduk (arşiv: biz 6812, panel
-- 6801).
--
-- Çözüm: Trendyol'un ürün filtre ucu `status` parametresini
-- (`archived`, `blacklisted`, `locked`, `onSale`, `notOnSale`) alıyor ve
-- `totalElements` ile O KOVANIN tam sayısını veriyor — panelde görünen
-- sayının ta kendisi. Bu sayılar her çekme turunda okunup burada
-- saklanıyor; ekran kovaları bunlardan gösteriyor.
--
-- JSONB, AYRI SÜTUNLAR DEĞİL: kova kümesi pazaryerine göre değişiyor
-- (Hepsiburada'nın ekseni başka). Her kova için sütun açmak, her yeni
-- pazaryerinde şema değiştirmek demek olurdu. Anahtar = pazaryerinin
-- kendi statü adı, değer = totalElements.
--
-- BOŞ OBJE VARSAYILAN: statü sayısı veren uç yoksa (ya da tur
-- başarısızsa) boş kalıyor ve ekran eski yerel sayıma düşüyor.

ALTER TABLE listing.channel_pull_runs
    ADD COLUMN IF NOT EXISTS status_counts jsonb NOT NULL DEFAULT '{}';
